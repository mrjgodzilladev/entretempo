package identity

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

type memoryNotifier struct{ tokens []string }

func (m *memoryNotifier) PasswordReset(_ context.Context, _ int64, _ int64, _ string, raw string) error {
	m.tokens = append(m.tokens, raw)
	return nil
}

func testPools(t *testing.T) (app, owner *pgxpool.Pool) {
	t.Helper()
	appDSN := os.Getenv("TEST_DATABASE_URL")
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if appDSN == "" || ownerDSN == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL); SQLite is not a substitute")
	}
	ctx := context.Background()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE organization, app_user, session, password_reset_token RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	app, err = pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(func() { app.Close(); owner.Close() })
	return app, owner
}

type authFixture struct {
	app      *pgxpool.Pool
	owner    *pgxpool.Pool
	auth     *AuthService
	sessions *SessionService
	notifier *memoryNotifier
	hash     string
}

func setupAuth(t *testing.T) *authFixture {
	t.Helper()
	app, owner := testPools(t)
	ctx := context.Background()
	if _, err := owner.Exec(ctx, `INSERT INTO organization(name, slug) VALUES ('Org 1','org1'), ('Org 2','org2')`); err != nil {
		t.Fatalf("orgs: %v", err)
	}
	hash, err := HashPassword("Correct-Horse-Battery-1")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if _, err := owner.Exec(ctx, `
		INSERT INTO app_user(organization_id, email, password_hash, role) VALUES
		(1,'admin1@example.test',$1,'admin'),
		(1,'prof1@example.test',$1,'professional'),
		(2,'admin2@example.test',$1,'admin')`, hash); err != nil {
		t.Fatalf("users: %v", err)
	}
	sessions := NewSessionService(app, time.Hour, 10*time.Minute)
	notifier := &memoryNotifier{}
	return &authFixture{
		app: app, owner: owner, sessions: sessions, notifier: notifier, hash: hash,
		auth: NewAuthService(app, sessions, NewLimiter(100, time.Minute), notifier),
	}
}

func TestLoginSessionCSRFAndLogout(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()

	res, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.0.0.1", "test-agent")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if res.SessionToken == "" || res.CSRFToken == "" {
		t.Fatal("missing tokens")
	}
	sess, err := f.sessions.Validate(ctx, res.SessionToken)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if sess.OrganizationID != 1 || sess.Role != "admin" || sess.Email != "admin1@example.test" {
		t.Fatalf("unexpected session: %+v", sess)
	}
	if !sess.ValidCSRF(res.CSRFToken, res.CSRFToken) {
		t.Fatal("valid CSRF rejected")
	}
	if sess.ValidCSRF("forged", "forged") {
		t.Fatal("forged CSRF accepted")
	}
	if sess.ValidCSRF(res.CSRFToken, "other") {
		t.Fatal("mismatched CSRF accepted")
	}
	if err := f.auth.Logout(ctx, res.SessionToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := f.sessions.Validate(ctx, res.SessionToken); err == nil {
		t.Fatal("session still valid after logout")
	}
}

func TestLoginFailuresAndLockout(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()

	if _, err := f.auth.Login(ctx, "admin1@example.test", "wrong-password", "10.0.0.2", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
	if _, err := f.auth.Login(ctx, "absent@example.test", "whatever", "10.0.0.2", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("absent user should be generic, got %v", err)
	}

	for i := 0; i < 5; i++ {
		_, _ = f.auth.Login(ctx, "prof1@example.test", "wrong-password", "10.0.0.3", "")
	}
	if _, err := f.auth.Login(ctx, "prof1@example.test", "Correct-Horse-Battery-1", "10.0.0.3", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("locked account should fail generically, got %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	f := setupAuth(t)
	f.auth.limiter = NewLimiter(2, time.Minute)
	ctx := context.Background()
	_, _ = f.auth.Login(ctx, "admin1@example.test", "wrong", "10.9.9.9", "")
	_, _ = f.auth.Login(ctx, "admin1@example.test", "wrong", "10.9.9.9", "")
	if _, err := f.auth.Login(ctx, "admin1@example.test", "wrong", "10.9.9.9", ""); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected rate limit, got %v", err)
	}
}

func TestRoleChangeRevokesSessionsAndIsOrgScoped(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()

	admin, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.0.0.4", "")
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	prof, err := f.auth.Login(ctx, "prof1@example.test", "Correct-Horse-Battery-1", "10.0.0.4", "")
	if err != nil {
		t.Fatalf("prof login: %v", err)
	}
	var profID int64
	if err := f.owner.QueryRow(ctx, `SELECT id FROM app_user WHERE email='prof1@example.test'`).Scan(&profID); err != nil {
		t.Fatalf("prof id: %v", err)
	}
	if err := f.auth.UpdateRole(ctx, admin.Session, profID, "reception"); err != nil {
		t.Fatalf("update role: %v", err)
	}
	if _, err := f.sessions.Validate(ctx, prof.SessionToken); err == nil {
		t.Fatal("session should be revoked after role change")
	}

	var otherID int64
	if err := f.owner.QueryRow(ctx, `SELECT id FROM app_user WHERE email='admin2@example.test'`).Scan(&otherID); err != nil {
		t.Fatalf("other id: %v", err)
	}
	if err := f.auth.UpdateRole(ctx, admin.Session, otherID, "reception"); err == nil {
		t.Fatal("cross-org role change must fail")
	}
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()
	first, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.0.0.5", "")
	if err != nil {
		t.Fatalf("login 1: %v", err)
	}
	second, err := f.auth.Login(ctx, "admin1@example.test", "Correct-Horse-Battery-1", "10.0.0.5", "")
	if err != nil {
		t.Fatalf("login 2: %v", err)
	}
	if err := f.auth.ChangePassword(ctx, second.Session, "Correct-Horse-Battery-1", "New-Correct-Horse-2"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if _, err := f.sessions.Validate(ctx, first.SessionToken); err == nil {
		t.Fatal("other session should be revoked")
	}
	if _, err := f.sessions.Validate(ctx, second.SessionToken); err != nil {
		t.Fatalf("current session should survive: %v", err)
	}
	if _, err := f.auth.Login(ctx, "admin1@example.test", "New-Correct-Horse-2", "10.0.0.5", ""); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}

func TestPasswordResetFlow(t *testing.T) {
	f := setupAuth(t)
	ctx := context.Background()

	if err := f.auth.RequestPasswordReset(ctx, "absent@example.test", "10.0.0.6"); err != nil {
		t.Fatalf("unknown email should be silent: %v", err)
	}
	if len(f.notifier.tokens) != 0 {
		t.Fatal("no token should be issued for unknown email")
	}
	if err := f.auth.RequestPasswordReset(ctx, "prof1@example.test", "10.0.0.6"); err != nil {
		t.Fatalf("request reset: %v", err)
	}
	if len(f.notifier.tokens) != 1 {
		t.Fatalf("expected one token, got %d", len(f.notifier.tokens))
	}
	raw := f.notifier.tokens[0]
	if err := f.auth.ConfirmPasswordReset(ctx, raw, "Reset-Password-123"); err != nil {
		t.Fatalf("confirm reset: %v", err)
	}
	if _, err := f.auth.Login(ctx, "prof1@example.test", "Correct-Horse-Battery-1", "10.0.0.6", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password should fail, got %v", err)
	}
	if _, err := f.auth.Login(ctx, "prof1@example.test", "Reset-Password-123", "10.0.0.6", ""); err != nil {
		t.Fatalf("new password should work: %v", err)
	}
	if err := f.auth.ConfirmPasswordReset(ctx, raw, "Another-Password-456"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("token reuse should fail, got %v", err)
	}
}
