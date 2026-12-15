# MetalPulse HTTP API

Default address: `http://127.0.0.1:8765`. Everything is same-origin and uncached. TLS is optional. Requests must target the configured host and port; forwarded host/client headers do not grant trust. Mac loopback clients do not require pairing. On the LAN, use the current terminal code and store the resulting cookie:

```sh
ADDRESS=http://192.168.1.23:8765
curl -c cookiejar -H 'Content-Type: application/json' -d '{"code":"012345"}' "$ADDRESS/api/pair"
curl -b cookiejar "$ADDRESS/api/game"
```

| Endpoint | Meaning |
|---|---|
| `GET /api/status` | version, LAN enabled, local administrator, demo flag, open WS viewers and collection demand |
| `GET /api/game` | latest game sample; omits metrics without a trustworthy source |
| `GET /api/system` | latest system sample; omits unavailable sensors |
| `GET /api/history` | `{"game":[...],"system":[...]}`, oldest to newest, bounded |
| `GET /ws` (upgrade) | latest `{"game":{...},"system":{...}}` JSON message every second |
| `POST /api/pair/rotate` | loopback only, JSON `{"revoke":true}` also clears sessions; code appears in Mac terminal |
| `GET /api/update` | loopback only; current/latest/notes/state/error/settings/verified_updates/last_install |
| `POST /api/update/check` | loopback only, JSON `{}`; network request may take time |
| `POST /api/update/install` | loopback only; JSON `{"confirm":true}`; 202 signals restart, not yet success |
| `POST /api/update/config` | loopback only, JSON `{"auto_check":true,"auto_download":false,"channel":"stable","source":"owner/repo"}` |

Game fields: `active`, `name`, `pid`, `backend`, `width`, `height`, `fps`, `avg_fps`, `low1_fps`, `gpu_ms`, `frame_ms`, `state`, `detail`, `at` (UTC RFC3339 timestamp). System: `cpu_pct`, `gpu_pct`, `cpu_temp_c`, `gpu_temp_c`, `cpu_w`, `gpu_w`, `cpu_mhz`, `gpu_mhz`, `memory_used_bytes`, `memory_total_bytes`, `fan_rpm`, `system_w`, `state`, `detail`, `at`. Unknown fields can be added; consumer should ignore them. Omitted is distinct from zero. Detect stale readings using `at`, not WebSocket connection status. Game and system timestamps can differ.

Live reads (game, system, history and open WebSockets) keep sampling active. A status check does not. A disconnected device can retain a valid cookie until expiry or explicit revocation; restarting MetalPulse clears sessions.
