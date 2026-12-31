//go:build with_db

package integration

import (
	"context"
	"strings"
	"testing"

	"raidiq/internal/engine"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/recommend"
)

// TestRandomAffixIsSimulated: Eternal Bindings drops with one of many affixes. A warlock who holds "of Shadow
// Wrath" (shadow spell damage) must get that item simulated, named with its affix, and worth more than the bare
// bracers; without a known affix the result says the item was simulated bare.
func TestRandomAffixIsSimulated(t *testing.T) {
	const bindings, shadowWrath = 14330, 12761
	ws, err := wowsims.New("../../presets/wowsims")
	if err != nil {
		t.Fatal(err)
	}
	db := gamedata.Load()
	snap := specFixture(t, "affliction_warlock")
	p := specPreset(t, "affliction_warlock")
	p.Iterations.Screen, p.Iterations.Refine = 2000, 2000
	engines := []engine.Engine{ws}
	if m := mythic(t); m != nil {
		engines = append(engines, m)
	}

	run := func(suffixes map[int32]int32) recommend.Recommendation {
		t.Helper()
		rep, err := recommend.Run(context.Background(), recommend.Input{Snapshot: snap, Preset: p, DB: db, Engines: engines,
			Candidates: []int32{bindings}, Suffixes: suffixes})
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Recommendations) != 1 {
			t.Fatalf("%d recommendations, skipped %+v", len(rep.Recommendations), rep.Skipped)
		}
		return rep.Recommendations[0]
	}
	bare := run(nil)
	if bare.Name != "Eternal Bindings" || !strings.Contains(bare.EnchantNote, "random affix") {
		t.Errorf("bare: name %q, note %q", bare.Name, bare.EnchantNote)
	}
	for _, id := range []int32{shadowWrath, -shadowWrath} { // a link may carry the id negated
		with := run(map[int32]int32{bindings: id})
		if with.Name != "Eternal Bindings of Shadow Wrath" || strings.Contains(with.EnchantNote, "random affix") {
			t.Errorf("with affix %d: name %q, note %q", id, with.Name, with.EnchantNote)
		}
		for i, e := range with.Engines {
			if e.Status != "ok" || bare.Engines[i].Status != "ok" {
				t.Errorf("%s: %s %s", e.Engine, e.Status, e.Detail)
				continue
			}
			t.Logf("%s: bare %+.2f%%, of Shadow Wrath %+.2f%%", e.Engine, bare.Engines[i].DeltaPct, e.DeltaPct)
			if e.CandidateDPS <= bare.Engines[i].CandidateDPS {
				t.Errorf("%s: the affix adds nothing (%.1f against %.1f bare)", e.Engine, e.CandidateDPS, bare.Engines[i].CandidateDPS)
			}
		}
	}
	// An affix the item cannot have is not passed on.
	if wrong := run(map[int32]int32{bindings: 1}); wrong.Name != "Eternal Bindings" {
		t.Errorf("an impossible affix was used: %q", wrong.Name)
	}
}
