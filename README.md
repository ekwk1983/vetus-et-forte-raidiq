# RaidIQ

Personal gear and raid loot intelligence for World of Warcraft: Forever, built on real
character simulations rather than static best-in-slot lists.

**Status: phase 1 proof of concept, both engines running.** What exists and has been run:

- a canonical, versioned character snapshot format (`schemas/raidiq-character.v1.schema.json`);
- a command-line tool that validates a snapshot, converts it for the public simulators,
  runs the **WoWSims Forever engine in process** and the **MythicSim Forever engine as a subprocess**, cross-checks them, simulates candidate items one by one,
  detects set bonuses gained and lost from verified set IDs, classifies each item and
  explains the result in plain English;
- real results for the test character Waza: `docs/results/`.

What exists but has **not** been run: the in-game addon (`addon/RaidIQ`, never loaded in a
client), the database migration (never applied to PostgreSQL).

What does not exist yet: the backend
service, the web dashboards, the companion app, multi-item optimisation, enchant
optimisation. See `docs/DESIGN.md` for the plan and `docs/KNOWN-LIMITATIONS.md` for what
is unverified.

## Quick start

Needs git and Go 1.27 or newer; Rust 1.100.1 for the second engine (optional). Windows: run in Git Bash.

```sh
scripts/setup.sh          # clones the engines, generates protobuf code, builds bin/raidiq
bin/raidiq validate -in testdata/waza/waza.raidiq.json
bin/raidiq sim      -in testdata/waza/waza.raidiq.json
bin/raidiq upgrades -in testdata/waza/waza.raidiq.json \
    -items "Undertow Legplates; Mortal King Legguards" -md out/report.md -out out/report.json
bin/raidiq upgrades -in testdata/waza/waza.raidiq.json -zones "Hyjal Summit; The Barrow Deeps"
bin/raidiq export   -in testdata/waza/waza.raidiq.json -format wowsims     # paste into wowsims.com/forever Import > Addon
bin/raidiq export   -in testdata/waza/waza.raidiq.json -format wowsims-request > request.json  # for `wowsimcli sim --infile`
go test -tags with_db ./...
```

Simulations use every core Go is given. On a shared PC set `GOMAXPROCS=6` (or lower) first.

## In-game results

`bin/raidiq-companion.exe` is a tray program that simulates each character on the player's own PC and feeds the addon, which shows results with `/raidiq upgrades`, `/raidiq bis` and in item tooltips. See [docs/companion.md](docs/companion.md) and [docs/results-file.md](docs/results-file.md).

## Layout

| Path | What |
|---|---|
| `addon/RaidIQ/` | Lua addon: collector, three exports, slash commands, minimap button |
| `schemas/` | Canonical snapshot JSON schema |
| `cmd/raidiq/` | Command-line tool |
| `internal/snapshot` | Snapshot types, validation, loadouts |
| `internal/gamedata` | Items, enchants, sets, sources from the WoWSims database |
| `internal/sets` | Set bonus transitions (engine independent) |
| `internal/engine` | Engine interface; `wowsims` (in process), `mythicsim` (subprocess) |
| `internal/recommend` | Candidate simulation, verdicts, classifications, explanations |
| `internal/adapters` | Text exports for the public simulators |
| `presets/` | Encounter presets, per-spec engine templates, published BiS lists |
| `migrations/` | PostgreSQL schema |
| `docs/` | Design, API, permissions, companion sync, results |
| `testdata/waza/` | Regression fixture |
| `engines/`, `bin/`, `out/` | Not in git: engine clones, binaries, scratch output |

## Credits and licences

RaidIQ links and reads the following MIT-licensed projects. Their copyright notices stay
with their code; RaidIQ's own UI must carry a visible link back to WoWSims, as that
project asks.

- [WoWSims Forever](https://github.com/wowsims/forever): simulation engine, item database, spec presets.
- [WoWSims Exporter](https://github.com/wowsims/exporter): reference for the addon; the talent definition table is reused (see `addon/RaidIQ/THIRD_PARTY.md`).
- [MythicSim Forever engine](https://github.com/sage3648/mythicsim-forever-engine): second engine, run as a subprocess; request template and rotations copied unchanged (see `presets/mythicsim/README.md`).

RaidIQ is not affiliated with Blizzard Entertainment, WoWSims or MythicSim.
