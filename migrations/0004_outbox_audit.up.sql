-- Outbox, send log, worker heartbeat and audit trail.

CREATE TABLE outbox_message (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  dedupe_key text NOT NULL UNIQUE,
  kind text NOT NULL,
  booking_id bigint REFERENCES booking(id),
  booking_version int,
  recipient citext,
  payload jsonb NOT NULL DEFAULT '{}'::jsonb,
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
CREATE INDEX outbox_ready_idx ON outbox_message(status, next_attempt_at);

CREATE TABLE outbox_send_log (
  outbox_id bigint PRIMARY KEY REFERENCES outbox_message(id),
  sent_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE worker_heartbeat (
  name text PRIMARY KEY,
  last_seen_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  actor_user_id bigint REFERENCES app_user(id),
  actor_kind text NOT NULL CHECK (actor_kind IN ('user', 'public', 'system')),
  action text NOT NULL,
  entity text NOT NULL,
  entity_id bigint,
  before jsonb,
  after jsonb,
  request_id text,
  ip inet,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_entity_idx ON audit_log(entity, entity_id, created_at);
