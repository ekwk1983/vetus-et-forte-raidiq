# RaidIQ

> **Branch `vetus-et-forte`: this build auto-joins.** An installer built from this branch, with the guild's raider
> invite in `guild-invite.local.txt` (kept out of git), joins everyone who installs it to the Vetus et Forte results
> sheet as a Raider, with nothing to paste. Officers paste their officer invite once. Share that installer only inside
> the guild. The `main` branch has no auto-join. See [docs/loot-council.md](docs/loot-council.md).

Personal gear and raid loot intelligence for World of Warcraft: Forever, built on real
character simulations rather than static best-in-slot lists.

**Status: working, in use by one guild (Vetus et Forte).** What exists:

- **In-game addon** (`addon/RaidIQ`): takes a snapshot of your character, shows upgrades, sets, best in slot,
  enchants and a loot council page.
- **Companion** (`cmd/raidiq-companion`, Windows tray program): simulates every raid drop for your character on
  two engines, the **WoWSims Forever engine in process** and the **MythicSim Forever engine as a subprocess**,
  cross-checks them and writes the results back for the addon. Nothing is uploaded unless you join a guild sheet.
- **Installer** (`cmd/raidiq-setup`): installs the companion and the addon.
- **Guild sharing** (`docs/google-sheets`): an optional private Google Sheet the guild owns; raiders upload their
  results, officers read them on the Loot council page.
- **Every damage spec** (20) has simulation settings on both engines, generated from each project's own published
  defaults. Healers and tanks are not simulated.
- **Playstyle and pet picker**: each player picks, in the addon, how they play (36 published playstyles across
  the specs) and their hunter pet or warlock demon; both engines follow the choice (`presets/playstyles.json`).
- A command-line tool (`cmd/raidiq`) for the same simulations, and real results for the test character Waza in
  `docs/results/`.

RaidIQ never touches the game process, never automates play, gear or loot, and assigns nothing: it informs people
who decide. It is unsigned. See `docs/KNOWN-LIMITATIONS.md` for what is unverified; in particular, specs other
than Retribution Paladin have been run only on synthetic characters so far.

Licence: MIT (`LICENSE`). Third-party work it builds on: `THIRD-PARTY-NOTICES.md`.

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

`bin/raidiq-companion.exe` is a tray program that simulates each character on the player's own PC and feeds the addon, which shows results with `/raidiq upgrades`, `/raidiq bis` and in item tooltips. See [docs/companion.md](docs/companion.md) and [docs/results-file.md](docs/results-file.md). For how to read the Best in slot page, see [docs/reading-best-in-slot.md](docs/reading-best-in-slot.md).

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
