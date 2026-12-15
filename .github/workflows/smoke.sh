#!/usr/bin/env bash
# Exercise an isolated ephemeral demo server, never any live telemetry or external API.
set -euo pipefail
bin="$1"
d="$(mktemp -d)"
pid=''
cleanup() {
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
  rm -rf "$d"
}
trap cleanup EXIT
"$bin" version | grep MetalPulse
export HOME="$d" XDG_CONFIG_HOME="$d"
port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')"
"$bin" --demo --config= --no-update-check --port "$port" >"$d/server.log" 2>&1 &
pid=$!
url="http://127.0.0.1:$port"
for i in {1..40}; do
  if curl -fsS "$url/api/status" >"$d/status" 2>/dev/null; then break; fi
  if ! kill -0 "$pid"; then cat "$d/server.log"; exit 1; fi
  sleep 0.25
done
python3 -c 'import json, sys; x=json.load(open(sys.argv[1])); assert x["demo"] and x["admin"] and not x["lan"]' "$d/status"
for route in auto game system settings api/game api/system api/history api/update; do
  curl --fail --max-time 4 -sS "$url/$route" >"$d/output"
  test -s "$d/output"
done
curl -fsS "$url/api/update" | python3 -c 'import json,sys; assert not json.load(sys.stdin)["auto_check"]'
kill -TERM "$pid"
wait "$pid"
pid=''
