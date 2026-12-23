#!/usr/bin/env bash
# Enforces the M1 module dependency contracts documented in docs/architecture/modules.md.
set -euo pipefail
cd "$(dirname "$0")/.."

fail=0

no_internal() {
  local pkg="$1" imports="$2"
  if grep -qE 'appointmenthub\.local/app/internal/' <<<"$imports"; then
    echo "FAIL: $pkg must not import internal packages: $imports"
    fail=1
  else
    echo "PASS: $pkg has no internal imports"
  fi
}

forbidden() {
  local pkg="$1" imports="$2" target="$3"
  if grep -q "$target" <<<"$imports"; then
    echo "FAIL: $pkg imports forbidden $target"
    fail=1
  else
    echo "PASS: $pkg does not import $target"
  fi
}

while IFS='|' read -r pkg imports; do
  case "$pkg" in
    */internal/config|*/internal/apperr|*/internal/logging|*/internal/i18n)
      no_internal "$pkg" "$imports" ;;
    */internal/health)
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/database'
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/httpserver'
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/migrate' ;;
    */internal/database)
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/httpserver'
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/health' ;;
    */internal/migrate)
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/httpserver' ;;
    */internal/httpserver)
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/database'
      forbidden "$pkg" "$imports" 'appointmenthub.local/app/internal/migrate' ;;
  esac
done < <(go list -f '{{.ImportPath}}|{{join .Imports " "}}' ./...)

if [ "$fail" -ne 0 ]; then
  echo 'boundary check FAILED' >&2
  exit 1
fi
echo 'boundary check OK'
