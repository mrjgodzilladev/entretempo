-- AH-GOV-003A: experimental TOTP MFA, hashed recovery codes and login challenges.

ALTER TABLE app_user
  ADD COLUMN mfa_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN mfa_secret_enc bytea,
  ADD COLUMN mfa_last_counter bigint,
  ADD COLUMN mfa_activated_at timestamptz;

ALTER TABLE app_user ADD CONSTRAINT app_user_mfa_secret_chk
  CHECK (NOT mfa_enabled OR mfa_secret_enc IS NOT NULL);

CREATE TABLE mfa_recovery_code (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES app_user(id) ON DELETE CASCADE,
  code_hash bytea NOT NULL,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mfa_recovery_code_user_idx ON mfa_recovery_code(user_id) WHERE used_at IS NULL;

CREATE TABLE mfa_challenge (
  token_hash bytea PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES app_user(id) ON DELETE CASCADE,
  attempts int NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mfa_challenge_expires_idx ON mfa_challenge(expires_at);
