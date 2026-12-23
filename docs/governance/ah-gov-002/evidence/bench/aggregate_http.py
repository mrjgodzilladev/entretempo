#!/usr/bin/env python3
"""Aggregate AH-GOV-002 HTTP loadgen runs (median across repetitions)."""
import glob
import json
import os
import statistics
import sys
from collections import defaultdict

raw_dir, out_path = sys.argv[1], sys.argv[2]
groups = defaultdict(list)
for path in sorted(glob.glob(os.path.join(raw_dir, '*.json'))):
    base = os.path.basename(path)[:-5]
    name, _, rep = base.rpartition('-r')
    groups[name].append(json.load(open(path))['summary'])


def med(summaries, key):
    vals = [s[key] for s in summaries if s.get(key) is not None]
    return statistics.median(vals) if vals else float('nan')


rows = ['scenario_load\treps\tp50_ms\tp95_ms\tp99_ms\tmax_ms\tthroughput_rps\tstatus_counts\terror_codes']
for name in sorted(groups):
    ss = groups[name]
    status = defaultdict(int)
    codes = defaultdict(int)
    for s in ss:
        for k, v in s.get('by_status', {}).items():
            status[k] += v['count']
        for k, v in s.get('error_codes', {}).items():
            codes[k] += v
    rows.append('\t'.join([
        name, str(len(ss)),
        f"{med(ss,'p50_ms'):.1f}", f"{med(ss,'p95_ms'):.1f}",
        f"{med(ss,'p99_ms'):.1f}", f"{med(ss,'max_ms'):.1f}",
        f"{med(ss,'throughput_rps'):.1f}",
        ','.join(f'{k}={v}' for k, v in sorted(status.items())),
        ','.join(f'{k}={v}' for k, v in sorted(codes.items())) or '-',
    ]))
open(out_path, 'w').write('\n'.join(rows) + '\n')
print('\n'.join(rows))
