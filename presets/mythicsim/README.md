# MythicSim templates

Written by `go run ./tools/mkmythicsim` from sage3648/mythicsim-forever-engine (MIT) at revision
6015392c959a. Every `.json` here is a byte for byte copy of a file of that checkout; nothing is
written by hand. Do not edit them: change the table in `tools/mkmythicsim/main.go` and rerun.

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

## Doubtful

- **Arms, `default`**: the catalog has one "DPS Warrior" entry whose default is "Automatic (Arms or
  Fury)", file `dps_reck`. That file is the Fury rotation: it never casts Mortal Strike, and the
  application's own Arms board does not run it. For an Arms warrior set `mythicsimRotation` to
  `arms` in the encounter preset.
- **Survival, `default`**: the catalog's default is the dual wield melee playstyle, and the template
  goes with it (Raptor, 5 yards). A ranged or weaving Survival hunter needs another rotation id, and
  still gets the melee template's pet, ammunition and distance.
- **Marksmanship**: the board request ran the experimental Survival weave rotation; RaidIQ runs the
  catalog default instead, with the board's buffs and consumables.
- **Pets**: the addon does not report one. Hunters and warlocks are simulated with the template's,
  and each result carries a warning naming it. An Affliction or Destruction warlock without
  Demonic Sacrifice is simulated with no demon and no sacrifice bonus, which is too low.
- **Demonology and Destruction** use October consumables and party buffs.
- **Weapon stones, oils and poisons** are the template's, whatever weapon the player holds.
- **A feral druid in bear gear** is simulated as a cat.
