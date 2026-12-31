package database

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/topamiz/topamiz/backend/internal/platform/config"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Runs only when TEST_DATABASE_URL points at a disposable database
// (docker compose provides one; CI uses a service container).
func TestMigrateAndQuery(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := Connect(ctx, config.DatabaseConfig{URL: url, MaxConns: 4, MinConns: 1, MaxConnLifetime: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for i := 0; i < 2; i++ { // second run must be a no-op
		if err := Migrate(ctx, pool, log); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}

	q := sqlc.New(pool)
	s, err := q.GetPlatformSetting(ctx, "platform.currency")
	if err != nil {
		t.Fatal(err)
	}
	if string(s.Value) != `"UZS"` {
		t.Fatalf("unexpected currency setting: %s", s.Value)
	}
}
