package snapshot

import (
	"os"
	"strings"
	"testing"
)

func load(t *testing.T) *Snapshot {
	t.Helper()
	data, err := os.ReadFile("../../testdata/waza/waza.raidiq.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestWazaParses(t *testing.T) {
	p := load(t).ActiveProfile()
	if p == nil || len(p.Equipment) != 16 || p.Talents.String != "05005000200000000-50300000000000000-05233011201301351" {
		t.Fatalf("unexpected profile: %+v", p)
	}
}

func TestReplaceDoesNotEditSnapshot(t *testing.T) {
	s := load(t)
	base := s.ActiveProfile().Loadout()
	h := base.Hash()
	changed := base.Replace("legs", Item{ItemID: 278932})
	if base["legs"].ItemID != 226972 || s.ActiveProfile().Equipment["legs"].ItemID != 226972 {
		t.Fatal("replacing in a loadout changed the worn gear")
	}
	if changed.Hash() == h || base.Hash() != h {
		t.Fatal("hash must follow the loadout")
	}
}

func TestEnchantChangesHash(t *testing.T) {
	base := load(t).ActiveProfile().Loadout()
	it := base["legs"]
	it.EnchantID = 0
	if base.Replace("legs", it).Hash() == base.Hash() {
		t.Fatal("an enchant change must change the hash")
	}
}

const head = `{"schema":"raidiq.character","schemaVersion":1,"client":{"flavor":"forever"},"character":{"name":"A","realm":"B","race":{"name":"Human"},"class":{"file":"MAGE"},"level":60},"profiles":[`

func TestValidation(t *testing.T) {
	cases := map[string]string{
		`{"schema":"x"}`: "schema is",
		head + `{"id":"a","active":false,"spec":"fire","talents":{"string":"--"},"equipment":{}}]}`:                     "exactly one profile",
		head + `{"id":"a","active":true,"spec":"fire","talents":{"string":"abc"},"equipment":{}}]}`:                     "talents.string",
		head + `{"id":"a","active":true,"spec":"fire","talents":{"string":"--"},"equipment":{"tabard":{"itemId":1}}}]}`: "unknown slot",
	}
	for in, want := range cases {
		if _, err := Parse([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want error containing %q, got %v", want, err)
		}
	}
}
