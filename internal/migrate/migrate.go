// Package migrate is a small, transactional PostgreSQL migration runner.
// It uses advisory locks to avoid concurrent migration runs.
package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var filePattern = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)

// lockKey is the advisory lock key for migration runs.
const lockKey int64 = 0x41480001

const createTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
  version text PRIMARY KEY,
  name text NOT NULL,
  checksum text NOT NULL,
  applied_at timestamptz NOT NULL DEFAULT now()
)`

// Migration is a paired up/down SQL migration.
type Migration struct {
	Version  string
	Name     string
	Up       string
	Down     string
	Checksum string
}

// Load reads and validates migration pairs from fsys.
func Load(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	type pair struct {
		name string
		up   string
		down string
	}
	pairs := map[string]*pair{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := filePattern.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("invalid migration filename %q", e.Name())
		}
		version, name, direction := m[1], m[2], m[3]
		raw, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		p := pairs[version]
		if p == nil {
			p = &pair{name: name}
			pairs[version] = p
		}
		if p.name != name {
			return nil, fmt.Errorf("migration %s has inconsistent names %q and %q", version, p.name, name)
		}
		if direction == "up" {
			p.up = string(raw)
		} else {
			p.down = string(raw)
		}
	}
	versions := make([]string, 0, len(pairs))
	for v := range pairs {
		versions = append(versions, v)
	}
	sort.Strings(versions)
	out := make([]Migration, 0, len(versions))
	for _, v := range versions {
		p := pairs[v]
		if p.up == "" || p.down == "" {
			return nil, fmt.Errorf("migration %s must have both up and down SQL", v)
		}
		sum := sha256.Sum256([]byte(p.up))
		out = append(out, Migration{
			Version: v, Name: p.name, Up: p.up, Down: p.down,
			Checksum: hex.EncodeToString(sum[:]),
		})
	}
	return out, nil
}

// Runner applies migrations to one PostgreSQL database.
type Runner struct {
	pool *pgxpool.Pool
	fsys fs.FS
}

// New builds a Runner for the given pool and migration filesystem.
func New(pool *pgxpool.Pool, fsys fs.FS) *Runner {
	return &Runner{pool: pool, fsys: fsys}
}

func (r *Runner) withLock(ctx context.Context, fn func(conn *pgxpool.Conn) error) error {
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", lockKey)
	}()
	return fn(conn)
}

func appliedMap(ctx context.Context, conn *pgxpool.Conn) (map[string]string, error) {
	rows, err := conn.Query(ctx, "SELECT version, checksum FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, err
		}
		out[version] = checksum
	}
	return out, rows.Err()
}

// Up applies all pending migrations in version order.
func (r *Runner) Up(ctx context.Context) ([]string, error) {
	migrations, err := Load(r.fsys)
	if err != nil {
		return nil, err
	}
	var applied []string
	err = r.withLock(ctx, func(conn *pgxpool.Conn) error {
		if _, err := conn.Exec(ctx, createTable); err != nil {
			return fmt.Errorf("create schema_migrations: %w", err)
		}
		existing, err := appliedMap(ctx, conn)
		if err != nil {
			return fmt.Errorf("read schema_migrations: %w", err)
		}
		for _, m := range migrations {
			if checksum, ok := existing[m.Version]; ok {
				if checksum != m.Checksum {
					return fmt.Errorf("migration %s checksum mismatch (database %s, file %s)", m.Version, checksum, m.Checksum)
				}
				continue
			}
			tx, err := conn.Begin(ctx)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, m.Up); err != nil {
				_ = tx.Rollback(ctx)
				return fmt.Errorf("apply migration %s: %w", m.Version, err)
			}
			if _, err := tx.Exec(ctx,
				"INSERT INTO schema_migrations(version, name, checksum) VALUES($1,$2,$3)",
				m.Version, m.Name, m.Checksum); err != nil {
				_ = tx.Rollback(ctx)
				return fmt.Errorf("record migration %s: %w", m.Version, err)
			}
			if err := tx.Commit(ctx); err != nil {
				return fmt.Errorf("commit migration %s: %w", m.Version, err)
			}
			applied = append(applied, m.Version)
		}
		return nil
	})
	return applied, err
}

// Down reverts the last steps migrations in reverse order.
func (r *Runner) Down(ctx context.Context, steps int) ([]string, error) {
	if steps < 1 {
		return nil, fmt.Errorf("steps must be >= 1")
	}
	migrations, err := Load(r.fsys)
	if err != nil {
		return nil, err
	}
	byVersion := make(map[string]Migration, len(migrations))
	for _, m := range migrations {
		byVersion[m.Version] = m
	}
	var reverted []string
	err = r.withLock(ctx, func(conn *pgxpool.Conn) error {
		existing, err := appliedMap(ctx, conn)
		if err != nil {
			return fmt.Errorf("read schema_migrations: %w", err)
		}
		versions := make([]string, 0, len(existing))
		for v := range existing {
			versions = append(versions, v)
		}
		sort.Sort(sort.Reverse(sort.StringSlice(versions)))
		if steps < len(versions) {
			versions = versions[:steps]
		}
		for _, v := range versions {
			m, ok := byVersion[v]
			if !ok {
				return fmt.Errorf("applied migration %s has no local file", v)
			}
			tx, err := conn.Begin(ctx)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, m.Down); err != nil {
				_ = tx.Rollback(ctx)
				return fmt.Errorf("revert migration %s: %w", v, err)
			}
			if _, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE version=$1", v); err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			if err := tx.Commit(ctx); err != nil {
				return fmt.Errorf("commit revert %s: %w", v, err)
			}
			reverted = append(reverted, v)
		}
		return nil
	})
	return reverted, err
}

// Status reports applied and pending migration versions without mutating the schema.
func (r *Runner) Status(ctx context.Context) (applied, pending []string, err error) {
	applied, pending = []string{}, []string{}
	migrations, err := Load(r.fsys)
	if err != nil {
		return nil, nil, err
	}
	var exists bool
	if err := r.pool.QueryRow(ctx, "SELECT to_regclass('public.schema_migrations') IS NOT NULL").Scan(&exists); err != nil {
		return nil, nil, fmt.Errorf("check schema_migrations: %w", err)
	}
	appliedSet := map[string]bool{}
	if exists {
		rows, err := r.pool.Query(ctx, "SELECT version FROM schema_migrations ORDER BY version")
		if err != nil {
			return nil, nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return nil, nil, err
			}
			appliedSet[v] = true
			applied = append(applied, v)
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
	}
	for _, m := range migrations {
		if !appliedSet[m.Version] {
			pending = append(pending, m.Version)
		}
	}
	return applied, pending, nil
}
