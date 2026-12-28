# Tray companion

`raidiq-companion.exe` opens a small status window and also sits in the Windows system tray. It runs both simulation engines on the player's own PC and
feeds the addon. Nothing is uploaded anywhere; there is no server yet.

## What the player does

1. Start the companion. Its window says "RaidIQ companion is running" and has an **Install or update addon** button; restart the game after the first install.
2. In game: `/raidiq sync`, then `/reload` (the game only saves addon data at a reload or logout).
3. The companion notices the saved snapshot and simulates. Its window shows a progress bar and "pass 1 of 2, 45% (item 150 of 330)"; the tray tooltip shows the same line.
4. `/reload` again when the window says results are ready, then `/raidiq upgrades`, `/raidiq bis`, or hover an item.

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
- Never takes the keyboard focus by itself: the window opens without activating, the engines run without console
  windows, and notifications do not take focus. The window comes to the front only when you click the tray icon or
  start the program again.
- Uses `threadsIdle` CPU threads (default three quarters of the cores) when no game runs and `threadsWhileGameRuns`
  (default half the cores) while one does. `"whileGameRuns": "wait"` holds all simulation until the game closes.
- "Is a game running" is answered from the process list by name. The companion never opens the game process, reads
  its memory or sends it input.
- **Pause simulations** in the tray menu stops work until unticked.

## Files

`%APPDATA%\RaidIQ\config.json` (settings), `state.json` (finished results, so a restart does not simulate again) and
`companion.log`. The simulation presets are built into the program (unpacked to `%APPDATA%\RaidIQ\presets` at each start). `forever-engine.exe` (MythicSim) is looked for next to the program, one folder up, and under `engines\`. Without
`forever-engine.exe` the companion still works and labels everything single engine.

## Not done

- Not code signed; Windows will warn on first start.
- No start-with-Windows option.
- Only Retribution paladin has simulation settings. Other specs get an "unsupported" entry, never a number.
- The zone list is a setting, not derived from the current raid tier.
- No instant in-game estimates from stat weights.
- Results from a player's own PC can be altered; officer re-simulation for loot council is not built.

See [installer.md](installer.md) for the installer.

## The window

![Companion window](images/companion-window.png)

Closing the window hides it; the program keeps running in the tray until **Quit**. Clicking the tray icon, or starting
the program a second time, shows the window again (only one copy runs). A start-up failure shows a message box with
the reason instead of exiting silently. `-hidden` starts without the window.

## Notifications

A Windows notification appears when the first results are written and again when the cross-check is done
("Waza: results ready. Type /reload in game"). It does not take the keyboard focus. Windows may hold it back in
Do not disturb mode or over an exclusive full-screen game; the window and tray tooltip always carry the same status.
`"notify": false` in `config.json` turns it off. `raidiq-companion.exe -notify-test` shows a sample.
