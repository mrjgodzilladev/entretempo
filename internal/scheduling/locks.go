package scheduling

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5"
)

// Advisory lock key space: (organization_id, resource_id), resource 0 = org.
// All locks are transaction-scoped. See docs/governance/ah-gov-001/03-LOCK-PROTOCOL.md.

// LockOrgShared is used by common operations.
func LockOrgShared(ctx context.Context, tx pgx.Tx, orgID int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared($1::int, 0)`, orgID)
	return err
}

// LockOrgExclusive is used by global or multi-provider operations.
func LockOrgExclusive(ctx context.Context, tx pgx.Tx, orgID int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1::int, 0)`, orgID)
	return err
}

// LockProvider takes the exclusive provider lock.
func LockProvider(ctx context.Context, tx pgx.Tx, orgID, providerID int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1::int, $2::int)`, orgID, providerID)
	return err
}

// LockProvidersAscending takes provider locks in ascending order (deadlock rule).
func LockProvidersAscending(ctx context.Context, tx pgx.Tx, orgID int64, providerIDs []int64) error {
	ids := append([]int64(nil), providerIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var last int64 = -1
	for _, id := range ids {
		if id == last {
			continue
		}
		last = id
		if err := LockProvider(ctx, tx, orgID, id); err != nil {
			return err
		}
	}
	return nil
}

// resourceLockBase separates the resource lock namespace from provider locks,
// so a resource id can never collide with a provider id.
const resourceLockBase int64 = 1_000_000_000

// LockResourcesAscending takes exclusive advisory locks for resources in
// ascending order. It must be called after the provider lock.
func LockResourcesAscending(ctx context.Context, tx pgx.Tx, orgID int64, resourceIDs []int64) error {
	ids := append([]int64(nil), resourceIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var last int64 = -1
	for _, id := range ids {
		if id == last {
			continue
		}
		last = id
		key := resourceLockBase + id
		if key > int64(^uint32(0)>>1) {
			return ErrInvalidInput
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1::int, $2::int)`, orgID, key); err != nil {
			return err
		}
	}
	return nil
}
