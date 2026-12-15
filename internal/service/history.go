package service

import (
	"fmt"
	"net/url"
	"strconv"
	"time"
)

const archiveStep = 12 * time.Second
const archiveMax = 300 // one hour at the native archive resolution

type archive struct {
	ring
	bucket int64
}

func newArchive(capacity int) archive {
	return archive{ring: ring{nodes: make([]sample, min(capacity, archiveMax))}, bucket: -1}
}

// Keep the most recently received sample in each occupied bucket. Empty
// buckets remain empty, so no metric is invented during an idle period.
func (a *archive) add(now time.Time, s sample) {
	bucket := now.Unix() / int64(archiveStep/time.Second)
	if bucket == a.bucket && a.count > 0 {
		a.nodes[(a.next+len(a.nodes)-1)%len(a.nodes)] = s
		return
	}
	a.bucket = bucket
	a.push(s)
}

func (r *ring) reset() {
	clear(r.nodes)
	r.next, r.count = 0, 0
}

func sampleTime(s sample) time.Time {
	at, _ := s["at"].(string)
	t, _ := time.Parse(time.RFC3339Nano, at)
	return t
}

func queryHistory(q url.Values) (seconds, limit int, err error) {
	check := func(name string, maximum int) (int, error) {
		raw, ok := q[name]
		if !ok {
			return 0, nil
		}
		if len(raw) == 1 {
			if n, e := strconv.Atoi(raw[0]); e == nil && n >= 1 && n <= maximum {
				return n, nil
			}
		}
		return 0, fmt.Errorf("%s must be an integer from 1 to %d", name, maximum)
	}
	if seconds, err = check("seconds", 3600); err != nil {
		return
	}
	if limit, err = check("limit", 600); err != nil {
		return
	}
	if seconds > 0 && limit == 0 {
		limit = 240
	}
	return
}

func selectHistory(recent []sample, older []sample, now time.Time, seconds, limit int) []sample {
	// The unparameterized API continues to return native samples up to the
	// caller's configured history bound. Archive records are opt-in.
	if seconds == 0 && (limit == 0 || len(recent) <= limit) {
		return recent
	}
	merged := make([]sample, 0, len(recent)+len(older))
	start := now.Add(-time.Duration(seconds) * time.Second)
	var boundary time.Time
	if len(recent) > 0 {
		boundary = sampleTime(recent[0])
	}
	if seconds > 0 {
		for _, s := range older {
			t := sampleTime(s)
			if !t.Before(start) && (boundary.IsZero() || t.Before(boundary)) {
				merged = append(merged, s)
			}
		}
	}
	for _, s := range recent {
		if seconds == 0 || !sampleTime(s).Before(start) {
			merged = append(merged, s)
		}
	}
	if limit == 0 || len(merged) <= limit {
		return merged
	}
	if limit == 1 {
		return merged[len(merged)-1:]
	}

	// Keep both endpoints and choose evenly spaced indices. Points retain their
	// original timestamps and readings, rather than replacing peaks with means.
	down := make([]sample, limit)
	for i := range down {
		down[i] = merged[i*(len(merged)-1)/(limit-1)]
	}
	return down
}
