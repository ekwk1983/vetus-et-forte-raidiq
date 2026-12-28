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
	"raidiq/internal/engine/mythicsim"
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

const mythicPresets = "../../presets/mythicsim/"

type mythicVariant struct {
	ID, Template, Rotation, Label, Talents, Pet string
	Default                                     bool
}

func mythicVariants(t *testing.T) map[string][]mythicVariant {
	t.Helper()
	data, err := os.ReadFile(mythicPresets + "variants.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct{ Specs map[string][]mythicVariant }
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v.Specs
}

// asTemplate is an engine whose template for key is the given request. The
// engine looks a template up by spec key, so it gets a folder of its own.
func asTemplate(t *testing.T, m *mythicsim.Engine, key, rotation string, request []byte) *mythicsim.Engine {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "rotations"), 0o755); err != nil {
		t.Fatal(err)
	}
	name := "rotations/" + key + "." + rotation + ".apl.json"
	apl, err := os.ReadFile(mythicPresets + name)
	if err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string][]byte{name: apl, key + ".request.json": request} {
		if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return mythicsim.New(m.Binary, dir)
}

// Every playstyle must run on its own template, rotation and talents. The gear
// stays the default playstyle's, so the DPS says nothing about how good it is.
func TestMythicSimEveryVariant(t *testing.T) {
	m := mythic(t)
	db := gamedata.Load()
	all := mythicVariants(t)
	if len(all) != len(mythicSpecs) {
		t.Errorf("variants.json has %d specs, want %d", len(all), len(mythicSpecs))
	}
	var table []string
	for _, spec := range mythicSpecs {
		key := mythicKey(spec)
		if len(all[key]) == 0 || !all[key][0].Default || all[key][0].Template != key {
			t.Errorf("%s: the first playstyle must be the default template", key)
		}
		for _, v := range all[key] {
			t.Run(key+"/"+v.ID, func(t *testing.T) {
				request, err := os.ReadFile(mythicPresets + v.Template + ".request.json")
				if err != nil {
					t.Fatal(err)
				}
				s, _ := specSnapshot(t, spec, db)
				talents := v.Talents
				if talents == "" { // none published that the engine still takes
					talents = s.ActiveProfile().Talents.String
				}
				for strings.Count(talents, "-") < 2 {
					talents += "-"
				}
				s.ActiveProfile().Talents.String = talents
				p := genericPreset(t)
				p.MythicSimRotation = v.Rotation
				e := asTemplate(t, m, key, v.Rotation, request)
				req := engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 500}
				a, err := e.Simulate(context.Background(), req)
				if err != nil {
					table = append(table, fmt.Sprintf("%-22s %-24s %v", key, v.ID, err))
					t.Fatal(err)
				}
				b, err := e.Simulate(context.Background(), req)
				if err != nil {
					t.Fatal(err)
				}
				if a.DPS <= 0 || a.Iterations != 500 || a.DPS != b.DPS || a.StdDev != b.StdDev {
					t.Errorf("not real or not repeatable: %+v vs %+v", a, b)
				}
				table = append(table, fmt.Sprintf("%-22s %-24s %-24s %8.1f DPS", key, v.ID, v.Rotation, a.DPS))
			})
		}
	}
	t.Logf("every playstyle, 240 s single target, 500 iterations, default gear:\n%s", strings.Join(table, "\n"))
}

// The pet the player chose must reach the engine and change the result.
func TestMythicSimApplyPet(t *testing.T) {
	m := mythic(t)
	db := gamedata.Load()
	type pick struct {
		pet        string
		sacrificed bool
	}
	run := func(spec [2]string, c pick) float64 {
		t.Helper()
		key := mythicKey(spec)
		data, err := os.ReadFile(mythicPresets + key + ".request.json")
		if err != nil {
			t.Fatal(err)
		}
		var root map[string]any
		if err := json.Unmarshal(data, &root); err != nil {
			t.Fatal(err)
		}
		player := root["raid"].(map[string]any)["parties"].([]any)[0].(map[string]any)["players"].([]any)[0].(map[string]any)
		warning, err := mythicsim.ApplyPet(player, c.pet, c.sacrificed)
		if err != nil {
			t.Fatal(err)
		}
		if data, err = json.Marshal(root); err != nil {
			t.Fatal(err)
		}
		s, _ := specSnapshot(t, spec, db)
		res, err := asTemplate(t, m, key, "default", data).Simulate(context.Background(),
			engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: genericPreset(t), Iterations: 500})
		if err != nil {
			t.Fatalf("%s %+v: %v", key, c, err)
		}
		t.Logf("%-22s %-12q sacrificed=%-5v %8.1f DPS  %s", key, c.pet, c.sacrificed, res.DPS, warning)
		return res.DPS
	}

	bm := [2]string{"beast_mastery", "HUNTER"}
	cat, none := run(bm, pick{"", false}), run(bm, pick{"none", false})
	if run(bm, pick{"cat", false}) != cat {
		t.Error("the template's own pet by name must give the template's result")
	}
	if none >= cat {
		t.Errorf("no pet: %.1f DPS, Cat: %.1f", none, cat)
	}
	for _, pet := range mythicsim.HunterPets[2:] {
		if dps := run(bm, pick{pet, false}); dps <= none || dps == cat {
			t.Errorf("%s: %.1f DPS, no pet %.1f, Cat %.1f", pet, dps, none, cat)
		}
	}

	affliction := [2]string{"affliction", "WARLOCK"}
	seen := map[float64]string{}
	for _, c := range []pick{{"none", false}, {"Imp", false}, {"Voidwalker", false}, {"Succubus", false}, {"Felhunter", false}} {
		dps := run(affliction, c)
		if other, ok := seen[dps]; ok {
			t.Errorf("%s and %s give the same %.1f DPS", c.pet, other, dps)
		}
		seen[dps] = c.pet
	}
	// Demonology has Demonic Pact; sacrificing instead takes the demon away.
	demonology := [2]string{"demonology", "WARLOCK"}
	if out, gone := run(demonology, pick{"Succubus", false}), run(demonology, pick{"Succubus", true}); out == gone {
		t.Error("sacrificing the demon changes nothing")
	}
	run(demonology, pick{"Imp", false})

	for _, pet := range []string{"Felguard", "Cat"} {
		if _, err := mythicsim.ApplyPet(map[string]any{"warlock": map[string]any{"options": map[string]any{"classOptions": map[string]any{}}}}, pet, false); err == nil {
			t.Errorf("a warlock's %s must be refused", pet)
		}
	}
	if _, err := mythicsim.ApplyPet(map[string]any{}, "Cat", false); err == nil {
		t.Error("a class without a pet must be refused")
	}
}
