package dashboard

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestEmbeddedDashboard(t *testing.T) {
	h := Handler()
	for _, p := range []string{"/", "/auto", "/game", "/system", "/settings", "/assets/app.js", "/assets/style.css", "/assets/mark.svg"} {
		for _, verb := range []string{"GET", "HEAD"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(verb, p, nil))
			if w.Code != 200 || (w.Body.Len() > 0) != (verb == "GET") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s %s: %d, headers %v, bytes %d", verb, p, w.Code, w.Header(), w.Body.Len())
			}
			if p == "/game" && verb == "GET" && !strings.Contains(w.Body.String(), "/assets/app.js") {
				t.Fatal("missing application entry point")
			}
		}
	}
}
func TestNoFallback(t *testing.T) {
	for _, p := range []string{"/missing", "/assets/", "/assets/index.html", "/assets/../dashboard.go", "/api/status", "/ws"} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 404 {
			t.Errorf("%s unexpectedly served: %d", p, w.Code)
		}
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/game", nil))
	if w.Code != 405 {
		t.Errorf("POST admitted: %d", w.Code)
	}
}
func TestStaticMarkup(t *testing.T) {
	html, _ := bundle.ReadFile("assets/index.html")
	js, _ := bundle.ReadFile("assets/app.js")
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`id="([^"]+)"`).FindAllSubmatch(html, -1) {
		id := string(m[1])
		if ids[id] {
			t.Errorf("duplicate id %q", id)
		}
		ids[id] = true
	}
	for _, m := range regexp.MustCompile(`el\('([a-zA-Z]+)'\)`).FindAllSubmatch(js, -1) {
		if !ids[string(m[1])] {
			t.Errorf("missing DOM id %q", m[1])
		}
	}
	for _, unsafe := range []string{"innerHTML", "outerHTML", "document.write", "eval(", "new Function(", "insertAdjacentHTML"} {
		if bytes.Contains(js, []byte(unsafe)) {
			t.Errorf("unsafe text rendering method %s", unsafe)
		}
	}
}
