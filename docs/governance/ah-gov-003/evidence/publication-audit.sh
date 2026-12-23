#!/usr/bin/env bash
# AH-GOV-003 publication exposure audit. Run from the repository root:
#   ./docs/governance/ah-gov-003/evidence/publication-audit.sh
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

REDACT='s#(postgres://[^:/@]+:)[^@]+@#\1[REDACTED]@#g'

echo "# Publication audit $(date -Is)"
echo
echo "## Repository"
echo "root: $(pwd)"
echo "branch: $(git branch --show-current)"
echo "commits:"
git log --format='  %h %s' --all
echo "tracked files: $(git ls-files | wc -l)"
echo "remotes: $(git remote -v | wc -l)"

echo
echo "## Tracked artifact types that must not be public (env/dump/zip/gz/log/key/pem/p12/db)"
found=$(git ls-files | grep -Ei '\.(env|dump|zip|gz|log|pem|key|p12|sqlite|db)$' \
  | grep -v '^docs/governance/ah-gov-003/evidence/' || true)
if [ -n "$found" ]; then printf '%s\n' "$found"; else echo "none (AH-GOV-003 evidence logs are reviewed and allowed)"; fi

echo
echo "## Tracked .env files (except .env.example)"
found=$(git ls-files | grep -E '(^|/)\.env($|\.)' | grep -v '\.env\.example$' || true)
if [ -n "$found" ]; then printf '%s\n' "$found"; else echo "none"; fi

echo
echo "## Real-looking credential patterns in all history"
found=$(git grep -hE '(BEGIN (RSA|OPENSSH|EC|PGP) PRIVATE KEY|AKIA[0-9A-Z]{16}|ghp_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,})' \
  $(git rev-list --all) -- . 2>/dev/null | sed -E "$REDACT" | sort -u || true)
if [ -n "$found" ]; then printf '%s\n' "$found"; else echo "none"; fi

echo
echo "## Credentialed DSNs in all history (redacted; review that they are local examples)"
git grep -hE 'postgres://[^:[:space:]]+:[^@[:space:]]+@' $(git rev-list --all) -- . 2>/dev/null \
  | sed -E "$REDACT" | sort -u | head -40 || true

echo
echo "## E-mail addresses in all history that are not example/test/noreply"
git grep -hoE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' $(git rev-list --all) -- . 2>/dev/null \
  | sort -u | grep -vEi '(example\.(test|com)|users\.noreply\.github\.com|@localhost|test@|admin@|cliente@|prof@|bench-|notif)' | head -40 || true

echo
echo "## Largest tracked files (top 15)"
git ls-files -z | xargs -0 du -h 2>/dev/null | sort -rh | head -15

echo
echo "## Author identities in history"
git log --format='%an <%ae>' --all | sort -u

echo
echo "## Verdict"
echo "No private key, cloud key, bot token or real customer data is expected. Any match above must be reviewed by the owner."
