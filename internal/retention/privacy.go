package retention

// Customer-scoped privacy operations. They are operator tools, never HTTP
// endpoints, and they do not decide legal retention periods.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCustomerNotFound    = errors.New("customer not found")
	ErrCustomerHasBookings = errors.New("customer has bookings; anonymize instead of deleting")
)

// CustomerExport is the personal-data package of one customer.
type CustomerExport struct {
	OrganizationID int64             `json:"organization_id"`
	Customer       ExportedCustomer  `json:"customer"`
	Bookings       []ExportedBooking `json:"bookings"`
	Outbox         []ExportedOutbox  `json:"outbox_messages"`
	Audit          []ExportedAudit   `json:"audit_events"`
	ExportedAt     time.Time         `json:"exported_at"`
}

type ExportedCustomer struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Email        *string    `json:"email"`
	Phone        *string    `json:"phone"`
	Notes        *string    `json:"notes"`
	CreatedAt    time.Time  `json:"created_at"`
	AnonymizedAt *time.Time `json:"anonymized_at"`
}

type ExportedBooking struct {
	ID                 int64     `json:"id"`
	ProviderID         int64     `json:"provider_id"`
	ServiceID          int64     `json:"service_id"`
	StartAt            time.Time `json:"start_at"`
	EndAt              time.Time `json:"end_at"`
	Status             string    `json:"status"`
	Notes              *string   `json:"notes"`
	CancellationReason *string   `json:"cancellation_reason"`
	CreatedAt          time.Time `json:"created_at"`
}

type ExportedOutbox struct {
	ID        int64           `json:"id"`
	Kind      string          `json:"kind"`
	Recipient *string         `json:"recipient"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

type ExportedAudit struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	Entity    string    `json:"entity"`
	EntityID  *int64    `json:"entity_id"`
	CreatedAt time.Time `json:"created_at"`
}

// PrivacyCounts reports how many rows each operation touched.
type PrivacyCounts map[string]int64

func withTenant(ctx context.Context, pool *pgxpool.Pool, orgID int64, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		SELECT set_config('app.organization_id', $1, true),
		       set_config('app.user_role', 'admin', true),
		       set_config('app.provider_id', '', true)`, fmt.Sprintf("%d", orgID)); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ExportCustomer returns the customer's personal data as a JSON-able struct.
func ExportCustomer(ctx context.Context, pool *pgxpool.Pool, orgID, customerID int64) (*CustomerExport, error) {
	export := &CustomerExport{OrganizationID: orgID, ExportedAt: time.Now().UTC()}
	err := withTenant(ctx, pool, orgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT id, name, email::text, phone, notes, created_at, anonymized_at
			  FROM customer WHERE organization_id=$1 AND id=$2`, orgID, customerID).
			Scan(&export.Customer.ID, &export.Customer.Name, &export.Customer.Email,
				&export.Customer.Phone, &export.Customer.Notes, &export.Customer.CreatedAt,
				&export.Customer.AnonymizedAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCustomerNotFound
			}
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT id, provider_id, service_id, start_at, end_at, status, notes, cancellation_reason, created_at
			  FROM booking WHERE organization_id=$1 AND customer_id=$2 ORDER BY id`, orgID, customerID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var b ExportedBooking
			if err := rows.Scan(&b.ID, &b.ProviderID, &b.ServiceID, &b.StartAt, &b.EndAt, &b.Status,
				&b.Notes, &b.CancellationReason, &b.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			export.Bookings = append(export.Bookings, b)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		rows, err = tx.Query(ctx, `
			SELECT o.id, o.kind, o.recipient::text, o.payload, o.status, o.created_at
			  FROM outbox_message o
			  JOIN booking b ON b.id = o.booking_id
			 WHERE b.organization_id=$1 AND b.customer_id=$2 ORDER BY o.id`, orgID, customerID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var m ExportedOutbox
			var payload []byte
			if err := rows.Scan(&m.ID, &m.Kind, &m.Recipient, &payload, &m.Status, &m.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			m.Payload = json.RawMessage(payload)
			export.Outbox = append(export.Outbox, m)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		rows, err = tx.Query(ctx, `
			SELECT a.id, a.action, a.entity, a.entity_id, a.created_at
			  FROM audit_log a
			  JOIN booking b ON b.id = a.entity_id
			 WHERE a.organization_id=$1 AND a.entity='booking' AND b.customer_id=$2
			 ORDER BY a.id`, orgID, customerID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var e ExportedAudit
			if err := rows.Scan(&e.ID, &e.Action, &e.Entity, &e.EntityID, &e.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			export.Audit = append(export.Audit, e)
		}
		rows.Close()
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return export, nil
}

func auditPrivacy(ctx context.Context, tx pgx.Tx, orgID, customerID int64, action string, after any) error {
	raw, err := json.Marshal(after)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_log(organization_id, actor_kind, action, entity, entity_id, after)
		VALUES ($1,'system',$2,'customer',$3,$4)`, orgID, action, customerID, raw)
	return err
}

// AnonymizeCustomer erases direct identifiers and scrubs derived personal data.
// With apply=false it runs the same statements and rolls back.
func AnonymizeCustomer(ctx context.Context, pool *pgxpool.Pool, orgID, customerID int64, apply bool) (PrivacyCounts, error) {
	counts := PrivacyCounts{}
	err := withTenant(ctx, pool, orgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE customer SET name='Cliente anonimizado', email=NULL, phone=NULL, notes=NULL,
			                    anonymized_at=COALESCE(anonymized_at, now())
			 WHERE organization_id=$1 AND id=$2`, orgID, customerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrCustomerNotFound
		}
		counts["customer"] = tag.RowsAffected()

		tag, err = tx.Exec(ctx, `
			UPDATE booking SET notes=NULL, cancellation_reason=NULL
			 WHERE organization_id=$1 AND customer_id=$2`, orgID, customerID)
		if err != nil {
			return err
		}
		counts["booking"] = tag.RowsAffected()

		tag, err = tx.Exec(ctx, `
			UPDATE outbox_message SET
			  recipient=NULL, payload='{}'::jsonb,
			  status=CASE WHEN status IN ('pending','leased') THEN 'superseded' ELSE status END
			 WHERE organization_id=$1
			   AND booking_id IN (SELECT id FROM booking WHERE organization_id=$1 AND customer_id=$2)`,
			orgID, customerID)
		if err != nil {
			return err
		}
		counts["outbox_message"] = tag.RowsAffected()

		if !apply {
			counts["audit_log"] = 1
			return errDryRun
		}
		if err := auditPrivacy(ctx, tx, orgID, customerID, "customer.anonymized", counts); err != nil {
			return err
		}
		counts["audit_log"] = 1
		return nil
	})
	if errors.Is(err, errDryRun) {
		return counts, nil
	}
	return counts, err
}

var errDryRun = errors.New("dry run")

// DeleteCustomer removes a customer with no bookings. With apply=false it
// rolls back after checking.
func DeleteCustomer(ctx context.Context, pool *pgxpool.Pool, orgID, customerID int64, apply bool) (PrivacyCounts, error) {
	counts := PrivacyCounts{}
	err := withTenant(ctx, pool, orgID, func(tx pgx.Tx) error {
		var bookings int64
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM booking WHERE organization_id=$1 AND customer_id=$2`,
			orgID, customerID).Scan(&bookings); err != nil {
			return err
		}
		if bookings > 0 {
			return ErrCustomerHasBookings
		}
		tag, err := tx.Exec(ctx, `DELETE FROM customer WHERE organization_id=$1 AND id=$2`, orgID, customerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrCustomerNotFound
		}
		counts["customer"] = tag.RowsAffected()
		if !apply {
			counts["audit_log"] = 1
			return errDryRun
		}
		if err := auditPrivacy(ctx, tx, orgID, customerID, "customer.deleted", counts); err != nil {
			return err
		}
		counts["audit_log"] = 1
		return nil
	})
	if errors.Is(err, errDryRun) {
		return counts, nil
	}
	return counts, err
}
