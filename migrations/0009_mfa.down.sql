DROP TABLE IF EXISTS mfa_challenge;
DROP TABLE IF EXISTS mfa_recovery_code;
ALTER TABLE app_user
  DROP CONSTRAINT IF EXISTS app_user_mfa_secret_chk,
  DROP COLUMN IF EXISTS mfa_activated_at,
  DROP COLUMN IF EXISTS mfa_last_counter,
  DROP COLUMN IF EXISTS mfa_secret_enc,
  DROP COLUMN IF EXISTS mfa_enabled;
