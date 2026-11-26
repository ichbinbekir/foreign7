// Command foreign7-api is the Foreign7 sync API server and its admin CLI.
//
// Configuration comes from the environment. For local development it can also be put in a
// .env file in the working directory (see .env.example); real environment variables win.
//
//	DATABASE_URL   PostgreSQL URL (required)
//	JWT_SECRET     HS256 signing key, at least 32 bytes (required by serve, user add, token add)
//	LISTEN_ADDR    address to listen on (default ":8080")
//	AUTO_MIGRATE   apply migrations when serve starts (default "true")
//	LOG_FORMAT     "json" (default) or "text"
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/database"
	"github.com/ichbinbekir/foreign7/api/internal/server"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

const usage = `usage: foreign7-api <command>

commands:
  serve                          run the HTTP server (default)
  migrate                        apply database migrations and exit
  user add <name> [label]        create a user and print its first token
  user list                      list users with their word and token counts
  user delete <name> [--yes]     delete a user with all their tokens and words
  token add <user> [label]       create another token for a user (one per device)
  token list <user>              list a user's tokens
  token revoke <user> <id>       revoke a token
  version                        print the version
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
	case "serve", "migrate", "user", "token":
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}

	// godotenv never overrides variables that are already set. No .env (e.g. in the
	// container image) is fine.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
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
	default: // "token"
		return tokenCmd(ctx, pool, args)
	}
}

func newLogger() *slog.Logger {
	if os.Getenv("LOG_FORMAT") == "text" {
		return slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, nil))
}

// signerFromEnv builds the token signer from JWT_SECRET.
func signerFromEnv() (*auth.Signer, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is not set (generate one with `openssl rand -base64 48`)")
	}
	return auth.NewSigner(secret)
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
	signer, err := signerFromEnv()
	if err != nil {
		return err
	}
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
		Handler:           server.New(pool, signer, log).Handler(),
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
