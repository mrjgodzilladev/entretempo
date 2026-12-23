package health

import (
	"context"
	"errors"
	"testing"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

type fakeMigrations struct {
	pending []string
	err     error
}

func (f fakeMigrations) Status(context.Context) ([]string, []string, error) {
	return nil, f.pending, f.err
}

func TestLive(t *testing.T) {
	s := &Service{Version: "test"}
	rep := s.Live(context.Background())
	if rep.Status != "ok" || rep.Version != "test" {
		t.Fatalf("unexpected: %+v", rep)
	}
}

func TestReadyOK(t *testing.T) {
	s := &Service{DB: fakePinger{}, Migrations: fakeMigrations{}, Version: "test"}
	rep, ok := s.Ready(context.Background())
	if !ok || rep.Status != "ok" || !rep.Checks["database"].OK || !rep.Checks["migrations"].OK {
		t.Fatalf("unexpected: %+v ok=%v", rep, ok)
	}
}

func TestReadyDBFailure(t *testing.T) {
	s := &Service{DB: fakePinger{err: errors.New("down")}, Migrations: fakeMigrations{}, Version: "test"}
	rep, ok := s.Ready(context.Background())
	if ok || rep.Status != "degraded" || rep.Checks["database"].OK {
		t.Fatalf("unexpected: %+v ok=%v", rep, ok)
	}
}

func TestReadyPendingMigrations(t *testing.T) {
	s := &Service{DB: fakePinger{}, Migrations: fakeMigrations{pending: []string{"0002"}}, Version: "test"}
	rep, ok := s.Ready(context.Background())
	if ok || rep.Status != "degraded" || rep.Checks["migrations"].OK {
		t.Fatalf("unexpected: %+v ok=%v", rep, ok)
	}
}

func TestReadyNilDependencies(t *testing.T) {
	s := &Service{Version: "test"}
	if _, ok := s.Ready(context.Background()); ok {
		t.Fatal("expected not ready without database")
	}
}
