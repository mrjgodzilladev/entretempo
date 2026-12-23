| Cenário | Reps | p50 (ms) | p95 (ms) | p99 (ms) | máx (ms) | deadlocks | falhas | resultados |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| book-block-50 | 3 | 180.2 | 360.0 | 372.9 | 376.6 | 0 | 0 | accepted=3, conflict=147 |
| cancel-same-50 | 3 | 119.5 | 213.6 | 222.3 | 224.0 | 0 | 0 | already_terminal=147, cancelled=3 |
| cancel-distinct-50 | 3 | 175.3 | 294.7 | 305.2 | 309.4 | 0 | 0 | cancelled=150 |
| fail-mid-100 | 3 | nan | nan | nan | nan | 0 | 0 | none |
| idem-100 | 3 | 341.4 | 559.4 | 572.0 | 587.3 | 0 | 0 | created=3, replayed=897 |
| naive-100 | 3 | 40.7 | 64.4 | 64.9 | 65.0 | 0 | 0 | accepted=3, conflict=233, conflict_constraint=64 |
| orgs-100 | 3 | 329.1 | 549.2 | 550.7 | 551.8 | 0 | 0 | accepted=6, conflict=894 |
| providers-100 | 3 | 65.5 | 106.4 | 119.8 | 130.8 | 0 | 0 | accepted=30, conflict=870 |
| recover-100 | 3 | 385.0 | 755.3 | 792.2 | 802.7 | 0 | 0 | accepted=300 |
| resched-same-target-50 | 3 | 146.1 | 270.0 | 280.5 | 282.7 | 0 | 0 | conflict_preserved=147, moved=3 |
| resched-distinct-50 | 3 | 147.7 | 275.8 | 286.7 | 289.1 | 0 | 0 | moved=150 |
| same-1 | 3 | 3.3 | 4.1 | 6.4 | 241.5 | 0 | 0 | accepted=3, conflict=897 |
| same-10 | 3 | 29.9 | 39.1 | 53.8 | 64.3 | 0 | 0 | accepted=3, conflict=897 |
| same-25 | 3 | 78.9 | 119.1 | 140.2 | 151.4 | 0 | 0 | accepted=3, conflict=897 |
| same-50 | 3 | 161.8 | 283.0 | 287.3 | 299.8 | 0 | 0 | accepted=3, conflict=897 |
| same-100 | 3 | 350.2 | 610.5 | 634.3 | 651.4 | 0 | 0 | accepted=3, conflict=897 |
| transfer-50 | 3 | 192.8 | 400.3 | 412.5 | 416.4 | 0 | 0 | moved=150 |
