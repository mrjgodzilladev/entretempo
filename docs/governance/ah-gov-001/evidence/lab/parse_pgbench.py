#!/usr/bin/env python3
"""Parse a pgbench per-transaction log and emit latency percentiles.

Log line format (pgbench -l):
  client_id transaction_no latency_us script_no time_epoch time_us [lag]

Only completed transactions appear in the log. Failed/aborted transactions are
reported separately by pgbench and are NOT in these percentiles.
"""
import json
import statistics
import sys


def pctl(values, p):
    if not values:
        return None
    k = (len(values) - 1) * p
    f = int(k)
    c = min(f + 1, len(values) - 1)
    return round(values[f] + (values[c] - values[f]) * (k - f), 3)


def summarize(values):
    values = sorted(values)
    return {
        "n": len(values),
        "mean_ms": round(statistics.mean(values), 3) if values else None,
        "p50_ms": pctl(values, 0.50),
        "p95_ms": pctl(values, 0.95),
        "p99_ms": pctl(values, 0.99),
        "max_ms": round(max(values), 3) if values else None,
    }


def main(path):
    overall, by_script = [], {}
    with open(path, encoding="utf-8", errors="replace") as fh:
        for line in fh:
            parts = line.split()
            if len(parts) < 6:
                continue
            try:
                latency_us = int(parts[2])
                script = int(parts[3])
            except ValueError:
                continue
            ms = latency_us / 1000.0
            overall.append(ms)
            by_script.setdefault(script, []).append(ms)
    out = {
        "all": summarize(overall),
        "by_script": {str(k): summarize(v) for k, v in sorted(by_script.items())},
    }
    print(json.dumps(out))


if __name__ == "__main__":
    main(sys.argv[1])
