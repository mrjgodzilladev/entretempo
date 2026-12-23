package scheduling

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"appointmenthub.local/app/internal/audit"
	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/database"
	"appointmenthub.local/app/internal/notifications"
)

var (
	ErrConflict          = errors.New("booking conflict")
	ErrIdempotencyReuse  = errors.New("idempotency key reused with a different payload")
	ErrRetry             = errors.New("retryable transaction error")
	ErrLockTimeout       = errors.New("lock timeout")
	ErrCancelWindow      = errors.New("cancellation window passed")
	ErrForbidden         = errors.New("forbidden")
	ErrNotFound          = errors.New("not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnavailable       = errors.New("database unavailable")
	ErrRescheduleLimit   = errors.New("reschedule limit reached")
	ErrInvalidTransition = errors.New("invalid booking state transition")
)

// Service is the booking application service.
type Service struct {
	DB     *database.DB
	Engine *Engine
	Now    func() time.Time
}

// NewService builds the booking service.
func NewService(db *database.DB) *Service {
	return &Service{DB: db, Engine: NewEngine(), Now: time.Now}
}

// Booking is the domain view returned to callers.
type Booking struct {
	ID               int64     `json:"id"`
	OrganizationID   int64     `json:"organization_id"`
	ProviderID       int64     `json:"provider_id"`
	ServiceID        int64     `json:"service_id"`
	CustomerID       int64     `json:"customer_id"`
	StartAt          time.Time `json:"start_at"`
	EndAt            time.Time `json:"end_at"`
	Status           string    `json:"status"`
	Version          int       `json:"version"`
	ProviderTimezone string    `json:"provider_timezone"`
}

// Actor identifies who performs a transition.
type Actor struct {
	Principal      *authz.Principal
	TokenRaw       string
	OrgID          int64
	RequestID      string
	IP             string
	IdempotencyKey string
}

func (a Actor) role() string {
	if a.Principal == nil {
		return "public"
	}
	return string(a.Principal.Role)
}

func (a Actor) providerScope() *int64 {
	if a.Principal == nil {
		return nil
	}
	return a.Principal.ProviderID
}

func (a Actor) userID() *int64 {
	if a.Principal == nil {
		return nil
	}
	return &a.Principal.UserID
}

// CreateInput is a booking creation request.
type CreateInput struct {
	OrgID          int64
	ProviderID     int64
	ServiceID      int64
	Start          time.Time
	CustomerName   string
	CustomerEmail  string
	CustomerPhone  string
	Notes          string
	Source         string
	CreatedBy      *int64
	Role           string
	ProviderScope  *int64
	IdempotencyKey string
	RequestHash    string
}

// CreateResult carries the booking and (only on first creation) the manage token.
type CreateResult struct {
	Booking     Booking `json:"booking"`
	ManageToken string  `json:"manage_token,omitempty"`
	Replayed    bool    `json:"replayed"`
}

// Create books a slot transactionally. Availability is revalidated at commit.
func (s *Service) Create(ctx context.Context, in CreateInput) (*CreateResult, error) {
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	if in.CustomerName == "" || len(in.CustomerName) > 200 {
		return nil, fmt.Errorf("%w: customer name must have 1-200 characters", ErrInvalidInput)
	}
	addr, err := mail.ParseAddress(in.CustomerEmail)
	if err != nil || len(in.CustomerEmail) > 254 {
		return nil, fmt.Errorf("%w: valid customer email required", ErrInvalidInput)
	}
	in.CustomerEmail = strings.ToLower(addr.Address)
	if len(in.CustomerPhone) > 40 {
		return nil, fmt.Errorf("%w: customer phone is too long", ErrInvalidInput)
	}
	if len(in.Notes) > 2000 {
		return nil, fmt.Errorf("%w: notes are too long", ErrInvalidInput)
	}
	if in.Start.IsZero() {
		return nil, fmt.Errorf("%w: start is required", ErrInvalidInput)
	}
	if in.IdempotencyKey == "" || len(in.IdempotencyKey) > 200 || in.RequestHash == "" {
		return nil, fmt.Errorf("%w: idempotency key and request hash required", ErrInvalidInput)
	}
	if strings.ContainsFunc(in.IdempotencyKey, unicode.IsControl) {
		return nil, fmt.Errorf("%w: idempotency key contains control characters", ErrInvalidInput)
	}
	if in.Source == "" {
		in.Source = "public"
	}
	role := in.Role
	if role == "" {
		role = "public"
	}
	now := s.Now()

	var result CreateResult
	err = s.DB.InTx(ctx, database.TenantContext{OrganizationID: in.OrgID, Role: role, ProviderID: in.ProviderScope}, func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, in.OrgID); err != nil {
			return err
		}
		if err := LockProvider(ctx, tx, in.OrgID, in.ProviderID); err != nil {
			return err
		}

		tz, active, err := loadProvider(ctx, tx, in.OrgID, in.ProviderID)
		if err != nil {
			return err
		}
		if !active {
			return ErrInactive
		}
		svc, err := loadService(ctx, tx, in.OrgID, in.ServiceID)
		if err != nil {
			return err
		}
		if !svc.Active {
			return ErrInactive
		}
		var offered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service_provider WHERE service_id=$1 AND provider_id=$2)`,
			in.ServiceID, in.ProviderID).Scan(&offered); err != nil {
			return err
		}
		if !offered {
			return fmt.Errorf("%w: service is not offered by provider", ErrInvalidInput)
		}
		resourceIDs, err := requiredResourceIDs(ctx, tx, in.OrgID, in.ServiceID)
		if err != nil {
			return err
		}
		if err := LockResourcesAscending(ctx, tx, in.OrgID, resourceIDs); err != nil {
			return err
		}

		// Idempotency is checked before availability: a replay of a committed
		// booking will find its own occupancy and must still return the original.
		tag, err := tx.Exec(ctx, `
			INSERT INTO idempotency_key(organization_id, scope, key, request_hash)
			VALUES ($1, 'booking:create', $2, $3)
			ON CONFLICT DO NOTHING`, in.OrgID, in.IdempotencyKey, in.RequestHash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var hash string
			var bookingID *int64
			if err := tx.QueryRow(ctx, `
				SELECT request_hash, booking_id FROM idempotency_key
				 WHERE organization_id=$1 AND scope='booking:create' AND key=$2`,
				in.OrgID, in.IdempotencyKey).Scan(&hash, &bookingID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					// The conflicting transaction disappeared; the caller may retry.
					return ErrRetry
				}
				return fmt.Errorf("idempotency lookup: %w", err)
			}
			if hash != in.RequestHash {
				return ErrIdempotencyReuse
			}
			if bookingID == nil {
				return ErrRetry
			}
			b, err := loadBooking(ctx, tx, in.OrgID, *bookingID)
			if err != nil {
				return err
			}
			result = CreateResult{Booking: *b, Replayed: true}
			return nil
		}

		if err := s.validateSlot(ctx, tx, in.OrgID, in.ProviderID, in.ServiceID, in.Start, nil, now); err != nil {
			return err
		}

		customerID, err := upsertCustomer(ctx, tx, in)
		if err != nil {
			return err
		}

		end := in.Start.Add(time.Duration(svc.Duration) * time.Minute)
		occupiedStart := in.Start.Add(-time.Duration(svc.BufferBefore) * time.Minute)
		occupiedEnd := end.Add(time.Duration(svc.BufferAfter) * time.Minute)
		if err := tx.QueryRow(ctx, `
			INSERT INTO booking(organization_id, provider_id, service_id, customer_id, start_at, end_at,
			                    occupied, source, created_by, notes, provider_timezone_snapshot)
			VALUES ($1,$2,$3,$4,$5,$6,tstzrange($7,$8,'[)'),$9,$10,$11,$12)
			RETURNING id`,
			in.OrgID, in.ProviderID, in.ServiceID, customerID, in.Start, end,
			occupiedStart, occupiedEnd,
			in.Source, in.CreatedBy, nullIfEmpty(in.Notes), tz).Scan(&result.Booking.ID); err != nil {
			return err
		}
		result.Booking = Booking{
			ID: result.Booking.ID, OrganizationID: in.OrgID, ProviderID: in.ProviderID,
			ServiceID: in.ServiceID, CustomerID: customerID, StartAt: in.Start.UTC(), EndAt: end.UTC(),
			Status: "confirmed", Version: 1, ProviderTimezone: tz,
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO occupancy(organization_id, provider_id, during, kind, booking_id)
			VALUES ($1,$2,tstzrange($3,$4,'[)'),'booking',$5)`,
			in.OrgID, in.ProviderID, occupiedStart, occupiedEnd, result.Booking.ID); err != nil {
			return err
		}
		for _, resourceID := range resourceIDs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO resource_occupancy(organization_id, resource_id, during, booking_id)
				VALUES ($1,$2,tstzrange($3,$4,'[)'),$5)`,
				in.OrgID, resourceID, occupiedStart, occupiedEnd, result.Booking.ID); err != nil {
				return err
			}
		}

		raw, err := createBookingToken(ctx, tx, in.OrgID, result.Booking.ID, TokenScopeManage, now.Add(30*24*time.Hour))
		if err != nil {
			return err
		}
		result.ManageToken = raw

		version := result.Booking.Version
		bookingID := result.Booking.ID
		if err := notifications.Enqueue(ctx, tx, notifications.Message{
			OrganizationID: in.OrgID,
			DedupeKey:      fmt.Sprintf("booking:%d:confirmed:v%d", bookingID, version),
			Kind:           "booking.confirmed",
			Recipient:      in.CustomerEmail,
			BookingID:      &bookingID,
			BookingVersion: &version,
			Payload: map[string]any{
				"booking_id":        bookingID,
				"start_at":          in.Start.UTC().Format(time.RFC3339),
				"end_at":            end.UTC().Format(time.RFC3339),
				"provider_timezone": tz,
				"service":           svc.Name,
			},
		}); err != nil {
			return err
		}

		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: in.OrgID, ActorUserID: in.CreatedBy,
			ActorKind: actorKind(in.Source), Action: "booking.confirmed",
			Entity: "booking", EntityID: &bookingID, RequestID: "",
			IP:    "",
			After: map[string]any{"provider_id": in.ProviderID, "start_at": in.Start.UTC(), "end_at": end.UTC(), "status": "confirmed"},
		}); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE idempotency_key SET booking_id=$1, response_status=201
			 WHERE organization_id=$2 AND scope='booking:create' AND key=$3`,
			bookingID, in.OrgID, in.IdempotencyKey); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &result, nil
}

// Cancel cancels a booking by admin/reception/professional or by manage token.
func (s *Service) Cancel(ctx context.Context, a Actor, bookingID int64, reason string) (*Booking, error) {
	if len(reason) > 500 {
		return nil, fmt.Errorf("%w: reason is too long", ErrInvalidInput)
	}
	var out Booking
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: a.OrgID, Role: a.role(), ProviderID: a.providerScope()}, func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, a.OrgID); err != nil {
			return err
		}
		var providerID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id FROM booking WHERE id=$1 AND organization_id=$2`, bookingID, a.OrgID).Scan(&providerID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if err := LockProvider(ctx, tx, a.OrgID, providerID); err != nil {
			return err
		}
		var status string
		var start time.Time
		if err := tx.QueryRow(ctx, `SELECT provider_id, status, start_at FROM booking WHERE id=$1 FOR UPDATE`, bookingID).
			Scan(&providerID, &status, &start); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if a.Principal != nil {
			if !a.Principal.Can(authz.ActionBookingCancel) || !a.Principal.CanAccessProvider(providerID) {
				return ErrForbidden
			}
		} else if err := requireTokenForState(ctx, tx, a.OrgID, bookingID, a.TokenRaw, status); err != nil {
			return err
		}
		b, err := loadBooking(ctx, tx, a.OrgID, bookingID)
		if err != nil {
			return err
		}
		if status != "confirmed" {
			out = *b
			return nil
		}
		if a.Principal == nil {
			var window int
			if err := tx.QueryRow(ctx, `SELECT cancel_window_hours FROM organization WHERE id=$1`, a.OrgID).Scan(&window); err != nil {
				return err
			}
			if s.Now().After(start.Add(-time.Duration(window) * time.Hour)) {
				return ErrCancelWindow
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE booking SET status='cancelled', version=version+1, cancelled_at=now(),
			                   cancellation_reason=$2, updated_at=now()
			 WHERE id=$1 AND status='confirmed'`, bookingID, nullIfEmpty(reason)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE occupancy SET released_at=now() WHERE booking_id=$1 AND released_at IS NULL`, bookingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE resource_occupancy SET released_at=now() WHERE booking_id=$1 AND released_at IS NULL`, bookingID); err != nil {
			return err
		}
		if err := revokeBookingTokens(ctx, tx, bookingID, true); err != nil {
			return err
		}
		b, err = loadBooking(ctx, tx, a.OrgID, bookingID)
		if err != nil {
			return err
		}
		version := b.Version
		if err := notifications.Enqueue(ctx, tx, notifications.Message{
			OrganizationID: a.OrgID, DedupeKey: fmt.Sprintf("booking:%d:cancelled:v%d", bookingID, version),
			Kind: "booking.cancelled", Recipient: "", BookingID: &bookingID, BookingVersion: &version,
			Payload: map[string]any{"booking_id": bookingID, "start_at": b.StartAt.UTC().Format(time.RFC3339)},
		}); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: a.OrgID, ActorUserID: a.userID(), ActorKind: actorKind(a.role()),
			Action: "booking.cancelled", Entity: "booking", EntityID: &bookingID, RequestID: a.RequestID, IP: a.IP,
			Before: map[string]any{"status": "confirmed"}, After: map[string]any{"status": "cancelled", "reason": reason},
		}); err != nil {
			return err
		}
		out = *b
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// HistoryEvent is one audit entry of a booking, safe for staff and token
// holders (no IP, no request id, no user identifiers).
type HistoryEvent struct {
	ID        int64           `json:"id"`
	Action    string          `json:"action"`
	ActorKind string          `json:"actor_kind"`
	Before    json.RawMessage `json:"before,omitempty"`
	After     json.RawMessage `json:"after,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

func scanHistory(ctx context.Context, q database.Querier, orgID, bookingID int64) ([]HistoryEvent, error) {
	out := []HistoryEvent{}
	rows, err := q.Query(ctx, `
		SELECT id, action, actor_kind, before, after, created_at
		  FROM audit_log
		 WHERE organization_id=$1 AND entity='booking' AND entity_id=$2
		 ORDER BY id`, orgID, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e HistoryEvent
		var before, after []byte
		if err := rows.Scan(&e.ID, &e.Action, &e.ActorKind, &before, &after, &e.CreatedAt); err != nil {
			return nil, err
		}
		if len(before) > 0 {
			e.Before = json.RawMessage(before)
		}
		if len(after) > 0 {
			e.After = json.RawMessage(after)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// History returns the audit trail of a booking for a staff principal.
func (s *Service) History(ctx context.Context, p *authz.Principal, bookingID int64) ([]HistoryEvent, error) {
	if p == nil || !p.Can(authz.ActionBookingRead) {
		return nil, ErrForbidden
	}
	var out []HistoryEvent
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		var providerID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id FROM booking WHERE id=$1 AND organization_id=$2`,
			bookingID, p.OrganizationID).Scan(&providerID); err != nil {
			return asNotFound(err)
		}
		if !p.CanAccessProvider(providerID) {
			return ErrForbidden
		}
		var err error
		out, err = scanHistory(ctx, tx, p.OrganizationID, bookingID)
		return err
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return out, nil
}

// HistoryByToken returns the audit trail for the holder of a valid manage token.
func (s *Service) HistoryByToken(ctx context.Context, orgID int64, raw string) ([]HistoryEvent, error) {
	var out []HistoryEvent
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		var bookingID int64
		if err := tx.QueryRow(ctx, `
			SELECT booking_id FROM booking_token
			 WHERE token_hash=$1 AND organization_id=$2
			   AND revoked_at IS NULL AND used_at IS NULL AND expires_at > now()`,
			hashBookingToken(raw), orgID).Scan(&bookingID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidToken
			}
			return err
		}
		var err error
		out, err = scanHistory(ctx, tx, orgID, bookingID)
		return err
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return out, nil
}

// closeBooking applies a terminal staff transition (completed or no_show).
// It is idempotent for the same target state, requires the appointment to have
// started, and keeps the occupancy ledger untouched: the slot was consumed.
func (s *Service) closeBooking(ctx context.Context, p *authz.Principal, bookingID int64, target, reason string) (*Booking, error) {
	if p == nil || !p.Can(authz.ActionBookingComplete) {
		return nil, ErrForbidden
	}
	now := s.Now()
	var out Booking
	err := s.DB.InTx(ctx, tenantFor(p), func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		var providerID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id FROM booking WHERE id=$1 AND organization_id=$2`,
			bookingID, p.OrganizationID).Scan(&providerID); err != nil {
			return asNotFound(err)
		}
		if !p.CanAccessProvider(providerID) {
			return ErrForbidden
		}
		if err := LockProvider(ctx, tx, p.OrganizationID, providerID); err != nil {
			return err
		}
		var status string
		var start time.Time
		if err := tx.QueryRow(ctx, `SELECT status, start_at FROM booking WHERE id=$1 FOR UPDATE`, bookingID).
			Scan(&status, &start); err != nil {
			return asNotFound(err)
		}
		if status == target {
			b, err := loadBooking(ctx, tx, p.OrganizationID, bookingID)
			if err != nil {
				return err
			}
			out = *b
			return nil
		}
		if status != "confirmed" {
			return fmt.Errorf("%w: booking is %s", ErrInvalidTransition, status)
		}
		if now.Before(start) {
			return fmt.Errorf("%w: cannot close a booking before its start", ErrInvalidInput)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE booking SET status=$2, version=version+1, updated_at=now()
			 WHERE id=$1 AND status='confirmed'`, bookingID, target); err != nil {
			return err
		}
		b, err := loadBooking(ctx, tx, p.OrganizationID, bookingID)
		if err != nil {
			return err
		}
		version := b.Version
		if err := notifications.Enqueue(ctx, tx, notifications.Message{
			OrganizationID: p.OrganizationID, DedupeKey: fmt.Sprintf("booking:%d:%s:v%d", bookingID, target, version),
			Kind: "booking." + target, BookingID: &bookingID, BookingVersion: &version,
			Payload: map[string]any{"booking_id": bookingID, "start_at": b.StartAt.UTC().Format(time.RFC3339)},
		}); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: p.OrganizationID, ActorUserID: &p.UserID, ActorKind: "user",
			Action: "booking." + target, Entity: "booking", EntityID: &bookingID,
			Before: map[string]any{"status": "confirmed"},
			After:  map[string]any{"status": target, "reason": reason},
		}); err != nil {
			return err
		}
		out = *b
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// Complete marks a started booking as completed.
func (s *Service) Complete(ctx context.Context, p *authz.Principal, bookingID int64, reason string) (*Booking, error) {
	return s.closeBooking(ctx, p, bookingID, "completed", reason)
}

// NoShow marks a started booking as a no-show.
func (s *Service) NoShow(ctx context.Context, p *authz.Principal, bookingID int64, reason string) (*Booking, error) {
	return s.closeBooking(ctx, p, bookingID, "no_show", reason)
}

// RescheduleResult returns the updated booking and, for token flows, the rotated link.
type RescheduleResult struct {
	Booking     Booking `json:"booking"`
	ManageToken string  `json:"manage_token,omitempty"`
	Replayed    bool    `json:"replayed,omitempty"`
}

// Reschedule moves a booking to another slot, preserving the original on conflict.
// Token flows accept an Idempotency-Key: retrying a committed operation recovers
// the booking and receives a fresh manage token instead of losing access.
func (s *Service) Reschedule(ctx context.Context, a Actor, bookingID int64, newStart time.Time, reason string) (*RescheduleResult, error) {
	if len(reason) > 500 {
		return nil, fmt.Errorf("%w: reason is too long", ErrInvalidInput)
	}
	if newStart.IsZero() {
		return nil, fmt.Errorf("%w: start is required", ErrInvalidInput)
	}
	now := s.Now()
	var out RescheduleResult
	var actorTokenHash []byte
	if a.TokenRaw != "" {
		actorTokenHash = hashBookingToken(a.TokenRaw)
	}
	requestHash := rescheduleRequestHash(a.OrgID, bookingID, newStart)
	keyed := a.IdempotencyKey != ""

	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: a.OrgID, Role: a.role(), ProviderID: a.providerScope()}, func(tx pgx.Tx) error {
		if err := LockOrgShared(ctx, tx, a.OrgID); err != nil {
			return err
		}
		var providerID, serviceID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id, service_id FROM booking WHERE id=$1 AND organization_id=$2`, bookingID, a.OrgID).
			Scan(&providerID, &serviceID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if err := LockProvider(ctx, tx, a.OrgID, providerID); err != nil {
			return err
		}
		resourceIDs, err := requiredResourceIDs(ctx, tx, a.OrgID, serviceID)
		if err != nil {
			return err
		}
		if err := LockResourcesAscending(ctx, tx, a.OrgID, resourceIDs); err != nil {
			return err
		}
		var status string
		var rescheduleCount int
		if err := tx.QueryRow(ctx, `SELECT provider_id, service_id, status, reschedule_count FROM booking WHERE id=$1 FOR UPDATE`, bookingID).
			Scan(&providerID, &serviceID, &status, &rescheduleCount); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		// Transactional, scoped idempotency record. Inserted before authorization:
		// any later failure rolls the record back too.
		if keyed {
			tag, err := tx.Exec(ctx, `
				INSERT INTO idempotency_key(organization_id, scope, key, request_hash, booking_id, actor_token_hash)
				VALUES ($1,'booking:reschedule',$2,$3,$4,$5)
				ON CONFLICT DO NOTHING`, a.OrgID, a.IdempotencyKey, requestHash, bookingID, actorTokenHash)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				var storedHash string
				var storedBooking *int64
				var storedToken []byte
				var responseBody []byte
				var completedAt *time.Time
				if err := tx.QueryRow(ctx, `
					SELECT request_hash, booking_id, actor_token_hash, response_body, completed_at
					  FROM idempotency_key
					 WHERE organization_id=$1 AND scope='booking:reschedule' AND key=$2`,
					a.OrgID, a.IdempotencyKey).
					Scan(&storedHash, &storedBooking, &storedToken, &responseBody, &completedAt); err != nil {
					if errors.Is(err, pgx.ErrNoRows) {
						return ErrRetry
					}
					return err
				}
				if storedHash != requestHash || storedBooking == nil || *storedBooking != bookingID {
					return ErrIdempotencyReuse
				}
				if a.Principal == nil {
					// Only the holder of the token that performed the operation
					// may recover it. The token may be revoked at this point.
					if !bytes.Equal(storedToken, actorTokenHash) {
						return ErrInvalidToken
					}
					var belongs bool
					if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM booking_token
						WHERE token_hash=$1 AND booking_id=$2 AND organization_id=$3)`,
						actorTokenHash, bookingID, a.OrgID).Scan(&belongs); err != nil {
						return err
					}
					if !belongs {
						return ErrInvalidToken
					}
				} else if len(storedToken) != 0 {
					return ErrIdempotencyReuse
				}
				b, err := loadBooking(ctx, tx, a.OrgID, bookingID)
				if err != nil {
					return err
				}
				out.Booking = *b
				out.Replayed = true
				var meta struct {
					Rotated bool `json:"rotated"`
				}
				if len(responseBody) > 0 {
					_ = json.Unmarshal(responseBody, &meta)
				}
				if a.Principal == nil && meta.Rotated {
					// Recovery issues a fresh credential; it never revives the old one.
					if err := revokeBookingTokens(ctx, tx, bookingID, false); err != nil {
						return err
					}
					raw, err := createBookingToken(ctx, tx, a.OrgID, bookingID, TokenScopeManage, now.Add(30*24*time.Hour))
					if err != nil {
						return err
					}
					out.ManageToken = raw
				}
				return audit.Record(ctx, tx, audit.Event{
					OrganizationID: a.OrgID, ActorUserID: a.userID(), ActorKind: actorKind(a.role()),
					Action: "booking.reschedule_recovered", Entity: "booking", EntityID: &bookingID,
					RequestID: a.RequestID, IP: a.IP,
					After: map[string]any{"replayed": true, "token_issued": out.ManageToken != ""},
				})
			}
		}

		if a.Principal != nil {
			if !a.Principal.Can(authz.ActionBookingReschedule) || !a.Principal.CanAccessProvider(providerID) {
				return ErrForbidden
			}
		} else if err := requireTokenForState(ctx, tx, a.OrgID, bookingID, a.TokenRaw, status); err != nil {
			return err
		}
		if status != "confirmed" {
			return fmt.Errorf("%w: booking is %s", ErrInvalidInput, status)
		}
		current, err := loadBooking(ctx, tx, a.OrgID, bookingID)
		if err != nil {
			return err
		}
		if current.StartAt.Equal(newStart) {
			out.Booking = *current
			if keyed {
				return finalizeOperation(ctx, tx, a.OrgID, "booking:reschedule", a.IdempotencyKey,
					http.StatusOK, map[string]any{"rotated": false, "start_at": current.StartAt})
			}
			return nil
		}

		// The customer limit applies to token (public) flows only. Staff moves are
		// authorized, audited and do not consume the customer's allowance.
		consumeLimit := 0
		if a.Principal == nil {
			var limit int
			if err := tx.QueryRow(ctx, `SELECT reschedule_limit FROM organization WHERE id=$1`, a.OrgID).Scan(&limit); err != nil {
				return err
			}
			if rescheduleCount >= limit {
				return ErrRescheduleLimit
			}
			consumeLimit = 1
		}

		if err := s.validateSlot(ctx, tx, a.OrgID, providerID, serviceID, newStart, &bookingID, now); err != nil {
			return err
		}
		svc, err := loadService(ctx, tx, a.OrgID, serviceID)
		if err != nil {
			return err
		}
		tz, _, err := loadProvider(ctx, tx, a.OrgID, providerID)
		if err != nil {
			return err
		}
		end := newStart.Add(time.Duration(svc.Duration) * time.Minute)
		newOccupied := Interval{
			Start: newStart.Add(-time.Duration(svc.BufferBefore) * time.Minute),
			End:   end.Add(time.Duration(svc.BufferAfter) * time.Minute),
		}
		if _, err := tx.Exec(ctx, `
			UPDATE occupancy SET during=tstzrange($2,$3,'[)')
			 WHERE booking_id=$1 AND released_at IS NULL`, bookingID, newOccupied.Start, newOccupied.End); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE booking SET start_at=$2, end_at=$3, occupied=tstzrange($4,$5,'[)'),
			                   version=version+1, updated_at=now(), provider_timezone_snapshot=$6,
			                   reschedule_count=reschedule_count+$7
			 WHERE id=$1`, bookingID, newStart, end, newOccupied.Start, newOccupied.End, tz, consumeLimit); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM resource_occupancy WHERE booking_id=$1 AND released_at IS NULL`, bookingID); err != nil {
			return err
		}
		for _, resourceID := range resourceIDs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO resource_occupancy(organization_id, resource_id, during, booking_id)
				VALUES ($1,$2,tstzrange($3,$4,'[)'),$5)`,
				a.OrgID, resourceID, newOccupied.Start, newOccupied.End, bookingID); err != nil {
				return err
			}
		}
		b, err := loadBooking(ctx, tx, a.OrgID, bookingID)
		if err != nil {
			return err
		}
		if a.Principal == nil {
			if err := revokeBookingTokens(ctx, tx, bookingID, false); err != nil {
				return err
			}
			raw, err := createBookingToken(ctx, tx, a.OrgID, bookingID, TokenScopeManage, now.Add(30*24*time.Hour))
			if err != nil {
				return err
			}
			out.ManageToken = raw
		}
		version := b.Version
		if err := notifications.Enqueue(ctx, tx, notifications.Message{
			OrganizationID: a.OrgID, DedupeKey: fmt.Sprintf("booking:%d:rescheduled:v%d", bookingID, version),
			Kind: "booking.rescheduled", BookingID: &bookingID, BookingVersion: &version,
			Payload: map[string]any{"booking_id": bookingID, "start_at": b.StartAt.UTC().Format(time.RFC3339), "provider_timezone": tz},
		}); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: a.OrgID, ActorUserID: a.userID(), ActorKind: actorKind(a.role()),
			Action: "booking.rescheduled", Entity: "booking", EntityID: &bookingID, RequestID: a.RequestID, IP: a.IP,
			Before: map[string]any{"start_at": current.StartAt, "end_at": current.EndAt},
			After:  map[string]any{"start_at": newStart.UTC(), "end_at": end.UTC(), "reason": reason},
		}); err != nil {
			return err
		}
		if keyed {
			if err := finalizeOperation(ctx, tx, a.OrgID, "booking:reschedule", a.IdempotencyKey,
				http.StatusOK, map[string]any{"rotated": a.Principal == nil, "start_at": newStart}); err != nil {
				return err
			}
		}
		out.Booking = *b
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// rescheduleRequestHash is the canonical intent of a reschedule. It is computed
// server-side; the client never supplies it.
func rescheduleRequestHash(orgID, bookingID int64, start time.Time) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s", orgID, bookingID, start.UTC().Format(time.RFC3339Nano))))
	return hex.EncodeToString(sum[:])
}

// finalizeOperation completes an idempotency record with its stored response.
func finalizeOperation(ctx context.Context, tx pgx.Tx, orgID int64, scope, key string, status int, body map[string]any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE idempotency_key SET response_status=$4, response_body=$5, completed_at=now()
		 WHERE organization_id=$1 AND scope=$2 AND key=$3`, orgID, scope, key, status, raw)
	return err
}

// Transfer moves a booking to another provider (multi-provider, exclusive org lock).
func (s *Service) Transfer(ctx context.Context, p *authz.Principal, bookingID, targetProviderID int64, reason string) (*Booking, error) {
	if p == nil || p.Role == authz.RoleProfessional {
		return nil, ErrForbidden
	}
	if !p.Can(authz.ActionBookingReschedule) || !p.CanAccessProvider(targetProviderID) {
		return nil, ErrForbidden
	}
	now := s.Now()
	var out Booking
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: p.OrganizationID, Role: string(p.Role), ProviderID: p.ProviderID}, func(tx pgx.Tx) error {
		if err := LockOrgExclusive(ctx, tx, p.OrganizationID); err != nil {
			return err
		}
		var fromProvider, serviceID int64
		if err := tx.QueryRow(ctx, `SELECT provider_id, service_id FROM booking WHERE id=$1 AND organization_id=$2`, bookingID, p.OrganizationID).
			Scan(&fromProvider, &serviceID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if err := LockProvidersAscending(ctx, tx, p.OrganizationID, []int64{fromProvider, targetProviderID}); err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT provider_id, service_id, status FROM booking WHERE id=$1 FOR UPDATE`, bookingID).
			Scan(&fromProvider, &serviceID, &status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if status != "confirmed" {
			return fmt.Errorf("%w: booking is %s", ErrInvalidInput, status)
		}
		if fromProvider == targetProviderID {
			b, err := loadBooking(ctx, tx, p.OrganizationID, bookingID)
			if err != nil {
				return err
			}
			out = *b // no-op transfer
			return nil
		}
		tz, active, err := loadProvider(ctx, tx, p.OrganizationID, targetProviderID)
		if err != nil {
			return err
		}
		if !active {
			return ErrInactive
		}
		var offered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service_provider WHERE service_id=$1 AND provider_id=$2)`, serviceID, targetProviderID).Scan(&offered); err != nil {
			return err
		}
		if !offered {
			return fmt.Errorf("%w: service is not offered by target provider", ErrInvalidInput)
		}
		var startAt time.Time
		if err := tx.QueryRow(ctx, `SELECT start_at FROM booking WHERE id=$1`, bookingID).Scan(&startAt); err != nil {
			return err
		}
		if err := s.validateSlot(ctx, tx, p.OrganizationID, targetProviderID, serviceID, startAt, &bookingID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE occupancy SET provider_id=$2 WHERE booking_id=$1 AND released_at IS NULL`, bookingID, targetProviderID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE booking SET provider_id=$2, version=version+1, updated_at=now(), provider_timezone_snapshot=$3 WHERE id=$1`, bookingID, targetProviderID, tz); err != nil {
			return err
		}
		b, err := loadBooking(ctx, tx, p.OrganizationID, bookingID)
		if err != nil {
			return err
		}
		version := b.Version
		if err := notifications.Enqueue(ctx, tx, notifications.Message{
			OrganizationID: p.OrganizationID, DedupeKey: fmt.Sprintf("booking:%d:transferred:v%d", bookingID, version),
			Kind: "booking.rescheduled", BookingID: &bookingID, BookingVersion: &version,
			Payload: map[string]any{"booking_id": bookingID, "provider_id": targetProviderID},
		}); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: p.OrganizationID, ActorUserID: &p.UserID, ActorKind: "user",
			Action: "booking.transferred", Entity: "booking", EntityID: &bookingID,
			Before: map[string]any{"provider_id": fromProvider}, After: map[string]any{"provider_id": targetProviderID, "reason": reason},
		}); err != nil {
			return err
		}
		out = *b
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// GetByToken returns a booking for a manage link.
func (s *Service) GetByToken(ctx context.Context, orgID int64, raw string) (*Booking, error) {
	var out Booking
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		var bookingID int64
		if err := tx.QueryRow(ctx, `
			SELECT booking_id FROM booking_token
			 WHERE token_hash=$1 AND organization_id=$2
			   AND revoked_at IS NULL AND used_at IS NULL AND expires_at > now()`,
			hashBookingToken(raw), orgID).Scan(&bookingID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidToken
			}
			return err
		}
		b, err := loadBooking(ctx, tx, orgID, bookingID)
		if err != nil {
			return err
		}
		out = *b
		return nil
	})
	if err != nil {
		return nil, MapPGError(err)
	}
	return &out, nil
}

// BookingIDByToken resolves the booking of a manage link, including used or
// revoked tokens, so the caller can apply idempotent terminal transitions.
func (s *Service) BookingIDByToken(ctx context.Context, orgID int64, raw string) (int64, error) {
	var bookingID int64
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT booking_id FROM booking_token
			 WHERE token_hash=$1 AND organization_id=$2
			 ORDER BY (revoked_at IS NULL) DESC, id DESC LIMIT 1`,
			hashBookingToken(raw), orgID).Scan(&bookingID)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInvalidToken
		}
		return 0, err
	}
	return bookingID, nil
}

// --- helpers ---------------------------------------------------------------

type serviceInfo struct {
	Duration     int
	BufferBefore int
	BufferAfter  int
	Name         string
	Active       bool
}

func loadProvider(ctx context.Context, q database.Querier, orgID, providerID int64) (string, bool, error) {
	var tz string
	var active bool
	if err := q.QueryRow(ctx, `SELECT timezone, active FROM professional WHERE id=$1 AND organization_id=$2`, providerID, orgID).Scan(&tz, &active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, ErrProviderNotFound
		}
		return "", false, fmt.Errorf("load provider: %w", err)
	}
	return tz, active, nil
}

func loadService(ctx context.Context, q database.Querier, orgID, serviceID int64) (serviceInfo, error) {
	var s serviceInfo
	if err := q.QueryRow(ctx, `SELECT duration_minutes, buffer_before_minutes, buffer_after_minutes, name, active
		FROM service WHERE id=$1 AND organization_id=$2`, serviceID, orgID).
		Scan(&s.Duration, &s.BufferBefore, &s.BufferAfter, &s.Name, &s.Active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return s, ErrServiceNotFound
		}
		return s, fmt.Errorf("load service: %w", err)
	}
	return s, nil
}

func loadBooking(ctx context.Context, q database.Querier, orgID, bookingID int64) (*Booking, error) {
	var b Booking
	if err := q.QueryRow(ctx, `
		SELECT id, organization_id, provider_id, service_id, customer_id, start_at, end_at, status, version, provider_timezone_snapshot
		  FROM booking WHERE id=$1 AND organization_id=$2`, bookingID, orgID).
		Scan(&b.ID, &b.OrganizationID, &b.ProviderID, &b.ServiceID, &b.CustomerID, &b.StartAt, &b.EndAt, &b.Status, &b.Version, &b.ProviderTimezone); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load booking: %w", err)
	}
	b.StartAt = b.StartAt.UTC()
	b.EndAt = b.EndAt.UTC()
	return &b, nil
}

func (s *Service) validateSlot(ctx context.Context, q database.Querier, orgID, providerID, serviceID int64, start time.Time, exclude *int64, now time.Time) error {
	tz, active, err := loadProvider(ctx, q, orgID, providerID)
	if err != nil {
		return err
	}
	if !active {
		return ErrInactive
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return ErrInvalidInput
	}
	local := start.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	engine := &Engine{Now: func() time.Time { return now }}
	slots, err := engine.Slots(ctx, q, orgID, providerID, serviceID, day, day, exclude)
	if err != nil {
		return err
	}
	for _, sl := range slots {
		if sl.Start.Equal(start) {
			return nil
		}
	}
	return fmt.Errorf("%w: requested start is not an available slot", ErrConflict)
}

func upsertCustomer(ctx context.Context, tx pgx.Tx, in CreateInput) (int64, error) {
	var id int64
	var phone any
	if in.CustomerPhone != "" {
		phone = in.CustomerPhone
	}
	err := tx.QueryRow(ctx, `
		INSERT INTO customer(organization_id, name, email, phone)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (organization_id, email) WHERE email IS NOT NULL
		DO UPDATE SET name = EXCLUDED.name, phone = COALESCE(EXCLUDED.phone, customer.phone)
		RETURNING id`,
		in.OrgID, in.CustomerName, strings.ToLower(in.CustomerEmail), phone).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func requireTokenForState(ctx context.Context, tx pgx.Tx, orgID, bookingID int64, raw, status string) error {
	if _, err := validateBookingToken(ctx, tx, orgID, bookingID, raw, TokenScopeManage); err == nil {
		return nil
	}
	if status != "confirmed" {
		// Idempotent termination: the token that authorized the first transition
		// remains proof, without granting new access.
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM booking_token WHERE token_hash=$1 AND organization_id=$2 AND booking_id=$3)`,
			hashBookingToken(raw), orgID, bookingID).Scan(&exists); err == nil && exists {
			return nil
		}
	}
	return ErrInvalidToken
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func actorKind(role string) string {
	if role == "public" {
		return "public"
	}
	return "user"
}

// MapPGError maps database failures to domain errors.
func MapPGError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23P01":
			return fmt.Errorf("%w: %s", ErrConflict, pgErr.Message)
		case "42501":
			return ErrForbidden
		case "40P01", "40001":
			return ErrRetry
		case "55P03":
			return ErrLockTimeout
		case "08000", "08001", "08003", "08006", "53300", "57P03":
			return ErrUnavailable
		}
	}
	var connErr *pgconn.ConnectError
	if errors.As(err, &connErr) {
		return ErrUnavailable
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
