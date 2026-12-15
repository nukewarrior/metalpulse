package telemetry

import (
	"encoding/binary"
	"math"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
)

// All optional calls are made inside the existing isolated sensor process.
// Basic mode skips them, including if a native API previously failed.
type overview struct {
	core          coreMeter
	storage       storageMeter
	disk, network byteMeter
}

func (o *overview) open(system uintptr, host uint32) {
	if !o.core.open(system, host) {
		o.core = coreMeter{}
	}
	if !o.storage.open() {
		o.storage = storageMeter{}
	}
}

func (o *overview) sample(f fields, sec int) {
	if sec%2 == 0 {
		o.core.sample(f)
		var links bytePairs
		if rib, err := syscall.RouteRIB(syscall.NET_RT_IFLIST2, 0); err == nil {
			links = ethernetBytes(rib)
		}
		o.network.sample(f, "network_rx_bps", "network_tx_bps", time.Now(), links)
		drives := o.storage.read()
		o.disk.sample(f, "disk_read_bps", "disk_write_bps", time.Now(), drives)
	}
	if sec%5 == 0 {
		// Go's syscall.Sysctl strips one trailing zero byte, even for binary results.
		delete(f, "swap_total_bytes")
		delete(f, "swap_used_bytes")
		if b, err := syscall.Sysctl("vm.swapusage"); err == nil && (len(b) == 31 || len(b) == 32) {
			total := binary.LittleEndian.Uint64([]byte(b[:8]))
			used := binary.LittleEndian.Uint64([]byte(b[16:24]))
			if used <= total && total < 1<<53 {
				f["swap_total_bytes"], f["swap_used_bytes"] = total, used
			}
		}
		delete(f, "uptime_seconds")
		if b, err := syscall.Sysctl("kern.boottime"); err == nil && (len(b) == 15 || len(b) == 16) {
			boot := int64(binary.LittleEndian.Uint64([]byte(b[:8])))
			now := time.Now().Unix()
			if boot > 0 && boot <= now {
				f["uptime_seconds"] = now - boot
			}
		}
	}
	if sec%30 == 0 {
		delete(f, "disk_total_bytes")
		delete(f, "disk_free_bytes")
		var s syscall.Statfs_t
		if syscall.Statfs("/System/Volumes/Data", &s) == nil && s.Bsize > 0 && s.Blocks > 0 && s.Bavail <= s.Blocks && s.Blocks <= math.MaxInt64/uint64(s.Bsize) {
			f["disk_total_bytes"] = s.Blocks * uint64(s.Bsize)
			f["disk_free_bytes"] = s.Bavail * uint64(s.Bsize)
		}
	}
}

type coreMeter struct {
	host, task uint32
	info       func(uint32, int32, *uint32, *uintptr, *uint32) int32
	copyTicks  func(*uint32, uintptr, uintptr) uintptr
	free       func(uint32, uintptr, uintptr) int32
	prev       [][4]uint32
}

func (c *coreMeter) open(lib uintptr, host uint32) bool {
	if !bind(lib, map[string]any{"host_processor_info": &c.info, "memcpy": &c.copyTicks, "mach_vm_deallocate": &c.free}) {
		return false
	}
	addr, err := purego.Dlsym(lib, "mach_task_self_")
	if err != nil || addr == 0 {
		return false
	}
	c.copyTicks(&c.task, addr, 4)
	c.host = host
	return c.task != 0
}

func (c *coreMeter) sample(f fields) {
	delete(f, "cpu_cores_pct")
	if c.info == nil {
		return
	}
	var n, words uint32
	var ptr uintptr
	prev := c.prev
	c.prev = nil
	if c.info(c.host, 2, &n, &ptr, &words) != 0 || ptr == 0 {
		return
	}
	size := uintptr(words) * 4
	defer c.free(c.task, ptr, size)
	if n == 0 || n > 128 || words != 4*n {
		return
	}
	ticks := make([][4]uint32, n)
	c.copyTicks(&ticks[0][0], ptr, size)
	if pct := coreUsage(prev, ticks); pct != nil {
		f["cpu_cores_pct"] = pct
	}
	c.prev = ticks
}

// IOBlockStorageDriver reports lifetime byte counts. Read only its Statistics
// property (not serial numbers, volumes or paths). Registry IDs stay local.
type storageMeter struct {
	match                func(string) uintptr
	services             func(uint32, uintptr, *uint32) int32
	next                 func(uint32) uint32
	valid                func(uint32) uint32
	release              func(uint32) int32
	getID                func(uint32, *uint64) int32
	property             func(uint32, uintptr, uintptr, uint32) uintptr
	cfRelease            func(uintptr)
	cfString             func(uintptr, string, uint32) uintptr
	typeID               func(uintptr) uintptr
	dictType, numberType func() uintptr
	getValue             func(uintptr, uintptr) uintptr
	getNumber            func(uintptr, int, *int64) bool
	keys                 [3]uintptr
}

func (s *storageMeter) open() bool {
	io := loadLib("/System/Library/Frameworks/IOKit.framework/IOKit")
	cf := loadLib("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	if !bind(io, map[string]any{
		"IOServiceMatching": &s.match, "IOServiceGetMatchingServices": &s.services,
		"IOIteratorNext": &s.next, "IOIteratorIsValid": &s.valid, "IOObjectRelease": &s.release,
		"IORegistryEntryGetRegistryEntryID": &s.getID, "IORegistryEntryCreateCFProperty": &s.property,
	}) || !bind(cf, map[string]any{
		"CFRelease": &s.cfRelease, "CFStringCreateWithCString": &s.cfString, "CFGetTypeID": &s.typeID,
		"CFDictionaryGetTypeID": &s.dictType, "CFNumberGetTypeID": &s.numberType,
		"CFDictionaryGetValue": &s.getValue, "CFNumberGetValue": &s.getNumber,
	}) {
		return false
	}
	for i, name := range [...]string{"Statistics", "Bytes (Read)", "Bytes (Write)"} {
		s.keys[i] = s.cfString(0, name, utf8Encoding)
		if s.keys[i] == 0 {
			s.close()
			return false
		}
	}
	return true
}

func (s *storageMeter) close() {
	for i, k := range s.keys {
		if k != 0 {
			s.cfRelease(k)
			s.keys[i] = 0
		}
	}
}

func (s *storageMeter) read() bytePairs {
	if s.keys[0] == 0 {
		return nil
	}
	match := s.match("IOBlockStorageDriver")
	var it uint32
	if match == 0 || s.services(0, match, &it) != 0 || it == 0 {
		return nil
	}
	defer s.release(it)
	out := make(bytePairs)
	for range 128 {
		drive := s.next(it)
		if drive == 0 {
			if s.valid(it) == 0 {
				return nil
			}
			return out
		}
		s.collect(drive, out)
	}
	return nil
}

func (s *storageMeter) collect(drive uint32, out bytePairs) {
	defer s.release(drive)
	var id uint64
	if s.getID(drive, &id) != 0 || id == 0 {
		return
	}
	stats := s.property(drive, s.keys[0], 0, 0)
	if stats == 0 {
		return
	}
	defer s.cfRelease(stats)
	if s.typeID(stats) != s.dictType() {
		return
	}
	var pair [2]uint64
	for i, key := range s.keys[1:] {
		number := s.getValue(stats, key)
		var v int64
		if number == 0 || s.typeID(number) != s.numberType() || !s.getNumber(number, 4, &v) || v < 0 {
			return // kCFNumberSInt64Type
		}
		pair[i] = uint64(v)
	}
	out[id] = pair
}
