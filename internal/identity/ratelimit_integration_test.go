package identity

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

func TestPostgresLimiterSharedAcrossInstances(t *testing.T) {
	appDSN := os.Getenv("TEST_DATABASE_URL")
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if appDSN == "" || ownerDSN == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL)")
	}
	ctx := context.Background()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE app.rate_limit_bucket`); err != nil {
		t.Fatal(err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { return now }
	// Two independent limiter objects simulate two API processes.
	a := NewPostgresLimiter(app, 5, time.Minute)
	b := NewPostgresLimiter(app, 5, time.Minute)
	a.now, b.now = clock, clock

	const n = 20
	var wg sync.WaitGroup
	results := make([]bool, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l := a
			if i%2 == 1 {
				l = b
			}
			results[i] = l.Allow(ctx, "login:ip:203.0.113.10")
		}(i)
	}
	wg.Wait()
	allowed := 0
	for _, ok := range results {
		if ok {
			allowed++
		}
	}
	if allowed != 5 {
		t.Fatalf("shared limit: allowed %d of %d, want exactly 5", allowed, n)
	}
	// Another key has its own bucket.
	if !a.Allow(ctx, "login:ip:203.0.113.11") {
		t.Fatal("a different key must not be limited by the first bucket")
	}
	// Keys are stored hashed, never as the raw identifier.
	var stored string
	if err := owner.QueryRow(ctx, `SELECT bucket_key FROM app.rate_limit_bucket ORDER BY bucket_key LIMIT 1`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "login:ip:203.0.113.10" || len(stored) != 64 {
		t.Fatalf("bucket key is not a sha256 hex digest: %q", stored)
	}
	// Refill after the window.
	now = now.Add(time.Minute)
	if !a.Allow(ctx, "login:ip:203.0.113.10") {
		t.Fatal("bucket should refill after the window")
	}
}
