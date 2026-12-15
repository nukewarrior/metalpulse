#!/usr/bin/env bash
set -euo pipefail
bin="${1:?usage: smoke.sh path/to/metalpulse}"
host=127.0.0.1
port=${METALPULSE_TEST_PORT:-48765}
base="http://${host}:${port}"
stage=$(mktemp -d)
pid=
cleanup() {
  if [[ -n $pid ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  rm -rf "$stage"
}
trap cleanup EXIT
HOME="$stage" "$bin" --config= --demo --no-update-check --port "$port" --idle-seconds 2 >"$stage/server.log" 2>&1 &
pid=$!
fail() { cat "$stage/server.log" >&2; echo "$*" >&2; exit 1; }
for (( i=0; i<50; i++ )); do
  kill -0 "$pid" 2>/dev/null || fail 'server exited'
  if curl -fsS "$base/api/status" >"$stage/status.json" 2>/dev/null; then break; fi
  sleep 0.2
done
grep -q '"demo":true' "$stage/status.json" || fail 'status not ready'
if [[ $(curl -s -o /dev/null -w '%{http_code}' -H "Host: blocked.invalid:$port" "$base/api/status") != 403 ]]; then fail 'unexpected Host allowed'; fi
if [[ $(curl -s -o /dev/null -w '%{http_code}' -H 'Origin: http://blocked.invalid' -H 'Content-Type: application/json' -d '{}' "$base/api/update/check") != 403 ]]; then fail 'cross-origin update allowed'; fi
if [[ $(curl -s -o /dev/null -w '%{http_code}' -H 'Content-Type: application/json' -d '{}' "$base/api/update/install") != 400 ]]; then fail 'unconfirmed update allowed'; fi
curl -fsS "$base/auto" | grep -qi 'MetalPulse' || fail 'dashboard not served'
for (( i=0; i<25; i++ )); do
  curl -fsS "$base/api/game" >"$stage/game.json"
  if grep -q '"fps":' "$stage/game.json"; then break; fi
  sleep 0.2
done
grep -q '"state":"demo"' "$stage/game.json" || fail 'game telemetry missing'
curl -fsS "$base/api/system" | grep -q '"memory_used_bytes"' || fail 'system telemetry missing'
curl -fsS "$base/api/history" | grep -q '"game":\[' || fail 'history missing'
sleep 4
curl -fsS "$base/api/status" | grep -q '"collecting":false' || fail 'collector did not pause'
printf '%s\n' 'Demo startup, view, telemetry, history, idle and HTTP guards passed.'
