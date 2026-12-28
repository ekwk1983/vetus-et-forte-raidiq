# RaidIQ addon for World of Warcraft: Forever

Collects your character and exports it for RaidIQ, WoWSims and MythicSim. It needs no other addon and no guild.
It never equips items, casts anything or hands out loot.

Version 0.1.0 has not been run in a game client yet.

## Install

1. Close the game, or be ready to restart it.
2. Copy the `RaidIQ` folder into `Interface\AddOns` inside your WoW Forever game folder, so that
   `Interface\AddOns\RaidIQ\RaidIQ.toc` exists.
3. Start the game and check that RaidIQ is enabled in the AddOns list.

## Commands

| Command | What it does |
| --- | --- |
| `/raidiq` | Open or close the window |
| `/raidiq export` | Export text for RaidIQ, WoWSims or MythicSim |
| `/raidiq sync` | Store a fresh snapshot for the companion app |
| `/raidiq bis`, `/raidiq upgrades`, `/raidiq loot` | Show cached results |
| `/raidiq settings` | Minimap button, automatic snapshots, bag scan |

## Copy and paste (no companion app)

1. Type `/raidiq export` and choose RaidIQ, WoWSims or MythicSim.
2. The text is already selected. Press Ctrl+C.
3. Paste it into the website's import box.

The MythicSim format has not been verified against its site. WoWSims may show a version warning, because its site
compares the version with the WoWSims Exporter's own; the import continues.

## Syncing with the companion app

The game writes saved data only at a `/reload` or a logout. Run `/raidiq sync`, then press Reload UI or log out.
Snapshots are not taken in combat; they wait until combat ends. Bank items are included once you have opened the bank.

## Saved data (`RaidIQDB`), for the companion app

- `characters[guid]`: `json` (the canonical snapshot as a JSON string), `snapshotAt`, `gearHash`, `contentHash`,
  `pending`, `pendingReason` (`sync` or `auto`), `bank`, `equipped`.
  The addon never clears `pending`; use `snapshotAt` to skip a snapshot you already have.
- `history`: the last 200 entries, oldest first. `type` is `loot` or `equipment`. Loot is never treated as equipped.
- `rosters["Guild-Realm"]`: `members` with name, rank, class, level and GUID. Guild notes are not read.
- `results[guid]`: written by the companion app:
  `computedAt`, `gearHash` (copied from the snapshot the results were computed for), and the lists `bis`, `upgrades` and
  `loot`. An entry may have `name`, `itemId`, `slot`, `dpsDelta`, `dpsDeltaPercent`, `classification`, `source`, `note`.

`gearHash` is 32-bit djb2 (`h = h * 33 + byte`, start 5381, 8 lowercase hex digits) over
`slot=itemId:enchantId:suffixId:gem.gem;...` for all 17 slots in WoWSims order. Missing numbers are 0. An empty slot is
`slot=` with nothing after it.

The game overwrites this file with its own copy at every reload and logout, so a change to `results` only survives when
it is written while the game is closed (or the character is logged out).
