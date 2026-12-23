#!/usr/bin/env python3
"""Summarize AH-GOV-001 pgbench runs (median across repetitions)."""
import csv
import statistics
from collections import defaultdict

PATH = "../logs/bench-summary.tsv"

rows = list(csv.DictReader(open(PATH), delimiter="\t"))
groups = defaultdict(list)
for r in rows:
    base = r["run"].rsplit("-r", 1)[0]
    groups[base].append(r)


def med(key, rs):
    vals = [float(r[key]) for r in rs if r[key] not in ("", None)]
    return statistics.median(vals) if vals else float("nan")


print("| Cenário | Reps | p50 (ms) | p95 (ms) | p99 (ms) | máx (ms) | deadlocks | falhas | resultados |")
print("|---|---:|---:|---:|---:|---:|---:|---:|---|")
for name in sorted(groups, key=lambda n: (n.split("-")[0], int(n.split("-")[1]) if n.split("-")[1].isdigit() else 0)):
    rs = groups[name]
    outcomes = defaultdict(int)
    for r in rs:
        for part in (r["outcomes"] or "none").split(","):
            if "=" in part:
                k, v = part.split("=")
                outcomes[k] += int(v)
    out = ", ".join(f"{k}={v}" for k, v in sorted(outcomes.items())) or "none"
    deadlocks = sum(int(r["deadlocks"]) for r in rs)
    failed = sum(int(r["failed"]) for r in rs)
    print(f"| {name} | {len(rs)} | {med('p50_ms', rs):.1f} | {med('p95_ms', rs):.1f} | "
          f"{med('p99_ms', rs):.1f} | {med('max_ms', rs):.1f} | {deadlocks} | {failed} | {out} |")
