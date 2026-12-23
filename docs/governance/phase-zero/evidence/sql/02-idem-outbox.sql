-- Idempotency keys and transactional outbox (POC)

CREATE TABLE poc.idem_keys (
  scope text NOT NULL,
  key text NOT NULL,
  request_hash text NOT NULL,
  booking_ref bigint,
  response jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (scope, key)
);

CREATE OR REPLACE FUNCTION poc.book_idempotent(
  p_scenario text,
  p_key text,
  p_hash text,
  p_provider bigint,
  p_from timestamptz,
  p_to timestamptz
) RETURNS text
LANGUAGE plpgsql
SET search_path = poc, public
AS $$
DECLARE
  v_row idem_keys%ROWTYPE;
  v_n int;
  v_occ bigint;
BEGIN
  INSERT INTO idem_keys(scope, key, request_hash)
  VALUES ('public-booking', p_key, p_hash)
  ON CONFLICT (scope, key) DO NOTHING;
  GET DIAGNOSTICS v_n = ROW_COUNT;

  IF v_n = 0 THEN
    SELECT * INTO v_row FROM idem_keys WHERE scope = 'public-booking' AND key = p_key;
    IF v_row.request_hash <> p_hash THEN
      INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'rejected_key_reuse');
      RETURN 'rejected_key_reuse';
    END IF;
    INSERT INTO results(scenario, outcome, detail) VALUES (p_scenario, 'replayed', v_row.booking_ref::text);
    RETURN 'replayed:' || v_row.booking_ref;
  END IF;

  INSERT INTO occupancy(provider_id, during, kind)
  VALUES (p_provider, tstzrange(p_from, p_to, '[)'), 'booking')
  RETURNING id INTO v_occ;

  UPDATE idem_keys
     SET booking_ref = v_occ,
         response = jsonb_build_object('occupancy_id', v_occ)
   WHERE scope = 'public-booking' AND key = p_key;

  INSERT INTO results(scenario, outcome, detail) VALUES (p_scenario, 'created', v_occ::text);
  RETURN 'created:' || v_occ;
EXCEPTION WHEN exclusion_violation THEN
  INSERT INTO results(scenario, outcome) VALUES (p_scenario, 'conflict');
  RETURN 'conflict';
END $$;

CREATE TABLE poc.outbox (
  id bigserial PRIMARY KEY,
  dedupe_key text NOT NULL UNIQUE,
  booking_ref bigint NOT NULL,
  kind text NOT NULL,
  payload jsonb NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
  attempts int NOT NULL DEFAULT 0,
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  last_error text,
  sent_at timestamptz
);

CREATE TABLE poc.outbox_send_log (
  outbox_id bigint PRIMARY KEY,
  sent_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION poc.process_outbox(p_fail boolean)
RETURNS text
LANGUAGE plpgsql
SET search_path = poc, public
AS $$
DECLARE
  v outbox%ROWTYPE;
BEGIN
  SELECT * INTO v
    FROM outbox
   WHERE status = 'pending' AND next_attempt_at <= now()
   ORDER BY id
   FOR UPDATE SKIP LOCKED
   LIMIT 1;
  IF NOT FOUND THEN RETURN 'idle'; END IF;

  IF p_fail THEN
    UPDATE outbox
       SET attempts = attempts + 1,
           status = CASE WHEN attempts + 1 >= 3 THEN 'failed' ELSE 'pending' END,
           next_attempt_at = now() + (interval '1 second' * power(2, attempts + 1)),
           last_error = 'smtp_unavailable'
     WHERE id = v.id;
    RETURN 'retry:' || v.id;
  ELSE
    UPDATE outbox
       SET status = 'sent', sent_at = now(), attempts = attempts + 1
     WHERE id = v.id;
    -- Exactly-once processing evidence: a second send of the same row fails this PK.
    INSERT INTO outbox_send_log(outbox_id) VALUES (v.id);
    RETURN 'sent:' || v.id;
  END IF;
END $$;
