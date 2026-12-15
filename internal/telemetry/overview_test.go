package telemetry

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

// Synthetic trace: optional names are parser probes, not an assertion that all
// macOS versions, layers or renderers report these groups.
func TestHUDProjection(t *testing.T) {
	const source = `{"PID":13,"Layers":[{"Layer ID":"a","Performance Stats":{
		"Time Active (sec)":0.75,
		"Presented Frame Stats":{"FPS":60,"Frame Count":45,"secret":"/private/example",
			"On-GPU Walltime Stats":{"Count":45,"Total (ms)":270,"Min (ms)":3,"Max (ms)":9,"Average (ms)":6},
			"On-CPU Walltime Stats":{"Count":44,"Min (ms)":0.5,"Max (ms)":3.4,"Average (ms)":2.123}},
		"Frame-On-Glass Interval Stats":{"Count":44,"Average (ms)":16.7,"Max (ms)":28.2,
			"Min (ms)":11.4,"Standard Deviation (ms)":2.31,"another":987654}}}]}`
	cfg := Config{PID: 13}
	rows := parseTrace([]byte(source), cfg)
	if len(rows) != 1 {
		t.Fatalf("expected one layer, got %d", len(rows))
	}
	now := time.Now()
	s := selector{inspector: process{key: "13:a", expires: now.Add(time.Minute)}}
	s.put(rows[0], now, cfg)
	s.put(rows[0], now.Add(2*time.Second), cfg)
	out, _ := s.result(context.Background(), now.Add(3*time.Second), cfg)
	h, ok := out["hud"].(fields)
	if !ok || len(h) != 13 || h["gpu_total_ms"] != 270.0 || h["active_seconds"] != .75 || h["gpu_count"] != 45 || h["cpu_count"] != 44 || h["interval_min_ms"] != 11.4 || h["interval_max_ms"] != 28.2 || h["interval_stddev_ms"] != 2.31 || h["presented_frames"] != 45 || out["cpu_ms"] != 2.12 || out["runtime_seconds"] != int64(2) || out["low1_fps"] != nil {
		t.Fatal(out)
	}
	encoded, err := json.Marshal(out)
	if err != nil || strings.Contains(string(encoded), "private") || strings.Contains(string(encoded), "987654") {
		t.Fatal("leaked input", string(encoded), err)
	}
	other := layer{pid: 13, id: "a", seconds: 1, fps: 60}
	s.put(other, now.Add(6*time.Second), cfg)
	out, _ = s.result(context.Background(), now.Add(6*time.Second), cfg)
	if out["runtime_seconds"] != int64(0) || out["cpu_ms"] != nil || out["hud"] != nil {
		t.Fatal("stale data after restart", out)
	}
}

func TestHUDUnknownDoesNotBecomeZero(t *testing.T) {
	fieldsOut, cpu := hudStats(fields{
		"Frame Count": "1e30", "CPU Time Stats": fields{"Count": "0", "Average (ms)": "24"},
		"On-GPU Walltime Stats": fields{"Min (ms)": "9", "Max (ms)": "2"},
	}, fields{"Min (ms)": "-2", "Max (ms)": "NaN", "Std Dev (ms)": "+Inf"}, math.Inf(1))
	if len(fieldsOut) != 0 || cpu != 0 {
		t.Fatal(fieldsOut, cpu)
	}
	rows := parseTrace([]byte(sample), Config{Layer: "badge"})
	if len(rows) != 1 || len(rows[0].hud) > 0 || rows[0].cpu != 0 {
		t.Fatal("missing source should not gain metrics")
	}
}

func TestTrafficMeter(t *testing.T) {
	var b byteMeter
	f := fields{}
	now := time.Now()
	step := func(c bytePairs, in, out any) {
		t.Helper()
		b.sample(f, "rx", "tx", now, c)
		if f["rx"] != in || f["tx"] != out {
			t.Fatalf("got %v, want %v/%v", f, in, out)
		}
		now = now.Add(2 * time.Second)
	}
	step(bytePairs{7: {100, 50}, 9: {40, 20}}, nil, nil)
	step(bytePairs{7: {120, 54}, 9: {60, 26}}, 20.0, 5.0)
	step(bytePairs{7: {120, 54}, 9: {60, 26}}, 0.0, 0.0)
	step(bytePairs{7: {100, 54}, 9: {60, 26}}, nil, nil) // counter reset
	step(bytePairs{7: {120, 54}, 8: {60, 26}}, nil, nil) // device change
	step(nil, nil, nil)
	step(bytePairs{7: {100, 50}}, nil, nil)
	now = now.Add(30 * time.Second)
	step(bytePairs{7: {120, 55}}, nil, nil)
	step(bytePairs{7: {math.MaxUint64, 55}}, nil, nil)
}

func TestDarwinLinkRecords(t *testing.T) {
	record := func(id uint16, name string) []byte {
		p := make([]byte, 184)
		le := binary.LittleEndian
		le.PutUint16(p, uint16(len(p)))
		p[2], p[3], p[4], p[8], p[32] = 5, 18, 16, 1, 6
		le.PutUint16(p[12:], id)
		le.PutUint64(p[96:], 1<<44+100)
		le.PutUint64(p[104:], 1<<44+50)
		p[160], p[161], p[165] = 24, 18, byte(len(name))
		le.PutUint16(p[162:], id)
		copy(p[168:], name)
		return p
	}
	raw := append(record(1, "en0"), record(2, "utun3")...)
	raw = append(raw, record(3, "enX")...)
	result := ethernetBytes(raw)
	if len(result) != 1 || result[1] != [2]uint64{1<<44 + 100, 1<<44 + 50} {
		t.Fatal(result)
	}
	for i := 1; i < len(raw); i++ {
		if i%184 != 0 && len(ethernetBytes(raw[:i])) > 0 {
			t.Fatal("accepted truncated record", i)
		}
	}
	bad := record(1, "en0")
	bad[165] = 255
	if len(ethernetBytes(bad)) > 0 {
		t.Fatal("bad length")
	}
}

func TestMemoryPartsAndCoreLoads(t *testing.T) {
	var vm [64]uint32
	vm[3], vm[32], vm[35], vm[22] = 10, 5, 60, 8
	f := fields{}
	memoryParts(f, vm, 16, 2048)
	if f["memory_wired_bytes"] != uint64(160) || f["memory_compressed_bytes"] != uint64(80) || f["memory_anonymous_bytes"] != uint64(832) || f["memory_available_bytes"] != uint64(976) {
		t.Fatal(f)
	}
	start := make([][4]uint32, 2)
	data := [][4]uint32{{50, 0, 50, 0}, {10, 0, 90, 0}}
	pct := coreUsage(start, data)
	if len(pct) != 2 || pct[0] != 50 || pct[1] != 10 || coreUsage(data, data) != nil || coreUsage(nil, data) != nil {
		t.Fatal(pct)
	}
}

func TestDemoIncludesDashboardSources(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	snap := map[string]fields{}
	demo(ctx, func(k string, f fields) {
		snap[k] = f
		if k == "system" {
			cancel()
		}
	})
	for k, keys := range map[string][]string{"game": {"hud", "runtime_seconds", "cpu_ms", "low1_fps"}, "system": {"network_rx_bps", "network_tx_bps", "disk_read_bps", "disk_write_bps", "memory_anonymous_bytes", "cpu_cores_pct"}} {
		if snap[k]["state"] != "demo" {
			t.Fatal("missing synthetic marker")
		}
		for _, key := range keys {
			if snap[k][key] == nil {
				t.Fatal("missing demo field", key)
			}
		}
	}
}
