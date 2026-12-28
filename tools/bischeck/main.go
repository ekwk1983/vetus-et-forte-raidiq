// Command bischeck runs the published-list reader for every class and spec
// and prints what it finds. WoWSims is read from the local checkout through
// a stand-in for the GitHub API (the real one allows 60 requests an hour);
// MythicSim is read from its live pages unless -mythicsim names a stand-in.
//
//	go run -tags with_db ./tools/bischeck [-live-github] [-only PALADIN/retribution]
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/siml"

	"raidiq/internal/engine/wowsims"
	"raidiq/internal/published"
)

var specs = [][2]string{
	{"DRUID", "balance"}, {"DRUID", "feral"}, {"DRUID", "restoration"},
	{"HUNTER", "beast_mastery"}, {"HUNTER", "marksman"}, {"HUNTER", "survival"},
	{"MAGE", "arcane"}, {"MAGE", "fire"}, {"MAGE", "frost"},
	{"PALADIN", "holy"}, {"PALADIN", "protection"}, {"PALADIN", "retribution"},
	{"PRIEST", "holy_disc"}, {"PRIEST", "shadow"},
	{"ROGUE", "assassination"}, {"ROGUE", "combat"}, {"ROGUE", "subtlety"},
	{"SHAMAN", "elemental"}, {"SHAMAN", "enhancement"}, {"SHAMAN", "restoration"},
	{"WARLOCK", "affliction"}, {"WARLOCK", "demonology"}, {"WARLOCK", "destruction"},
	{"WARRIOR", "arms"}, {"WARRIOR", "fury"}, {"WARRIOR", "protection"},
}

func main() {
	live := flag.Bool("live-github", false, "read WoWSims from GitHub itself")
	only := flag.String("only", "", "one CLASS/spec")
	out := flag.String("out", "", "folder to write each spec's file to")
	flag.Parse()
	wowsims.Register()
	names, err := siml.DefaultNames()
	if err != nil {
		panic(err)
	}
	src := published.Default(names.Item)
	if !*live {
		const root = "engines/wowsims-forever"
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			switch {
			case strings.HasPrefix(p, "/raw/"):
				http.ServeFile(w, r, filepath.Join(root, strings.TrimPrefix(p, "/raw/")))
			case strings.Contains(p, "/commits/"):
				fmt.Fprint(w, "localcheckout0000000000000000000000000000")
			case strings.Contains(p, "/contents/"):
				rel := p[strings.Index(p, "/contents/")+len("/contents/"):]
				entries, err := os.ReadDir(filepath.Join(root, rel))
				if err != nil {
					http.NotFound(w, r)
					return
				}
				var list []map[string]string
				for _, e := range entries {
					t := "file"
					if e.IsDir() {
						t = "dir"
					}
					list = append(list, map[string]string{"name": e.Name(), "path": rel + "/" + e.Name(), "type": t,
						"download_url": srv.URL + "/raw/" + rel + "/" + e.Name()})
				}
				_ = json.NewEncoder(w).Encode(list)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()
		src.GitHubAPI = srv.URL
	}
	for _, cs := range specs {
		if *only != "" && *only != cs[0]+"/"+cs[1] {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		doc, err := src.Fetch(ctx, cs[0], cs[1])
		cancel()
		fmt.Printf("== %s %s", cs[0], cs[1])
		if err != nil {
			fmt.Printf("  NOTHING: %v\n", err)
			continue
		}
		fmt.Printf("  (%s)\n", doc.SourceRevision)
		for _, l := range doc.Lists {
			fmt.Printf("   %2d items  %-58s %s\n", len(l.Items), l.ID, l.Label)
		}
		for _, p := range doc.Problems {
			fmt.Printf("   note: %s\n", p)
		}
		if *out != "" {
			b, _ := json.MarshalIndent(doc, "", "  ")
			_ = os.MkdirAll(*out, 0o755)
			_ = os.WriteFile(filepath.Join(*out, strings.ToLower(cs[1]+"_"+cs[0])+".json"), b, 0o644)
		}
		time.Sleep(1500 * time.Millisecond) // be light on the site
	}
}
