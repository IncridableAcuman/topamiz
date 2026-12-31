// Command topamizctl performs operator tasks that must never be exposed
// over HTTP, such as granting the first administrator role.
//
//	topamizctl set-role -email admin@topamiz.uz -role admin
//	topamizctl rotate-keys [-dry-run]   # reseal ciphertexts under DATA_ENCRYPTION_KEY_ID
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
	"github.com/topamiz/topamiz/backend/internal/platform/config"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/rekey"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

const usage = `usage:
  topamizctl set-role -email <email> -role <user|moderator|admin>
  topamizctl rotate-keys [-dry-run]`

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "set-role":
		return setRole(args)
	case "rotate-keys":
		return rotateKeys(args)
	}
	return errors.New(usage)
}

// rotateKeys reseals every stored ciphertext under the active key. Run it
// after deploying with the new key added (DATA_ENCRYPTION_KEYS) and made
// active (DATA_ENCRYPTION_KEY_ID); retire the old key only once it reports
// nothing left to reseal and no failures.
func rotateKeys(args []string) error {
	fs := flag.NewFlagSet("rotate-keys", flag.ContinueOnError)
	dry := fs.Bool("dry-run", false, "count and verify only, write nothing")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	box, err := secretbox.NewRing(cfg.DataKeys, cfg.DataKeyID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		return err
	}
	defer pool.Close()
	fmt.Printf("active key %d, configured keys %v, dry-run %v\n", box.ActiveKey(), box.KeyIDs(), *dry)
	results, err := rekey.Run(ctx, pool, box, *dry)
	failed, resealed := 0, 0
	for _, r := range results {
		fmt.Printf("%-16s checked %6d  resealed %6d  failed %d\n", r.Kind, r.Checked, r.Resealed, r.Failed)
		failed += r.Failed
		resealed += r.Resealed
	}
	if err != nil {
		return err
	}
	if !*dry {
		meta := fmt.Sprintf(`{"active_key":%d,"resealed":%d,"failed":%d}`, box.ActiveKey(), resealed, failed)
		if err := sqlc.New(pool).InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
			Action: "admin.data_keys_rotated", TargetType: "system", TargetID: "data-keys",
			UserAgent: "topamizctl", Metadata: []byte(meta),
		}); err != nil {
			return err
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d values did not open with the configured keys: keep the old keys and investigate", failed)
	}
	return nil
}

func setRole(args []string) error {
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
