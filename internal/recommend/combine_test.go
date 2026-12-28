package recommend

import "testing"

func ok(e, dir string) EngineOutcome { return EngineOutcome{Engine: e, Status: "ok", Direction: dir} }

func TestCombine(t *testing.T) {
	cases := []struct {
		in      []EngineOutcome
		verdict string
		dir     string
	}{
		{[]EngineOutcome{ok("a", "upgrade"), ok("b", "upgrade")}, ConfirmedUpgrade, "upgrade"},
		{[]EngineOutcome{ok("a", "downgrade"), ok("b", "downgrade")}, ConfirmedDowngrade, "downgrade"},
		{[]EngineOutcome{ok("a", "negligible"), ok("b", "negligible")}, Negligible, "negligible"},
		{[]EngineOutcome{ok("a", "upgrade"), ok("b", "downgrade")}, Conflicting, "unclear"},
		{[]EngineOutcome{ok("a", "upgrade"), ok("b", "unclear")}, InsufficientConfidence, "unclear"},
		{[]EngineOutcome{ok("a", "upgrade"), ok("b", "negligible")}, InsufficientConfidence, "unclear"},
		{[]EngineOutcome{ok("a", "upgrade"), {Engine: "b", Status: "unavailable"}}, SingleEngine, "upgrade"},
		{[]EngineOutcome{{Engine: "a", Status: "unsupported"}, {Engine: "b", Status: "unavailable"}}, UnsupportedMechanic, "unknown"},
		{[]EngineOutcome{{Engine: "a", Status: "unavailable"}}, NotSimulated, "unknown"},
		{nil, NotSimulated, "unknown"},
	}
	for i, c := range cases {
		if v, d := combine(c.in); v != c.verdict || d != c.dir {
			t.Errorf("case %d: got %s/%s want %s/%s", i, v, d, c.verdict, c.dir)
		}
	}
}

func TestJoinCounts(t *testing.T) {
	if got := joinCounts([]int32{2, 3, 4}); got != "2-, 3- and 4-piece" {
		t.Fatal(got)
	}
	if got := joinCounts([]int32{6}); got != "6-piece" {
		t.Fatal(got)
	}
}
