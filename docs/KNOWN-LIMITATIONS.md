# Known limitations and open risks (2026-12-28)

## Not verified

| Item | State |
|---|---|
| Addon in a real client | Never loaded. Several API calls are guarded guesses (`C_SpellBook`, `C_Traits.GetDefinitionInfo`, set ID as 16th `GetItemInfo` return, `CHAT_MSG_LOOT` patterns, link fields after the suffix). |
| Addon interface | Nine pages (overview, upgrades, best in slot, owned, sets, loot council placeholder, export, settings, about). Run only in the stand-in client: every page, sort, filter and result state is exercised there, with estimated text layout. Never run in the game; fonts, templates and several widget methods are assumed to exist. |
| Tray companion | Tested end to end against a fake game folder. The tray menu itself was only started, never clicked. Not run against the real game folder. See `docs/companion.md` for what is not built. |
| WoWSims site import of our export | Shape matches the exporter's own test snapshot; not pasted into the site. The site will probably warn that the exporter version is unknown. |
| MythicSim site import format | Unknown. The `bags` key is a guess. The owner said a real MythicSim export will be supplied; the adapter must be fitted to it. |
| MythicSim engine | Built and running (Rust 1.100.1, GNU host). Templates for the 20 damage specs. Its coverage-gate reasons are passed through as "unsupported", but a per-effect audit is not done. |
| Database migration | Never applied. Needs PostgreSQL 15+. |
| Waza fixture | Reconstructed from a public report. No professions, no GUID, enchant IDs looked up by name. |

## Phase 1 simplifications

- **Damage specs only.** All 20 damage specs have a template on both engines, generated from each project's own published defaults (`tools/mkwowsims`, `tools/mkmythicsim`). Healers and tanks are not simulated.
- **Playstyles are the published ones only.** A player picks from the builds the two projects publish (Settings page); nothing else can be simulated. Not offered: two-handed Fury (WoWSims has it switched off, MythicSim publishes no request), dual-wield Enhancement, Elemental "Elehance", and MythicSim's other-spec rotations (they read low by design). Seven playstyles are WoWSims only. For the Multi-Shot turret playstyles MythicSim runs its one turret rotation. Demonology's standard is the Shadow build (Succubus out, Imp sacrificed), because that is the one both engines publish alike; the WoWSims project's own default is Fire. MythicSim's older requests (Survival turret and melee, Demonology fire) carry October consumables and may read low. Combat Backstab without a dagger gives a very low number on both engines. A warlock who picks the same demon as out and sacrificed, or sacrifices without the talent, gets a warning with the result. The playstyle checks ran on synthetic characters only (`TestEveryPlaystyleOnBothEngines`); far-apart pairs there are Holy Shock Retribution (-12%), Survival turret and melee (-11%), Combat Backstab (-12%) and Demonology fire (-18%), besides the six specs listed below.
- **Other specs are checked only on synthetic characters.** Each spec was run on a made-up character in the project's own default gear (`testdata/specs`), never on a real export of that class. Waza is the only real character.
- **Rotation.** WoWSims: the engine's default Retribution APL with the site's default variable values, own assigned judgement off. MythicSim: its published "Seal of Command" twisting preset. MythicSim's default "Basic Ret" preset does not twist seals and simulates Waza at 834 DPS against 941, so the rotation choice is a guild preset decision, not a detail. The public Waza report used a custom rotation.
- **The two engines do not run identical assumptions.** Buffs, consumables, reaction time and rotation come from each project's own defaults. That is why only percentages against each engine's own baseline are compared. Aligning the assumptions field by field is still to do.
- **Baselines differ from the public sites.** MythicSim: RaidIQ 941.4 DPS, public report 956.3 (custom rotation, 200 ms reaction time there). WoWSims: RaidIQ 930.3 DPS, the public WoWSims run quoted in the brief 939.6. Known differences: no professions in the fixture, 240 s ± 30 s fight, externally applied Judgement of the Crusader at the regular (not improved) rank, engine revision. Not chased further until a real export exists.
- **Destructive Bindings.** WoWSims here gives 0.00%, MythicSim -0.32%; the brief had -0.68% and -0.36%. RaidIQ reports it as insufficient confidence. The WoWSims side is unexplained. All other reference items are confirmed in the same direction by both engines.
- **Single-item only.** One-hand and off-hand weapons against a two-hander are skipped, not simulated.
- **Best configuration is greedy.** In the two-raid run the 12-change greedy loadout (+11.53%) is no better than a 6-change one that keeps part of Soulforge. A real search over set trade-offs is phase 2. Until then `personal_bis` means "best single item simulated for the slot", as each report says.
- **future_set_progression** is flagged from set counts but its payoff is not simulated.
- **Enchants.** Actual mode only: a candidate takes the replaced item's enchant when the database lists it for that item type. No enchant optimisation.
- **Proc and on-use items.** Flagged, not audited. RaidIQ cannot yet tell which effects an engine models; MythicSim's coverage gate will supply that for its side.
- **Statistics.** The standard error of a difference is computed as if runs were independent. Runs share a seed, so the true error is usually smaller; verdicts are on the cautious side.
- **Loot tables.** The database lists zone and NPC per drop, with no drop chance and no boss flag.

## Risks to settle early

1. Addon results channel: the client rewrites SavedVariables at `/reload`, so results written by the companion while the game runs are lost. Needs a test on a real client; a separate data-only addon folder may be the answer.
2. Character ownership cannot be proven from an export. See `docs/permissions.md`.
3. Engine drift: both engines change daily. Templates and results are stamped with the engine revision, and a template that no longer parses is refused.
4. The WoWSims CLI sends telemetry to Sentry unless `DO_NOT_TRACK=1`. RaidIQ links the library without that package and the setup script sets the variable.

## The two engines side by side, per spec

`TestAllDamageSpecsBothEngines`, 2,000 iterations, each spec's synthetic character in the WoWSims default gear,
the fight preset the companion uses. "Weaker weapon" is the same lower weapon put in on both engines. The
baselines are not expected to match, because each engine runs its own default buffs, consumables, pet and
rotation; the item comparison is what RaidIQ reports.

| Spec | WoWSims DPS | MythicSim DPS | Difference | Weaker weapon, WoWSims | Weaker weapon, MythicSim |
|---|---:|---:|---:|---:|---:|
| balance_druid | 1027.9 | 1034.7 | +0.7% | -10.63% | -10.83% |
| feral_druid | 996.1 | 1003.9 | +0.8% | -4.35% | -5.49% |
| beast_mastery_hunter | 934.3 | 779.0 | -16.6% | -1.38% | -0.60% |
| marksman_hunter | 963.4 | 684.3 | -29.0% | -1.81% | -0.29% |
| survival_hunter | 1047.3 | 1110.5 | +6.0% | -3.69% | -3.24% |
| arcane_mage | 941.5 | 888.1 | -5.7% | -9.06% | -8.75% |
| fire_mage | 1110.6 | 1087.2 | -2.1% | -8.77% | -9.12% |
| frost_mage | 1013.2 | 831.8 | -17.9% | -9.21% | -12.06% |
| retribution_paladin | 1100.6 | 1090.6 | -0.9% | -12.28% | -11.44% |
| shadow_priest | 1031.3 | 1033.3 | +0.2% | -7.82% | -7.78% |
| assassination_rogue | 1077.3 | 1040.4 | -3.4% | -2.65% | -2.76% |
| combat_rogue | 1020.2 | 955.2 | -6.4% | -6.31% | -5.83% |
| subtlety_rogue | 1171.1 | 1068.8 | -8.7% | -5.36% | -5.28% |
| elemental_shaman | 1009.6 | 991.9 | -1.8% | -8.13% | -8.35% |
| enhancement_shaman | 1133.0 | 1114.2 | -1.7% | -3.48% | -5.15% |
| affliction_warlock | 1083.2 | 809.1 | -25.3% | -10.13% | -10.65% |
| demonology_warlock | 1081.9 | 950.1 | -12.2% | -9.38% | -9.83% |
| destruction_warlock | 1026.7 | 806.5 | -21.5% | -9.91% | -11.08% |
| arms_warrior | 1204.8 | 1226.9 | +1.8% | -11.00% | -10.77% |
| fury_warrior | 1231.4 | 1201.2 | -2.5% | -7.67% | -7.63% |

Where the baselines are far apart, the two projects' defaults are not the same build for that character:
Beast Mastery and Marksmanship (pet and playstyle of the MythicSim board differ from the WoWSims turret build, and
MythicSim barely reacts to the ranged weapon there), Frost Mage, and all three Warlock specs (the MythicSim
templates sacrifice or use a demon the WoWSims default talents do not support). For those six, a cross-check
between the engines means less than for the others until the builds are matched.
