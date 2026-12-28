//go:build with_db

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/preset"
	"raidiq/internal/snapshot"
)

type wowsimsBuilds struct {
	Builds map[string][]struct {
		ID, Template, Label, Talents, Pet string
		PetSacrificed, Default            bool
		SameAsDefault                     bool
	}
	Pets map[string][]string
}

func loadBuilds(t *testing.T) (*wowsims.Engine, *preset.Preset, *wowsimsBuilds) {
	t.Helper()
	e, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	// These tests check the project's builds themselves, by template name; the player-facing pairing
	// (presets/playstyles.json) is checked in playstyles_test.go.
	e.Playstyles = nil
	p, err := preset.Load("../../presets/encounters/raid-st-4min.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../presets/wowsims/builds.json")
	if err != nil {
		t.Fatal(err)
	}
	b := &wowsimsBuilds{}
	if err := json.Unmarshal(data, b); err != nil {
		t.Fatal(err)
	}
	return e, p, b
}

func specFixture(t *testing.T, key string) *snapshot.Snapshot {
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

// TestAllBuildsWoWSims runs every template that is not a spec's default, on
// the spec's fixture with the build's own talents. The gear may not suit the
// build: the check is that it simulates, repeats and deals damage.
func TestAllBuildsWoWSims(t *testing.T) {
	e, p, list := loadBuilds(t)
	listed := map[string]bool{}
	var keys []string
	for key := range list.Builds {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) != len(damageSpecs) {
		t.Errorf("builds.json lists %d specs, want %d", len(keys), len(damageSpecs))
	}
	var table strings.Builder
	for _, key := range keys {
		for _, b := range list.Builds[key] {
			listed[b.Template] = true
			if !e.Supports(b.Template) {
				t.Errorf("template %s is not loaded", b.Template)
				continue
			}
			if b.Default {
				continue
			}
			t.Run(b.Template, func(t *testing.T) {
				s := specFixture(t, key)
				prof := s.ActiveProfile()
				prof.Talents.String = b.Talents
				for strings.Count(prof.Talents.String, "-") < 2 {
					prof.Talents.String += "-"
				}
				req := engine.Request{Snapshot: s, Loadout: prof.Loadout(), Preset: p, Iterations: 500}
				run := func() float64 {
					t.Helper()
					r, err := e.Simulate(context.Background(), req)
					if err != nil {
						t.Fatal(err)
					}
					return r.DPS
				}
				std := run() // the default template, same talents and gear
				// The template's key is spec_class, so this names the build's template to the engine.
				s.Character.Class.File += "@" + b.ID
				dps := run()
				if dps <= 0 {
					t.Fatalf("DPS is %.2f", dps)
				}
				if again := run(); again != dps {
					t.Errorf("the same seed gave %.6f, then %.6f", dps, again)
				}
				if (std == dps) != b.SameAsDefault {
					t.Errorf("default template %.4f, build %.4f, but sameAsDefault is %v", std, dps, b.SameAsDefault)
				}
				fmt.Fprintf(&table, "%-36s %-24s %8.1f DPS   default template, same talents: %.1f\n", b.Template, b.Label, dps, std)
			})
		}
	}
	for _, key := range e.Specs() {
		if !listed[key] {
			t.Errorf("template %s is not in builds.json", key)
		}
	}
	t.Logf("WoWSims, 500 iterations\n%s", table.String())
}

// TestApplyPet checks that the pet choice reaches the engine.
func TestApplyPet(t *testing.T) {
	e, p, list := loadBuilds(t)
	player := func(key string) (*proto.RaidSimRequest, *proto.Player) {
		t.Helper()
		s := specFixture(t, key)
		r, _, err := e.BuildRequest(engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 500})
		if err != nil {
			t.Fatal(err)
		}
		return r, r.Raid.Parties[0].Players[0]
	}
	run := func(key, pet string, sacrificed bool) float64 {
		t.Helper()
		r, pl := player(key)
		warning, err := wowsims.ApplyPet(pl, pet, sacrificed)
		if err != nil {
			t.Fatalf("%s %s: %v", key, pet, err)
		}
		res := core.RunRaidSimConcurrent(r)
		if res.GetError() != nil {
			t.Fatalf("%s %s: %s", key, pet, res.Error.Message)
		}
		dps := res.RaidMetrics.Parties[0].Players[0].Dps.Avg
		t.Logf("%-22s pet %-12q sacrificed %-5v %8.1f DPS   %s", key, pet, sacrificed, dps, warning)
		return dps
	}

	for key, class := range map[string]string{"beast_mastery_hunter": "HUNTER", "destruction_warlock": "WARLOCK"} {
		own := run(key, "", false)
		none := run(key, "none", false)
		if none >= own {
			t.Errorf("%s: no pet gives %.1f, the template's pet %.1f", key, none, own)
		}
		seen := map[float64]string{none: "none"}
		for _, pet := range list.Pets[class] {
			dps := run(key, pet, false)
			if dps <= none {
				t.Errorf("%s: %s adds nothing", key, pet)
			}
			seen[dps] = pet
		}
		if len(seen) < 3 {
			t.Errorf("%s: all pets give the same result", key)
		}
	}

	// builds.json states each template's pet in ApplyPet's terms, so applying it changes nothing.
	for _, key := range damageSpecs {
		b := list.Builds[key][0]
		if b.Pet != "" {
			if own, set := run(key, "", false), run(key, b.Pet, b.PetSacrificed); own != set {
				t.Errorf("%s: the template gives %.4f, its own pet %s %.4f", key, own, b.Pet, set)
			}
		}
	}
	// A sacrifice changes the result where the talents have it.
	if out, gone := run("affliction_warlock", "Succubus", false), run("affliction_warlock", "Succubus", true); out == gone {
		t.Error("sacrificing the Succubus changed nothing")
	}
	run("demonology_warlock", "Imp", true)
	run("demonology_warlock", "Felhunter", true)

	_, hunter := player("beast_mastery_hunter")
	_, warlock := player("destruction_warlock")
	_, mage := player("fire_mage")
	for _, c := range []struct {
		p   *proto.Player
		pet string
	}{{hunter, "Imp"}, {hunter, "PetNone"}, {warlock, "Cat"}, {warlock, "NoSummon"}, {mage, "Imp"}} {
		if _, err := wowsims.ApplyPet(c.p, c.pet, false); err == nil {
			t.Errorf("%s with pet %q is no error", c.p.Class, c.pet)
		}
	}
	if _, err := wowsims.ApplyPet(mage, "none", false); err != nil {
		t.Errorf("a mage with no pet: %v", err)
	}
	if w, err := wowsims.ApplyPet(warlock, "Imp", true); err != nil || w == "" {
		t.Errorf("a sacrifice without the talent gave warning %q, error %v", w, err)
	}
}
