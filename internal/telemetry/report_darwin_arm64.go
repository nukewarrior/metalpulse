package telemetry

import (
	"bytes"
	"strings"
	"time"
)

const utf8Encoding = 0x08000100

type subscription struct {
	handle, channels, previous uintptr
	last                       time.Time
	every                      int
	kind                       string
}
type report struct {
	tables      tables
	subs        []subscription
	channelKey  uintptr
	release     func(uintptr)
	cstring     func(uintptr, string, uint32) uintptr
	stringValue func(uintptr, *[160]byte, int, uint32) bool
	value       func(uintptr, uintptr) uintptr
	count       func(uintptr) int
	at          func(uintptr, int) uintptr
	getChannels func(uintptr, uintptr, uint64, uint64, uint64) uintptr
	subscribe   func(uintptr, uintptr, *uintptr, uint64, uintptr) uintptr
	samples     func(uintptr, uintptr, uintptr) uintptr
	delta       func(uintptr, uintptr, uintptr) uintptr
	channel     func(uintptr) uintptr
	format      func(uintptr) int32
	unit        func(uintptr) uintptr
	simple      func(uintptr, int32) int64
	states      func(uintptr) int32
	stateTime   func(uintptr, int32) uint64
	stateName   func(uintptr, int32) uintptr
}

func (r *report) text(s uintptr) string {
	if s == 0 {
		return ""
	}
	var dst [160]byte
	if !r.stringValue(s, &dst, len(dst), utf8Encoding) {
		return ""
	}
	n := bytes.IndexByte(dst[:], 0)
	if n < 0 {
		return ""
	}
	return string(dst[:n])
}
func (r *report) cf(s string) uintptr {
	if s == "" {
		return 0
	}
	return r.cstring(0, s, utf8Encoding)
}
func (r *report) open() bool {
	cf := loadLib("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	lib := loadLib("/usr/lib/libIOReport.dylib")
	if !bind(cf, map[string]any{
		"CFRelease": &r.release, "CFStringCreateWithCString": &r.cstring, "CFStringGetCString": &r.stringValue,
		"CFDictionaryGetValue": &r.value, "CFArrayGetCount": &r.count, "CFArrayGetValueAtIndex": &r.at,
	}) || !bind(lib, map[string]any{
		"IOReportCopyChannelsInGroup": &r.getChannels, "IOReportCreateSubscription": &r.subscribe,
		"IOReportCreateSamples": &r.samples, "IOReportCreateSamplesDelta": &r.delta,
		"IOReportChannelGetChannelName": &r.channel, "IOReportChannelGetFormat": &r.format,
		"IOReportChannelGetUnitLabel": &r.unit, "IOReportSimpleGetIntegerValue": &r.simple,
		"IOReportStateGetCount": &r.states, "IOReportStateGetResidency": &r.stateTime, "IOReportStateGetNameForIndex": &r.stateName,
	}) {
		return false
	}
	r.channelKey = r.cf("IOReportChannels")
	if r.channelKey == 0 {
		return false
	}
	r.add("Energy Model", "", "power", 3)
	r.add("CPU Stats", "CPU Core Performance States", "cpu", 2)
	r.add("GPU Stats", "GPU Performance States", "gpu", 2)
	if len(r.subs) == 0 {
		r.close()
		return false
	}
	r.tables = registry()
	return true
}
func (r *report) add(group, sub, kind string, every int) {
	g, h := r.cf(group), r.cf(sub)
	if g == 0 {
		return
	}
	defer r.release(g)
	if h != 0 {
		defer r.release(h)
	} else if sub != "" {
		return
	}
	desired := r.getChannels(g, h, 0, 0, 0)
	if desired == 0 {
		return
	}
	defer r.release(desired)
	s := subscription{every: every, kind: kind}
	s.handle = r.subscribe(0, desired, &s.channels, 0, 0)
	if s.handle == 0 || s.channels == 0 {
		if s.handle != 0 {
			r.release(s.handle)
		}
		if s.channels != 0 {
			r.release(s.channels)
		}
		return
	}
	r.subs = append(r.subs, s)
}
func (r *report) close() {
	for _, s := range r.subs {
		if s.previous != 0 {
			r.release(s.previous)
		}
		r.release(s.handle)
		r.release(s.channels)
	}
	r.release(r.channelKey)
}

func (r *report) sample(f fields, sec int) {
	for i := range r.subs {
		s := &r.subs[i]
		if sec%s.every != 0 {
			continue
		}
		switch s.kind {
		case "cpu":
			delete(f, "cpu_mhz")
		case "gpu":
			delete(f, "gpu_pct")
			delete(f, "gpu_mhz")
		case "power":
			delete(f, "cpu_w")
			delete(f, "gpu_w")
		}
		now := time.Now()
		fresh := r.samples(s.handle, s.channels, 0)
		if fresh == 0 {
			continue
		}
		old, interval := s.previous, now.Sub(s.last).Seconds()
		s.previous = fresh
		s.last = now
		if old == 0 {
			continue
		}
		data := r.delta(old, fresh, 0)
		r.release(old)
		if data == 0 {
			continue
		}
		if interval > 0 && interval < 15 {
			r.visit(data, f, s.kind, interval)
		}
		r.release(data)
	}
}
func (r *report) visit(data uintptr, f fields, kind string, interval float64) {
	rows := r.value(data, r.channelKey)
	if rows == 0 {
		return
	}
	count := r.count(rows)
	if count < 1 || count > 16384 {
		return
	}
	var val residency
	for i := 0; i < count; i++ {
		row := r.at(rows, i)
		if row == 0 {
			continue
		}
		name := r.text(r.channel(row))
		if kind == "power" {
			if r.format(row) != 1 || (name != "CPU Energy" && name != "GPU Energy") {
				continue
			}
			v, ok := watts(r.simple(row, 0), r.text(r.unit(row)), interval)
			if ok {
				f[strings.ToLower(name[:3])+"_w"] = v
			}
			continue
		}
		if r.format(row) != 2 {
			continue
		}
		if kind == "gpu" && name != "GPUPH" {
			continue
		}
		n := r.states(row)
		if n < 1 || n > 128 {
			continue
		}
		list := make([]string, n)
		times := make([]uint64, n)
		for j := int32(0); j < n; j++ {
			list[j] = r.text(r.stateName(row, j))
			times[j] = r.stateTime(row, j)
		}
		val.merge(stateUsage(r.tables, name, list, times))
	}
	val.emit(f, kind)
}
