# MetalPulse dashboard

The Go handler embeds an exact allowlist of pages and offline static files.
`/` aliases the automatic view. The HTML shell contains no private data.
The parent service authenticates telemetry and upgrades the same-origin WebSocket;
only the loopback administrator can manage updates or generate a new pairing code.
Language and theme selection persist in browser storage. No pairing code, session token
or telemetry is written to localStorage. A successful pairing sets an HttpOnly
session cookie on the server response.

## UI contract

- `GET /api/status`: version, demo, clients, admin, lan. The settings screen uses
  `GET /api/update` for local management only; a paired remote's 403 means read-only.
- `GET /api/history?seconds=60&limit=240` provides two arrays, game and system, each ordered oldest
  first. Refetch when a 1m / 5m / 15m / 1h range is chosen. Live snapshots
  are merged by timestamp in a bounded, in-memory tab buffer; no interpolation
  or estimated 1% lows. A PID/layer or renderer session change clears game history.
- `/auto` shows the clock on standby and uses Touch in small landscape viewports
  during gameplay. `/game` puts MetalHUD first; `/system` omits game telemetry.
  Pick HUD Overlay, Gaming, Debug Lab, Touch, or Native. Native occupies
  the full region below the toolbar and has its own gear menu for FPS Only,
  Default, Rich and Full. The per-frame histogram uses optional HUD log
  samples; history plots use timed samples and are not per-encoder timelines.
  Clicking an ordinary metric shows min, peak and sample mean over the selected range.
- `/ws` sends snapshots containing the latest game and system objects.
  Absent WebSocket or a silent socket falls back to sequential requests to
  `/api/game` and `/api/system`. Server time via HTTP Date offsets display
  clock drift for staleness checks. Samples carry an RFC3339 timestamp `at`.
  Display only measured fields; dashes replace missing/stale values.
- HTTP 401 returns to pairing. POST `/api/pair` submits a six-digit code as a
  string, preserving leading zeroes. Revoke and rotate are separate actions.
- Release notes and device names use text nodes only. Install requires
  `verified_updates`, a ready/available release and explicit confirmation.
  The web controls are not a substitute for server-side checks.

## Tests

`go test ./internal/dashboard` checks the embedded entry points and allowlist.
For browser tests, install Playwright and Chromium, then run
`node internal/dashboard/tests/browser.cjs` from the project root. Optional
`MP_CHROMIUM` selects an existing browser executable, and `MP_SCREENSHOTS`
selects a directory for test images. The fixture intercepts requests,
forces HTTP fallback and never installs an update. It checks six CSS
viewports; it is not a physical LX04 test. To check the actual socket,
run the built executable with `--demo --no-update-check`, open `/auto`,
and verify that the footer says WebSocket, then the idle clock appears at
50 s and simulated gameplay resumes at 60 s. The compact layout hides the
footer so use a desktop viewport for this check.
