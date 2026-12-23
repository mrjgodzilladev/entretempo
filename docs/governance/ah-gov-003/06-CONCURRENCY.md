# 06 — Concurrency

Protocol: advisory locks per organization (shared/exclusive) and per provider
(exclusive), transaction-scoped, plus the GiST exclusion constraint on
`occupancy`. See `docs/governance/ah-gov-001/03-LOCK-PROTOCOL.md`.

## Evidence in this operation

| Scenario | Result | Source |
|---|---|---|
| 100 HTTP clients, same slot | **1×201, 99×409** `booking_conflict`, exactly 1 booking | `bench/book-same-100-final.json` |
| 100×2 HTTP clients, same idempotency key | **1×201, 199×200**, exactly 1 booking | `bench/idem-100x2-final.json` |
| 100 concurrent availability reads | 100×200 | `bench/availability-100-final.json` |
| Race detector (core packages) | PASS | `07-race.log` |
| Concurrent cancel | both calls succeed, one state change, one audit row | `TestAH3ConcurrentCancel` |
| Reschedule, same key | serialized by the idempotency PK | `TestRescheduleConcurrentSameKey` |
| Reschedule, distinct keys | limit holds under races | `TestRescheduleConcurrentDistinctKeys` |
| Cancel × book (both orders) | no overlap; described in R2 | `TestR2CancelVersusBook` |
| Opposite transfers | both fail; originals preserved | integration test 15 |
| Global block × book (both orders) | exactly one side wins | `TestR2GlobalBlockVersusBook` |

No deadlock, timeout or panic caused a test failure in this run. Deadlocks are
also prevented by the lock ordering rules (organization before provider,
providers ascending).

## Latency (real HTTP, one machine)

Final binary, 100 concurrent clients:

| Scenario | p50 | p95 | p99 | max |
|---|---|---|---|---|
| Availability read | 5.8 ms | 21.6 ms | 22.8 ms | 23.0 ms |
| Same-slot booking (all requests) | 79.3 ms | 124.8 ms | 128.6 ms | 130.4 ms |
| Idempotent booking (all requests) | 56.0 ms | 76.2 ms | 83.4 ms | 85.9 ms |

These percentiles describe these runs on this machine. They are not a
scalability claim, a capacity plan or a production promise. No p99.9, failover,
multi-host or network-latency measurement was made.

## Why the double-booking is impossible

Application checks alone can race. The last line is the database exclusion
constraint on the single occupancy ledger. Two transactions may both pass the
availability read, but only one can commit an overlapping occupancy row; the
other receives `23P01`, mapped to a 409. This was proven directly with a
concurrent insert in AH-GOV-002/R2 and is exercised again by the same-slot
tests here.

## Limits

- Clients ran in one process on loopback; no artificial network partition.
- A crash between the outbox write and commit is covered by the transaction,
  but a crash during external delivery is covered by leases, not exactly-once
  delivery (at-least-once with a dedupe log).
- No chaos test of PostgreSQL failure during a booking commit beyond the
  connection-failure mapping test.
