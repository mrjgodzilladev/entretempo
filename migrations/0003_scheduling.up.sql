-- M2B: professionals, services, availability, blocks, bookings, tokens, idempotency.
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE professional (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  user_id bigint UNIQUE REFERENCES app_user(id),
  display_name text NOT NULL,
  timezone text NOT NULL,
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX professional_org_idx ON professional(organization_id);

CREATE TABLE service (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  name text NOT NULL,
  duration_minutes int NOT NULL CHECK (duration_minutes > 0),
  buffer_before_minutes int NOT NULL DEFAULT 0 CHECK (buffer_before_minutes >= 0),
  buffer_after_minutes int NOT NULL DEFAULT 0 CHECK (buffer_after_minutes >= 0),
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX service_org_idx ON service(organization_id);

CREATE TABLE service_provider (
  service_id bigint NOT NULL REFERENCES service(id) ON DELETE CASCADE,
  provider_id bigint NOT NULL REFERENCES professional(id) ON DELETE CASCADE,
  PRIMARY KEY (service_id, provider_id)
);

CREATE TABLE availability_rule (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  provider_id bigint NOT NULL REFERENCES professional(id) ON DELETE CASCADE,
  weekday smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
  start_local time NOT NULL,
  end_local time NOT NULL,
  effective_from date,
  effective_to date,
  active boolean NOT NULL DEFAULT true,
  CHECK (end_local > start_local)
);
CREATE INDEX availability_rule_provider_idx ON availability_rule(provider_id, weekday);

CREATE TABLE availability_exception (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  provider_id bigint NOT NULL REFERENCES professional(id) ON DELETE CASCADE,
  date date NOT NULL,
  kind text NOT NULL CHECK (kind IN ('unavailable', 'extra')),
  start_local time,
  end_local time,
  reason text,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (
    (kind = 'unavailable' AND (start_local IS NULL OR (start_local IS NOT NULL AND end_local IS NOT NULL AND end_local > start_local)))
    OR
    (kind = 'extra' AND start_local IS NOT NULL AND end_local IS NOT NULL AND end_local > start_local)
  )
);
CREATE INDEX availability_exception_provider_date_idx ON availability_exception(provider_id, date);

CREATE TABLE holiday (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  date date NOT NULL,
  name text NOT NULL,
  UNIQUE (organization_id, date)
);

CREATE TABLE block (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  provider_id bigint NOT NULL REFERENCES professional(id),
  during tstzrange NOT NULL,
  reason text,
  created_by bigint REFERENCES app_user(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  cancelled_at timestamptz,
  CHECK (NOT isempty(during))
);

CREATE TABLE customer (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  name text NOT NULL,
  email citext,
  phone text,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now(),
  anonymized_at timestamptz
);
CREATE UNIQUE INDEX customer_org_email_uq ON customer(organization_id, email) WHERE email IS NOT NULL;

CREATE TABLE booking (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  provider_id bigint NOT NULL REFERENCES professional(id),
  service_id bigint NOT NULL REFERENCES service(id),
  customer_id bigint NOT NULL REFERENCES customer(id),
  start_at timestamptz NOT NULL,
  end_at timestamptz NOT NULL,
  occupied tstzrange NOT NULL,
  status text NOT NULL DEFAULT 'confirmed'
    CHECK (status IN ('confirmed', 'cancelled', 'completed', 'no_show', 'rescheduled')),
  version int NOT NULL DEFAULT 1,
  source text NOT NULL DEFAULT 'public' CHECK (source IN ('public', 'admin', 'reception')),
  created_by bigint REFERENCES app_user(id),
  superseded_by bigint REFERENCES booking(id),
  notes text,
  cancellation_reason text,
  provider_timezone_snapshot text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  cancelled_at timestamptz,
  CHECK (end_at > start_at),
  CHECK (NOT isempty(occupied))
);
CREATE INDEX booking_provider_start_idx ON booking(provider_id, start_at);
CREATE INDEX booking_org_created_idx ON booking(organization_id, created_at);

-- Single occupancy ledger: bookings and blocks compete by the same constraint.
CREATE TABLE occupancy (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  provider_id bigint NOT NULL REFERENCES professional(id),
  during tstzrange NOT NULL,
  kind text NOT NULL CHECK (kind IN ('booking', 'block', 'hold')),
  booking_id bigint REFERENCES booking(id),
  block_id bigint REFERENCES block(id),
  released_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (NOT isempty(during)),
  CONSTRAINT occupancy_no_overlap EXCLUDE USING gist (
    organization_id WITH =,
    provider_id WITH =,
    during WITH &&
  ) WHERE (released_at IS NULL)
);
CREATE INDEX occupancy_lookup ON occupancy USING gist (organization_id, provider_id, during)
  WHERE released_at IS NULL;

CREATE TABLE booking_token (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  booking_id bigint NOT NULL REFERENCES booking(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  scope text NOT NULL CHECK (scope IN ('manage', 'cancel', 'reschedule')),
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX booking_token_booking_idx ON booking_token(booking_id);

CREATE TABLE idempotency_key (
  organization_id bigint NOT NULL REFERENCES organization(id),
  scope text NOT NULL,
  key text NOT NULL,
  request_hash text NOT NULL,
  booking_id bigint REFERENCES booking(id),
  response_status int,
  response_body jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL DEFAULT now() + interval '24 hours',
  PRIMARY KEY (organization_id, scope, key)
);
