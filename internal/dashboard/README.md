# MetalPulse dashboard

The Go handler embeds an exact allowlist of pages and offline static files.
`/` aliases the automatic view. The HTML shell contains no private data.
The parent service authenticates telemetry and upgrades the same-origin WebSocket;
only the loopback administrator can manage updates or generate a new pairing code.
Language selection persists in browser storage. No pairing code, session token
or telemetry is written to localStorage. A successful pairing sets an HttpOnly
session cookie on the server response.

## UI contract

- `GET /api/status`: version, demo, clients, admin, lan. The settings screen uses
  `GET /api/update` for local management only; a paired remote's 403 means read-only.
- `GET /api/history` provides two arrays, game and system, each ordered oldest
  first. Retain up to 180 samples per stream in the tab. Draw 30 s on small
  screens or 60 s where the canvas has room. Do not invent missing samples.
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
forces HTTP fallback and never installs an update. It checks five CSS
viewports; it is not a physical LX04 test. To check the actual socket,
run the built executable with `--demo --no-update-check`, open `/auto`,
and verify that the footer says WebSocket, then the idle clock appears at
50 s and simulated gameplay resumes at 60 s. The compact layout hides the
footer so use a desktop viewport for this check.
