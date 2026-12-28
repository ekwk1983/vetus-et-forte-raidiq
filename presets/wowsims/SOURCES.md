# Where the WoWSims templates come from

Written by `go run -tags with_db ./tools/mkwowsims`; do not edit. Paths are inside
`engines/wowsims-forever`. Every value is read from those files when the generator runs.
RaidIQ replaces race, name, talents, gear and professions with the player's own, and the
fight length with the preset's. Everything else below is what the player is simulated with.

## balance_druid

- Build: Default
- Why: The spec has one build, `DefaultBuild`, which is defaults.siml.
- Talents: `5532220115001321--5553`
- Race and professions of the fixture: WindshaperSkyborne, Enchanting, Leatherworking
- Files:
  - `ui/specs/druid/balance/defaults.siml`

## feral_druid

- Build: Cat
- Why: The defaults of the feralcat page. The project publishes no build object for it.
- Talents: `050021-53200032123012125001-055`
- Race and professions of the fixture: Tauren, Engineering, Enchanting
- Files:
  - `ui/specs/druid/feralcat/spec.ts`
  - `ui/specs/druid/feralcat/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/druid/feralcat/gear_sets/cat.gear.siml`
  - `ui/specs/druid/feralcat/apls/adaptive.apl.siml`
- Note: Left out: the page's weapon swap set (Manual Crowd Pummeler, item 9449). RaidIQ turns item swapping off for every spec.

## beast_mastery_hunter

- Build: BM
- Why: The project's only Beast Mastery build (turret with hawks). presets.ts says Beast Mastery deals more damage shooting from range.
- Talents: `5320001505101251-00530502014`
- Race and professions of the fixture: Orc, Engineering, Blacksmithing
- Files:
  - `ui/specs/hunter/dps/defaults.siml`
  - `ui/specs/hunter/dps/gear_sets/prebis_weave.gear.siml`
  - `ui/specs/hunter/dps/builds/bm.siml`
  - `ui/specs/hunter/dps/gear_sets/prebis_turret.gear.siml`
  - `ui/specs/hunter/dps/apls/turret_hawk.apl.siml`
  - `ui/specs/hunter/dps/apls/turret.apl.siml`
  - `ui/specs/hunter/dps/apls/walk_in.apl.siml`
  - `ui/specs/hunter/dps/apls/common.apl.siml`
  - `ui/specs/hunter/dps/apls/track.apl.siml`
  - `ui/specs/hunter/dps/presets.ts`
- Note: The build is laid over defaults.siml, which gives race, professions, buffs, debuffs and encounter.
- Note: The page's default target is a Dragonkin, which effects against that creature type work on; most specs' targets have no type.

## marksman_hunter

- Build: MM
- Why: The project's only Marksmanship build (turret).
- Talents: `502-0053552501520051-5`
- Race and professions of the fixture: Orc, Engineering, Blacksmithing
- Files:
  - `ui/specs/hunter/dps/defaults.siml`
  - `ui/specs/hunter/dps/gear_sets/prebis_weave.gear.siml`
  - `ui/specs/hunter/dps/builds/mm.siml`
  - `ui/specs/hunter/dps/gear_sets/prebis_turret.gear.siml`
  - `ui/specs/hunter/dps/apls/turret.apl.siml`
  - `ui/specs/hunter/dps/apls/walk_in.apl.siml`
  - `ui/specs/hunter/dps/apls/common.apl.siml`
  - `ui/specs/hunter/dps/apls/track.apl.siml`
  - `ui/specs/hunter/dps/presets.ts`
- Note: The build is laid over defaults.siml, which gives race, professions, buffs, debuffs and encounter.
- Note: The page's default target is a Dragonkin, which effects against that creature type work on; most specs' targets have no type.

## survival_hunter

- Build: SV Weave
- Why: First of `Builds`, and the hunter page's own default (same talents, gear and playstyle in defaults.siml). SV (turret) and SV Melee also exist.
- Talents: `-00530501114-500230230050221051`
- Race and professions of the fixture: Orc, Engineering, Blacksmithing
- Files:
  - `ui/specs/hunter/dps/defaults.siml`
  - `ui/specs/hunter/dps/gear_sets/prebis_weave.gear.siml`
  - `ui/specs/hunter/dps/builds/sv_weave.siml`
  - `ui/specs/hunter/dps/apls/default.apl.siml`
  - `ui/specs/hunter/dps/apls/weave_common.apl.siml`
  - `ui/specs/hunter/dps/apls/walk_in.apl.siml`
  - `ui/specs/hunter/dps/apls/common.apl.siml`
  - `ui/specs/hunter/dps/apls/pull.apl.siml`
  - `ui/specs/hunter/dps/apls/track.apl.siml`
  - `ui/specs/hunter/dps/presets.ts`
- Note: The build is laid over defaults.siml, which gives race, professions, buffs, debuffs and encounter.
- Note: The page's default target is a Dragonkin, which effects against that creature type work on; most specs' targets have no type.

## arcane_mage

- Build: Arcane
- Why: The mage page's default talents and rotation. `ArcaneFireBuild` also exists.
- Talents: `050205223101311531-5500003-003`
- Race and professions of the fixture: Human, Engineering, Tailoring
- Files:
  - `ui/specs/mage/dps/spec.ts`
  - `ui/specs/mage/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/mage/dps/gear_sets/raidArcane.gear.json`
  - `ui/specs/mage/dps/apls/arcane.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The build is `ArcaneBuild` of presets.ts, laid over `defaults` of spec.ts.

## fire_mage

- Build: Fire
- Why: The build named Fire. `FFBBuild` (Frostfire Bolt) is a separate build.
- Talents: `0502052001001-55500001230133031-003`
- Race and professions of the fixture: Human, Engineering, Tailoring
- Files:
  - `ui/specs/mage/dps/spec.ts`
  - `ui/specs/mage/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/mage/dps/gear_sets/raidFire.gear.json`
  - `ui/specs/mage/dps/apls/deepFire.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The build is `FireBuild` of presets.ts, laid over `defaults` of spec.ts.

## frost_mage

- Build: Frost Incin
- Why: First of the two Frost builds; the Go test suite's FrostTalents are close to it. `FrostMedBuild` differs in talents only. The project marks neither as the default.
- Talents: `203205-3-053500031121331251`
- Race and professions of the fixture: Human, Engineering, Tailoring
- Files:
  - `ui/specs/mage/dps/spec.ts`
  - `ui/specs/mage/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/mage/dps/gear_sets/raidFrost.gear.json`
  - `ui/specs/mage/dps/apls/frost.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The build is `FrostIncinBuild` of presets.ts, laid over `defaults` of spec.ts.

## retribution_paladin

- Build: Unsealed Wrath
- Why: defaults.siml (which uses builds/unsealed_wrath.siml) with apls/default.apl.siml.
- Talents: `050050002-503-05233011201301351`
- Race and professions of the fixture: Human, Engineering, Blacksmithing
- Files:
  - `ui/specs/paladin/retribution/defaults.siml`
  - `ui/specs/paladin/retribution/builds/unsealed_wrath.siml`
  - `ui/specs/paladin/retribution/gear_sets/p1_unsealed_wrath.gear.siml`
  - `ui/specs/paladin/retribution/buffs.siml`
  - `ui/specs/paladin/retribution/apls/default.apl.siml`
- Note: The rotation's variables keep the values of apls/default.apl.siml; the preset overrides `Has assigned judgement`.

## shadow_priest

- Build: Shadow
- Why: The spec has one build, `ShadowBuild`, which is defaults.siml.
- Talents: `00530200103-3-50042201251312051`
- Race and professions of the fixture: Human, Enchanting, Tailoring
- Files:
  - `ui/specs/priest/dps/defaults.siml`

## assassination_rogue

- Build: Mutilate, Pre-raid
- Why: The project's only Mutilate talents. Pre-raid tier, as the page's default gear is.
- Talents: `00530311231251031-32030302020103-001`
- Race and professions of the fixture: Human, Engineering, ProfessionUnknown
- Files:
  - `ui/specs/rogue/dps/spec.ts`
  - `ui/specs/rogue/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/rogue/dps/gear_sets/muti/muti_preraid.gear.json`
  - `ui/specs/rogue/dps/apls/default.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The page states no professions, so the site takes Engineering alone (ui/features/settings/model/apply_defaults.ts).
- Note: The build is `PRESET_BUILD_MUTILATE_ASN` of presets.ts, laid over `defaults` of spec.ts.
- Note: Rotation variables set by the build's simple rotation: Use Slice and Dice = true, Start In Stealth = false, Use Backstab = false, Use Expose Armor = false.

## combat_rogue

- Build: Combat Sinister Strike, Pre-raid
- Why: The rogue page's default talents and gear. Combat Backstab and Combat Venom also exist.
- Talents: `00530320201-3200132202012321551`
- Race and professions of the fixture: Human, Engineering, ProfessionUnknown
- Files:
  - `ui/specs/rogue/dps/spec.ts`
  - `ui/specs/rogue/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/rogue/dps/gear_sets/sinister/sinister_preraid.gear.json`
  - `ui/specs/rogue/dps/apls/default.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The page states no professions, so the site takes Engineering alone (ui/features/settings/model/apply_defaults.ts).
- Note: The build is `PRESET_BUILD_COMBAT_SS` of presets.ts, laid over `defaults` of spec.ts.
- Note: Rotation variables set by the build's simple rotation: Use Slice and Dice = true, Start In Stealth = false, Use Backstab = false, Use Expose Armor = false.

## subtlety_rogue

- Build: Subtlety Death Mark, Pre-raid
- Why: The project's only Subtlety build group (Hemorrhage, no Slice and Dice). Hemo Seal Fate has most points in Assassination.
- Talents: `005320012-320002-025210231321101151`
- Race and professions of the fixture: Human, Engineering, ProfessionUnknown
- Files:
  - `ui/specs/rogue/dps/spec.ts`
  - `ui/specs/rogue/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/rogue/dps/gear_sets/hemo/hemo_preraid.gear.json`
  - `ui/specs/rogue/dps/apls/default.apl.json`
- Note: The page states no race, so the site takes the class's first, Human (sim/core/character_constants.go).
- Note: The page states no professions, so the site takes Engineering alone (ui/features/settings/model/apply_defaults.ts).
- Note: The build is `PRESET_BUILD_SUB_HEMO` of presets.ts, laid over `defaults` of spec.ts.
- Note: Rotation variables set by the build's simple rotation: Use Slice and Dice = false, Start In Stealth = false, Use Backstab = false, Use Expose Armor = false.

## elemental_shaman

- Build: Default
- Why: The spec has one build, `DefaultBuild`, which is defaults.siml.
- Talents: `3500331023101351-04-053150001001`
- Race and professions of the fixture: WindshaperSkyborne, Leatherworking, Enchanting
- Files:
  - `ui/specs/shaman/elemental/defaults.siml`

## enhancement_shaman

- Build: Default
- Why: The spec has one build, `DefaultBuild`, which is defaults.siml.
- Talents: `053303102-055030110051212151-01`
- Race and professions of the fixture: Dwarf, Engineering, Leatherworking
- Files:
  - `ui/specs/shaman/enhancement/defaults.siml`
- Note: The page's default target is a Mechanical, which effects against that creature type work on; most specs' targets have no type.
- Note: The file holds a weapon swap set, which has no effect: RaidIQ turns item swapping off for every spec.

## affliction_warlock

- Build: Aff (Wrack)
- Why: The project's only Affliction build.
- Talents: `25500020135201351-0050203001-05`
- Race and professions of the fixture: Orc, Engineering, Tailoring
- Files:
  - `ui/specs/warlock/dps/spec.ts`
  - `ui/specs/warlock/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/warlock/dps/builds/aff_wrack.build.json`
- Note: The build file is laid over `defaults` of spec.ts, which gives only what the file leaves out (timings, encounter).

## demonology_warlock

- Build: Demo (Fire Brand)
- Why: The warlock page's default (`DefaultSimpleRotation`). Demo (Shadow Brand) also exists.
- Talents: `011-0305003201220301351-0050055003`
- Race and professions of the fixture: Orc, Engineering, Tailoring
- Files:
  - `ui/specs/warlock/dps/spec.ts`
  - `ui/specs/warlock/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/warlock/dps/builds/demo_fire_brand.build.json`
- Note: The build file is laid over `defaults` of spec.ts, which gives only what the file leaves out (timings, encounter).

## destruction_warlock

- Build: Destro
- Why: The project's only Destruction build.
- Talents: `2550002013--0050355103101351`
- Race and professions of the fixture: Orc, Engineering, Tailoring
- Files:
  - `ui/specs/warlock/dps/spec.ts`
  - `ui/specs/warlock/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/warlock/dps/builds/destro.build.json`
- Note: The build file is laid over `defaults` of spec.ts, which gives only what the file leaves out (timings, encounter).

## arms_warrior

- Build: Arms, BiS
- Why: The page's default gear is the BiS tier; this is its Arms build.
- Talents: `30303213132215201-05050005012-1`
- Race and professions of the fixture: Orc, Engineering, Blacksmithing
- Files:
  - `ui/specs/warrior/dps/spec.ts`
  - `ui/specs/warrior/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/warrior/dps/gear_sets/bis_arms.gear.json`
  - `ui/specs/warrior/dps/apls/arms.apl.json`
- Note: The build is `BiSArmsBuild` of presets.ts, laid over `defaults` of spec.ts.
- Note: Rotation groups set by the build's simple rotation: Recklessness ON/OFF hidden, Stance Dance ON/OFF shown, Sunder Armor shown, Sunder Armor: Refresh hidden, Hamstring Weave ON/OFF shown.

## fury_warrior

- Build: Fury, BiS
- Why: The page's default gear and talents. Fury 2H is commented out in the project.
- Talents: `30303213102-050530035122100231`
- Race and professions of the fixture: Orc, Engineering, Blacksmithing
- Files:
  - `ui/specs/warrior/dps/spec.ts`
  - `ui/specs/warrior/dps/presets.ts`
  - `ui/features/settings/model/consumables_auto_gen.ts`
  - `ui/sim/raid/encounter.ts`
  - `ui/sim/constants/encounter.ts`
  - `sim/encounters/register_all.go`
  - `ui/specs/warrior/dps/gear_sets/bis_fury.gear.json`
  - `ui/specs/warrior/dps/apls/fury.apl.json`
- Note: The build is `BiSFuryBuild` of presets.ts, laid over `defaults` of spec.ts.
- Note: Rotation groups set by the build's simple rotation: Recklessness ON/OFF hidden, Sunder Armor shown, Sunder Armor: Refresh hidden, Overpower Weaving shown, Rend Weave ON/OFF shown, Hamstring Weave ON/OFF shown.
