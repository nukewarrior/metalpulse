# MetalPulse

[简体中文](README.md)

**Monitor your Mac. On any screen.** One Apple Silicon executable serves a browser dashboard, REST endpoints and WebSocket telemetry. No capture, mirroring, injected code, client app or administrator permissions.

```sh
./metalpulse                     # localhost, port 8765
./metalpulse --lan auto          # opt-in LAN; requires a unique private interface and pairing
./metalpulse --pid 12345         # override automatic renderer selection
./metalpulse --demo             # explicitly simulated data
```

Start with Overview (`/`) or the dedicated MetalHUD (`/game`): HUD Overlay, Gaming, Debug Lab, Touch 800×480, and a full-area Apple-style Native MetalHUD. Hover, tap, or use the keyboard on the gear to choose FPS Only, Default, Rich, or Full. Native-only metrics that the collector does not expose are not approximated. The dashboard also offers `/system`, `/auto` and `/settings`. The compact layout targets the Xiaomi LX04 and falls back to HTTP polling when WebSocket fails. Raw live game data uses the system `metalperftrace` where present; unsupported metrics remain unavailable. A session without a real per-frame timing source cannot report a valid 1% low. Keep plain HTTP on your trusted LAN. Config uses JSON under your per-user application support directory or an explicit `--config` path.

**Keep the iPad display on:** use the dashboard’s Stay awake control. It is opt-in and works only while the dashboard is visible. Home Screen web apps require iPadOS 18.4 or newer and a trusted HTTPS dashboard URL on the LAN. To use an existing trusted certificate that includes the Mac LAN IP, start with `--lan 192.168.1.23 --tls-cert /path/to/cert.pem --tls-key /path/to/key.pem`, then pair and add the HTTPS page to the Home Screen. On plain LAN HTTP, use iPad Settings → Display & Brightness → Auto-Lock instead. [iPad guidance](https://support.apple.com/en-ie/guide/ipad/ipad11dbabaf/ipados) · [WebKit support](https://webkit.org/blog/16574/).

Update discovery is asynchronous; default installs require an explicit action on the Mac. Trusted builds verify a signed manifest and binary SHA-256 before replacement and preserve the previous version for rollback. A development build without a built-in trusted key cannot install an update.

```sh
go test -race ./...
go vet ./...
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -o metalpulse ./cmd/metalpulse
```

[API](docs/api.md) · [Hardware acceptance and benchmarks](docs/acceptance.md) · [Releases](docs/release.md). CI, demo data and cross-compilation are not evidence of M5, D3DMetal/DXMT or LX04 compatibility. See `metalpulse licenses` for third-party notices.
