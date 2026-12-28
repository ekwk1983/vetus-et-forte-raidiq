// Package published reads the best-in-slot lists the two engine projects
// publish, for any class and spec, at run time: a new list needs no new
// build of RaidIQ.
//
//   - WoWSims Forever: the gear sets of the spec in its repository, on the
//     main branch (ui/specs/<class>/<spec>/gear_sets).
//   - MythicSim: its public best-in-slot pages, which carry each list as
//     structured data (schema.org ItemList) for exactly this kind of reader.
//
// These are guide lists, not results for any one character. Nothing about
// the user is sent: the requests name a class and a spec only.
package published

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

type List struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Source string  `json:"source"`
	Items  []int32 `json:"items"`
}

// Doc is the file the companion keeps per spec.
type Doc struct {
	Note           string   `json:"note"`
	SourceRevision string   `json:"sourceRevision"`
	ReadOn         string   `json:"readOn"`
	Problems       []string `json:"problems,omitempty"`
	Lists          []List   `json:"lists"`
}

// Sources are the two places read. The zero value is not usable; see Default.
type Sources struct {
	GitHubAPI string // https://api.github.com
	Repo      string // wowsims/forever
	Branch    string // master: the project's main branch, never a side branch
	MythicSim string // https://mythicsim.com
	Client    *http.Client
	// ItemByName resolves a WoWSims item name as its gear files write it (thaloruun_crown_of_the_wild_king).
	ItemByName func(name string) (int32, bool)
}

func Default(itemByName func(string) (int32, bool)) Sources {
	return Sources{GitHubAPI: "https://api.github.com", Repo: "wowsims/forever", Branch: "master",
		MythicSim: "https://mythicsim.com", Client: &http.Client{Timeout: 40 * time.Second}, ItemByName: itemByName}
}

const maxBody = 8 << 20

func (s Sources) get(ctx context.Context, url, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RaidIQ-companion")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

// The spec names the addon reports (those of the WoWSims exporter), with the words the two projects use for them.
var specWords = map[string][]string{
	"beast_mastery": {"beast_mastery", "beastmastery", "bm"},
	"marksman":      {"marksman", "marksmanship", "mm"},
	"survival":      {"survival", "sv"},
	"holy_disc":     {"holy_disc", "holy", "discipline", "disc", "smite", "healer"},
	"affliction":    {"affliction", "aff"},
	"demonology":    {"demonology", "demo"},
	"destruction":   {"destruction", "destro"},
	"assassination": {"assassination", "muti", "mutilate"},
	"combat":        {"combat", "sinister", "backstab"},
	"subtlety":      {"subtlety", "hemo"},
	"feral":         {"feral", "bear", "cat"},
	"retribution":   {"retribution", "ret", "shockadin"},
	"elemental":     {"elemental", "elehance"},
	"enhancement":   {"enhancement", "elehance"},
	"fire":          {"fire", "frostfire"},
	"frost":         {"frost", "frostfire"},
}

// MythicSim pages named by the class alone are its first build of that class.
var bareClassPage = map[string]string{"HUNTER": "beast_mastery", "WARRIOR": "fury"}

var healerSpecs = map[string]bool{"holy": true, "holy_disc": true, "restoration": true}

func words(spec string) []string {
	if w := specWords[spec]; w != nil {
		return w
	}
	return []string{spec}
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Fetch reads both sources for a class ("PALADIN") and spec ("retribution"). A source that fails is reported in
// Problems and the other still counts; an error means neither gave a list.
func (s Sources) Fetch(ctx context.Context, classFile, spec string) (*Doc, error) {
	classFile, spec = strings.ToUpper(classFile), strings.ToLower(spec)
	if classFile == "" || spec == "" {
		return nil, errors.New("published lists need a class and a spec")
	}
	doc := &Doc{Note: "Best-in-slot lists as published by WoWSims Forever (gear sets in its repository, main branch) and by MythicSim " +
		"(its best-in-slot pages). Read by the companion itself. They are guide lists, not results for any one character.",
		ReadOn: time.Now().UTC().Format("2006-01-02")}
	var revs []string
	wl, wrev, err := s.wowsims(ctx, classFile, spec)
	if err != nil {
		doc.Problems = append(doc.Problems, "WoWSims: "+err.Error())
	} else if len(wl) == 0 {
		doc.Problems = append(doc.Problems, "WoWSims publishes no gear set for this spec")
	}
	if wrev != "" {
		revs = append(revs, s.Repo+"@"+wrev)
	}
	ml, mrev, err := s.mythicsim(ctx, classFile, spec)
	if err != nil {
		doc.Problems = append(doc.Problems, "MythicSim: "+err.Error())
	} else if len(ml) == 0 {
		doc.Problems = append(doc.Problems, "MythicSim publishes no best-in-slot page for this spec")
	}
	if mrev != "" {
		revs = append(revs, mrev)
	}
	doc.Lists = append(wl, ml...)
	doc.SourceRevision = strings.Join(revs, "; ")
	if len(doc.Lists) == 0 {
		return doc, errors.New(strings.Join(doc.Problems, "; "))
	}
	return doc, nil
}

type ghEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	DownloadURL string `json:"download_url"`
}

func (s Sources) ghList(ctx context.Context, path string) ([]ghEntry, error) {
	b, err := s.get(ctx, fmt.Sprintf("%s/repos/%s/contents/%s?ref=%s", s.GitHubAPI, s.Repo, path, s.Branch), "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var out []ghEntry
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return out, nil
}

func (s Sources) wowsims(ctx context.Context, classFile, spec string) ([]List, string, error) {
	rev := ""
	if b, err := s.get(ctx, fmt.Sprintf("%s/repos/%s/commits/%s", s.GitHubAPI, s.Repo, s.Branch), "application/vnd.github.sha"); err == nil && len(b) >= 12 {
		rev = string(b[:12])
	}
	class := strings.ToLower(classFile)
	dirs, err := s.ghList(ctx, "ui/specs/"+class)
	if err != nil {
		return nil, rev, err
	}
	w := words(spec)
	isOwn := func(name string) bool { return name == spec || strings.HasPrefix(name, spec) || has(w, name) }
	hasOwn := false
	for _, d := range dirs {
		hasOwn = hasOwn || (d.Type == "dir" && isOwn(d.Name))
	}
	var lists []List
	for _, d := range dirs {
		if d.Type != "dir" || d.Name == "shared" {
			continue
		}
		// A folder named after the spec holds only its sets. A shared "dps" or "healer" folder holds several
		// specs' sets, told apart by file name where the project names them so.
		own := isOwn(d.Name)
		shared := !hasOwn && ((d.Name == "dps" && !healerSpecs[spec]) || (d.Name == "healer" && healerSpecs[spec]))
		if !own && !shared {
			continue
		}
		files, err := s.gearFiles(ctx, d.Path+"/gear_sets", 0)
		if err != nil {
			continue // the spec has no gear sets folder
		}
		if !own {
			var named []ghEntry
			for _, f := range files {
				if nameHasWord(strings.TrimPrefix(f.Path, d.Path+"/gear_sets/"), w) {
					named = append(named, f)
				}
			}
			if len(named) > 0 {
				files = named
			}
		}
		for _, f := range files {
			b, err := s.get(ctx, f.DownloadURL, "")
			if err != nil {
				return lists, rev, err
			}
			ids := s.gearItems(f.Name, b)
			if len(ids) == 0 {
				continue
			}
			name := strings.TrimPrefix(f.Path, d.Path+"/gear_sets/")
			name = strings.TrimSuffix(strings.TrimSuffix(name, ".gear.siml"), ".gear.json")
			lists = append(lists, List{ID: "wowsims:" + d.Name + "/" + name,
				Label: "WoWSims gear set: " + strings.NewReplacer("_", " ", "/", " ").Replace(name), Source: f.Path, Items: ids})
		}
	}
	return lists, rev, nil
}

func (s Sources) gearFiles(ctx context.Context, path string, depth int) ([]ghEntry, error) {
	entries, err := s.ghList(ctx, path)
	if err != nil {
		return nil, err
	}
	var out []ghEntry
	for _, e := range entries {
		switch {
		case e.Type == "dir" && depth == 0:
			sub, _ := s.gearFiles(ctx, e.Path, 1)
			out = append(out, sub...)
		case e.Type == "file" && (strings.HasSuffix(e.Name, ".gear.siml") || strings.HasSuffix(e.Name, ".gear.json")):
			out = append(out, e)
		}
	}
	return out, nil
}

// nameHasWord reports whether a file name (raidFire.gear.json, aff_wrack.gear.json, hemo/p1.gear.siml) names one of words.
func nameHasWord(name string, words []string) bool {
	spaced := regexp.MustCompile(`([a-z0-9])([A-Z])`).ReplaceAllString(name, "$1 $2")
	for _, part := range regexp.MustCompile(`[^a-z0-9]+`).Split(strings.ToLower(spaced), -1) {
		if has(words, part) {
			return true
		}
	}
	return false
}

// gearItems reads the item ids of a gear file. A .json file lists ids; a .siml file names items, resolved with the
// game data built into this program, and a name it does not know is left out.
func (s Sources) gearItems(name string, b []byte) []int32 {
	var ids []int32
	if strings.HasSuffix(name, ".json") {
		var doc struct {
			Items []struct {
				ID int32 `json:"id"`
			} `json:"items"`
		}
		if json.Unmarshal(b, &doc) != nil {
			return nil
		}
		for _, it := range doc.Items {
			if it.ID > 0 {
				ids = append(ids, it.ID)
			}
		}
		return ids
	}
	if s.ItemByName == nil {
		return nil
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(strings.SplitN(line, "#", 2)[0])
		if len(f) < 2 || f[0] == "siml" || f[0] == "spec" || f[0] == "use" {
			continue
		}
		if id, ok := s.ItemByName(strings.Trim(f[1], `"`)); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

var (
	bisLink  = regexp.MustCompile(`href="/wow-forever/bis/([a-z0-9-]+)"`)
	ldScript = regexp.MustCompile(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`)
	itemURL  = regexp.MustCompile(`item=(\d+)`)
	simTime  = regexp.MustCompile(`<time dateTime="([0-9T:Z-]+)"`)
	engRev   = regexp.MustCompile(`mythicsim-forever-engine/commit/([0-9a-f]{12})`)
)

// pagesFor picks the MythicSim page names of a class and spec from all page names: "retribution-paladin",
// "marksmanship-hunter-turret", and "hunter" for the class's first build.
func pagesFor(all []string, classFile, spec string) []string {
	class, w := strings.ToLower(classFile), words(spec)
	var out []string
	for _, slug := range all {
		var rest []string
		mine := false
		for _, p := range strings.Split(slug, "-") {
			if p == class {
				mine = true
			} else {
				rest = append(rest, p)
			}
		}
		if !mine {
			continue
		}
		first := ""
		if len(rest) > 0 {
			first = rest[0]
		}
		bare := first == "" || !isSpecWord(first)
		if (bare && bareClassPage[classFile] == spec) || (!bare && has(w, first)) {
			out = append(out, slug)
		}
	}
	sort.Strings(out)
	return out
}

func isSpecWord(p string) bool {
	for spec, w := range specWords {
		if p == spec || has(w, p) {
			return true
		}
	}
	switch p {
	case "arcane", "arms", "fury", "protection", "balance", "restoration", "shadow", "holy":
		return true
	}
	return false
}

func (s Sources) mythicsim(ctx context.Context, classFile, spec string) ([]List, string, error) {
	index, err := s.get(ctx, s.MythicSim+"/wow-forever/bis", "text/html")
	if err != nil {
		return nil, "", err
	}
	seen := map[string]bool{}
	var all []string
	for _, m := range bisLink.FindAllSubmatch(index, -1) {
		if slug := string(m[1]); !seen[slug] {
			seen[slug] = true
			all = append(all, slug)
		}
	}
	var lists []List
	rev := ""
	for _, slug := range pagesFor(all, classFile, spec) {
		page, err := s.get(ctx, s.MythicSim+"/wow-forever/bis/"+slug, "text/html")
		if err != nil {
			return lists, rev, err
		}
		if rev == "" {
			rev = "mythicsim.com best-in-slot pages"
			if m := simTime.FindSubmatch(page); m != nil {
				rev += ", sim of " + string(m[1])
			}
			if m := engRev.FindSubmatch(page); m != nil {
				rev += ", engine " + string(m[1])
			}
		}
		n := 0
		for _, m := range ldScript.FindAllSubmatch(page, -1) {
			var node struct {
				Type  string `json:"@type"`
				Name  string `json:"name"`
				Items []struct {
					URL string `json:"url"`
				} `json:"itemListElement"`
			}
			if json.Unmarshal(m[1], &node) != nil || node.Type != "ItemList" {
				continue
			}
			var ids []int32
			for _, it := range node.Items {
				if im := itemURL.FindStringSubmatch(it.URL); im != nil {
					var id int32
					fmt.Sscan(im[1], &id)
					if id > 0 {
						ids = append(ids, id)
					}
				}
			}
			if len(ids) == 0 {
				continue
			}
			n++
			lists = append(lists, List{ID: fmt.Sprintf("mythicsim:%s:%d", slug, n),
				Label: "MythicSim: " + strings.TrimSuffix(node.Name, ", WoW Forever"), Source: "mythicsim.com/wow-forever/bis/" + slug, Items: ids})
		}
	}
	return lists, rev, nil
}
