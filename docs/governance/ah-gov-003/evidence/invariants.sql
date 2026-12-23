-- AH-GOV-003 invariant verification. Every "violations" value must be 0.
\pset footer off
SELECT 'I1 overlapping active occupancy' AS invariant, count(*) AS violations
  FROM occupancy a JOIN occupancy b
    ON a.id < b.id AND a.organization_id = b.organization_id AND a.provider_id = b.provider_id
   AND a.released_at IS NULL AND b.released_at IS NULL AND a.during && b.during
UNION ALL
SELECT 'I2 confirmed booking without exactly one active occupancy', count(*)
  FROM booking b
 WHERE b.status = 'confirmed'
   AND (SELECT count(*) FROM occupancy o WHERE o.booking_id = b.id AND o.released_at IS NULL) <> 1
UNION ALL
SELECT 'I2b active occupancy on a closed booking', count(*)
  FROM occupancy o JOIN booking b ON b.id = o.booking_id
 WHERE o.released_at IS NULL AND b.status <> 'confirmed'
UNION ALL
SELECT 'I6 occupancy/kind reference mismatch', count(*)
  FROM occupancy
 WHERE (kind = 'booking' AND (booking_id IS NULL OR block_id IS NOT NULL))
    OR (kind = 'block'   AND (block_id IS NULL OR booking_id IS NOT NULL))
    OR (kind = 'hold'    AND (booking_id IS NOT NULL OR block_id IS NOT NULL))
UNION ALL
SELECT 'I10 cross-tenant booking -> provider', count(*)
  FROM booking b JOIN professional p ON p.id = b.provider_id
 WHERE p.organization_id <> b.organization_id
UNION ALL
SELECT 'I10 cross-tenant booking -> service', count(*)
  FROM booking b JOIN service s ON s.id = b.service_id
 WHERE s.organization_id <> b.organization_id
UNION ALL
SELECT 'I10 cross-tenant booking -> customer', count(*)
  FROM booking b JOIN customer c ON c.id = b.customer_id
 WHERE c.organization_id <> b.organization_id
UNION ALL
SELECT 'I12 occupied does not contain the service interval', count(*)
  FROM booking WHERE NOT (occupied @> tstzrange(start_at, end_at, '[)'))
UNION ALL
SELECT 'I13 status/cancelled_at mismatch', count(*)
  FROM booking WHERE (status = 'cancelled') <> (cancelled_at IS NOT NULL)
UNION ALL
SELECT 'I14 duplicate active occupancy per booking', count(*)
  FROM (SELECT booking_id FROM occupancy
         WHERE booking_id IS NOT NULL AND released_at IS NULL
         GROUP BY booking_id HAVING count(*) > 1) x
UNION ALL
SELECT 'I15 duplicate outbox delivery log', count(*)
  FROM (SELECT outbox_id FROM outbox_send_log GROUP BY outbox_id HAVING count(*) > 1) x;
