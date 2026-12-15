// Package telemetry supervises local read-only sensors. Callers receive snapshots,
// not patches: an absent key always means unavailable in this measurement.
package telemetry

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"time"
)

type Config struct {
	PID      int
	Layer    string
	Demo     bool
	FrameLog string // PID-filtered Apple HUD log, or "auto" for macOS unified logging
}

type fields = map[string]any
type sink func(string, fields)

func Run(ctx context.Context, cfg Config, active func() bool, emit func(string, map[string]any)) {
	if active == nil {
		active = func() bool { return true }
	}
	// Serialize callbacks even when game and hardware ticks coincide.
	var mu sync.Mutex
	publish := func(k string, f fields) { mu.Lock(); defer mu.Unlock(); emit(k, f) }
	var stop context.CancelFunc
	var group sync.WaitGroup
	halt := func() {
		if stop != nil {
			stop()
			group.Wait()
			stop = nil
		}
	}
	defer halt()
	clock := time.NewTicker(time.Second)
	defer clock.Stop()
	for ctx.Err() == nil {
		if !active() {
			if stop != nil {
				halt()
				publish("game", fields{"active": false, "state": "paused"})
				publish("system", fields{"state": "paused"})
			}
		} else if stop == nil {
			session, cancel := context.WithCancel(ctx)
			stop = cancel
			group.Add(1)
			go func() { defer group.Done(); collect(session, cfg, publish) }()
		}
		select {
		case <-ctx.Done():
			return
		case <-clock.C:
		}
	}
}

func collect(ctx context.Context, cfg Config, emit sink) {
	if cfg.Demo {
		demo(ctx, emit)
		return
	}
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		emit("game", fields{"state": "unsupported", "detail": "Metal capture requires an Apple Silicon Mac", "active": false})
		emit("system", fields{"state": "unsupported", "detail": "Apple Silicon required"})
		return
	}
	var group sync.WaitGroup
	group.Add(2)
	go func() { defer group.Done(); runSystem(ctx, emit) }()
	go func() { defer group.Done(); runGame(ctx, cfg, emit) }()
	group.Wait()
}

func demo(ctx context.Context, emit sink) {
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	var avg average
	for i := 0; ctx.Err() == nil; i++ {
		x := float64(i)
		fps := 76 + 7*math.Sin(x/4) + 1.7*math.Cos(x*1.4)
		trace := make([]float64, 160)
		for j := range trace {
			trace[j] = 1000/fps + 0.8*math.Cos(float64(j)/4)
			if j%97 == 0 {
				trace[j] += 6
			}
		}
		if i%60 >= 50 {
			emit("game", fields{"state": "demo", "active": false, "detail": "Simulated standby"})
			avg = nil
		} else {
			frame, gpu, cpu := 1000/fps, 9+math.Cos(x/3), 4+math.Sin(x/5)
			count := int(math.Round(fps))
			emit("game", fields{
				"state": "demo", "detail": "Synthetic data", "active": true,
				"pid": 100, "name": "MetalPulse Demo", "backend": "Metal", "layer": "demo",
				"width": 1920, "height": 1080, "fps": round(fps), "avg_fps": avg.add(fps, 1),
				"low1_fps": low1(trace), "gpu_ms": round(gpu), "cpu_ms": round(cpu),
				"frame_histogram": frameHistogram(trace), "frame_number": i*len(trace) + len(trace) - 1,
				"frame_ms": round(frame), "runtime_seconds": i % 60,
				"hud": fields{
					"active_seconds": 1, "presented_frames": count,
					"interval_count": count - 1, "interval_min_ms": round(frame - .8), "interval_max_ms": round(frame + 6.8), "interval_stddev_ms": .86,
					"gpu_total_ms": round(gpu * float64(count)), "gpu_count": count, "gpu_min_ms": round(gpu - .7), "gpu_max_ms": round(gpu + 1.2),
					"cpu_count": count, "cpu_min_ms": round(cpu - .5), "cpu_max_ms": round(cpu + .8),
				},
			})
		}
		const gib = 1 << 30
		used := int64((13 + math.Sin(x/9)) * gib)
		cores := make([]float64, 8)
		for k := range cores {
			cores[k] = round(48 + 12*math.Sin(x/4) + 22*math.Cos(x/3+float64(k)*math.Pi/4))
		}
		emit("system", fields{
			"state": "demo", "detail": "Synthetic data", "cpu_pct": round(48 + 12*math.Sin(x/4)), "cpu_cores_pct": cores,
			"gpu_pct": round(81 + 10*math.Cos(x/7)), "cpu_temp_c": round(67 + math.Sin(x/5)*4), "gpu_temp_c": round(63 + math.Cos(x/6)*3),
			"cpu_w": round(12 + math.Sin(x)), "gpu_w": round(19 + math.Cos(x)), "cpu_mhz": round(3150 + 50*math.Cos(x)), "gpu_mhz": round(1340 + 40*math.Sin(x)),
			"memory_used_bytes": used, "memory_total_bytes": 24 * gib, "memory_available_bytes": 24*gib - used,
			"memory_anonymous_bytes": used - 4*gib, "memory_wired_bytes": 3 * gib, "memory_compressed_bytes": gib,
			"swap_used_bytes": gib / 8, "swap_total_bytes": gib, "uptime_seconds": 3600 + i,
			"fan_rpm": round(2000 + 300*math.Sin(x/8)), "system_w": round(44 + 3*math.Cos(x/8)),
			"network_rx_bps": int64(4e6 + 2e6*math.Sin(x/2)), "network_tx_bps": int64(8e5 + 5e5*math.Cos(x/4)),
			"disk_total_bytes": 500 * gib, "disk_free_bytes": 119 * gib,
			"disk_read_bps": int64(24e6 + 22e6*math.Cos(x/1.5)), "disk_write_bps": int64(8e6 + 6e6*math.Sin(x/4)),
		})
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}

func round(f float64) float64 { return math.Round(f*100) / 100 }

const workerArg = "__mp_sensors"

// SensorWorker runs only when explicitly invoked with the private worker flag.
// A separate process contains OS-specific ABI changes, including native faults.
func SensorWorker() bool {
	if len(os.Args) != 2 || os.Args[1] != workerArg {
		return false
	}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		sensorLoop(os.Stdout)
	}
	return true
}

func runSystem(ctx context.Context, emit sink) {
	exe, err := os.Executable()
	if err != nil {
		emit("system", fields{"state": "error", "detail": "Cannot locate sensor worker"})
		return
	}
	degraded := false
	supervise(ctx, func(session context.Context) error {
		received := time.NewTimer(12 * time.Second)
		defer received.Stop()
		cctx, cancel := context.WithCancel(session)
		defer cancel()
		go func() {
			select {
			case <-received.C:
				cancel()
			case <-cctx.Done():
			}
		}()
		// CommandContext watches the worker context including the heartbeat timeout.
		cmd := exec.CommandContext(cctx, exe, workerArg)
		if degraded {
			cmd.Env = append(os.Environ(), "METALPULSE_BASIC_SENSORS=1")
		}
		err := readProcess(cmd, func(r io.Reader) error {
			s := bufio.NewScanner(r)
			for s.Scan() {
				var f fields
				if err := json.Unmarshal(s.Bytes(), &f); err != nil || f == nil {
					return errors.New("invalid sensor sample")
				}
				received.Reset(12 * time.Second)
				emit("system", f)
			}
			return s.Err()
		})
		if session.Err() == nil {
			degraded = true
		}
		return err
	}, func(error) {
		emit("system", fields{"state": "error", "detail": "Sensor worker stopped; retrying with basic sensors"})
	})
}

// readProcess always reaps its own command, even on a parser error.
func readProcess(cmd *exec.Cmd, consume func(io.Reader) error) error {
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		out.Close()
		return err
	}
	err = consume(out)
	out.Close()
	if err != nil {
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	if err != nil {
		return err
	}
	return waitErr
}

func supervise(ctx context.Context, run func(context.Context) error, failed func(error)) {
	delay := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := run(ctx)
		if ctx.Err() != nil {
			return
		}
		failed(err)
		if time.Since(start) > 20*time.Second {
			delay = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(30*time.Second, delay*2)
	}
}

const listenerStopped = "Metal listener exited; check permissions and tool version"

func runGame(ctx context.Context, cfg Config, emit sink) {
	rows := make(chan layer, 64)
	frames := make(chan frameBatch, 4)
	errorsOut := make(chan string, 2)
	var group sync.WaitGroup
	start := func(run func(context.Context) error, reason string) {
		group.Add(1)
		go func() {
			defer group.Done()
			supervise(ctx, run, func(err error) {
				msg := reason
				if errors.Is(err, os.ErrNotExist) && reason == listenerStopped {
					msg = "metalperftrace not installed; check macOS and developer tools"
				}
				select {
				case errorsOut <- msg:
				case <-ctx.Done():
				}
			})
		}()
	}
	start(func(ctx context.Context) error {
		args := []string{"listen", "--json", "--interval", "1"}
		if cfg.PID > 0 {
			args = append(args, "--pid", strconv.Itoa(cfg.PID))
		}
		cmd := exec.CommandContext(ctx, "/usr/bin/metalperftrace", args...)
		cmd.Env = append(os.Environ(), "NSUnbufferedIO=YES")
		return readProcess(cmd, func(r io.Reader) error {
			return scanJSON(r, func(obj []byte) error {
				for _, row := range parseTrace(obj, cfg) {
					select {
					case rows <- row:
					case <-ctx.Done():
						return ctx.Err()
					}
				}
				return nil
			})
		})
	}, listenerStopped)
	if cfg.PID > 0 && cfg.FrameLog != "" {
		start(func(ctx context.Context) error {
			cmd := exec.CommandContext(ctx, "/usr/bin/tail", "-n", "0", "-F", "--", cfg.FrameLog)
			if cfg.FrameLog == "auto" {
				cmd = exec.CommandContext(ctx, "/usr/bin/log", "stream", "--style", "compact", "--level", "debug", "--predicate", fmt.Sprintf("processIdentifier == %d AND eventMessage CONTAINS 'metal-HUD:'", cfg.PID))
			} else if fi, err := os.Stat(cfg.FrameLog); err != nil || !fi.Mode().IsRegular() {
				return errors.New("not a regular log")
			}
			return readProcess(cmd, func(r io.Reader) error {
				s := bufio.NewScanner(r)
				for s.Scan() {
					if b, ok := parseHUD(s.Text()); ok {
						select {
						case frames <- b:
						case <-ctx.Done():
							return ctx.Err()
						}
					}
				}
				return s.Err()
			})
		}, "HUD log unavailable; check path or unified log access")
	}
	defer group.Wait()
	clock := time.NewTicker(time.Second)
	defer clock.Stop()
	var tracker selector
	var window frameWindow
	var lastID string
	var problem string
	for {
		select {
		case <-ctx.Done():
			return
		case reason := <-errorsOut:
			problem = reason
		case b := <-frames:
			window.add(b, time.Now())
		case row := <-rows:
			tracker.put(row, time.Now(), cfg)
		case now := <-clock.C:
			status, id := tracker.result(ctx, now, cfg)
			if id != "" && lastID != "" && lastID != id {
				window = frameWindow{}
			}
			if id != "" {
				lastID = id
				problem = ""
			}
			if id != "" && cfg.FrameLog != "" {
				intervals := window.fresh(now)
				if len(intervals) > 0 {
					status["frame_histogram"] = frameHistogram(intervals)
					last := window.batches[len(window.batches)-1]
					// Keep the numeric frame index exact in JavaScript clients.
					if number := last.start + uint64(len(last.ms)-1); number < 1<<53 {
						status["frame_number"] = number
					}
				}
				if n := low1(intervals); n > 0 {
					status["low1_fps"] = n
					status["low1_source"] = "HUD"
				} else {
					status["low1_state"] = "waiting for fresh per-frame HUD data"
				}
			}
			if id == "" && problem != "" {
				status["state"] = "unavailable"
				status["detail"] = problem
			}
			emit("game", status)
		}
	}
}

// Accept NDJSON or several pretty-printed objects, ignoring non-JSON preambles.
// Scanner bounds the storage retained for a partially emitted object.
func scanJSON(r io.Reader, fn func([]byte) error) error {
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 8192), 2<<20)
	var pos, depth int
	var str, esc bool
	scan.Split(func(data []byte, eof bool) (int, []byte, error) {
		if depth == 0 {
			n := bytes.IndexByte(data, '{')
			if n < 0 {
				return len(data), nil, nil
			}
			if n > 0 {
				return n, nil, nil
			}
		}
		for ; pos < len(data); pos++ {
			c := data[pos]
			if str {
				if esc {
					esc = false
				} else if c == '\\' {
					esc = true
				} else if c == '"' {
					str = false
				}
				continue
			}
			switch c {
			case '"':
				str = true
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					n := pos + 1
					pos = 0
					return n, data[:n], nil
				}
			}
		}
		if eof && depth > 0 {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	})
	for scan.Scan() {
		if err := fn(scan.Bytes()); err != nil {
			return err
		}
	}
	return scan.Err()
}
