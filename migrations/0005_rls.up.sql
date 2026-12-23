-- Row Level Security as defense in depth for the runtime role.
-- The migration/owner role owns the tables; the runtime role (ah_app) is subject to RLS.
CREATE SCHEMA IF NOT EXISTS app;

CREATE OR REPLACE FUNCTION app.current_organization_id() RETURNS bigint
LANGUAGE sql STABLE AS $$
  SELECT nullif(current_setting('app.organization_id', true), '')::bigint
$$;

CREATE OR REPLACE FUNCTION app.current_role() RETURNS text
LANGUAGE sql STABLE AS $$
  SELECT nullif(current_setting('app.user_role', true), '')
$$;

CREATE OR REPLACE FUNCTION app.current_provider_id() RETURNS bigint
LANGUAGE sql STABLE AS $$
  SELECT nullif(current_setting('app.provider_id', true), '')::bigint
$$;

ALTER TABLE professional ENABLE ROW LEVEL SECURITY;
ALTER TABLE service ENABLE ROW LEVEL SECURITY;
ALTER TABLE availability_rule ENABLE ROW LEVEL SECURITY;
ALTER TABLE availability_exception ENABLE ROW LEVEL SECURITY;
ALTER TABLE holiday ENABLE ROW LEVEL SECURITY;
ALTER TABLE block ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer ENABLE ROW LEVEL SECURITY;
ALTER TABLE booking ENABLE ROW LEVEL SECURITY;
ALTER TABLE occupancy ENABLE ROW LEVEL SECURITY;
ALTER TABLE booking_token ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_key ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_message ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;

-- Organization isolation for tables without provider-level scoping.
CREATE POLICY org_isolation ON professional USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON service USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON availability_rule USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON availability_exception USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON holiday USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON block USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON customer USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON occupancy USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON booking_token USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON idempotency_key USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON outbox_message USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON audit_log USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());

-- Booking: organization + professional horizontal scope.
CREATE POLICY booking_scope ON booking
  USING (
    organization_id = app.current_organization_id()
    AND (app.current_role() IS DISTINCT FROM 'professional'
         OR provider_id = app.current_provider_id())
  )
  WITH CHECK (
    organization_id = app.current_organization_id()
    AND (app.current_role() IS DISTINCT FROM 'professional'
         OR provider_id = app.current_provider_id())
  );

-- Runtime role privileges: DML only, no DDL.
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO ah_app;
GRANT USAGE ON SCHEMA app TO ah_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ah_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ah_app;
GRANT SELECT ON schema_migrations TO ah_app;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO ah_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ah_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO ah_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA app
  GRANT EXECUTE ON FUNCTIONS TO ah_app;
