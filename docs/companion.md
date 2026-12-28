# Tray companion

`raidiq-companion.exe` runs in the Windows system tray. It runs both simulation engines on the player's own PC and
feeds the addon. Nothing is uploaded anywhere; there is no server yet.

## What the player does

1. Start the companion once. Its tray menu has **Install or update addon**; restart the game after the first install.
2. In game: `/raidiq sync`, then `/reload` (the game only saves addon data at a reload or logout).
3. The companion notices the saved snapshot and simulates. Its tray tooltip shows progress.
4. `/reload` again when the tooltip says results are ready, then `/raidiq upgrades`, `/raidiq bis`, or hover an item.

## What it does

| Step | Detail |
|---|---|
| Watch | Checks `WTF\Account\*\SavedVariables\RaidIQ.lua` every 3 seconds; waits until the file is 2 seconds old |
| Read | Parses the file as data with its own parser; the file is never executed (`internal/luasv`) |
| Candidates | Every drop of the zones in `config.json` the character can use, plus equippable items in bags and bank |
| Pass 1 | WoWSims on every candidate. Results are written as `partial` |
| Pass 2 | Every item that was not a clear downgrade is run again on both engines for a cross-checked verdict. Results are written as `complete` |
| Write | `Interface\AddOns\RaidIQ_Results\Results.lua` ([format](results-file.md)), replaced atomically |
| Skip | A character whose gear, talents, bags, preset and engine versions are unchanged is not simulated again |

## Being a good guest on a gaming PC

- Runs at below-normal priority, engines included.
- Uses `threadsIdle` CPU threads (default three quarters of the cores) when no game runs and `threadsWhileGameRuns`
  (default half the cores) while one does. `"whileGameRuns": "wait"` holds all simulation until the game closes.
- "Is a game running" is answered from the process list by name. The companion never opens the game process, reads
  its memory or sends it input.
- **Pause simulations** in the tray menu stops work until unticked.

## Files

`%APPDATA%\RaidIQ\config.json` (settings), `state.json` (finished results, so a restart does not simulate again) and
`companion.log`. The presets folder and `forever-engine.exe` (MythicSim) sit next to the program. Without
`forever-engine.exe` the companion still works and labels everything single engine.

## Not done

- Not code signed; Windows will warn on first start.
- No start-with-Windows option, no single-instance guard, no desktop notification (the tray tooltip and menu carry the status).
- Only Retribution paladin has simulation settings. Other specs get an "unsupported" entry, never a number.
- The zone list is a setting, not derived from the current raid tier.
- No instant in-game estimates from stat weights.
- Results from a player's own PC can be altered; officer re-simulation for loot council is not built.
