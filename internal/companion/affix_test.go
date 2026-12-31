package companion

import (
	"testing"

	"raidiq/internal/luasv"
	"raidiq/internal/snapshot"
)

// The affix of an added item comes from the addon's saved table; of an owned item from the bags. An added item's
// own affix wins, and the affixes are part of what tells the addon which list the results stand for.
func TestAffixesOfAddedAndOwnedItems(t *testing.T) {
	vars, err := luasv.Parse([]byte("RaidIQDB = {\n[\"watch\"] = {\n14330,\n777,\n},\n[\"watchSuffix\"] = {\n[14330] = 12761,\n[999] = 5,\n},\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	rec := vars["RaidIQDB"]
	s := &Service{}
	s.watch, s.watchSuffix = watchIDs(luasv.Get(rec, "watch")), watchSuffixes(luasv.Get(rec, "watchSuffix"))
	if got := s.watchKey(); got != "777,14330:12761" {
		t.Errorf("watch key %q", got)
	}
	snap := &snapshot.Snapshot{Inventory: &snapshot.Inventory{
		Bags: []snapshot.Item{{ItemID: 14330, SuffixID: 12718}, {ItemID: 500, SuffixID: 12719}, {ItemID: 500, SuffixID: 12720}, {ItemID: 600}},
		Bank: []snapshot.Item{{ItemID: 700, SuffixID: -12730}},
	}}
	got := s.suffixes(snap)
	want := map[int32]int32{14330: 12761, 500: 12719, 700: -12730}
	if len(got) != len(want) {
		t.Fatalf("suffixes %v, want %v", got, want)
	}
	for id, suffix := range want {
		if got[id] != suffix {
			t.Errorf("item %d: affix %d, want %d", id, got[id], suffix)
		}
	}
	if key := s.suffixKey(snap); key != "14330:12761,500:12719,700:-12730" {
		t.Errorf("suffix key %q", key)
	}
}
