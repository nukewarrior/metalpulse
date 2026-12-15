// Package update checks release metadata, but trusts only signed binaries.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"debug/macho"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	Asset        = "metalpulse-darwin-arm64"
	ManifestName = "metalpulse-release.json"
	maxBinary    = 128 << 20
)

var (
	repositoryRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,38}/[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,99}$`)
	tagRE        = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
	numberRE     = regexp.MustCompile(`^[0-9]+$`)
)

func repository(s string) (string, error) {
	s = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s), "https://github.com/"), "/")
	if !repositoryRE.MatchString(s) {
		return "", errors.New("use GitHub owner/repo or https://github.com/owner/repo")
	}
	return strings.ToLower(s), nil
}
func parsedTag(v string) []string {
	if len(v) > 128 {
		return nil
	}
	m := tagRE.FindStringSubmatch(v)
	if m == nil {
		return nil
	}
	for _, s := range strings.Split(m[4], ".") {
		if len(s) > 1 && s[0] == '0' && numberRE.MatchString(s) {
			return nil
		}
	}
	return m
}

// Compare SemVer release tags without integer overflow. No build metadata.
func compare(a, b string) int {
	x, y := parsedTag(a), parsedTag(b)
	if x == nil || y == nil {
		return 0
	}
	cmp := func(s, t string) int {
		n, m := numberRE.MatchString(s), numberRE.MatchString(t)
		if n && !m {
			return -1
		}
		if !n && m {
			return 1
		}
		if n && len(s) != len(t) {
			return len(s) - len(t)
		}
		return strings.Compare(s, t)
	}
	for i := 1; i <= 3; i++ {
		if c := cmp(x[i], y[i]); c != 0 {
			return c
		}
	}
	if x[4] == "" || y[4] == "" {
		return strings.Compare(y[4], x[4])
	}
	p, q := strings.Split(x[4], "."), strings.Split(y[4], ".")
	for i := 0; i < len(p) && i < len(q); i++ {
		if c := cmp(p[i], q[i]); c != 0 {
			return c
		}
	}
	return len(p) - len(q)
}

type payload struct {
	Schema     string `json:"schema"`
	Repository string `json:"repository"`
	Version    string `json:"version"`
	Filename   string `json:"filename"`
	Size       int64  `json:"size"`
	SHA256     string `json:"sha256"`
}
type manifest struct {
	Payload   payload `json:"payload"`
	Signature string  `json:"signature"`
}

func (p payload) canonical() []byte { b, _ := json.Marshal(p); return b }
func digest(r io.Reader) (string, int64, error) {
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(r, maxBinary+1))
	if e == nil && (n == 0 || n > maxBinary) {
		e = errors.New("invalid binary size")
	}
	return hex.EncodeToString(h.Sum(nil)), n, e
}
func validTarget(r io.ReaderAt) error {
	f, e := macho.NewFile(r)
	if e != nil {
		return fmt.Errorf("invalid Mach-O: %w", e)
	}
	defer f.Close()
	if f.Cpu != macho.CpuArm64 || f.Type != macho.TypeExec {
		return errors.New("expected arm64 executable")
	}
	return nil
}
func parseKey(key string) (ed25519.PublicKey, error) {
	b, e := base64.StdEncoding.DecodeString(key)
	if e != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("no valid pinned Ed25519 update public key")
	}
	return ed25519.PublicKey(b), nil
}

// SignManifest binds the repository, exact version, platform, size and SHA-256.
func SignManifest(path, repo, tag, pub, secret string) ([]byte, error) {
	name, e := repository(repo)
	if e != nil {
		return nil, e
	}
	if parsedTag(tag) == nil {
		return nil, errors.New("expected vMAJOR.MINOR.PATCH[-prerelease]")
	}
	key, e := parseKey(pub)
	if e != nil {
		return nil, e
	}
	seed, e := base64.StdEncoding.DecodeString(secret)
	if e != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("invalid Ed25519 seed")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if !key.Equal(priv.Public()) {
		return nil, errors.New("signing key differs from pinned public key")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	if e = validTarget(f); e != nil {
		return nil, e
	}
	hash, n, e := digest(f)
	if e != nil {
		return nil, e
	}
	p := payload{"metalpulse/v1", name, tag, Asset, n, hash}
	return json.MarshalIndent(manifest{p, base64.StdEncoding.EncodeToString(ed25519.Sign(priv, p.canonical()))}, "", "  ")
}
func (m manifest) verify(pub, repo, tag string) error {
	key, e := parseKey(pub)
	if e != nil {
		return e
	}
	p := m.Payload
	if p.Schema != "metalpulse/v1" || p.Repository != repo || p.Version != tag || parsedTag(tag) == nil || p.Filename != Asset || p.Size <= 0 || p.Size > maxBinary || len(p.SHA256) != 64 {
		return errors.New("manifest metadata mismatch")
	}
	sig, e := base64.StdEncoding.DecodeString(m.Signature)
	if e != nil || !ed25519.Verify(key, p.canonical(), sig) {
		return errors.New("invalid update signature")
	}
	return nil
}
func (m manifest) verifyFile(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	hash, n, e := digest(f)
	if e != nil {
		return e
	}
	if hash != m.Payload.SHA256 || n != m.Payload.Size {
		return errors.New("update SHA-256 or size mismatch")
	}
	return validTarget(f)
}

// VerifyManifest independently checks a release before publication or first use.
// The public key must be supplied through an already trusted channel.
func VerifyManifest(path, manifestPath, repo, tag, pub string) error {
	source, e := repository(repo)
	if e != nil {
		return e
	}
	data, e := os.ReadFile(manifestPath)
	if e != nil {
		return e
	}
	var doc manifest
	if e = json.Unmarshal(data, &doc); e != nil {
		return e
	}
	if e = doc.verify(pub, source, tag); e != nil {
		return e
	}
	return doc.verifyFile(path)
}
