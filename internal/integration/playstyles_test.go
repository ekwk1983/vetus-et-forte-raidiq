//go:build with_db

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/playstyle"
	"raidiq/internal/snapshot"
)

func fixture(t *testing.T, key string) *snapshot.Snapshot {
	t.Helper()
	data, err := os.ReadFile("../../testdata/specs/" + key + ".raidiq.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestEveryPlaystyleOnBothEngines takes each playstyle a player can pick, the way the companion gets it (in the
// snapshot's preferences), and runs it on both engines. WoWSims must simulate every one; MythicSim must simulate
// the ones the list pairs and say "unsupported" for the rest, never a number from another playstyle.
func TestEveryPlaystyleOnBothEngines(t *testing.T) {
	const iterations = 1000
	cat, err := playstyle.Load("../../presets/playstyles.json")
	if err != nil {
		t.Fatal(err)
	}
	ws, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	if ws.Playstyles == nil {
		t.Fatal("the engine did not load the playstyle list")
	}
	ms := mythic(t)
	keys := make([]string, 0, len(cat.Specs))
	for k := range cat.Specs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != len(damageSpecs) {
		t.Errorf("%d specs in the playstyle list, %d damage specs", len(keys), len(damageSpecs))
	}
	var table strings.Builder
	for _, key := range keys {
		standard := map[string]float64{}
		for _, style := range cat.Specs[key] {
			t.Run(key+"/"+style.ID, func(t *testing.T) {
				s := fixture(t, key)
				if !style.Default {
					s.Preferences = &snapshot.Preferences{Playstyle: style.ID}
				}
				p := specPreset(t, key)
				req := engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: iterations}
				a, err := ws.Simulate(context.Background(), req)
				if err != nil {
					t.Fatalf("WoWSims: %v", err)
				}
				if a.DPS <= 0 {
					t.Fatalf("WoWSims DPS %.1f", a.DPS)
				}
				line := fmt.Sprintf("%-22s %-14s WoWSims %7.1f", key, style.ID, a.DPS)
				b, err := ms.Simulate(context.Background(), req)
				var unsupported *engine.UnsupportedError
				switch {
				case style.MythicSim == "":
					if !errors.As(err, &unsupported) {
						t.Errorf("MythicSim has no setup for this playstyle and must say so, got %v %v", b, err)
					}
					line += "  MythicSim   (none)"
				case err != nil:
					t.Fatalf("MythicSim: %v", err)
				default:
					if b.DPS <= 0 {
						t.Fatalf("MythicSim DPS %.1f", b.DPS)
					}
					line += fmt.Sprintf("  MythicSim %7.1f (%+5.1f%%)", b.DPS, (b.DPS/a.DPS-1)*100)
				}
				if style.Default {
					standard["ws"] = a.DPS
				} else if a.DPS == standard["ws"] {
					t.Errorf("WoWSims gives the standard playstyle's number: the choice had no effect")
				}
				fmt.Fprintf(&table, "%s   %s\n", line, style.Label)
			})
		}
	}
	t.Logf("%d iterations, fixture gear (it may not suit a playstyle)\n%s", iterations, table.String())
}

// TestChosenPetReachesBothEngines: a pet picked in the addon changes the result on both engines, a pet only one
// engine knows makes the other say so, and an unknown playstyle falls back with a warning.
func TestChosenPetReachesBothEngines(t *testing.T) {
	ws, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	ms := mythic(t)
	run := func(e engine.Engine, key string, prefs *snapshot.Preferences) (*engine.Result, error) {
		s := fixture(t, key)
		s.Preferences = prefs
		return e.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: specPreset(t, key), Iterations: 1000})
	}
	for _, c := range []struct {
		key   string
		prefs snapshot.Preferences
	}{
		{"beast_mastery_hunter", snapshot.Preferences{Pet: "none"}},
		{"beast_mastery_hunter", snapshot.Preferences{Pet: "Wolf"}},
		{"destruction_warlock", snapshot.Preferences{Pet: "Felhunter"}},
		// "none" is not tried for the warlock: the MythicSim Destruction setup sacrifices its demon, which these
		// talents do not allow, so it already has none out and the number rightly stays the same.
	} {
		for _, e := range []engine.Engine{ws, ms} {
			base, err := run(e, c.key, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := run(e, c.key, &c.prefs)
			if err != nil {
				t.Errorf("%s %s pet %s: %v", e.ID(), c.key, c.prefs.Pet, err)
				continue
			}
			if got.DPS == base.DPS {
				t.Errorf("%s %s: pet %s gives the same %.1f as the template's pet", e.ID(), c.key, c.prefs.Pet, got.DPS)
			}
			t.Logf("%-10s %-22s template pet %7.1f, %-9s %7.1f", e.ID(), c.key, base.DPS, c.prefs.Pet, got.DPS)
		}
	}
	// A pet only WoWSims names.
	if _, err := run(ws, "beast_mastery_hunter", &snapshot.Preferences{Pet: "Fox"}); err != nil {
		t.Errorf("WoWSims with a Fox: %v", err)
	}
	var unsupported *engine.UnsupportedError
	if _, err := run(ms, "beast_mastery_hunter", &snapshot.Preferences{Pet: "Fox"}); !errors.As(err, &unsupported) {
		t.Errorf("MythicSim does not know a Fox and must say so, got %v", err)
	}
	// An old or mistyped playstyle id never stops a simulation.
	r, err := run(ws, "fire_mage", &snapshot.Preferences{Playstyle: "gone"})
	if err != nil || !strings.Contains(strings.Join(r.Warnings, " "), "not known") {
		t.Errorf("unknown playstyle: %v %v", r, err)
	}
}
