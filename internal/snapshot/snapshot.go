// Package snapshot holds the canonical RaidIQ character snapshot (schema
// raidiq.character, version 1) and nothing engine specific.
package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	SchemaName    = "raidiq.character"
	SchemaVersion = 1
)

// Slots in the order every WoWSims-lineage engine lists equipment.
var Slots = []string{
	"head", "neck", "shoulder", "back", "chest", "wrist", "hands", "waist", "legs", "feet",
	"finger1", "finger2", "trinket1", "trinket2", "mainHand", "offHand", "ranged",
}

func SlotIndex(slot string) int {
	for i, s := range Slots {
		if s == slot {
			return i
		}
	}
	return -1
}

type Snapshot struct {
	Schema        string             `json:"schema"`
	SchemaVersion int                `json:"schemaVersion"`
	SnapshotAt    string             `json:"snapshotAt"`
	AddonVersion  string             `json:"addonVersion"`
	Source        string             `json:"source,omitempty"`
	Client        Client             `json:"client"`
	Character     Character          `json:"character"`
	Profiles      []Profile          `json:"profiles"`
	Inventory     *Inventory         `json:"inventory,omitempty"`
	Stats         map[string]float64 `json:"stats,omitempty"`
	KnownSpells   []int32            `json:"knownSpells,omitempty"`
	Professions   []Profession       `json:"professions,omitempty"`
	Preferences   *Preferences       `json:"preferences,omitempty"`
}

// Preferences are what the player chose in the addon for the simulation: things the game does not tell the addon.
// Empty values mean "the spec's standard".
type Preferences struct {
	// Playstyle is an id from presets/playstyles.json for the character's spec, e.g. "weave".
	Playstyle string `json:"playstyle,omitempty"`
	// Pet is the hunter pet or warlock demon to simulate, as the engines name it ("Cat", "Imp"); "none" for no pet.
	Pet string `json:"pet,omitempty"`
	// PetSacrificed: a warlock's demon is sacrificed before the pull (Demonic Sacrifice).
	PetSacrificed bool `json:"petSacrificed,omitempty"`
}

// Prefs never returns nil.
func (s *Snapshot) Prefs() Preferences {
	if s == nil || s.Preferences == nil {
		return Preferences{}
	}
	return *s.Preferences
}

type Client struct {
	Flavor    string `json:"flavor"`
	Version   string `json:"version,omitempty"`
	Build     string `json:"build,omitempty"`
	Interface int    `json:"interface,omitempty"`
	Locale    string `json:"locale,omitempty"`
}

type Character struct {
	GUID    string `json:"guid,omitempty"`
	Name    string `json:"name"`
	Realm   string `json:"realm"`
	Region  string `json:"region,omitempty"`
	Faction string `json:"faction,omitempty"`
	Guild   *Guild `json:"guild,omitempty"`
	Race    Race   `json:"race"`
	Class   Class  `json:"class"`
	Level   int32  `json:"level"`
}

type Guild struct {
	Name      string `json:"name,omitempty"`
	RankName  string `json:"rankName,omitempty"`
	RankIndex int    `json:"rankIndex,omitempty"`
}

type Race struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
	File string `json:"file,omitempty"`
}

type Class struct {
	ID   int    `json:"id,omitempty"`
	File string `json:"file"`
}

type Profile struct {
	ID        string          `json:"id"`
	Label     string          `json:"label,omitempty"`
	Active    bool            `json:"active"`
	Spec      string          `json:"spec"`
	Talents   Talents         `json:"talents"`
	Equipment map[string]Item `json:"equipment"`
	Sets      []ClientSet     `json:"sets,omitempty"`
}

type Talents struct {
	String string       `json:"string"`
	Points []int        `json:"points,omitempty"`
	Ranks  []TalentRank `json:"ranks,omitempty"`
}

type TalentRank struct {
	Tree         int    `json:"tree,omitempty"`
	Index        int    `json:"index,omitempty"`
	DefinitionID int    `json:"definitionId,omitempty"`
	SpellID      int    `json:"spellId,omitempty"`
	Name         string `json:"name,omitempty"`
	Rank         int    `json:"rank"`
	MaxRank      int    `json:"maxRank,omitempty"`
}

type Item struct {
	ItemID      int32   `json:"itemId"`
	EnchantID   int32   `json:"enchantId,omitempty"`
	EnchantName string  `json:"enchantName,omitempty"`
	Gems        []int32 `json:"gems,omitempty"`
	SuffixID    int32   `json:"suffixId,omitempty"`
	UniqueID    int64   `json:"uniqueId,omitempty"`
	Modifiers   []int64 `json:"modifiers,omitempty"`
	ItemString  string  `json:"itemString,omitempty"`
	Name        string  `json:"name,omitempty"`
	Count       int     `json:"count,omitempty"`
	Bag         int     `json:"bag,omitempty"`
	Slot        int     `json:"slot,omitempty"`
}

type ClientSet struct {
	SetID    int32   `json:"setId"`
	Name     string  `json:"name,omitempty"`
	Equipped int     `json:"equipped"`
	ItemIDs  []int32 `json:"itemIds,omitempty"`
}

type Inventory struct {
	Bags          []Item  `json:"bags,omitempty"`
	Bank          []Item  `json:"bank,omitempty"`
	BankScannedAt *string `json:"bankScannedAt"`
}

type Profession struct {
	Name      string `json:"name"`
	SkillLine int    `json:"skillLine,omitempty"`
	Level     int    `json:"level,omitempty"`
	MaxLevel  int    `json:"maxLevel,omitempty"`
}

var talentPattern = regexp.MustCompile(`^[0-9]*-[0-9]*-[0-9]*$`)

// Parse reads and validates a snapshot.
func Parse(data []byte) (*Snapshot, error) {
	s := &Snapshot{}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("snapshot is not valid JSON: %w", err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate checks the rules the JSON schema states, so a bad file is refused
// before any engine sees it.
func (s *Snapshot) Validate() error {
	var errs []string
	add := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if s.Schema != SchemaName {
		add("schema is %q, want %q", s.Schema, SchemaName)
	}
	if s.SchemaVersion != SchemaVersion {
		add("schemaVersion is %d, this reader knows %d", s.SchemaVersion, SchemaVersion)
	}
	if s.Client.Flavor != "forever" {
		add("client.flavor is %q, want \"forever\"", s.Client.Flavor)
	}
	if s.Character.Name == "" || s.Character.Realm == "" {
		add("character.name and character.realm are required")
	}
	if s.Character.Class.File == "" || s.Character.Race.Name == "" {
		add("character.class.file and character.race.name are required")
	}
	if s.Character.Level < 1 {
		add("character.level must be at least 1")
	}
	active := 0
	for i, p := range s.Profiles {
		if p.Active {
			active++
		}
		if !talentPattern.MatchString(p.Talents.String) {
			add("profiles[%d].talents.string %q is not three digit groups joined by '-'", i, p.Talents.String)
		}
		for slot, item := range p.Equipment {
			if SlotIndex(slot) < 0 {
				add("profiles[%d].equipment has unknown slot %q", i, slot)
			}
			if item.ItemID <= 0 {
				add("profiles[%d].equipment.%s has no itemId", i, slot)
			}
		}
	}
	if active != 1 {
		add("exactly one profile must be active, found %d", active)
	}
	if len(errs) > 0 {
		return errors.New("invalid snapshot: " + strings.Join(errs, "; "))
	}
	return nil
}

// ActiveProfile is what the character wears and has talented now.
func (s *Snapshot) ActiveProfile() *Profile {
	for i := range s.Profiles {
		if s.Profiles[i].Active {
			return &s.Profiles[i]
		}
	}
	return nil
}

// Loadout is one full set of worn items, by slot name. It is a value: Replace
// returns a changed copy and never edits the snapshot.
type Loadout map[string]Item

// AffixIDs lists the numbers of an item's link that may name its random affix ("of Shadow Wrath"), most likely
// first. World of Warcraft: Forever writes the affix as a bonus id of the link
// (item:10215::::::::60:1486::1:1:12720:1:28:7566, where 12720 is "of the Owl") and leaves the old suffix field
// empty; older clients fill the suffix field. Which of them is an affix is for the game data to say.
func (it Item) AffixIDs() []int32 {
	var out []int32
	add := func(v int64) {
		if v != 0 && v > -1e7 && v < 1e7 {
			out = append(out, int32(v))
		}
	}
	add(int64(it.SuffixID))
	s := it.ItemString
	if i := strings.Index(s, "item:"); i >= 0 {
		s = s[i+len("item:"):]
		if j := strings.IndexAny(s, "|[ "); j >= 0 {
			s = s[:j]
		}
		f := strings.Split(s, ":")
		num := func(i int) int64 {
			if i >= len(f) {
				return 0
			}
			n, _ := strconv.ParseInt(f[i], 10, 64)
			return n
		}
		add(num(6))                                         // the suffix field
		for i, n := 0, int(num(12)); i < n && i < 16; i++ { // the bonus ids
			add(num(13 + i))
		}
	}
	for _, m := range it.Modifiers { // what the addon read after the link level: bonus ids, then modifier pairs
		add(m)
	}
	return out
}

func (p *Profile) Loadout() Loadout {
	l := Loadout{}
	for slot, item := range p.Equipment {
		l[slot] = item
	}
	return l
}

func (l Loadout) Replace(slot string, item Item) Loadout {
	c := Loadout{}
	for s, it := range l {
		c[s] = it
	}
	c[slot] = item
	return c
}

func (l Loadout) ItemIDs() []int32 {
	var ids []int32
	for _, slot := range Slots {
		if it, ok := l[slot]; ok {
			ids = append(ids, it.ItemID)
		}
	}
	return ids
}

// Hash identifies the parts of a loadout a sim reads: slot, item, enchant, suffix.
func (l Loadout) Hash() string {
	var parts []string
	for _, slot := range Slots {
		if it, ok := l[slot]; ok {
			parts = append(parts, fmt.Sprintf("%s:%d:%d:%d", slot, it.ItemID, it.EnchantID, it.SuffixID))
		}
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

// HasProfession reports whether the snapshot lists the profession (English name).
func (s *Snapshot) HasProfession(name string) bool {
	for _, p := range s.Professions {
		if strings.EqualFold(p.Name, name) {
			return true
		}
	}
	return false
}
