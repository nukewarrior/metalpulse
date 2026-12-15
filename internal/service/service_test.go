package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestLocalAndLAN(t *testing.T) {
	var pin string
	adminCalled := false
	s := New(Config{LAN: netip.MustParsePrefix("192.168.4.0/24"), Host: netip.MustParseAddr("192.168.4.2"), Port: 8765,
		OnPairCode: func(code string, _ time.Duration) { pin = code },
		Update:     UpdateHooks{Check: func(w http.ResponseWriter, r *http.Request) { adminCalled = true; JSON(w, 200, nil) }},
	})
	const local = "127.0.0.1:8765"
	const lan = "192.168.4.2:8765"
	request := func(method, path, host, remote, origin, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		req.RemoteAddr = remote + ":3000"
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		return w
	}
	check := func(w *httptest.ResponseRecorder, want int) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("got %d, wanted %d: %s", w.Code, want, w.Body.String())
		}
	}
	check(request("GET", "/api/game", "example.test:8765", "127.0.0.1", "", "", nil), 403)
	check(request("GET", "/api/game", lan, "192.168.5.10", "", "", nil), 403)
	check(request("GET", "/api/game", lan, "192.168.4.10", "", "", nil), 401)
	check(request("GET", "/api/game", local, "127.0.0.1", "", "", nil), 200)
	check(request("POST", "/api/update/check", local, "127.0.0.1", "http://other.test:8765", "{}", nil), 403)
	check(request("POST", "/api/update/check", local, "127.0.0.1", "http://"+local, "{}", nil), 200)
	if !adminCalled {
		t.Fatal("local update check not called")
	}
	q := request("POST", "/api/pair", lan, "192.168.4.10", "http://"+lan, `{"code":"`+pin+`"}`, nil)
	check(q, 200)
	cookies := q.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("bad cookie: %v", cookies)
	}
	check(request("GET", "/api/game", lan, "192.168.4.10", "", "", cookies[0]), 200)
	check(request("POST", "/api/update/check", lan, "192.168.4.10", "http://"+lan, "{}", cookies[0]), 403)
	check(request("POST", "/api/pair/rotate", local, "127.0.0.1", "", "{\"revoke\":true}", nil), 200)
	check(request("GET", "/api/game", lan, "192.168.4.10", "", "", cookies[0]), 401)
}
func TestPairingLocksAfterFive(t *testing.T) {
	var pin string
	s := New(Config{LAN: netip.MustParsePrefix("10.2.3.0/24"), Host: netip.MustParseAddr("10.2.3.1"), Port: 8765, OnPairCode: func(p string, _ time.Duration) { pin = p }})
	req := func(x string) int {
		r := httptest.NewRequest("POST", "http://10.2.3.1:8765/api/pair", strings.NewReader(`{"code":"`+x+`"}`))
		r.RemoteAddr = "10.2.3.2:3333"
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w.Code
	}
	bad := "000000"
	if pin == bad {
		bad = "999999"
	}
	for i := 0; i < 5; i++ {
		if got := req(bad); got != 401 {
			t.Fatalf("attempt %d: %d", i, got)
		}
	}
	if got := req(pin); got != 429 {
		t.Fatalf("lockout: %d", got)
	}
	if err := s.PairCode(); err != nil {
		t.Fatal(err)
	}
	if got := req(pin); got != 200 {
		t.Fatalf("new code: %d", got)
	}
}
func TestHistoryBoundaries(t *testing.T) {
	s := New(Config{History: 2})
	if s.Active() {
		t.Fatal("must start idle")
	}
	s.touch()
	if !s.Active() {
		t.Fatal("poll must keep collection active")
	}
	s.last.Store(time.Now().Add(-time.Hour).UnixNano())
	if s.Active() {
		t.Fatal("expired reads must not keep collection active")
	}
	for i := 0; i < 5; i++ {
		s.Emit("game", map[string]any{"pid": 2, "fps": i})
	}
	got := s.game.slice()
	if len(got) != 2 || got[0]["fps"] != 3 || got[1]["fps"] != 4 {
		t.Fatalf("bad order: %v", got)
	}
	s.Emit("game", map[string]any{"pid": 3})
	if len(s.game.slice()) != 1 {
		t.Fatal("should not mix game processes")
	}
}
func TestWebSocketSnapshot(t *testing.T) {
	var holder atomic.Pointer[Service]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { holder.Load().ServeHTTP(w, r) }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	i := strings.LastIndex(host, ":")
	port, err := strconv.Atoi(host[i+1:])
	if err != nil {
		t.Fatal(err)
	}
	s := New(Config{Port: port, Version: "test"})
	holder.Store(s)
	defer s.Close()
	s.Emit("game", map[string]any{"fps": 90})
	c, _, err := websocket.DefaultDialer.Dial("ws://"+host+"/ws", http.Header{"Origin": []string{srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	var m struct{ Game map[string]json.RawMessage }
	if err := c.ReadJSON(&m); err != nil {
		t.Fatal(err)
	}
	if string(m.Game["fps"]) != "90" || !s.Active() {
		t.Fatalf("bad data: %v", m)
	}
}
