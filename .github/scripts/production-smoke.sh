#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${TRENDINARY_BASE_URL:-https://trendinary.com}"
EXPECTED_RELEASE="${TRENDINARY_EXPECTED_RELEASE:-}"
EXPECTED_COMMIT="${TRENDINARY_EXPECTED_COMMIT:-}"
CURL=(curl --fail --show-error --silent --retry 8 --retry-all-errors --retry-delay 5 --connect-timeout 10 --max-time 30)

workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT

check_json() {
  local path="$1"
  local filter="$2"
  local output="$workdir/$(printf '%s' "$path" | tr '/?' '__').json"

  echo "smoke: GET ${BASE_URL}${path}"
  if "${CURL[@]}" "${BASE_URL}${path}" >"$output"; then
    :
  else
    local status=$?
    echo "::error::Smoke request failed (curl exit ${status}): ${BASE_URL}${path}"
    if [[ "$BASE_URL" == "https://trendinary.com" && "$path" == "/api/v1/healthz" ]]; then
      echo "smoke: diagnostic probes (do not override the public smoke failure)"
      local url
      for url in "https://trendinary.com/api/v1/healthz" "https://trendinary.fly.dev/api/v1/healthz" "https://trendinary.fly.dev/api/v1/readyz"; do
        printf 'smoke: probe %s\n' "$url"
        curl --silent --show-error --output /dev/null --connect-timeout 5 --max-time 15 \
          --write-out 'http=%{http_code} remote_ip=%{remote_ip} dns=%{time_namelookup}s tcp=%{time_connect}s tls=%{time_appconnect}s first_byte=%{time_starttransfer}s total=%{time_total}s\n' \
          "$url" || true
      done
    fi
    return "$status"
  fi
  if ! jq -e --arg expected_release "$EXPECTED_RELEASE" --arg expected_commit "$EXPECTED_COMMIT" "$filter" "$output" >/dev/null; then
    echo "::error::Unexpected response from ${BASE_URL}${path}"
    jq . "$output" || cat "$output"
    return 1
  fi
  jq -c . "$output"
}

check_runtime_health() {
  local path="/api/v1/health/streams"
  local output="$workdir/runtime-health.json"
  local attempts="${TRENDINARY_SMOKE_RUNTIME_ATTEMPTS:-30}"
  local delay="${TRENDINARY_SMOKE_RUNTIME_DELAY_SECONDS:-5}"
  local attempt
  local filter
  filter="$(cat <<'JQ'
def epoch: sub("\\.[0-9]+Z$"; "Z") | fromdateiso8601;
.data as $d |
($d | type == "object" and has("jetstream") and has("scanner") and has("window")) and
($d.jetstream.enabled == true and (
  $d.jetstream.connected == true and
  ($d.jetstream.last_event_at? | type == "string") and
  (($d.jetstream.last_event_at | epoch) >= (now - 600))
)) and
($d.scanner.enabled == true and (
  ($d.scanner.last_success_at? | type == "string") and
  (($d.scanner.last_success_at | epoch) >= (now - 900)) and
  ($d.scanner.signals // 0) >= 20 and
  ($d.scanner.running != true or (
    ($d.scanner.last_started_at? | type == "string") and
    (($d.scanner.last_started_at | epoch) >= (now - 180))
  ))
))
JQ
)"

  for attempt in $(seq 1 "$attempts"); do
    echo "smoke: GET ${BASE_URL}${path} (runtime attempt ${attempt}/${attempts})"
    if "${CURL[@]}" "${BASE_URL}${path}" >"$output" && jq -e "$filter" "$output" >/dev/null; then
      jq -c . "$output"
      return 0
    fi
    if [ "$attempt" -lt "$attempts" ]; then
      sleep "$delay"
    fi
  done

  echo "::error::Trendinary runtime is degraded: scanner and Jetstream must both be enabled; Jetstream must be connected with a real event <10m old; scanner success must be <15m old and contain a meaningful discovery batch."
  jq . "$output" || cat "$output"
  return 1
}

# Allow a bounded cold-start window, but keep the exact same chart predicate.
check_chart() {
  local filter="$1"
  local output="$workdir/chart.json"
  local attempts="${TRENDINARY_SMOKE_CHART_ATTEMPTS:-24}"
  local delay="${TRENDINARY_SMOKE_CHART_DELAY_SECONDS:-5}"
  local attempt
  for attempt in $(seq 1 "$attempts"); do
    echo "smoke: GET ${BASE_URL}/api/v1/trends (chart attempt ${attempt}/${attempts})"
    if curl --fail --show-error --silent --connect-timeout 5 --max-time 10 \
      "${BASE_URL}/api/v1/trends" >"$output" && jq -e "$filter" "$output" >/dev/null; then
      jq -c . "$output"
      return 0
    fi
    if [ "$attempt" -lt "$attempts" ]; then
      sleep "$delay"
    fi
  done
  echo "::error::Production chart did not satisfy all quality assertions within the warm-up budget."
  if [ -s "$output" ]; then
    jq . "$output" || cat "$output"
  fi
  return 1
}

check_json "/api/v1/healthz" '.ok == true and .service == "trendinary" and .api_version == "v1" and ($expected_release == "" or .release == $expected_release) and ($expected_commit == "" or .commit == $expected_commit) and .following == true and .web_push == true'
check_json "/api/v1/readyz" '.ok == true and .service == "trendinary" and .api_version == "v1" and ($expected_release == "" or .release == $expected_release) and ($expected_commit == "" or .commit == $expected_commit) and .database == "ready"'
check_runtime_health
check_chart '
  (.data | type == "array") and
  (.data | length) == 20 and
  ([.data[].rank] == [range(1; 21)]) and
  all(.data[];
    ((.slug // "") as $slug |
      ($slug != "at-protocol" and
       $slug != "midnight-sun" and
       $slug != "aster-1" and
       $slug != "that-blue-chair" and
       $slug != "orbit-cup" and
       $slug != "quiet-quitting-2")) and
    ((.timeline // []) | length) >= 1 and
    ((.aliases // []) | length) <= 12 and
    (.confidence_tier == "EMERGING" or .confidence_tier == "CORROBORATED" or .confidence_tier == "CONFIRMED") and
    (.provenance.publisher_count | type == "number") and
    (.provenance.platform_count | type == "number") and
    (.provenance.signal_count | type == "number") and
    (.provenance.publisher_count >= 1) and
    ((.chart.movement // "") | type == "string") and
    ((.chart.movement // "") | length) > 0 and
    (([.sources[]?.domain] | unique) as $domains |
      (($domains | length) != 1 or $domains[0] != "wikipedia.org"))
  )
'
check_runtime_health
check_json "/api/v1/following/push/public-key" '.data.public_key | type == "string" and length > 40'

echo "smoke: production API healthy; Top 20 ranks, provenance, confidence, and chart movement satisfy release invariants"
