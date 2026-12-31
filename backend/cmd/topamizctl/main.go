// Command topamizctl performs operator tasks that must never be exposed
// over HTTP, such as granting the first administrator role.
//
//	topamizctl set-role -email admin@topamiz.uz -role admin
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] != "set-role" {
		return errors.New("usage: topamizctl set-role -email <email> -role <user|moderator|admin>")
	}
	fs := flag.NewFlagSet("set-role", flag.ContinueOnError)
	email := fs.String("email", "", "user email")
	role := fs.String("role", "", "user | moderator | admin")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" || !auth.Role(*role).Valid() {
		return errors.New("-email and a valid -role are required")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(tx)
	u, err := q.SetUserRoleByEmail(ctx, sqlc.SetUserRoleByEmailParams{Email: validate.NormalizeEmail(*email), Role: *role})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("no user with email %s (register first)", *email)
	}
	if err != nil {
		return err
	}
	if err := q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
		Action: audit.AdminUserRoleChanged, TargetType: "user", TargetID: u.ID.String(),
		Ip: "", UserAgent: "topamizctl", Metadata: []byte(fmt.Sprintf(`{"to":%q,"via":"cli"}`, *role)),
	}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Printf("%s is now %s\n", u.Email, u.Role)
	return nil
}
