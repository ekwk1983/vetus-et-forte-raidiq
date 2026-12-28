//go:build with_db

package integration

import (
	"context"
	"testing"

	"raidiq/internal/engine"
)

// A piece's set-less copy must be the same item in every other way: on a
// slot that holds no set piece the result equals the baseline exactly (same
// seed), and on a Soulforge slot it is lower, because the 6-piece is lost.
func TestSetlessCopyIsolatesTheSetBonus(t *testing.T) {
	s, p, e, db := setup(t)
	base := s.ActiveProfile().Loadout()
	req := engine.Request{Snapshot: s, Loadout: base, Preset: p, Iterations: 2000}
	b, err := e.Simulate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	var plain, set string
	for slot, it := range base {
		if db.Item(it.ItemID).SetName == "" {
			if plain == "" && (slot == "neck" || slot == "back") {
				plain = slot
			}
		} else if set == "" || slot == "chest" {
			set = slot
		}
	}
	if plain == "" || set == "" {
		t.Fatalf("fixture needs a plain slot and a set slot, got %q and %q", plain, set)
	}
	same, err := e.SimulateSetless(context.Background(), req, plain)
	if err != nil {
		t.Fatal(err)
	}
	if same.DPS != b.DPS {
		t.Errorf("%s: set-less copy of a non-set item gave %.4f, baseline %.4f; the copy is not identical", plain, same.DPS, b.DPS)
	}
	less, err := e.SimulateSetless(context.Background(), req, set)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("baseline %.2f; %s without its set %.2f (%.2f%%)", b.DPS, set, less.DPS, (less.DPS-b.DPS)/b.DPS*100)
	if less.DPS >= b.DPS {
		t.Errorf("%s: losing the set bonus did not lower DPS (%.2f vs %.2f)", set, less.DPS, b.DPS)
	}
}
