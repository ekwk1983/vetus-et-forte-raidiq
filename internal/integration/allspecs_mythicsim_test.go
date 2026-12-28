//go:build with_db

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/snapshot"
)

// mythicSpecs is every damage spec, by RaidIQ's spec name and class file.
var mythicSpecs = [][2]string{
	{"balance", "DRUID"}, {"feral", "DRUID"},
	{"beast_mastery", "HUNTER"}, {"marksman", "HUNTER"}, {"survival", "HUNTER"},
	{"arcane", "MAGE"}, {"fire", "MAGE"}, {"frost", "MAGE"},
	{"retribution", "PALADIN"},
	{"shadow", "PRIEST"},
	{"assassination", "ROGUE"}, {"combat", "ROGUE"}, {"subtlety", "ROGUE"},
	{"elemental", "SHAMAN"}, {"enhancement", "SHAMAN"},
	{"affliction", "WARLOCK"}, {"demonology", "WARLOCK"}, {"destruction", "WARLOCK"},
	{"arms", "WARRIOR"}, {"fury", "WARRIOR"},
}

func mythicKey(spec [2]string) string { return spec[0] + "_" + strings.ToLower(spec[1]) }

func genericPreset(t *testing.T) *preset.Preset {
	t.Helper()
	p, err := preset.Load("../../presets/encounters/raid-st-4min.json")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// templateSnapshot is a SYNTHETIC character: the race, talents and gear of the
// request template's own player, as if the addon had exported them.
func templateSnapshot(t *testing.T, spec [2]string, db *gamedata.DB) *snapshot.Snapshot {
	t.Helper()
	data, err := os.ReadFile("../../presets/mythicsim/" + mythicKey(spec) + ".request.json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Raid struct {
			Parties []struct {
				Players []struct {
					Race          string
					TalentsString string
					Equipment     struct {
						Items []struct {
							ID           int32
							Enchant      int32
							RandomSuffix int32
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	p := r.Raid.Parties[0].Players[0]
	gear := map[string]snapshot.Item{}
	for _, it := range p.Equipment.Items {
		if it.ID == 0 {
			continue
		}
		ui := db.Item(it.ID)
		if ui == nil {
			t.Fatalf("template item %d is not in the item database", it.ID)
		}
		placed := false
		for _, slot := range gamedata.SlotsFor(ui) {
			if _, taken := gear[slot]; !taken {
				gear[slot] = snapshot.Item{ItemID: it.ID, EnchantID: it.Enchant, SuffixID: it.RandomSuffix}
				placed = true
				break
			}
		}
		if !placed {
			t.Fatalf("no free slot for template item %d", it.ID)
		}
	}
	talents := p.TalentsString
	for strings.Count(talents, "-") < 2 { // the application may leave empty last trees out
		talents += "-"
	}
	s := &snapshot.Snapshot{
		Schema: snapshot.SchemaName, SchemaVersion: snapshot.SchemaVersion, Source: "synthetic",
		Client: snapshot.Client{Flavor: "forever"},
		Character: snapshot.Character{Name: "Synthetic", Realm: "Synthetic", Level: 60,
			Race: snapshot.Race{Name: strings.TrimPrefix(p.Race, "Race")}, Class: snapshot.Class{File: spec[1]}},
		Profiles: []snapshot.Profile{{ID: "active", Active: true, Spec: spec[0],
			Talents: snapshot.Talents{String: talents}, Equipment: gear}},
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	return s
}

// specSnapshot is the synthetic fixture both engines are tested with, or,
// without one, the template's own character. The second value says which.
func specSnapshot(t *testing.T, spec [2]string, db *gamedata.DB) (*snapshot.Snapshot, string) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/specs/" + mythicKey(spec) + ".raidiq.json")
	if err != nil {
		return templateSnapshot(t, spec, db), "template"
	}
	s, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if s.ActiveProfile().Spec != spec[0] || s.Character.Class.File != spec[1] {
		t.Fatalf("the fixture of %s is a %s %s", mythicKey(spec), s.ActiveProfile().Spec, s.Character.Class.File)
	}
	return s, "fixture"
}

// Every damage spec must give a real, repeatable number.
func TestMythicSimEveryDamageSpec(t *testing.T) {
	m := mythic(t)
	p := genericPreset(t)
	db := gamedata.Load()
	var table []string
	for _, spec := range mythicSpecs {
		key := mythicKey(spec)
		t.Run(key, func(t *testing.T) {
			s, source := specSnapshot(t, spec, db)
			req := engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 1000}
			a, err := m.Simulate(context.Background(), req)
			if err != nil {
				table = append(table, fmt.Sprintf("%-22s %-9s %v", key, source, err))
				t.Fatal(err)
			}
			b, err := m.Simulate(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if a.DPS <= 0 || a.Iterations != 1000 || a.DPS != b.DPS || a.StdDev != b.StdDev {
				t.Errorf("not real or not repeatable: %+v vs %+v", a, b)
			}
			table = append(table, fmt.Sprintf("%-22s %-9s %8.1f DPS  %s", key, source, a.DPS, strings.Join(a.Warnings, "; ")))
		})
	}
	t.Logf("MythicSim, 240 s single target, 1000 iterations, synthetic characters:\n%s", strings.Join(table, "\n"))
}

// Every rotation shipped must run for its spec's synthetic character, or be
// refused as unsupported: never fail in another way.
func TestMythicSimEveryRotation(t *testing.T) {
	m := mythic(t)
	db := gamedata.Load()
	var table []string
	for _, spec := range mythicSpecs {
		key := mythicKey(spec)
		s, _ := specSnapshot(t, spec, db)
		files, err := filepath.Glob("../../presets/mythicsim/rotations/" + key + ".*.apl.json")
		if err != nil || len(files) == 0 {
			t.Fatalf("%s has no rotations (%v)", key, err)
		}
		sort.Strings(files)
		for _, f := range files {
			p := genericPreset(t)
			p.MythicSimRotation = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), key+"."), ".apl.json")
			res, err := m.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 100})
			var unsupported *engine.UnsupportedError
			switch {
			case errors.As(err, &unsupported):
				table = append(table, fmt.Sprintf("%-22s %-30s refused: %v", key, p.MythicSimRotation, err))
			case err != nil:
				t.Errorf("%s %s: %v", key, p.MythicSimRotation, err)
			default:
				table = append(table, fmt.Sprintf("%-22s %-30s %8.1f DPS", key, p.MythicSimRotation, res.DPS))
			}
		}
	}
	t.Logf("every rotation, 100 iterations:\n%s", strings.Join(table, "\n"))
}
