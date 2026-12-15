package telemetry

import (
	"encoding/binary"
	"math"
	"time"
)

// A rate is meaningful only for two complete observations of the same sources.
// Do not mistake a newly attached drive's lifetime bytes for a traffic spike.
type bytePairs map[uint64][2]uint64
type byteMeter struct {
	previous bytePairs
	stamp    time.Time
}

func (m *byteMeter) sample(f fields, in, out string, now time.Time, next bytePairs) {
	delete(f, in)
	delete(f, out)
	prev, elapsed := m.previous, now.Sub(m.stamp).Seconds()
	m.previous, m.stamp = next, now
	if elapsed <= 0 || elapsed > 10 || len(next) == 0 || len(next) != len(prev) {
		return
	}
	var a, b float64
	for id, v := range next {
		p, ok := prev[id]
		if !ok || p[0] > v[0] || p[1] > v[1] {
			return
		}
		a += float64(v[0]-p[0]) / elapsed
		b += float64(v[1]-p[1]) / elapsed
	}
	if a <= 1<<40 && b <= 1<<40 {
		f[in], f[out] = math.Round(a), math.Round(b)
	}
}

// XNU Darwin arm64 NET_RT_IFLIST2: if_msghdr2 (32) + if_data64 (128)
// followed by sockaddr_dl. Only active enN links, never lo0, bridges or
// virtual tunnels. No local interface names, IP or MAC addresses are emitted.
func ethernetBytes(rib []byte) bytePairs {
	c := make(bytePairs)
	le := binary.LittleEndian
	for len(rib) > 0 {
		if len(rib) < 4 {
			return nil
		}
		n := int(le.Uint16(rib))
		if n < 4 || n > len(rib) || rib[2] != 5 {
			return nil
		}
		p := rib[:n]
		rib = rib[n:]
		if p[3] != 0x12 { // RTM_IFINFO2
			continue
		}
		if len(p) < 168 {
			return nil
		}
		if le.Uint32(p[4:]) != 0x10 || le.Uint32(p[8:])&1 == 0 || p[32] != 6 {
			continue // RTA_IFP, IFF_UP, IFT_ETHER
		}
		addr := p[160:]
		nameLen := int(addr[5])
		if addr[1] != 0x12 || int(addr[0]) > len(addr) || int(addr[0]) < 8+nameLen || nameLen < 3 || nameLen > 15 {
			continue
		}
		name := addr[8 : 8+nameLen]
		if name[0] != 'e' || name[1] != 'n' {
			continue
		}
		valid := true
		for _, b := range name[2:] {
			if b < '0' || b > '9' {
				valid = false
				break
			}
		}
		id := uint64(le.Uint16(p[12:]))
		if valid && id > 0 && id == uint64(le.Uint16(addr[2:])) {
			c[id] = [2]uint64{le.Uint64(p[96:]), le.Uint64(p[104:])}
		}
	}
	return c
}

func memoryParts(f fields, vm [64]uint32, page, total uint64) {
	if used, ok := memoryUsed(vm, page, total); ok {
		f["memory_used_bytes"] = used
		f["memory_available_bytes"] = total - used
		if vm[35] >= vm[22] {
			f["memory_wired_bytes"] = uint64(vm[3]) * page
			f["memory_compressed_bytes"] = uint64(vm[32]) * page
			f["memory_anonymous_bytes"] = uint64(vm[35]-vm[22]) * page
		}
	}
}

func coreUsage(before, now [][4]uint32) []float64 {
	if len(before) == 0 || len(before) != len(now) {
		return nil
	}
	pct := make([]float64, len(now))
	for i, c := range now {
		p, ok := loadPct(before[i], c)
		if !ok {
			return nil
		}
		pct[i] = p
	}
	return pct
}
