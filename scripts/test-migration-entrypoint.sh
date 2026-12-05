#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENTRYPOINT="$ROOT/scripts/goose-fly-entrypoint.sh"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

mkdir -p "$TMP/bin"

cat > "$TMP/bin/goose" <<'SH'
#!/bin/sh
set -eu

printf 'goose %s\n' "$*" >> "$TEST_CALLS"

case "$*" in
  validate)
    if [ "${FAIL_VALIDATE:-0}" = "1" ]; then
      exit 10
    fi
    ;;
  up)
    if [ "${FAIL_UP:-0}" = "1" ]; then
      exit 11
    fi
    ;;
  *)
    exit 99
    ;;
esac
SH

cat > "$TMP/bin/migrationplan" <<'SH'
#!/bin/sh
set -eu

printf 'migrationplan %s\n' "$*" >> "$TEST_CALLS"

case "$*" in
  lint)
    if [ "${FAIL_LINT:-0}" = "1" ]; then
      exit 12
    fi
    ;;
  plan)
    if [ "${FAIL_PLAN:-0}" = "1" ]; then
      exit 13
    fi
    ;;
  *)
    exit 99
    ;;
esac
SH

chmod +x "$TMP/bin/goose"
chmod +x "$TMP/bin/migrationplan"

export PATH="$TMP/bin:$PATH"

export TURSO_DATABASE_URL="libsql://test.invalid"
export TURSO_AUTH_TOKEN="test-token-not-a-secret"

export TEST_CALLS="$TMP/calls"

PASS=0

reset_case() {
  : > "$TEST_CALLS"

  unset FAIL_VALIDATE
  unset FAIL_LINT
  unset FAIL_PLAN
  unset FAIL_UP
}

assert_calls() {
  local expected="$1"
  local actual

  actual="$(cat "$TEST_CALLS")"

  if [ "$actual" != "$expected" ]; then
    echo "Unexpected command sequence." >&2
    echo "Expected:" >&2
    printf '%s\n' "$expected" >&2
    echo "Actual:" >&2
    printf '%s\n' "$actual" >&2
    exit 1
  fi

  PASS=$((PASS + 1))
}

expect_failure() {
  if "$@" >/dev/null 2>&1; then
    echo "Expected command to fail: $*" >&2
    exit 1
  fi
}

reset_case

GOOSE_MODE=plan sh "$ENTRYPOINT" >/dev/null

assert_calls "$(printf '%s\n' \
  'goose validate' \
  'migrationplan lint' \
  'migrationplan plan')"

reset_case

GOOSE_MODE=apply sh "$ENTRYPOINT" >/dev/null

assert_calls "$(printf '%s\n' \
  'goose validate' \
  'migrationplan lint' \
  'migrationplan plan' \
  'goose up')"

reset_case

export FAIL_VALIDATE=1

expect_failure env GOOSE_MODE=apply sh "$ENTRYPOINT"

assert_calls 'goose validate'

reset_case

export FAIL_LINT=1

expect_failure env GOOSE_MODE=apply sh "$ENTRYPOINT"

assert_calls "$(printf '%s\n' \
  'goose validate' \
  'migrationplan lint')"

reset_case

export FAIL_PLAN=1

expect_failure env GOOSE_MODE=apply sh "$ENTRYPOINT"

assert_calls "$(printf '%s\n' \
  'goose validate' \
  'migrationplan lint' \
  'migrationplan plan')"

reset_case

export FAIL_UP=1

expect_failure env GOOSE_MODE=apply sh "$ENTRYPOINT"

assert_calls "$(printf '%s\n' \
  'goose validate' \
  'migrationplan lint' \
  'migrationplan plan' \
  'goose up')"

reset_case

expect_failure env GOOSE_MODE=down sh "$ENTRYPOINT"

assert_calls ''

reset_case

expect_failure env GOOSE_MODE=reset sh "$ENTRYPOINT"

assert_calls ''

reset_case

expect_failure env \
  TURSO_AUTH_TOKEN= \
  GOOSE_MODE=apply \
  sh "$ENTRYPOINT"

assert_calls ''

echo "Migration entrypoint: $PASS tests passed."
