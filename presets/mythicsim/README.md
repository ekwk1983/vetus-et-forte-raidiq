# MythicSim templates

Written by `go run ./tools/mkmythicsim` from sage3648/mythicsim-forever-engine (MIT) at revision
6015392c959a. Every request and rotation here is a byte for byte copy of a file of that checkout;
nothing is written by hand. `variants.json` is generated and quotes talents, pets and labels from
those files. Do not edit them: change the tables in `tools/mkmythicsim/main.go` and `variants.go`
and rerun.

RaidIQ takes from a template: the raid, party and personal buffs, boss debuffs, consumables, food
(sent as `bonusStats`), class options (pet, armor, imbue), distance, reaction time and the target.
It replaces race, name, talents, gear, professions, rotation, fight length, iterations and seed,
drops the item swap set, and applies the encounter preset's debuff overrides.

## How a source was chosen

The checkout holds the application's own requests in two kinds:

- **Board requests**: what the application builds for its live tier list boards, from its reference
  builds. Fixtures of November and December 2026. They carry the application's later defaults: the
  full party totems, newer consumables, and `noHitSuppression` (no 1% hit suppression on melee and
  ranged attacks), as the Retribution template does.
- **Builder starters**: `validation/2026-10-04-builder-starters`, a fresh build of 4 October 2026.
  Same reference builds, older defaults.

The newest single target board request of the spec is used; a starter only where the checkout has
none (Demonology, Destruction).

## Per spec

Rotation `default` is the choice `presets/catalog.json` marks as the spec's default. `template` is
the rotation inside the request itself.

| Key | Request | What it is | Rotation ids (catalog label) |
|---|---|---|---|
| balance_druid | `fixtures/prepull/balance-druid-skyborne-starfire-3s` | trinket board, 4 Nov, High Order Skyborne; only its own rotation's Starfire precast was moved | `default` Launch, `starfire_no_eclipse` Starfire (no Eclipse) |
| feral_druid | `fixtures/feralheart-20261123/feral-feralheart-4p` | live Feral board, 23 Nov, with four Feralheart pieces put on | `default` Feral, `simple_vael` Simple Vaelastrasz |
| beast_mastery_hunter | `fixtures/hunter-tuning-20261204/hunter-turret` | live board, 3 to 4 Dec; Cat | `default` Beast Mastery, `mm`, `sv`, `melee_weave`, `survival_weave`, `survival_light_weave` (the weaves are marked Experimental), `sv_melee` |
| marksman_hunter | `fixtures/hunter-tuning-20261204/marksmanship-hunter` | live board, 3 to 4 Dec; no pet | `default` Marksmanship, `bm`, `sv`, `melee_weave`, `survival_weave`, `survival_light_weave`, `sv_melee` |
| survival_hunter | `fixtures/hunter-tuning-20261204/survival-hunter` | live board, 3 to 4 Dec; weave, no pet, 11 yards. RaidIQ runs it with `survival_light_weave` (the rotation this request itself carries), to match the WoWSims Survival default (weave) | `default` Survival (melee), `melee_weave`, `survival_weave`, `survival_light_weave`, `sv_melee_weave` |
| arcane_mage | `fixtures/mage/prepared-v2/board-arcane-mage-20261119` | board, 19 Nov | `default` Arcane, `fire`, `fire_lowrank`, `frost`, `frostfire` |
| fire_mage | `fixtures/mage/prepared-v2/board-fire-mage-20261221` | board, 21 Dec | `default` Fire, `fire_lowrank`, `arcane`, `frost`, `frostfire` |
| frost_mage | `fixtures/mage/prepared-v2/board-frost-mage-20261221` | board, 21 Dec | `default` Frost, `arcane`, `fire`, `fire_lowrank`, `frostfire` |
| retribution_paladin | `fixtures/paladin/retribution-paladin-unsealed-wrath-command-echoes` | a request in the application's shape, Unsealed Wrath seal twisting | `default` Basic Ret, `command` Seal of Command (slow two-hander) |
| shadow_priest | `fixtures/class-tuning-20261204/shadow-priest` | live board, 6 Dec | `default` Shadow, `smite` |
| assassination_rogue | `fixtures/rogue-tuning-20261204/assassination-rogue` | live board, 6 Dec | `default` Mutilate, `forever_hemorrhage`, `combat_sinister_strike`, `combat_backstab`, `venom` |
| combat_rogue | `fixtures/rogue-tuning-20261204/combat-rogue` | live board, 6 Dec | `default` Sinister Strike, `combat_sinister_strike_sweaty`, `combat_sinister_strike_iea`, `combat_backstab`, `combat_backstab_sweaty`, `forever_mutilate`, `forever_hemorrhage` |
| subtlety_rogue | `fixtures/rogue-tuning-20261204/subtlety-rogue` | live board, 6 Dec | `default` Hemorrhage, `combat_backstab`, `combat_backstab_sweaty`, `forever_mutilate` |
| elemental_shaman | `fixtures/class-tuning-20261204/elemental-shaman` | live board, 6 Dec | `default` Default, `elehance` (Experimental) |
| enhancement_shaman | `fixtures/class-tuning-20261204/enhancement-shaman` | live board, 6 Dec; Windfury Weapon main hand | `default` Default |
| affliction_warlock | `fixtures/mage/prepared-v2/production-affliction-warlock-wrack` | production Affliction board (undated, by 4 Nov); Imp sacrificed | `default` Affliction, `demonic_pact`, `ds_ruin`, `destruction_conflag` |
| demonology_warlock | `validation/2026-10-04-builder-starters/demonology-warlock--undead` | starter, 4 Oct; Succubus out, Imp sacrificed by Demonic Pact | `default` Demonic Pact, `affliction`, `ds_ruin`, `destruction_conflag`, `demonic_pact_fire` |
| destruction_warlock | `validation/2026-10-04-builder-starters/destruction-warlock--human` | starter, 4 Oct; Imp sacrificed | `default` Shadow and Flame, `ds_ruin`, `affliction`, `demonic_pact`, `destruction_fire` |
| arms_warrior | `tests/classes/warrior/item_swap/arms-board` | the Arms board's reference (undated) | `default` Automatic (Arms or Fury), `arms`, `dps_no_reck` |
| fury_warrior | `fixtures/mage/prepared-v2/board-warrior-20261126` | Fury board, 26 Nov | `default` Automatic (Arms or Fury), `arms`, `dps_no_reck` |

Paths are without `.request.json`. Rotations come from `presets/<class>/.../<file>.apl.json`; an id
other than `default` is the file's name.

## Playstyles

`variants.json` lists every playstyle per spec: the template, the rotation to run with it, the
application's label, its talents and its pet. Its `default` entry is what RaidIQ runs without a
choice: the catalog's default, except Arms (`arms`), Survival (`survival_light_weave`) and
Retribution (`command`).

A playstyle has a request of its own (`<key>@<id>.request.json`) only where the application's
differs in more than race, gear, talents and rotation. The class options corpus
(`validation/2026-10-04-class-options`: the reference builds rebuilt for every choice of the
interface) shows that choosing another rotation changes nothing else, so the others run on the
default template.

| Template | Request | Differs from the default in |
|---|---|---|
| survival_hunter@melee | `fixtures/hunter-tuning-20261204/survival-hunter-melee` (live board, December) | 5 yards, Raptor, off hand stone, Trueshot Aura, no flask |
| survival_hunter@turret | `validation/2026-10-04-class-options/survival-hunter--hunterstyle-ranged` | 12 yards, October settings |
| beast_mastery_hunter@melee | `validation/2026-10-04-class-options/hunter--hunterstyle-melee` | 5 yards, no flask, October settings |
| marksman_hunter@melee | `validation/2026-10-04-class-options/marksmanship-hunter--hunterstyle-melee` | 5 yards, no flask, October settings |
| combat_rogue@expose_armor | `fixtures/mage/prepared-v2/combat-improved-expose-armor` | no Sunder Armor from the raid, October settings |
| demonology_warlock@fire | `validation/2026-10-04-class-options/demonology-warlock--demon-Imp` | Imp out, Voidwalker sacrificed by Demonic Pact |
| destruction_warlock@fire | `validation/2026-10-04-class-options/destruction-warlock--demon-Succubus` | Succubus sacrificed, fire elixir |

"October settings" are older consumables and party buffs, and no `noHitSuppression`: do not compare
such a playstyle with the December default to within a few percent.

Two rotations are copied beyond the spec's own list for this: `survival_hunter.sv` (the catalog has
it under the other hunter specs) and `retribution_paladin.shockadin`.

Smite and Shockadin talents come from another request than the template: Smite
(`validation/2026-10-04-builder-starters/smite-priest--human`), Shockadin
(`fixtures/paladin/item-swap/shockadin-mcp-to-one-hander`). None are listed for Frostfire, Venom and
Expose Armor: the only ones in the checkout are of October's trees, and the engine refuses them.

Left out:

- **Elemental, Elehance melee weave**: the checkout has it only against two and three targets.
- **Enhancement, dual wield and other imbues**: no playstyle in the catalog. The dual wield
  requests are engine test fixtures with the two-hander build's talents, not the application's.
- **Two-handed Fury**: no application request was found.

## Pets

`player.hunter.options.classOptions.petType` holds a hunter's pet, `PetNone` for none.
`player.warlock.options.classOptions.summon` holds a warlock's demon, `NoSummon` for none, and
`sacrificeSummon` beside it says it is sacrificed before the pull. `pactSacrifice` is the demon
Demonic Pact sacrifices while another is out. `variants.json` lists the names. The engine's schema
also has `Felguard`, which the engine does not simulate.

## Doubtful

- **Arms, rotation `default`**: the catalog has one "DPS Warrior" entry whose default is "Automatic
  (Arms or Fury)", file `dps_reck`. That file is the Fury rotation: it never casts Mortal Strike,
  and the application's own Arms board does not run it. RaidIQ runs `arms` for an Arms warrior.
- **October talents**: the engine takes the Smite talents and those of the class options requests,
  but the talent trees changed since, so points may sit elsewhere than their author meant. It matters
  only to who copies the talents: RaidIQ simulates the player's own.
- **Fire Demonology**: the application's December fire board (`fixtures/forever-gaps/
  demonology-warlock-aoe-board-20261203`) sacrifices the Succubus and uses a Firestone, but has five
  targets, so the October request is used.
- **Marksmanship**: the board request ran the experimental Survival weave rotation; RaidIQ runs the
  catalog default instead, with the board's buffs and consumables.
- **Pets**: unless the player picks one, hunters and warlocks are simulated with the template's, and
  the result carries a warning naming it. An Affliction or Destruction warlock without
  Demonic Sacrifice is simulated with no demon and no sacrifice bonus, which is too low.
- **Demonology and Destruction** use October consumables and party buffs.
- **Weapon stones, oils and poisons** are the template's, whatever weapon the player holds.
- **A feral druid in bear gear** is simulated as a cat.
