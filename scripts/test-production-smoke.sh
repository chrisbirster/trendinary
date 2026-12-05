#!/usr/bin/env bash
# Offline fixtures: no real HTTP or production credentials are used.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fixtures="$(mktemp -d)"
trap 'rm -rf "$fixtures"' EXIT
mkdir -p "$fixtures/bin"
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
jq -n '{ok:true,service:"trendinary",api_version:"v1",release:"v0.6.7",commit:"fixture",following:true,web_push:true,database:"ready"}' > "$fixtures/health.json"
jq -n --arg now "$now" '{data:{jetstream:{enabled:true,connected:true,last_event_at:$now},scanner:{enabled:true,last_success_at:$now,signals:100,running:false},window:{}}}' > "$fixtures/runtime.json"
jq -n '{data:[range(1;21)|{rank:.,slug:("fixture-"+tostring),timeline:[{}],aliases:[],confidence_tier:"EMERGING",provenance:{publisher_count:1,platform_count:1,signal_count:1},chart:{movement:"NEW"},sources:[{domain:"example.com"}]}]}' > "$fixtures/chart.json"
cat > "$fixtures/bin/curl" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "${@: -1}" in
 */healthz|*/readyz) cat "$FIXTURES/health.json" ;;
 */health/streams)
  case "$SCENARIO" in
   scanner-disabled) jq '.data.scanner.enabled=false' "$FIXTURES/runtime.json" ;;
   jetstream-disabled) jq '.data.jetstream.enabled=false' "$FIXTURES/runtime.json" ;;
   *) cat "$FIXTURES/runtime.json" ;;
  esac ;;
 */trends)
  case "$SCENARIO" in
   empty) echo '{"data":[]}' ;;
   short) jq '.data |= .[:19]' "$FIXTURES/chart.json" ;;
   badrank) jq '.data[0].rank=2' "$FIXTURES/chart.json" ;;
   badprovenance) jq '.data[0].provenance.publisher_count=0' "$FIXTURES/chart.json" ;;
   wikipedia) jq '.data[0].sources=[{domain:"wikipedia.org"}]' "$FIXTURES/chart.json" ;;
   excluded) jq '.data[0].slug="at-protocol"' "$FIXTURES/chart.json" ;;
   warmup) if [[ ! -e "$FIXTURES/warmed" ]]; then touch "$FIXTURES/warmed"; echo '{"data":[]}'; else cat "$FIXTURES/chart.json"; fi ;;
   *) cat "$FIXTURES/chart.json" ;;
  esac ;;
 */following/push/public-key) echo '{"data":{"public_key":"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"}}' ;;
 *) exit 22 ;;
esac
MOCK
chmod +x "$fixtures/bin/curl"
export FIXTURES="$fixtures" PATH="$fixtures/bin:$PATH"
export TRENDINARY_BASE_URL="https://fixture.invalid" TRENDINARY_EXPECTED_RELEASE=v0.6.7 TRENDINARY_EXPECTED_COMMIT=fixture
export TRENDINARY_SMOKE_RUNTIME_ATTEMPTS=2 TRENDINARY_SMOKE_RUNTIME_DELAY_SECONDS=0
export TRENDINARY_SMOKE_CHART_ATTEMPTS=2 TRENDINARY_SMOKE_CHART_DELAY_SECONDS=0
run_case() {
 local expected="$1"; export SCENARIO="$2"; rm -f "$fixtures/warmed"
 local actual=fail
 if bash "$ROOT/.github/scripts/production-smoke.sh" > "$fixtures/log" 2>&1; then actual=pass; fi
 if [[ "$actual" != "$expected" ]]; then cat "$fixtures/log"; echo "FAIL: $SCENARIO expected=$expected actual=$actual" >&2; exit 1; fi
 echo "PASS: $SCENARIO ($actual)"
}
run_case pass healthy
run_case pass warmup
for scenario in scanner-disabled jetstream-disabled empty short badrank badprovenance wikipedia excluded; do run_case fail "$scenario"; done
