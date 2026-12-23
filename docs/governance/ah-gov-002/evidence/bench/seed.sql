-- AH-GOV-002 benchmark seed (one-time per database), synthetic data only.
-- Run as the schema owner after migrations and after bootstrapping org "bench-a".

INSERT INTO organization(name, slug, timezone, min_notice_minutes, max_advance_days, slot_increment_minutes, cancel_window_hours, reschedule_limit)
VALUES ('Bench B', 'bench-b', 'America/Sao_Paulo', 0, 3650, 30, 0, 10);

UPDATE organization
   SET min_notice_minutes = 0,
       max_advance_days = 3650,
       slot_increment_minutes = 30,
       cancel_window_hours = 0,
       reschedule_limit = 10;

INSERT INTO professional(organization_id, display_name, timezone) VALUES
  (1, 'Bench P1', 'America/Sao_Paulo'),
  (1, 'Bench P2', 'America/Sao_Paulo'),
  (1, 'Bench P3', 'America/Sao_Paulo'),
  (1, 'Bench P4', 'America/Sao_Paulo'),
  (1, 'Bench P5', 'America/Sao_Paulo'),
  (2, 'Bench P6', 'America/Sao_Paulo');

INSERT INTO service(organization_id, name, duration_minutes, buffer_before_minutes, buffer_after_minutes) VALUES
  (1, 'Bench S1 60', 60, 0, 0),
  (1, 'Bench S2 30', 30, 0, 0),
  (1, 'Bench S3 90', 90, 0, 0),
  (2, 'Bench S4 60', 60, 0, 0);

INSERT INTO service_provider(service_id, provider_id) VALUES
  (1,1),(1,2),(1,3),(1,4),(1,5),(2,1),(3,1),(4,6);

INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
SELECT p.organization_id, p.id, w, '00:00', '23:59'
FROM professional p, generate_series(0,6) w;
