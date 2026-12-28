//go:build with_db

package integration

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/snapshot"
)

// specPreset is the fight preset the companion picks for a spec: its own file under by-spec, else the plain one.
func specPreset(t *testing.T, key string) *preset.Preset {
	t.Helper()
	p, err := preset.Load("../../presets/encounters/by-spec/" + key + ".json")
	if err != nil {
		if p, err = preset.Load("../../presets/encounters/raid-st-4min.json"); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// TestAllDamageSpecsBothEngines puts the two engines side by side for every damage spec, with the preset the
// companion uses: the baseline of each, and what each says about the same weaker weapon. The engines model a
// spec with their own defaults, so the baselines may differ; what must hold is that both give a result and that
// they agree a clearly weaker weapon is weaker. The table is the record of how far apart they are.
func TestAllDamageSpecsBothEngines(t *testing.T) {
	const iterations = 2000
	ws, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	ms := mythic(t)
	db := gamedata.Load()
	var table strings.Builder
	for _, key := range damageSpecs {
		t.Run(key, func(t *testing.T) {
			data, err := os.ReadFile("../../testdata/specs/" + key + ".raidiq.json")
			if err != nil {
				t.Fatal(err)
			}
			s, err := snapshot.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			p := specPreset(t, key)
			prof := s.ActiveProfile()
			slot := "mainHand"
			if s.Character.Class.File == "HUNTER" {
				slot = "ranged"
			}
			other := otherWeapon(t, db, s, prof.Loadout()[slot].ItemID)
			swapped := prof.Loadout()
			w := swapped[slot]
			w.ItemID, w.Name, w.SuffixID = other.Id, other.Name, 0
			swapped[slot] = w
			var base, delta [2]float64
			for i, e := range []engine.Engine{ws, ms} {
				a, err := e.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: prof.Loadout(), Preset: p, Iterations: iterations})
				if err != nil {
					t.Fatalf("%s: %v", e.ID(), err)
				}
				b, err := e.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: swapped, Preset: p, Iterations: iterations})
				if err != nil {
					t.Fatalf("%s with %s: %v", e.ID(), other.Name, err)
				}
				base[i], delta[i] = a.DPS, (b.DPS/a.DPS-1)*100
			}
			if delta[0] >= 0 || delta[1] >= 0 {
				t.Errorf("%s (weaker) in place of %s: WoWSims %+.2f%%, MythicSim %+.2f%%", other.Name, prof.Loadout()[slot].Name, delta[0], delta[1])
			}
			fmt.Fprintf(&table, "%-22s WoWSims %7.1f  MythicSim %7.1f  (%+5.1f%%)   weaker weapon: %+6.2f%% / %+6.2f%%   %s\n",
				key, base[0], base[1], (base[1]/base[0]-1)*100, delta[0], delta[1], p.ID)
		})
	}
	t.Logf("%d iterations\n%s", iterations, table.String())
}
