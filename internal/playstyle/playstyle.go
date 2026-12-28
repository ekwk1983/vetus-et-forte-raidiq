// Package playstyle maps a player's chosen playstyle and pet to the templates of the two engines.
//
// The list is presets/playstyles.json. Each playstyle of a spec pairs one build the WoWSims project publishes
// with the matching request (and rotation) the MythicSim project publishes, so both engines simulate the same
// way of playing. Only the pairing and the plain-English label are RaidIQ's; the builds themselves are the
// projects' own files (presets/wowsims/builds.json, presets/mythicsim/variants.json).
package playstyle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Entry struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Default bool   `json:"default,omitempty"`
	// WoWSims and MythicSim name the template files (without extension) in presets/wowsims and presets/mythicsim.
	// Empty means the engine publishes nothing for this playstyle: it reports "unsupported" instead of guessing.
	WoWSims   string `json:"wowsims,omitempty"`
	MythicSim string `json:"mythicsim,omitempty"`
	// MythicSimRotation is the rotation id to run; empty leaves the fight preset's choice.
	MythicSimRotation string `json:"mythicsimRotation,omitempty"`
	Note              string `json:"note,omitempty"`
}

type Pet struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// The name each engine uses; empty means that engine cannot simulate this pet.
	WoWSims   string `json:"wowsims,omitempty"`
	MythicSim string `json:"mythicsim,omitempty"`
}

type Catalog struct {
	Note  string             `json:"note,omitempty"`
	Pets  map[string][]Pet   `json:"pets"`  // by class file: HUNTER, WARLOCK
	Specs map[string][]Entry `json:"specs"` // by spec key: survival_hunter
}

func Load(path string) (*Catalog, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Catalog{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for key, list := range c.Specs {
		defaults := 0
		seen := map[string]bool{}
		for _, e := range list {
			if e.ID == "" || seen[e.ID] {
				return nil, fmt.Errorf("%s: %s has an empty or repeated playstyle id %q", path, key, e.ID)
			}
			seen[e.ID] = true
			if e.Default {
				defaults++
			}
		}
		if defaults != 1 {
			return nil, fmt.Errorf("%s: %s must have exactly one default playstyle, has %d", path, key, defaults)
		}
	}
	return c, nil
}

// LoadBeside loads presets/playstyles.json given a folder inside presets (presets/wowsims). A missing file gives
// a nil catalog, which resolves every spec to its plain template.
func LoadBeside(templateDir string) *Catalog {
	c, err := Load(filepath.Join(filepath.Dir(filepath.Clean(templateDir)), "playstyles.json"))
	if err != nil {
		return nil
	}
	return c
}

// Resolve returns the playstyle for a spec. An empty id is the spec's default. An id the list does not hold falls
// back to the default with a warning, so an old choice never stops a simulation.
func (c *Catalog) Resolve(specKey, id string) (Entry, string) {
	plain := Entry{ID: "default", Default: true, WoWSims: specKey, MythicSim: specKey}
	if c == nil {
		return plain, ""
	}
	list := c.Specs[specKey]
	if len(list) == 0 {
		return plain, ""
	}
	var def Entry
	for _, e := range list {
		if e.Default {
			def = e
		}
		if id != "" && e.ID == id {
			return e, ""
		}
	}
	if id != "" {
		return def, fmt.Sprintf("the chosen playstyle %q is not known for %s; simulated as %s", id, strings.ReplaceAll(specKey, "_", " "), def.Label)
	}
	return def, ""
}

// Pet returns the pet of a class by id, case-insensitively.
func (c *Catalog) Pet(classFile, id string) (Pet, bool) {
	if c == nil {
		return Pet{}, false
	}
	for _, p := range c.Pets[strings.ToUpper(classFile)] {
		if strings.EqualFold(p.ID, id) {
			return p, true
		}
	}
	return Pet{}, false
}
