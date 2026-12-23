-- AH-GOV-001 concurrency lab - operations
-- Lock hierarchy:
--   Common ops:  S(org) -> X(provider) -> X(booking) -> writes
--   Global ops:  X(org) -> X(provider asc) -> X(booking asc) -> writes
--   Worker:      outbox lease only (no org/provider locks)
-- Key space: (organization_id, resource) with resource 0 reserved for the org.

CREATE OR REPLACE FUNCTION lab.lock_org_shared(p_org int) RETURNS void
LANGUAGE sql AS $$ SELECT pg_advisory_xact_lock_shared(p_org, 0); $$;

CREATE OR REPLACE FUNCTION lab.lock_org_exclusive(p_org int) RETURNS void
LANGUAGE sql AS $$ SELECT pg_advisory_xact_lock(p_org, 0); $$;

CREATE OR REPLACE FUNCTION lab.lock_provider(p_org int, p_provider int) RETURNS void
LANGUAGE sql AS $$ SELECT pg_advisory_xact_lock(p_org, p_provider); $$;

CREATE OR REPLACE FUNCTION lab.check(p_run text, p_scenario text, p_ok boolean, p_detail text DEFAULT NULL)
RETURNS void
LANGUAGE sql
AS $$
  INSERT INTO lab.results(run, scenario, outcome, detail)
  VALUES (p_run, p_scenario, CASE WHEN p_ok THEN 'pass' ELSE 'fail' END, p_detail);
$$;

-- Common operation: booking or block, one provider, shared org lock.
CREATE OR REPLACE FUNCTION lab.occupy(
  p_run text, p_op text, p_org int, p_provider int,
  p_from timestamptz, p_to timestamptz, p_kind text
) RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v_booking bigint;
BEGIN
  IF p_to <= p_from THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, p_op, 'invalid');
    RETURN 'invalid';
  END IF;

  PERFORM lock_org_shared(p_org);
  PERFORM lock_provider(p_org, p_provider);

  IF EXISTS (
    SELECT 1 FROM occupancy
     WHERE organization_id = p_org AND provider_id = p_provider
       AND released_at IS NULL AND during && tstzrange(p_from, p_to, '[)')
  ) THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, p_op, 'conflict');
    RETURN 'conflict';
  END IF;

  IF p_kind = 'booking' THEN
    INSERT INTO booking(organization_id, provider_id, during)
    VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)'))
    RETURNING id INTO v_booking;
  END IF;

  INSERT INTO occupancy(organization_id, provider_id, during, kind, booking_id)
  VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)'), p_kind, v_booking);

  INSERT INTO results(run, scenario, outcome, detail)
  VALUES (p_run, p_op, 'accepted', v_booking::text);
  RETURN 'accepted';
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, p_op, 'conflict_constraint');
  RETURN 'conflict_constraint';
END $$;

CREATE OR REPLACE FUNCTION lab.book(p_run text, p_org int, p_provider int, p_from timestamptz, p_to timestamptz)
RETURNS text LANGUAGE sql AS $$ SELECT lab.occupy(p_run, 'book', p_org, p_provider, p_from, p_to, 'booking'); $$;

CREATE OR REPLACE FUNCTION lab.block(p_run text, p_org int, p_provider int, p_from timestamptz, p_to timestamptz)
RETURNS text LANGUAGE sql AS $$ SELECT lab.occupy(p_run, 'block', p_org, p_provider, p_from, p_to, 'block'); $$;

-- Naive baseline: exclusion constraint only, no advisory lock.
CREATE OR REPLACE FUNCTION lab.book_naive(p_run text, p_org int, p_provider int, p_from timestamptz, p_to timestamptz)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE v_booking bigint;
BEGIN
  IF EXISTS (
    SELECT 1 FROM occupancy
     WHERE organization_id = p_org AND provider_id = p_provider
       AND released_at IS NULL AND during && tstzrange(p_from, p_to, '[)')
  ) THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'book_naive', 'conflict');
    RETURN 'conflict';
  END IF;
  INSERT INTO booking(organization_id, provider_id, during)
  VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)')) RETURNING id INTO v_booking;
  INSERT INTO occupancy(organization_id, provider_id, during, kind, booking_id)
  VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)'), 'booking', v_booking);
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'book_naive', 'accepted');
  RETURN 'accepted';
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'book_naive', 'conflict_constraint');
  RETURN 'conflict_constraint';
END $$;

-- Global operation: exclusive org lock, then all providers in ascending order.
CREATE OR REPLACE FUNCTION lab.global_block(
  p_run text, p_org int, p_providers int, p_from timestamptz, p_to timestamptz,
  p_hold_ms int DEFAULT 0
) RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE i int;
BEGIN
  PERFORM lock_org_exclusive(p_org);
  IF p_hold_ms > 0 THEN
    PERFORM pg_sleep(p_hold_ms / 1000.0);
  END IF;
  FOR i IN 1..p_providers LOOP
    PERFORM lock_provider(p_org, i);
    INSERT INTO occupancy(organization_id, provider_id, during, kind)
    VALUES (p_org, i, tstzrange(p_from, p_to, '[)'), 'block');
  END LOOP;
  INSERT INTO results(run, scenario, outcome, detail)
  VALUES (p_run, 'global_block', 'accepted', p_providers::text);
  RETURN 'accepted';
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'global_block', 'conflict');
  RETURN 'conflict';
END $$;

-- Multi-provider transfer: exclusive org lock makes the provider set stable.
CREATE OR REPLACE FUNCTION lab.transfer(p_run text, p_org int, p_booking bigint, p_to int)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v_from int;
  v_status text;
  v_during tstzrange;
BEGIN
  PERFORM lock_org_exclusive(p_org);

  SELECT provider_id, status, during INTO v_from, v_status, v_during
    FROM booking WHERE id = p_booking;

  IF NOT FOUND THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'transfer', 'missing');
    RETURN 'missing';
  END IF;

  PERFORM lock_provider(p_org, least(v_from, p_to));
  PERFORM lock_provider(p_org, greatest(v_from, p_to));

  SELECT provider_id, status, during INTO v_from, v_status, v_during
    FROM booking WHERE id = p_booking FOR UPDATE;

  IF v_status <> 'confirmed' THEN
    INSERT INTO results(run, scenario, outcome, detail)
    VALUES (p_run, 'transfer', 'rejected_state', v_status);
    RETURN 'rejected_state';
  END IF;

  BEGIN
    UPDATE occupancy SET provider_id = p_to
     WHERE booking_id = p_booking AND released_at IS NULL;
    UPDATE booking SET provider_id = p_to, version = version + 1
     WHERE id = p_booking;
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'transfer', 'moved');
    RETURN 'moved';
  EXCEPTION WHEN exclusion_violation THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'transfer', 'conflict_preserved');
    RETURN 'conflict_preserved';
  END;
END $$;

-- Cancellation: shared org lock, then routing read, provider lock, booking row lock.
CREATE OR REPLACE FUNCTION lab.cancel(p_run text, p_org int, p_booking bigint)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v_provider int;
  v_status text;
BEGIN
  PERFORM lock_org_shared(p_org);

  SELECT provider_id INTO v_provider FROM booking WHERE id = p_booking;
  IF NOT FOUND THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'cancel', 'missing');
    RETURN 'missing';
  END IF;

  PERFORM lock_provider(p_org, v_provider);

  SELECT status INTO v_status FROM booking WHERE id = p_booking FOR UPDATE;
  IF v_status <> 'confirmed' THEN
    INSERT INTO results(run, scenario, outcome, detail)
    VALUES (p_run, 'cancel', 'already_terminal', v_status);
    RETURN 'already_terminal';
  END IF;

  UPDATE booking SET status = 'cancelled', version = version + 1 WHERE id = p_booking;
  UPDATE occupancy SET released_at = now()
   WHERE booking_id = p_booking AND released_at IS NULL;
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'cancel', 'cancelled');
  RETURN 'cancelled';
END $$;

-- Same-provider reschedule: shared org lock, provider lock, booking row lock.
CREATE OR REPLACE FUNCTION lab.reschedule_same(
  p_run text, p_org int, p_booking bigint, p_from timestamptz, p_to timestamptz
) RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v_provider int;
  v_status text;
BEGIN
  PERFORM lock_org_shared(p_org);
  SELECT provider_id INTO v_provider FROM booking WHERE id = p_booking;
  PERFORM lock_provider(p_org, v_provider);

  SELECT status INTO v_status FROM booking WHERE id = p_booking FOR UPDATE;
  IF v_status <> 'confirmed' THEN
    INSERT INTO results(run, scenario, outcome, detail)
    VALUES (p_run, 'reschedule_same', 'rejected_state', v_status);
    RETURN 'rejected_state';
  END IF;

  BEGIN
    UPDATE occupancy SET during = tstzrange(p_from, p_to, '[)')
     WHERE booking_id = p_booking AND released_at IS NULL;
    UPDATE booking SET during = tstzrange(p_from, p_to, '[)'), version = version + 1
     WHERE id = p_booking;
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'reschedule_same', 'moved');
    RETURN 'moved';
  EXCEPTION WHEN exclusion_violation THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'reschedule_same', 'conflict_preserved');
    RETURN 'conflict_preserved';
  END;
END $$;

-- Idempotent booking under the same critical section.
CREATE OR REPLACE FUNCTION lab.book_idem(
  p_run text, p_key text, p_hash text, p_org int, p_provider int,
  p_from timestamptz, p_to timestamptz
) RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v_row idem%ROWTYPE;
  v_n int;
  v_booking bigint;
BEGIN
  PERFORM lock_org_shared(p_org);
  PERFORM lock_provider(p_org, p_provider);

  INSERT INTO idem(scope, key, request_hash) VALUES ('booking:create', p_key, p_hash)
  ON CONFLICT (scope, key) DO NOTHING;
  GET DIAGNOSTICS v_n = ROW_COUNT;

  IF v_n = 0 THEN
    SELECT * INTO v_row FROM idem WHERE scope = 'booking:create' AND key = p_key;
    IF v_row.request_hash <> p_hash THEN
      INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'idem', 'rejected_key_reuse');
      RETURN 'rejected_key_reuse';
    END IF;
    INSERT INTO results(run, scenario, outcome, detail)
    VALUES (p_run, 'idem', 'replayed', v_row.booking_id::text);
    RETURN 'replayed:' || v_row.booking_id;
  END IF;

  IF EXISTS (
    SELECT 1 FROM occupancy
     WHERE organization_id = p_org AND provider_id = p_provider
       AND released_at IS NULL AND during && tstzrange(p_from, p_to, '[)')
  ) THEN
    INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'idem', 'conflict');
    RETURN 'conflict';
  END IF;

  INSERT INTO booking(organization_id, provider_id, during)
  VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)')) RETURNING id INTO v_booking;
  INSERT INTO occupancy(organization_id, provider_id, during, kind, booking_id)
  VALUES (p_org, p_provider, tstzrange(p_from, p_to, '[)'), 'booking', v_booking);
  UPDATE idem SET booking_id = v_booking, response = jsonb_build_object('booking_id', v_booking)
   WHERE scope = 'booking:create' AND key = p_key;
  INSERT INTO results(run, scenario, outcome, detail)
  VALUES (p_run, 'idem', 'created', v_booking::text);
  RETURN 'created:' || v_booking;
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'idem', 'conflict_constraint');
  RETURN 'conflict_constraint';
END $$;

-- Simulated mid-transaction failure after writes.
CREATE OR REPLACE FUNCTION lab.fail_after_insert(p_run text, p_org int, p_provider int)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
BEGIN
  PERFORM lock_org_shared(p_org);
  PERFORM lock_provider(p_org, p_provider);
  INSERT INTO occupancy(organization_id, provider_id, during, kind)
  VALUES (p_org, p_provider, tstzrange(TIMESTAMPTZ '2026-10-01 09:00-03', TIMESTAMPTZ '2026-10-01 10:00-03', '[)'), 'block');
  INSERT INTO results(run, scenario, outcome) VALUES (p_run, 'failure', 'should_not_survive');
  RAISE EXCEPTION 'simulated_failure_mid_transaction';
END $$;

-- Outbox: two-phase lease (no network inside the transaction).
CREATE OR REPLACE FUNCTION lab.claim_outbox(p_worker text)
RETURNS bigint
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE v_id bigint;
BEGIN
  SELECT id INTO v_id FROM outbox
   WHERE status = 'pending' AND next_attempt_at <= now()
   ORDER BY id
   FOR UPDATE SKIP LOCKED
   LIMIT 1;
  IF v_id IS NULL THEN RETURN NULL; END IF;
  UPDATE outbox
     SET status = 'leased', lease_owner = p_worker,
         lease_expires_at = now() + interval '5 minutes'
   WHERE id = v_id;
  RETURN v_id;
END $$;

CREATE OR REPLACE FUNCTION lab.finish_outbox(p_worker text, p_id bigint, p_ok boolean)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE v int;
BEGIN
  IF p_ok THEN
    -- Conditional finalization: if the booking changed while the message was in flight,
    -- do not send the stale message.
    IF EXISTS (
      SELECT 1 FROM outbox o JOIN booking b ON b.id = o.booking_id
       WHERE o.id = p_id AND b.version <> o.booking_version
    ) THEN
      UPDATE outbox SET status = 'superseded', lease_owner = NULL, lease_expires_at = NULL
       WHERE id = p_id AND status = 'leased' AND lease_owner = p_worker;
      RETURN 'superseded';
    END IF;
    UPDATE outbox SET status = 'sent', sent_at = now(), attempts = attempts + 1
     WHERE id = p_id AND status = 'leased' AND lease_owner = p_worker;
    GET DIAGNOSTICS v = ROW_COUNT;
    IF v = 1 THEN
      INSERT INTO send_log(outbox_id) VALUES (p_id);
      RETURN 'sent';
    END IF;
    RETURN 'lease_lost';
  ELSE
    UPDATE outbox
       SET status = CASE WHEN attempts + 1 >= 3 THEN 'failed' ELSE 'pending' END,
           attempts = attempts + 1,
           next_attempt_at = now() + (interval '1 second' * power(2, attempts + 1)),
           last_error = 'smtp_unavailable',
           lease_owner = NULL, lease_expires_at = NULL
     WHERE id = p_id AND status = 'leased' AND lease_owner = p_worker;
    RETURN 'retry';
  END IF;
END $$;

-- Claim for the validation phase; finalization is conditional (see finish_outbox).
CREATE OR REPLACE FUNCTION lab.send_with_version_check(p_worker text, p_id bigint)
RETURNS text
LANGUAGE plpgsql
SET search_path = lab, public
AS $$
DECLARE
  v outbox%ROWTYPE;
  v_version int;
BEGIN
  SELECT * INTO v FROM outbox WHERE id = p_id FOR UPDATE;
  IF NOT FOUND OR v.status <> 'pending' THEN RETURN 'not_pending'; END IF;
  SELECT version INTO v_version FROM booking WHERE id = v.booking_id;
  IF v_version IS DISTINCT FROM v.booking_version THEN
    UPDATE outbox SET status = 'superseded' WHERE id = p_id;
    RETURN 'superseded';
  END IF;
  UPDATE outbox
     SET status = 'leased', lease_owner = p_worker,
         lease_expires_at = now() + interval '5 minutes'
   WHERE id = p_id;
  RETURN 'leased';
END $$;

-- Recover an expired lease (crash after claim, before send).
CREATE OR REPLACE FUNCTION lab.recover_expired_leases()
RETURNS int
LANGUAGE sql
AS $$
  WITH recovered AS (
    UPDATE lab.outbox SET status = 'pending', lease_owner = NULL, lease_expires_at = NULL
     WHERE status = 'leased' AND lease_expires_at < now()
     RETURNING 1
  ) SELECT count(*)::int FROM recovered;
$$;
