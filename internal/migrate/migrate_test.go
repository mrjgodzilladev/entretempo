package migrate

import (
	"context"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"appointmenthub.local/app/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLoadValid(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_second.up.sql":   {Data: []byte("SELECT 2;")},
		"0002_second.down.sql": {Data: []byte("SELECT -2;")},
		"0001_first.up.sql":    {Data: []byte("SELECT 1;")},
		"0001_first.down.sql":  {Data: []byte("SELECT -1;")},
	}
	ms, err := Load(fsys)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(ms) != 2 || ms[0].Version != "0001" || ms[1].Version != "0002" {
		t.Fatalf("unexpected: %+v", ms)
	}
	if ms[0].Checksum == "" || ms[0].Checksum == ms[1].Checksum {
		t.Fatalf("bad checksums: %+v", ms)
	}
}

func TestLoadRejectsIncompletePair(t *testing.T) {
	fsys := fstest.MapFS{"0001_first.up.sql": {Data: []byte("SELECT 1;")}}
	if _, err := Load(fsys); err == nil {
		t.Fatal("expected error for missing down migration")
	}
}

func TestLoadRejectsInvalidName(t *testing.T) {
	fsys := fstest.MapFS{"notes.txt": {Data: []byte("x")}}
	if _, err := Load(fsys); err == nil {
		t.Fatal("expected error for invalid filename")
	}
}

func TestUpDownIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_MIGRATION_URL")
	if dsn == "" {
		t.Skip("TEST_MIGRATION_URL not set: PostgreSQL integration test skipped (SQLite is not a substitute)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	// This test owns the disposable database schema. Reset both schemas so
	// every migration runs from an empty database.
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS app CASCADE"); err != nil {
		t.Fatalf("clean app schema: %v", err)
	}
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatalf("clean public schema: %v", err)
	}

	r := New(pool, migrations.FS)

	applied, err := r.Up(ctx)
	if err != nil {
		t.Fatalf("Up: %v", err)
	}
	if len(applied) == 0 {
		t.Fatal("expected at least one applied migration")
	}

	appliedAgain, err := r.Up(ctx)
	if err != nil {
		t.Fatalf("Up again: %v", err)
	}
	if len(appliedAgain) != 0 {
		t.Fatalf("expected idempotent Up, got %v", appliedAgain)
	}

	if exists, err := tableExists(ctx, pool, "app_meta"); err != nil || !exists {
		t.Fatalf("app_meta should exist (err=%v)", err)
	}

	if _, pending, err := r.Status(ctx); err != nil || len(pending) != 0 {
		t.Fatalf("Status pending=%v err=%v", pending, err)
	}

	reverted, err := r.Down(ctx, len(applied))
	if err != nil {
		t.Fatalf("Down: %v", err)
	}
	if len(reverted) != len(applied) {
		t.Fatalf("expected %d reverted migrations, got %v", len(applied), reverted)
	}
	if exists, err := tableExists(ctx, pool, "app_meta"); err != nil || exists {
		t.Fatalf("app_meta should be gone (err=%v)", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("schema_migrations should be empty (remaining=%d err=%v)", remaining, err)
	}
}

func tableExists(ctx context.Context, pool *pgxpool.Pool, name string) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, "SELECT to_regclass('public.' || $1) IS NOT NULL", name).Scan(&exists)
	return exists, err
}
