package update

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
)

// release serves a signed release made of the given files.
func release(t *testing.T, version string, files map[string]string) (Source, *httptest.Server, map[string][]byte) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: version, Tag: "v" + version}
	served := map[string][]byte{}
	for name, body := range files {
		sum := sha256.Sum256([]byte(body))
		m.Files = append(m.Files, File{Name: name, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))})
		served[name] = []byte(body)
	}
	b, _ := json.Marshal(m)
	served[ManifestName] = b
	served[SigName] = []byte(Sign(priv, b))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := served[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return Source{Base: srv.URL, PublicKey: pub}, srv, served
}

func TestDownloadAndApply(t *testing.T) {
	src, _, _ := release(t, "0.4.1", map[string]string{CompanionExe: "new companion", "forever-engine.exe": "new engine", "NOTES.txt": "new file"})
	m, err := src.Latest(context.Background())
	if err != nil || m.Version != "0.4.1" || len(m.Files) != 3 {
		t.Fatalf("latest: %+v, %v", m, err)
	}
	install := t.TempDir()
	for name, body := range map[string]string{CompanionExe: "old companion", "forever-engine.exe": "old engine", "uninstall.exe": "kept"} {
		if err := os.WriteFile(filepath.Join(install, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var last, total int64
	if err := src.Download(context.Background(), m, StageDir(install), func(d, tot int64) { last, total = d, tot }); err != nil {
		t.Fatal(err)
	}
	if last != total || total == 0 {
		t.Errorf("progress ended at %d of %d", last, total)
	}
	if err := Apply(StageDir(install), install, m); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{CompanionExe: "new companion", "forever-engine.exe": "new engine", "NOTES.txt": "new file",
		"uninstall.exe": "kept", CompanionExe + ".old": "old companion"} {
		if b, _ := os.ReadFile(filepath.Join(install, name)); string(b) != want {
			t.Errorf("%s holds %q, want %q", name, b, want)
		}
	}
	Cleanup(install)
	if _, err := os.Stat(filepath.Join(install, CompanionExe+".old")); err == nil {
		t.Error("the replaced file was not cleaned up")
	}
	if _, err := os.Stat(StageDir(install)); err == nil {
		t.Error("the download folder was not cleaned up")
	}
}

func TestRefusesWhatIsNotSigned(t *testing.T) {
	src, _, served := release(t, "0.4.1", map[string]string{CompanionExe: "new companion"})
	ctx := context.Background()

	other, _, _ := ed25519.GenerateKey(nil)
	if _, err := (Source{Base: src.Base, PublicKey: other}).Latest(ctx); err == nil {
		t.Error("a release signed with another key was accepted")
	}
	if _, err := (Source{Base: src.Base}).Latest(ctx); err == nil {
		t.Error("a build without a release key accepted a release")
	}

	m, err := src.Latest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// The file on the server is swapped after the list was signed.
	served[CompanionExe] = []byte("evil companion")
	install := t.TempDir()
	_ = os.WriteFile(filepath.Join(install, CompanionExe), []byte("old companion"), 0o755)
	if err := src.Download(ctx, m, StageDir(install), nil); err == nil {
		t.Fatal("a file that does not match the signed list was accepted")
	}
	if err := Apply(StageDir(install), install, m); err == nil {
		t.Error("an update was applied without its download")
	}
	if b, _ := os.ReadFile(filepath.Join(install, CompanionExe)); string(b) != "old companion" {
		t.Errorf("the installed program was changed: %q", b)
	}

	// The list itself is changed after signing.
	served[ManifestName] = []byte(strings.Replace(string(served[ManifestName]), "0.4.1", "9.9.9", 1))
	if _, err := src.Latest(ctx); err == nil {
		t.Error("a changed release list was accepted")
	}
}

func TestApplyUndoesAHalfDoneSwap(t *testing.T) {
	install, stage := t.TempDir(), t.TempDir()
	m := Manifest{Version: "0.4.1", Tag: "v0.4.1", Files: []File{
		{Name: CompanionExe, SHA256: strings.Repeat("a", 64), Size: 3},
		{Name: "forever-engine.exe", SHA256: strings.Repeat("b", 64), Size: 3},
	}}
	_ = os.WriteFile(filepath.Join(install, CompanionExe), []byte("old"), 0o755)
	_ = os.WriteFile(filepath.Join(stage, CompanionExe), []byte("new"), 0o755)
	_ = os.WriteFile(filepath.Join(stage, "forever-engine.exe"), []byte("new"), 0o755)
	// The second file cannot be put in place: a folder is in its way.
	if err := os.MkdirAll(filepath.Join(install, "forever-engine.exe", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(install, "forever-engine.exe.old", "x"), 0o755)
	if err := Apply(stage, install, m); err == nil {
		t.Fatal("the swap reported success")
	}
	if b, _ := os.ReadFile(filepath.Join(install, CompanionExe)); string(b) != "old" {
		t.Errorf("the companion was left as %q after a failed update", b)
	}
}

func TestManifestCheck(t *testing.T) {
	ok := File{Name: CompanionExe, SHA256: strings.Repeat("a", 64), Size: 1}
	for name, m := range map[string]Manifest{
		"path in a name":   {Version: "1.0.0", Tag: "v1", Files: []File{ok, {Name: `..\evil.exe`, SHA256: ok.SHA256, Size: 1}}},
		"folder in a name": {Version: "1.0.0", Tag: "v1", Files: []File{ok, {Name: "a/b.exe", SHA256: ok.SHA256, Size: 1}}},
		"no companion":     {Version: "1.0.0", Tag: "v1", Files: []File{{Name: "x.exe", SHA256: ok.SHA256, Size: 1}}},
		"bad version":      {Version: "latest", Tag: "v1", Files: []File{ok}},
		"bad tag":          {Version: "1.0.0", Tag: "../x", Files: []File{ok}},
		"bad hash":         {Version: "1.0.0", Tag: "v1", Files: []File{{Name: CompanionExe, SHA256: "zz", Size: 1}}},
		"same file twice":  {Version: "1.0.0", Tag: "v1", Files: []File{ok, ok}},
	} {
		if m.Check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := (Manifest{Version: "1.0.0", Tag: "v1.0.0", Files: []File{ok}}).Check(); err != nil {
		t.Error(err)
	}
	if !Newer("0.4.1", "0.4.0") || Newer("0.4.0", "0.4.0") || Newer("0.3.9", "0.4.0") || !Newer("0.10.0", "0.9.9") {
		t.Error("version comparison is wrong")
	}
}
