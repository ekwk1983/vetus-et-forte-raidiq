package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"

	"raidiq/internal/engine/mythicsim"
)

const (
	classOptions = "validation/2026-10-04-class-options/"
	october      = "The request is the application's of October 2026: older consumables and party buffs than the default's, and it keeps the 1% hit suppression the default's turns off. Its DPS is not comparable with the default's to within a few percent."
)

// variant is one playstyle of a spec besides its default. The engine's catalog
// names the rotations; which request and talents go with one is decided here,
// and always points at a file of the checkout.
type variant struct {
	id       string
	rotation string // the rotation's id in presets/catalog.json
	request  string // the application request; empty = the spec's default template
	talents  string // the request the playstyle's talents come from; empty = the template's, noTalents = none usable
	note     string
}

// noTalents marks a playstyle whose only published talents are of October's
// trees, which the engine refuses by now. variants.json leaves them empty.
const (
	noTalents  = "none"
	oldTalents = "The checkout's only talents for it are of October 2026's trees and the engine refuses them, so none are listed."
)

// defaultRotation is the rotation RaidIQ runs by default where that is not the
// catalog's default.
var defaultRotation = map[string]string{
	"arms_warrior":        "warrior/dps/arms",
	"survival_hunter":     "hunter/dps/survival_light_weave",
	"retribution_paladin": "paladin/retribution/command",
}

var variants = map[string][]variant{
	"balance_druid": {{id: "starfire_no_eclipse", rotation: "druid/balance/default"}},
	"feral_druid":   {{id: "simple_vael", rotation: "druid/feralcat/simple_vael", note: "Made for the Vaelastrasz fight."}},
	"beast_mastery_hunter": {
		{id: "mm", rotation: "hunter/dps/mm", note: offSpec},
		{id: "sv", rotation: "hunter/dps/sv", note: offSpec},
		{id: "melee_weave", rotation: "hunter/dps/melee_weave"},
		{id: "survival_weave", rotation: "hunter/dps/survival_weave"},
		{id: "light_weave", rotation: "hunter/dps/survival_light_weave"},
		{id: "melee", rotation: "hunter/dps/sv_melee", request: classOptions + "hunter--hunterstyle-melee.request.json", note: "Melee at 5 yards with the Cat. " + october},
	},
	"marksman_hunter": {
		{id: "bm", rotation: "hunter/dps/bm", note: offSpec},
		{id: "sv", rotation: "hunter/dps/sv", note: offSpec},
		{id: "melee_weave", rotation: "hunter/dps/melee_weave"},
		{id: "survival_weave", rotation: "hunter/dps/survival_weave", note: "The rotation the default template's own request carries."},
		{id: "light_weave", rotation: "hunter/dps/survival_light_weave"},
		{id: "melee", rotation: "hunter/dps/sv_melee", request: classOptions + "marksmanship-hunter--hunterstyle-melee.request.json", note: "Melee at 5 yards, no pet. " + october},
	},
	"survival_hunter": {
		{id: "turret", rotation: "hunter/dps/sv", request: classOptions + "survival-hunter--hunterstyle-ranged.request.json", note: "Ranged at 12 yards, no pet. The catalog lists this rotation under the other hunter specs. " + october},
		{id: "melee", rotation: "hunter/dps/sv_melee", request: "fixtures/hunter-tuning-20261204/survival-hunter-melee.request.json", note: "Dual wield at 5 yards with a Raptor."},
		{id: "melee_first_weave", rotation: "hunter/dps/sv_melee_weave", request: "fixtures/hunter-tuning-20261204/survival-hunter-melee.request.json", note: "Run on the melee playstyle's request. The checkout has no talents for it: with the melee build's, listed here, it is very low."},
		{id: "melee_weave", rotation: "hunter/dps/melee_weave"},
		{id: "survival_weave", rotation: "hunter/dps/survival_weave"},
	},
	"arcane_mage": {
		{id: "fire", rotation: "mage/dps/fire", note: offSpec},
		{id: "fire_lowrank", rotation: "mage/dps/fire_lowrank", note: offSpec},
		{id: "frost", rotation: "mage/dps/frost", note: offSpec},
		{id: "frostfire", rotation: "mage/dps/frostfire", note: offSpec},
	},
	"fire_mage": {
		{id: "fire_lowrank", rotation: "mage/dps/fire_lowrank"},
		{id: "arcane", rotation: "mage/dps/arcane", note: offSpec},
		{id: "frost", rotation: "mage/dps/frost", note: offSpec},
		{id: "frostfire", rotation: "mage/dps/frostfire", talents: noTalents,
			note: "The application's Frostfire request differs from its Fire request of the same day only in talents and rotation. " + oldTalents},
	},
	"frost_mage": {
		{id: "arcane", rotation: "mage/dps/arcane", note: offSpec},
		{id: "fire", rotation: "mage/dps/fire", note: offSpec},
		{id: "fire_lowrank", rotation: "mage/dps/fire_lowrank", note: offSpec},
		{id: "frostfire", rotation: "mage/dps/frostfire", note: "The Frostfire build itself has most of its points in Fire; see fire_mage."},
	},
	"retribution_paladin": {
		{id: "basic", rotation: "paladin/retribution/default"},
		{id: "shockadin", rotation: "paladin/retribution/shockadin", talents: "fixtures/paladin/item-swap/shockadin-mcp-to-one-hander.request.json",
			note: "The application's Shockadin request differs from the default template only in talents, potion, gear and rotation. Its opener swaps out Manual Crowd Pummeler; RaidIQ simulates no item swap."},
	},
	"shadow_priest": {
		{id: "smite", rotation: "priest/dps/smite", talents: starters + "smite-priest--human.request.json",
			note: "The application's Smite build has most of its points in Discipline, so a priest playing it may not be recognised as Shadow. It differs from the Shadow build of the same day only in talents, rotation and Judgement of the Crusader."},
	},
	"assassination_rogue": {
		{id: "hemorrhage", rotation: "rogue/dps/forever_hemorrhage"},
		{id: "sinister_strike", rotation: "rogue/dps/combat_sinister_strike"},
		{id: "backstab", rotation: "rogue/dps/combat_backstab"},
		{id: "venom", rotation: "rogue/dps/venom", talents: noTalents,
			note: "The Venom request differs from the Mutilate request of the same day only in talents and rotation. " + oldTalents},
	},
	"combat_rogue": {
		{id: "sinister_strike_sweaty", rotation: "rogue/dps/combat_sinister_strike_sweaty"},
		{id: "expose_armor", rotation: "rogue/dps/combat_sinister_strike_iea", request: "fixtures/mage/prepared-v2/combat-improved-expose-armor.request.json", talents: noTalents,
			note: "The rogue keeps Expose Armor up, so this request has no Sunder Armor from the raid. " + oldTalents + " " + october},
		{id: "backstab", rotation: "rogue/dps/combat_backstab", note: "Needs a dagger in the main hand."},
		{id: "backstab_sweaty", rotation: "rogue/dps/combat_backstab_sweaty", note: "Needs a dagger in the main hand."},
		{id: "mutilate", rotation: "rogue/dps/forever_mutilate", note: offSpec},
		{id: "hemorrhage", rotation: "rogue/dps/forever_hemorrhage", note: offSpec},
	},
	"subtlety_rogue": {
		{id: "backstab", rotation: "rogue/dps/combat_backstab", note: "Needs a dagger in the main hand."},
		{id: "backstab_sweaty", rotation: "rogue/dps/combat_backstab_sweaty", note: "Needs a dagger in the main hand."},
		{id: "mutilate", rotation: "rogue/dps/forever_mutilate", note: offSpec},
	},
	"affliction_warlock": {
		{id: "demonic_pact", rotation: "warlock/dps/demonic_pact", note: offSpec},
		{id: "ds_ruin", rotation: "warlock/dps/ds_ruin", note: offSpec},
		{id: "shadow_and_flame", rotation: "warlock/dps/destruction_conflag", note: offSpec},
	},
	"demonology_warlock": {
		{id: "affliction", rotation: "warlock/dps/affliction", note: offSpec},
		{id: "ds_ruin", rotation: "warlock/dps/ds_ruin"},
		{id: "shadow_and_flame", rotation: "warlock/dps/destruction_conflag", note: offSpec},
		{id: "fire", rotation: "warlock/dps/demonic_pact_fire", request: classOptions + "demonology-warlock--demon-Imp.request.json",
			note: "Imp out, Voidwalker sacrificed by Demonic Pact. The application's later fire board sacrifices the Succubus (fire damage) and uses a Firestone, but the checkout has it only against five targets, so this is probably low."},
	},
	"destruction_warlock": {
		{id: "ds_ruin", rotation: "warlock/dps/ds_ruin"},
		{id: "affliction", rotation: "warlock/dps/affliction", note: offSpec},
		{id: "demonic_pact", rotation: "warlock/dps/demonic_pact", note: offSpec},
		{id: "fire", rotation: "warlock/dps/destruction_fire", request: classOptions + "destruction-warlock--demon-Succubus.request.json",
			note: "Succubus sacrificed (fire damage) and a fire elixir. The checkout has no fire talents: with the default build's, listed here, it is low."},
	},
	"arms_warrior": {
		{id: "automatic", rotation: "warrior/dps/dps_reck", note: "In practice a Fury rotation: it never casts Mortal Strike."},
		{id: "no_reck", rotation: "warrior/dps/dps_no_reck", note: "In practice a Fury rotation: it never casts Mortal Strike."},
	},
	"fury_warrior": {
		{id: "no_reck", rotation: "warrior/dps/dps_no_reck"},
		{id: "arms", rotation: "warrior/dps/arms", note: offSpec},
	},
}

const offSpec = "Another spec's rotation, offered by the application for this one; expect it to be low."

type entry struct {
	ID            string `json:"id"`
	Template      string `json:"template"`
	Rotation      string `json:"rotation"`
	Label         string `json:"label"`
	Talents       string `json:"talents"`
	Pet           string `json:"pet"`
	PetSacrificed bool   `json:"petSacrificed"`
	Default       bool   `json:"default"`
	Note          string `json:"note"`
}

// player is what variants.json quotes from a request.
type player struct {
	TalentsString string
	Hunter        struct {
		Options struct{ ClassOptions struct{ PetType string } }
	}
	Warlock struct {
		Options struct {
			ClassOptions struct {
				Summon          string
				SacrificeSummon bool
			}
		}
	}
}

func readPlayer(file, class string) player {
	checkRequest(file, class)
	data, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}
	var r struct {
		Raid struct{ Parties []struct{ Players []player } }
	}
	if err := json.Unmarshal(data, &r); err != nil {
		log.Fatalf("%s: %v", file, err)
	}
	return r.Raid.Parties[0].Players[0]
}

// writeVariants copies the variant requests and writes variants.json. rotations
// gives, per spec, RaidIQ's id and the label of each rotation copied for it.
func writeVariants(src, dst string, all []spec, rotations map[string]map[string]choice, copyFile func(from, to string)) {
	specs := map[string][]entry{}
	for _, s := range all {
		add := func(id, rotation, request, template, talents, note string) {
			r, ok := rotations[s.key][rotation]
			if !ok {
				log.Fatalf("%s %s: no rotation %s was copied", s.key, id, rotation)
			}
			for _, e := range specs[s.key] {
				if e.ID == id {
					log.Fatalf("%s: two playstyles are called %q", s.key, id)
				}
			}
			p := readPlayer(filepath.Join(src, request), s.class)
			e := entry{ID: id, Template: template, Rotation: r.ID, Label: r.Label, Talents: p.TalentsString, Default: id == "default", Note: note}
			if talents == noTalents {
				e.Talents = ""
			} else if talents != "" {
				e.Talents = readPlayer(filepath.Join(src, talents), s.class).TalentsString
			}
			switch s.class {
			case "ClassHunter":
				e.Pet = p.Hunter.Options.ClassOptions.PetType
			case "ClassWarlock":
				e.Pet = p.Warlock.Options.ClassOptions.Summon
				e.PetSacrificed = p.Warlock.Options.ClassOptions.SacrificeSummon
			}
			specs[s.key] = append(specs[s.key], e)
		}

		def := defaultRotation[s.key]
		if def == "" {
			for id, r := range rotations[s.key] {
				if r.ID == "default" {
					def = id
				}
			}
		}
		add("default", def, s.request, s.key, "", "")
		copied := map[string]string{} // request -> template, so two playstyles share a file
		for _, v := range variants[s.key] {
			request, template := s.request, s.key
			if v.request != "" {
				request = v.request
				if template = copied[request]; template == "" {
					template = s.key + "@" + v.id
					checkRequest(filepath.Join(src, request), s.class)
					copyFile(request, template+".request.json")
					copied[request] = template
				}
			}
			add(v.id, v.rotation, request, template, v.talents, v.note)
		}
	}

	checkPets(src)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(map[string]any{
		"about": "Written by tools/mkmythicsim. The playstyles MythicSim offers per spec, and the pet names mythicsim.ApplyPet takes besides none.",
		"specs": specs,
		"pets":  map[string][]string{"HUNTER": mythicsim.HunterPets, "WARLOCK": mythicsim.WarlockDemons},
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "variants.json"), buf.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}

// checkPets refuses pet names the engine's schema does not have. The schema also
// has a Felguard, which the engine does not simulate.
func checkPets(src string) {
	data, err := os.ReadFile(filepath.Join(src, "data/proto-schema.json"))
	if err != nil {
		log.Fatal(err)
	}
	var schema struct {
		Enums map[string][]struct{ Name string }
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		log.Fatal(err)
	}
	for enum, names := range map[string][]string{
		"proto.HunterOptions.PetType": mythicsim.HunterPets,
		"proto.WarlockOptions.Summon": mythicsim.WarlockDemons,
	} {
		var known []string
		for _, v := range schema.Enums[enum] {
			known = append(known, v.Name)
		}
		sort.Strings(known)
		for _, n := range names {
			if i := sort.SearchStrings(known, n); i == len(known) || known[i] != n {
				log.Fatalf("%s has no %q", enum, n)
			}
		}
	}
}
