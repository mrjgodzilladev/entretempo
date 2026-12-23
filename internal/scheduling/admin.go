package scheduling

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"appointmenthub.local/app/internal/audit"
	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/database"
	"appointmenthub.local/app/internal/notifications"
)

// Professional is a team member's agenda owner.
type Professional struct {
	ID          int64  `json:"id"`
	OrgID       int64  `json:"organization_id"`
	UserID      *int64 `json:"user_id,omitempty"`
	DisplayName string `json:"display_name"`
	Timezone    string `json:"timezone"`
	Active      bool   `json:"active"`
}

// ServiceItem is a bookable service.
type ServiceItem struct {
	ID           int64  `json:"id"`
	OrgID        int64  `json:"organization_id"`
	Name         string `json:"name"`
	Duration     int    `json:"duration_minutes"`
	BufferBefore int    `json:"buffer_before_minutes"`
	BufferAfter  int    `json:"buffer_after_minutes"`
	Active       bool   `json:"active"`
}

// AvailabilityRule is a weekly wall-clock window.
type AvailabilityRule struct {
	ID         int64  `json:"id"`
	OrgID      int64  `json:"organization_id"`
	ProviderID int64  `json:"provider_id"`
	Weekday    int    `json:"weekday"`
	StartLocal string `json:"start_local"`
	EndLocal   string `json:"end_local"`
	Active     bool   `json:"active"`
}

// Block is an administrative unavailability.
type Block struct {
	ID         int64     `json:"id"`
	OrgID      int64     `json:"organization_id"`
	ProviderID int64     `json:"provider_id"`
	Start      time.Time `json:"start_at"`
	End        time.Time `json:"end_at"`
	Reason     string    `json:"reason,omitempty"`
}

// BookingView adds customer/provider labels for administrative reads.
type BookingView struct {
	Booking
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	ProviderName  string `json:"provider_name"`
	ServiceName   string `json:"service_name"`
}

// Customer is the minimal customer record.
type Customer struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// Diagnostics is the operational slice exposed by M2.
type Diagnostics struct {
	OutboxPending  int64      `json:"outbox_pending"`
	OutboxDead     int64      `json:"outbox_dead"`
	OldestPending  *time.Time `json:"oldest_pending,omitempty"`
	WorkerLastSeen *time.Time `json:"worker_last_seen,omitempty"`
}

// PublicOrganization is the public identity of an organization.
type PublicOrganization struct {
	ID       int64  `json:"-"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Timezone string `json:"timezone"`
	Locale   string `json:"locale"`
}

func tenantFor(p *authz.Principal) database.TenantContext {
	return database.TenantContext{OrganizationID: p.OrganizationID, Role: string(p.Role), ProviderID: p.ProviderID}
}

// PublicOrganizationBySlug resolves the org for the public booking page.
func (s *Service) PublicOrganizationBySlug(ctx context.Context, slug string) (*PublicOrganization, error) {
	var o PublicOrganization
	if err := s.DB.Pool.QueryRow(ctx, `SELECT id, name, slug::text, timezone, locale FROM organization WHERE slug=$1`, slug).
		Scan(&o.ID, &o.Name, &o.Slug, &o.Timezone, &o.Locale); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, MapPGError(fmt.Errorf("load organization: %w", err))
	}
	return &o, nil
}

// PublicServices lists active services.
func (s *Service) PublicServices(ctx context.Context, orgID int64) ([]ServiceItem, error) {
	out := []ServiceItem{}
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes, active
			FROM service WHERE organization_id=$1 AND active ORDER BY name`, orgID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ServiceItem
			if err := rows.Scan(&v.ID, &v.OrgID, &v.Name, &v.Duration, &v.BufferBefore, &v.BufferAfter, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// PublicProviders lists active providers of a service.
func (s *Service) PublicProviders(ctx context.Context, orgID, serviceID int64) ([]Professional, error) {
	out := []Professional{}
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT p.id, p.organization_id, p.user_id, p.display_name, p.timezone, p.active
			  FROM professional p
			  JOIN service_provider sp ON sp.provider_id = p.id
			 WHERE p.organization_id=$1 AND sp.service_id=$2 AND p.active
			 ORDER BY p.display_name`, orgID, serviceID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v Professional
			if err := rows.Scan(&v.ID, &v.OrgID, &v.UserID, &v.DisplayName, &v.Timezone, &v.Active); err != nil {
				return err
			}
			// user_id is internal identity and must never reach a public caller.
			v.UserID = nil
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// Availability returns slots for the public page (no auth) plus the provider's
// IANA timezone. Slots are absolute instants; the timezone labels the civil
// calendar the customer is booking in.
func (s *Service) Availability(ctx context.Context, orgID, providerID, serviceID int64, fromDate, toDate time.Time) ([]Slot, string, error) {
	out := []Slot{}
	var tz string
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT timezone FROM professional WHERE id=$1 AND organization_id=$2`,
			providerID, orgID).Scan(&tz); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrProviderNotFound
			}
			return err
		}
		var offered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service_provider WHERE service_id=$1 AND provider_id=$2)`,
			serviceID, providerID).Scan(&offered); err != nil {
			return err
		}
		if !offered {
			// Do not expose availability for a pair that cannot be booked.
			return ErrNotFound
		}
		slots, err := s.Engine.Slots(ctx, tx, orgID, providerID, serviceID, fromDate, toDate, nil)
		out = slots
		return err
	})
	return out, tz, err
}

// AdminAvailability returns slots for a provider the principal may access.
func (s *Service) AdminAvailability(ctx context.Context, p *authz.Principal, providerID, serviceID int64, fromDate, toDate time.Time) ([]Slot, error) {
	if !p.CanAccessProvider(providerID) {
		return nil, ErrForbidden
	}
	out := []Slot{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		slots, err := s.Engine.Slots(ctx, tx, p.OrganizationID, providerID, serviceID, fromDate, toDate, nil)
		out = slots
		return err
	})
	return out, err
}

// BookingListOptions filters and pages an administrative agenda query.
type BookingListOptions struct {
	From       time.Time
	To         time.Time
	ProviderID *int64
	Status     string
	Limit      int
	Offset     int
}

var bookingStatuses = map[string]bool{
	"confirmed": true, "cancelled": true, "completed": true, "no_show": true, "rescheduled": true,
}

// ListBookings lists a period for admin, reception or the professional's own agenda.
func (s *Service) ListBookings(ctx context.Context, p *authz.Principal, opts BookingListOptions) ([]BookingView, error) {
	if !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	if opts.ProviderID != nil && !p.CanAccessProvider(*opts.ProviderID) {
		return nil, ErrForbidden
	}
	if opts.From.IsZero() || opts.To.IsZero() || !opts.To.After(opts.From) {
		return nil, fmt.Errorf("%w: from and to are required and to > from", ErrInvalidInput)
	}
	if opts.To.Sub(opts.From) > 366*24*time.Hour {
		return nil, fmt.Errorf("%w: range is limited to 366 days", ErrInvalidInput)
	}
	if opts.Status != "" && !bookingStatuses[opts.Status] {
		return nil, fmt.Errorf("%w: unknown booking status", ErrInvalidInput)
	}
	if opts.Limit == 0 {
		opts.Limit = 100
	}
	if opts.Limit < 1 || opts.Limit > 200 || opts.Offset < 0 {
		return nil, fmt.Errorf("%w: limit must be 1-200 and offset >= 0", ErrInvalidInput)
	}
	var status any
	if opts.Status != "" {
		status = opts.Status
	}
	out := []BookingView{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT b.id, b.organization_id, b.provider_id, b.service_id, b.customer_id, b.start_at, b.end_at,
			       b.status, b.version, b.provider_timezone_snapshot,
			       c.name, COALESCE(c.email::text,''), pr.display_name, sv.name
			  FROM booking b
			  JOIN customer c ON c.id=b.customer_id
			  JOIN professional pr ON pr.id=b.provider_id
			  JOIN service sv ON sv.id=b.service_id
			 WHERE b.organization_id=$1 AND b.start_at >= $2 AND b.start_at < $3
			   AND ($4::bigint IS NULL OR b.provider_id=$4)
			   AND ($5::text IS NULL OR b.status=$5)
			 ORDER BY b.start_at, b.id
			 LIMIT $6 OFFSET $7`, p.OrganizationID, opts.From, opts.To, opts.ProviderID, status, opts.Limit, opts.Offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v BookingView
			if err := rows.Scan(&v.ID, &v.OrganizationID, &v.ProviderID, &v.ServiceID, &v.CustomerID,
				&v.StartAt, &v.EndAt, &v.Status, &v.Version, &v.ProviderTimezone,
				&v.CustomerName, &v.CustomerEmail, &v.ProviderName, &v.ServiceName); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// GetBooking returns one booking with its joined labels.
func (s *Service) GetBooking(ctx context.Context, p *authz.Principal, bookingID int64) (*BookingView, error) {
	if p == nil || !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	var out BookingView
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		var providerID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id FROM booking WHERE id=$1 AND organization_id=$2`,
			bookingID, p.OrganizationID).Scan(&providerID); err != nil {
			return asNotFound(err)
		}
		if !p.CanAccessProvider(providerID) {
			return ErrForbidden
		}
		return tx.QueryRow(ctx, `
			SELECT b.id, b.organization_id, b.provider_id, b.service_id, b.customer_id, b.start_at, b.end_at,
			       b.status, b.version, b.provider_timezone_snapshot,
			       c.name, COALESCE(c.email::text,''), pr.display_name, sv.name
			  FROM booking b
			  JOIN customer c ON c.id=b.customer_id
			  JOIN professional pr ON pr.id=b.provider_id
			  JOIN service sv ON sv.id=b.service_id
			 WHERE b.id=$1 AND b.organization_id=$2`, bookingID, p.OrganizationID).
			Scan(&out.ID, &out.OrganizationID, &out.ProviderID, &out.ServiceID, &out.CustomerID,
				&out.StartAt, &out.EndAt, &out.Status, &out.Version, &out.ProviderTimezone,
				&out.CustomerName, &out.CustomerEmail, &out.ProviderName, &out.ServiceName)
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// SearchCustomers searches by name/email, scoped for professionals.
func (s *Service) SearchCustomers(ctx context.Context, p *authz.Principal, term string, limit, offset int) ([]Customer, error) {
	if !p.Can(authz.ActionCustomerRead) {
		return nil, ErrForbidden
	}
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, fmt.Errorf("%w: limit must be 1-100 and offset >= 0", ErrInvalidInput)
	}
	out := []Customer{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT c.id, c.name, COALESCE(c.email::text,''), COALESCE(c.phone,'')
			  FROM customer c
			 WHERE c.organization_id=$1
			   AND (c.name ILIKE '%'||$2||'%' OR c.email::text ILIKE '%'||$2||'%')
			   AND ($3::bigint IS NULL OR EXISTS (
			         SELECT 1 FROM booking b WHERE b.customer_id=c.id AND b.provider_id=$3))
			 ORDER BY c.name, c.id LIMIT $4 OFFSET $5`, p.OrganizationID, term, p.ProviderID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v Customer
			if err := rows.Scan(&v.ID, &v.Name, &v.Email, &v.Phone); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// Diagnostics returns outbox state for the organization.
func (s *Service) Diagnostics(ctx context.Context, p *authz.Principal) (*Diagnostics, error) {
	if !p.Can(authz.ActionSettingsManage) {
		return nil, ErrForbidden
	}
	var d Diagnostics
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE status='pending'),
			       count(*) FILTER (WHERE status='dead'),
			       min(created_at) FILTER (WHERE status='pending')
			  FROM outbox_message WHERE organization_id=$1`, p.OrganizationID).
			Scan(&d.OutboxPending, &d.OutboxDead, &d.OldestPending); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT max(last_seen_at) FROM worker_heartbeat`).Scan(&d.WorkerLastSeen)
	})
	return &d, err
}

// ListProfessionals returns the organization's providers.
func (s *Service) ListProfessionals(ctx context.Context, p *authz.Principal) ([]Professional, error) {
	if p == nil || !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	out := []Professional{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, organization_id, user_id, display_name, timezone, active
			FROM professional WHERE organization_id=$1 ORDER BY display_name`, p.OrganizationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v Professional
			if err := rows.Scan(&v.ID, &v.OrgID, &v.UserID, &v.DisplayName, &v.Timezone, &v.Active); err != nil {
				return err
			}
			// Only administrators manage account links; everyone else sees the agenda.
			if p.Role != authz.RoleAdmin {
				v.UserID = nil
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// CreateProfessional adds a provider (admin only).
func (s *Service) CreateProfessional(ctx context.Context, p *authz.Principal, displayName, timezone string, userID *int64) (*Professional, error) {
	if !p.Can(authz.ActionProviderManage) {
		return nil, ErrForbidden
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" || len(displayName) > 200 {
		return nil, fmt.Errorf("%w: display name must have 1-200 characters", ErrInvalidInput)
	}
	if len(timezone) > 64 {
		return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
	}
	var out Professional
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if userID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM app_user WHERE id=$1 AND organization_id=$2)`,
				*userID, p.OrganizationID).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return ErrNotFound
			}
		}
		return tx.QueryRow(ctx, `
			INSERT INTO professional(organization_id, user_id, display_name, timezone)
			VALUES ($1,$2,$3,$4)
			RETURNING id, organization_id, user_id, display_name, timezone, active`,
			p.OrganizationID, userID, displayName, timezone).
			Scan(&out.ID, &out.OrgID, &out.UserID, &out.DisplayName, &out.Timezone, &out.Active)
	})
	return &out, err
}

// ListServices returns all services of the organization.
func (s *Service) ListServices(ctx context.Context, p *authz.Principal) ([]ServiceItem, error) {
	out := []ServiceItem{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes, active
			FROM service WHERE organization_id=$1 ORDER BY name`, p.OrganizationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ServiceItem
			if err := rows.Scan(&v.ID, &v.OrgID, &v.Name, &v.Duration, &v.BufferBefore, &v.BufferAfter, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// CreateService adds a service (admin only).
func (s *Service) CreateService(ctx context.Context, p *authz.Principal, name string, duration, before, after int) (*ServiceItem, error) {
	if !p.Can(authz.ActionServiceManage) {
		return nil, ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return nil, fmt.Errorf("%w: name must have 1-200 characters", ErrInvalidInput)
	}
	if duration <= 0 || duration > 1440 || before < 0 || after < 0 || before > 1440 || after > 1440 {
		return nil, fmt.Errorf("%w: duration must be 1-1440 minutes and buffers 0-1440", ErrInvalidInput)
	}
	var out ServiceItem
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO service(organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes)
			VALUES ($1,$2,$3,$4,$5)
			RETURNING id, organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes, active`,
			p.OrganizationID, name, duration, before, after).
			Scan(&out.ID, &out.OrgID, &out.Name, &out.Duration, &out.BufferBefore, &out.BufferAfter, &out.Active)
	})
	return &out, err
}

// AssignServiceProvider links a service to a provider (admin only).
func (s *Service) AssignServiceProvider(ctx context.Context, p *authz.Principal, serviceID, providerID int64) error {
	if !p.Can(authz.ActionServiceManage) {
		return ErrForbidden
	}
	return s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service WHERE id=$1 AND organization_id=$2)`, serviceID, p.OrganizationID).Scan(&ok); err != nil || !ok {
			return ErrNotFound
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM professional WHERE id=$1 AND organization_id=$2)`, providerID, p.OrganizationID).Scan(&ok); err != nil || !ok {
			return ErrNotFound
		}
		_, err := tx.Exec(ctx, `INSERT INTO service_provider(service_id, provider_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, serviceID, providerID)
		return err
	})
}

// ServicePatch is a partial service update; nil fields are unchanged.
type ServicePatch struct {
	Name         *string `json:"name"`
	Duration     *int    `json:"duration_minutes"`
	BufferBefore *int    `json:"buffer_before_minutes"`
	BufferAfter  *int    `json:"buffer_after_minutes"`
	Active       *bool   `json:"active"`
}

// UpdateService applies a partial service change. It takes the organization
// exclusive lock because the change affects every provider offering it, so it
// cannot commit in the middle of a booking validation.
func (s *Service) UpdateService(ctx context.Context, p *authz.Principal, id int64, patch ServicePatch) (*ServiceItem, error) {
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
	if patch.Duration != nil && (*patch.Duration <= 0 || *patch.Duration > 1440) {
		return nil, fmt.Errorf("%w: duration must be 1-1440 minutes", ErrInvalidInput)
	}
	for _, b := range []*int{patch.BufferBefore, patch.BufferAfter} {
		if b != nil && (*b < 0 || *b > 1440) {
			return nil, fmt.Errorf("%w: buffers must be 0-1440 minutes", ErrInvalidInput)
		}
	}
	var out ServiceItem
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgExclusive(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			UPDATE service SET
			  name = COALESCE($3, name),
			  duration_minutes = COALESCE($4, duration_minutes),
			  buffer_before_minutes = COALESCE($5, buffer_before_minutes),
			  buffer_after_minutes = COALESCE($6, buffer_after_minutes),
			  active = COALESCE($7, active),
			  updated_at = now()
			 WHERE id=$1 AND organization_id=$2
			RETURNING id, organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes, active`,
			id, p.OrganizationID, patch.Name, patch.Duration, patch.BufferBefore, patch.BufferAfter, patch.Active).
			Scan(&out.ID, &out.OrgID, &out.Name, &out.Duration, &out.BufferBefore, &out.BufferAfter, &out.Active)
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// ProfessionalPatch is a partial provider update; nil fields are unchanged.
type ProfessionalPatch struct {
	DisplayName *string `json:"display_name"`
	Timezone    *string `json:"timezone"`
	Active      *bool   `json:"active"`
}

// UpdateProfessional applies a partial provider change under the provider lock.
// Deactivating a provider does not cancel existing bookings; it removes future
// availability. Staff must handle those bookings explicitly.
func (s *Service) UpdateProfessional(ctx context.Context, p *authz.Principal, id int64, patch ProfessionalPatch) (*Professional, error) {
	if p == nil || !p.Can(authz.ActionProviderManage) {
		return nil, ErrForbidden
	}
	if patch.DisplayName != nil {
		name := strings.TrimSpace(*patch.DisplayName)
		if name == "" || len(name) > 200 {
			return nil, fmt.Errorf("%w: display name must have 1-200 characters", ErrInvalidInput)
		}
		patch.DisplayName = &name
	}
	if patch.Timezone != nil {
		if len(*patch.Timezone) > 64 {
			return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
		}
		if _, err := time.LoadLocation(*patch.Timezone); err != nil {
			return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
		}
	}
	var out Professional
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		if err := LockProvider(ctx, tx, p.OrganizationID, id); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			UPDATE professional SET
			  display_name = COALESCE($3, display_name),
			  timezone = COALESCE($4, timezone),
			  active = COALESCE($5, active),
			  updated_at = now()
			 WHERE id=$1 AND organization_id=$2
			RETURNING id, organization_id, user_id, display_name, timezone, active`,
			id, p.OrganizationID, patch.DisplayName, patch.Timezone, patch.Active).
			Scan(&out.ID, &out.OrgID, &out.UserID, &out.DisplayName, &out.Timezone, &out.Active)
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// ListRules lists a provider's weekly rules.
func (s *Service) ListRules(ctx context.Context, p *authz.Principal, providerID int64) ([]AvailabilityRule, error) {
	if !p.CanAccessProvider(providerID) {
		return nil, ErrForbidden
	}
	out := []AvailabilityRule{}
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, organization_id, provider_id, weekday,
			to_char(start_local,'HH24:MI'), to_char(end_local,'HH24:MI'), active
			FROM availability_rule WHERE provider_id=$1 AND organization_id=$2 ORDER BY weekday, start_local`, providerID, p.OrganizationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v AvailabilityRule
			if err := rows.Scan(&v.ID, &v.OrgID, &v.ProviderID, &v.Weekday, &v.StartLocal, &v.EndLocal, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// validClockWindow reports whether "HH:MM" values form a non-empty window.
func validClockWindow(start, end string) bool {
	s, err1 := time.Parse("15:04", start)
	e, err2 := time.Parse("15:04", end)
	return err1 == nil && err2 == nil && e.After(s)
}

// CreateRule adds a weekly window (admin or the provider itself).
func (s *Service) CreateRule(ctx context.Context, p *authz.Principal, providerID int64, weekday int, start, end string) (*AvailabilityRule, error) {
	if !p.Can(authz.ActionAvailabilityManage) || !p.CanAccessProvider(providerID) {
		return nil, ErrForbidden
	}
	if weekday < 0 || weekday > 6 || !validClockWindow(start, end) {
		return nil, ErrInvalidInput
	}
	var out AvailabilityRule
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		if err := LockProvider(ctx, tx, p.OrganizationID, providerID); err != nil {
			return err
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM professional WHERE id=$1 AND organization_id=$2)`, providerID, p.OrganizationID).Scan(&ok); err != nil || !ok {
			return ErrNotFound
		}
		return tx.QueryRow(ctx, `
			INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
			VALUES ($1,$2,$3,$4::time,$5::time)
			RETURNING id, organization_id, provider_id, weekday, to_char(start_local,'HH24:MI'), to_char(end_local,'HH24:MI'), active`,
			p.OrganizationID, providerID, weekday, start, end).
			Scan(&out.ID, &out.OrgID, &out.ProviderID, &out.Weekday, &out.StartLocal, &out.EndLocal, &out.Active)
	})
	return &out, err
}

// CreateException adds an unavailable/extra window for a date.
func (s *Service) CreateException(ctx context.Context, p *authz.Principal, providerID int64, date time.Time, kind string, start, end *string, reason string) error {
	if !p.Can(authz.ActionAvailabilityManage) || !p.CanAccessProvider(providerID) {
		return ErrForbidden
	}
	if kind != "unavailable" && kind != "extra" {
		return ErrInvalidInput
	}
	if len(reason) > 500 {
		return fmt.Errorf("%w: reason is too long", ErrInvalidInput)
	}
	if kind == "extra" && (start == nil || end == nil) {
		return ErrInvalidInput
	}
	if (start == nil) != (end == nil) {
		return ErrInvalidInput
	}
	if start != nil && !validClockWindow(*start, *end) {
		return ErrInvalidInput
	}
	return s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		if err := LockProvider(ctx, tx, p.OrganizationID, providerID); err != nil {
			return err
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM professional WHERE id=$1 AND organization_id=$2)`, providerID, p.OrganizationID).Scan(&ok); err != nil || !ok {
			return ErrNotFound
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO availability_exception(organization_id, provider_id, date, kind, start_local, end_local, reason)
			VALUES ($1,$2,$3,$4,$5::time,$6::time,$7)`,
			p.OrganizationID, providerID, date, kind, start, end, nullIfEmpty(reason))
		return err
	})
}

// CreateBlock blocks one provider's time.
func (s *Service) CreateBlock(ctx context.Context, p *authz.Principal, providerID int64, from, to time.Time, reason string) (*Block, error) {
	if !p.Can(authz.ActionBlockCreate) || !p.CanAccessProvider(providerID) {
		return nil, ErrForbidden
	}
	if !to.After(from) {
		return nil, ErrInvalidInput
	}
	if to.Sub(from) > 366*24*time.Hour || len(reason) > 500 {
		return nil, fmt.Errorf("%w: block is limited to 366 days and reason to 500 characters", ErrInvalidInput)
	}
	var out Block
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		if err := LockProvider(ctx, tx, p.OrganizationID, providerID); err != nil {
			return err
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM professional WHERE id=$1 AND organization_id=$2)`, providerID, p.OrganizationID).Scan(&ok); err != nil || !ok {
			return ErrNotFound
		}
		var blockID int64
		if err := tx.QueryRow(ctx, `INSERT INTO block(organization_id, provider_id, during, reason, created_by)
			VALUES ($1,$2,tstzrange($3,$4,'[)'),$5,$6) RETURNING id`,
			p.OrganizationID, providerID, from, to, nullIfEmpty(reason), p.UserID).Scan(&blockID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO occupancy(organization_id, provider_id, during, kind, block_id)
			VALUES ($1,$2,tstzrange($3,$4,'[)'),'block',$5)`, p.OrganizationID, providerID, from, to, blockID); err != nil {
			return err
		}
		out = Block{ID: blockID, OrgID: p.OrganizationID, ProviderID: providerID, Start: from, End: to, Reason: reason}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: p.OrganizationID, ActorUserID: &p.UserID, ActorKind: "user",
			Action: "block.created", Entity: "block", EntityID: &blockID,
			After: map[string]any{"provider_id": providerID, "start_at": from.UTC(), "end_at": to.UTC(), "reason": reason},
		})
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// CreateGlobalBlock blocks every provider in the organization (admin only).
func (s *Service) CreateGlobalBlock(ctx context.Context, p *authz.Principal, from, to time.Time, reason string) (int, error) {
	if p.Role != authz.RoleAdmin {
		return 0, ErrForbidden
	}
	if !to.After(from) {
		return 0, ErrInvalidInput
	}
	if to.Sub(from) > 366*24*time.Hour || len(reason) > 500 {
		return 0, fmt.Errorf("%w: block is limited to 366 days and reason to 500 characters", ErrInvalidInput)
	}
	count := 0
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgExclusive(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM professional WHERE organization_id=$1 ORDER BY id`, p.OrganizationID)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if err := LockProvidersAscending(ctx, tx, p.OrganizationID, ids); err != nil {
			return err
		}
		for _, id := range ids {
			var blockID int64
			if err := tx.QueryRow(ctx, `INSERT INTO block(organization_id, provider_id, during, reason, created_by)
				VALUES ($1,$2,tstzrange($3,$4,'[)'),$5,$6) RETURNING id`,
				p.OrganizationID, id, from, to, nullIfEmpty(reason), p.UserID).Scan(&blockID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO occupancy(organization_id, provider_id, during, kind, block_id)
				VALUES ($1,$2,tstzrange($3,$4,'[)'),'block',$5)`, p.OrganizationID, id, from, to, blockID); err != nil {
				return err
			}
			count++
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: p.OrganizationID, ActorUserID: &p.UserID, ActorKind: "user",
			Action: "block.global_created", Entity: "block",
			After: map[string]any{"providers": count, "start_at": from.UTC(), "end_at": to.UTC(), "reason": reason},
		})
	})
	if err != nil {
		return 0, MapPGError(err)
	}
	return count, nil
}

// OrganizationSettings is the operational policy of the organization.
type OrganizationSettings struct {
	Timezone             string `json:"timezone"`
	Locale               string `json:"locale"`
	MinNoticeMinutes     int    `json:"min_notice_minutes"`
	MaxAdvanceDays       int    `json:"max_advance_days"`
	SlotIncrementMinutes int    `json:"slot_increment_minutes"`
	CancelWindowHours    int    `json:"cancel_window_hours"`
	RescheduleLimit      int    `json:"reschedule_limit"`
}

// Settings reads the organization policy (admin only).
func (s *Service) Settings(ctx context.Context, p *authz.Principal) (*OrganizationSettings, error) {
	if p == nil || !p.Can(authz.ActionSettingsManage) {
		return nil, ErrForbidden
	}
	var out OrganizationSettings
	if err := s.DB.Pool.QueryRow(ctx, `
		SELECT timezone, locale, min_notice_minutes, max_advance_days,
		       slot_increment_minutes, cancel_window_hours, reschedule_limit
		  FROM organization WHERE id=$1`, p.OrganizationID).
		Scan(&out.Timezone, &out.Locale, &out.MinNoticeMinutes, &out.MaxAdvanceDays,
			&out.SlotIncrementMinutes, &out.CancelWindowHours, &out.RescheduleLimit); err != nil {
		return nil, asNotFound(err)
	}
	return &out, nil
}

// SettingsPatch is a partial policy update; nil fields are unchanged.
type SettingsPatch struct {
	Timezone             *string `json:"timezone"`
	Locale               *string `json:"locale"`
	MinNoticeMinutes     *int    `json:"min_notice_minutes"`
	MaxAdvanceDays       *int    `json:"max_advance_days"`
	SlotIncrementMinutes *int    `json:"slot_increment_minutes"`
	CancelWindowHours    *int    `json:"cancel_window_hours"`
	RescheduleLimit      *int    `json:"reschedule_limit"`
}

// UpdateSettings validates and applies a partial policy update (admin only).
func (s *Service) UpdateSettings(ctx context.Context, p *authz.Principal, patch SettingsPatch) (*OrganizationSettings, error) {
	if p == nil || !p.Can(authz.ActionSettingsManage) {
		return nil, ErrForbidden
	}
	if patch.Timezone != nil {
		if len(*patch.Timezone) > 64 {
			return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
		}
		if _, err := time.LoadLocation(*patch.Timezone); err != nil {
			return nil, fmt.Errorf("%w: invalid IANA timezone", ErrInvalidInput)
		}
	}
	if patch.Locale != nil && *patch.Locale != "pt-BR" && *patch.Locale != "en" {
		return nil, fmt.Errorf("%w: locale must be pt-BR or en", ErrInvalidInput)
	}
	bounds := []struct {
		v        *int
		min, max int
	}{
		{patch.MinNoticeMinutes, 0, 43200},
		{patch.MaxAdvanceDays, 1, 3650},
		{patch.SlotIncrementMinutes, 5, 1440},
		{patch.CancelWindowHours, 0, 8760},
		{patch.RescheduleLimit, 0, 100},
	}
	for _, b := range bounds {
		if b.v != nil && (*b.v < b.min || *b.v > b.max) {
			return nil, fmt.Errorf("%w: value out of range %d-%d", ErrInvalidInput, b.min, b.max)
		}
	}
	var out OrganizationSettings
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			UPDATE organization SET
			  timezone = COALESCE($2, timezone),
			  locale = COALESCE($3, locale),
			  min_notice_minutes = COALESCE($4, min_notice_minutes),
			  max_advance_days = COALESCE($5, max_advance_days),
			  slot_increment_minutes = COALESCE($6, slot_increment_minutes),
			  cancel_window_hours = COALESCE($7, cancel_window_hours),
			  reschedule_limit = COALESCE($8, reschedule_limit),
			  updated_at = now()
			 WHERE id=$1
			RETURNING timezone, locale, min_notice_minutes, max_advance_days,
			          slot_increment_minutes, cancel_window_hours, reschedule_limit`,
			p.OrganizationID, patch.Timezone, patch.Locale, patch.MinNoticeMinutes, patch.MaxAdvanceDays,
			patch.SlotIncrementMinutes, patch.CancelWindowHours, patch.RescheduleLimit).
			Scan(&out.Timezone, &out.Locale, &out.MinNoticeMinutes, &out.MaxAdvanceDays,
				&out.SlotIncrementMinutes, &out.CancelWindowHours, &out.RescheduleLimit)
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

func (s *Service) WorkerAgeSeconds(ctx context.Context) (float64, error) {
	var age float64
	err := s.DB.Pool.QueryRow(ctx, `
		SELECT COALESCE(EXTRACT(EPOCH FROM (now() - max(last_seen_at))), -1)::float8
		  FROM worker_heartbeat`).Scan(&age)
	return age, err
}

// ProcessOutboxOnce is exposed for tests and a future worker command.
func (s *Service) ProcessOutboxOnce(ctx context.Context, w *notifications.Worker, workerID string) (string, error) {
	return w.ProcessOnce(ctx, workerID)
}

// CountActiveBookings reports confirmed bookings for diagnostics/tests.
func (s *Service) CountActiveBookings(ctx context.Context, orgID int64) (int64, error) {
	var n int64
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "admin"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM booking WHERE organization_id=$1 AND status='confirmed'`, orgID).Scan(&n)
	})
	return n, err
}

// asNotFound normalizes pgx no-rows.
func asNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
