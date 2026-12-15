package telemetry

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/ebitengine/purego"
)

// No direct linking against private frameworks. Load only fixed system paths;
// a missing group of symbols disables that group, not the dashboard.
func bind(lib uintptr, syms map[string]any) bool {
	if lib == 0 {
		return false
	}
	for name, ptr := range syms {
		addr, err := purego.Dlsym(lib, name)
		if err != nil || addr == 0 {
			return false
		}
		purego.RegisterFunc(ptr, addr)
	}
	return true
}
func loadLib(path string) uintptr {
	h, _ := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	return h
}

type mach struct {
	host  uint32
	total uint64
	page  uint64
	prev  [4]uint32
	have  bool
	cpu   func(uint32, int32, *[4]uint32, *uint32) int32
	vm    func(uint32, int32, *[64]uint32, *uint32) int32
}

func (m *mach) open(lib uintptr) bool {
	var self func() uint32
	var size func(uint32, *uint32) int32
	var sysctl func(string, *uint64, *uintptr, uintptr, uintptr) int32
	if !bind(lib, map[string]any{"mach_host_self": &self, "host_page_size": &size, "sysctlbyname": &sysctl, "host_statistics": &m.cpu, "host_statistics64": &m.vm}) {
		return false
	}
	m.host = self()
	var page uint32
	if size(m.host, &page) == 0 {
		m.page = uint64(page)
	}
	n := uintptr(8)
	if sysctl("hw.memsize", &m.total, &n, 0, 0) != 0 || n != 8 {
		m.total = 0
	}
	return true
}
func (m *mach) sample(f fields, sec int) {
	if sec%2 == 0 {
		delete(f, "cpu_pct")
		var cur [4]uint32
		n := uint32(len(cur))
		if m.cpu(m.host, 3, &cur, &n) == 0 && n == 4 {
			if m.have {
				if x, ok := loadPct(m.prev, cur); ok {
					f["cpu_pct"] = x
				}
			}
			m.prev = cur
			m.have = true
		} else {
			m.have = false
		}
	}
	if sec%5 == 0 && m.total != 0 {
		f["memory_total_bytes"] = m.total
		delete(f, "memory_used_bytes")
		delete(f, "memory_available_bytes")
		delete(f, "memory_wired_bytes")
		delete(f, "memory_compressed_bytes")
		delete(f, "memory_anonymous_bytes")
		n := uint32(64)
		var vm [64]uint32
		if m.vm(m.host, 4, &vm, &n) == 0 && n >= 36 {
			memoryParts(f, vm, m.page, m.total)
		}
	}
}

type smcKey struct {
	code uint32
	size uint32
	kind uint32
}
type smc struct {
	conn  uint32
	call  func(uint32, uint32, *[80]byte, uintptr, *[80]byte, *uintptr) int32
	close func(uint32) int32
	keys  map[string]smcKey
}

func (s *smc) open(system uintptr) bool {
	iokit := loadLib("/System/Library/Frameworks/IOKit.framework/IOKit")
	var match func(string) uintptr
	var service func(uint32, uintptr) uint32
	var release func(uint32) int32
	var open func(uint32, uint32, uint32, *uint32) int32
	var copyValue func(*uint32, uintptr, uintptr) uintptr
	if !bind(iokit, map[string]any{"IOServiceMatching": &match, "IOServiceGetMatchingService": &service, "IOObjectRelease": &release, "IOServiceOpen": &open, "IOServiceClose": &s.close, "IOConnectCallStructMethod": &s.call}) || !bind(system, map[string]any{"memcpy": &copyValue}) {
		return false
	}
	addr, err := purego.Dlsym(system, "mach_task_self_")
	if err != nil || addr == 0 {
		return false
	}
	var task uint32
	copyValue(&task, addr, 4)
	dict := match("AppleSMC")
	if dict == 0 {
		return false
	}
	device := service(0, dict)
	if device == 0 {
		return false
	}
	defer release(device)
	if open(device, task, 0, &s.conn) != 0 || s.conn == 0 {
		return false
	}
	s.keys = make(map[string]smcKey)
	return true
}

// Read-only whitelist: never issue SMC writes, fan commands or mode changes.
func (s *smc) query(k smcKey, op byte) (out [80]byte, ok bool) {
	if op != 9 && op != 5 {
		return out, false
	}
	var in [80]byte
	binary.LittleEndian.PutUint32(in[:], k.code)
	binary.LittleEndian.PutUint32(in[28:], k.size)
	binary.LittleEndian.PutUint32(in[32:], k.kind)
	in[42] = op
	n := uintptr(80)
	ok = s.call(s.conn, 2, &in, 80, &out, &n) == 0 && n == 80 && out[40] == 0
	return
}
func (s *smc) read(key string) (float64, bool) {
	k, found := s.keys[key]
	if !found {
		k.code = binary.BigEndian.Uint32([]byte(key))
		out, ok := s.query(k, 9)
		if ok {
			k.size = binary.LittleEndian.Uint32(out[28:])
			k.kind = binary.LittleEndian.Uint32(out[32:])
		}
		s.keys[key] = k
	}
	if k.size == 0 || k.size > 4 {
		return 0, false
	}
	out, ok := s.query(k, 5)
	if !ok {
		return 0, false
	}
	return decodeSMC(k.kind, out[48:48+k.size])
}

func (s *smc) sample(f fields) {
	for name, keys := range map[string]string{
		"cpu_temp_c": "Tp00 Tp01 Tp04 Tp05 Tp08 Tp09 Tp0C Tp0D Tp0G Tp0H Tp0K Tp0L Tp0O Tp0P Tp0R Tp0T Tp0U Tp0V Tp0X Tp0Y Tp0a Tp0b Tp0d Tp0e Tp0g Tp0j Tp0m Tp0p Tp0u Tp0y Tp1E Tp1I Tp1Q Tp1U Tp1g Te04 Te05 Te09 Te0G Te0H Te0P Te0S",
		"gpu_temp_c": "Tg04 Tg05 Tg0C Tg0D Tg0G Tg0H Tg0K Tg0L Tg0T Tg0U Tg0X Tg0d Tg0e Tg0f Tg0g Tg0j Tg0k Tg1U Tg1Y Tg1c Tg1g Tg1k",
	} {
		delete(f, name)
		sum, n := 0.0, 0
		for _, key := range strings.Fields(keys) {
			if v, ok := s.read(key); ok && v >= 15 && v < 125 && v != 40 {
				sum += v
				n++
			}
		}
		if n > 0 {
			f[name] = round(sum / float64(n))
		}
	}
	delete(f, "system_w")
	delete(f, "fan_rpm")
	if x, ok := s.read("PSTR"); ok && x > 0 && x < 2000 {
		f["system_w"] = round(x)
	}
	rpm := -1.0
	for _, key := range []string{"F0Ac", "F1Ac", "F2Ac", "F3Ac"} {
		if x, ok := s.read(key); ok && x >= 0 && x < 20000 {
			rpm = max(x, rpm)
		}
	}
	if rpm >= 0 {
		f["fan_rpm"] = round(rpm)
	}
}

func sensorLoop(w io.Writer) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib := loadLib("/usr/lib/libSystem.B.dylib")
	var m mach
	if !m.open(lib) {
		return
	}
	basic := os.Getenv("METALPULSE_BASIC_SENSORS") == "1"
	var extra overview
	if !basic {
		extra.open(lib, m.host)
		defer extra.storage.close()
	}
	var s smc
	smcOK := !basic && s.open(lib)
	if smcOK {
		defer s.close(s.conn)
	}
	var power report
	reportOK := !basic && power.open()
	if reportOK {
		defer power.close()
	}
	f := fields{"state": "live", "basis": "Mach"}
	if smcOK {
		f["basis"] = f["basis"].(string) + " + SMC"
	}
	if reportOK {
		f["basis"] = f["basis"].(string) + " + IOReport"
	}
	if basic || !smcOK || !reportOK {
		f["state"] = "partial"
		f["detail"] = "Some private sensors unavailable; unsupported metrics omitted"
	}
	enc := json.NewEncoder(w)
	t := time.NewTicker(time.Second)
	defer t.Stop()
	parent := os.Getppid()
	for sec := 0; parent > 1 && os.Getppid() == parent; sec++ {
		m.sample(f, sec)
		if !basic {
			extra.sample(f, sec)
		}
		if smcOK && sec%5 == 0 {
			s.sample(f)
		}
		if reportOK {
			power.sample(f, sec)
		}
		if enc.Encode(f) != nil {
			return
		}
		<-t.C
	}
}
func registry() tables {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	cmd := exec.CommandContext(ctx, "/usr/sbin/ioreg", "-r", "-n", "pmgr", "-d", "1", "-l", "-w", "0")
	var b modules
	cmd.Stdout = &b
	if cmd.Run() != nil {
		return nil
	}
	return parseTables(b.Bytes())
}
