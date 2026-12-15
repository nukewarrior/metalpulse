package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type layer struct {
	pid, width, height       int
	name, id, backend        string
	fps, gpu, frame, seconds float64
	hasGPU                   bool
	cpu                      float64
	hud                      fields
	index                    int
}

func str(m fields, keys ...string) string {
	for _, key := range keys {
		switch x := m[key].(type) {
		case string:
			if x != "" {
				return x
			}
		case json.Number:
			return x.String()
		}
	}
	return ""
}
func number(m fields, keys ...string) (float64, bool) {
	s := str(m, keys...)
	f, e := strconv.ParseFloat(s, 64)
	return f, e == nil && !math.IsInf(f, 0) && !math.IsNaN(f) && f >= 0
}
func integer(m fields, keys ...string) int {
	n, ok := number(m, keys...)
	if ok && n <= math.MaxInt32 && n == math.Trunc(n) {
		return int(n)
	}
	return 0
}
func obj(m fields, key string) fields { v, _ := m[key].(fields); return v }

func safeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if name == "." || name == "/" || len(name) > 130 {
		return ""
	}
	return name
}

func parseTrace(b []byte, cfg Config) []layer {
	var root fields
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if dec.Decode(&root) != nil {
		return nil
	}
	pid := integer(root, "PID", "Process ID")
	if pid == 0 && root["PID"] == nil && root["Process ID"] == nil {
		pid = cfg.PID
	}
	if pid == 0 || cfg.PID > 0 && cfg.PID != pid {
		return nil
	}
	name := safeName(str(root, "Process Name", "Process", "Executable Name", "Name"))
	list, _ := root["Layers"].([]any)
	var ret []layer
	ids := make(map[string]int)
	for idx, entry := range list {
		m, _ := entry.(fields)
		stats := obj(m, "Performance Stats")
		presented := obj(stats, "Presented Frame Stats")
		fps, ok := number(presented, "FPS")
		if !ok || fps > 10000 {
			continue
		}
		c := obj(m, "Configuration")
		l := layer{pid: pid, name: name, index: idx, id: safeName(str(m, "Layer ID", "Layer Identifier", "ID", "Layer Name")), fps: fps,
			width: integer(c, "Width (pixels)"), height: integer(c, "Height (pixels)")}
		if l.width > 65536 || l.height > 65536 {
			continue
		}
		if l.id == "" {
			l.id = safeName(str(c, "Layer ID", "Layer Name"))
		}
		if l.id == "" {
			l.id = fmt.Sprintf("index:%d", idx)
		}
		ids[l.id]++
		active, valid := number(stats, "Time Active (sec)")
		if valid && active > 0 && active <= 5 {
			l.seconds = active
		} else {
			l.seconds = 1
		}
		gpu := obj(presented, "On-GPU Walltime Stats")
		l.gpu, l.hasGPU = number(gpu, "Average (ms)")
		if !l.hasGPU {
			if sum, ok := number(gpu, "Total (ms)"); ok {
				if count := integer(gpu, "Count"); count > 0 {
					l.gpu = sum / float64(count)
					l.hasGPU = true
				}
			}
		}
		inter := obj(stats, "Frame-On-Glass Interval Stats")
		l.hud, l.cpu = hudStats(presented, inter, active)
		if integer(inter, "Count") > 0 {
			if frame, valid := number(inter, "Average (ms)"); valid {
				l.frame = frame
			}
		}
		if l.frame > 60000 {
			l.frame = 0
		}
		if l.gpu > 60000 {
			l.hasGPU = false
		}
		declared := strings.TrimSpace(str(root, "Rendering Backend", "Backend") + " " + str(c, "Backend", "Rendering Backend"))
		l.backend = backend(declared)
		if strings.EqualFold(declared, "Native Metal") {
			l.backend = "Native Metal"
		}
		ret = append(ret, l)
	}
	// An optional display label can repeat. Never combine its layers.
	out := ret[:0]
	for _, l := range ret {
		if ids[l.id] > 1 {
			l.id = fmt.Sprintf("index:%d", l.index)
		}
		if cfg.Layer == "" || cfg.Layer == l.id {
			out = append(out, l)
		}
	}
	return out
}
func backend(s string) string {
	s = strings.ToLower(s)
	dxmt, metal := strings.Contains(s, "dxmt"), strings.Contains(s, "d3dmetal")
	switch {
	case dxmt && metal:
		return "Unknown"
	case dxmt:
		return "DXMT"
	case metal:
		return "D3DMetal"
	}
	return ""
}

type weighted struct{ fps, weight float64 }
type average []weighted

func (a *average) add(fps, weight float64) float64 {
	*a = append(*a, weighted{fps, weight})
	if len(*a) > 30 {
		*a = (*a)[1:]
	}
	return a.mean()
}

func (a average) mean() float64 {
	var all, sec float64
	for _, v := range a {
		all += v.fps * v.weight
		sec += v.weight
	}
	if sec == 0 {
		return 0
	}
	return round(all / sec)
}

type track struct {
	layer
	first, last time.Time
	avg         average
}
type selector struct {
	candidates map[string]*track
	chosen     string
	inspector  process
}
type process struct {
	key, name, started, backend string
	expires                     time.Time
}

func ignored(n string) bool {
	n = strings.ToLower(n)
	for _, s := range []string{"windowserver", "dock", "finder", "controlcenter", "notificationcenter", "safari", "webkit", "firefox", "chromium", "google chrome", "metalperftrace", "metalpulse", "wallpaper", "steamwebhelper", "quicktime player", "electron helper", "loginwindow", "spotlight", "screencapture", "displaylink", "obs studio"} {
		if n == s || strings.HasPrefix(n, s+" ") || strings.HasPrefix(n, "com.apple."+s) {
			return true
		}
	}
	return strings.Contains(n, ".webkit.") || strings.Contains(n, " helper (gpu)")
}
func (s *selector) put(l layer, now time.Time, cfg Config) {
	if s.candidates == nil {
		s.candidates = make(map[string]*track)
	}
	key := fmt.Sprintf("%d:%s", l.pid, l.id)
	c := s.candidates[key]
	if cfg.PID == 0 && (ignored(l.name) || c == nil && (l.fps < 15 || (l.width > 0 && l.height > 0 && l.width*l.height < 640*360))) {
		return
	}
	if c == nil && len(s.candidates) >= 96 {
		return
	}
	if c == nil || now.Sub(c.last) > 3500*time.Millisecond || c.name != l.name || c.width != l.width || c.height != l.height {
		c = &track{first: now}
		s.candidates[key] = c
	}
	c.layer = l
	c.last = now
	c.avg.add(l.fps, l.seconds)
}

func (s *selector) result(ctx context.Context, now time.Time, cfg Config) (fields, string) {
	var best *track
	var key string
	var score float64
	ambiguous := false
	for k, c := range s.candidates {
		if now.Sub(c.last) > 3500*time.Millisecond {
			delete(s.candidates, k)
			continue
		}
		if cfg.PID == 0 && (len(c.avg) < 2 || c.last.Sub(c.first) < 500*time.Millisecond || c.fps == 0) {
			continue
		}
		// Prefer sustained, large and active drawables, not the sum of every layer.
		rank := float64(max(c.width*c.height, 1)) * math.Min(c.fps+1, 121)
		if k == s.chosen {
			rank *= 1.15
		}
		if best == nil || rank > score {
			best = c
			key = k
			score = rank
			ambiguous = false
		} else if rank == score {
			ambiguous = true
		}
	}
	if best == nil || ambiguous {
		s.chosen = ""
		msg := "Waiting for a Metal renderer"
		if ambiguous {
			msg = "Multiple equivalent renderers; use --pid and --layer"
		}
		return fields{"state": "waiting", "active": false, "detail": msg}, ""
	}
	s.chosen = key
	if s.inspector.key != key || !now.Before(s.inspector.expires) {
		p := inspect(ctx, best.pid)
		p.key = key
		p.expires = now.Add(15 * time.Second)
		if s.inspector.key == key && s.inspector.started != "" && p.started != "" && s.inspector.started != p.started {
			delete(s.candidates, key)
			s.inspector = process{}
			return fields{"active": false, "state": "waiting", "detail": "Renderer restarted"}, ""
		}
		s.inspector = p
	}
	n := best.name
	if n == "" {
		n = s.inspector.name
	}
	if cfg.PID == 0 && ignored(n) {
		delete(s.candidates, key)
		return fields{"state": "waiting", "active": false}, ""
	}
	if n == "" {
		n = fmt.Sprintf("Metal · PID %d", best.pid)
	}
	api := best.backend
	if api == "" {
		api = s.inspector.backend
	}
	if api == "" {
		api = "Metal (backend unknown)"
	}
	f := fields{"state": "live", "active": true, "name": n, "backend": api, "pid": best.pid, "layer": best.id, "fps": round(best.fps), "avg_fps": best.avg.mean(), "basis": "metalperftrace"}
	f["age_ms"] = max(int64(0), now.Sub(best.last).Milliseconds())
	if api == "Metal (backend unknown)" {
		f["backend_evidence"] = "Metal layer; translation unknown"
	} else if best.backend != "" {
		f["backend_evidence"] = "trace"
	} else {
		f["backend_evidence"] = "mapped module"
	}
	if cfg.PID == 0 {
		f["selection"] = "heuristic"
	} else {
		f["selection"] = "pid"
	}
	// Duration of the continuously observed layer; not process uptime.
	f["runtime_seconds"] = max(int64(0), int64(best.last.Sub(best.first)/time.Second))
	if best.cpu > 0 {
		f["cpu_ms"] = best.cpu
	}
	if len(best.hud) > 0 {
		f["hud"] = best.hud
	}
	if best.hasGPU {
		f["gpu_ms"] = round(best.gpu)
	}
	if best.frame > 0 {
		f["frame_ms"] = round(best.frame)
	}
	if best.width > 0 && best.height > 0 {
		f["width"] = best.width
		f["height"] = best.height
	}
	return f, key + "@" + s.inspector.started
}

// Never transmit command lines, full file names or lists of processes. A module
// match is positive evidence, not proof that every frame used that API.
func inspect(ctx context.Context, pid int) process {
	p := process{}
	id := strconv.Itoa(pid)
	ctx, stop := context.WithTimeout(ctx, 700*time.Millisecond)
	defer stop()
	ps := exec.CommandContext(ctx, "/bin/ps", "-p", id, "-o", "lstart=", "-o", "comm=")
	if out, err := ps.Output(); err == nil {
		v := strings.Fields(string(out))
		if len(v) > 5 {
			p.started = strings.Join(v[:5], " ")
			p.name = safeName(strings.Join(v[5:], " "))
		}
	}
	var matched modules
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-a", "-p", id, "-d", "txt", "-Fn")
	cmd.Stdout = &matched
	if cmd.Run() == nil {
		var names strings.Builder
		for _, r := range strings.Split(matched.String(), "\n") {
			if !strings.HasPrefix(r, "n/") {
				continue
			}
			names.WriteString(filepath.Base(r))
			names.WriteByte('\n')
		}
		p.backend = backend(names.String())
	}
	return p
}

type modules struct{ bytes.Buffer }

func (m *modules) Write(p []byte) (int, error) {
	n := len(p)
	if left := 2<<20 - m.Len(); left > 0 {
		m.Buffer.Write(p[:min(n, left)])
	}
	return n, nil
}

// Prevent io.Copy from using the embedded Buffer's unrestricted ReaderFrom.
func (m *modules) ReadFrom(r io.Reader) (int64, error) { return io.Copy(struct{ io.Writer }{m}, r) }

func low1(v []float64) float64 {
	if len(v) < 100 {
		return 0
	}
	q := append([]float64(nil), v...)
	sort.Sort(sort.Reverse(sort.Float64Slice(q)))
	n := (len(q) + 99) / 100
	sum := 0.0
	for _, x := range q[:n] {
		sum += x
	}
	return round(1000 * float64(n) / sum)
}

type frameBatch struct {
	start uint64
	ms    []float64
	stamp time.Time
}
type frameWindow struct{ batches []frameBatch }

func parseHUD(line string) (frameBatch, bool) {
	_, data, ok := strings.Cut(line, "metal-HUD:")
	if !ok {
		return frameBatch{}, false
	}
	fields := strings.Split(strings.TrimSpace(data), ",")
	if len(fields) < 5 || len(fields)%2 == 0 || len(fields) > 8195 {
		return frameBatch{}, false
	}
	first, err := strconv.ParseUint(strings.TrimSpace(fields[0]), 10, 63)
	if err != nil {
		return frameBatch{}, false
	}
	b := frameBatch{start: first}
	for i := 1; i < len(fields); i++ {
		v, err := strconv.ParseFloat(strings.TrimSpace(fields[i]), 64)
		if err != nil || math.IsInf(v, 0) || math.IsNaN(v) || v < 0 {
			return frameBatch{}, false
		}
		if i >= 3 && i%2 != 0 {
			if v < .01 || v > 60000 {
				return frameBatch{}, false
			}
			b.ms = append(b.ms, v)
		}
	}
	return b, true
}
func (w *frameWindow) add(b frameBatch, t time.Time) {
	if len(w.batches) > 0 {
		last := w.batches[len(w.batches)-1]
		if b.start != last.start+uint64(len(last.ms)) || t.Sub(last.stamp) > 3500*time.Millisecond {
			w.batches = nil
		}
	}
	b.stamp = t
	w.batches = append(w.batches, b)
	for len(w.batches) > 32 || t.Sub(w.batches[0].stamp) > 30*time.Second {
		w.batches = w.batches[1:]
	}
}

// frameHistogram projects milliseconds into fixed upper-inclusive buckets.
// Only raw per-frame intervals belong here, not trace window averages.
func frameHistogram(ms []float64) [7]int {
	bounds := [...]float64{8.33, 12.5, 16.67, 20, 25, 33.33}
	var bins [7]int
	for _, value := range ms {
		i := sort.Search(len(bounds), func(i int) bool { return value <= bounds[i] })
		bins[i]++
	}
	return bins
}

func (w frameWindow) fresh(now time.Time) []float64 {
	if len(w.batches) == 0 || now.Sub(w.batches[len(w.batches)-1].stamp) > 3500*time.Millisecond {
		return nil
	}
	var values []float64
	for _, b := range w.batches {
		if now.Sub(b.stamp) <= 30*time.Second {
			values = append(values, b.ms...)
		}
	}
	return values
}
