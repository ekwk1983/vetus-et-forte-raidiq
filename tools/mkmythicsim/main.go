// Command mkmythicsim copies the MythicSim request templates and rotations
// RaidIQ uses for each damage spec and playstyle out of the pinned engine
// checkout, and writes variants.json, the list of them. It never edits what it
// copies: every request and rotation is byte for byte a file of
// engines/mythicsim-engine. Run from the repo root:
//
//	go run ./tools/mkmythicsim
//
// presets/mythicsim/README.md says why each source was chosen.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// pinned is the revision the choices below were made at.
const pinned = "f4e200697e54"

const starters = "validation/2026-10-04-builder-starters/"

type spec struct {
	key     string
	catalog string // the spec's name in presets/catalog.json
	class   string // the request's class, checked before copying
	request string // the application request used as template
}

var specs = []spec{
	{"balance_druid", "Balance Druid", "ClassDruid", "fixtures/prepull/balance-druid-skyborne-starfire-3s.request.json"},
	{"feral_druid", "Feral Druid", "ClassDruid", "fixtures/feralheart-20261123/feral-feralheart-4p.request.json"},
	{"beast_mastery_hunter", "Hunter", "ClassHunter", "fixtures/hunter-tuning-20261204/hunter-turret.request.json"},
	{"marksman_hunter", "Marksmanship Hunter", "ClassHunter", "fixtures/hunter-tuning-20261204/marksmanship-hunter.request.json"},
	{"survival_hunter", "Survival Hunter", "ClassHunter", "fixtures/hunter-tuning-20261204/survival-hunter.request.json"},
	{"arcane_mage", "Arcane Mage", "ClassMage", "fixtures/mage/prepared-v2/board-arcane-mage-20261119.request.json"},
	{"fire_mage", "Fire Mage", "ClassMage", "fixtures/mage/prepared-v2/board-fire-mage-20261221.request.json"},
	{"frost_mage", "Frost Mage", "ClassMage", "fixtures/mage/prepared-v2/board-frost-mage-20261221.request.json"},
	{"shadow_priest", "Shadow Priest", "ClassPriest", "fixtures/class-tuning-20261204/shadow-priest.request.json"},
	{"assassination_rogue", "Assassination Rogue", "ClassRogue", "fixtures/rogue-tuning-20261204/assassination-rogue.request.json"},
	{"combat_rogue", "Combat Rogue", "ClassRogue", "fixtures/rogue-tuning-20261204/combat-rogue.request.json"},
	{"subtlety_rogue", "Subtlety Rogue", "ClassRogue", "fixtures/rogue-tuning-20261204/subtlety-rogue.request.json"},
	{"elemental_shaman", "Elemental Shaman", "ClassShaman", "fixtures/class-tuning-20261204/elemental-shaman.request.json"},
	{"enhancement_shaman", "Enhancement Shaman", "ClassShaman", "fixtures/class-tuning-20261204/enhancement-shaman.request.json"},
	{"affliction_warlock", "Affliction Warlock", "ClassWarlock", "fixtures/mage/prepared-v2/production-affliction-warlock-wrack.request.json"},
	{"demonology_warlock", "Demonology Warlock", "ClassWarlock", starters + "demonology-warlock--undead.request.json"},
	{"destruction_warlock", "Destruction Warlock", "ClassWarlock", starters + "destruction-warlock--human.request.json"},
	// The catalog has one entry for both damage trees; its default is "Automatic (Arms or Fury)".
	{"arms_warrior", "DPS Warrior", "ClassWarrior", "tests/classes/warrior/item_swap/arms-board.request.json"},
	{"fury_warrior", "DPS Warrior", "ClassWarrior", "fixtures/mage/prepared-v2/board-warrior-20261126.request.json"},
}

// Retribution keeps the ids RaidIQ has used from the start: "default" is the
// catalog's Basic Ret.
const retributionRequest = "fixtures/paladin/retribution-paladin-unsealed-wrath-command-echoes.request.json"

var retributionRotations = []string{"default", "command", "shockadin"}

type choice struct{ ID, Label, File string }

type catalog struct {
	Specs map[string]struct {
		Default string
		Choices []choice
	}
}

var notWord = regexp.MustCompile(`[^a-z0-9]+`)

// shortID is the id RaidIQ gives a rotation: "default" for the catalog's
// default, otherwise the file's name. A file named default that is not the
// spec's default is named after its label instead.
func shortID(c choice, def string) string {
	if c.ID == def {
		return "default"
	}
	base := strings.TrimSuffix(path.Base(c.File), ".apl.json")
	if base == "default" {
		return strings.Trim(notWord.ReplaceAllString(strings.ToLower(c.Label), "_"), "_")
	}
	return base
}

func main() {
	log.SetFlags(0)
	src := flag.String("src", "engines/mythicsim-engine", "MythicSim engine checkout")
	dst := flag.String("dst", "presets/mythicsim", "where the templates go")
	flag.Parse()

	rev, err := exec.Command("git", "-C", *src, "rev-parse", "--short=12", "HEAD").Output()
	if err != nil {
		log.Fatalf("reading the revision of %s: %v", *src, err)
	}
	if r := strings.TrimSpace(string(rev)); r != pinned {
		log.Printf("WARNING: %s is at %s; the sources were chosen at %s", *src, r, pinned)
	}

	var cat catalog
	data, err := os.ReadFile(filepath.Join(*src, "presets/catalog.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, &cat); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(*dst, "rotations"), 0o755); err != nil {
		log.Fatal(err)
	}
	total := 0
	copyFile := func(from, to string) {
		data, err := os.ReadFile(filepath.Join(*src, from))
		if err != nil {
			log.Fatal(err)
		}
		if !json.Valid(data) {
			log.Fatalf("%s is not valid JSON", from)
		}
		total += len(data)
		to = filepath.Join(*dst, to)
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, data) {
			return
		}
		if err := os.WriteFile(to, data, 0o644); err != nil {
			log.Fatal(err)
		}
	}

	rotations := map[string]map[string]choice{} // spec key -> catalog id -> RaidIQ id and label
	label := map[string]string{}
	for _, c := range cat.Specs {
		for _, ch := range c.Choices {
			label[ch.ID] = ch.Label
		}
	}
	copyRotation := func(key, id, catalogID, file string) {
		if label[catalogID] == "" {
			log.Fatalf("%s: the catalog has no rotation %s", key, catalogID)
		}
		copyFile("presets/"+file, "rotations/"+key+"."+id+".apl.json")
		if rotations[key] == nil {
			rotations[key] = map[string]choice{}
		}
		rotations[key][catalogID] = choice{ID: id, Label: label[catalogID]}
	}

	retribution := spec{"retribution_paladin", "Retribution Paladin", "ClassPaladin", retributionRequest}
	copyFile(retributionRequest, "retribution_paladin.request.json")
	for _, id := range retributionRotations {
		copyRotation(retribution.key, id, "paladin/retribution/"+id, "paladin/retribution/"+id+".apl.json")
	}

	for _, s := range specs {
		checkRequest(filepath.Join(*src, s.request), s.class)
		copyFile(s.request, s.key+".request.json")
		c, ok := cat.Specs[s.catalog]
		if !ok {
			log.Fatalf("%s: the catalog has no spec %q", s.key, s.catalog)
		}
		seen := map[string]bool{}
		var ids []string
		for _, ch := range c.Choices {
			id := shortID(ch, c.Default)
			if seen[id] {
				log.Fatalf("%s: two rotations would be called %q", s.key, id)
			}
			seen[id] = true
			copyRotation(s.key, id, ch.ID, ch.File)
			ids = append(ids, fmt.Sprintf("%s (%s)", id, ch.Label))
		}
		if !seen["default"] {
			log.Fatalf("%s: the catalog's default %q is not among its choices", s.key, c.Default)
		}
		fmt.Printf("%-22s %s\n%-22s %s\n", s.key, s.request, "", strings.Join(ids, ", "))
	}
	// The catalog lists the ranged Survival rotation only under the other hunter specs.
	copyRotation("survival_hunter", "sv", "hunter/dps/sv", "hunter/dps/sv.apl.json")

	writeVariants(*src, *dst, append([]spec{retribution}, specs...), rotations, copyFile)
	fmt.Printf("%d specs, %.1f MB\n", len(specs)+1, float64(total)/1e6)
}

// checkRequest refuses a source that is not one player of the class against one
// target: RaidIQ replaces neither the class nor the targets.
func checkRequest(file, class string) {
	data, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}
	var r struct {
		Encounter struct{ Targets []json.RawMessage }
		Raid      struct {
			Parties []struct {
				Players []struct{ Class string }
			}
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		log.Fatalf("%s: %v", file, err)
	}
	if len(r.Encounter.Targets) != 1 || len(r.Raid.Parties) != 1 || len(r.Raid.Parties[0].Players) != 1 || r.Raid.Parties[0].Players[0].Class != class {
		log.Fatalf("%s is not one %s against one target", file, class)
	}
}
