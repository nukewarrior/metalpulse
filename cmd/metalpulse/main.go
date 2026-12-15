package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"metalpulse/internal/dashboard"
	"metalpulse/internal/service"
	"metalpulse/internal/telemetry"
	"metalpulse/internal/update"
)

var (
	version          = "v0.3.0-dev"
	releaseRepo      = ""
	releasePublicKey = ""
)

type config struct {
	Port             int    `json:"port"`
	LAN              string `json:"lan"`
	PID              int    `json:"pid"`
	Layer            string `json:"layer"`
	FrameLog         string `json:"frame_log"`
	IdleSeconds      int    `json:"idle_seconds"`
	History          int    `json:"history_samples"`
	Demo             bool   `json:"demo"`
	TLSCert          string `json:"tls_cert"`
	TLSKey           string `json:"tls_key"`
	UpdateSource     string `json:"update_source"`
	DisableAutoCheck bool   `json:"disable_auto_check"`
}

func defaults() config { return config{Port: 8765, IdleSeconds: 15, History: 300} }
func loadConfig(c *config, path string, required bool) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) && !required {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil {
		return err
	}
	if len(data) > 65536 {
		return errors.New("configuration exceeds 64 KiB")
	}
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	if err = d.Decode(c); err != nil {
		return err
	}
	if err = d.Decode(new(any)); err != io.EOF {
		return errors.New("expected a single configuration object")
	}
	return nil
}
func candidates() []struct {
	ip     netip.Addr
	subnet netip.Prefix
	name   string
} {
	var out []struct {
		ip     netip.Addr
		subnet netip.Prefix
		name   string
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 ||
			strings.HasPrefix(i.Name, "utun") || strings.HasPrefix(i.Name, "tun") ||
			strings.HasPrefix(i.Name, "tap") || strings.HasPrefix(i.Name, "awdl") ||
			strings.HasPrefix(i.Name, "llw") || strings.HasPrefix(i.Name, "tailscale") {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			p, err := netip.ParsePrefix(a.String())
			if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() {
				continue
			}
			if p.Bits() < 8 || p.Bits() > 30 {
				continue
			}
			item := struct {
				ip     netip.Addr
				subnet netip.Prefix
				name   string
			}{p.Addr(), p.Masked(), i.Name}
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ip.Less(out[j].ip) })
	return out
}
func bindLAN(choice string) (netip.Addr, netip.Prefix, error) {
	if choice == "" {
		return netip.Addr{}, netip.Prefix{}, nil
	}
	ips := candidates()
	if choice == "auto" && len(ips) == 1 {
		return ips[0].ip, ips[0].subnet, nil
	}
	for _, ip := range ips {
		if ip.ip.String() == choice {
			return ip.ip, ip.subnet, nil
		}
	}
	names := make([]string, 0, len(ips))
	for _, ip := range ips {
		names = append(names, ip.ip.String()+" ("+ip.name+")")
	}
	return netip.Addr{}, netip.Prefix{}, fmt.Errorf("choose an exact private LAN address with --lan; available: %s", strings.Join(names, ", "))
}
func main() {
	if update.IsWorker() {
		os.Exit(update.Worker(version, releasePublicKey))
	}
	if telemetry.SensorWorker() {
		return
	}
	if err := run(os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println("MetalPulse", version, runtime.GOOS, runtime.GOARCH)
		return nil
	}
	if len(args) == 1 && args[0] == "licenses" {
		return printNotices()
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("locate config directory: %w", err)
	}
	base = filepath.Join(base, "MetalPulse")
	defaultPath := filepath.Join(base, "config.json")
	path := defaultPath
	setConfig := false
	for i, a := range args {
		if a == "--" {
			break
		}
		if a == "--config" || a == "-config" {
			if i+1 >= len(args) {
				return errors.New("--config requires a path")
			}
			path = args[i+1]
			setConfig = true
		}
		if strings.HasPrefix(a, "--config=") || strings.HasPrefix(a, "-config=") {
			_, path, _ = strings.Cut(a, "=")
			setConfig = true
		}
	}
	c := defaults()
	if path != "" {
		if err = loadConfig(&c, path, setConfig); err != nil {
			return fmt.Errorf("load configuration: %w", err)
		}
	}
	flags := flag.NewFlagSet("metalpulse", flag.ContinueOnError)
	flags.StringVar(&path, "config", path, "JSON config path; empty disables config file")
	flags.IntVar(&c.Port, "port", c.Port, "HTTP port")
	flags.StringVar(&c.LAN, "lan", c.LAN, "explicit private LAN IP, or auto if only one candidate")
	flags.IntVar(&c.PID, "pid", c.PID, "choose a renderer PID instead of auto-detection")
	flags.StringVar(&c.Layer, "layer", c.Layer, "require this Metal layer ID")
	flags.StringVar(&c.FrameLog, "frame-log", c.FrameLog, "opt-in Apple HUD per-frame log path or auto (requires --pid)")
	flags.IntVar(&c.IdleSeconds, "idle-seconds", c.IdleSeconds, "stop sampling after this many seconds with no viewers")
	flags.IntVar(&c.History, "history-samples", c.History, "maximum in-memory samples per stream")
	flags.BoolVar(&c.Demo, "demo", c.Demo, "run with visibly labeled simulated telemetry")
	flags.StringVar(&c.TLSCert, "tls-cert", c.TLSCert, "PEM TLS certificate for dashboard")
	flags.StringVar(&c.TLSKey, "tls-key", c.TLSKey, "PEM TLS private key for dashboard")
	flags.StringVar(&c.UpdateSource, "update-source", c.UpdateSource, "GitHub owner/repo (same trusted release key)")
	flags.BoolVar(&c.DisableAutoCheck, "no-update-check", c.DisableAutoCheck, "disable asynchronous GitHub update checks")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unknown argument %q", flags.Arg(0))
	}
	if c.Port < 1 || c.Port > 65535 || c.PID < 0 || c.IdleSeconds < 2 || c.IdleSeconds > 3600 || c.History < 1 || c.History > 3600 {
		return errors.New("invalid port, PID, idle seconds, or history sample count")
	}
	if (c.TLSKey == "") != (c.TLSCert == "") {
		return errors.New("TLS requires both certificate and key")
	}
	if c.FrameLog != "" && c.PID == 0 {
		return errors.New("--frame-log requires --pid")
	}
	if !c.Demo && (runtime.GOOS != "darwin" || runtime.GOARCH != "arm64") {
		return errors.New("live telemetry requires Apple Silicon macOS; use --demo to preview")
	}
	ip, subnet, err := bindLAN(c.LAN)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	sourceOverride := c.UpdateSource
	if c.UpdateSource == "" {
		c.UpdateSource = releaseRepo
	}
	up := update.New(update.Config{Version: version, Source: c.UpdateSource, SourceOverride: sourceOverride, PublicKey: releasePublicKey,
		Channel: "stable", Executable: exe, ConfigPath: filepath.Join(base, "update.json"), DisableAutoCheck: c.DisableAutoCheck, AutoDownload: false})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	installSignal := make(chan struct{}, 1)
	var installPending atomic.Bool
	hooks := service.UpdateHooks{
		Status: func() any { return up.Status() },
		Check: func(w http.ResponseWriter, r *http.Request) {
			if err := service.Decode(w, r, &struct{}{}); err != nil {
				service.Fail(w, 400, "invalid JSON")
				return
			}
			if err := up.Check(r.Context()); err != nil {
				service.Fail(w, 502, err.Error())
				return
			}
			service.JSON(w, 200, up.Status())
		},
		Install: func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Confirm bool `json:"confirm"`
			}
			if err := service.Decode(w, r, &req); err != nil || !req.Confirm {
				service.Fail(w, 400, "explicit update confirmation required")
				return
			}
			if !installPending.CompareAndSwap(false, true) {
				service.Fail(w, 409, "installation already in progress")
				return
			}
			if err := up.Install(); err != nil {
				installPending.Store(false)
				service.Fail(w, 409, err.Error())
				return
			}
			service.JSON(w, 202, map[string]string{"state": "restarting"})
			_ = http.NewResponseController(w).Flush()
			installSignal <- struct{}{}
		},
		Configure: func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				AutoCheck    bool   `json:"auto_check"`
				AutoDownload bool   `json:"auto_download"`
				Channel      string `json:"channel"`
				Source       string `json:"source"`
			}
			if err := service.Decode(w, r, &in); err != nil {
				service.Fail(w, 400, "invalid JSON")
				return
			}
			if err := up.Configure(update.Settings{AutoCheck: in.AutoCheck, AutoDownload: in.AutoDownload, Channel: in.Channel, Source: in.Source}); err != nil {
				service.Fail(w, 400, err.Error())
				return
			}
			service.JSON(w, 200, up.Status())
		},
	}
	// Load certificates and reserve all listen addresses before announcing health.
	local := net.JoinHostPort("127.0.0.1", strconv.Itoa(c.Port))
	scheme := "http"
	if c.TLSCert != "" {
		scheme = "https"
	}
	listens := []string{local}
	if ip.IsValid() {
		listens = append(listens, net.JoinHostPort(ip.String(), strconv.Itoa(c.Port)))
	}
	var listeners []net.Listener
	for _, a := range listens {
		l, e := net.Listen("tcp4", a)
		if e != nil {
			for _, existing := range listeners {
				existing.Close()
			}
			return fmt.Errorf("bind %s: %w", a, e)
		}
		listeners = append(listeners, l)
	}
	defer func() {
		for _, l := range listeners {
			l.Close()
		}
	}()
	handler := service.New(service.Config{LAN: subnet, Host: ip, Port: c.Port, HTTPS: c.TLSCert != "", Demo: c.Demo, Version: version,
		Idle: time.Duration(c.IdleSeconds) * time.Second, History: c.History, OnPairCode: func(code string, t time.Duration) {
			log.Printf("LAN pairing code: %s (expires in %s)", code, t)
		}, Update: hooks, Dashboard: dashboard.Handler()})
	defer handler.Close()
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16 << 10}
	if err := prepareTLS(srv, c.TLSCert, c.TLSKey); err != nil {
		return err
	}
	errs := make(chan error, len(listeners))
	for _, listener := range listeners {
		go func(l net.Listener) {
			if c.TLSCert == "" {
				errs <- srv.Serve(l)
			} else {
				errs <- srv.ServeTLS(l, "", "")
			}
		}(listener)
	}
	if err := update.MarkHealthy(); err != nil {
		return fmt.Errorf("report update health: %w", err)
	}
	sensorsDone := make(chan struct{})
	go up.Run(ctx)
	go func() {
		defer close(sensorsDone)
		telemetry.Run(ctx, telemetry.Config{PID: c.PID, Layer: c.Layer, Demo: c.Demo, FrameLog: c.FrameLog}, handler.Active, handler.Emit)
	}()
	rekey := make(chan os.Signal, 1)
	signal.Notify(rekey, syscall.SIGUSR1)
	defer signal.Stop(rekey)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-rekey:
				if ip.IsValid() {
					if e := handler.PairCode(); e != nil {
						log.Printf("Could not renew pairing code: %v", e)
					}
				}
			}
		}
	}()
	log.Printf("MetalPulse %s (%s/%s, demo=%t), collectors ready on demand", version, runtime.GOOS, runtime.GOARCH, c.Demo)
	log.Printf("Local: %s://%s/auto", scheme, local)
	if ip.IsValid() {
		log.Printf("LAN: %s://%s/auto (%s, requires pairing)", scheme, listens[1], subnet)
		if scheme == "http" {
			log.Print("Use plain HTTP only on a trusted LAN; pairing does not encrypt traffic.")
		}
	} else {
		for _, p := range candidates() {
			log.Printf("LAN available via --lan %s (%s); not listening there", p.ip, p.name)
		}
	}
	select {
	case <-ctx.Done():
	case <-installSignal:
	case err = <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
	}
	stop()
	handler.Close()
	exit, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if shutdownErr := srv.Shutdown(exit); shutdownErr != nil {
		_ = srv.Close()
		if err == nil {
			err = shutdownErr
		}
	}
	select {
	case <-sensorsDone:
	case <-exit.Done():
	}
	return err
}
