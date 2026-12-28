//go:build with_db

package integration

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/snapshot"
)

// Every damage spec the addon can report.
var damageSpecs = []string{
	"balance_druid", "feral_druid", "beast_mastery_hunter", "marksman_hunter", "survival_hunter",
	"arcane_mage", "fire_mage", "frost_mage", "retribution_paladin", "shadow_priest",
	"assassination_rogue", "combat_rogue", "subtlety_rogue", "elemental_shaman", "enhancement_shaman",
	"affliction_warlock", "demonology_warlock", "destruction_warlock", "arms_warrior", "fury_warrior",
}

// TestAllDamageSpecsWoWSims runs the synthetic fixture of every damage spec
// (tools/mkwowsims writes them) and checks that the engine gives a number,
// gives the same one again, and gives another one for another weapon.
func TestAllDamageSpecsWoWSims(t *testing.T) {
	const iterations = 1000
	e, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	p, err := preset.Load("../../presets/encounters/raid-st-4min.json")
	if err != nil {
		t.Fatal(err)
	}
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
			prof := s.ActiveProfile()
			if got := wowsims.SpecKey(s.Character.Class.File, prof.Spec); got != key {
				t.Fatalf("the fixture is for %s", got)
			}
			run := func(l snapshot.Loadout) *engine.Result {
				t.Helper()
				r, err := e.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: l, Preset: p, Iterations: iterations})
				if err != nil {
					t.Fatal(err)
				}
				return r
			}
			base := run(prof.Loadout())
			if base.DPS <= 0 {
				t.Fatalf("DPS is %.2f", base.DPS)
			}
			if again := run(prof.Loadout()); again.DPS != base.DPS {
				t.Errorf("the same seed gave %.6f, then %.6f", base.DPS, again.DPS)
			}

			// A hunter's weapon is the ranged one.
			slot := "mainHand"
			if s.Character.Class.File == "HUNTER" {
				slot = "ranged"
			}
			other := otherWeapon(t, db, s, prof.Loadout()[slot].ItemID)
			swapped := prof.Loadout()
			w := swapped[slot]
			w.ItemID, w.Name, w.SuffixID = other.Id, other.Name, 0
			swapped[slot] = w
			sw := run(swapped)
			if sw.DPS == base.DPS {
				t.Errorf("%s in place of %s changed nothing", other.Name, prof.Loadout()[slot].Name)
			}
			for _, warning := range base.Warnings {
				t.Errorf("engine warning: %s", warning)
			}
			fmt.Fprintf(&table, "%-22s %8.1f DPS (+-%.1f)   with %s: %.1f (%+.1f%%)\n",
				key, base.DPS, base.StdErr, other.Name, sw.DPS, (sw.DPS/base.DPS-1)*100)
		})
	}
	t.Logf("WoWSims, %d iterations, preset %s\n%s", iterations, p.ID, table.String())
}

// otherWeapon is the best weapon of the same kind at least 10 item levels
// below the worn one, so only the item differs and never the fighting style.
func otherWeapon(t *testing.T, db *gamedata.DB, s *snapshot.Snapshot, worn int32) *proto.UIItem {
	t.Helper()
	a := db.Item(worn)
	class := proto.Class(proto.Class_value["Class"+s.Character.Class.File[:1]+strings.ToLower(s.Character.Class.File[1:])])
	var fits []*proto.UIItem
	db.Items(func(b *proto.UIItem) {
		usable, _ := gamedata.UsableBy(b, class, s.Character.Level)
		if usable && b.Type == a.Type && b.WeaponType == a.WeaponType && b.HandType == a.HandType &&
			b.RangedWeaponType == a.RangedWeaponType && db.Ilvl(b) <= db.Ilvl(a)-10 {
			fits = append(fits, b)
		}
	})
	if len(fits) == 0 {
		t.Fatalf("no other weapon like %s", a.Name)
	}
	return slices.MaxFunc(fits, func(x, y *proto.UIItem) int {
		if d := db.Ilvl(x) - db.Ilvl(y); d != 0 {
			return int(d)
		}
		return int(y.Id - x.Id)
	})
}
