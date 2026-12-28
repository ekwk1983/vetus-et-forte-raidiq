//go:build with_db

package integration

import (
	"context"
	"errors"
	"os"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/mythicsim"
	"raidiq/internal/recommend"
	"raidiq/internal/snapshot"
)

const mythicBinary = "../../engines/mythicsim-engine/target/release/forever-engine.exe"

func mythic(t *testing.T) *mythicsim.Engine {
	t.Helper()
	if _, err := os.Stat(mythicBinary); err != nil {
		t.Skip("MythicSim engine not built; skipping")
	}
	return mythicsim.New(mythicBinary, "../../presets/mythicsim")
}

func TestMythicSimBaselineIsRealAndRepeatable(t *testing.T) {
	s, p, _, _ := setup(t)
	m := mythic(t)
	req := engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 1000}
	a, err := m.Simulate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.Simulate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if a.DPS <= 0 || a.Iterations != 1000 || a.DPS != b.DPS {
		t.Fatalf("not real or not repeatable: %+v vs %+v", a, b)
	}
}

func TestMythicSimRefusesUnknownItem(t *testing.T) {
	s, p, _, _ := setup(t)
	m := mythic(t)
	lo := s.ActiveProfile().Loadout().Replace("legs", snapshot.Item{ItemID: 999999999})
	_, err := m.Simulate(context.Background(), engine.Request{Snapshot: s, Loadout: lo, Preset: p, Iterations: 100})
	if err == nil {
		t.Fatal("an unknown item must not produce a number")
	}
	t.Logf("refused as expected: %v", err)
}

func TestMissingBinaryIsUnavailable(t *testing.T) {
	s, p, _, _ := setup(t)
	_, err := mythicsim.New("does-not-exist", "../../presets/mythicsim").Simulate(context.Background(),
		engine.Request{Snapshot: s, Loadout: s.ActiveProfile().Loadout(), Preset: p, Iterations: 100})
	if !errors.Is(err, engine.ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
}

// With both engines, a weapon both rank far ahead is a confirmed upgrade, each
// percentage is against that engine's own baseline, and the two baselines are
// reported separately.
func TestDualEngineVerdict(t *testing.T) {
	s, p, e, db := setup(t)
	m := mythic(t)
	p.Iterations.Screen, p.Iterations.Refine = 3000, 6000
	it, err := db.ItemByName("Wyr'raendor, the Rotcleaver")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := recommend.Run(context.Background(), recommend.Input{Snapshot: s, Preset: p, DB: db, Candidates: []int32{it.Id}, Engines: []engine.Engine{e, m}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Baselines) != 2 || rep.Baselines[0].DPS == rep.Baselines[1].DPS {
		t.Fatalf("want two separate baselines: %+v", rep.Baselines)
	}
	r := rep.Recommendations[0]
	if r.Verdict != recommend.ConfirmedUpgrade {
		t.Fatalf("verdict %s, engines %+v", r.Verdict, r.Engines)
	}
	for _, o := range r.Engines {
		want := (o.CandidateDPS - o.BaselineDPS) / o.BaselineDPS * 100
		if o.Status != "ok" || o.DeltaPct < want-1e-9 || o.DeltaPct > want+1e-9 {
			t.Fatalf("%s: percentage must be against its own baseline: %+v", o.Engine, o)
		}
	}
}
