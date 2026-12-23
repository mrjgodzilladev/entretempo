-- M2 hardening: reschedule idempotency/recovery metadata and reschedule counter.

ALTER TABLE booking
  ADD COLUMN reschedule_count int NOT NULL DEFAULT 0 CHECK (reschedule_count >= 0);

ALTER TABLE idempotency_key
  ADD COLUMN actor_token_hash bytea,
  ADD COLUMN completed_at timestamptz;

CREATE INDEX idempotency_key_expires_idx ON idempotency_key(expires_at);
