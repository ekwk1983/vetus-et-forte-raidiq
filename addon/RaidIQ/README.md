# RaidIQ addon for World of Warcraft: Forever

Collects your character and exports it for RaidIQ, WoWSims and MythicSim. It needs no other addon and no guild.
It never equips items, casts anything or hands out loot.

None of this has been run in a game client yet: not the export, not the results pages, not the tooltips.

## Install

1. Close the game, or be ready to restart it.
2. Copy the `RaidIQ` and `RaidIQ_Results` folders into `Interface\AddOns` inside your WoW Forever game folder, so that
   `Interface\AddOns\RaidIQ\RaidIQ.toc` and `Interface\AddOns\RaidIQ_Results\RaidIQ_Results.toc` exist.
   The game only notices a new addon folder when it starts.
3. Start the game and check that RaidIQ and RaidIQ Results are enabled in the AddOns list.

## Commands

| Command | What it does |
| --- | --- |
| `/raidiq` | Open or close the window |
| `/raidiq export` | Export text for RaidIQ, WoWSims or MythicSim |
| `/raidiq sync` | Store a fresh snapshot for the companion app |
| `/raidiq bis`, `/raidiq upgrades` | Show the results the companion wrote |
| `/raidiq loot` | Not available yet |
| `/raidiq settings` | Minimap button, automatic snapshots, bag scan, tooltips |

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

`gearHash` is 32-bit djb2 (`h = h * 33 + byte`, start 5381, 8 lowercase hex digits) over
`slot=itemId:enchantId:suffixId:gem.gem;...` for all 17 slots in WoWSims order. Missing numbers are 0. An empty slot is
`slot=` with nothing after it.

## Results in the game

The companion writes results into a second, data-only addon folder, `RaidIQ_Results`. The format is described in
`docs/results-file.md` in the RaidIQ repository. The addon only reads that folder; `RaidIQDB` holds no results.

1. Run `/raidiq sync`, then reload. The game now writes the snapshot to disk.
2. Keep the RaidIQ companion running. It simulates the snapshot and writes the results.
3. Reload again when the companion says results are ready. A chat message says how many upgrades there are.
4. `/raidiq upgrades` lists every simulated item, `/raidiq bis` shows the best configuration, and item tooltips show the
   result for that item. Tooltips can be turned off in `/raidiq settings`.

Results are marked STALE in words when you wear different gear than they were computed for. Sync and reload to renew
them. Items without a result get no tooltip line. The loot page is not available yet.
