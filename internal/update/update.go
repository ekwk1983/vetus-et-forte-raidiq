// Package update is the companion's self-update: it reads a signed list of
// files from the project's releases, downloads them, checks each against the
// list, and swaps them into the install folder.
//
// Nothing is trusted from the network but the signature: the list must be
// signed with the release key, whose public half is built into the program,
// and every file must match the size and SHA-256 the list gives.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ManifestName = "raidiq-update.json"
	SigName      = ManifestName + ".sig"
	CompanionExe = "raidiq-companion.exe"
	stageName    = ".update"
	maxFile      = 500 << 20

	// Repo is where releases are published.
	Repo = "ekwk1983/vetus-et-forte-raidiq"
)

// File is one file of a release.
type File struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Manifest lists a release. It is published beside the files, with its signature.
type Manifest struct {
	Version string            `json:"version"`
	Tag     string            `json:"tag"`
	Engines map[string]string `json:"engines,omitempty"`
	Files   []File            `json:"files"`
	// Notes says what changed, for people: RaidIQ's own changes and each engine's change list.
	Notes string `json:"notes,omitempty"`
}

var (
	versionRE = regexp.MustCompile(`^\d+(\.\d+){1,3}$`)
	tagRE     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	nameRE    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	shaRE     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Check refuses a manifest that could write outside the install folder or that is incomplete.
func (m Manifest) Check() error {
	if !versionRE.MatchString(m.Version) {
		return fmt.Errorf("bad version %q", m.Version)
	}
	if !tagRE.MatchString(m.Tag) {
		return fmt.Errorf("bad tag %q", m.Tag)
	}
	found := false
	seen := map[string]bool{}
	for _, f := range m.Files {
		low := strings.ToLower(f.Name)
		if !nameRE.MatchString(f.Name) || strings.Contains(f.Name, "..") || strings.HasSuffix(low, ".old") || seen[low] {
			return fmt.Errorf("bad file name %q", f.Name)
		}
		seen[low] = true
		if !shaRE.MatchString(f.SHA256) || f.Size <= 0 || f.Size > maxFile {
			return fmt.Errorf("bad entry for %s", f.Name)
		}
		found = found || f.Name == CompanionExe
	}
	if !found {
		return errors.New("the release has no " + CompanionExe)
	}
	return nil
}

// Newer reports whether version a is newer than b ("0.2.0" against "0.1.9").
func Newer(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// Source is where releases are read from.
type Source struct {
	// Base, when set, holds the manifest and the files side by side (tests, a mirror). Empty means the
	// project's GitHub releases.
	Base      string
	PublicKey ed25519.PublicKey
	Client    *http.Client
}

func (s Source) manifestURL(name string) string {
	if s.Base != "" {
		return strings.TrimRight(s.Base, "/") + "/" + name
	}
	return "https://github.com/" + Repo + "/releases/latest/download/" + name
}

func (s Source) fileURL(tag, name string) string {
	if s.Base != "" {
		return strings.TrimRight(s.Base, "/") + "/" + name
	}
	return "https://github.com/" + Repo + "/releases/download/" + tag + "/" + name
}

func (s Source) get(ctx context.Context, url string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "RaidIQ-companion")
	c := s.Client
	if c == nil {
		c = &http.Client{Timeout: 30 * time.Minute}
	}
	resp, err := c.Do(r)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return resp, nil
}

func (s Source) small(ctx context.Context, url string) ([]byte, error) {
	resp, err := s.get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil {
		return nil, err
	}
	if len(b) > 1<<20 {
		return nil, errors.New(url + ": too large")
	}
	return b, nil
}

// Latest reads the newest release's manifest and refuses it unless it is signed with the release key.
func (s Source) Latest(ctx context.Context) (Manifest, error) {
	var m Manifest
	if len(s.PublicKey) != ed25519.PublicKeySize {
		return m, errors.New("this build has no release key")
	}
	body, err := s.small(ctx, s.manifestURL(ManifestName))
	if err != nil {
		return m, err
	}
	sigText, err := s.small(ctx, s.manifestURL(SigName))
	if err != nil {
		return m, err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if err != nil || !ed25519.Verify(s.PublicKey, body, sig) {
		return m, errors.New("the release list is not signed with the release key; nothing was downloaded")
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return m, err
	}
	return m, m.Check()
}

// StageDir is where a release is downloaded to: inside the install folder,
// so that moving the files into place never crosses a drive.
func StageDir(install string) string { return filepath.Join(install, stageName) }

// Download fetches every file of the release into dir and checks each
// against the manifest. progress receives the bytes done and the total.
func (s Source) Download(ctx context.Context, m Manifest, dir string, progress func(done, total int64)) error {
	if err := m.Check(); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var total, done int64
	for _, f := range m.Files {
		total += f.Size
	}
	for _, f := range m.Files {
		if err := s.fetch(ctx, m.Tag, f, filepath.Join(dir, f.Name), func(n int64) {
			done += n
			if progress != nil {
				progress(done, total)
			}
		}); err != nil {
			_ = os.RemoveAll(dir)
			return err
		}
	}
	return nil
}

func (s Source) fetch(ctx context.Context, tag string, f File, dst string, wrote func(int64)) error {
	resp, err := s.get(ctx, s.fileURL(tag, f.Name))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h, countWriter(wrote)), io.LimitReader(resp.Body, f.Size+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	if n != f.Size || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
		return fmt.Errorf("%s does not match the signed release list; nothing was changed", f.Name)
	}
	return nil
}

type countWriter func(int64)

func (c countWriter) Write(p []byte) (int, error) {
	c(int64(len(p)))
	return len(p), nil
}

// Apply moves the downloaded files into the install folder. A file that is
// there already is renamed to <name>.old first (Windows allows that even for
// the program that is running), so a failure half way is undone and the old
// program keeps working.
func Apply(stage, install string, m Manifest) error {
	if err := m.Check(); err != nil {
		return err
	}
	for _, f := range m.Files {
		if st, err := os.Stat(filepath.Join(stage, f.Name)); err != nil || st.Size() != f.Size {
			return fmt.Errorf("%s is missing from the download", f.Name)
		}
	}
	type step struct {
		dst    string
		hadOld bool
	}
	var done []step
	undo := func() {
		for i := len(done) - 1; i >= 0; i-- {
			_ = os.Remove(done[i].dst)
			if done[i].hadOld {
				_ = os.Rename(done[i].dst+".old", done[i].dst)
			}
		}
	}
	for _, f := range m.Files {
		dst := filepath.Join(install, f.Name)
		_ = os.Remove(dst + ".old")
		hadOld := false
		if _, err := os.Stat(dst); err == nil {
			if err := os.Rename(dst, dst+".old"); err != nil {
				undo()
				return fmt.Errorf("%s could not be replaced (is it in use?): %w", f.Name, err)
			}
			hadOld = true
		}
		if err := os.Rename(filepath.Join(stage, f.Name), dst); err != nil {
			if hadOld {
				_ = os.Rename(dst+".old", dst)
			}
			undo()
			return fmt.Errorf("%s could not be put in place: %w", f.Name, err)
		}
		done = append(done, step{dst, hadOld})
	}
	_ = os.RemoveAll(stage)
	return nil
}

// Cleanup removes what an earlier update left behind: the replaced files and the download folder.
func Cleanup(install string) {
	_ = os.RemoveAll(StageDir(install))
	old, _ := filepath.Glob(filepath.Join(install, "*.old"))
	for _, p := range old {
		_ = os.Remove(p)
	}
}

// Sign returns the signature file's text for a manifest.
func Sign(key ed25519.PrivateKey, manifest []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)) + "\n"
}

// ParsePublicKey reads the base64 public key built into the program; nil when there is none.
func ParsePublicKey(text string) ed25519.PublicKey {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil
	}
	return ed25519.PublicKey(b)
}
