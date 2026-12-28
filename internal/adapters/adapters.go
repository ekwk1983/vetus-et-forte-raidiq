// Package adapters turns the canonical snapshot into the text a player pastes
// into a public simulator. One adapter per simulator; they share nothing but
// the snapshot.
package adapters

import (
	"encoding/json"
	"fmt"
	"strings"

	"raidiq/internal/snapshot"
)

// addonItem is one gear entry in the WoWSims addon export. Empty slots are
// written as null so later slots keep their position.
type addonItem struct {
	ID           int32 `json:"id"`
	Enchant      int32 `json:"enchant,omitempty"`
	RandomSuffix int32 `json:"random_suffix,omitempty"`
}

type addonProfession struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}

// wowsimsExport mirrors the JSON the WoWSims Exporter addon writes for the
// Forever flavor (wowsims/exporter, tools/test/snapshots/forever.txt).
type wowsimsExport struct {
	Class  string `json:"class"`
	Flavor string `json:"flavor"`
	Gear   struct {
		Items []*addonItem `json:"items"`
	} `json:"gear"`
	ID          string            `json:"id"`
	Level       int32             `json:"level"`
	Name        string            `json:"name"`
	Professions []addonProfession `json:"professions"`
	Race        string            `json:"race"`
	Realm       string            `json:"realm"`
	Spec        string            `json:"spec"`
	Talents     string            `json:"talents"`
	Unit        string            `json:"unit"`
	Version     string            `json:"version"`
}

func build(s *snapshot.Snapshot) (*wowsimsExport, error) {
	p := s.ActiveProfile()
	if p == nil {
		return nil, fmt.Errorf("snapshot has no active profile")
	}
	e := &wowsimsExport{
		Class: strings.ToLower(s.Character.Class.File), Flavor: "forever",
		ID: s.Character.GUID, Level: s.Character.Level, Name: s.Character.Name,
		Race: s.Character.Race.Name, Realm: s.Character.Realm, Spec: p.Spec,
		Talents: p.Talents.String, Unit: "player", Version: "raidiq-" + s.AddonVersion,
		Professions: []addonProfession{},
	}
	last := -1
	for i, slot := range snapshot.Slots {
		if _, ok := p.Equipment[slot]; ok {
			last = i
		}
	}
	for i := 0; i <= last; i++ {
		it, ok := p.Equipment[snapshot.Slots[i]]
		if !ok {
			e.Gear.Items = append(e.Gear.Items, nil)
			continue
		}
		e.Gear.Items = append(e.Gear.Items, &addonItem{ID: it.ItemID, Enchant: it.EnchantID, RandomSuffix: it.SuffixID})
	}
	for _, pr := range s.Professions {
		e.Professions = append(e.Professions, addonProfession{pr.Name, pr.Level})
	}
	return e, nil
}

// WoWSims returns the addon-export JSON the WoWSims Forever site imports
// (Import > Addon).
func WoWSims(s *snapshot.Snapshot) ([]byte, error) {
	e, err := build(s)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(e, "", "  ")
}

// MythicSim returns the WoWSims-lineage addon export plus bag candidates.
// MythicSim's importer documents its input as "race, class, level, talents,
// professions, equipped IDs, enchants, random suffixes and optional bag
// candidates"; the exact field names are NOT verified against the site.
func MythicSim(s *snapshot.Snapshot) ([]byte, error) {
	e, err := build(s)
	if err != nil {
		return nil, err
	}
	out := struct {
		*wowsimsExport
		Bags struct {
			Items []*addonItem `json:"items"`
		} `json:"bags"`
	}{wowsimsExport: e}
	out.Bags.Items = []*addonItem{}
	if s.Inventory != nil {
		for _, it := range s.Inventory.Bags {
			out.Bags.Items = append(out.Bags.Items, &addonItem{ID: it.ItemID, Enchant: it.EnchantID, RandomSuffix: it.SuffixID})
		}
	}
	return json.MarshalIndent(out, "", "  ")
}
