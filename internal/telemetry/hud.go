package telemetry

// Only project measurements with an explicit unit and meaning. Neither arbitrary
// trace keys nor the source dictionaries cross the network. Names other than
// the base trace schema are optional compatibility probes; see README.
func hudStats(presented, interval fields, active float64) (fields, float64) {
	h := fields{}
	if active > 0 && active <= 5 {
		h["active_seconds"] = active
	}
	if n := integer(presented, "Frame Count"); n > 0 && n <= 1000000 {
		h["presented_frames"] = n
	}
	cpu := obj(presented, "On-CPU Walltime Stats")
	if cpu == nil {
		cpu = obj(presented, "CPU Time Stats")
	}
	addDistribution(h, "cpu", cpu)
	gpu := obj(presented, "On-GPU Walltime Stats")
	addDistribution(h, "gpu", gpu)
	if total, ok := number(gpu, "Total (ms)"); ok && total > 0 && total <= 60000 && (gpu["Count"] == nil || h["gpu_count"] != nil) {
		h["gpu_total_ms"] = round(total)
	}
	addDistribution(h, "interval", interval)
	var cpuMS float64
	if v, ok := number(cpu, "Average (ms)"); ok && v > 0 && v <= 60000 {
		if cpu["Count"] == nil || h["cpu_count"] != nil {
			cpuMS = round(v)
		}
	}
	return h, cpuMS
}

func addDistribution(h fields, kind string, src fields) {
	if src == nil {
		return
	}
	if _, exists := src["Count"]; exists {
		n := integer(src, "Count")
		if n < 1 || n > 1000000 {
			return
		}
		h[kind+"_count"] = n
	}
	lo, hasLo := number(src, "Min (ms)", "Minimum (ms)")
	hi, hasHi := number(src, "Max (ms)", "Maximum (ms)")
	if !hasLo || !hasHi || lo <= hi {
		if hasLo && lo <= 60000 {
			h[kind+"_min_ms"] = round(lo)
		}
		if hasHi && hi <= 60000 {
			h[kind+"_max_ms"] = round(hi)
		}
	}
	if kind == "interval" {
		if v, ok := number(src, "Standard Deviation (ms)", "Std Dev (ms)"); ok && v <= 60000 {
			h["interval_stddev_ms"] = round(v)
		}
	}
}
