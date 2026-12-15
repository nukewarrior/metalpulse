package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Config struct {
	SourceOverride                                              string // explicit command-line or config source
	Version, Source, PublicKey, Channel, Executable, ConfigPath string
	DisableAutoCheck, AutoDownload                              bool
}
type Settings struct {
	AutoCheck    bool   `json:"auto_check"`
	AutoDownload bool   `json:"auto_download"`
	Source       string `json:"source"`
	Channel      string `json:"channel"`
}
type Status struct {
	Settings
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	Notes           string `json:"notes"`
	State           string `json:"state"`
	Error           string `json:"error"`
	VerifiedUpdates bool   `json:"verified_updates"`
	LastInstall     string `json:"last_install,omitempty"`
}

func (s *Settings) validate() error {
	var err error
	if s.Source, err = repository(s.Source); err != nil {
		return err
	}
	if s.Channel != "stable" && s.Channel != "preview" {
		return errors.New("invalid update channel")
	}
	return nil
}

type Manager struct {
	mu     sync.Mutex
	status Status
	busy   bool
	cfg    Config
	client *http.Client
}

func New(cfg Config) *Manager {
	if cfg.Channel == "" {
		cfg.Channel = "stable"
	}
	if cfg.Executable == "" {
		cfg.Executable, _ = os.Executable()
	}
	if path, e := filepath.EvalSymlinks(cfg.Executable); e == nil {
		cfg.Executable, _ = filepath.Abs(path)
	}
	cfg.Version = strings.TrimSpace(cfg.Version)
	if parsedTag("v"+cfg.Version) != nil {
		cfg.Version = "v" + cfg.Version
	}
	_, keyErr := parseKey(cfg.PublicKey)
	s := Status{Current: cfg.Version, State: "idle", Settings: Settings{AutoCheck: !cfg.DisableAutoCheck, AutoDownload: cfg.AutoDownload, Source: cfg.Source, Channel: cfg.Channel},
		VerifiedUpdates: keyErr == nil && runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"}
	if v := os.Getenv(resultEnv); v == "updated" || v == "rolled_back" {
		s.LastInstall = v
		s.State = v
	}
	var err error
	if cfg.ConfigPath != "" {
		if b, e := os.ReadFile(cfg.ConfigPath); e == nil {
			var saved Settings
			if err = json.Unmarshal(b, &saved); err == nil {
				err = saved.validate()
			}
			if err == nil {
				s.Settings = saved
			}
		} else if !os.IsNotExist(e) {
			err = e
		}
	}
	if cfg.SourceOverride != "" {
		s.Source = cfg.SourceOverride
	}
	if cfg.DisableAutoCheck {
		s.AutoCheck = false
	}
	if err == nil && s.Source == "" {
		s.AutoCheck = false
	} else if err == nil {
		err = s.Settings.validate()
	}
	if err == nil && parsedTag(cfg.Version) == nil {
		err = errors.New("invalid current version")
	}
	if err != nil {
		s.AutoCheck = false
		s.State = "error"
		s.Error = err.Error()
	}
	return &Manager{cfg: cfg, status: s, client: &http.Client{Timeout: 90 * time.Second, CheckRedirect: redirect}}
}
func redirect(req *http.Request, via []*http.Request) error {
	if len(via) > 4 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Port() != "" {
		return errors.New("untrusted update redirect")
	}
	switch strings.ToLower(req.URL.Hostname()) {
	case "github.com", "api.github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return nil
	}
	return errors.New("untrusted update host")
}
func (m *Manager) Status() Status { m.mu.Lock(); defer m.mu.Unlock(); return m.status }
func (m *Manager) Run(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		if m.Status().AutoCheck && ctx.Err() == nil {
			_ = m.Check(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (m *Manager) Configure(s Settings) error {
	if e := s.validate(); e != nil {
		return e
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy {
		return errors.New("update busy")
	}
	if m.cfg.SourceOverride != "" {
		repo, e := repository(m.cfg.SourceOverride)
		if e != nil || repo != s.Source {
			return errors.New("update source pinned by launch options")
		}
	}
	if m.cfg.DisableAutoCheck && s.AutoCheck {
		return errors.New("automatic updates disabled by launch options")
	}
	if m.cfg.ConfigPath != "" {
		if e := os.MkdirAll(filepath.Dir(m.cfg.ConfigPath), 0700); e != nil {
			return e
		}
		b, e := json.MarshalIndent(s, "", "  ")
		if e != nil {
			return e
		}
		if e = atomicFile(m.cfg.ConfigPath, strings.NewReader(string(b)+"\n")); e != nil {
			return e
		}
	}
	m.status.Settings = s
	m.status.Latest = ""
	m.status.Notes = ""
	m.status.State = "idle"
	m.status.Error = ""
	return nil
}
func atomicFile(path string, r io.Reader) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".metalpulse-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = io.Copy(f, r)
	if e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (m *Manager) start(state string) (Status, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy {
		return Status{}, errors.New("update busy")
	}
	if state == "downloading" && (!m.status.VerifiedUpdates || (m.status.State != "available" && m.status.State != "ready")) {
		return Status{}, errors.New("check for a newer version with a trusted macOS build first")
	}
	m.busy = true
	m.status.State = state
	m.status.Error = ""
	return m.status, nil
}
func (m *Manager) finish(state string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.busy = state == "installing" && err == nil
	if err != nil {
		m.status.State = "error"
		m.status.Error = err.Error()
		return
	}
	m.status.State = state
}

type release struct {
	Tag        string `json:"tag_name"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func latest(releases []release, channel string) (release, error) {
	var best release
	for _, r := range releases {
		t := parsedTag(r.Tag)
		if t == nil || r.Draft || (channel == "stable" && (r.Prerelease || t[4] != "")) {
			continue
		}
		if best.Tag == "" || compare(r.Tag, best.Tag) > 0 {
			best = r
		}
	}
	if best.Tag == "" {
		return best, errors.New("no eligible published release")
	}
	return best, nil
}

// Never use arbitrary URLs from release metadata, and never return signed CDN links in errors.
func (m *Manager) get(ctx context.Context, raw string) (io.ReadCloser, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if e != nil {
		return nil, errors.New("invalid release URL")
	}
	req.Header.Set("User-Agent", "MetalPulse/"+m.cfg.Version)
	resp, e := m.client.Do(req)
	if e != nil {
		return nil, errors.New("GitHub request failed; check network or retry later")
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}
func (m *Manager) readJSON(ctx context.Context, raw string, max int64, v any) error {
	r, e := m.get(ctx, raw)
	if e != nil {
		return e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, max+1))
	if e != nil || int64(len(b)) > max {
		return errors.New("invalid release response size")
	}
	if json.Unmarshal(b, v) != nil {
		return errors.New("malformed release metadata")
	}
	return nil
}
func (m *Manager) Check(ctx context.Context) (err error) {
	s, err := m.start("checking")
	if err != nil {
		return err
	}
	state := "current"
	defer func() { m.finish(state, err) }()
	if err = s.Settings.validate(); err != nil {
		return err
	}
	if parsedTag(s.Current) == nil {
		return errors.New("invalid current version")
	}
	var releases []release
	if err = m.readJSON(ctx, "https://api.github.com/repos/"+s.Source+"/releases?per_page=100", 8<<20, &releases); err != nil {
		return err
	}
	r, err := latest(releases, s.Channel)
	if err != nil {
		return err
	}
	s.Latest = r.Tag
	m.mu.Lock()
	m.status.Latest = s.Latest
	m.status.Notes = r.Body
	m.mu.Unlock()
	if compare(s.Latest, s.Current) > 0 {
		state = "available"
		if s.AutoDownload && s.VerifiedUpdates {
			m.mu.Lock()
			m.status.State = "downloading"
			m.mu.Unlock()
			_, err = m.download(ctx, s)
			state = "ready"
		}
	}
	return err
}
func (m *Manager) download(ctx context.Context, s Status) (manifest, error) {
	var doc manifest
	if e := s.Settings.validate(); e != nil {
		return doc, e
	}
	if compare(s.Latest, s.Current) <= 0 {
		return doc, errors.New("not a version upgrade")
	}
	base := "https://github.com/" + s.Source + "/releases/download/" + s.Latest + "/"
	if e := m.readJSON(ctx, base+ManifestName, 16384, &doc); e != nil {
		return doc, e
	}
	if e := doc.verify(m.cfg.PublicKey, s.Source, s.Latest); e != nil {
		return doc, e
	}
	path := m.cfg.Executable + pendingSuffix
	// Cache contains no secrets but must still be reauthenticated at install time.
	if fi, e := os.Lstat(path); e == nil && fi.Mode().IsRegular() && doc.verifyFile(path) == nil {
		return doc, nil
	}
	body, e := m.get(ctx, base+Asset)
	if e != nil {
		return doc, e
	}
	defer body.Close()
	if e = atomicFile(path, io.LimitReader(body, doc.Payload.Size+1)); e != nil {
		return doc, e
	}
	if e = doc.verifyFile(path); e != nil {
		_ = os.Remove(path)
		return doc, e
	}
	return doc, nil
}

// Install may take two network requests. Only a successful return authorizes
// closing HTTP listeners and exiting; the worker waits for this process to exit.
func (m *Manager) Install() (err error) {
	s, err := m.start("downloading")
	if err != nil {
		return err
	}
	defer func() { m.finish("installing", err) }()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	doc, err := m.download(ctx, s)
	if err != nil {
		return err
	}
	return m.launch(doc)
}
