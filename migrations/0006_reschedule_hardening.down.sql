DROP INDEX IF EXISTS idempotency_key_expires_idx;

ALTER TABLE idempotency_key
  DROP COLUMN IF EXISTS completed_at,
  DROP COLUMN IF EXISTS actor_token_hash;

ALTER TABLE booking
  DROP COLUMN IF EXISTS reschedule_count;
