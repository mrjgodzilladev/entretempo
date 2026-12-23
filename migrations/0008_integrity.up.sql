-- AH-GOV-003: cross-tenant integrity, occupancy/reference consistency and a
-- guarded booking state machine. These invariants are enforced by PostgreSQL,
-- not only by application code.

-- Composite keys so tenant identity travels with every reference.
ALTER TABLE app_user ADD CONSTRAINT app_user_id_org_uq UNIQUE (id, organization_id);
ALTER TABLE professional ADD CONSTRAINT professional_id_org_uq UNIQUE (id, organization_id);
ALTER TABLE service ADD CONSTRAINT service_id_org_uq UNIQUE (id, organization_id);
ALTER TABLE customer ADD CONSTRAINT customer_id_org_uq UNIQUE (id, organization_id);
ALTER TABLE booking ADD CONSTRAINT booking_id_org_uq UNIQUE (id, organization_id);
ALTER TABLE block ADD CONSTRAINT block_id_org_uq UNIQUE (id, organization_id);

-- A reference can no longer point at an entity of another organization.
ALTER TABLE professional
  ADD CONSTRAINT professional_user_org_fk FOREIGN KEY (user_id, organization_id)
    REFERENCES app_user(id, organization_id);

ALTER TABLE availability_rule
  ADD CONSTRAINT availability_rule_provider_org_fk FOREIGN KEY (provider_id, organization_id)
    REFERENCES professional(id, organization_id);
ALTER TABLE availability_exception
  ADD CONSTRAINT availability_exception_provider_org_fk FOREIGN KEY (provider_id, organization_id)
    REFERENCES professional(id, organization_id);

ALTER TABLE block
  ADD CONSTRAINT block_provider_org_fk FOREIGN KEY (provider_id, organization_id)
    REFERENCES professional(id, organization_id),
  ADD CONSTRAINT block_created_by_org_fk FOREIGN KEY (created_by, organization_id)
    REFERENCES app_user(id, organization_id);

ALTER TABLE booking
  ADD CONSTRAINT booking_provider_org_fk FOREIGN KEY (provider_id, organization_id)
    REFERENCES professional(id, organization_id),
  ADD CONSTRAINT booking_service_org_fk FOREIGN KEY (service_id, organization_id)
    REFERENCES service(id, organization_id),
  ADD CONSTRAINT booking_customer_org_fk FOREIGN KEY (customer_id, organization_id)
    REFERENCES customer(id, organization_id),
  ADD CONSTRAINT booking_created_by_org_fk FOREIGN KEY (created_by, organization_id)
    REFERENCES app_user(id, organization_id);

ALTER TABLE occupancy
  ADD CONSTRAINT occupancy_booking_org_fk FOREIGN KEY (booking_id, organization_id)
    REFERENCES booking(id, organization_id),
  ADD CONSTRAINT occupancy_block_org_fk FOREIGN KEY (block_id, organization_id)
    REFERENCES block(id, organization_id);

ALTER TABLE booking_token
  ADD CONSTRAINT booking_token_booking_org_fk FOREIGN KEY (booking_id, organization_id)
    REFERENCES booking(id, organization_id);
ALTER TABLE idempotency_key
  ADD CONSTRAINT idempotency_booking_org_fk FOREIGN KEY (booking_id, organization_id)
    REFERENCES booking(id, organization_id);
ALTER TABLE outbox_message
  ADD CONSTRAINT outbox_booking_org_fk FOREIGN KEY (booking_id, organization_id)
    REFERENCES booking(id, organization_id);
ALTER TABLE audit_log
  ADD CONSTRAINT audit_actor_org_fk FOREIGN KEY (actor_user_id, organization_id)
    REFERENCES app_user(id, organization_id);

-- An occupancy row references exactly the entity named by its kind, and one
-- active row per booking/block.
ALTER TABLE occupancy ADD CONSTRAINT occupancy_reference_chk CHECK (
  (kind = 'booking' AND booking_id IS NOT NULL AND block_id IS NULL) OR
  (kind = 'block'   AND block_id IS NOT NULL AND booking_id IS NULL) OR
  (kind = 'hold'    AND booking_id IS NULL AND block_id IS NULL)
);
CREATE UNIQUE INDEX occupancy_active_booking_uq ON occupancy(booking_id)
  WHERE booking_id IS NOT NULL AND released_at IS NULL;
CREATE UNIQUE INDEX occupancy_active_block_uq ON occupancy(block_id)
  WHERE block_id IS NOT NULL AND released_at IS NULL;

-- The ledger range must contain the service interval it represents.
ALTER TABLE booking ADD CONSTRAINT booking_occupied_contains_chk
  CHECK (occupied @> tstzrange(start_at, end_at, '[)'));

-- Status and cancellation timestamp cannot disagree.
ALTER TABLE booking ADD CONSTRAINT booking_cancelled_at_chk
  CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL));

-- service_provider joins a service and a provider of the same organization.
CREATE FUNCTION app.service_provider_same_org() RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $$
DECLARE
  service_org bigint;
  provider_org bigint;
BEGIN
  SELECT organization_id INTO service_org FROM service WHERE id = NEW.service_id;
  SELECT organization_id INTO provider_org FROM professional WHERE id = NEW.provider_id;
  IF service_org IS NULL OR provider_org IS NULL OR service_org <> provider_org THEN
    RAISE EXCEPTION 'service_provider joins different organizations'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION app.service_provider_same_org() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.service_provider_same_org() TO ah_app;
CREATE TRIGGER service_provider_same_org
  BEFORE INSERT OR UPDATE ON service_provider
  FOR EACH ROW EXECUTE FUNCTION app.service_provider_same_org();

-- Booking status is a guarded state machine: confirmed may close once, and a
-- closed booking never returns to confirmed. 'rescheduled' is reserved and not
-- reachable in the current model (rescheduling updates the same row).
CREATE FUNCTION app.booking_status_transition() RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    IF NOT (OLD.status = 'confirmed' AND NEW.status IN ('cancelled', 'completed', 'no_show')) THEN
      RAISE EXCEPTION 'invalid booking status transition: % -> %', OLD.status, NEW.status
        USING ERRCODE = '23514';
    END IF;
  END IF;
  RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION app.booking_status_transition() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.booking_status_transition() TO ah_app;
CREATE TRIGGER booking_status_transition
  BEFORE UPDATE ON booking
  FOR EACH ROW EXECUTE FUNCTION app.booking_status_transition();
