# Known limitations and open risks (2026-12-28)

## Not verified

| Item | State |
|---|---|
| Addon in a real client | Never loaded. Several API calls are guarded guesses (`C_SpellBook`, `C_Traits.GetDefinitionInfo`, set ID as 16th `GetItemInfo` return, `CHAT_MSG_LOOT` patterns, link fields after the suffix). |
| WoWSims site import of our export | Shape matches the exporter's own test snapshot; not pasted into the site. The site will probably warn that the exporter version is unknown. |
| MythicSim site import format | Unknown. The `bags` key is a guess. The owner said a real MythicSim export will be supplied; the adapter must be fitted to it. |
| MythicSim engine | Not built (no Rust toolchain on the development PC). Every result is therefore `single_engine`. Its request schema differs from current WoWSims protos and needs its own adapter. |
| Database migration | Never applied. Needs PostgreSQL 15+. |
| Waza fixture | Reconstructed from a public report. No professions, no GUID, enchant IDs looked up by name. |

## Phase 1 simplifications

- **One spec.** Only Retribution Paladin has an engine template. Adding a spec is one generated template file plus a check of its rotation variables.
- **Rotation.** The engine's default Retribution APL with the site's default variable values; the preset turns off the player's own assigned judgement. The reference MythicSim run used a custom rotation, so numbers differ for that reason too.
- **Baseline differs from the public site.** RaidIQ 930.3 DPS, the public WoWSims run quoted in the brief 939.6. Known differences: no professions in the fixture, 240 s ± 30 s fight, externally applied Judgement of the Crusader at the regular (not improved) rank, engine revision. Not chased further until a real export exists.
- **One item differs from the reference.** Destructive Bindings simulates at 0.00% here against -0.68% (WoWSims) and -0.36% (MythicSim) in the brief. Unexplained. The other twelve agree in sign, and eleven are within 0.2 percentage points of the WoWSims reference.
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
