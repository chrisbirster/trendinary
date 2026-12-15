#!/usr/bin/env bash
# Invoke from the repository root on an isolated Linux runner with cached modules.
set -euo pipefail
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly
go version
candidate="$(pwd -P)"
case "${1:-}" in
  "") ;;
  --compare)
    reference="$candidate/release-reference"
    node --input-type=module -e "import {verifyPair} from './scripts/edition-routes.mjs'; verifyPair()"
    node --input-type=module - "$scratch/overlay.json" <<'JS'
import {writeFileSync} from 'node:fs'
import {resolve} from 'node:path'
const file='internal/scanner/edition_budget_test.go'
writeFileSync(process.argv[2],JSON.stringify({Replace:{[resolve('release-reference',file)]:resolve(file)}}))
JS
    ;;
  *) echo "Usage: bash scripts/edition-budget.sh [--compare]" >&2; exit 2 ;;
esac

measure() (
  local label="$1" root="$2"
  shift 2
  cd "$root"
  echo "Measuring $label"
  CGO_ENABLED=0 go test -c "$@" -o "$scratch/$label.test" ./internal/scanner
  chmod 0555 "$scratch/$label.test"
  # Only mount the compiled test, never the checkout, runner environment or database.
  docker run --rm --network=none --read-only --user 65534:65534 \
    --cap-drop=ALL --security-opt=no-new-privileges --pids-limit=64 \
    --memory=256m --memory-swap=256m --cpus=1 \
    --tmpfs /tmp:rw,nosuid,nodev,noexec,size=16m,mode=1777 \
    --mount "type=bind,source=$scratch/$label.test,target=/scanner.test,readonly" \
    --env GOMAXPROCS=1 --env GOMEMLIMIT=192MiB --env RUN_EDITION_BUDGET=1 \
    ubuntu:24.04 /scanner.test -test.run '^TestEditionBudget$' -test.v -test.count=1 -test.timeout=4m \
    | tee "$scratch/$label.metrics"
  grep -q '^--- PASS: TestEditionBudget ' "$scratch/$label.metrics"
  grep -q 'budget scans=30 p95=' "$scratch/$label.metrics"
  sed -n 's/^.*EDITION_TRACE /EDITION_TRACE /p' "$scratch/$label.metrics" > "$scratch/$label.trace"
  awk 'NF != 7 || $2 != NR || length($5) != 64 || $6 < 1 {exit 1} END {if (NR != 30) exit 1}' "$scratch/$label.trace"
)

if [[ "${1:-}" == "--compare" ]]; then
  measure reference "$reference" "-overlay=$scratch/overlay.json"
fi
measure candidate "$candidate"
if [[ "${1:-}" == "--compare" ]]; then
  diff -u "$scratch/reference.trace" "$scratch/candidate.trace"
  echo 'Matched 30 scan cutoffs, chart projections, direct history counts and warning counts.'
fi
