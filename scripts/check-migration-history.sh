#!/usr/bin/env bash
set -euo pipefail

BASE="${1:-}"

if [ -z "$BASE" ]; then
  echo "usage: $0 <trusted-base-commit>" >&2
  exit 2
fi

git rev-parse --verify "${BASE}^{commit}" >/dev/null

# Existing migrations cannot be deleted, renamed, or modified.
# Only additional SQL files are permitted.
if ! git diff --exit-code \
  --no-renames \
  --diff-filter=DMRTUXB \
  "$BASE" HEAD -- 'migrations/*.sql'; then
  echo "Existing migration history is immutable." >&2
  exit 1
fi

# Preserve the original deployed history even if the supplied
# comparison base comes from a later release.
LEGACY_BASE="b391f41c18545cc1ea6d6b681a8ba7110270399a"

git rev-parse --verify "${LEGACY_BASE}^{commit}" >/dev/null

if ! git diff --exit-code \
  "$LEGACY_BASE" HEAD -- \
  migrations/00001_baseline.sql \
  migrations/00002_following_intelligence.sql \
  migrations/00003_top20_chart.sql \
  migrations/00004_signal_membership_index.sql \
  migrations/00005_runtime_seed_data.sql; then
  echo "Grandfathered migration history changed." >&2
  exit 1
fi

echo "Migration history is unchanged."
