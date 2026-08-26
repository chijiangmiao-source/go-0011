#!/usr/bin/env bash
set -euo pipefail

tmp=".benzhi-smoke.$$"
bin="$tmp/starshipbuoy"

cleanup() {
  if [[ -d "$tmp" ]]; then
    find "$tmp" -type f -delete
    find "$tmp" -depth -type d -empty -delete
  fi
}
trap cleanup EXIT

mkdir -p "$tmp"
go build -trimpath -o "$bin" ./cmd/starshipbuoy

cat > "$tmp/config.json" <<'JSON'
{
  "schema_version": 1,
  "relay_priority": ["satellite", "rescue_vessel", "shore_station"],
  "buoys": [
    {
      "id": "buoy-smoke",
      "sequence_modulus": 8,
      "max_forward_jump": 4,
      "reorder_window": 1,
      "allowed_drift_ppm": 200000,
      "max_anchor_distance": 10000000000,
      "max_anchor_gap": 60000000000,
      "max_sync_uncertainty_ns": 1000
    }
  ]
}
JSON

cat > "$tmp/relay-a.jsonl" <<'JSONL'
{"buoy_id":"buoy-smoke","session_id":"session-a","sequence":0,"device_time":"2026-08-26T00:00:00Z","received_time":"2026-08-26T00:00:00Z","relay_source":"satellite","event_type":"time_sync","payload":{"reference_time":"2026-08-26T00:00:10Z","uncertainty_ns":10}}
{"buoy_id":"buoy-smoke","session_id":"session-a","sequence":1,"device_time":"2026-08-26T00:00:05Z","received_time":"2026-08-26T00:00:05Z","relay_source":"rescue_vessel","event_type":"sample","payload":{"depth":12.5,"ok":true}}
JSONL

cat > "$tmp/relay-b.jsonl" <<'JSONL'
{"buoy_id":"buoy-smoke","session_id":"session-a","sequence":2,"device_time":"2026-08-26T00:00:10Z","received_time":"2026-08-26T00:00:10Z","relay_source":"shore_station","event_type":"time_sync","payload":{"reference_time":"2026-08-26T00:00:20Z","uncertainty_ns":10}}
JSONL

"$bin" validate --config "$tmp/config.json" "$tmp/relay-a.jsonl" "$tmp/relay-b.jsonl" > "$tmp/issues.jsonl"
if [[ -s "$tmp/issues.jsonl" ]]; then
  printf 'validate produced unexpected issues\n' >&2
  exit 1
fi

"$bin" rebuild \
  --config "$tmp/config.json" \
  --timeline "$tmp/timeline.jsonl" \
  --report "$tmp/report.json" \
  --evidence-dir "$tmp/evidence" \
  --work-dir "$tmp/work" \
  --memory-mib 1 \
  --max-open-files 2 \
  "$tmp/relay-b.jsonl" "$tmp/relay-a.jsonl"

"$bin" explain --evidence-dir "$tmp/evidence" --buoy buoy-smoke --sequence 1 > "$tmp/explain.jsonl"

timeline_response="$(cat "$tmp/timeline.jsonl")"
report_response="$(cat "$tmp/report.json")"
explain_response="$(cat "$tmp/explain.jsonl")"

[[ "$timeline_response" == *'"corrected_time":"2026-08-26T00:00:15Z"'* ]]
[[ "$timeline_response" == *'"time_confidence":"high"'* ]]
[[ "$report_response" == *'"valid_records":3'* ]]
[[ "$explain_response" == *'"logical_sequence":1'* ]]

printf 'benzhi smoke ok\n'
