//go:build with_db

// Integration tests against the real WoWSims engine and database. They check
// behaviour (real numbers come back, sets are read from set IDs, runs repeat),
// never a hard-coded DPS value.
package integration

import (
	"context"
	"os"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/mythicsim"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/recommend"
	"raidiq/internal/sets"
	"raidiq/internal/snapshot"
)

func setup(t *testing.T) (*snapshot.Snapshot, *preset.Preset, *wowsims.Engine, *gamedata.DB) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/waza/waza.raidiq.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	p, err := preset.Load("../../presets/encounters/raid-st-4min-external-judgements.json")
	if err != nil {
		t.Fatal(err)
	}
	p.Iterations.Screen, p.Iterations.Refine = 1000, 2000 // keep the test light
	e, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	return s, p, e, gamedata.Load()
}

func TestWazaItemsExistAndSixSoulforge(t *testing.T) {
	s, _, _, db := setup(t)
	for slot, it := range s.ActiveProfile().Equipment {
		got := db.Item(it.ItemID)
		if got == nil {
			t.Fatalf("%s: item %d not in the game data", slot, it.ItemID)
		}
		if got.Name != it.Name {
			t.Errorf("%s: fixture says %q, game data says %q", slot, it.Name, got.Name)
		}
		if it.EnchantID != 0 && !db.EnchantFits(it.EnchantID, got.Type) {
			t.Errorf("%s: enchant %d is not listed for this item type", slot, it.EnchantID)
		}
	}
	st := sets.Evaluate(db, s.ActiveProfile().Loadout().ItemIDs())
	if len(st) != 1 {
		t.Fatalf("want exactly one worn set, got %+v", st)
	}
	for _, x := range st {
		if x.Name != "Soulforge Armor" || x.Pieces != 6 || !x.BonusesKnown {
			t.Fatalf("got %+v", x)
		}
	}
}

func TestBaselineIsRealAndRepeatable(t *testing.T) {
	s, p, e, _ := setup(t)
	req := engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 1000}
	a, err := e.Simulate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if a.DPS <= 0 || a.StdErr <= 0 || a.Iterations != 1000 {
		t.Fatalf("not a real result: %+v", a)
	}
	b, err := e.Simulate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if a.DPS != b.DPS {
		t.Fatalf("same seed and input must repeat: %v vs %v", a.DPS, b.DPS)
	}
}

func TestUnknownItemIsRefused(t *testing.T) {
	s, p, e, _ := setup(t)
	lo := s.ActiveProfile().Loadout().Replace("legs", snapshot.Item{ItemID: 999999999})
	if _, err := e.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: lo, Preset: p, Iterations: 100}); err == nil {
		t.Fatal("an item missing from the database must be refused, not simulated as an empty slot")
	}
}

func TestUndertowReportsSetLossAndSingleEngine(t *testing.T) {
	s, p, e, db := setup(t)
	undertow, err := db.ItemByName("Undertow Legplates")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := recommend.Run(context.Background(), recommend.Input{
		Snapshot: s, Preset: p, DB: db, Candidates: []int32{undertow.Id, 999999999},
		Engines: []engine.Engine{e, mythicsim.New("does-not-exist", "../../presets/mythicsim")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Recommendations) != 1 || len(rep.Skipped) != 1 {
		t.Fatalf("want 1 recommendation and 1 skipped, got %d and %d", len(rep.Recommendations), len(rep.Skipped))
	}
	r := rep.Recommendations[0]
	if r.Verdict != recommend.SingleEngine {
		t.Fatalf("one engine must never be reported as confirmed: %s", r.Verdict)
	}
	if len(r.Sets.Changes) != 1 {
		t.Fatalf("set changes: %+v", r.Sets)
	}
	c := r.Sets.Changes[0]
	if c.PiecesBefore != 6 || c.PiecesAfter != 5 || len(c.Lost) != 1 || c.Lost[0] != 6 {
		t.Fatalf("want 6 -> 5 losing the 6-piece bonus, got %+v", c)
	}
	kept4 := false
	for _, n := range c.Retained {
		kept4 = kept4 || n == 4
	}
	if !kept4 {
		t.Fatalf("the 4-piece bonus must be retained: %+v", c)
	}
	var wow *recommend.EngineOutcome
	for i := range r.Engines {
		if r.Engines[i].Engine == "wowsims" {
			wow = &r.Engines[i]
		}
	}
	if wow == nil || wow.Status != "ok" || wow.BaselineDPS <= 0 || wow.CandidateDPS <= 0 || wow.Iterations == 0 {
		t.Fatalf("no real WoWSims numbers: %+v", wow)
	}
	if s.ActiveProfile().Equipment["legs"].ItemID != 226972 {
		t.Fatal("the snapshot's worn legs were changed")
	}
}
