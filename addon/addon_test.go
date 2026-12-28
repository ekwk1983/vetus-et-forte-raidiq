package addon

import (
	"io/fs"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"
)

// Every addon file must at least be valid Lua 5.1. This does not run the
// addon: only the game client can do that.
func TestAddonFilesParse(t *testing.T) {
	n := 0
	err := fs.WalkDir(Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".lua") {
			return err
		}
		src, _ := Files.ReadFile(p)
		chunk, perr := parse.Parse(strings.NewReader(string(src)), p)
		if perr != nil {
			t.Errorf("%s: %v", p, perr)
			return nil
		}
		if _, cerr := lua.Compile(chunk, p); cerr != nil {
			t.Errorf("%s: %v", p, cerr)
		}
		n++
		return nil
	})
	if err != nil || n < 10 {
		t.Fatalf("walked %d files, err %v", n, err)
	}
}

// Every file a .toc lists must exist.
func TestTocFilesExist(t *testing.T) {
	for _, dir := range []string{"RaidIQ", "RaidIQ_Results"} {
		toc, err := Files.ReadFile(dir + "/" + dir + ".toc")
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(toc), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if _, err := Files.ReadFile(dir + "/" + strings.ReplaceAll(line, `\`, "/")); err != nil {
				t.Errorf("%s lists %s, which is missing", dir, line)
			}
		}
	}
}
