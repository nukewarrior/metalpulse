// Package dashboard serves the offline MetalPulse dashboard. Telemetry and
// pairing requests go to the caller's API handler, never the asset handler.
package dashboard

import (
	"embed"
	"net/http"
)

//go:embed assets
var bundle embed.FS

// Handler serves only the UI routes and the explicitly named static resources.
// There is no directory listing, generic HTML fallback, or CDN dependency.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Path
		switch p {
		case "/", "/game", "/system", "/auto", "/settings":
			p = "/assets/index.html"
		case "/assets/app.js", "/assets/style.css", "/assets/mark.svg":
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if w.Header().Get("Content-Security-Policy") == "" {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' ws: wss:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		}
		http.ServeFileFS(w, r, bundle, p[1:])
	})
}
