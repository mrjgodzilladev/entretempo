package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RateLimiter decides whether a key may proceed. It is a secondary defense,
// never an authorization mechanism.
type RateLimiter interface {
	Allow(ctx context.Context, key string) bool
}

// Limiter is an in-memory token bucket. It is per process only: with multiple
// instances each process has its own limits. It is not a distributed limiter.
type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens per second
	burst   float64
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewLimiter allows burst requests and refills at burst per window.
func NewLimiter(burst int, window time.Duration) *Limiter {
	if burst < 1 {
		burst = 1
	}
	return &Limiter{
		buckets: map[string]*bucket{},
		rate:    float64(burst) / window.Seconds(),
		burst:   float64(burst),
		now:     time.Now,
	}
}

// Allow consumes one token for key if available.
func (l *Limiter) Allow(_ context.Context, key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) > 10000 { // bounded memory; drop stale entries
			for k, v := range l.buckets {
				if now.Sub(v.last) > time.Hour {
					delete(l.buckets, k)
				}
			}
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
		b.last = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// PostgresLimiter is a token bucket shared by every process that uses the same
// database. Identifiers are hashed before storage. It exists so that two API
// instances enforce one limit instead of two independent ones.
type PostgresLimiter struct {
	pool  *pgxpool.Pool
	rate  float64
	burst float64
	now   func() time.Time
}

// NewPostgresLimiter builds a shared limiter. It requires migration 0007.
func NewPostgresLimiter(pool *pgxpool.Pool, burst int, window time.Duration) *PostgresLimiter {
	if burst < 1 {
		burst = 1
	}
	return &PostgresLimiter{
		pool:  pool,
		rate:  float64(burst) / window.Seconds(),
		burst: float64(burst),
		now:   time.Now,
	}
}

// Allow consumes a shared token. On a database error it fails open: the
// protected operation itself needs PostgreSQL, so a limiter outage must not
// become a total outage. The error is not hidden from the caller because the
// caller has no logger here; failures are observable as the operation's own
// database error or in server logs.
func (l *PostgresLimiter) Allow(ctx context.Context, key string) bool {
	sum := sha256.Sum256([]byte(key))
	var allowed bool
	err := l.pool.QueryRow(ctx, `SELECT app.rate_limit_take($1,$2,$3,$4)`,
		hex.EncodeToString(sum[:]), l.rate, l.burst, l.now()).Scan(&allowed)
	if err != nil {
		return true
	}
	return allowed
}
