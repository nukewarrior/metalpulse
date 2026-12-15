package service

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHistoryArchiveSampling(t *testing.T) {
	a := newArchive(3)
	now := time.Unix(1800, 0).UTC()
	for _, n := range []int{0, 3, 12, 25, 37, 41} {
		ts := now.Add(time.Duration(n) * time.Second)
		a.add(ts, sample{"at": ts.Format(time.RFC3339Nano), "fps": n})
	}
	s := a.slice()
	if len(s) != 3 || s[0]["fps"] != 12 || s[1]["fps"] != 25 || s[2]["fps"] != 41 {
		t.Fatalf("bad archive: %v", s)
	}
	a.reset()
	if len(a.slice()) != 0 || a.nodes[0] != nil {
		t.Fatalf("reset retains readings: %v", a.nodes)
	}
}

func TestHistoryHTTPArchiveAndSpan(t *testing.T) {
	s := New(Config{Port: 8765, History: 3})
	now := time.Now().Truncate(time.Second)
	stamp := func(offset int) sample {
		return sample{"fps": offset, "at": now.Add(time.Duration(offset) * time.Second).UTC().Format(time.RFC3339Nano)}
	}
	for _, n := range []int{-1000, -200, -50} {
		s.gameArchive.add(now.Add(time.Duration(n)*time.Second), stamp(n))
	}
	for _, n := range []int{-5, -3, -1} {
		s.game.push(stamp(n))
	}
	request := func(path string, want int) []sample {
		t.Helper()
		req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/history"+path, nil)
		req.RemoteAddr = "127.0.0.1:40000"
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		if want != 200 {
			return nil
		}
		var data snapshotHistory
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data.Game
	}
	if got := request("", 200); len(got) != 3 || got[0]["fps"] != float64(-5) {
		t.Fatalf("legacy API changed: %v", got)
	}
	if got := request("?seconds=100&limit=3", 200); len(got) != 3 || got[0]["fps"] != float64(-50) || got[2]["fps"] != float64(-1) {
		t.Fatalf("unexpected sampled window: %v", got)
	}
	if got := request("?seconds=1800&limit=6", 200); len(got) != 6 || got[0]["fps"] != float64(-1000) {
		t.Fatalf("unexpected archive window: %v", got)
	}
	if got := request("?seconds=1&limit=1", 200); len(got) > 1 {
		t.Fatalf("limit did not apply: %v", got)
	}
	request("?seconds=99999", 400)
	request("?limit=1&limit=2", 400)
}
