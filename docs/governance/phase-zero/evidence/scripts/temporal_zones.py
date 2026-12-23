from datetime import datetime, timezone
from zoneinfo import ZoneInfo

zones = [
    "America/Sao_Paulo",
    "Europe/Lisbon",
    "America/New_York",
    "Asia/Kathmandu",
    "Australia/Eucla",
    "America/St_Johns",
]

print("== same instant in several zones ==")
inst = datetime(2026, 7, 15, 12, 0, tzinfo=timezone.utc)
for z in zones:
    print(f"{z:22s} {inst.astimezone(ZoneInfo(z)).isoformat()}")

print("== gap: New York 2026-03-08 02:30 (does not exist) ==")
for fold in (0, 1):
    dt = datetime(2026, 3, 8, 2, 30, tzinfo=ZoneInfo("America/New_York"), fold=fold)
    print(f"fold={fold} offset={dt.utcoffset()} utc={dt.astimezone(timezone.utc).isoformat()}")

print("== fold: New York 2026-11-01 01:30 (ambiguous) ==")
for fold in (0, 1):
    dt = datetime(2026, 11, 1, 1, 30, tzinfo=ZoneInfo("America/New_York"), fold=fold)
    print(f"fold={fold} offset={dt.utcoffset()} utc={dt.astimezone(timezone.utc).isoformat()}")

print("== gap: Lisbon 2026-03-29 01:30 (does not exist) ==")
for fold in (0, 1):
    dt = datetime(2026, 3, 29, 1, 30, tzinfo=ZoneInfo("Europe/Lisbon"), fold=fold)
    print(f"fold={fold} offset={dt.utcoffset()} utc={dt.astimezone(timezone.utc).isoformat()}")
