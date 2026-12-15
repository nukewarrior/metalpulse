package telemetry

import (
	"testing"
	"time"
)

// Runs on hosted Apple Silicon CI as well as on a physical Mac. Virtualized
// hosts need only supply Mach; missing private sensor APIs are not a failure.
func TestMachCounters(t *testing.T) {
	var m mach
	if !m.open(loadLib("/usr/lib/libSystem.B.dylib")) {
		t.Fatal("Mach functions unavailable")
	}
	f := fields{}
	m.sample(f, 0)
	if m.total == 0 || m.page == 0 || !m.have {
		t.Fatalf("missing basic Mach stats (memory=%d pagesize=%d cpu=%t)", m.total, m.page, m.have)
	}
	time.Sleep(250 * time.Millisecond)
	m.sample(f, 2)
	if v, ok := f["cpu_pct"].(float64); !ok || v < 0 || v > 100 {
		t.Fatalf("invalid CPU load: %v", f)
	}
}
func TestAvailableReadOnlySensors(t *testing.T) {
	f := fields{}
	var s smc
	if s.open(loadLib("/usr/lib/libSystem.B.dylib")) {
		defer s.close(s.conn)
		s.sample(f)
	}
	var r report
	if r.open() {
		defer r.close()
		r.sample(f, 0)
		time.Sleep(300 * time.Millisecond)
		r.sample(f, 6)
	}
	for key, raw := range f {
		v, ok := raw.(float64)
		if !ok || v < 0 {
			t.Fatalf("unexpected %s metric", key)
		}
	}
	t.Logf("available optional sensor count: %d", len(f))
}

// Exercise the actual system ABIs in macOS CI, including CF ownership and
// Mach buffer release. A VM need not expose private storage or NIC counters.
func TestOverviewSensors(t *testing.T) {
	lib := loadLib("/usr/lib/libSystem.B.dylib")
	var m mach
	if !m.open(lib) {
		t.Fatal("Mach unavailable")
	}
	var o overview
	o.open(lib, m.host)
	defer o.storage.close()
	f := fields{}
	o.sample(f, 0)
	time.Sleep(300 * time.Millisecond)
	o.sample(f, 2)
	for _, k := range []string{"network_rx_bps", "network_tx_bps", "disk_read_bps", "disk_write_bps"} {
		if v, ok := f[k]; ok && (v.(float64) < 0 || v.(float64) > 1<<40) {
			t.Fatal(k)
		}
	}
	if pct, ok := f["cpu_cores_pct"].([]float64); ok {
		for _, v := range pct {
			if v < 0 || v > 100 {
				t.Fatal("invalid core load")
			}
		}
	}
	if _, ok := f["uptime_seconds"]; !ok {
		t.Error("missing kern.boottime")
	}
	t.Logf("overview fields=%d per-core=%t storage=%t network=%t capacity=%t swap=%t", len(f), f["cpu_cores_pct"] != nil, f["disk_read_bps"] != nil, f["network_rx_bps"] != nil, f["disk_total_bytes"] != nil, f["swap_total_bytes"] != nil)
}
