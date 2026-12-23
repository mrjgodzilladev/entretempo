// Package audit records append-only domain and administrative events.
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"appointmenthub.local/app/internal/database"
)

// Event is one auditable action. Before/After must not contain secrets.
type Event struct {
	OrganizationID int64
	ActorUserID    *int64
	ActorKind      string // user | public | system
	Action         string
	Entity         string
	EntityID       *int64
	Before         any
	After          any
	RequestID      string
	IP             string
}

// Record appends an audit row using the caller's transaction.
func Record(ctx context.Context, q database.Querier, e Event) error {
	if e.ActorKind == "" {
		e.ActorKind = "system"
	}
	var before, after any
	if e.Before != nil {
		b, err := json.Marshal(e.Before)
		if err != nil {
			return err
		}
		before = b
	}
	if e.After != nil {
		a, err := json.Marshal(e.After)
		if err != nil {
			return err
		}
		after = a
	}
	var ip any
	if e.IP != "" {
		ip = e.IP
	}
	var requestID any
	if e.RequestID != "" {
		requestID = e.RequestID
	}
	_, err := q.Exec(ctx, `
		INSERT INTO audit_log(organization_id, actor_user_id, actor_kind, action, entity, entity_id, before, after, request_id, ip)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.OrganizationID, e.ActorUserID, e.ActorKind, e.Action, e.Entity, e.EntityID, before, after, requestID, ip)
	if err != nil {
		return fmt.Errorf("audit: %w", err)
	}
	return nil
}
