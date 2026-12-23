-- Foundation metadata. Domain tables arrive in later milestones.
CREATE TABLE app_meta (
  key text PRIMARY KEY,
  value text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO app_meta(key, value) VALUES ('schema_owner', 'appointmenthub');
