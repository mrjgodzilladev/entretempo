package scheduling

// Shared resources: rooms, equipment or other single bookable units that can
// be required by a service and occupied by bookings across providers.

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/database"
)

// Resource is one bookable unit (two identical rooms are two rows).
type Resource struct {
	ID     int64  `json:"id"`
	OrgID  int64  `json:"organization_id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Active bool   `json:"active"`
}

// ResourcePatch is a partial resource update.
type ResourcePatch struct {
	Name   *string `json:"name"`
	Kind   *string `json:"kind"`
	Active *bool   `json:"active"`
}

func validResourceKind(kind string) bool {
	return kind == "room" || kind == "equipment" || kind == "other"
}

// CreateResource adds a resource (admin only).
func (s *Service) CreateResource(ctx context.Context, p *authz.Principal, name, kind string) (*Resource, error) {
	if p == nil || !p.Can(authz.ActionServiceManage) {
		return nil, ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return nil, fmt.Errorf("%w: name must have 1-200 characters", ErrInvalidInput)
	}
	if kind == "" {
		kind = "room"
	}
	if !validResourceKind(kind) {
		return nil, fmt.Errorf("%w: kind must be room, equipment or other", ErrInvalidInput)
	}
	var out Resource
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO resource(organization_id, name, kind)
			VALUES ($1,$2,$3)
			RETURNING id, organization_id, name, kind, active`,
			p.OrganizationID, name, kind).Scan(&out.ID, &out.OrgID, &out.Name, &out.Kind, &out.Active)
	})
	if err != nil {
		return nil, duplicateResourceError(err)
	}
	return &out, nil
}

// ListResources lists the organization's resources.
func (s *Service) ListResources(ctx context.Context, p *authz.Principal) ([]Resource, error) {
	if p == nil || !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	out := []Resource{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, organization_id, name, kind, active
			FROM resource WHERE organization_id=$1 ORDER BY name, id`, p.OrganizationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r Resource
			if err := rows.Scan(&r.ID, &r.OrgID, &r.Name, &r.Kind, &r.Active); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

// UpdateResource applies a partial update (admin only).
func (s *Service) UpdateResource(ctx context.Context, p *authz.Principal, id int64, patch ResourcePatch) (*Resource, error) {
	if p == nil || !p.Can(authz.ActionServiceManage) {
		return nil, ErrForbidden
	}
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" || len(name) > 200 {
			return nil, fmt.Errorf("%w: name must have 1-200 characters", ErrInvalidInput)
		}
		patch.Name = &name
	}
	if patch.Kind != nil && !validResourceKind(*patch.Kind) {
		return nil, fmt.Errorf("%w: kind must be room, equipment or other", ErrInvalidInput)
	}
	var out Resource
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			UPDATE resource SET
			  name = COALESCE($3, name),
			  kind = COALESCE($4, kind),
			  active = COALESCE($5, active),
			  updated_at = now()
			 WHERE id=$1 AND organization_id=$2
			RETURNING id, organization_id, name, kind, active`,
			id, p.OrganizationID, patch.Name, patch.Kind, patch.Active).
			Scan(&out.ID, &out.OrgID, &out.Name, &out.Kind, &out.Active)
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// AssignServiceResource requires a resource for a service. The organization
// exclusive lock serializes it with booking validation.
func (s *Service) AssignServiceResource(ctx context.Context, p *authz.Principal, serviceID, resourceID int64) error {
	if p == nil || !p.Can(authz.ActionServiceManage) {
		return ErrForbidden
	}
	return s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgExclusive(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service WHERE id=$1 AND organization_id=$2)`,
			serviceID, p.OrganizationID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrNotFound
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM resource WHERE id=$1 AND organization_id=$2)`,
			resourceID, p.OrganizationID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrNotFound
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO service_resource(organization_id, service_id, resource_id)
			VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
			p.OrganizationID, serviceID, resourceID)
		return err
	})
}

// requiredResourceIDs returns the active resources required by a service.
func requiredResourceIDs(ctx context.Context, q database.Querier, orgID, serviceID int64) ([]int64, error) {
	rows, err := q.Query(ctx, `
		SELECT sr.resource_id
		  FROM service_resource sr
		  JOIN resource r ON r.id = sr.resource_id AND r.organization_id = sr.organization_id
		 WHERE sr.organization_id=$1 AND sr.service_id=$2 AND r.active
		 ORDER BY sr.resource_id`, orgID, serviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func duplicateResourceError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: resource name already exists", ErrInvalidInput)
	}
	return MapPGError(err)
}
