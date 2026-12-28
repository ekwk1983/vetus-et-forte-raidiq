# Known limitations and open risks (2026-12-28)

## Not verified

| Item | State |
|---|---|
| Addon in a real client | Never loaded. Several API calls are guarded guesses (`C_SpellBook`, `C_Traits.GetDefinitionInfo`, set ID as 16th `GetItemInfo` return, `CHAT_MSG_LOOT` patterns, link fields after the suffix). |
| Addon interface | Nine pages (overview, upgrades, best in slot, owned, sets, loot council placeholder, export, settings, about). Run only in the stand-in client: every page, sort, filter and result state is exercised there, with estimated text layout. Never run in the game; fonts, templates and several widget methods are assumed to exist. |
| Tray companion | Tested end to end against a fake game folder. The tray menu itself was only started, never clicked. Not run against the real game folder. See `docs/companion.md` for what is not built. |
| WoWSims site import of our export | Shape matches the exporter's own test snapshot; not pasted into the site. The site will probably warn that the exporter version is unknown. |
| MythicSim site import format | Unknown. The `bags` key is a guess. The owner said a real MythicSim export will be supplied; the adapter must be fitted to it. |
| MythicSim engine | Built and running (Rust 1.100.1, GNU host). One spec template. Its coverage-gate reasons are passed through as "unsupported", but a per-effect audit is not done. |
| Database migration | Never applied. Needs PostgreSQL 15+. |
| Waza fixture | Reconstructed from a public report. No professions, no GUID, enchant IDs looked up by name. |

## Phase 1 simplifications

- **One spec.** Only Retribution Paladin has an engine template. Adding a spec is one generated template file plus a check of its rotation variables.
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
