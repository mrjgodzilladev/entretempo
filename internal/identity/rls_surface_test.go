package identity

// AH-GOV-002A: documented surface of identity tables under RLS.

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"appointmenthub.local/app/internal/migrate"
	"appointmenthub.local/app/migrations"
)

func TestIdentityRLSSurface(t *testing.T) {
	appDSN := os.Getenv("TEST_DATABASE_URL")
	ownerDSN := os.Getenv("TEST_MIGRATION_URL")
	if appDSN == "" || ownerDSN == "" {
		t.Skip("TEST_DATABASE_URL and TEST_MIGRATION_URL are required (PostgreSQL)")
	}
	ctx := context.Background()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if _, err := migrate.New(owner, migrations.FS).Up(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `TRUNCATE session, app_user, professional, organization RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	var org1, org2, user1, user2 int64
	if err := owner.QueryRow(ctx, `INSERT INTO organization(name,slug) VALUES ('A','rls-a') RETURNING id`).Scan(&org1); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO organization(name,slug) VALUES ('B','rls-b') RETURNING id`).Scan(&org2); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO app_user(organization_id,email,password_hash,role) VALUES ($1,'a@example.test','x','admin') RETURNING id`, org1).Scan(&user1); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `INSERT INTO app_user(organization_id,email,password_hash,role) VALUES ($1,'b@example.test','x','admin') RETURNING id`, org2).Scan(&user2); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO professional(organization_id,display_name,timezone) VALUES ($1,'PA','UTC'),($2,'PB','UTC')`, org1, org2); err != nil {
		t.Fatal(err)
	}

	// 1. RLS flags: identity tables are global; domain tables are protected.
	rows, err := owner.Query(ctx, `SELECT relname, relrowsecurity FROM pg_class
		WHERE relname IN ('app_user','session','password_reset_token','organization','booking','professional')
		  AND relnamespace='public'::regnamespace ORDER BY relname`)
	if err != nil {
		t.Fatal(err)
	}
	flags := map[string]bool{}
	for rows.Next() {
		var name string
		var rls bool
		if err := rows.Scan(&name, &rls); err != nil {
			t.Fatal(err)
		}
		flags[name] = rls
	}
	rows.Close()
	for _, name := range []string{"app_user", "session", "password_reset_token", "organization"} {
		if flags[name] {
			t.Errorf("UNEXPECTED: %s now has RLS enabled; revisit the documented analysis", name)
		}
	}
	for _, name := range []string{"booking", "professional"} {
		if !flags[name] {
			t.Errorf("domain table %s lost RLS", name)
		}
	}
	t.Logf("RLS flags: %v", flags)

	// 2. The runtime role is not superuser and cannot bypass RLS.
	var super, bypass bool
	if err := owner.QueryRow(ctx, `SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname='ah_app'`).Scan(&super, &bypass); err != nil {
		t.Fatal(err)
	}
	if super || bypass {
		t.Fatalf("ah_app must be NOSUPERUSER NOBYPASSRLS, got super=%v bypass=%v", super, bypass)
	}

	// 3. Fact: without RLS, app_user is readable across organizations by ah_app.
	// This is the documented residual surface, not a hidden bypass.
	var allUsers int
	if err := app.QueryRow(ctx, `SELECT count(*) FROM app_user`).Scan(&allUsers); err != nil {
		t.Fatal(err)
	}
	if allUsers != 2 {
		t.Fatalf("expected both team accounts visible to the runtime role, got %d", allUsers)
	}

	// 4. Domain tables ARE filtered for the same real runtime role.
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.organization_id', $1, true)`, "1"); err != nil {
		t.Fatal(err)
	}
	var pros int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM professional`).Scan(&pros); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if pros != 1 {
		t.Fatalf("RLS not effective for ah_app: professional count=%d, want 1", pros)
	}
	var noContext int
	if err := app.QueryRow(ctx, `SELECT count(*) FROM professional`).Scan(&noContext); err != nil {
		t.Fatal(err)
	}
	if noContext != 0 {
		t.Fatalf("without tenant context RLS must hide rows, got %d", noContext)
	}

	// 5. Session isolation and revocation.
	sessions := NewSessionService(app, 12*time.Hour, 30*time.Minute)
	raw1, _, _, err := sessions.Create(ctx, user1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	raw2, _, _, err := sessions.Create(ctx, user2, "", "")
	if err != nil {
		t.Fatal(err)
	}
	s1, err := sessions.Validate(ctx, raw1)
	if err != nil || s1.OrganizationID != org1 {
		t.Fatalf("session 1 org=%v err=%v, want %d", s1, err, org1)
	}
	s2, err := sessions.Validate(ctx, raw2)
	if err != nil || s2.OrganizationID != org2 {
		t.Fatalf("session 2 org=%v err=%v, want %d", s2, err, org2)
	}
	if _, err := app.Exec(ctx, `UPDATE session SET revoked_at=now() WHERE user_id=$1`, user1); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Validate(ctx, raw1); err == nil {
		t.Fatal("revoked session was accepted")
	}
	if _, err := sessions.Validate(ctx, raw2); err != nil {
		t.Fatalf("revoking one session must not affect another user: %v", err)
	}

	// 6. Real-role escalation surface: the runtime role can neither become the
	// owner nor create objects in the public schema.
	if _, err := app.Exec(ctx, `SET ROLE ah_owner`); err == nil {
		t.Fatal("ah_app was able to SET ROLE ah_owner")
	} else {
		t.Logf("SET ROLE ah_owner denied: %v", err)
	}
	if _, err := app.Exec(ctx, `CREATE TABLE public.rls_escape(id int)`); err == nil {
		t.Fatal("ah_app was able to create a table in public")
	} else {
		t.Logf("CREATE TABLE denied: %v", err)
	}
	var member bool
	if err := owner.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM pg_auth_members m
		 JOIN pg_roles r ON r.oid=m.roleid JOIN pg_roles u ON u.oid=m.member
		 WHERE r.rolname='ah_owner' AND u.rolname='ah_app')`).Scan(&member); err != nil {
		t.Fatal(err)
	}
	if member {
		t.Fatal("ah_app is a member of ah_owner")
	}
}
