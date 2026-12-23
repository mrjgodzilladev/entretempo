// Package health exposes liveness and readiness reports.
package health

import (
	"context"
	"time"
)

// Pinger is the database capability needed by readiness.
type Pinger interface {
	Ping(ctx context.Context) error
}

// MigrationStatus reports applied and pending migrations.
type MigrationStatus interface {
	Status(ctx context.Context) (applied []string, pending []string, err error)
}

// Check is one readiness check.
type Check struct {
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

// Report is returned by /healthz and /readyz.
type Report struct {
	Status  string           `json:"status"`
	Version string           `json:"version"`
	Checks  map[string]Check `json:"checks"`
}

// Service computes health reports.
type Service struct {
	DB         Pinger
	Migrations MigrationStatus
	Version    string
}

// Live always reports the process as alive.
func (s *Service) Live(context.Context) Report {
	return Report{Status: "ok", Version: s.Version, Checks: map[string]Check{"process": {OK: true}}}
}

// Ready checks the database and migration state. The boolean is false when any
// check fails.
func (s *Service) Ready(ctx context.Context) (Report, bool) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	report := Report{Status: "ok", Version: s.Version, Checks: map[string]Check{}}
	ok := true

	switch {
	case s.DB == nil:
		report.Checks["database"] = Check{OK: false, Detail: "not configured"}
		ok = false
	default:
		if err := s.DB.Ping(ctx); err != nil {
			report.Checks["database"] = Check{OK: false, Detail: "unreachable"}
			ok = false
		} else {
			report.Checks["database"] = Check{OK: true}
		}
	}

	if s.Migrations != nil {
		_, pending, err := s.Migrations.Status(ctx)
		switch {
		case err != nil:
			report.Checks["migrations"] = Check{OK: false, Detail: "status unavailable"}
			ok = false
		case len(pending) > 0:
			report.Checks["migrations"] = Check{OK: false, Detail: "pending migrations"}
			ok = false
		default:
			report.Checks["migrations"] = Check{OK: true}
		}
	}

	if !ok {
		report.Status = "degraded"
	}
	return report, ok
}
