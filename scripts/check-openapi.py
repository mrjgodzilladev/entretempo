#!/usr/bin/env python3
"""Verify that docs/api/openapi.yaml matches the routes registered in Go.

No third-party dependency beyond PyYAML. Run from the repository root.
"""
import re
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
SPEC = ROOT / "docs" / "api" / "openapi.yaml"
SERVER_DIR = ROOT / "internal" / "httpserver"

PATTERNS = [
    re.compile(r'mux\.Handle(?:Func)?\("([A-Z]+) ([^"]+)"'),
    re.compile(r'route\("([A-Z]+) ([^"]+)"'),
]


def go_routes() -> set[tuple[str, str]]:
    routes = set()
    for path in sorted(SERVER_DIR.glob("*.go")):
        if path.name.endswith("_test.go"):
            continue
        text = path.read_text()
        for pattern in PATTERNS:
            for method, route in pattern.findall(text):
                route = route.replace("{$}", "")
                routes.add((method.lower(), route))
    return routes


def spec_routes(spec: dict) -> set[tuple[str, str]]:
    routes = set()
    for path, item in spec.get("paths", {}).items():
        for method in item:
            if method.lower() in {"get", "post", "put", "patch", "delete", "head", "options"}:
                routes.add((method.lower(), path))
    return routes


def main() -> int:
    spec = yaml.safe_load(SPEC.read_text())
    go = go_routes()
    documented = spec_routes(spec)

    # Static assets and the SPA root are not part of the API document.
    go = {(m, p) for (m, p) in go if p.startswith("/api/") or p in {"/healthz", "/readyz", "/metrics"}}

    missing = sorted(go - documented)
    extra = sorted(documented - go)
    for method, path in missing:
        print(f"MISSING in OpenAPI: {method.upper()} {path}")
    for method, path in extra:
        print(f"STALE in OpenAPI:   {method.upper()} {path}")

    problems = 0
    for path, item in spec.get("paths", {}).items():
        if not isinstance(item, dict) or not any(k in item for k in ("get", "post", "put", "patch", "delete")):
            print(f"NO OPERATION: {path}")
            problems += 1
        if path.startswith("/api/v1/admin/"):
            for method, op in item.items():
                if method in {"get", "post", "put", "patch", "delete"} and "security" not in op:
                    print(f"MISSING SECURITY: {method.upper()} {path}")
                    problems += 1

    if missing or extra or problems:
        return 1
    print(f"OpenAPI OK: {len(documented)} documented operations match the Go routes")
    return 0


if __name__ == "__main__":
    sys.exit(main())
