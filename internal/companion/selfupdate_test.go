package companion

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raidiq/internal/update"
)

// releaseOf serves a signed release of the given version.
func releaseOf(t *testing.T, version string, files map[string]string) *update.Source {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	m := update.Manifest{Version: version, Tag: "v" + version, Notes: "WoWSims\n- a change"}
	served := map[string][]byte{}
	for name, body := range files {
		sum := sha256.Sum256([]byte(body))
		m.Files = append(m.Files, update.File{Name: name, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))})
		served[name] = []byte(body)
	}
	b, _ := json.Marshal(m)
	served[update.ManifestName], served[update.SigName] = b, []byte(update.Sign(priv, b))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := served[strings.TrimPrefix(r.URL.Path, "/")]; ok {
			_, _ = w.Write(body)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return &update.Source{Base: srv.URL, PublicKey: pub}
}

// A newer published build is found without any guild, announced once, and installed over the old files.
func TestSelfUpdate(t *testing.T) {
	s := guildService(t, GuildConfig{})
	s.InstallDir = t.TempDir()
	_ = os.WriteFile(filepath.Join(s.InstallDir, update.CompanionExe), []byte("old"), 0o755)
	s.Updates = releaseOf(t, "99.0.0", map[string]string{update.CompanionExe: "new companion", "forever-engine.exe": "new engine"})
	var notes []string
	s.Cfg.Notify, s.Notify = true, func(title, text string) { notes = append(notes, title+" / "+text) }

	if s.UpdateReady() != "" {
		t.Fatal("an update is offered before any check")
	}
	if _, err := s.SelfUpdate(context.Background(), nil); err == nil {
		t.Fatal("an update was installed before any check")
	}
	s.CheckUpdates(context.Background(), true)
	s.CheckUpdates(context.Background(), true)
	if s.UpdateReady() != "99.0.0" {
		t.Fatalf("update ready: %q", s.UpdateReady())
	}
	if text, outdated := s.UpdateStatus(); !outdated || !strings.Contains(text, "Version 99.0.0 is ready: press UPDATE NOW") {
		t.Errorf("status: %q %v", text, outdated)
	}
	if v, text := s.ReleaseNotes(); v != "99.0.0" || !strings.Contains(text, "- a change") {
		t.Errorf("release notes: %q %q", v, text)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "UPDATE NOW") {
		t.Errorf("notifications: %v", notes)
	}
	last := -1
	version, err := s.SelfUpdate(context.Background(), func(p int) { last = p })
	if err != nil || version != "99.0.0" || last != 100 {
		t.Fatalf("self-update: %q, %v, progress %d", version, err, last)
	}
	for name, want := range map[string]string{update.CompanionExe: "new companion", "forever-engine.exe": "new engine", update.CompanionExe + ".old": "old"} {
		if b, _ := os.ReadFile(filepath.Join(s.InstallDir, name)); string(b) != want {
			t.Errorf("%s holds %q", name, b)
		}
	}
	if s.Updating() {
		t.Error("still marked as updating")
	}
}

// The build that is already installed, or an older one, is not offered.
func TestNoSelfUpdateToTheSameVersion(t *testing.T) {
	s := guildService(t, GuildConfig{})
	s.InstallDir = t.TempDir()
	s.Updates = releaseOf(t, Version, map[string]string{update.CompanionExe: "same"})
	s.CheckUpdates(context.Background(), true)
	if s.UpdateReady() != "" {
		t.Errorf("the installed version was offered as an update")
	}
	if text, outdated := s.UpdateStatus(); outdated {
		t.Errorf("status: %q", text)
	}
}

// A running companion finds a build published after it started within fifteen minutes, not six hours.
func TestReleaseIsLookedForOften(t *testing.T) {
	s := guildService(t, GuildConfig{})
	s.Updates = releaseOf(t, Version, map[string]string{update.CompanionExe: "same"})
	s.CheckUpdates(context.Background(), false)
	if s.UpdateReady() != "" {
		t.Fatal("the same version is offered")
	}
	s.Updates = releaseOf(t, "99.0.0", map[string]string{update.CompanionExe: "new"})
	s.CheckUpdates(context.Background(), false)
	if s.UpdateReady() != "" {
		t.Fatal("looked again at once")
	}
	s.mu.Lock()
	s.upd.releaseChecked = s.upd.releaseChecked.Add(-releaseEvery)
	s.mu.Unlock()
	s.CheckUpdates(context.Background(), false)
	if s.UpdateReady() != "99.0.0" {
		t.Fatal("a build published while running was not found after fifteen minutes")
	}
}
