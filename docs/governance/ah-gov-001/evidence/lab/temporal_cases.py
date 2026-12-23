"""AH-GOV-001: compare gap/fold resolution across libraries (Python side)."""
from datetime import datetime, timezone
from zoneinfo import ZoneInfo

CASES = [
    ("NY gap", datetime(2026, 3, 8, 2, 30), "America/New_York"),
    ("NY fold", datetime(2026, 11, 1, 1, 30), "America/New_York"),
    ("Lisboa gap", datetime(2026, 3, 29, 1, 30), "Europe/Lisbon"),
    ("Lisboa fold", datetime(2026, 10, 25, 1, 30), "Europe/Lisbon"),
    ("Sao Paulo (sem DST)", datetime(2026, 3, 8, 2, 30), "America/Sao_Paulo"),
    ("Kathmandu +05:45", datetime(2026, 3, 8, 2, 30), "Asia/Kathmandu"),
    ("Eucla +08:45", datetime(2026, 3, 8, 2, 30), "Australia/Eucla"),
    ("St Johns", datetime(2026, 3, 8, 2, 30), "America/St_Johns"),
]

print("caso | fuso | fold=0 (offset, UTC) | fold=1 (offset, UTC) | ambiguidade detectada")
for label, wall, zone in CASES:
    z = ZoneInfo(zone)
    rows = []
    for fold in (0, 1):
        dt = wall.replace(tzinfo=z, fold=fold)
        rows.append((dt.utcoffset(), dt.astimezone(timezone.utc)))
    ambiguous = rows[0][1] != rows[1][1] and rows[0][0] != rows[1][0]
    print(f"{label} | {zone} | {rows[0][0]} {rows[0][1].isoformat()} | "
          f"{rows[1][0]} {rows[1][1].isoformat()} | {ambiguous}")
