// Package wowsims runs the WoWSims Forever engine in process. The engine is
// linked as a Go library (github.com/wowsims/forever, MIT), so no website is
// automated and no telemetry package is loaded.
package wowsims

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wowsims/forever/sim"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/warlock"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"

	"raidiq/internal/engine"
	"raidiq/internal/gamedata"
	"raidiq/internal/playstyle"
	"raidiq/internal/snapshot"
)

// Version is the engine git revision, set by the build (-ldflags -X) or by
// the RAIDIQ_WOWSIMS_REV environment variable.
var Version = "unknown"

var registerOnce sync.Once

// Register loads every spec and item set of the engine. Call before gamedata.Load.
func Register() { registerOnce.Do(sim.RegisterAll) }

type Engine struct {
	templates map[string]*proto.IndividualSimSettings // by spec key, or spec key@build
	// Playstyles pairs a player's chosen playstyle with a template. nil: every spec runs its plain template.
	Playstyles *playstyle.Catalog
}

// New loads the per-spec setting templates from dir. A template is the
// engine's own default setup for a spec (ui/specs/<class>/<spec>/defaults.siml
// with its default rotation), printed by `wowsimcli siml parse -json`.
func New(templateDir string) (*Engine, error) {
	Register()
	if v := os.Getenv("RAIDIQ_WOWSIMS_REV"); v != "" {
		Version = v
	}
	e := &Engine{templates: map[string]*proto.IndividualSimSettings{}, Playstyles: playstyle.LoadBeside(templateDir)}
	entries, err := os.ReadDir(templateDir)
	if err != nil {
		return nil, err
	}
	for _, ent := range entries {
		name := ent.Name()
		if !strings.HasSuffix(name, ".settings.json") {
			continue
		}
		data, err := os.ReadFile(templateDir + "/" + name)
		if err != nil {
			return nil, err
		}
		s := &proto.IndividualSimSettings{}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(data, s); err != nil {
			return nil, fmt.Errorf("%s: %w (regenerate the template for this engine revision)", name, err)
		}
		e.templates[strings.TrimSuffix(name, ".settings.json")] = s
	}
	return e, nil
}

var _ embed.FS // reserved: templates may be embedded in a release build

func (e *Engine) ID() string              { return "wowsims" }
func (e *Engine) Version() string         { return Version }
func (e *Engine) GameDataVersion() string { return "wowsims-db@" + Version }

// Specs lists the spec keys that have a template.
func (e *Engine) Specs() []string {
	var out []string
	for k := range e.templates {
		out = append(out, k)
	}
	return out
}

// SpecKey names the template for a class and spec, e.g. retribution_paladin.
func SpecKey(classFile, spec string) string {
	return strings.ToLower(spec) + "_" + strings.ToLower(classFile)
}

var raceByName = map[string]proto.Race{
	"human": proto.Race_RaceHuman, "dwarf": proto.Race_RaceDwarf, "gnome": proto.Race_RaceGnome,
	"nightelf": proto.Race_RaceNightElf, "orc": proto.Race_RaceOrc, "undead": proto.Race_RaceUndead,
	"scourge": proto.Race_RaceUndead, "tauren": proto.Race_RaceTauren, "troll": proto.Race_RaceTroll,
	"bloodelf": proto.Race_RaceBloodElf, "highorderskyborne": proto.Race_RaceHighOrderSkyborne,
	"windshaperskyborne": proto.Race_RaceWindshaperSkyborne,
}

// RaceOf maps a snapshot race name to the engine's enum.
func RaceOf(name string) (proto.Race, bool) {
	r, ok := raceByName[strings.ToLower(strings.ReplaceAll(name, " ", ""))]
	return r, ok
}

// EquipmentSpec turns a loadout into the engine's 17-slot item list. Empty
// slots stay as empty entries so positions hold.
func EquipmentSpec(l snapshot.Loadout) *proto.EquipmentSpec {
	items := make([]*proto.ItemSpec, len(snapshot.Slots))
	for i, slot := range snapshot.Slots {
		items[i] = &proto.ItemSpec{}
		if it, ok := l[slot]; ok {
			items[i] = &proto.ItemSpec{Id: it.ItemID, Enchant: it.EnchantID, RandomSuffix: it.SuffixID}
		}
	}
	return &proto.EquipmentSpec{Items: items}
}

// BuildRequest makes the RaidSimRequest for a loadout. It follows what the
// WoWSims site sends for an individual sim (cmd/wowsimcli individualSimRequest):
// the player alone in the first party, the template's buffs and consumables,
// ring enchants dropped without Enchanting.
func (e *Engine) BuildRequest(req engine.Request) (*proto.RaidSimRequest, []string, error) {
	s := req.Snapshot
	prof := s.ActiveProfile()
	key := SpecKey(s.Character.Class.File, prof.Spec)
	prefs := s.Prefs()
	style, styleWarning := e.Playstyles.Resolve(key, prefs.Playstyle)
	if style.WoWSims == "" {
		return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("WoWSims publishes no build for the playstyle %q", style.Label)}
	}
	tmpl := e.templates[style.WoWSims]
	if tmpl == nil {
		return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("no WoWSims template for %s", style.WoWSims)}
	}
	var warnings []string
	if styleWarning != "" {
		warnings = append(warnings, styleWarning)
	}
	settings := googleProto.Clone(tmpl).(*proto.IndividualSimSettings)
	player := settings.Player

	race, ok := RaceOf(s.Character.Race.Name)
	if !ok {
		return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("race %q is not known to WoWSims", s.Character.Race.Name)}
	}
	allowed := false
	for _, r := range core.ClassRaceCapabilities[player.Class] {
		allowed = allowed || r == race
	}
	if !allowed {
		return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("WoWSims does not list %s as a race of this class", s.Character.Race.Name)}
	}
	player.Race = race
	player.Name = s.Character.Name
	player.TalentsString = prof.Talents.String
	player.Equipment = EquipmentSpec(req.Loadout)
	if prefs.Pet != "" {
		name := prefs.Pet
		if p, ok := e.Playstyles.Pet(s.Character.Class.File, prefs.Pet); ok {
			if name = p.WoWSims; name == "" {
				return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("WoWSims cannot simulate the pet %q", p.Label)}
			}
		}
		w, err := ApplyPet(player, name, prefs.PetSacrificed)
		if err != nil {
			return nil, nil, &engine.UnsupportedError{Reason: err.Error()}
		}
		if w != "" {
			warnings = append(warnings, w)
		}
	}
	player.EnableItemSwap = false
	player.ItemSwap = nil

	player.Profession1, player.Profession2 = proto.Profession_ProfessionUnknown, proto.Profession_ProfessionUnknown
	player.Prof1Rank, player.Prof2Rank = 0, 0
	n := 0
	for _, p := range s.Professions {
		v, ok := proto.Profession_value[p.Name]
		if !ok || v == 0 {
			continue
		}
		if n == 0 {
			player.Profession1, player.Prof1Rank = proto.Profession(v), int32(p.Level)
		} else if n == 1 {
			player.Profession2, player.Prof2Rank = proto.Profession(v), int32(p.Level)
		}
		n++
	}
	if len(s.Professions) == 0 {
		warnings = append(warnings, "the snapshot lists no professions; simulated with none")
	}
	if !s.HasProfession("Enchanting") {
		for _, slot := range []int{snapshot.SlotIndex("finger1"), snapshot.SlotIndex("finger2")} {
			player.Equipment.Items[slot].Enchant = 0
		}
	}

	// The engine runs APL rows only. The template carries the spec's default
	// APL; mark it as such and apply the preset's variable overrides the way
	// the site's simple rotation does.
	if player.Rotation == nil || len(player.Rotation.PriorityList) == 0 {
		return nil, nil, &engine.UnsupportedError{Reason: "the WoWSims template holds no rotation"}
	}
	player.Rotation.Type = proto.APLRotation_TypeAPL
	player.Rotation.Simple = nil
	for name, val := range req.Preset.RotationVariables {
		found := false
		for _, v := range player.Rotation.ValueVariables {
			if v.Name == name {
				v.Value = &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: val}}}
				found = true
			}
		}
		if !found {
			warnings = append(warnings, fmt.Sprintf("preset rotation variable %q does not exist in the %s rotation; ignored", name, key))
		}
	}

	debuffs := settings.Debuffs
	if debuffs == nil {
		debuffs = &proto.Debuffs{}
	}
	if len(req.Preset.Debuffs) > 0 {
		base, err := protojson.Marshal(debuffs)
		if err != nil {
			return nil, nil, err
		}
		m := map[string]any{}
		if err := json.Unmarshal(base, &m); err != nil {
			return nil, nil, err
		}
		for k, v := range req.Preset.Debuffs {
			m[k] = v
		}
		merged, _ := json.Marshal(m)
		debuffs = &proto.Debuffs{}
		if err := protojson.Unmarshal(merged, debuffs); err != nil {
			return nil, nil, fmt.Errorf("preset debuffs: %w", err)
		}
	}

	orEmptyParty := settings.PartyBuffs
	if orEmptyParty == nil {
		orEmptyParty = &proto.PartyBuffs{}
	}
	raidBuffs := settings.RaidBuffs
	if raidBuffs == nil {
		raidBuffs = &proto.RaidBuffs{}
	}
	raid := core.SinglePlayerRaidProto(player, orEmptyParty, raidBuffs, debuffs)
	for len(raid.Parties) < 5 {
		raid.Parties = append(raid.Parties, &proto.Party{})
	}
	raid.Tanks = settings.Tanks
	raid.TargetDummies = settings.TargetDummies

	enc := settings.Encounter
	if enc == nil || len(enc.Targets) == 0 {
		return nil, nil, &engine.UnsupportedError{Reason: "the WoWSims template holds no encounter target"}
	}
	enc.Duration = req.Preset.Encounter.DurationSec
	enc.DurationVariation = req.Preset.Encounter.DurationVariationSec

	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  enc,
		SimOptions: &proto.SimOptions{Iterations: req.Iterations, RandomSeed: req.Preset.Seed},
		Type:       proto.SimType_SimTypeIndividual,
	}, warnings, nil
}

// RequestJSON is the request as protojson, for running by hand with
// `wowsimcli sim --infile`.
func (e *Engine) RequestJSON(req engine.Request) ([]byte, error) {
	r, _, err := e.BuildRequest(req)
	if err != nil {
		return nil, err
	}
	return protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(r)
}

func (e *Engine) Simulate(ctx context.Context, req engine.Request) (*engine.Result, error) {
	if err := checkItems(req.Loadout); err != nil {
		return nil, err
	}
	return e.simulate(req)
}

func (e *Engine) simulate(req engine.Request) (*engine.Result, error) {
	r, warnings, err := e.BuildRequest(req)
	if err != nil {
		return nil, err
	}
	res := core.RunRaidSimConcurrent(r)
	if res.GetError() != nil {
		return nil, fmt.Errorf("wowsims: %s", res.Error.Message)
	}
	parties := res.GetRaidMetrics().GetParties()
	if len(parties) == 0 || len(parties[0].Players) == 0 {
		return nil, fmt.Errorf("wowsims: the result holds no player")
	}
	dps := parties[0].Players[0].Dps
	if res.IterationsDone <= 0 || dps == nil {
		return nil, fmt.Errorf("wowsims: no iterations were run")
	}
	return &engine.Result{
		Engine:          e.ID(),
		EngineVersion:   e.Version(),
		GameDataVersion: e.GameDataVersion(),
		DPS:             dps.Avg,
		StdDev:          dps.Stdev,
		StdErr:          engine.StdErrOf(dps.Stdev, res.IterationsDone),
		Iterations:      res.IterationsDone,
		Seed:            req.Preset.Seed,
		AvgDurationSec:  res.AvgIterationDuration,
		Warnings:        warnings,
		SimulatedAt:     time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// checkItems refuses a loadout holding an item the engine's database lacks:
// the engine would otherwise sim the slot as empty and return a low number.
func checkItems(l snapshot.Loadout) error {
	db := gamedata.Load()
	for slot, it := range l {
		if db.Item(it.ItemID) == nil {
			return &engine.UnsupportedError{Reason: fmt.Sprintf("item %d (%s, %s) is not in the WoWSims database", it.ItemID, it.Name, slot)}
		}
	}
	return nil
}

// Supports reports whether a spec key has a template.
func (e *Engine) Supports(specKey string) bool { return e.templates[specKey] != nil }

// ApplyPet sets the hunter pet or the warlock demon a player is simulated with.
// pet is a value name of proto.HunterOptions_PetType or
// proto.WarlockOptions_Summon ("Cat", "Imp"), "none" for no pet, or "" to leave
// the template's. sacrificed (warlocks only) means the demon was sacrificed with
// Demonic Sacrifice before the pull. Call it once the player's talents are set:
// whether a demon can be out beside a sacrificed one depends on them. The
// warning, if any, says what the engine does with the choice.
func ApplyPet(player *proto.Player, pet string, sacrificed bool) (warning string, err error) {
	if pet == "" {
		return "", nil
	}
	if h := player.GetHunter().GetOptions().GetClassOptions(); h != nil {
		v := proto.HunterOptions_PetType_value[pet] // 0 is PetNone
		if v == 0 && pet != "none" {
			return "", fmt.Errorf("WoWSims knows no hunter pet %q", pet)
		}
		h.PetType = proto.HunterOptions_PetType(v)
		if sacrificed {
			warning = "a hunter's pet cannot be sacrificed; simulated with the pet out"
		}
		return warning, nil
	}
	w := player.GetWarlock().GetOptions().GetClassOptions()
	if w == nil {
		if pet == "none" {
			return "", nil
		}
		return "", fmt.Errorf("pet %q: this class has no pet in WoWSims", pet)
	}
	const noDemon = proto.WarlockOptions_NoSummon
	if pet == "none" {
		w.Summon, w.SacrificedDemon = noDemon, noDemon
		return "", nil
	}
	v := proto.WarlockOptions_Summon_value[pet] // 0 is NoSummon
	if v == 0 {
		return "", fmt.Errorf("WoWSims knows no warlock demon %q", pet)
	}
	demon := proto.WarlockOptions_Summon(v)
	talents := &proto.WarlockTalents{}
	(&core.Character{}).FillTalentsProto(talents.ProtoReflect(), player.TalentsString, warlock.TalentTreeSizes)

	if sacrificed && talents.DemonicSacrifice {
		w.SacrificedDemon = demon
		// With Demonic Pact the template's other demon stays out. The same demon out would cancel the sacrifice.
		if !talents.DemonicPact || w.Summon == demon {
			w.Summon = noDemon
		}
		if talents.DemonicPact && w.Summon == noDemon {
			warning = fmt.Sprintf("%s is sacrificed and no demon is out, though Demonic Pact would allow another one", pet)
		}
		return warning, nil
	}
	w.Summon = demon
	if sacrificed {
		warning = "the talents do not include Demonic Sacrifice; simulated with the " + pet + " out"
	}
	// Without Demonic Pact a sacrificed demon means none is out, so the template's sacrifice must go. With it the
	// template's sacrifice of another demon stays, as the project's own builds have it.
	if !talents.DemonicPact || w.SacrificedDemon == demon {
		w.SacrificedDemon = noDemon
	} else if w.SacrificedDemon != noDemon {
		warning = fmt.Sprintf("%s is out and the build's %s stays sacrificed (Demonic Pact)", pet, w.SacrificedDemon)
	}
	return warning, nil
}
