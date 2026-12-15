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
| `GET /api/history` | `{"game":[...],"system":[...]}`, oldest to newest, bounded. Optional `seconds=1..3600` supplements recent samples with older 12-second archive points; `limit=1..600` bounds points per stream (default 240 when specifying a time range). |
| `GET /ws` (upgrade) | latest `{"game":{...},"system":{...}}` JSON message every second |
| `POST /api/pair/rotate` | loopback only, JSON `{"revoke":true}` also clears sessions; code appears in Mac terminal |
| `GET /api/update` | loopback only; current/latest/notes/state/error/settings/verified_updates/last_install |
| `POST /api/update/check` | loopback only, JSON `{}`; network request may take time |
| `POST /api/update/install` | loopback only; JSON `{"confirm":true}`; 202 signals restart, not yet success |
| `POST /api/update/config` | loopback only, JSON `{"auto_check":true,"auto_download":false,"channel":"stable","source":"owner/repo"}` |

Game fields: `active`, `name`, `pid`, `backend`, `width`, `height`, `fps`, `avg_fps`, `low1_fps`, `gpu_ms`, `frame_ms`, `state`, `detail`, `at` (UTC RFC3339 timestamp). System: `cpu_pct`, `gpu_pct`, `cpu_temp_c`, `gpu_temp_c`, `cpu_w`, `gpu_w`, `cpu_mhz`, `gpu_mhz`, `memory_used_bytes`, `memory_total_bytes`, `fan_rpm`, `system_w`, `state`, `detail`, `at`. Unknown fields can be added; consumer should ignore them. Omitted is distinct from zero. Detect stale readings using `at`, not WebSocket connection status. Game and system timestamps can differ.

Additions in v0.2.0:

- Game `cpu_ms` is returned only if the trace explicitly reports CPU wall/time data with a usable millisecond average. `runtime_seconds` is the duration observed for the selected renderer, not process uptime. `hud` is a bounded numeric projection, not a raw trace dump. Its optional fields include `presented_frames`, `active_seconds`, the CPU/GPU/interval counts, minima and maxima in milliseconds, and `interval_stddev_ms`. Counts and statistics describe the source window rather than a session-wide sum. The game backend and resolution are read-only displays of what the collector detects.
- System can also report `cpu_cores_pct`, `memory_anonymous_bytes`, `memory_wired_bytes`, `memory_compressed_bytes`, swap bytes, host uptime, physical link traffic, and data-volume capacity / block-device I/O. Rate fields suffixed `_bps` are **bytes per second**. Device availability and units are detailed in [telemetry](../internal/telemetry/README.md).
- Optional fields are omitted when the Mac does not expose them, and per-core/system GPU utilization does not imply game-process utilization. `--demo` is the only mode that supplies synthetic readings.

In v0.3.0, optional game `frame_histogram` contains seven counts from fresh, contiguous per-frame HUD log batches (up to the latest 30 seconds). Bucket upper edges, inclusive, are 8.33, 12.5, 16.67, 20, 25 and 33.33 ms; the last bucket is over 33.33 ms. `frame_number` is the latest frame index in the same log. These are omitted without the existing opt-in log source, or when the source is stale. Demo mode simulates both. The dashboard's sampled FPS and frame-time histories are not per-frame traces.

The archive preserves sample timestamps, omits empty time buckets, and does not persist to disk. With the default history configuration there is room for approximately an hour of archive points; the unparameterized endpoint still returns recent native samples only. A new renderer identity clears game history.

Live reads (game, system, history and open WebSockets) keep sampling active. A status check does not. A disconnected device can retain a valid cookie until expiry or explicit revocation; restarting MetalPulse clears sessions.
