package telemetry

import (
	"encoding/binary"
	"encoding/hex"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func loadPct(a, b [4]uint32) (float64, bool) {
	var total, idle uint64
	for i := range a {
		d := uint64(b[i] - a[i])
		total += d
		if i == 2 {
			idle = d
		}
	}
	if total == 0 {
		return 0, false
	}
	return round(100 * float64(total-idle) / float64(total)), true
}

// XNU vm_statistics64, 32-bit natural_t indices. Approximate resident
// non-reclaimable memory as wired + compressor + anonymous - purgeable.
func memoryUsed(vm [64]uint32, page, total uint64) (uint64, bool) {
	n := uint64(vm[3]) + uint64(vm[32]) + uint64(vm[35])
	purgeable := uint64(vm[22])
	if n < purgeable || page == 0 || n-purgeable > total/page {
		return 0, false
	}
	return (n - purgeable) * page, true
}

func decodeSMC(kind uint32, b []byte) (float64, bool) {
	var v float64
	switch {
	case kind == 0x666c7420 && len(b) == 4:
		v = float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	case kind == 0x75693820 && len(b) == 1:
		v = float64(b[0])
	case kind == 0x66706532 && len(b) == 2:
		v = float64(binary.BigEndian.Uint16(b)) / 4
	case kind == 0x73703738 && len(b) == 2:
		v = float64(int16(binary.BigEndian.Uint16(b))) / 256
	default:
		return 0, false
	}
	return v, !math.IsNaN(v) && !math.IsInf(v, 0)
}

func watts(raw int64, unit string, sec float64) (float64, bool) {
	if raw <= 0 || sec <= 0 || sec > 15 {
		return 0, false
	}
	unit = strings.TrimSpace(unit)
	var factor float64
	switch unit {
	case "J":
		factor = 1
	case "mJ":
		factor = 1e-3
	case "µJ", "uJ", "μJ":
		factor = 1e-6
	case "nJ":
		factor = 1e-9
	default:
		return 0, false
	}
	v := float64(raw) * factor / sec
	return round(v), v > 0 && v <= 1000
}

type tables map[int][]float64

var voltageTable = regexp.MustCompile(`"voltage-states([0-9]+)(-sram)?"\s*=\s*<([0-9a-fA-F]+)>`)

func parseTables(raw []byte) tables {
	frequencies := tables{}
	for _, m := range voltageTable.FindAllSubmatch(raw, 512) {
		index, e := strconv.Atoi(string(m[1]))
		if e != nil {
			continue
		}
		if index != 9 && len(m[2]) == 0 && len(frequencies[index]) != 0 {
			continue
		}
		if index == 9 && len(m[2]) != 0 {
			continue
		}
		data, e := hex.DecodeString(string(m[3]))
		if e != nil || len(data)%8 != 0 {
			continue
		}
		var freq []float64
		for ; len(data) > 0; data = data[8:] {
			n := binary.LittleEndian.Uint32(data)
			if n == 0 {
				continue
			}
			mhz := float64(n) / 1e6
			if mhz < 30 {
				mhz *= 1000
			}
			if mhz < 30 || mhz > 10000 || len(freq) > 0 && freq[len(freq)-1] > mhz {
				freq = nil
				break
			}
			freq = append(freq, mhz)
		}
		if len(freq) > 0 {
			frequencies[index] = freq
		}
	}
	return frequencies
}

type residency struct {
	active, total, weighted, known float64
}

func (v *residency) merge(a residency) {
	v.active += a.active
	v.total += a.total
	v.weighted += a.weighted
	v.known += a.known
}
func (v residency) emit(f fields, kind string) {
	if v.total > 0 && kind == "gpu" {
		f["gpu_pct"] = round(v.active * 100 / v.total)
	}
	if v.active > 0 && v.active == v.known {
		f[kind+"_mhz"] = round(v.weighted / v.active)
	}
}
func stateUsage(t tables, name string, names []string, durations []uint64) residency {
	var out residency
	if len(names) != len(durations) {
		return out
	}
	var buckets []float64
	var table []float64
	switch {
	case strings.HasPrefix(name, "GPUPH"):
		table = t[9]
	case strings.HasPrefix(name, "ECPU"):
		table = t[1]
	case strings.HasPrefix(name, "MCPU"):
		table = t[22]
		if len(table) == 0 {
			table = t[23]
		}
	case strings.HasPrefix(name, "PCPU"):
		table = t[5]
	default:
		return out
	}
	for i, label := range names {
		if durations[i] >= 1<<63 || label == "" {
			return residency{}
		}
		d := float64(durations[i])
		out.total += d
		switch strings.ToUpper(strings.TrimSpace(label)) {
		case "IDLE", "DOWN", "OFF", "SLEEP", "PWRGATE", "POWER GATED":
			continue
		}
		out.active += d
		buckets = append(buckets, d)
	}
	if len(buckets) > 0 && len(buckets) == len(table) {
		for i, d := range buckets {
			out.weighted += d * table[i]
		}
		out.known = out.active
	}
	return out
}
