package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier is the common surface of a pool and a transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// TenantContext is the authorization context propagated to PostgreSQL for RLS.
// OrganizationID must never come from a client payload.
type TenantContext struct {
	OrganizationID int64
	Role           string
	ProviderID     *int64
}

// InTx runs fn in a transaction with local RLS settings. The settings are
// transaction-scoped (set_config(..., true)) and therefore cannot leak through a
// reused pool connection.
func (db *DB) InTx(ctx context.Context, tc TenantContext, fn func(pgx.Tx) error) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var provider any
	if tc.ProviderID != nil {
		provider = fmt.Sprintf("%d", *tc.ProviderID)
	}
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.organization_id', $1, true),
		       set_config('app.user_role', $2, true),
		       set_config('app.provider_id', $3, true)`,
		fmt.Sprintf("%d", tc.OrganizationID), tc.Role, provider); err != nil {
		return fmt.Errorf("set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var _ Querier = (*pgxpool.Pool)(nil)
var _ Querier = (pgx.Tx)(nil)
