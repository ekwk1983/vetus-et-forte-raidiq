//go:build with_db

package integration

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/recommend"
	"raidiq/internal/snapshot"
)

// TestAllDamageSpecsUpgradeRun does for every damage spec what the companion does for a player: every drop of a
// raid is offered as a candidate, the ones the class cannot use are skipped with a reason, and the rest come back
// with a real result per slot. It checks the flow for each class's own gear shape (two weapons, a ranged weapon,
// a shield or off-hand), not any number.
func TestAllDamageSpecsUpgradeRun(t *testing.T) {
	e, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	p, err := preset.Load("../../presets/encounters/raid-st-4min.json")
	if err != nil {
		t.Fatal(err)
	}
	p.Iterations.Screen, p.Iterations.Refine = 300, 300 // the flow is under test, not the precision
	db := gamedata.Load()
	zone := db.ZoneID("The Barrow Deeps")
	if zone == 0 {
		t.Fatal("no zone The Barrow Deeps in the game data")
	}
	var drops []int32
	db.Items(func(it *gamedata.Item) {
		for _, src := range db.Sources(it) {
			if src.ZoneID == zone {
				drops = append(drops, it.Id)
				return
			}
		}
	})
	sort.Slice(drops, func(i, j int) bool { return drops[i] < drops[j] })
	if len(drops) < 50 {
		t.Fatalf("only %d drops found", len(drops))
	}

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
			rep, err := recommend.Run(context.Background(), recommend.Input{Snapshot: s, Preset: p, DB: db, Candidates: drops, Engines: []engine.Engine{e}})
			if err != nil {
				t.Fatal(err)
			}
			if len(rep.Recommendations)+len(rep.Skipped) < len(drops) {
				t.Errorf("%d drops offered, %d answered and %d skipped: some vanished", len(drops), len(rep.Recommendations), len(rep.Skipped))
			}
			slots := map[string]int{}
			up, failed := 0, 0
			for _, r := range rep.Recommendations {
				slots[r.Slot]++
				ok := false
				for _, o := range r.Engines {
					if o.Engine == "wowsims" && o.Status == "ok" {
						ok = true
					}
				}
				if !ok {
					failed++
					if failed <= 3 {
						t.Logf("no result for %s (%s): %+v", r.Name, r.Slot, r.Engines)
					}
				}
				if r.Direction == "upgrade" {
					up++
				}
				if r.Explanation == "" {
					t.Errorf("%s has no explanation", r.Name)
				}
			}
			if len(rep.Recommendations) < 15 {
				t.Errorf("only %d of %d raid drops were simulated", len(rep.Recommendations), len(drops))
			}
			if failed > 0 {
				t.Errorf("%d candidates came back without a result", failed)
			}
			weapon := slots["mainHand"] + slots["offHand"] + slots["ranged"]
			if weapon == 0 {
				t.Errorf("no weapon, off-hand or ranged candidate was simulated: %v", slots)
			}
			var names []string
			for k, n := range slots {
				names = append(names, fmt.Sprintf("%s %d", k, n))
			}
			sort.Strings(names)
			fmt.Fprintf(&table, "%-22s %3d simulated, %3d skipped, %2d upgrades | %s\n", key, len(rep.Recommendations), len(rep.Skipped), up, strings.Join(names, ", "))
		})
	}
	t.Logf("\n%s", table.String())
}
