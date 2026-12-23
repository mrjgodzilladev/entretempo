-- AppointmentHub Phase Zero POC - core schema
-- Disposable PostgreSQL database, fictional data only.
DROP SCHEMA IF EXISTS poc CASCADE;
CREATE SCHEMA poc;
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE poc.occupancy (
  id bigserial PRIMARY KEY,
  provider_id bigint NOT NULL,
  during tstzrange NOT NULL,
  kind text NOT NULL CHECK (kind IN ('booking', 'block')),
  booking_ref bigint,
  released_at timestamptz,
  CONSTRAINT occupancy_nonempty CHECK (NOT isempty(during)),
  CONSTRAINT occupancy_no_overlap EXCLUDE USING gist (
    provider_id WITH =,
    during WITH &&
  ) WHERE (released_at IS NULL)
);

CREATE INDEX occupancy_provider_during_idx
  ON poc.occupancy USING gist (provider_id, during)
  WHERE released_at IS NULL;

CREATE TABLE poc.results (
  id bigserial PRIMARY KEY,
  scenario text NOT NULL,
  outcome text NOT NULL,
  detail text,
  recorded_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE OR REPLACE FUNCTION poc.check(p_scenario text, p_ok boolean, p_detail text DEFAULT NULL)
RETURNS void
LANGUAGE sql
AS $$
  INSERT INTO poc.results(scenario, outcome, detail)
  VALUES (p_scenario, CASE WHEN p_ok THEN 'pass' ELSE 'fail' END, p_detail);
$$;

CREATE OR REPLACE FUNCTION poc.try_occupy(
  p_scenario text,
  p_provider bigint,
  p_from timestamptz,
  p_to timestamptz,
  p_kind text DEFAULT 'booking'
) RETURNS text
LANGUAGE plpgsql
SET search_path = poc, public
AS $$
BEGIN
  IF p_to <= p_from THEN
    INSERT INTO results(scenario, outcome, detail) VALUES (p_scenario, 'invalid', 'end <= start');
    RETURN 'invalid';
  END IF;
  INSERT INTO occupancy(provider_id, during, kind)
  VALUES (p_provider, tstzrange(p_from, p_to, '[)'), p_kind);
  INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'accepted');
  RETURN 'accepted';
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'conflict');
  RETURN 'conflict';
END $$;

CREATE OR REPLACE FUNCTION poc.reset_all() RETURNS void
LANGUAGE sql
AS $$ TRUNCATE poc.occupancy, poc.results RESTART IDENTITY; $$;

-- Serialized variant: per-provider transaction-scoped advisory lock before the
-- existence check. The exclusion constraint remains as the last line of defense.
CREATE OR REPLACE FUNCTION poc.try_occupy_serialized(
  p_scenario text,
  p_provider bigint,
  p_from timestamptz,
  p_to timestamptz,
  p_kind text DEFAULT 'booking'
) RETURNS text
LANGUAGE plpgsql
SET search_path = poc, public
AS $$
BEGIN
  IF p_to <= p_from THEN
    INSERT INTO results(scenario, outcome, detail) VALUES (p_scenario, 'invalid', 'end <= start');
    RETURN 'invalid';
  END IF;

  PERFORM pg_advisory_xact_lock(4242, p_provider::int);

  IF EXISTS (
    SELECT 1 FROM occupancy
     WHERE provider_id = p_provider
       AND released_at IS NULL
       AND during && tstzrange(p_from, p_to, '[)')
  ) THEN
    INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'conflict');
    RETURN 'conflict';
  END IF;

  INSERT INTO occupancy(provider_id, during, kind)
  VALUES (p_provider, tstzrange(p_from, p_to, '[)'), p_kind);
  INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'accepted');
  RETURN 'accepted';
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'conflict');
  RETURN 'conflict';
END $$;

