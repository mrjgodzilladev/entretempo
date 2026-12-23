#!/usr/bin/env bash
# Fail on committed secrets. Scans tracked files (or the working tree outside
# Git), excluding generated/vendor directories. It is a heuristic, not a
# replacement for GitHub secret scanning or gitleaks.
set -euo pipefail
cd "$(dirname "$0")/.."

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  files=$(git ls-files)
else
  files=$(find . -type f \
    -not -path './web/node_modules/*' -not -path './web/dist/*' -not -path './bin/*' \
    -not -path './.git/*' -not -path './.playwright-mcp/*' | sed 's#^\./##')
fi

pattern='BEGIN (RSA|OPENSSH|EC|PGP) PRIVATE KEY|AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}'
found=0
while IFS= read -r file; do
  [ -f "$file" ] || continue
  if matches=$(grep -nEI "$pattern" "$file" 2>/dev/null); then
    printf '%s\n%s\n' "$file" "$matches"
    found=1
  fi
done <<< "$files"

if [ "$found" -ne 0 ]; then
  echo 'FAIL: possible secret found' >&2
  exit 1
fi
echo 'secret scan OK: no credential pattern in tracked files'
