#!/usr/bin/env bash
# Invoke from the repository root on an isolated Linux runner with cached modules.
set -euo pipefail
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly
go version
CGO_ENABLED=0 go test -c -o "$scratch/scanner.test" ./internal/scanner
chmod 0555 "$scratch/scanner.test"
# Only mount the compiled test, never the checkout, runner environment or database.
docker run --rm --network=none --read-only --user 65534:65534 \
  --cap-drop=ALL --security-opt=no-new-privileges --pids-limit=64 \
  --memory=256m --memory-swap=256m --cpus=1 \
  --tmpfs /tmp:rw,nosuid,nodev,noexec,size=16m,mode=1777 \
  --mount "type=bind,source=$scratch/scanner.test,target=/scanner.test,readonly" \
  --env GOMAXPROCS=1 --env GOMEMLIMIT=192MiB --env RUN_EDITION_BUDGET=1 \
  ubuntu:24.04 /scanner.test -test.run '^TestEditionBudget$' -test.v -test.count=1 -test.timeout=4m \
  | tee "$scratch/metrics"
grep -q '^--- PASS: TestEditionBudget ' "$scratch/metrics"
grep -q 'budget scans=30 p95=' "$scratch/metrics"
