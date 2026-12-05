#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

PUBLIC_URL="https://trendinary.com"
ORIGIN_URL="https://trendinary.fly.dev"

EXPECTED_RELEASE="${1:-}"
EXPECTED_COMMIT="${2:-}"

if [[ ! "$EXPECTED_RELEASE" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "Usage: bash scripts/verify-production.sh vX.Y.Z COMMIT_SHA"
  exit 2
fi

if [[ ! "$EXPECTED_COMMIT" =~ ^[0-9a-f]{40}$ ]]; then
  echo "Expected a full 40-character Git commit SHA."
  exit 2
fi

for dependency in curl jq; do
  command -v "$dependency" >/dev/null || {
    echo "Missing dependency: $dependency"
    exit 2
  }
done

WORKDIR="$(mktemp -d)"
trap 'rm -rf "$WORKDIR"' EXIT

CURL=(
  curl
  --silent
  --show-error
  --fail
  --connect-timeout 10
  --max-time 30
)

step() {
  printf '\n== %s ==\n' "$1"
}

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

get_json() {
  local base="$1"
  local path="$2"
  local output="$3"

  echo "GET ${base}${path}"

  "${CURL[@]}" \
    -H 'Accept: application/json' \
    "${base}${path}" > "$output"

  jq -e 'type == "object"' "$output" >/dev/null
}

assert_identity() {
  local file="$1"

  jq -e \
    --arg release "$EXPECTED_RELEASE" \
    --arg commit "$EXPECTED_COMMIT" '
      .ok == true and
      .service == "trendinary" and
      .api_version == "v1" and
      .release == $release and
      .commit == $commit
    ' "$file" >/dev/null || {
      jq . "$file"
      fail "Runtime identity mismatch"
    }
}

assert_status() {
  local path="$1"
  local expected="$2"
  local actual

  actual="$(
    curl \
      --silent \
      --show-error \
      --connect-timeout 10 \
      --max-time 30 \
      --output "$WORKDIR/status-body" \
      --write-out '%{http_code}' \
      "${PUBLIC_URL}${path}"
  )"

  echo "GET ${path}: HTTP ${actual}"

  [[ "$actual" == "$expected" ]] ||
    fail "Expected HTTP ${expected}, got ${actual}"
}

step "Release verification"

echo "Release: $EXPECTED_RELEASE"
echo "Commit:  $EXPECTED_COMMIT"
echo "UTC:     $(date -u '+%Y-%m-%dT%H:%M:%SZ')"

step "Origin and edge deployment identity"

for base in "$ORIGIN_URL" "$PUBLIC_URL"; do
  get_json "$base" \
    "/api/v1/healthz" \
    "$WORKDIR/health.json"

  assert_identity "$WORKDIR/health.json"

  get_json "$base" \
    "/api/v1/readyz" \
    "$WORKDIR/ready.json"

  assert_identity "$WORKDIR/ready.json"

  jq -e '.database == "ready"' \
    "$WORKDIR/ready.json" >/dev/null ||
    fail "Database is not ready"
done

step "Cloudflare routing"

"${CURL[@]}" \
  -D "$WORKDIR/headers" \
  -o /dev/null \
  "$PUBLIC_URL/api/v1/healthz"

tr -d '\r' < "$WORKDIR/headers" |
  grep -Eiq '^x-trendinary-edge:[[:space:]]*cloudflare[[:space:]]*$' ||
  fail "Cloudflare edge header missing"

step "Existing canonical production smoke suite"

TRENDINARY_BASE_URL="$PUBLIC_URL" \
TRENDINARY_EXPECTED_RELEASE="$EXPECTED_RELEASE" \
TRENDINARY_EXPECTED_COMMIT="$EXPECTED_COMMIT" \
  bash "$ROOT/.github/scripts/production-smoke.sh"

step "Current trend detail"

get_json "$PUBLIC_URL" \
  "/api/v1/trends" \
  "$WORKDIR/trends.json"

SLUG="$(
  jq -er '
    .data[0].slug |
    select(type == "string" and length > 0)
  ' "$WORKDIR/trends.json"
)"

ENCODED_SLUG="$(
  jq -rn --arg slug "$SLUG" '$slug | @uri'
)"

get_json "$PUBLIC_URL" \
  "/api/v1/trends/$ENCODED_SLUG" \
  "$WORKDIR/detail.json"

jq -e '.data | type == "object"' \
  "$WORKDIR/detail.json" >/dev/null

get_json "$PUBLIC_URL" \
  "/api/v1/trends/$ENCODED_SLUG/history?limit=48" \
  "$WORKDIR/history.json"

jq -e '
  has("data") and
  (.data == null or (.data | type == "array")) and
  (.meta | type == "object")
' "$WORKDIR/history.json" >/dev/null

get_json "$PUBLIC_URL" \
  "/api/v1/trends/$ENCODED_SLUG/propagation" \
  "$WORKDIR/propagation.json"

jq -e '
  has("data") and
  (.data == null or (.data | type == "array"))
' "$WORKDIR/propagation.json" >/dev/null

get_json "$PUBLIC_URL" \
  "/api/v1/trends/$ENCODED_SLUG/explanation" \
  "$WORKDIR/explanation.json"

jq -e '.data | type == "object"' \
  "$WORKDIR/explanation.json" >/dev/null

step "PEEP and FOMO"

get_json "$PUBLIC_URL" \
  "/api/v1/peep?limit=12" \
  "$WORKDIR/peep.json"

jq -e '
  has("data") and
  (.data == null or (
    (.data | type == "array") and
    (.data | length <= 12)
  )) and
  (.meta | type == "object")
' "$WORKDIR/peep.json" >/dev/null

get_json "$PUBLIC_URL" \
  "/api/v1/fomo?limit=7&hours=24" \
  "$WORKDIR/fomo.json"

jq -e '
  has("data") and
  (.data == null or (
    (.data | type == "array") and
    (.data | length <= 7)
  )) and
  .meta.hours == 24 and
  .meta.limit == 7
' "$WORKDIR/fomo.json" >/dev/null

step "Public API error behavior"

assert_status "/api/v1/peep?limit=0" 400
assert_status "/api/v1/fomo?hours=169" 400

step "Mastodon pilot telemetry"

get_json "$PUBLIC_URL" \
  "/api/v1/health/streams" \
  "$WORKDIR/streams.json"

jq '
  [
    .data.sources[]? |
    select(
      [.id, .name, .url, .kind] |
      map(. // "" | tostring) |
      join(" ") |
      test("mastodon"; "i")
    )
  ]
' "$WORKDIR/streams.json" > "$WORKDIR/mastodon.json"

jq . "$WORKDIR/mastodon.json"

jq -e '
  def epoch:
    sub("\\.[0-9]+Z$"; "Z") |
    fromdateiso8601;

  [.[] | select(.enabled == true)] as $enabled |

  ($enabled | length > 0) and

  all($enabled[];
    (.successes // 0) > 0 and
    (.failures // 0) == 0 and
    (
      (.last_success_at | type == "string") and
      (
        (.last_success_at | epoch) >=
        (
          now -
          ([600, ((.cadence // 0) / 1000000000 * 3)] | max)
        )
      )
    )
  )
' "$WORKDIR/mastodon.json" >/dev/null ||
  fail "Mastodon pilot is disabled, stale or degraded"

step "Source fleet acceptance evidence"

jq '
  .data.sources |
  map({
    id,
    name,
    enabled,
    last_success_at,
    failures,
    cached_signals,
    signals_produced,
    cadence
  })
' "$WORKDIR/streams.json"

step "Public chart provenance evidence"

jq '
  [
    .data[] |
    {
      rank,
      slug,
      confidence_tier,
      provenance
    }
  ]
' "$WORKDIR/trends.json"

step "Verification complete"

echo "PASS: automated production verification"
echo "Release: $EXPECTED_RELEASE"
echo "Commit: $EXPECTED_COMMIT"
echo "Manual source, security and recovery acceptance still required."
