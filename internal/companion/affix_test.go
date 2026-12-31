//go:build with_db

package companion

import (
	"testing"

	"raidiq/internal/gamedata"
	"raidiq/internal/luasv"
	"raidiq/internal/snapshot"
)

// A link of World of Warcraft: Forever as the game writes it: the affix is a bonus id, the suffix field is empty.
const (
	bindingsLink = "item:14330::::::::60:1486::1:1:12761:1:28:7566:::::" // Eternal Bindings of Shadow Wrath
	robesLink    = "item:10215::::::::60:1486::1:1:12720:1:28:7566:::::" // Elegant Robes of the Owl
)

// The affix of an owned or worn item comes from its link; of an added item from the link the addon kept, or
// else the number it read. An added item's own affix wins over a copy in the bags.
func TestAffixesComeFromTheLink(t *testing.T) {
	vars, err := luasv.Parse([]byte("RaidIQDB = {\n[\"watch\"] = {\n14330,\n777,\n},\n[\"watchSuffix\"] = {\n[14330] = 12761,\n[999] = 5,\n},\n[\"watchLink\"] = {\n[14330] = \"" + bindingsLink + "\",\n},\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	rec := vars["RaidIQDB"]
	s := &Service{db: gamedata.Load()}
	s.watch, s.watchSuffix, s.watchLink = watchIDs(luasv.Get(rec, "watch")), watchSuffixes(luasv.Get(rec, "watchSuffix")), watchLinks(luasv.Get(rec, "watchLink"))
	if got := s.watchKey(); got != "777,14330:12761" {
		t.Errorf("watch key %q", got)
	}
	if s.watchLink[14330] != bindingsLink {
		t.Errorf("watch link %q", s.watchLink[14330])
	}

	snap := &snapshot.Snapshot{
		Inventory: &snapshot.Inventory{
			Bags: []snapshot.Item{
				{ItemID: 14330, ItemString: "item:14330::::::::60:1486::1:1:12718:1:28:7566:::::"}, // of the Eagle: the added one wins
				{ItemID: 10215, ItemString: robesLink},
				{ItemID: 10215, ItemString: "item:10215::::::::60:1486::1:1:12719:1:28:7566:::::"}, // a second copy: the first counts
				{ItemID: 22247, ItemString: "item:22247::::::::60:1486:::::::::"},                  // no random affix
			},
			Bank: []snapshot.Item{{ItemID: 13387, Modifiers: []int64{13029, 28, 5251}}}, // only what the addon read
		},
		Profiles: []snapshot.Profile{{Equipment: map[string]snapshot.Item{
			"chest": {ItemID: 10215, ItemString: robesLink},
			"feet":  {ItemID: 22247, ItemString: "item:22247::::::::60:1486:::::::::"},
		}}},
	}
	got := s.suffixes(snap)
	want := map[int32]int32{14330: 12761, 10215: 12720, 13387: 13029}
	if len(got) != len(want) {
		t.Fatalf("suffixes %v, want %v", got, want)
	}
	for id, suffix := range want {
		if got[id] != suffix {
			t.Errorf("item %d: affix %d, want %d", id, got[id], suffix)
		}
	}
	// Without the kept link the number the addon read is used.
	s.watchLink = nil
	if got := s.suffixes(snap)[14330]; got != 12761 {
		t.Errorf("from the number alone: %d", got)
	}

	s.resolveAffixes(snap)
	if eq := snap.Profiles[0].Equipment; eq["chest"].SuffixID != 12720 || eq["feet"].SuffixID != 0 {
		t.Errorf("worn: chest %d, feet %d", eq["chest"].SuffixID, eq["feet"].SuffixID)
	}
}
