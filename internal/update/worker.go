package update

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	pendingSuffix = ".metalpulse-pending"
	backupSuffix  = ".metalpulse-backup"
	workerFlag    = "--metalpulse-update-worker"
	resultEnv     = "METALPULSE_UPDATE_RESULT"
	healthEnv     = "METALPULSE_UPDATE_HEALTH"
)

func IsWorker() bool { return len(os.Args) >= 4 && os.Args[1] == workerFlag }

// The worker runs from the original executable, with the same working directory,
// argv and stdio. No system service, installer or root access is required.
func (m *Manager) launch(doc manifest) error {
	if os.Geteuid() == 0 {
		return errors.New("refusing a privileged self-update")
	}
	b, e := json.Marshal(doc)
	if e != nil {
		return e
	}
	exe := m.cfg.Executable
	if e = preflight(exe, doc, m.cfg.Version, m.cfg.PublicKey); e != nil {
		return e
	}
	args := append([]string{workerFlag, strconv.Itoa(os.Getpid()), string(b)}, os.Args[1:]...)
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	if e = cmd.Start(); e != nil {
		return e
	}
	_ = cmd.Process.Release()
	return nil
}
func preflight(exe string, doc manifest, version, key string) error {
	if compare(doc.Payload.Version, version) <= 0 {
		return errors.New("refusing a downgrade")
	}
	source, e := repository(doc.Payload.Repository)
	if e != nil {
		return e
	}
	if e = doc.verify(key, source, doc.Payload.Version); e != nil {
		return e
	}
	for _, name := range []string{exe, exe + pendingSuffix} {
		info, e := os.Lstat(name)
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 {
			return errors.New("updater requires private, regular files")
		}
	}
	parent, e := os.Stat(filepath.Dir(exe))
	if e != nil {
		return e
	}
	if parent.Mode().Perm()&0022 != 0 {
		return errors.New("refusing installation in group/world-writable directory; use a private folder")
	}
	return doc.verifyFile(exe + pendingSuffix)
}

// Worker is dispatched before normal flag parsing. The original build verifies
// its candidate again after the old server releases its listeners.
func Worker(version, key string) int {
	if !IsWorker() || os.Geteuid() == 0 {
		return 2
	}
	parent, e := strconv.Atoi(os.Args[2])
	if e != nil || parent <= 1 || (os.Getppid() != parent && os.Getppid() != 1) {
		return 2
	}
	var doc manifest
	if json.Unmarshal([]byte(os.Args[3]), &doc) != nil {
		return 2
	}
	exe, e := os.Executable()
	if e != nil {
		log.Print(e)
		return 1
	}
	exe, e = filepath.EvalSymlinks(exe)
	if e != nil {
		log.Print(e)
		return 1
	}
	deadline := time.Now().Add(15 * time.Second)
	for os.Getppid() == parent {
		if time.Now().After(deadline) {
			log.Print("MetalPulse: parent did not exit; update aborted")
			return 1
		}
		time.Sleep(50 * time.Millisecond)
	}
	args := os.Args[4:]
	run := func(result string) error { return startHealthy(exe, args, result, 20*time.Second) }
	fail := func(err error) int {
		log.Printf("MetalPulse: installation aborted: %v", err)
		if re := run("rolled_back"); re != nil {
			log.Printf("restart failed: %v", re)
		}
		return 1
	}
	if e = preflight(exe, doc, version, key); e != nil {
		return fail(e)
	}
	if e = replace(exe, run); e != nil {
		log.Print(e)
		return 1
	}
	return 0
}

// Keep a hard link to the old inode before atomically replacing the executable.
// On any pre-swap failure restart the untouched application. On failed health
// consume the backup by renaming it over the unsuccessful candidate.
func replace(exe string, run func(result string) error) error {
	backup := exe + backupSuffix
	pending := exe + pendingSuffix
	rollback := func(e error) error {
		if re := run("rolled_back"); re != nil {
			return fmt.Errorf("install failed (%v); original restart failed: %w", e, re)
		}
		return fmt.Errorf("original restored after update failure: %w", e)
	}
	old, e := os.Open(exe)
	if e != nil {
		return rollback(e)
	}
	defer old.Close()
	if e = syscall.Flock(int(old.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return fmt.Errorf("existing update in progress: %w", e)
	}
	defer syscall.Flock(int(old.Fd()), syscall.LOCK_UN)
	if e = os.Chmod(pending, 0755); e != nil {
		return rollback(e)
	}
	dir, e := os.MkdirTemp(filepath.Dir(exe), ".metalpulse-backup-")
	if e != nil {
		return rollback(e)
	}
	defer os.Remove(dir)
	tmp := filepath.Join(dir, "previous")
	if e = os.Link(exe, tmp); e != nil {
		return rollback(e)
	}
	defer os.Remove(tmp)
	if e = os.Rename(tmp, backup); e != nil {
		return rollback(e)
	}
	if e = os.Rename(pending, exe); e != nil {
		return rollback(e)
	}
	if e = run("updated"); e == nil {
		return nil
	}
	if restore := os.Rename(backup, exe); restore != nil {
		return fmt.Errorf("update failed (%v); restore %q manually: %w", e, backup, restore)
	}
	return rollback(e)
}
func startHealthy(exe string, args []string, result string, timeout time.Duration) error {
	nonce := make([]byte, 32)
	if _, e := rand.Read(nonce); e != nil {
		return e
	}
	token := hex.EncodeToString(nonce)
	r, w, e := os.Pipe()
	if e != nil {
		return e
	}
	defer r.Close()
	cmd := exec.Command(exe, args...)
	cmd.ExtraFiles = []*os.File{w}
	cmd.Env = append(os.Environ(), healthEnv+"="+token, resultEnv+"="+result)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	e = cmd.Start()
	_ = w.Close()
	if e != nil {
		return e
	}
	ack := make(chan bool, 1)
	go func() {
		b := make([]byte, len(token))
		_, err := io.ReadFull(r, b)
		ack <- err == nil && string(b) == token
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case ok := <-ack:
		if ok {
			_ = cmd.Process.Release()
			return nil
		}
	case <-timer.C:
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return errors.New("new process did not report startup health")
}

// MarkHealthy is called only after configuration, TLS and every listener have
// succeeded. The anonymous pipe cannot be triggered by an unrelated HTTP server.
func MarkHealthy() error {
	token, ok := os.LookupEnv(healthEnv)
	if !ok {
		return nil
	}
	_ = os.Unsetenv(healthEnv)
	if len(token) != 64 || strings.ContainsAny(token, "\r\n") {
		return errors.New("invalid update health token")
	}
	if _, e := hex.DecodeString(token); e != nil {
		return errors.New("invalid health encoding")
	}
	w := os.NewFile(3, "metalpulse-health")
	if w == nil {
		return errors.New("missing health pipe")
	}
	defer w.Close()
	fi, e := w.Stat()
	if e != nil {
		return e
	}
	if fi.Mode()&os.ModeNamedPipe == 0 {
		return errors.New("expected update pipe")
	}
	_, e = io.WriteString(w, token)
	return e
}
