DROP TRIGGER IF EXISTS booking_status_transition ON booking;
DROP FUNCTION IF EXISTS app.booking_status_transition();
DROP TRIGGER IF EXISTS service_provider_same_org ON service_provider;
DROP FUNCTION IF EXISTS app.service_provider_same_org();

ALTER TABLE booking
  DROP CONSTRAINT IF EXISTS booking_cancelled_at_chk,
  DROP CONSTRAINT IF EXISTS booking_occupied_contains_chk;

DROP INDEX IF EXISTS occupancy_active_block_uq;
DROP INDEX IF EXISTS occupancy_active_booking_uq;
ALTER TABLE occupancy DROP CONSTRAINT IF EXISTS occupancy_reference_chk;

ALTER TABLE audit_log DROP CONSTRAINT IF EXISTS audit_actor_org_fk;
ALTER TABLE outbox_message DROP CONSTRAINT IF EXISTS outbox_booking_org_fk;
ALTER TABLE idempotency_key DROP CONSTRAINT IF EXISTS idempotency_booking_org_fk;
ALTER TABLE booking_token DROP CONSTRAINT IF EXISTS booking_token_booking_org_fk;
ALTER TABLE occupancy
  DROP CONSTRAINT IF EXISTS occupancy_block_org_fk,
  DROP CONSTRAINT IF EXISTS occupancy_booking_org_fk;
ALTER TABLE booking
  DROP CONSTRAINT IF EXISTS booking_created_by_org_fk,
  DROP CONSTRAINT IF EXISTS booking_customer_org_fk,
  DROP CONSTRAINT IF EXISTS booking_service_org_fk,
  DROP CONSTRAINT IF EXISTS booking_provider_org_fk;
ALTER TABLE block
  DROP CONSTRAINT IF EXISTS block_created_by_org_fk,
  DROP CONSTRAINT IF EXISTS block_provider_org_fk;
ALTER TABLE availability_exception DROP CONSTRAINT IF EXISTS availability_exception_provider_org_fk;
ALTER TABLE availability_rule DROP CONSTRAINT IF EXISTS availability_rule_provider_org_fk;
ALTER TABLE professional DROP CONSTRAINT IF EXISTS professional_user_org_fk;

ALTER TABLE block DROP CONSTRAINT IF EXISTS block_id_org_uq;
ALTER TABLE booking DROP CONSTRAINT IF EXISTS booking_id_org_uq;
ALTER TABLE customer DROP CONSTRAINT IF EXISTS customer_id_org_uq;
ALTER TABLE service DROP CONSTRAINT IF EXISTS service_id_org_uq;
ALTER TABLE professional DROP CONSTRAINT IF EXISTS professional_id_org_uq;
ALTER TABLE app_user DROP CONSTRAINT IF EXISTS app_user_id_org_uq;
