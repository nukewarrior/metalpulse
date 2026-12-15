package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

const sample = `{
 "PID": 940,
 "Process Name": "/private/Game.exe",
 "Layers": [
   {"Layer ID": 19, "Configuration":{"Width (pixels)":1920,"Height (pixels)":1080},
    "Performance Stats": {"Time Active (sec)":1,
      "Presented Frame Stats":{"FPS":78,"On-GPU Walltime Stats":{"Count":78,"Total (ms)":780}},
      "Frame-On-Glass Interval Stats":{"Count":77,"Average (ms)":12.81}}},
   {"Layer ID":"badge", "Configuration":{"Width (pixels)":120,"Height (pixels)":32},
    "Performance Stats":{"Presented Frame Stats":{"FPS":120}}}
 ]
}`

func TestMetalPipe(t *testing.T) {
	got := 0
	src := iotest.OneByteReader(strings.NewReader("status\n" + sample + `{"p":"图 }{ \"hi\""}` + sample))
	err := scanJSON(src, func(b []byte) error {
		if !json.Valid(b) {
			t.Fatalf("invalid object %s", b)
		}
		got++
		return nil
	})
	if err != nil || got != 3 {
		t.Fatalf("got %d %v", got, err)
	}
	if scanJSON(strings.NewReader("{"+strings.Repeat("x", 2<<20)), func([]byte) error { return nil }) == nil {
		t.Fatal("unbounded token")
	}
	if !errors.Is(scanJSON(strings.NewReader("{"), func([]byte) error { return nil }), io.ErrUnexpectedEOF) {
		t.Fatal("missing EOF")
	}
}

func TestLayers(t *testing.T) {
	b := []byte(sample)
	if len(parseTrace(b, Config{PID: 9})) != 0 {
		t.Fatal("wrong PID")
	}
	selected := parseTrace(b, Config{PID: 940, Layer: "19"})
	if len(selected) != 1 || selected[0].gpu != 10 || selected[0].frame != 12.81 || selected[0].name != "Game.exe" {
		t.Fatal(selected)
	}
	if len(parseTrace([]byte(strings.Replace(sample, "\"FPS\":78", "\"FPS\":\"NaN\"", 1)), Config{Layer: "19"})) != 0 {
		t.Fatal("accepted NaN")
	}
	all := parseTrace(b, Config{})
	if len(all) != 2 || all[1].hasGPU {
		t.Fatal(all)
	}
	now := time.Now()
	var s selector
	s.inspector = process{key: "940:19", expires: now.Add(time.Hour), backend: "DXMT"}
	for i := range 2 {
		for _, l := range all {
			s.put(l, now.Add(time.Duration(i)*time.Second), Config{})
		}
	}
	result, id := s.result(context.Background(), now.Add(time.Second), Config{})
	if id == "" || result["layer"] != "19" || result["backend"] != "DXMT" || result["fps"] != 78.0 || result["avg_fps"] != 78.0 || result["low1_fps"] != nil {
		t.Fatal(result)
	}
	result, _ = s.result(context.Background(), now.Add(6*time.Second), Config{})
	if result["active"] != false || result["fps"] != nil {
		t.Fatal(result)
	}
}

func TestSelectionDoesNotGuessThroughTieOrBrowser(t *testing.T) {
	var s selector
	now := time.Now()
	for i := range 2 {
		for _, l := range []layer{{pid: 3, id: "a", fps: 55, seconds: 1}, {pid: 4, id: "b", fps: 55, seconds: 1}, {pid: 5, id: "c", fps: 90, seconds: 1, name: "WindowServer"}} {
			s.put(l, now.Add(time.Duration(i)*time.Second), Config{})
		}
	}
	f, id := s.result(context.Background(), now.Add(time.Second), Config{})
	if id != "" || f["active"] != false || len(s.candidates) != 2 {
		t.Fatal(f)
	}
	if backend("libDXMT.dylib") != "DXMT" || backend("D3DMetal") != "D3DMetal" || backend("dxmt D3DMetal") != "Unknown" {
		t.Fatal("backend")
	}
}

func TestHUDWindow(t *testing.T) {
	now := time.Now()
	var w frameWindow
	for _, bad := range []string{"metal-HUD: <private>", "metal-HUD: 1,2,3,4", "metal-HUD: 1,2,3,NaN,4", "other: 1,2,3,4,5"} {
		if _, ok := parseHUD(bad); ok {
			t.Fatal(bad)
		}
	}
	b, ok := parseHUD("line metal-HUD: 1,30,50" + strings.Repeat(",10,7", 99) + ",40,9")
	if !ok || len(b.ms) != 100 {
		t.Fatal("HUD input rejected")
	}
	w.add(b, now)
	if got := low1(w.fresh(now)); got != 25 {
		t.Fatal(got)
	}
	if len(w.fresh(now.Add(4*time.Second))) != 0 {
		t.Fatal("kept stale frames")
	}
	w.add(frameBatch{start: 150, ms: []float64{10}}, now.Add(time.Second))
	if low1(w.fresh(now.Add(time.Second))) != 0 {
		t.Fatal("failed to reset on gap")
	}
}

func TestMetrics(t *testing.T) {
	var avg average
	avg.add(40, 1)
	if avg.add(80, 3) != 70 {
		t.Fatal("weighted average")
	}
	for range 40 {
		avg.add(1, 1)
	}
	if len(avg) != 30 {
		t.Fatal("unbounded average")
	}
	for unit, raw := range map[string]int64{"mJ": 12000, "nJ": 12000000000, "uJ": 12000000} {
		v, ok := watts(raw, unit, 3)
		if !ok || v != 4 {
			t.Fatal(unit, v)
		}
	}
	for _, v := range []int64{-1, 0} {
		if _, ok := watts(v, "mJ", 3); ok {
			t.Fatal("invalid/stalled")
		}
	}
	if _, ok := watts(1000, "bytes", 1); ok {
		t.Fatal("unknown unit")
	}
	if pct, ok := loadPct([4]uint32{0, 0, 0, 0}, [4]uint32{20, 10, 60, 10}); !ok || pct != 40 {
		t.Fatal(pct)
	}
	var vm [64]uint32
	vm[3] = 20
	vm[22] = 5
	vm[32] = 10
	vm[35] = 60
	if used, ok := memoryUsed(vm, 16, 2000); !ok || used != 1360 {
		t.Fatal(used)
	}
	if v, ok := decodeSMC(0x666c7420, []byte{0, 0, 0x48, 0x42}); !ok || v != 50 {
		t.Fatal(v)
	}
	if _, ok := decodeSMC(0x666c7420, []byte{0, 0, 0x80, 0x7f}); ok {
		t.Fatal("infinite")
	}
}
func TestDVFS(t *testing.T) {
	input := []byte(`"voltage-states9" = <0065cd1d0000000000ca9a3b00000000>
 "voltage-states5-sram" = <40420f000000000080841e0000000000>`)
	tables := parseTables(input)
	if tables[9][0] != 500 || tables[5][1] != 2000 {
		t.Fatal(tables)
	}
	f := fields{}
	stateUsage(tables, "GPUPH", []string{"IDLE", "OFF", "P0", "P1"}, []uint64{1, 1, 2, 6}).emit(f, "gpu")
	if f["gpu_pct"] != 80.0 || f["gpu_mhz"] != 875.0 {
		t.Fatal(f)
	}
	stateUsage(tables, "PCPU0", []string{"IDLE", "P1"}, []uint64{1, 1}).emit(f, "cpu")
	if f["cpu_mhz"] != nil {
		t.Fatal("bad DVFS mapping")
	}
}

func TestDemoDemand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var demand atomic.Bool
	demand.Store(true)
	done := make(chan struct{})
	ch := make(chan fields, 10)
	go func() {
		defer close(done)
		Run(ctx, Config{Demo: true}, demand.Load, func(k string, v fields) {
			if k == "game" {
				ch <- v
			}
		})
	}()
	next := func(state string) {
		t.Helper()
		timeout := time.After(3200 * time.Millisecond)
		for {
			select {
			case v := <-ch:
				if v["state"] == state {
					return
				}
			case <-timeout:
				t.Fatalf("no %s", state)
			}
		}
	}
	next("demo")
	demand.Store(false)
	next("paused")
	demand.Store(true)
	next("demo")
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("did not stop")
	}
}

func TestProcessExit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/echo", sample)
	var output bytes.Buffer
	err := readProcess(cmd, func(r io.Reader) error { _, err := output.ReadFrom(r); return err })
	if err != nil || !cmd.ProcessState.Exited() || strings.TrimSpace(output.String()) != sample {
		t.Fatalf("%v", err)
	}
}

func BenchmarkParse(b *testing.B) {
	data := []byte(sample)
	b.ReportAllocs()
	for range b.N {
		parseTrace(data, Config{})
	}
}

func TestMissingBackendAndDuplicateLayer(t *testing.T) {
	now := time.Now()
	var s selector
	cfg := Config{PID: 940}
	s.inspector = process{key: "940:19", expires: now.Add(time.Hour)}
	for _, l := range parseTrace([]byte(sample), cfg) {
		s.put(l, now, cfg)
	}
	f, _ := s.result(context.Background(), now, cfg)
	if f["backend"] != "Metal (backend unknown)" {
		t.Fatal(f)
	}
	rows := parseTrace([]byte(strings.Replace(sample, "\"badge\"", "19", 1)), cfg)
	if len(rows) != 2 || rows[0].id == rows[1].id {
		t.Fatal(rows)
	}
}

func TestFrameHistogram(t *testing.T) {
	got := frameHistogram([]float64{8.33, 8.34, 12.5, 16.67, 20, 25, 33.33, 33.34, 60000})
	if want := ([7]int{1, 2, 1, 1, 1, 1, 2}); got != want {
		t.Fatalf("histogram = %v, want %v", got, want)
	}
}
