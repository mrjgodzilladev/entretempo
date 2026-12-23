-- Authorization isolation (RLS) and scoped/expiring tokens (POC)

DROP TABLE IF EXISTS poc.bookings_rls, poc.booking_tokens CASCADE;

CREATE TABLE poc.bookings_rls (
  id bigserial PRIMARY KEY,
  provider_id bigint NOT NULL,
  customer_name text NOT NULL,
  during tstzrange NOT NULL
);

INSERT INTO poc.bookings_rls(provider_id, customer_name, during) VALUES
  (1, 'Ana Fictícia',    tstzrange('2026-04-01 09:00-03', '2026-04-01 10:00-03')),
  (1, 'Bruno Fictício',  tstzrange('2026-04-01 11:00-03', '2026-04-01 12:00-03')),
  (2, 'Carla Fictícia',  tstzrange('2026-04-01 09:00-03', '2026-04-01 10:00-03'));

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'ah_app') THEN
    CREATE ROLE ah_app NOLOGIN;
  END IF;
END $$;

GRANT USAGE ON SCHEMA poc TO ah_app;
GRANT SELECT ON poc.bookings_rls TO ah_app;
-- POC-only: allow the check() helper to record assertions while running as ah_app.
GRANT INSERT ON poc.results TO ah_app;
GRANT USAGE, SELECT ON SEQUENCE poc.results_id_seq TO ah_app;
ALTER TABLE poc.bookings_rls ENABLE ROW LEVEL SECURITY;
CREATE POLICY provider_own ON poc.bookings_rls FOR SELECT TO ah_app
  USING (provider_id = NULLIF(current_setting('app.provider_id', true), '')::bigint);

SET ROLE ah_app;
SET app.provider_id = '1';
SELECT poc.check('rls-provider-1-sees-own', count(*) = 2, 'rows=' || count(*)) FROM poc.bookings_rls;
SELECT poc.check('rls-idor-other-provider-booking', count(*) = 0, 'rows=' || count(*))
  FROM poc.bookings_rls WHERE id = 3;
RESET app.provider_id;
SELECT poc.check('rls-no-context-sees-none', count(*) = 0, 'rows=' || count(*)) FROM poc.bookings_rls;
RESET ROLE;

CREATE TABLE poc.booking_tokens (
  id bigserial PRIMARY KEY,
  booking_ref bigint NOT NULL,
  token_hash bytea NOT NULL UNIQUE,
  scope text NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz
);

CREATE OR REPLACE FUNCTION poc.token_valid(p_token text, p_scope text)
RETURNS boolean
LANGUAGE sql
STABLE
AS $$
  SELECT EXISTS (
    SELECT 1 FROM poc.booking_tokens
     WHERE token_hash = digest(p_token, 'sha256')
       AND scope = p_scope
       AND revoked_at IS NULL
       AND expires_at > now()
  );
$$;

INSERT INTO poc.booking_tokens(booking_ref, token_hash, scope, expires_at) VALUES
  (1, digest('token-valid', 'sha256'),   'cancel',     now() + interval '1 day'),
  (1, digest('token-expired', 'sha256'), 'cancel',     now() - interval '1 minute'),
  (1, digest('token-revoked', 'sha256'), 'cancel',     now() + interval '1 day'),
  (1, digest('token-valid', 'sha256') || 'x', 'reschedule', now() + interval '1 day');

UPDATE poc.booking_tokens SET revoked_at = now()
 WHERE token_hash = digest('token-revoked', 'sha256');

SELECT poc.check('token-valid-cancel',      poc.token_valid('token-valid', 'cancel'));
SELECT poc.check('token-expired-rejected',  NOT poc.token_valid('token-expired', 'cancel'));
SELECT poc.check('token-revoked-rejected',  NOT poc.token_valid('token-revoked', 'cancel'));
SELECT poc.check('token-wrong-scope',       NOT poc.token_valid('token-valid', 'reschedule'));
SELECT poc.check('token-forged-rejected',   NOT poc.token_valid('token-forged', 'cancel'));

\echo '=== RLS/token checks ==='
SELECT scenario, outcome FROM poc.results
 WHERE scenario LIKE 'rls-%' OR scenario LIKE 'token-%'
 ORDER BY id;
