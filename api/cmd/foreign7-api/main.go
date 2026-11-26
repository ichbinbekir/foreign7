// Command foreign7-api is the Foreign7 sync API server and its admin CLI.
//
//	foreign7-api serve                         run the HTTP server (default)
//	foreign7-api migrate                       apply database migrations and exit
//	foreign7-api user add <name> [label]       create a user and print its first token
//	foreign7-api token add <user> [label]      create another token (one per device)
//	foreign7-api token list <user>
//	foreign7-api token revoke <user> <id>
//	foreign7-api version
//
// Configuration comes from the environment:
//
//	DATABASE_URL   PostgreSQL URL (required)
//	LISTEN_ADDR    address to listen on (default ":8080")
//	AUTO_MIGRATE   apply migrations when serve starts (default "true")
//	LOG_FORMAT     "json" (default) or "text"
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/database"
	"github.com/ichbinbekir/foreign7/api/internal/server"
	"github.com/ichbinbekir/foreign7/api/internal/store"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

const usage = `usage: foreign7-api <command>

commands:
  serve                         run the HTTP server (default)
  migrate                       apply database migrations and exit
  user add <name> [label]       create a user and print its first token
  token add <user> [label]      create another token for a user
  token list <user>             list a user's tokens
  token revoke <user> <id>      delete a token
  version                       print the version
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "version", "--version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := newLogger()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := database.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch cmd {
	case "serve":
		return serve(ctx, pool, log)
	case "migrate":
		return migrate(ctx, pool, log)
	case "user":
		return userCmd(ctx, pool, args)
	case "token":
		return tokenCmd(ctx, pool, args)
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func newLogger() *slog.Logger {
	if os.Getenv("LOG_FORMAT") == "text" {
		return slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, nil))
}

func migrate(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	applied, err := database.Migrate(ctx, pool)
	if err != nil {
		return err
	}
	log.Info("migrations applied", "count", len(applied), "names", applied)
	return nil
}

func serve(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	if os.Getenv("AUTO_MIGRATE") != "false" {
		if err := migrate(ctx, pool, log); err != nil {
			return err
		}
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           server.New(pool, log).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr, "version", version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// ---------------------------------------------------------------- admin commands

func userCmd(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	if len(args) < 2 || args[0] != "add" {
		return errors.New("usage: foreign7-api user add <name> [token label]")
	}
	name, label := args[1], optional(args, 2)
	var token string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		user, err := q.CreateUser(ctx, name)
		if err != nil {
			return fmt.Errorf("create user (names: 1-32 chars of a-z 0-9 _ -): %w", err)
		}
		token, err = addToken(ctx, q, user.ID, label)
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("created user %q\n", name)
	printToken(token)
	return nil
}

func tokenCmd(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	if len(args) < 2 {
		return errors.New("usage: foreign7-api token add|list|revoke <user> ...")
	}
	q := store.New(pool)
	user, err := q.GetUserByName(ctx, args[1])
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("no user named %q", args[1])
	}
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		token, err := addToken(ctx, q, user.ID, optional(args, 2))
		if err != nil {
			return err
		}
		printToken(token)
	case "list":
		tokens, err := q.ListTokens(ctx, user.ID)
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tLABEL\tCREATED\tLAST USED")
		for _, t := range tokens {
			last := "never"
			if t.LastUsedAt != nil {
				last = t.LastUsedAt.Format(time.DateTime)
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", t.ID, t.Label, t.CreatedAt.Format(time.DateTime), last)
		}
		return tw.Flush()
	case "revoke":
		if len(args) < 3 {
			return errors.New("usage: foreign7-api token revoke <user> <id>")
		}
		id, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			return fmt.Errorf("bad token id %q", args[2])
		}
		n, err := q.DeleteToken(ctx, store.DeleteTokenParams{ID: id, UserID: user.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("user %q has no token %d", user.Name, id)
		}
		fmt.Println("revoked token", id)
	default:
		return fmt.Errorf("unknown token command %q", args[0])
	}
	return nil
}

func addToken(ctx context.Context, q *store.Queries, userID int64, label string) (string, error) {
	token, hash := auth.NewToken()
	_, err := q.CreateToken(ctx, store.CreateTokenParams{UserID: userID, TokenHash: hash, Label: label})
	return token, err
}

func printToken(token string) {
	fmt.Println("token (shown only once, store it now):")
	fmt.Println(token)
}

func optional(args []string, i int) string {
	if len(args) > i {
		return args[i]
	}
	return ""
}
