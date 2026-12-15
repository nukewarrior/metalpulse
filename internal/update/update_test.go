package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"debug/macho"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestVersionOrder(t *testing.T) {
	versions := []string{"v0.0.1", "v0.1.0-dev", "v0.1.0", "v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta", "v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.0.999999999999999999999999", "v1.1.0", "v20.0.0"}
	for i, v := range versions {
		if parsedTag(v) == nil || compare(v, v) != 0 {
			t.Fatal(v)
		}
		for _, w := range versions[:i] {
			if compare(w, v) >= 0 || compare(v, w) <= 0 {
				t.Fatalf("%s < %s", w, v)
			}
		}
	}
	for _, s := range []string{"v0.0.1+foo", "../v1.0.0", "v01.0.0", "v1.0.0-rc.01", "v1.0.0-", "v1.0", "v1.0.0\n"} {
		if parsedTag(s) != nil {
			t.Fatal(s)
		}
	}
}
func TestReleaseSelection(t *testing.T) {
	r := []release{{Tag: "v2.0.0", Draft: true}, {Tag: "v1.5.0", Prerelease: true}, {Tag: "v1.6.0-beta.1"}, {Tag: "v1.0.9"}, {Tag: "v1.0.10"}, {Tag: "v999.0.0/evil"}}
	for channel, want := range map[string]string{"stable": "v1.0.10", "preview": "v1.6.0-beta.1"} {
		got, e := latest(r, channel)
		if e != nil || got.Tag != want {
			t.Fatal(got, e)
		}
	}
	if _, e := latest(nil, "stable"); e == nil {
		t.Fatal("empty release list")
	}
}
func TestSource(t *testing.T) {
	for _, s := range []string{"user/repo", "https://github.com/User/Repo/"} {
		if n, e := repository(s); n != "user/repo" || e != nil {
			t.Fatal(n, e)
		}
	}
	for _, s := range []string{"https://127.0.0.1/a/b", "http://github.com/a/b", "https://github.com@evil.com/foo/bar", "abc", "a/../b", "a/bar?", "owner/repo/file", "https://github.com/foo/%2f"} {
		if _, e := repository(s); e == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"http://github.com", "https://badgithub.com", "https://github.com.evil.net", "https://169.254.169.254", "https://github.com:9876", "https://user@github.com"} {
		u, _ := url.Parse(s)
		if redirect(&http.Request{URL: u}, nil) == nil {
			t.Fatal(s)
		}
	}
}
func TestSettings(t *testing.T) {
	cfg := Config{Version: "v0.1.0", ConfigPath: filepath.Join(t.TempDir(), "config", "update.json"), Source: "foo/repo"}
	mgr := New(cfg)
	settings := Settings{Source: "bar/test", Channel: "preview", AutoCheck: true, AutoDownload: true}
	if e := mgr.Configure(settings); e != nil {
		t.Fatal(e)
	}
	if New(cfg).Status().Settings != settings {
		t.Fatal("not persisted")
	}
	cfg.DisableAutoCheck = true
	cfg.SourceOverride = "cmd/override"
	if s := New(cfg).Status(); s.AutoCheck || s.Source != "cmd/override" {
		t.Fatal(s)
	}
	if e := os.WriteFile(cfg.ConfigPath, []byte("malformed"), 0600); e != nil {
		t.Fatal(e)
	}
	if New(cfg).Status().State != "error" {
		t.Fatal("invalid settings should disable automatic checks")
	}
}

type fakeTransport func(r *http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixture(t *testing.T) (Config, []byte, []byte) {
	t.Helper()
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	c := Config{Version: "v1.0.0", PublicKey: base64.StdEncoding.EncodeToString(pub), Executable: filepath.Join(t.TempDir(), "metalpulse"), Source: "example/metalpulse"}
	if e = os.Chmod(filepath.Dir(c.Executable), 0700); e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	if e = binary.Write(&b, binary.LittleEndian, macho.FileHeader{Magic: macho.Magic64, Cpu: macho.CpuArm64, Type: macho.TypeExec}); e != nil {
		t.Fatal(e)
	}
	b.Write(make([]byte, 8))
	if e = os.WriteFile(c.Executable, b.Bytes(), 0755); e != nil {
		t.Fatal(e)
	}
	doc, e := SignManifest(c.Executable, c.Source, "v1.0.1", c.PublicKey, base64.StdEncoding.EncodeToString(priv.Seed()))
	if e != nil {
		t.Fatal(e)
	}
	return c, doc, b.Bytes()
}
func TestSignedManifest(t *testing.T) {
	c, b, _ := fixture(t)
	var doc manifest
	if e := json.Unmarshal(b, &doc); e != nil {
		t.Fatal(e)
	}
	if e := doc.verify(c.PublicKey, c.Source, "v1.0.1"); e != nil {
		t.Fatal(e)
	}
	if doc.verify(c.PublicKey, "wrong/repo", "v1.0.1") == nil || doc.verify(c.PublicKey, c.Source, "v1.0.2") == nil || doc.verify("", c.Source, "v1.0.1") == nil {
		t.Fatal("untrusted metadata accepted")
	}
	doc.Payload.Size++
	if doc.verify(c.PublicKey, c.Source, "v1.0.1") == nil {
		t.Fatal("modified metadata accepted")
	}
}
func TestUpdateDownload(t *testing.T) {
	for _, what := range []string{"success", "tamper", "oversize", "wrong-key", "offline", "unsigned", "no-auto"} {
		t.Run(what, func(t *testing.T) {
			c, b, data := fixture(t)
			if what == "tamper" {
				data[30]++
			}
			if what == "oversize" {
				data = append(data, 'x')
			}
			if what == "wrong-key" {
				c.PublicKey = base64.StdEncoding.EncodeToString(make([]byte, 32))
			}
			if what == "unsigned" {
				b = []byte("{}")
			}
			c.AutoDownload = what != "no-auto"
			m := New(c)
			m.status.VerifiedUpdates = true // platform-independent verifier test, never executes the fixture
			calls := 0
			m.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				var body []byte
				if what == "offline" {
					return nil, errors.New("disconnected")
				}
				switch r.URL.String() {
				case "https://api.github.com/repos/example/metalpulse/releases?per_page=100":
					body = []byte(`[{"tag_name":"v1.0.1","body":"Notes"}]`)
				case "https://github.com/example/metalpulse/releases/download/v1.0.1/" + ManifestName:
					body = b
				case "https://github.com/example/metalpulse/releases/download/v1.0.1/" + Asset:
					body = data
				default:
					t.Fatal(r.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body))}, nil
			})
			e := m.Check(context.Background())
			if what == "no-auto" {
				if e != nil || m.Status().State != "available" || calls != 1 {
					t.Fatal(e, m.Status())
				}
				return
			}
			if what != "success" {
				if e == nil || m.Status().State != "error" {
					t.Fatal("failed to reject", m.Status())
				}
				return
			}
			if e != nil || m.Status().State != "ready" || m.Status().Notes != "Notes" {
				t.Fatal(e, m.Status())
			}
			if e = m.Check(context.Background()); e != nil || calls != 5 {
				t.Fatal("cache not reused", e, calls)
			}
			var doc manifest
			_ = json.Unmarshal(b, &doc)
			if e = preflight(c.Executable, doc, c.Version, c.PublicKey); e != nil {
				t.Fatal(e)
			}
			if e = preflight(c.Executable, doc, "v1.0.1", c.PublicKey); e == nil {
				t.Fatal("accepted replay")
			}
			if e = os.WriteFile(c.Executable+pendingSuffix, []byte("changed"), 0600); e != nil {
				t.Fatal(e)
			}
			if e = preflight(c.Executable, doc, c.Version, c.PublicKey); e == nil {
				t.Fatal("accepted changed staged file")
			}
		})
	}
}
func TestConcurrentState(t *testing.T) {
	m := New(Config{Version: "v0.1.0", Source: "foo/bar"})
	started, release := make(chan struct{}), make(chan struct{})
	m.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-release
		return nil, errors.New("done")
	})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); _ = m.Check(context.Background()) }()
	<-started
	if m.Status().State != "checking" || m.Check(context.Background()) == nil || m.Configure(m.Status().Settings) == nil || m.Install() == nil {
		t.Fatal("expected busy")
	}
	close(release)
	wg.Wait()
}
func TestReplace(t *testing.T) {
	for _, state := range []string{"success", "startup-failed", "missing"} {
		t.Run(state, func(t *testing.T) {
			exe := filepath.Join(t.TempDir(), "current")
			if e := os.WriteFile(exe, []byte("old"), 0755); e != nil {
				t.Fatal(e)
			}
			if state != "missing" {
				if e := os.WriteFile(exe+pendingSuffix, []byte("new"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			read := func(path string) string {
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				return string(b)
			}
			var attempts []string
			e := replace(exe, func(s string) error {
				attempts = append(attempts, s)
				if s == "updated" {
					if read(exe) != "new" || read(exe+backupSuffix) != "old" {
						t.Fatal("swap")
					}
					if state == "startup-failed" {
						return errors.New("no ack")
					}
				}
				if s == "rolled_back" && read(exe) != "old" {
					t.Fatal("bad rollback")
				}
				return nil
			})
			if state == "success" {
				if e != nil || read(exe) != "new" || read(exe+backupSuffix) != "old" {
					t.Fatal(e)
				}
				return
			}
			if e == nil || read(exe) != "old" || !strings.HasSuffix(strings.Join(attempts, ","), "rolled_back") {
				t.Fatal("no rollback", e, attempts)
			}
		})
	}
}
func TestHealthChild(t *testing.T) {
	if os.Getenv(healthEnv) == "" {
		return
	}
	switch os.Getenv(resultEnv) {
	case "success":
		if e := MarkHealthy(); e != nil {
			t.Fatal(e)
		}
	case "fail":
		os.Exit(2)
	case "timeout":
		time.Sleep(5 * time.Second)
	}
	os.Exit(0)
}
func TestHealthPipe(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"success", "fail", "timeout"} {
		wait := 4 * time.Second
		if s == "timeout" {
			wait = 100 * time.Millisecond
		}
		e = startHealthy(exe, []string{"-test.run=^TestHealthChild$"}, s, wait)
		if (e == nil) != (s == "success") {
			t.Fatal(s, e)
		}
	}
}
