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
