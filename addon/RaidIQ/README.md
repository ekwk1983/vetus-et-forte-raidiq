# RaidIQ addon for World of Warcraft: Forever

Collects your character and exports it for RaidIQ, WoWSims and MythicSim. It needs no other addon and no guild.
It never equips items, casts anything or hands out loot.

The interface has only been run in the project's stand-in client, a test program that imitates the game's window
functions. It has never been run in the game. The same goes for the export and the tooltips.

## Install

1. Close the game, or be ready to restart it.
2. Copy the `RaidIQ` and `RaidIQ_Results` folders into `Interface\AddOns` inside your WoW Forever game folder, so that
   `Interface\AddOns\RaidIQ\RaidIQ.toc` and `Interface\AddOns\RaidIQ_Results\RaidIQ_Results.toc` exist.
   The game only notices a new addon folder when it starts.
3. Start the game and check that RaidIQ and RaidIQ Results are enabled in the AddOns list.

## Commands

| Command | What it does |
| --- | --- |
| `/raidiq` | Open or close the window, on the page you used last |
| `/raidiq sync` | Store a fresh snapshot for the companion app |
| `/raidiq overview` | Your gear, the baselines and which step comes next |
| `/raidiq upgrades` | Every simulated item, with sorting and filters |
| `/raidiq bis` | Best simulated item per slot, and the best configuration evaluated |
| `/raidiq owned` | Simulated items in your bags or bank |
| `/raidiq sets` | Items that change a set you wear |
| `/raidiq loot` | Loot council: one item, every raider's own result side by side |
| `/raidiq loot <item name or id>` | The same page with that item chosen |
| `/raidiq export` | Export text for RaidIQ, WoWSims or MythicSim |
| `/raidiq settings` | Settings |
| `/raidiq about` | Engine versions, limitations, credits |

## The window

Drag it anywhere; the position and the last page are remembered. Escape or Close X closes it. The strip at the bottom
always says how old your snapshot is, the condition of the results and what to do next. The condition is one of FRESH,
STALE (your gear changed), PARTIAL (cross-check still running), NOT CHECKED (the game has not shown your gear yet),
MISSING, NOT SUPPORTED, ERROR or UNREADABLE.

On Upgrades, Owned and Sets:

- Click a column header to sort, again to reverse. `^` is ascending, `v` descending. **Best first** goes back to the
  average percent over the engines that ran the item. Items without a value are always last.
- Filter by slot, verdict and name; Upgrades also by zone and "Owned only". "Uncertain" holds items where the engines
  disagree, the difference is negligible or the confidence is too low.
- Scroll with the mouse wheel or the bar. Hover a row for the game's item tooltip.
- Click a row for the details: every engine's figure with its standard error, what the item replaces, set change,
  enchant, source and the explanation. Shift-click puts the item link into an open chat box.

"no figure" or "not simulated" means that engine did not run the item. The addon never fills in a number.

Rings and trinkets are listed for the slot of the pair the companion compared; Best in slot says so for the other one.
Enchants on the Overview page are shown by ID, because the game gives the addon no name for them.

Settings: automatic snapshots, bag scan, tooltips, minimap button, the verdict filter Upgrades starts with, window
scale (80% to 120%) and Reset window position.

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
4. Open `/raidiq upgrades` or `/raidiq bis`, or hover an item: its tooltip shows the result. Tooltips can be turned off
   in `/raidiq settings`.

Results are marked STALE in words when you wear different gear than they were computed for. Sync and reload to renew
them. Items without a result get no tooltip line.

## On-screen button

A large RaidIQ button appears on screen from the first login (left edge, mid height). Click opens the window,
right-click opens Settings, and the line under the icon says the state in words ("3 upgrades", "No results yet",
"stale"). Drag it anywhere. Settings > Display can hide it, lock it, make it smaller or larger (75% to 200%) and put
it back. Like the rest of the interface it has only been run in the stand-in client.

## Help page and welcome prompt

`/raidiq help` (or the Help entry in the window) lists the steps, how to read a result, the pages and the commands.
At the first login with the addon a small prompt offers "Show me how" (opens Help) or "Not now"; it is shown once
per account. Run only in the stand-in client so far.
