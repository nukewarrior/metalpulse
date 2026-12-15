package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type UpdateHooks struct {
	Status         func() any
	Check, Install func(http.ResponseWriter, *http.Request)
	Configure      func(http.ResponseWriter, *http.Request)
}
type Config struct {
	LAN           netip.Prefix
	Host          netip.Addr
	Port          int
	HTTPS, Demo   bool
	Version       string
	Idle, PairTTL time.Duration
	History       int
	OnPairCode    func(string, time.Duration)
	Update        UpdateHooks
	Dashboard     http.Handler
}
type sample map[string]any
type snapshot struct {
	Game   sample `json:"game"`
	System sample `json:"system"`
}
type snapshotHistory struct {
	Game   []sample `json:"game"`
	System []sample `json:"system"`
}
type ring struct {
	nodes       []sample
	next, count int
}

func (r *ring) push(s sample) {
	r.nodes[r.next] = s
	r.next = (r.next + 1) % len(r.nodes)
	if r.count < len(r.nodes) {
		r.count++
	}
}
func (r *ring) slice() []sample {
	out := make([]sample, 0, r.count)
	first := (r.next - r.count + len(r.nodes)) % len(r.nodes)
	for i := 0; i < r.count; i++ {
		out = append(out, r.nodes[(first+i)%len(r.nodes)])
	}
	return out
}

type Service struct {
	cfg                        Config
	mu                         sync.Mutex
	latest                     snapshot
	gameKey                    string
	game, system               ring
	gameArchive, systemArchive archive
	last                       atomic.Int64
	clients                    atomic.Int32
	code                       string
	expires                    time.Time
	failures                   int
	sessions                   map[string]time.Time
	done                       chan struct{}
	closeOnce                  sync.Once
}

func New(cfg Config) *Service {
	if cfg.Idle <= 0 {
		cfg.Idle = 15 * time.Second
	}
	if cfg.PairTTL <= 0 {
		cfg.PairTTL = 120 * time.Second
	}
	if cfg.History < 1 {
		cfg.History = 300
	}
	if cfg.History > 3600 {
		cfg.History = 3600
	}
	s := &Service{cfg: cfg, game: ring{nodes: make([]sample, cfg.History)}, system: ring{nodes: make([]sample, cfg.History)}, sessions: make(map[string]time.Time), done: make(chan struct{})}
	s.gameArchive, s.systemArchive = newArchive(cfg.History), newArchive(cfg.History)
	s.latest = snapshot{Game: sample{"state": "waiting"}, System: sample{"state": "waiting"}}
	if cfg.LAN.IsValid() {
		if err := s.rotate(false); err != nil {
			log.Printf("Unable to generate pairing code: %v", err)
		}
	}
	return s
}
func (s *Service) Close() { s.closeOnce.Do(func() { close(s.done) }) }
func (s *Service) Active() bool {
	n := s.last.Load()
	return s.clients.Load() > 0 || (n > 0 && time.Since(time.Unix(0, n)) < s.cfg.Idle)
}
func (s *Service) Emit(kind string, values map[string]any) {
	if kind != "game" && kind != "system" {
		return
	}
	m := make(sample, len(values)+1)
	for k, v := range values {
		m[k] = v
	}
	now := time.Now().UTC()
	m["at"] = now.Format(time.RFC3339Nano)
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "game" {
		if pid := m["pid"]; pid != nil {
			key := fmt.Sprint(pid, ":", m["layer"], ":", m["name"])
			if s.gameKey != "" && key != s.gameKey {
				s.game.reset()
				s.gameArchive.reset()
			}
			s.gameKey = key
		}
		s.latest.Game = m
		s.game.push(m)
		s.gameArchive.add(now, m)
	} else {
		s.latest.System = m
		s.system.push(m)
		s.systemArchive.add(now, m)
	}
}
func (s *Service) current() snapshot { s.mu.Lock(); defer s.mu.Unlock(); return s.latest }
func (s *Service) rotate(revoke bool) error {
	v, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", v.Int64())
	s.mu.Lock()
	s.code, s.expires, s.failures = code, time.Now().Add(s.cfg.PairTTL), 0
	if revoke {
		clear(s.sessions)
	}
	s.mu.Unlock()
	if s.cfg.OnPairCode != nil {
		s.cfg.OnPairCode(code, s.cfg.PairTTL)
	}
	return nil
}
func (s *Service) PairCode() error { return s.rotate(false) }
func peer(r *http.Request) netip.Addr {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	ip, _ := netip.ParseAddr(h)
	return ip.Unmap()
}
func (s *Service) hostOK(r *http.Request) bool {
	h, p, err := net.SplitHostPort(r.Host)
	if err != nil {
		h = r.Host
		if s.cfg.HTTPS {
			p = "443"
		} else {
			p = "80"
		}
	}
	h = strings.ToLower(h)
	// A literal loopback hostname belongs to the local listener, not the LAN listener.
	ip, err := netip.ParseAddr(h)
	if err == nil {
		ip = ip.Unmap()
	}
	if p != strconv.Itoa(s.cfg.Port) {
		return false
	}
	lp := peer(r).IsLoopback()
	if h == "localhost" || ip.IsLoopback() {
		return lp
	}
	return s.cfg.Host.IsValid() && ip == s.cfg.Host
}
func (s *Service) originOK(r *http.Request, require bool) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return !require
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return o == scheme+"://"+r.Host
}
func (s *Service) authorized(r *http.Request) bool {
	if peer(r).IsLoopback() {
		return true
	}
	t, err := r.Cookie("mp_session")
	if err != nil || len(t.Value) != 43 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.sessions[t.Value])
}
func JSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func Fail(w http.ResponseWriter, code int, msg string) {
	JSON(w, code, map[string]string{"error": msg})
}
func Decode(w http.ResponseWriter, r *http.Request, out any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("expected one JSON document")
	}
	return nil
}
func (s *Service) pair(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	if Decode(w, r, &in) != nil {
		Fail(w, 400, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.code == "" || now.After(s.expires) || s.failures >= 5 {
		Fail(w, 429, "pairing code expired or locked; run a new pairing from the Mac")
		return
	}
	if subtle.ConstantTimeCompare([]byte(in.Code), []byte(s.code)) != 1 {
		s.failures++
		Fail(w, 401, "wrong pairing code")
		return
	}
	for k, t := range s.sessions {
		if !now.Before(t) {
			delete(s.sessions, k)
		}
	}
	if len(s.sessions) >= 16 {
		Fail(w, 429, "too many paired devices")
		return
	}
	var bytes [32]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		Fail(w, 500, "could not create session")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(bytes[:])
	exp := now.Add(30 * 24 * time.Hour)
	s.sessions[token] = exp
	http.SetCookie(w, &http.Cookie{Name: "mp_session", Value: token, Path: "/", Expires: exp, Secure: s.cfg.HTTPS, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	s.failures = 0
	JSON(w, 200, map[string]bool{"paired": true})
}
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := peer(r)
	local := ip.IsLoopback()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self' ws: wss:; font-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if !s.hostOK(r) {
		Fail(w, 403, "host is not configured")
		return
	}
	if !local && !s.cfg.LAN.Contains(ip) {
		Fail(w, 403, "client is outside the configured LAN")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
		Fail(w, 405, "method not allowed")
		return
	}
	if r.Method == http.MethodPost {
		if !s.originOK(r, false) || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
			Fail(w, 403, "origin or content type denied")
			return
		}
	}
	if r.URL.Path == "/api/status" && r.Method == http.MethodGet {
		JSON(w, 200, map[string]any{"version": s.cfg.Version, "lan": s.cfg.LAN.IsValid(), "admin": local, "demo": s.cfg.Demo, "clients": s.clients.Load(), "collecting": s.Active()})
		return
	}
	if r.URL.Path == "/api/pair" && r.Method == http.MethodPost && s.cfg.LAN.IsValid() && !local {
		s.pair(w, r)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/ws" {
		if s.cfg.Dashboard != nil {
			s.cfg.Dashboard.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}
	if !s.authorized(r) {
		Fail(w, 401, "pairing required")
		return
	}
	if r.URL.Path == "/api/pair/rotate" && local && r.Method == http.MethodPost && s.cfg.LAN.IsValid() {
		var req struct {
			Revoke bool `json:"revoke"`
		}
		if Decode(w, r, &req) != nil {
			Fail(w, 400, "invalid JSON")
			return
		}
		if err := s.rotate(req.Revoke); err != nil {
			Fail(w, 500, "could not generate code")
			return
		}
		JSON(w, 200, map[string]bool{"rotated": true})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/update") {
		if !local {
			Fail(w, 403, "updates are managed on the Mac")
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/update" && s.cfg.Update.Status != nil:
			JSON(w, 200, s.cfg.Update.Status())
		case r.Method == http.MethodPost && r.URL.Path == "/api/update/check" && s.cfg.Update.Check != nil:
			s.cfg.Update.Check(w, r)
		case r.Method == http.MethodPost && r.URL.Path == "/api/update/install" && s.cfg.Update.Install != nil:
			s.cfg.Update.Install(w, r)
		case r.Method == http.MethodPost && r.URL.Path == "/api/update/config" && s.cfg.Update.Configure != nil:
			s.cfg.Update.Configure(w, r)
		default:
			Fail(w, 404, "not found")
		}
		return
	}
	if r.Method != http.MethodGet {
		Fail(w, 405, "method not allowed")
		return
	}
	switch r.URL.Path {
	case "/api/game":
		s.touch()
		JSON(w, 200, s.current().Game)
	case "/api/system":
		s.touch()
		JSON(w, 200, s.current().System)
	case "/api/history":
		seconds, limit, err := queryHistory(r.URL.Query())
		if err != nil {
			Fail(w, 400, err.Error())
			return
		}
		s.touch()
		s.mu.Lock()
		game, system := s.game.slice(), s.system.slice()
		var oldGame, oldSystem []sample
		if seconds > 0 {
			oldGame, oldSystem = s.gameArchive.slice(), s.systemArchive.slice()
		}
		s.mu.Unlock()
		now := time.Now()
		JSON(w, 200, snapshotHistory{Game: selectHistory(game, oldGame, now, seconds, limit), System: selectHistory(system, oldSystem, now, seconds, limit)})
	case "/ws":
		s.websocket(w, r)
	default:
		Fail(w, 404, "not found")
	}
}
func (s *Service) touch() { s.last.Store(time.Now().UnixNano()) }
func (s *Service) websocket(w http.ResponseWriter, r *http.Request) {
	if s.clients.Add(1) > 12 {
		s.clients.Add(-1)
		Fail(w, 429, "too many connections")
		return
	}
	defer func() { s.touch(); s.clients.Add(-1) }()
	up := websocket.Upgrader{HandshakeTimeout: 3 * time.Second, CheckOrigin: func(req *http.Request) bool { return s.originOK(req, !peer(req).IsLoopback()) }}
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(35 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(35 * time.Second)) })
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			if _, _, err := conn.NextReader(); err != nil {
				return
			}
		}
	}()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	p := time.NewTicker(15 * time.Second)
	defer p.Stop()
	for {
		if !s.authorized(r) {
			return
		}
		_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteJSON(s.current()); err != nil {
			return
		}
		select {
		case <-s.done:
			return
		case <-readDone:
			return
		case <-t.C:
		case <-p.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(2*time.Second)); err != nil {
				return
			}
		}
	}
}
