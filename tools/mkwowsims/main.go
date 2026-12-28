//go:build with_db

// Command mkwowsims writes the WoWSims template of every damage spec from the
// defaults the WoWSims Forever project publishes in its own source:
//
//	go run -tags with_db ./tools/mkwowsims        (from the repo root)
//
// It writes presets/wowsims/<key>.settings.json for each spec's standard build,
// presets/wowsims/<key>@<id>.settings.json for every other one, the list
// presets/wowsims/builds.json, presets/wowsims/SOURCES.md and the synthetic
// fixtures testdata/specs/<key>.raidiq.json. Nothing in a
// template is typed in here: this file only says which published build stands
// for which spec, and repeats how the site applies a build. Where a rule of
// the site lives in TypeScript, `guard` checks that the line it was taken from
// is still there, so a new engine revision fails loudly instead of drifting.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/rogue"
	"github.com/wowsims/forever/sim/siml"
	warlocksim "github.com/wowsims/forever/sim/warlock"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"

	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/snapshot"
)

const (
	engineDir   = "engines/wowsims-forever"
	uiDir       = engineDir + "/ui"
	specsDir    = uiDir + "/specs"
	templateDir = "presets/wowsims"
	fixtureDir  = "testdata/specs"
)

// source says where one spec's template comes from.
type source struct {
	class, spec string // as the addon reports them: MAGE, fire
	id          string // "default", or the id after the @ in the template's name
	label       string // the project's own name of the build, as presets.ts writes it
	build       string // the same, with the gear tier where the project has several
	choice      string // why that build
	make        func(*maker) (*proto.IndividualSimSettings, error)
}

func (s source) key() string { return wowsims.SpecKey(s.class, s.spec) }

// template is the name of the settings file, without its extension.
func (s source) template() string {
	if s.id == "default" {
		return s.key()
	}
	return s.key() + "@" + s.id
}

// maker collects the provenance while a template is made.
type maker struct {
	ts    *tsReader
	files []string
	notes []string
}

func (m *maker) used(path string) string {
	p := strings.TrimPrefix(filepath.ToSlash(path), engineDir+"/")
	if !slices.Contains(m.files, p) {
		m.files = append(m.files, p)
	}
	return path
}

func (m *maker) note(format string, args ...any) {
	m.notes = append(m.notes, fmt.Sprintf(format, args...))
}

var sources = []source{
	{"DRUID", "balance", "default", "Default", "Default", "The spec has one build, `DefaultBuild`, which is defaults.siml.", fromSiml("druid/balance/defaults.siml")},
	{"DRUID", "feral", "default", "Cat", "Cat", "The defaults of the feralcat page. The project publishes no build object for it.", feralCat},
	{"HUNTER", "beast_mastery", "default", "BM", "BM", "The project's only Beast Mastery build (turret with hawks). presets.ts says Beast Mastery deals more damage shooting from range.", hunter("bm.siml", "")},
	{"HUNTER", "marksman", "default", "MM", "MM", "The project's only Marksmanship build (turret).", hunter("mm.siml", "")},
	{"HUNTER", "survival", "default", "SV Weave", "SV Weave", "First of `Builds`, and the hunter page's own default (same talents, gear and playstyle in defaults.siml). SV (turret) and SV Melee also exist.", hunter("sv_weave.siml", "")},
	{"MAGE", "arcane", "default", "Arcane", "Arcane", "The mage page's default talents and rotation. `ArcaneFireBuild` also exists.", tsBuild("mage/dps", "mage", "ArcaneBuild", nil)},
	{"MAGE", "fire", "default", "Fire", "Fire", "The build named Fire. `FFBBuild` (Frostfire Bolt) is a separate build.", tsBuild("mage/dps", "mage", "FireBuild", nil)},
	{"MAGE", "frost", "default", "Frost Incin", "Frost Incin", "First of the two Frost builds; the Go test suite's FrostTalents are close to it. `FrostMedBuild` differs in talents only. The project marks neither as the default.", tsBuild("mage/dps", "mage", "FrostIncinBuild", nil)},
	{"PALADIN", "retribution", "default", "Unsealed Wrath", "Unsealed Wrath", "defaults.siml (which uses builds/unsealed_wrath.siml) with apls/default.apl.siml.", retribution},
	{"PRIEST", "shadow", "default", "Shadow", "Shadow", "The spec has one build, `ShadowBuild`, which is defaults.siml.", fromSiml("priest/dps/defaults.siml")},
	{"ROGUE", "assassination", "default", "Mutilate", "Mutilate, Pre-raid", "The project's only Mutilate talents. Pre-raid tier, as the page's default gear is.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_MUTILATE_ASN", rogueRotation)},
	{"ROGUE", "combat", "default", "Combat Sinister Strike", "Combat Sinister Strike, Pre-raid", "The rogue page's default talents and gear. Combat Backstab and Combat Venom also exist.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_COMBAT_SS", rogueRotation)},
	{"ROGUE", "subtlety", "default", "Subtlety Death Mark", "Subtlety Death Mark, Pre-raid", "The project's only Subtlety build group (Hemorrhage, no Slice and Dice). Hemo Seal Fate has most points in Assassination.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_SUB_HEMO", rogueRotation)},
	{"SHAMAN", "elemental", "default", "Default", "Default", "The spec has one build, `DefaultBuild`, which is defaults.siml.", fromSiml("shaman/elemental/defaults.siml")},
	{"SHAMAN", "enhancement", "default", "Default", "Default", "The spec has one build, `DefaultBuild`, which is defaults.siml.", fromSiml("shaman/enhancement/defaults.siml")},
	{"WARLOCK", "affliction", "default", "Aff (Wrack)", "Aff (Wrack)", "The project's only Affliction build.", warlock("aff_wrack")},
	{"WARLOCK", "demonology", "default", "Demo (Fire Brand)", "Demo (Fire Brand)", "The warlock page's default (`DefaultSimpleRotation`). Demo (Shadow Brand) also exists.", warlock("demo_fire_brand")},
	{"WARLOCK", "destruction", "default", "Destro", "Destro", "The project's only Destruction build.", warlock("destro")},
	{"WARRIOR", "arms", "default", "Arms", "Arms, BiS", "The page's default gear is the BiS tier; this is its Arms build.", tsBuild("warrior/dps", "dpsWarrior", "BiSArmsBuild", warriorRotation)},
	{"WARRIOR", "fury", "default", "Fury", "Fury, BiS", "The page's default gear and talents. Fury 2H is commented out in the project.", tsBuild("warrior/dps", "dpsWarrior", "BiSFuryBuild", warriorRotation)},

	// Every other build the project publishes. Gear tiers of one build are not listed: the player's own gear is used.
	{"HUNTER", "beast_mastery", "turret", "Turret", "BM with the Turret rotation", rotationPreset, hunter("bm.siml", "turret")},
	{"HUNTER", "beast_mastery", "turret_multi", "Turret (Multi-Shot)", "BM with the Turret (Multi-Shot) rotation", rotationPreset, hunter("bm.siml", "turret_multi")},
	{"HUNTER", "marksman", "turret_multi", "Turret (Multi-Shot)", "MM with the Turret (Multi-Shot) rotation", rotationPreset, hunter("mm.siml", "turret_multi")},
	{"HUNTER", "survival", "turret", "SV", "SV", "A build of `Builds`: Survival at range.", hunter("sv.siml", "")},
	{"HUNTER", "survival", "turret_multi", "Turret (Multi-Shot)", "SV with the Turret (Multi-Shot) rotation", rotationPreset, hunter("sv.siml", "turret_multi")},
	{"HUNTER", "survival", "melee", "SV Melee", "SV Melee", "A build of `Builds`: dual wield in melee range, with a pet.", hunter("sv_melee.siml", "")},
	{"HUNTER", "survival", "normal_weave", "Melee Weave (Normal)", "SV Weave with the Melee Weave (Normal) rotation", rotationPreset, hunter("sv_weave.siml", "normal_weave")},
	{"HUNTER", "survival", "clean_weave", "Clean Weave", "SV Weave with the Clean Weave rotation", rotationPreset, hunter("sv_weave.siml", "clean_weave")},
	{"MAGE", "arcane", "arcane_fire", "Arcane Fire", "Arcane Fire", "A build of the mage page.", tsBuild("mage/dps", "mage", "ArcaneFireBuild", nil)},
	{"MAGE", "fire", "frostfire", "FFB", "FFB", "A build of the mage page (Frostfire Bolt).", tsBuild("mage/dps", "mage", "FFBBuild", nil)},
	{"MAGE", "frost", "frost_med", "Frost Med", "Frost Med", "The second Frost build of the mage page.", tsBuild("mage/dps", "mage", "FrostMedBuild", nil)},
	{"PALADIN", "retribution", "holy_shock", "Holy Shock", "Holy Shock", "The page's second build, with the rotation the site picks for Holy Shock talents.", retributionBuild("holy_shock.siml", "holy_shock")},
	{"PALADIN", "retribution", "sor_sof", "Unsealed Wrath SoR/SoF", "Unsealed Wrath with the Unsealed Wrath SoR/SoF rotation", rotationPreset, retributionBuild("unsealed_wrath.siml", "uw_sor_sof")},
	{"ROGUE", "assassination", "hemo_seal_fate", "Hemo Seal Fate", "Hemo Seal Fate, Pre-raid", "A build group of the rogue page. Most of its points are in Assassination.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_HEMO_SF", rogueRotation)},
	{"ROGUE", "combat", "backstab", "Combat Backstab", "Combat Backstab, Pre-raid", "A build group of the rogue page.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_COMBAT_BS", rogueRotation)},
	{"ROGUE", "combat", "venom", "Combat Venom", "Combat Venom, Pre-raid", "A build group of the rogue page.", tsBuild("rogue/dps", "rogue", "PRESET_BUILD_COM_VEN", rogueRotation)},
	{"ROGUE", "subtlety", "slice", "Death Mark with Slice", "Subtlety Death Mark, Pre-raid, with the Death Mark with Slice talents", "The page publishes these talents without a build of their own, and turns Slice and Dice on for them.", rogueSlice},
	{"WARLOCK", "demonology", "shadow_brand", "Demo (Shadow Brand)", "Demo (Shadow Brand)", "A build of the warlock page.", warlock("demo_shadow_brand")},
}

const rotationPreset = "A rotation the page offers as a preset of its own. The project publishes it apart from the build it is laid on here."

// The presets.ts of a source, which holds its label.
func (s source) presets() string {
	dir := map[string]string{"DRUID": "druid/balance", "HUNTER": "hunter/dps", "MAGE": "mage/dps", "PALADIN": "paladin/retribution", "PRIEST": "priest/dps",
		"ROGUE": "rogue/dps", "SHAMAN": "shaman/" + s.spec, "WARLOCK": "warlock/dps", "WARRIOR": "warrior/dps"}[s.class]
	if s.spec == "feral" {
		dir = "druid/feralcat"
	}
	return specsDir + "/" + dir + "/presets.ts"
}

// buildEntry is one line of builds.json.
type buildEntry struct {
	ID       string `json:"id"`
	Template string `json:"template"`
	Label    string `json:"label"`
	Talents  string `json:"talents"`
	// Pet is the demon or pet that counts once the engine has settled a
	// sacrifice: the one out, or the one sacrificed when none is out.
	Pet           string `json:"pet"`
	PetSacrificed bool   `json:"petSacrificed"`
	Default       bool   `json:"default"`
	// SameAsDefault: the build differs from the default in talents and gear
	// only, which RaidIQ takes from the player, so picking it changes nothing.
	SameAsDefault bool   `json:"sameAsDefault"`
	Note          string `json:"note"`
}

// petOf reads the pet of a template, by the rules of resolveSacrifice in sim/warlock/warlock.go.
func petOf(p *proto.Player) (pet string, sacrificed bool, note string) {
	if h := p.GetHunter().GetOptions().GetClassOptions(); h != nil {
		if h.PetType == proto.HunterOptions_PetNone || h.PetUptime <= 0 {
			return "", false, "No pet."
		}
		return h.PetType.String(), false, ""
	}
	w := p.GetWarlock().GetOptions().GetClassOptions()
	if w == nil {
		return "", false, ""
	}
	t := &proto.WarlockTalents{}
	(&core.Character{}).FillTalentsProto(t.ProtoReflect(), p.TalentsString, warlocksim.TalentTreeSizes)
	out, gone := w.Summon, w.SacrificedDemon
	switch {
	case !t.DemonicSacrifice:
		gone = proto.WarlockOptions_NoSummon
	case gone != proto.WarlockOptions_NoSummon && !t.DemonicPact:
		return gone.String(), true, fmt.Sprintf("%s is sacrificed and no demon is out.", gone)
	}
	if out == proto.WarlockOptions_NoSummon {
		return "", false, "No demon."
	}
	if gone != proto.WarlockOptions_NoSummon && gone != out {
		note = fmt.Sprintf("%s is out and %s is sacrificed (Demonic Pact).", out, gone)
	}
	return out.String(), false, note
}

// petNames lists the values of a proto enum except its zero value, no pet.
func petNames(names map[int32]string) []string {
	var out []string
	for i := int32(1); names[i] != ""; i++ {
		out = append(out, names[i])
	}
	if len(out) != len(names)-1 {
		log.Fatalf("the pet enum has gaps: %v", names)
	}
	return out
}

// bare is a template without what RaidIQ replaces with the player's own.
func bare(settings *proto.IndividualSimSettings) *proto.IndividualSimSettings {
	c := googleProto.Clone(settings).(*proto.IndividualSimSettings)
	p := c.Player
	p.TalentsString, p.Equipment, p.Race, p.Profession1, p.Profession2 = "", nil, 0, 0, 0
	return c
}

func main() {
	log.SetFlags(0)
	wowsims.Register()
	db := gamedata.Load()
	reader := &tsReader{root: uiDir, files: map[string]*tsFile{}}
	check(os.MkdirAll(fixtureDir, 0o755))

	var doc strings.Builder
	doc.WriteString("# Where the WoWSims templates come from\n\n" +
		"Written by `go run -tags with_db ./tools/mkwowsims`; do not edit. Paths are inside\n" +
		"`engines/wowsims-forever`. Every value is read from those files when the generator runs.\n" +
		"RaidIQ replaces race, name, talents, gear and professions with the player's own, and the\n" +
		"fight length with the preset's. Everything else below is what the player is simulated with.\n")
	defaults := map[string]*proto.IndividualSimSettings{}
	builds := map[string][]buildEntry{}
	for _, s := range sources {
		m := &maker{ts: reader}
		settings, err := s.make(m)
		if err != nil {
			log.Fatalf("%s: %v", s.template(), err)
		}
		check(verify(s, settings))
		check(guard(s.presets(), "'"+s.label+"'"))
		_, _, spec := talentPoints(s.class, settings.Player.TalentsString)
		if spec != s.spec {
			log.Fatalf("%s: the talents make the addon report %s", s.template(), spec)
		}
		check(os.WriteFile(templateDir+"/"+s.template()+".settings.json", indented(settings), 0o644))
		if s.id == "default" {
			defaults[s.key()] = settings
			fixture, err := makeFixture(db, s, settings)
			if err != nil {
				log.Fatalf("%s: fixture: %v", s.key(), err)
			}
			check(os.WriteFile(fixtureDir+"/"+s.key()+".raidiq.json", fixture, 0o644))
		}
		pet, sacrificed, note := petOf(settings.Player)
		e := buildEntry{ID: s.id, Template: s.template(), Label: s.label, Talents: settings.Player.TalentsString, Pet: pet, PetSacrificed: sacrificed,
			Default: s.id == "default", SameAsDefault: s.id != "default" && googleProto.Equal(bare(settings), bare(defaults[s.key()]))}
		e.Note = strings.TrimSpace(strings.ReplaceAll(s.choice, "`", "") + " " + note)
		if e.SameAsDefault {
			e.Note += " Differs from the default in talents and gear only, which come from the player, so the result is the same."
			m.note("Differs from the default template in talents and gear only, so it simulates a player the same way.")
		}
		builds[s.key()] = append(builds[s.key()], e)

		p := settings.Player
		if mob := settings.Encounter.Targets[0].MobType; mob != 0 {
			m.note("The page's default target is a %s, which effects against that creature type work on; most specs' targets have no type.", strings.TrimPrefix(mob.String(), "MobType"))
		}
		if slices.ContainsFunc(p.GetItemSwap().GetItems(), func(it *proto.ItemSpec) bool { return it.GetId() != 0 }) {
			m.note("The file holds a weapon swap set, which has no effect: RaidIQ turns item swapping off for every spec.")
		}
		fmt.Fprintf(&doc, "\n## %s\n\n- Build: %s\n- Why: %s\n- Talents: `%s`\n- Race and professions: %s, %s, %s\n- Files:\n",
			s.template(), s.build, s.choice, p.TalentsString, raceName(p.Race), p.Profession1, p.Profession2)
		for _, f := range m.files {
			fmt.Fprintf(&doc, "  - `%s`\n", f)
		}
		for _, n := range m.notes {
			fmt.Fprintf(&doc, "- Note: %s\n", n)
		}
		fmt.Printf("%-36s %s\n", s.template(), s.build)
	}
	list, err := json.MarshalIndent(map[string]any{
		"about":  "Written by tools/mkwowsims. Every build of the WoWSims project per spec, and the pet names wowsims.ApplyPet takes besides none.",
		"builds": builds,
		"pets":   map[string][]string{"HUNTER": petNames(proto.HunterOptions_PetType_name), "WARLOCK": petNames(proto.WarlockOptions_Summon_name)},
	}, "", "  ")
	check(err)
	check(os.WriteFile(templateDir+"/builds.json", append(list, '\n'), 0o644))
	check(os.WriteFile(templateDir+"/SOURCES.md", []byte(doc.String()), 0o644))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// verify refuses a template the engine could not run as meant.
func verify(s source, settings *proto.IndividualSimSettings) error {
	p := settings.Player
	switch {
	case p.GetSpec() == nil:
		return fmt.Errorf("%s: no spec options", s.key())
	case len(p.GetRotation().GetPriorityList()) == 0:
		return fmt.Errorf("%s: no rotation", s.key())
	case p.Race == 0 || !slices.Contains(core.ClassRaceCapabilities[p.Class], p.Race):
		return fmt.Errorf("%s: %s is no race of %s", s.key(), p.Race, p.Class)
	case p.Class.String() != "Class"+s.class[:1]+strings.ToLower(s.class[1:]):
		return fmt.Errorf("%s: the template is for %s", s.key(), p.Class)
	case len(p.GetEquipment().GetItems()) != len(snapshot.Slots):
		return fmt.Errorf("%s: %d gear slots", s.key(), len(p.GetEquipment().GetItems()))
	case len(settings.GetEncounter().GetTargets()) != 1:
		return fmt.Errorf("%s: %d targets", s.key(), len(settings.GetEncounter().GetTargets()))
	case p.Consumables == nil || settings.RaidBuffs == nil || settings.PartyBuffs == nil && s.class != "HUNTER" || p.Buffs == nil || settings.Debuffs == nil:
		return fmt.Errorf("%s: consumables, buffs or debuffs are missing", s.key())
	}
	return nil
}

// indented prints a message the way `wowsimcli siml parse -json` does.
func indented(msg googleProto.Message) []byte {
	data, err := protojson.Marshal(msg)
	check(err)
	var b bytes.Buffer
	check(json.Indent(&b, data, "", "  "))
	b.WriteByte('\n')
	return b.Bytes()
}

// guard fails when the site's source no longer holds the lines a rule here repeats.
func guard(path string, lines ...string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	for _, l := range lines {
		if !strings.Contains(src, l) {
			return fmt.Errorf("%s no longer holds %q; check the rule in tools/mkwowsims", path, l)
		}
	}
	return nil
}

// ---- SIML specs ----

func (m *maker) siml(path string) (*siml.File, error) {
	f, err := siml.ReadFile(path)
	return f, m.simlResult(path, f, err)
}

func (m *maker) simlResult(path string, f *siml.File, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, w := range f.Warnings {
		m.note("SIML warning in %s: %s", filepath.Base(path), w.Message)
	}
	return nil
}

// usedFiles records a SIML file on disk and every file its `use` lines reach.
func (m *maker) usedFiles(path string) error {
	f, err := siml.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.used(path)
	for _, u := range f.Uses {
		if err := m.usedFiles(u); err != nil {
			return err
		}
	}
	return nil
}

func fromSiml(rel string) func(*maker) (*proto.IndividualSimSettings, error) {
	return func(m *maker) (*proto.IndividualSimSettings, error) {
		f, err := m.siml(specsDir + "/" + rel)
		if err != nil {
			return nil, err
		}
		return f.Settings, m.usedFiles(specsDir + "/" + rel)
	}
}

// retribution joins the defaults with the default rotation, which defaults.siml
// leaves to the site's simple rotation. The joining file is held in memory.
func retribution(m *maker) (*proto.IndividualSimSettings, error) {
	dir := specsDir + "/paladin/retribution/"
	path := dir + "_raidiq_default.siml"
	src := "siml 1\nspec retribution_paladin\nuse \"defaults.siml\"\nuse \"apls/default.apl.siml\"\n"
	names, err := siml.DefaultNames()
	if err != nil {
		return nil, err
	}
	f, err := siml.Parse(path, []byte(src), names, siml.ReadSource)
	if err := m.simlResult(path, f, err); err != nil {
		return nil, err
	}
	m.note("The rotation's variables keep the values of apls/default.apl.siml; the preset overrides `Has assigned judgement`.")
	return f.Settings, errors.Join(m.usedFiles(dir+"defaults.siml"), m.usedFiles(dir+"apls/default.apl.siml"))
}

// hunter lays a build over the page's defaults. apl names a rotation preset to
// run in place of the build's own.
func hunter(build, apl string) func(*maker) (*proto.IndividualSimSettings, error) {
	return func(m *maker) (*proto.IndividualSimSettings, error) {
		dir := specsDir + "/hunter/dps/"
		base, err := fromSiml("hunter/dps/defaults.siml")(m)
		if err != nil {
			return nil, err
		}
		b, err := fromSiml("hunter/dps/builds/" + build)(m)
		if err != nil {
			return nil, err
		}
		if apl != "" {
			if b.Player.Rotation, err = m.aplFile(dir + "apls/" + apl + ".apl.siml"); err != nil {
				return nil, err
			}
		}
		m.used(dir + "presets.ts")
		m.note("The build is laid over defaults.siml, which gives race, professions, buffs, debuffs and encounter.")
		return base, applyBuild(base, b)
	}
}

// aplFile reads the rotation of an .apl.siml file.
func (m *maker) aplFile(path string) (*proto.APLRotation, error) {
	f, err := m.siml(path)
	if err != nil {
		return nil, err
	}
	return f.Rotation(), m.usedFiles(path)
}

// retributionBuild lays a build and a rotation over the page's defaults. The
// site sets the rotation's variables from the simple rotation of defaults.siml,
// whose values the rotation files hold already.
func retributionBuild(build, apl string) func(*maker) (*proto.IndividualSimSettings, error) {
	return func(m *maker) (*proto.IndividualSimSettings, error) {
		dir := specsDir + "/paladin/retribution/"
		base, err := fromSiml("paladin/retribution/defaults.siml")(m)
		if err != nil {
			return nil, err
		}
		b, err := fromSiml("paladin/retribution/builds/" + build)(m)
		if err != nil {
			return nil, err
		}
		if b.Player.Rotation, err = m.aplFile(dir + "apls/" + apl + ".apl.siml"); err != nil {
			return nil, err
		}
		m.used(dir + "presets.ts")
		m.note("The rotation's variables keep the values of apls/%s.apl.siml; the preset overrides `Has assigned judgement`.", apl)
		return base, applyBuild(base, b)
	}
}

// ---- The site's rules ----

// applyBuild lays a build over a page's defaults, as applyBuild in
// ui/features/settings/model/apply_build.ts does with what
// makePresetSettingsHelper in ui/app/preset_utils.ts reads from the build.
func applyBuild(base, b *proto.IndividualSimSettings) error {
	p, q := base.Player, b.Player
	if q.Equipment != nil {
		p.Equipment = q.Equipment
	}
	if q.TalentsString != "" {
		p.TalentsString = q.TalentsString
	}
	if q.Rotation != nil {
		p.Rotation = q.Rotation
	}
	if q.Consumables != nil {
		p.Consumables = q.Consumables
	}
	if q.Buffs != nil {
		p.Buffs = q.Buffs
	}
	if q.Spec != nil { // a file without spec options states no player settings
		p.Spec = q.Spec
		p.DistanceFromTarget = q.DistanceFromTarget
		if q.Race != 0 {
			p.Race = q.Race
		}
		if q.Profession1 != 0 {
			p.Profession1 = q.Profession1
		}
		if q.Profession2 != 0 {
			p.Profession2 = q.Profession2
		}
		if q.ReactionTimeMs != 0 {
			p.ReactionTimeMs, p.ReactionTimeMaxMs = q.ReactionTimeMs, q.ReactionTimeMaxMs
		}
		if q.ChannelClipDelayMs != 0 || q.ChannelClipDelayMaxMs != 0 {
			p.ChannelClipDelayMs, p.ChannelClipDelayMaxMs = q.ChannelClipDelayMs, q.ChannelClipDelayMaxMs
		}
	}
	if b.RaidBuffs != nil {
		base.RaidBuffs = b.RaidBuffs
	}
	if b.PartyBuffs != nil {
		base.PartyBuffs = b.PartyBuffs
	}
	if b.Debuffs != nil {
		base.Debuffs = b.Debuffs
	}
	if b.Encounter != nil {
		base.Encounter = b.Encounter
	}
	if q.ItemSwap != nil || q.InFrontOfTarget {
		return fmt.Errorf("the build sets an item swap or a position, which this generator does not carry")
	}
	return nil
}

// defaultEncounter is Encounter.defaultEncounterProto of ui/sim/raid/encounter.ts.
func (m *maker) defaultEncounter() (map[string]any, error) {
	file := m.used(uiDir + "/sim/raid/encounter.ts")
	if err := guard(file, "...ENCOUNTER_DEFAULTS,", "zoneId: 16597,",
		"areaTypes: [AreaType.AreaTypeForestGrassland, AreaType.AreaTypeMountainous],",
		"const target = raidTargetProto();\n\t\ttarget.stats[Stat.StatBlockValue] = 54;"); err != nil {
		return nil, err
	}
	if err := guard(engineDir+"/tools/database/gen_sim_tables_ts.go",
		`data.RaidTargetJSON = compactProtoJSON(presetTarget("Default/Raid Target").TunedConfig())`); err != nil {
		return nil, err
	}
	defaults := m.used(uiDir + "/sim/constants/encounter.ts")
	if err := guard(defaults, "\tduration: 180,\n\tdurationVariation: 5,\n\texecuteProportion20: 0.2,\n\texecuteProportion35: 0.35,\n}"); err != nil {
		return nil, err
	}
	preset := core.GetPresetTargetWithPath("Default/Raid Target")
	if preset == nil {
		return nil, fmt.Errorf("the engine has no Raid Target")
	}
	m.used(engineDir + "/sim/encounters/register_all.go")
	target := preset.TunedConfig()
	target.Stats[stats.BlockValue] = 54
	enc := &proto.Encounter{Duration: 180, DurationVariation: 5, ExecuteProportion_20: 0.2, ExecuteProportion_35: 0.35,
		ZoneId: 16597, AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous},
		Targets: []*proto.Target{target}}

	// The SIML defaults write the encounter out in full. They hold older numbers for the boss's own attacks, which
	// never reach a damage dealer behind it. Everything a player's damage depends on must be the same for all specs.
	written, err := siml.ReadFile(specsDir + "/druid/balance/defaults.siml")
	if err != nil {
		return nil, err
	}
	mine, theirs := googleProto.Clone(enc).(*proto.Encounter), googleProto.Clone(written.Settings.Encounter).(*proto.Encounter)
	for _, t := range append(mine.Targets, theirs.Targets...) {
		t.Stats[stats.AttackPower] = 0
		t.MinBaseDamage, t.DamageSpread, t.SwingSpeed, t.CreatureMeleeDamageMod = 0, 0, 0, 0
	}
	if !googleProto.Equal(mine, theirs) {
		return nil, fmt.Errorf("the default encounter differs from the one in druid/balance/defaults.siml:\n%s\n%s",
			protojson.Format(enc), protojson.Format(written.Settings.Encounter))
	}
	return toMap(enc)
}

func toMap(msg googleProto.Message) (map[string]any, error) {
	data, err := protojson.Marshal(msg)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	return out, json.Unmarshal(data, &out)
}

// settingsOf reads the maps the TypeScript reader gives as a settings message.
// An unknown field or enum name is an error.
func settingsOf(m map[string]any) (*proto.IndividualSimSettings, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	s := &proto.IndividualSimSettings{}
	return s, protojson.Unmarshal(data, s)
}

// The player options of presets.ts and the Player fields they set.
var optionFields = map[string]string{
	"race": "race", "profession1": "profession1", "profession2": "profession2", "distanceFromTarget": "distanceFromTarget",
	"reactionTime": "reactionTimeMs", "reactionTimeMax": "reactionTimeMaxMs",
	"channelClipDelay": "channelClipDelayMs", "channelClipDelayMax": "channelClipDelayMaxMs",
	"reactionTimeMs": "reactionTimeMs", "reactionTimeMaxMs": "reactionTimeMaxMs",
	"channelClipDelayMs": "channelClipDelayMs", "channelClipDelayMaxMs": "channelClipDelayMaxMs",
}

// pageDefaults is what applyIndividualDefaults in
// ui/features/settings/model/apply_defaults.ts sets from the `defaults` of a
// spec.ts, without the gear, talents and rotation, which the build brings.
func (m *maker) pageDefaults(dir, specField, class string) (*proto.IndividualSimSettings, error) {
	if err := guard(uiDir+"/sim/player/player.ts", "this.setReactionTime(150);\n\t\t\tthis.setReactionTimeMax(350);"); err != nil {
		return nil, err
	}
	if err := guard(uiDir+"/features/settings/model/apply_defaults.ts",
		"player.setRace(config.defaults.other?.race || player.getPlayerClass().races[0]);",
		"player.setProfession1(config.defaults.other?.profession1 || Profession.Engineering);",
		"sim.encounter.applyDefaults();"); err != nil {
		return nil, err
	}
	spec, err := m.ts.file(m.used(specsDir + "/" + dir + "/spec.ts"))
	if err != nil {
		return nil, err
	}
	m.used(specsDir + "/" + dir + "/presets.ts")
	m.used(uiDir + "/features/settings/model/consumables_auto_gen.ts")
	get := map[string]any{}
	for _, f := range []string{"consumables", "specOptions", "raidBuffs", "partyBuffs", "individualBuffs", "debuffs", "other"} {
		if get[f], err = spec.specDefault(f); err != nil {
			return nil, err
		}
	}
	player := map[string]any{
		"class": class, "consumables": get["consumables"], "buffs": get["individualBuffs"],
		specField:        map[string]any{"options": get["specOptions"]},
		"reactionTimeMs": 150, "reactionTimeMaxMs": 350,
	}
	other := get["other"].(map[string]any)
	for k, v := range other {
		if optionFields[k] == "" {
			return nil, fmt.Errorf("defaults.other.%s is not known to this generator", k)
		}
		player[optionFields[k]] = v
	}
	if other["race"] == nil {
		first := core.ClassRaceCapabilities[proto.Class(proto.Class_value[class])][0]
		player["race"] = first.String()
		m.note("The page states no race, so the site takes the class's first, %s (sim/core/character_constants.go).", raceName(first))
	}
	if other["profession1"] == nil {
		player["profession1"] = "Engineering"
		m.note("The page states no professions, so the site takes Engineering alone (ui/features/settings/model/apply_defaults.ts).")
	}
	enc, err := m.defaultEncounter()
	if err != nil {
		return nil, err
	}
	return settingsOf(map[string]any{"player": player, "raidBuffs": get["raidBuffs"], "partyBuffs": get["partyBuffs"],
		"debuffs": get["debuffs"], "encounter": enc})
}

// ---- presets.ts specs ----

type rotationRule func(m *maker, dir string, simple map[string]any, talents string) (*proto.APLRotation, error)

func (m *maker) readJSON(ref any, msg googleProto.Message) error {
	path, ok := ref.(fileRef)
	if !ok {
		return fmt.Errorf("a %T where a file was expected", ref)
	}
	data, err := os.ReadFile(m.used(string(path)))
	if err != nil {
		return err
	}
	if err := protojson.Unmarshal(data, msg); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// tsBuild lays a `makePresetBuild` constant of presets.ts over the page's
// defaults. simple turns a simple rotation into its priority list.
func tsBuild(dir, specField, name string, simple rotationRule) func(*maker) (*proto.IndividualSimSettings, error) {
	return func(m *maker) (*proto.IndividualSimSettings, error) {
		class := strings.Split(dir, "/")[0]
		base, err := m.pageDefaults(dir, specField, "Class"+strings.ToUpper(class[:1])+class[1:])
		if err != nil {
			return nil, err
		}
		presets, err := m.ts.file(specsDir + "/" + dir + "/presets.ts")
		if err != nil {
			return nil, err
		}
		v, err := presets.constant(name)
		if err != nil {
			return nil, err
		}
		call, ok := v.(tsCall)
		if !ok || call.fn != "makePresetBuild" {
			return nil, fmt.Errorf("%s is no preset build", name)
		}
		m.note("The build is `%s` of presets.ts, laid over `defaults` of spec.ts.", name)

		player, over := map[string]any{}, map[string]any{}
		over["player"] = player
		if v, _, err = call.field(1, "talents"); err != nil {
			return nil, err
		}
		talents, err := member(v, []string{"data"})
		if err != nil {
			return nil, err
		}
		player["talentsString"] = talents

		settings, _, err := call.field(1, "settings")
		if err != nil {
			return nil, err
		}
		set, ok := settings.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s: no settings", name)
		}
		for k, v := range set {
			switch k {
			case "name":
			case "consumables", "buffs":
				player[k] = v
			case "raidBuffs", "partyBuffs", "debuffs":
				over[k] = v
			case "specOptions":
				player[specField] = map[string]any{"options": v}
			case "playerOptions":
				for o, x := range v.(map[string]any) {
					if optionFields[o] == "" {
						return nil, fmt.Errorf("player option %s is not known to this generator", o)
					}
					player[optionFields[o]] = x
				}
			default:
				return nil, fmt.Errorf("setting %s is not known to this generator", k)
			}
		}
		b, err := settingsOf(over)
		if err != nil {
			return nil, err
		}

		gear, _, err := call.field(1, "gear")
		if err != nil {
			return nil, err
		}
		ref, err := member(gear, []string{"gear"})
		if err != nil {
			return nil, err
		}
		b.Player.Equipment = &proto.EquipmentSpec{}
		if err := m.readJSON(ref, b.Player.Equipment); err != nil {
			return nil, err
		}

		rot, _, err := call.field(1, "rotation")
		if err != nil {
			return nil, err
		}
		rc, ok := rot.(tsCall)
		if !ok {
			return nil, fmt.Errorf("%s: no rotation", name)
		}
		switch {
		case rc.fn == "makePresetAPLRotation":
			if ref, err = rc.arg(1); err != nil {
				return nil, err
			}
			b.Player.Rotation = &proto.APLRotation{}
			err = m.readJSON(ref, b.Player.Rotation)
		case rc.fn == "makePresetSimpleRotation" && simple != nil:
			var opts any
			if opts, err = rc.arg(2); err != nil {
				return nil, err
			}
			b.Player.Rotation, err = simple(m, dir, opts.(map[string]any), b.Player.TalentsString)
		default:
			err = fmt.Errorf("%s: a %s", name, rc.fn)
		}
		if err != nil {
			return nil, err
		}
		return base, applyBuild(base, b)
	}
}

// presetRotation reads the rotation file behind a makePresetAPLRotation constant.
func (m *maker) presetRotation(dir, name string) (*proto.APLRotation, error) {
	presets, err := m.ts.file(specsDir + "/" + dir + "/presets.ts")
	if err != nil {
		return nil, err
	}
	v, err := presets.constant(name)
	if err != nil {
		return nil, err
	}
	call, ok := v.(tsCall)
	if !ok || call.fn != "makePresetAPLRotation" {
		return nil, fmt.Errorf("%s is no rotation preset", name)
	}
	ref, err := call.arg(1)
	if err != nil {
		return nil, err
	}
	rot := &proto.APLRotation{}
	return rot, m.readJSON(ref, rot)
}

func flag(simple map[string]any, name string) bool { v, _ := simple[name].(bool); return v }

// rogueRotation is `simpleRotation` of rogue/dps/spec.ts.
func rogueRotation(m *maker, dir string, simple map[string]any, talents string) (*proto.APLRotation, error) {
	toggles := [][2]string{{"Use Slice and Dice", "useSliceAndDice"}, {"Start In Stealth", "startInStealth"},
		{"Use Backstab", "useBackstab"}, {"Use Expose Armor", "useExposeArmor"}}
	lines := []string{"const rotation = AplUtils.withSpellIds(Presets.DEFAULT_APL.rotation.rotation!, bookRanks);",
		"const useSliceAndDice = player.getTalents().improvedSliceAndDice === 3;"}
	for _, t := range toggles {
		lines = append(lines, fmt.Sprintf("'%s': String(simple.%s),", t[0], t[1]))
	}
	if err := guard(specsDir+"/"+dir+"/spec.ts", lines...); err != nil {
		return nil, err
	}
	if flag(simple, "useBackstabRank9") || flag(simple, "useEviscerateRank9") {
		return nil, fmt.Errorf("the build turns on book ranks, which this generator does not swap in")
	}
	// The page also sets Slice and Dice from the talents. The build must agree, or the site would show another rotation.
	t := &proto.RogueTalents{}
	(&core.Character{}).FillTalentsProto(t.ProtoReflect(), talents, rogue.TalentTreeSizes)
	if flag(simple, "useSliceAndDice") != (t.ImprovedSliceAndDice == 3) {
		return nil, fmt.Errorf("useSliceAndDice is %v with %d points in Improved Slice and Dice", flag(simple, "useSliceAndDice"), t.ImprovedSliceAndDice)
	}
	rot, err := m.presetRotation(dir, "DEFAULT_APL")
	if err != nil {
		return nil, err
	}
	var said []string
	for _, tg := range toggles {
		val, found := fmt.Sprint(flag(simple, tg[1])), false
		for _, v := range rot.ValueVariables {
			if v.Name == tg[0] {
				v.Value = &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: val}}}
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("the rotation has no variable %q", tg[0])
		}
		said = append(said, tg[0]+" = "+val)
	}
	m.note("Rotation variables set by the build's simple rotation: %s.", strings.Join(said, ", "))
	return rot, nil
}

// rogueSlice is the Subtlety build with the talents preset that takes Improved
// Slice and Dice, for which the page turns Slice and Dice on (derivedSettings).
func rogueSlice(m *maker) (*proto.IndividualSimSettings, error) {
	const dir = "rogue/dps"
	settings, err := tsBuild(dir, "rogue", "PRESET_BUILD_SUB_HEMO", rogueRotation)(m)
	if err != nil {
		return nil, err
	}
	presets, err := m.ts.file(specsDir + "/" + dir + "/presets.ts")
	if err != nil {
		return nil, err
	}
	v, err := presets.constant("TALENTS_SUB_WITH_SLICE")
	if err != nil {
		return nil, err
	}
	talents, err := member(v, []string{"data"})
	if err != nil {
		return nil, err
	}
	m.notes = m.notes[:len(m.notes)-1] // the rotation is made again with the page's Slice and Dice rule
	m.note("Talents are `TALENTS_SUB_WITH_SLICE` of presets.ts.")
	settings.Player.TalentsString = talents.(string)
	settings.Player.Rotation, err = rogueRotation(m, dir, map[string]any{"useSliceAndDice": true}, talents.(string))
	return settings, err
}

// warriorRotation is `simpleRotation` of warrior/dps/spec.ts.
func warriorRotation(m *maker, dir string, simple map[string]any, _ string) (*proto.APLRotation, error) {
	sunder, _ := simple["sunderArmor"].(enumValue)
	groups := []struct {
		name, expr string
		shown      bool
	}{
		{"Recklessness ON/OFF", "useRecklessness", flag(simple, "useRecklessness")},
		{"Stance Dance ON/OFF", "useStanceDance", flag(simple, "useStanceDance")},
		{"Sunder Armor", "sunderArmor != WarriorSunder.WarriorSunderNone", sunder != "WarriorSunderNone"},
		{"Sunder Armor: Refresh", "sunderArmor == WarriorSunder.WarriorSunderMaintain", sunder == "WarriorSunderMaintain"},
		{"Overpower Weaving", "useOverpower", flag(simple, "useOverpower")},
		{"Rend Weave ON/OFF", "useRend", flag(simple, "useRend")},
		{"Hamstring Weave ON/OFF", "useHamstring", flag(simple, "useHamstring")},
	}
	lines := []string{"let preset = Presets.ARMS_DEFAULT_ROTATION;", "preset = Presets.FURY_DEFAULT_ROTATION;"}
	for _, g := range groups {
		lines = append(lines, fmt.Sprintf("setGroupShown(rotation, '%s', %s);", g.name, g.expr))
	}
	if err := guard(specsDir+"/"+dir+"/spec.ts", lines...); err != nil {
		return nil, err
	}
	if _, ok := proto.WarriorSunder_value[string(sunder)]; !ok {
		return nil, fmt.Errorf("sunderArmor is %q", sunder)
	}
	if flag(simple, "useHeroicStrikeRank9") || flag(simple, "useBattleShoutRank7") {
		return nil, fmt.Errorf("the build turns on book ranks, which this generator does not swap in")
	}
	name := map[any]string{enumValue("DpsWarriorSpecArms"): "ARMS_DEFAULT_ROTATION", enumValue("DpsWarriorSpecFury"): "FURY_DEFAULT_ROTATION"}[simple["spec"]]
	if name == "" {
		return nil, fmt.Errorf("the simple rotation is for %v", simple["spec"])
	}
	rot, err := m.presetRotation(dir, name)
	if err != nil {
		return nil, err
	}
	var said []string
	for _, g := range groups {
		for _, item := range rot.PriorityList {
			if item.GetAction().GetGroupReference().GetGroupName() == g.name {
				item.Hide = !g.shown
				said = append(said, fmt.Sprintf("%s %s", g.name, map[bool]string{true: "shown", false: "hidden"}[g.shown]))
				break
			}
		}
	}
	m.note("Rotation groups set by the build's simple rotation: %s.", strings.Join(said, ", "))
	return rot, nil
}

func warlock(build string) func(*maker) (*proto.IndividualSimSettings, error) {
	return func(m *maker) (*proto.IndividualSimSettings, error) {
		base, err := m.pageDefaults("warlock/dps", "warlock", "ClassWarlock")
		if err != nil {
			return nil, err
		}
		b := &proto.IndividualSimSettings{}
		if err := m.readJSON(fileRef(specsDir+"/warlock/dps/builds/"+build+".build.json"), b); err != nil {
			return nil, err
		}
		m.notes = nil // the build states the race
		m.note("The build file is laid over `defaults` of spec.ts, which gives only what the file leaves out (timings, encounter).")
		return base, applyBuild(base, b)
	}
}

func feralCat(m *maker) (*proto.IndividualSimSettings, error) {
	dir := "druid/feralcat"
	base, err := m.pageDefaults(dir, "feralCatDruid", "ClassDruid")
	if err != nil {
		return nil, err
	}
	spec, err := m.ts.file(specsDir + "/" + dir + "/spec.ts")
	if err != nil {
		return nil, err
	}
	talents, err := spec.specDefault("talents")
	if err != nil {
		return nil, err
	}
	gear, err := spec.specDefault("gear")
	if err != nil {
		return nil, err
	}
	base.Player.TalentsString = talents.(string)
	gf, err := m.siml(m.used(string(gear.(fileRef))))
	if err != nil {
		return nil, err
	}
	base.Player.Equipment = gf.Equipment()

	// presets.ts makes JVMES_APL from this file, and spec.ts makes it the default.
	apl := specsDir + "/" + dir + "/apls/adaptive.apl.siml"
	if err := errors.Join(
		guard(specsDir+"/"+dir+"/presets.ts", "import AdaptiveApl from './apls/adaptive.apl.siml';", "makePresetAPLRotation('Adaptive Cat', AdaptiveApl)",
			"encounter.duration = 180;\nencounter.durationVariation = 5;\n"),
		guard(specsDir+"/"+dir+"/spec.ts", "aplRotation: Presets.JVMES_APL.rotation.rotation!,", "encounter: Presets.DefaultEncounter,")); err != nil {
		return nil, err
	}
	rf, err := m.siml(apl)
	if err != nil {
		return nil, err
	}
	base.Player.Rotation = rf.Rotation()
	m.note("Left out: the page's weapon swap set (Manual Crowd Pummeler, item 9449). RaidIQ turns item swapping off for every spec.")
	return base, m.usedFiles(apl)
}

// ---- Fixtures ----

func raceName(r proto.Race) string { return strings.TrimPrefix(r.String(), "Race") }

var factions = map[proto.Race]string{
	proto.Race_RaceHuman: "Alliance", proto.Race_RaceDwarf: "Alliance", proto.Race_RaceNightElf: "Alliance", proto.Race_RaceGnome: "Alliance",
	proto.Race_RaceHighOrderSkyborne: "Alliance", proto.Race_RaceOrc: "Horde", proto.Race_RaceUndead: "Horde", proto.Race_RaceTauren: "Horde",
	proto.Race_RaceTroll: "Horde", proto.Race_RaceWindshaperSkyborne: "Horde",
}

// talentPoints gives a talents string with all three trees, the points in each,
// and the spec the addon would report: the first tree with the most points.
func talentPoints(class, talents string) (string, []int, string) {
	points := []int{0, 0, 0}
	for i, tree := range strings.Split(talents, "-") {
		for _, c := range tree {
			points[i] += int(c - '0')
		}
	}
	for strings.Count(talents, "-") < 2 { // the project drops empty trees at the end; the snapshot format wants all three
		talents += "-"
	}
	return talents, points, specTrees[class][slices.Index(points, slices.Max(points))]
}

// makeFixture writes a template's own gear, talents, race and professions as a
// character snapshot. Names come from the game data.
func makeFixture(db *gamedata.DB, s source, settings *proto.IndividualSimSettings) ([]byte, error) {
	p := settings.Player
	gear := map[string]snapshot.Item{}
	for i, it := range p.Equipment.Items {
		if it.GetId() == 0 {
			continue
		}
		item := db.Item(it.Id)
		if item == nil {
			return nil, fmt.Errorf("item %d is not in the database", it.Id)
		}
		e := snapshot.Item{ItemID: it.Id, Name: item.Name, EnchantID: it.Enchant, SuffixID: it.RandomSuffix}
		if it.Enchant != 0 {
			e.EnchantName = db.EnchantName(it.Enchant, item.Type)
		}
		gear[snapshot.Slots[i]] = e
	}
	talents, points, _ := talentPoints(s.class, p.TalentsString)
	snap := &snapshot.Snapshot{
		Schema: snapshot.SchemaName, SchemaVersion: snapshot.SchemaVersion, SnapshotAt: "2026-12-28T00:00:00Z",
		AddonVersion: "synthetic-fixture", Source: "manual", Client: snapshot.Client{Flavor: "forever"},
		Character: snapshot.Character{Name: "Synthetic Fixture " + s.key(), Realm: "Not A Real Character", Faction: factions[p.Race],
			Race: snapshot.Race{Name: raceName(p.Race)}, Class: snapshot.Class{ID: int(classIDs[s.class]), File: s.class}, Level: 60},
		Profiles: []snapshot.Profile{{ID: "active", Label: "Synthetic: WoWSims default build " + s.build, Active: true, Spec: s.spec,
			Talents: snapshot.Talents{String: talents, Points: points}, Equipment: gear}},
		Inventory: &snapshot.Inventory{Bags: []snapshot.Item{}, Bank: []snapshot.Item{}},
	}
	for _, prof := range []proto.Profession{p.Profession1, p.Profession2} {
		if prof != 0 {
			snap.Professions = append(snap.Professions, snapshot.Profession{Name: prof.String(), Level: 300, MaxLevel: 300})
		}
	}
	if err := snap.Validate(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	return append(data, '\n'), err
}

// The client's class IDs.
var classIDs = map[string]int32{"WARRIOR": 1, "PALADIN": 2, "HUNTER": 3, "ROGUE": 4, "PRIEST": 5, "SHAMAN": 7, "MAGE": 8, "WARLOCK": 9, "DRUID": 11}

// The spec names the addon reports, by talent tree.
var specTrees = map[string][3]string{
	"DRUID": {"balance", "feral", "restoration"}, "HUNTER": {"beast_mastery", "marksman", "survival"}, "MAGE": {"arcane", "fire", "frost"},
	"PALADIN": {"holy", "protection", "retribution"}, "PRIEST": {"holy_disc", "holy_disc", "shadow"},
	"ROGUE": {"assassination", "combat", "subtlety"}, "SHAMAN": {"elemental", "enhancement", "restoration"},
	"WARLOCK": {"affliction", "demonology", "destruction"}, "WARRIOR": {"arms", "fury", "protection"},
}
