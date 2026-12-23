package httpserver

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestToHTTPMapsDatabaseOutage proves that a real connection failure becomes a
// 503 unavailable envelope, not a 500 internal error.
func TestToHTTPMapsDatabaseOutage(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://nobody:nobody@127.0.0.1:1/nowhere?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(context.Background(), "SELECT 1"); err == nil {
		t.Fatal("expected a connection error")
	} else if got := toHTTP(err); got.Status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d (%s), want 503", got.Status, got.Code)
	}
}
