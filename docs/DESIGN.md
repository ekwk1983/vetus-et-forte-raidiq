# RaidIQ design (phase 1 baseline, 2026-12-28)

Other documents: `api.md` (API), `database.md` (schema), `permissions.md` (roles),
`companion-sync.md` (companion app), `KNOWN-LIMITATIONS.md`, `results/` (real output).

## 1. Feasibility

| Question | Finding | Evidence |
|---|---|---|
| Can WoWSims be hosted natively? | Yes. Go, MIT. Linked as a library; `core.RunRaidSimConcurrent` takes a `RaidSimRequest`. | Built and run here: 25,000 iterations of a 4-minute fight in about 2 s on 6 threads. |
| Can MythicSim be hosted natively? | Yes. Rust, MIT, CLI `forever-engine sim --request <json> --gate`, exit codes 3/4/5 for refusals. | Built and run here; refuses an unknown item with a reason instead of a number. |
| Are the engines independent? | No. MythicSim's notice says its combat rules and RNG derive from the WoWSims lineage. | `NOTICE.md` in the engine repo. |
| Item, set and loot data? | The WoWSims database has 7,900 items with set IDs, sources (zone, NPC, vendor, quest, craft), phase and class limits. Set bonus thresholds come from the engine's registered sets. | `assets/database/db.json`, `core.ItemSets()`. |
| Arbitrary set thresholds? | Needed: Soulforge has bonuses at 2, 3, 4 and 6 pieces. | `sim/common/forever/items_sets.go`. |
| Character export? | The WoWSims Exporter addon already runs on Forever (game type `camelot`, trait-based talents). Its code shows which client calls work. | `wowsims/exporter`. |
| Published BiS lists? | WoWSims ships gear presets per spec; used as "published" lists with their revision. | `ui/specs/*/gear_sets`. |
| Instant in-game updates? | No. Addons cannot do HTTP; SavedVariables are written at logout or reload only. | Client behaviour; to confirm on Forever. |

## 2. Stack

Go 1.27 for backend, workers and CLI (same language as the main engine, so it links
in). PostgreSQL 15+ for data and the job queue (`FOR UPDATE SKIP LOCKED`). Rust engine
as a subprocess per job. Web: server-rendered Go templates plus a small TypeScript layer
is enough for tables; decide when phase 3 starts. Companion: Go, single binary, tray
icon. Addon: plain Lua, no libraries.

## 3. Architecture

```
addon (Lua) --SavedVariables--> companion (Go) --HTTPS--> API (Go) --> PostgreSQL
                                                             |             ^
                 web app <-----------------------------------+             |
                                                    sim workers (Go) ------+
                                                     |- WoWSims, in process
                                                     '- MythicSim, subprocess
```

Boundaries that let parts change alone:

- `engine.Engine` is the only thing that knows an engine. Inputs are the canonical
  snapshot, a loadout and a preset; output is one `Result` shape.
- `sets.Catalog` is the only thing set logic needs from game data.
- Game data is read from the engine's database at a stated revision; every result
  carries engine and data revisions.

## 4. Native export schema

`schemas/raidiq-character.v1.schema.json`. Engine neutral, versioned, one active profile
plus optional others, equipment by slot name, raw item strings kept so nothing is lost.
Identity is GUID + realm + region.

## 5. Adapter strategy

One canonical snapshot in, one adapter per target:

| Target | Form | State |
|---|---|---|
| WoWSims site import | Addon JSON (17 positions, `id`/`enchant`/`random_suffix`) | Written in Lua and Go; shape tested against the exporter's snapshot |
| WoWSims engine | `RaidSimRequest`, built from the spec's own default setup with gear, race, talents, professions and preset applied | Working |
| MythicSim site import | Unknown | Waiting for a real export |
| MythicSim engine | The application's request JSON, built from a request the engine repo ships, with gear, race, talents, professions, rotation, fight length, seed applied | Working |

The WoWSims request starts from a template printed by the engine's own tool
(`wowsimcli siml parse -json` on the spec's `defaults.siml` and default rotation), so buffs,
consumables and rotation are the site's, not ours.

## 6. Item and set data

Loaded from the engine's embedded database. Eligibility uses the engine's class tables.
Sets come only from item `setId`; names are never matched. A set in the item data with no
registered bonuses is reported as "not simulated". Later: import into the `items`,
`item_sets`, `set_bonus_thresholds` tables per data version.

## 7. Simulation and optimisation

Done now:

1. Baseline at the refine count (25,000) and the screen count (5,000), fixed seed.
2. Each candidate replaces one worn item in a copy of the loadout; rings and trinkets try
   both slots and keep the better. Same preset and seed.
3. A difference is clear at 3 standard errors. Unclear candidates are re-run at the refine
   count. Clear but under 0.10% is negligible.
4. Per-engine direction, then a cross-engine verdict (eight classes). One engine can never
   produce "confirmed".
5. Set transition for every candidate; the full loadout is simulated, so the bonus change
   is in the number.
6. Best configuration evaluated: best clear upgrade per slot, simulated together.

Phase 2 design:

- Staged search: keep the top K per slot plus every set piece, then search combinations by
  set pattern (which thresholds of which sets are held), simulating the best few of each
  pattern. Set patterns are the outer loop because that is where single-item ranking fails.
- Future set progression: for a set piece that is not an upgrade alone, simulate it with
  the smallest group of other candidates that reaches the next threshold.
- Optimised mode: best legal enchant per slot for baseline and candidate alike, re-chosen
  when caps move.
- MythicSim engine adapter and coverage-gate reasons surfaced as limitations.

## 8-10. Database, API, permissions

See `migrations/0001_init.up.sql`, `database.md`, `api.md`, `permissions.md`.

## 11. Companion sync

See `companion-sync.md`. Open point: results written while the game runs are overwritten
at reload.

## 12. Caching and workers

Cache key: hash of loadout (slot, item, enchant, suffix), talents, race, class and spec,
level, professions, preset, rotation, engine, engine revision, data revision, iteration
tier, seed. `Loadout.Hash()` is the first part. Jobs live in a Postgres queue; loot-driven
jobs get priority; duplicates collapse on the key; unchanged characters are not re-run.

## 13. Tests

`go test -tags with_db ./...`:

- set transitions: break 6 keep 4, break 4, complete 2 and 4, trade old for new, several
  sets at once, odd thresholds, undefined bonuses flagged;
- snapshot validation, loadout copies never touch worn gear, enchant changes the hash;
- export shape for both adapters;
- verdict combination, including "one engine is never confirmed";
- integration against the real engine: fixture items and enchants exist, six Soulforge
  pieces from set IDs, baseline is real and repeatable, unknown items are refused,
  Undertow Legplates loses the 6-piece and keeps the 4-piece.

No test asserts a DPS value. Still to write: addon tests (needs a Lua runtime and the
exporter's mock), import tests against the public sites, guild and queue tests.

## 14. Roadmap

Phase 1 remaining: align the two engines' assumptions; dual-engine raid sweep; test the addon in a client;
fit the MythicSim export to a real sample; replace the Waza fixture with a real export.
Phases 2 to 6 as in the brief.

## 15. Benchmark plan

Measured on the development PC, 6 threads: 25,000 iterations in about 2 s; a 302-item
two-raid sweep (330 slot placements, 5,000 iterations each, unclear ones re-run at 25,000)
in 5 minutes. That is about 0.9 s per placement, or roughly 5 core-seconds.

To measure before sizing servers: one character full sweep; 10, 20 and 40 player rosters
after one loot drop (only the affected slot re-run); cold versus cached; MythicSim cost per
run; queue latency under two raids at once. Rough expectation from today's figure: a
40-player roster full sweep is about 40 × 5 min of 6 threads, so a loot-night workload
needs incremental re-simulation and caching, not more hardware.
