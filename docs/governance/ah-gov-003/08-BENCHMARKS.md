# 08 — Benchmarks

Real HTTP measurements from `tools/loadgen` against the final binary. No
number here is estimated or extrapolated.

## Environment

- CPU: AMD Ryzen 7 5700G (16 hardware threads), 30 GiB RAM, Linux.
- PostgreSQL 18.7 in a local Podman container, same machine.
- Server: `./bin/appointmenthub serve`, loopback `127.0.0.1:18080`, default
  `DB_MAX_CONNS=10`, rate limits raised so they do not mask results.
- Client: one Go process, 500 idle connections, 100 concurrent clients.
- Shared machine: other workloads may have been running. This is not a
  controlled lab and not a production sizing test.

## Results (final binary)

| Scenario | Requests | Outcomes | p50 | p95 | p99 | max |
|---|---|---|---|---|---|---|
| Availability read | 100 | 100×200 | 5.8 ms | 21.6 ms | 22.8 ms | 23.0 ms |
| Same-slot booking | 100 | **1×201**, 99×409 `booking_conflict` | 79.3 ms | 124.8 ms | 128.6 ms | 130.4 ms |
| Idempotent booking, same key | 200 | **1×201**, 199×200 | 56.0 ms | 76.2 ms | 83.4 ms | 85.9 ms |

Database verification after the runs: exactly one booking at each contested
start (`2027-01-19T13:00Z` and `2027-01-19T14:00Z`).

Raw JSON: `evidence/bench/availability-100-final.json`,
`book-same-100-final.json`, `idem-100x2-final.json`. An earlier run on the
previous binary (same scheduling code) produced comparable numbers:
same-slot p95 134.7 ms, idempotent p95 84.8 ms.

## Interpretation

- The same-slot path is limited by serialization on the provider lock: 99
  requests wait for the winner and then fail the availability check or the
  exclusion constraint. It is correctness-first, not throughput-first.
- Idempotent retries are cheaper than conflicts because they replay a stored
  row.
- Availability reads are fast on this small synthetic dataset.

## What was NOT measured

- p99.9, sustained load, soak/leak tests, connection-pool exhaustion.
- Multiple hosts, network latency, TLS, reverse proxy, or failover.
- Large datasets (thousands of providers/bookings per organization).
- Memory/CPU profiles or query plans.
- Frontend performance (the prior Lighthouse evidence is historical).

Therefore: **no scalability, capacity or SLA claim** is made.
