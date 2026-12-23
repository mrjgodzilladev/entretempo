-- AH-GOV-004 resource invariants. Every value must be 0.
\pset footer off
SELECT 'R1 overlapping active resource occupancy' AS invariant, count(*) AS violations
  FROM resource_occupancy a JOIN resource_occupancy b
    ON a.id < b.id AND a.organization_id = b.organization_id AND a.resource_id = b.resource_id
   AND a.released_at IS NULL AND b.released_at IS NULL AND a.during && b.during
UNION ALL
SELECT 'R2 resource occupancy without exactly one reference', count(*)
  FROM resource_occupancy
 WHERE (booking_id IS NOT NULL) = (block_id IS NOT NULL)
UNION ALL
SELECT 'R3 active resource occupancy differs from booking interval', count(*)
  FROM resource_occupancy ro JOIN booking b ON b.id = ro.booking_id
 WHERE ro.released_at IS NULL AND ro.during <> b.occupied
UNION ALL
SELECT 'R4 duplicate active occupancy per booking/resource', count(*)
  FROM (SELECT booking_id, resource_id FROM resource_occupancy
         WHERE booking_id IS NOT NULL AND released_at IS NULL
         GROUP BY booking_id, resource_id HAVING count(*) > 1) x
UNION ALL
SELECT 'R5 resource occupancy cross-tenant', count(*)
  FROM resource_occupancy ro
  JOIN resource r ON r.id = ro.resource_id
  LEFT JOIN booking b ON b.id = ro.booking_id
 WHERE r.organization_id <> ro.organization_id
    OR (b.id IS NOT NULL AND b.organization_id <> ro.organization_id)
UNION ALL
SELECT 'R6 service_resource cross-tenant', count(*)
  FROM service_resource sr
  JOIN service s ON s.id = sr.service_id
  JOIN resource r ON r.id = sr.resource_id
 WHERE s.organization_id <> sr.organization_id OR r.organization_id <> sr.organization_id
UNION ALL
SELECT 'R7 confirmed booking missing a required resource row', count(*)
  FROM booking b
 WHERE b.status = 'confirmed'
   AND (SELECT count(*) FROM service_resource sr WHERE sr.service_id = b.service_id)
       <> (SELECT count(*) FROM resource_occupancy ro WHERE ro.booking_id = b.id AND ro.released_at IS NULL);
