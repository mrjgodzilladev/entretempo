package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestOpenIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set: PostgreSQL integration test skipped (SQLite is not a substitute)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := Open(ctx, dsn, 5)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestOpenRejectsInvalidDSN(t *testing.T) {
	if _, err := Open(context.Background(), "not-a-dsn", 1); err == nil {
		t.Fatal("expected error")
	}
}
