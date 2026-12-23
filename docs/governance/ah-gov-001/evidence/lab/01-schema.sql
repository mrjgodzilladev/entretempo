-- AH-GOV-001 concurrency lab - schema
-- Disposable PostgreSQL database, synthetic data only.
DROP SCHEMA IF EXISTS lab CASCADE;
CREATE SCHEMA lab;
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE lab.organization (
  id int PRIMARY KEY,
  name text NOT NULL
);
INSERT INTO lab.organization VALUES (1, 'Organização Fictícia A'), (2, 'Organização Fictícia B');

CREATE TABLE lab.professional (
  organization_id int NOT NULL REFERENCES lab.organization(id),
  id int NOT NULL,
  name text NOT NULL,
  PRIMARY KEY (organization_id, id)
);
INSERT INTO lab.professional(organization_id, id, name)
SELECT o, p, 'Profissional ' || p
FROM generate_series(1, 2) o, generate_series(1, 10) p;

CREATE TABLE lab.booking (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id int NOT NULL,
  provider_id int NOT NULL,
  during tstzrange NOT NULL,
  status text NOT NULL DEFAULT 'confirmed'
    CHECK (status IN ('confirmed', 'cancelled', 'rescheduled', 'completed', 'no_show')),
  version int NOT NULL DEFAULT 1,
  superseded_by bigint,
  FOREIGN KEY (organization_id, provider_id) REFERENCES lab.professional(organization_id, id)
);

-- Single occupancy ledger: bookings, blocks and (future) holds compete here.
CREATE TABLE lab.occupancy (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id int NOT NULL,
  provider_id int NOT NULL,
  during tstzrange NOT NULL,
  kind text NOT NULL CHECK (kind IN ('booking', 'block', 'hold')),
  booking_id bigint REFERENCES lab.booking(id),
  released_at timestamptz,
  CONSTRAINT occupancy_nonempty CHECK (NOT isempty(during)),
  CONSTRAINT occupancy_no_overlap EXCLUDE USING gist (
    organization_id WITH =,
    provider_id WITH =,
    during WITH &&
  ) WHERE (released_at IS NULL)
);
CREATE INDEX occupancy_lookup
  ON lab.occupancy USING gist (organization_id, provider_id, during)
  WHERE released_at IS NULL;

-- Counterexample: a block in an independent table with its own constraint.
CREATE TABLE lab.block_separate (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id int NOT NULL,
  provider_id int NOT NULL,
  during tstzrange NOT NULL,
  CONSTRAINT block_separate_no_overlap EXCLUDE USING gist (
    organization_id WITH =,
    provider_id WITH =,
    during WITH &&
  )
);

CREATE TABLE lab.results (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  run text NOT NULL,
  scenario text NOT NULL,
  outcome text NOT NULL,
  detail text,
  at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE lab.idem (
  scope text NOT NULL,
  key text NOT NULL,
  request_hash text NOT NULL,
  booking_id bigint,
  response jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (scope, key)
);

CREATE TABLE lab.send_log (
  outbox_id bigint PRIMARY KEY,
  sent_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE lab.outbox (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  dedupe_key text NOT NULL UNIQUE,
  booking_id bigint,
  booking_version int NOT NULL DEFAULT 1,
  kind text NOT NULL,
  recipient text NOT NULL,
  payload jsonb NOT NULL,
  status text NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending', 'leased', 'sent', 'failed', 'dead', 'superseded')),
  attempts int NOT NULL DEFAULT 0,
  lease_owner text,
  lease_expires_at timestamptz,
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  last_error text,
  sent_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_ready ON lab.outbox (status, next_attempt_at);
