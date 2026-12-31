// Package gamedata reads item, enchant, set and loot-source data from the
// WoWSims Forever database that ships with the engine. Nothing here is typed
// in by hand: an item, set or source that the database does not hold is
// reported as unknown.
package gamedata

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/wowsims/forever/assets/database"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

type DB struct {
	items    map[int32]*proto.UIItem
	byName   map[string][]*proto.UIItem
	enchants map[int32][]*proto.UIEnchant
	zones    map[int32]string
	suffixes map[int32]string // random affix id -> its name, such as "of Shadow Wrath"
	npcs     map[int32]string
	setBonus map[int32][]int32 // set ID -> thresholds the engine implements
}

var (
	once sync.Once
	db   *DB
)

// Load returns the database, read once. The caller must have registered the
// engine's sets first (engine/wowsims does) for thresholds to be present.
func Load() *DB {
	once.Do(func() {
		raw := database.Load()
		d := &DB{items: map[int32]*proto.UIItem{}, byName: map[string][]*proto.UIItem{},
			enchants: map[int32][]*proto.UIEnchant{}, zones: map[int32]string{}, npcs: map[int32]string{},
			setBonus: map[int32][]int32{}}
		for _, it := range raw.Items {
			d.items[it.Id] = it
			key := strings.ToLower(it.Name)
			d.byName[key] = append(d.byName[key], it)
		}
		for _, e := range raw.Enchants {
			d.enchants[e.EffectId] = append(d.enchants[e.EffectId], e)
		}
		d.suffixes = map[int32]string{}
		for _, s := range raw.RandomSuffixes {
			d.suffixes[s.Id] = s.Name
		}
		for _, z := range raw.Zones {
			d.zones[z.Id] = z.Name
		}
		for _, n := range raw.Npcs {
			d.npcs[n.Id] = n.Name
		}
		for _, set := range core.ItemSets() {
			if set.ID == 0 {
				continue
			}
			var counts []int32
			for n := range set.Bonuses {
				counts = append(counts, n)
			}
			sort.Slice(counts, func(i, j int) bool { return counts[i] < counts[j] })
			d.setBonus[set.ID] = counts
		}
		db = d
	})
	return db
}

func (d *DB) Item(id int32) *proto.UIItem { return d.items[id] }

// Suffix checks a random affix against an item. It returns the affix's id as the game data knows it and its
// name ("of Shadow Wrath"), or 0 when the item cannot have that affix. A game link may carry the id negated.
func (d *DB) Suffix(it *proto.UIItem, id int32) (int32, string) {
	for _, try := range []int32{id, -id} {
		if try <= 0 {
			continue
		}
		for _, opt := range it.RandomSuffixOptions {
			if opt == try {
				return try, d.suffixes[try]
			}
		}
	}
	return 0, ""
}

func (d *DB) ItemCount() int { return len(d.items) }

// Items calls fn for every item, in ID order.
func (d *DB) Items(fn func(*proto.UIItem)) {
	ids := make([]int32, 0, len(d.items))
	for id := range d.items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		fn(d.items[id])
	}
}

// ItemByName finds one item by exact name (case ignored). More than one match
// is an error: names are not identities.
func (d *DB) ItemByName(name string) (*proto.UIItem, error) {
	m := d.byName[strings.ToLower(strings.TrimSpace(name))]
	switch len(m) {
	case 0:
		return nil, fmt.Errorf("no item named %q in the game data", name)
	case 1:
		return m[0], nil
	}
	var ids []string
	for _, it := range m {
		ids = append(ids, fmt.Sprint(it.Id))
	}
	return nil, fmt.Errorf("%d items are named %q (ids %s); use the id", len(m), name, strings.Join(ids, ", "))
}

func (d *DB) Name(id int32) string {
	if it := d.items[id]; it != nil {
		return it.Name
	}
	return fmt.Sprintf("item %d", id)
}

func (d *DB) Ilvl(it *proto.UIItem) int32 {
	if so := it.ScalingOptions[0]; so != nil && so.Ilvl > 0 {
		return so.Ilvl
	}
	return it.Ilvl
}

// EnchantName returns the name of an enchant effect for an item type, or "".
func (d *DB) EnchantName(effectID int32, itemType proto.ItemType) string {
	rows := d.enchants[effectID]
	for _, e := range rows {
		if e.Type == itemType {
			return e.Name
		}
		for _, t := range e.ExtraTypes {
			if t == itemType {
				return e.Name
			}
		}
	}
	if len(rows) > 0 {
		return rows[0].Name
	}
	return ""
}

// EnchantFits reports whether the database lists the enchant for the item type.
func (d *DB) EnchantFits(effectID int32, itemType proto.ItemType) bool {
	for _, e := range d.enchants[effectID] {
		if e.Type == itemType {
			return true
		}
		for _, t := range e.ExtraTypes {
			if t == itemType {
				return true
			}
		}
	}
	return false
}

// SetOf implements sets.Catalog from the item's verified set ID.
func (d *DB) SetOf(itemID int32) (int32, string, bool) {
	it := d.items[itemID]
	if it == nil || it.SetId == 0 {
		return 0, "", false
	}
	return it.SetId, it.SetName, true
}

// Thresholds implements sets.Catalog: the piece counts the engine simulates.
func (d *DB) Thresholds(setID int32) ([]int32, bool) {
	counts, ok := d.setBonus[setID]
	return counts, ok
}

// Source describes where an item comes from, in words.
type Source struct {
	Kind   string `json:"kind"` // drop, quest, vendor, crafted, reputation, pvp
	Zone   string `json:"zone,omitempty"`
	ZoneID int32  `json:"zoneId,omitempty"`
	From   string `json:"from,omitempty"`
}

func (s Source) String() string {
	parts := []string{}
	if s.From != "" {
		parts = append(parts, s.From)
	}
	if s.Zone != "" {
		parts = append(parts, s.Zone)
	}
	if len(parts) == 0 {
		return s.Kind
	}
	return s.Kind + ": " + strings.Join(parts, ", ")
}

func (d *DB) Sources(it *proto.UIItem) []Source {
	var out []Source
	for _, src := range it.Sources {
		switch {
		case src.GetDrop() != nil:
			dr := src.GetDrop()
			from := dr.OtherName
			if from == "" {
				from = d.npcs[dr.NpcId]
			}
			out = append(out, Source{Kind: "drop", Zone: d.zones[dr.ZoneId], ZoneID: dr.ZoneId, From: from})
		case src.GetQuest() != nil:
			q := src.GetQuest()
			out = append(out, Source{Kind: "quest", Zone: d.zones[q.ZoneId], ZoneID: q.ZoneId, From: q.Name})
		case src.GetSoldBy() != nil:
			v := src.GetSoldBy()
			out = append(out, Source{Kind: "vendor", Zone: d.zones[v.ZoneId], ZoneID: v.ZoneId, From: v.NpcName})
		case src.GetCrafted() != nil:
			out = append(out, Source{Kind: "crafted", From: src.GetCrafted().Profession.String()})
		case src.GetRep() != nil:
			out = append(out, Source{Kind: "reputation"})
		case src.GetPvp() != nil:
			out = append(out, Source{Kind: "pvp"})
		}
	}
	return out
}

// ZoneID finds a zone by name (case ignored), or 0.
func (d *DB) ZoneID(name string) int32 {
	for id, n := range d.zones {
		if strings.EqualFold(n, name) {
			return id
		}
	}
	return 0
}

// SlotsFor returns the equipment slot names an item can go in.
func SlotsFor(it *proto.UIItem) []string {
	switch it.Type {
	case proto.ItemType_ItemTypeHead:
		return []string{"head"}
	case proto.ItemType_ItemTypeNeck:
		return []string{"neck"}
	case proto.ItemType_ItemTypeShoulder:
		return []string{"shoulder"}
	case proto.ItemType_ItemTypeBack:
		return []string{"back"}
	case proto.ItemType_ItemTypeChest:
		return []string{"chest"}
	case proto.ItemType_ItemTypeWrist:
		return []string{"wrist"}
	case proto.ItemType_ItemTypeHands:
		return []string{"hands"}
	case proto.ItemType_ItemTypeWaist:
		return []string{"waist"}
	case proto.ItemType_ItemTypeLegs:
		return []string{"legs"}
	case proto.ItemType_ItemTypeFeet:
		return []string{"feet"}
	case proto.ItemType_ItemTypeFinger:
		return []string{"finger1", "finger2"}
	case proto.ItemType_ItemTypeTrinket:
		return []string{"trinket1", "trinket2"}
	case proto.ItemType_ItemTypeRanged:
		return []string{"ranged"}
	case proto.ItemType_ItemTypeWeapon:
		switch it.HandType {
		case proto.HandType_HandTypeOffHand:
			return []string{"offHand"}
		case proto.HandType_HandTypeOneHand:
			return []string{"mainHand", "offHand"}
		default:
			return []string{"mainHand"}
		}
	}
	return nil
}

// UsableBy applies the engine's own class capability tables and the item's
// class allowlist. It returns a reason when the item cannot be used.
func UsableBy(it *proto.UIItem, class proto.Class, level int32) (bool, string) {
	if len(it.ClassAllowlist) > 0 {
		ok := false
		for _, c := range it.ClassAllowlist {
			ok = ok || c == class
		}
		if !ok {
			return false, "class restricted"
		}
	}
	if it.ReqLvl > level {
		return false, fmt.Sprintf("requires level %d", it.ReqLvl)
	}
	switch it.Type {
	case proto.ItemType_ItemTypeWeapon:
		cap, ok := core.ClassWeaponTypeCapabilities[class][it.WeaponType]
		if !ok {
			return false, "weapon type not usable by class"
		}
		if it.HandType == proto.HandType_HandTypeTwoHand && !cap.CanUseTwoHand {
			return false, "two-handed form not usable by class"
		}
	case proto.ItemType_ItemTypeRanged:
		ok := false
		for _, t := range core.ClassRangedWeaponTypeCapabilities[class] {
			ok = ok || t == it.RangedWeaponType
		}
		if !ok {
			return false, "ranged or relic type not usable by class"
		}
	default:
		if it.ArmorType != proto.ArmorType_ArmorTypeUnknown {
			ok := false
			for _, t := range core.ClassArmorTypeCapabilities[class] {
				ok = ok || t == it.ArmorType
			}
			if !ok {
				return false, "armor type not usable by class"
			}
		}
	}
	return true, ""
}

// Item is one equippable item of the game data.
type Item = proto.UIItem
