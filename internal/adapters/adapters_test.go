package adapters

import (
	"encoding/json"
	"os"
	"testing"

	"raidiq/internal/snapshot"
)

func waza(t *testing.T) *snapshot.Snapshot {
	t.Helper()
	data, err := os.ReadFile("../../testdata/waza/waza.raidiq.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The WoWSims addon export keeps equipment, enchants, race and talents, and
// keeps every slot in its position (the empty off hand is null at index 15).
func TestWoWSimsExportShape(t *testing.T) {
	s := waza(t)
	out, err := WoWSims(s)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Class, Flavor, Race, Spec, Talents string
		Level                              int
		Gear                               struct {
			Items []*struct{ ID, Enchant int32 }
		}
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Class != "paladin" || got.Flavor != "forever" || got.Race != "Undead" || got.Spec != "retribution" || got.Level != 60 {
		t.Fatalf("header: %+v", got)
	}
	if got.Talents != s.ActiveProfile().Talents.String {
		t.Fatalf("talents: %s", got.Talents)
	}
	if len(got.Gear.Items) != 17 || got.Gear.Items[15] != nil {
		t.Fatalf("want 17 positions with a null off hand, got %d", len(got.Gear.Items))
	}
	for i, slot := range snapshot.Slots {
		want, ok := s.ActiveProfile().Equipment[slot]
		if !ok {
			continue
		}
		it := got.Gear.Items[i]
		if it == nil || it.ID != want.ItemID || it.Enchant != want.EnchantID {
			t.Errorf("%s: got %+v want %d/%d", slot, it, want.ItemID, want.EnchantID)
		}
	}
}

func TestMythicSimExportKeepsGear(t *testing.T) {
	out, err := MythicSim(waza(t))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"class", "race", "talents", "gear", "bags", "level"} {
		if _, ok := got[k]; !ok {
			t.Errorf("missing %q", k)
		}
	}
}
