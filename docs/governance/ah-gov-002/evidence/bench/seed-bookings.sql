-- AH-GOV-002 per-repetition reset: 50 transition bookings (1..25 on P1, 26..50 on P2).
-- Run as the schema owner before each benchmark repetition.
TRUNCATE booking, occupancy, booking_token, idempotency_key, outbox_message, outbox_send_log, customer
  RESTART IDENTITY CASCADE;

INSERT INTO customer(organization_id, name, email)
VALUES (1, 'Bench Customer', 'bench-seed@example.test');

INSERT INTO booking(organization_id, provider_id, service_id, customer_id, start_at, end_at, occupied, provider_timezone_snapshot)
SELECT 1,
       CASE WHEN g <= 25 THEN 1 ELSE 2 END,
       1, 1,
       (TIMESTAMP '2027-04-01 09:00' + ((g-1) || ' days')::interval
         + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
       (TIMESTAMP '2027-04-01 10:00' + ((g-1) || ' days')::interval
         + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
       tstzrange(
         (TIMESTAMP '2027-04-01 09:00' + ((g-1) || ' days')::interval
           + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
         (TIMESTAMP '2027-04-01 10:00' + ((g-1) || ' days')::interval
           + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
         '[)'),
       'America/Sao_Paulo'
FROM generate_series(1,50) g;

INSERT INTO occupancy(organization_id, provider_id, during, kind, booking_id)
SELECT organization_id, provider_id, occupied, 'booking', id FROM booking;
