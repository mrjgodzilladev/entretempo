-- Migration/rollback safety on PostgreSQL (transactional DDL)

CREATE TABLE IF NOT EXISTS poc.schema_migrations (
  version text PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now()
);

\echo '=== M1: a failed/rolled-back migration leaves nothing behind ==='
BEGIN;
ALTER TABLE poc.occupancy ADD COLUMN migration_probe text;
INSERT INTO poc.schema_migrations(version) VALUES ('0001-probe');
ROLLBACK;

SELECT poc.check(
  'migration-rollback-column-absent',
  NOT EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema='poc' AND table_name='occupancy' AND column_name='migration_probe')
);
SELECT poc.check(
  'migration-rollback-version-absent',
  NOT EXISTS (SELECT 1 FROM poc.schema_migrations WHERE version='0001-probe')
);

\echo '=== M2: apply, verify, then roll down ==='
BEGIN;
ALTER TABLE poc.occupancy ADD COLUMN migration_probe text;
INSERT INTO poc.schema_migrations(version) VALUES ('0001-probe');
COMMIT;
SELECT poc.check(
  'migration-up-applied',
  EXISTS (SELECT 1 FROM information_schema.columns
           WHERE table_schema='poc' AND table_name='occupancy' AND column_name='migration_probe')
  AND EXISTS (SELECT 1 FROM poc.schema_migrations WHERE version='0001-probe')
);

BEGIN;
ALTER TABLE poc.occupancy DROP COLUMN migration_probe;
DELETE FROM poc.schema_migrations WHERE version='0001-probe';
COMMIT;
SELECT poc.check(
  'migration-down-applied',
  NOT EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema='poc' AND table_name='occupancy' AND column_name='migration_probe')
  AND NOT EXISTS (SELECT 1 FROM poc.schema_migrations WHERE version='0001-probe')
);

\echo '=== Migration checks ==='
SELECT scenario, outcome FROM poc.results
 WHERE scenario LIKE 'migration-%'
 ORDER BY id;
