package main

// Admin commands: users and tokens. They talk to the database directly and are meant to be
// run on the server, e.g. `podman exec foreign7-api /foreign7-api user list`.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/store"
)

func userCmd(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: foreign7-api user add|list|delete ...")
	}
	switch args[0] {
	case "add":
		if len(args) < 2 {
			return errors.New("usage: foreign7-api user add <name> [token label]")
		}
		return userAdd(ctx, pool, args[1], optional(args, 2))
	case "list":
		return userList(ctx, store.New(pool))
	case "delete":
		if len(args) < 2 {
			return errors.New("usage: foreign7-api user delete <name> [--yes]")
		}
		return userDelete(ctx, store.New(pool), args[1], slices.Contains(args[2:], "--yes"))
	default:
		return fmt.Errorf("unknown user command %q", args[0])
	}
}

func userAdd(ctx context.Context, pool *pgxpool.Pool, name, label string) error {
	signer, err := signerFromEnv()
	if err != nil {
		return err
	}
	var token string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		user, err := q.CreateUser(ctx, name)
		if err != nil {
			return fmt.Errorf("create user (names: 1-32 chars of a-z 0-9 _ -): %w", err)
		}
		token, err = issueToken(ctx, q, signer, user.ID, label)
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("created user %q\n", name)
	printToken(token)
	return nil
}

func userList(ctx context.Context, q *store.Queries) error {
	users, err := q.ListUsers(ctx)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNAME\tWORDS\tTOKENS\tCREATED")
	for _, u := range users {
		fmt.Fprintf(tw, "%d\t%s\t%d\t%d\t%s\n",
			u.ID, u.Name, u.WordCount, u.TokenCount, u.CreatedAt.Format(time.DateTime))
	}
	return tw.Flush()
}

// userDelete removes a user and, through ON DELETE CASCADE, their tokens and words.
// Without --yes it only reports what would be deleted.
func userDelete(ctx context.Context, q *store.Queries, name string, confirmed bool) error {
	user, err := lookupUser(ctx, q, name)
	if err != nil {
		return err
	}
	if !confirmed {
		users, err := q.ListUsers(ctx)
		if err != nil {
			return err
		}
		for _, u := range users {
			if u.ID == user.ID {
				fmt.Printf("user %q (words: %d, tokens: %d) would be deleted; this cannot be undone.\n",
					u.Name, u.WordCount, u.TokenCount)
			}
		}
		return fmt.Errorf("not deleted: run again with --yes to confirm")
	}
	if _, err := q.DeleteUser(ctx, user.ID); err != nil {
		return err
	}
	fmt.Printf("deleted user %q with all their tokens and words\n", name)
	return nil
}

func tokenCmd(ctx context.Context, pool *pgxpool.Pool, args []string) error {
	if len(args) < 2 {
		return errors.New("usage: foreign7-api token add|list|revoke <user> ...")
	}
	q := store.New(pool)
	user, err := lookupUser(ctx, q, args[1])
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		signer, err := signerFromEnv()
		if err != nil {
			return err
		}
		token, err := issueToken(ctx, q, signer, user.ID, optional(args, 2))
		if err != nil {
			return err
		}
		printToken(token)
		return nil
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
		return nil
	default:
		return fmt.Errorf("unknown token command %q", args[0])
	}
}

func lookupUser(ctx context.Context, q *store.Queries, name string) (store.User, error) {
	user, err := q.GetUserByName(ctx, name)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, fmt.Errorf("no user named %q", name)
	}
	return user, err
}

// issueToken records a token and returns the signed JWT for it.
func issueToken(ctx context.Context, q *store.Queries, signer *auth.Signer, userID int64, label string) (string, error) {
	row, err := q.CreateToken(ctx, store.CreateTokenParams{UserID: userID, Label: label})
	if err != nil {
		return "", err
	}
	return signer.Issue(auth.Claims{UserID: userID, TokenID: row.ID}, time.Now())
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
