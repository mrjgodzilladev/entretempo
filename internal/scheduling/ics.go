package scheduling

// Minimal RFC 5545 export of one booking. Recurrence (RRULE) is deliberately
// absent: the product has no recurring bookings yet.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"appointmenthub.local/app/internal/database"
)

// BookingICS renders one booking as an iCalendar object for a valid manage token.
func (s *Service) BookingICS(ctx context.Context, orgID int64, rawToken string) (string, error) {
	var out strings.Builder
	err := s.DB.InTx(ctx, database.TenantContext{OrganizationID: orgID, Role: "public"}, func(tx pgx.Tx) error {
		var bookingID int64
		if err := tx.QueryRow(ctx, `
			SELECT booking_id FROM booking_token
			 WHERE token_hash=$1 AND organization_id=$2
			   AND revoked_at IS NULL AND used_at IS NULL AND expires_at > now()`,
			hashBookingToken(rawToken), orgID).Scan(&bookingID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidToken
			}
			return err
		}
		var (
			start, end   time.Time
			status       string
			version      int
			providerTZ   string
			serviceName  string
			providerName string
			orgName      string
		)
		if err := tx.QueryRow(ctx, `
			SELECT b.start_at, b.end_at, b.status, b.version, b.provider_timezone_snapshot,
			       sv.name, pr.display_name, o.name
			  FROM booking b
			  JOIN service sv ON sv.id=b.service_id
			  JOIN professional pr ON pr.id=b.provider_id
			  JOIN organization o ON o.id=b.organization_id
			 WHERE b.id=$1 AND b.organization_id=$2`, bookingID, orgID).
			Scan(&start, &end, &status, &version, &providerTZ, &serviceName, &providerName, &orgName); err != nil {
			return err
		}

		icsStatus := "CONFIRMED"
		if status == "cancelled" {
			icsStatus = "CANCELLED"
		}
		lines := []string{
			"BEGIN:VCALENDAR",
			"VERSION:2.0",
			"PRODID:-//Entretempo//Scheduling//PT-BR",
			"CALSCALE:GREGORIAN",
			"METHOD:PUBLISH",
			"BEGIN:VEVENT",
			fmt.Sprintf("UID:booking-%d@entretempo.local", bookingID),
			"DTSTAMP:" + s.Now().UTC().Format("20060102T150405Z"),
			"DTSTART:" + start.UTC().Format("20060102T150405Z"),
			"DTEND:" + end.UTC().Format("20060102T150405Z"),
			"SUMMARY:" + icsEscape(fmt.Sprintf("%s · %s", serviceName, providerName)),
			"DESCRIPTION:" + icsEscape(fmt.Sprintf("%s (#%d, %s, fuso %s)", orgName, bookingID, status, providerTZ)),
			"STATUS:" + icsStatus,
			fmt.Sprintf("SEQUENCE:%d", version),
			"END:VEVENT",
			"END:VCALENDAR",
		}
		for _, line := range lines {
			out.WriteString(foldICS(line))
			out.WriteString("\r\n")
		}
		return nil
	})
	if err != nil {
		return "", MapPGError(err)
	}
	return out.String(), nil
}

func icsEscape(s string) string {
	return strings.NewReplacer(
		"\\", "\\\\",
		";", "\\;",
		",", "\\,",
		"\r\n", "\\n",
		"\n", "\\n",
		"\r", "\\n",
	).Replace(s)
}

// foldICS folds a content line at 75 octets as RFC 5545 requires, never
// splitting a UTF-8 sequence. Continuation lines start with one space.
func foldICS(line string) string {
	const limit = 75
	var b strings.Builder
	width := 0
	for _, r := range line {
		n := utf8.RuneLen(r)
		if width+n > limit {
			b.WriteString("\r\n ")
			width = 1
		}
		b.WriteRune(r)
		width += n
	}
	return b.String()
}
