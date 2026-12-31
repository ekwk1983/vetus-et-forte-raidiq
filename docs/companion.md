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
- Every damage spec has simulation settings on both engines (20 specs). Healers and tanks get an "unsupported" entry, never a number.
- **Random affixes.** An item that drops with a random affix ("of Shadow Wrath", "of the Eagle") is simulated with the affix the player actually has, and its result is named with it. World of Warcraft: Forever writes the affix as a bonus id of the item link (`item:14330::::::::60:1486::1:1:12761:...`) and leaves the old suffix field empty, so the companion reads the link's numbers and takes the one the game data lists as an affix of that item. This is done for worn items, for items in the bags and bank, and for an item added with `/raidiq add` (the addon keeps the link in `watchLink` and the number it read in `watchSuffix`). Of two owned copies with different affixes the first in the bags counts. A random-affix item the player neither owns nor added by link is simulated without an affix and its result says so. A changed affix is a new simulation.
- **Taking an item off the results.** `/raidiq remove <item>` on an item that was not added by hand puts it on the character's `hidden` list: the companion no longer simulates it, although it is in the bags or drops in a raid. `/raidiq add` brings it back.
- **Playstyle and pet.** Each spec has a standard playstyle and, where the projects publish more, others the player picks on the addon's Settings page (36 in all; `presets/playstyles.json`). The choice is saved per character, travels in the snapshot (`preferences`) and both engines follow it: WoWSims takes the matching published build (`presets/wowsims/builds.json`), MythicSim the matching request and rotation (`presets/mythicsim/variants.json`). Seven playstyles have no MythicSim counterpart; MythicSim then reports "unsupported" and the result is single-engine. Hunters pick a pet and warlocks a demon (and whether it is sacrificed); a pet only one engine names (Bird of Prey, Core Hound, Fox) is single-engine too. The player's own gear and talents are always used; rotation, pet, poisons, weapon stones and consumables come from the chosen build. A changed choice is a new simulation; stored results are never reused across playstyles. After editing `presets/playstyles.json` run `go run ./tools/mkplaystyles`, which checks every named file exists and rewrites the addon's list.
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

## Progress badge

While a run is in progress and the game is open, a small strip at the top of the screen shows the pass, the
percentage and the time left. It is an ordinary window of the companion: always on top, never activated, and clicks
pass through it. It shows over the game in windowed or borderless mode, not in exclusive full screen.
`"badge": false` in `config.json` turns it off; `"badgePosition"` is `top`, `top-left`, `top-right`, `bottom`,
`bottom-left` or `bottom-right`. `raidiq-companion.exe -badge-test` shows a sample for 20 seconds.

## Runs after a small change

Finished simulations are kept in `simcache.json`. A new snapshot with the same worn gear, talents and preset reuses
them, so looting or selling an item, or adding one by hand, only simulates what is new. A result is reused only for
an identical question (engine and versions, character, talents, professions, gear, preset, seed, iterations).
The log line "N simulations run, M reused" says what happened.

## Items added by the player

`/raidiq add <item link or number>` in game puts any item on the character's list (`/raidiq remove`,
`/raidiq added`). After `/reload` the companion simulates it with the rest; it shows on the Upgrades page classed
"Added by you". The Upgrades page does the same without commands: shift-click an item into the box, or enter its
Wowhead address, number or name, and press "Add item". The optional second box takes the affix number (the number
after `bonus=` in the Wowhead address) for an item given without its affix. The "Items you added" button beside it lists
the added items, each with its latest result and a "Remove" button. An item the game data does not know, or the class
cannot use, is reported with the reason and never given a figure.

## What to do now (the coloured banner)

The bar under the window's heading always says the next step, in words and in colour:

| Colour | Starts with | Meaning |
| --- | --- | --- |
| Amber | ACTION | You need to do something: type `/reload` in game, take the first snapshot, install the addon, resume |
| Blue | WORKING / WAITING | The companion is simulating or waiting; nothing to do |
| Green | UP TO DATE / READY | The game has the latest results, or they load at the next start |
| Red | PROBLEM | Something is wrong, for example the game folder was not found |

The companion knows whether a `/reload` is needed: the game saves its data when it reloads or closes and reads the
results at the same moment, so results written after the game's last save have not been loaded yet.

When a `/reload` is needed and the game is open, the badge over the game says so in green ("new results are
ready, type /reload in game to load them") for up to five minutes; the window keeps saying it after that.

## Simulations start when you ask

The companion never starts a run by itself. When the game has saved a new snapshot, the banner turns amber
("a new snapshot from the game is waiting") and the big button is a green **Simulate now**. While a run is in
progress the same button is a red **Stop**. Stopping keeps every finished simulation, so the next Simulate now
carries on from there instead of starting over.

To have runs start by themselves again, set `"autoSimulate": true` in `config.json`.

## Joining a guild

Paste the invite line into the **Guild invite** field and press **Join guild**. The companion reads only that
field; it does not look at the clipboard.

## Repairing the addon

The installer puts the addon in the game folder. If it goes missing (a game reinstall, for example), right-click
the RaidIQ icon next to the clock and choose **Install addon (repair)**, or run the installer again.

## Guild sync runs on its own

Uploading your results and downloading the guild's results (every member, with either invite) do not wait for a simulation. They run
beside it: an upload whenever there is something new, the download every ten minutes, and both at once when you
press **Sync guild now**.

## Update notices

- **A newer RaidIQ.** The guild sheet's `Config` tab has a cell "Newest RaidIQ version". When the version typed
  there is higher than a member's own, their companion shows a notification, an amber banner ("UPDATE: a newer
  RaidIQ is out") and the same in its Version row. The installer itself is handed out by the guild (Discord); the
  companion downloads nothing.
- **Newer engine code (officers only).** Every six hours an officer's companion asks GitHub for the newest
  revision of WoWSims Forever and of the MythicSim engine and compares it with the revisions built in. When one is
  newer, the Version row says so ("For the builder: WoWSims has newer code"). That is the cue to rebuild the
  installer; nothing updates by itself, because results must come from a known, pinned engine.
- **Who used what.** Every upload carries the RaidIQ version and the engine versions it was simulated with. The
  Loot council page shows them in a Version column, orange when they differ from the officer's own.

Nothing about the user is sent for these checks: the sheet receives the guild code it already knows, GitHub
receives a plain request for a public page.

### Publishing a new build

1. Update the engines if wanted (`git pull` in `engines/wowsims-forever` and `engines/mythicsim-engine`, rebuild the
   MythicSim engine and the templates as `scripts/setup.sh` does), and run the tests.
2. Raise the version everywhere it is written (see "Publishing a release" under "Updating itself").
3. Run `bash scripts/build-installer.sh` (the installer, for new members) and `bash scripts/publish-release.sh`
   (the files installed companions update themselves from).
4. Type the new version into "Newest RaidIQ version" in the sheet's `Config` tab.
5. To offer the guild installer as a public download, run `python scripts/pack-installer.py` (needs `pip install
   py7zr`) and add `out/release/RaidIQ-Setup-<version>.7z` to the release with the two SHA-256 values it prints.
   The installer carries the guild invite, so it is only ever published inside this encrypted archive; the
   password is in `archive-password.local.txt`, which is never committed, and goes to the guild privately.

## Published best-in-slot lists

The lists that mark an item as a "published BiS candidate" are not built into the program. The companion reads
them itself, for the class and spec of the character it is simulating:

- **WoWSims Forever**: the gear sets of the spec in its repository, main branch only
  (`ui/specs/<class>/<spec>/gear_sets`).
- **MythicSim**: its public best-in-slot pages (`mythicsim.com/wow-forever/bis/...`), raid and pre-raid lists.

They are read the first time a character of that spec is simulated, kept in `%APPDATA%\RaidIQ\published\`, and
read again once a day. A new list on either side therefore reaches everyone without a new installer. The requests
name a class and a spec, nothing else. With no connection, a Retribution Paladin falls back to the copy built in;
other specs simply carry no published mark until the lists can be read.

A changed list changes the "published BiS candidate" mark at the next simulation; it does not by itself start one.

`go run -tags with_db ./tools/bischeck` reads the lists for every class and spec and prints what each source gives.

## Updating itself

The companion looks for a newer published RaidIQ when it starts and every fifteen minutes: a signed list of files on the
project's GitHub releases. Nothing about the user is sent.

When a newer version is published:

- The green **Simulate now** button is replaced by a red **UPDATE NOW** button, and the banner says so. Nothing is
  simulated on a version that is out of date, so the whole guild stays on the same engines. A run that is already in
  progress finishes first.
- **UPDATE NOW** downloads the files, checks each against the signed list, swaps them in the install folder and
  restarts the companion. The window is never brought to the front. If anything fails, nothing is changed.
- The addon travels inside the companion. After an update the new addon files are copied into the game folder, and
  the companion says when the game needs a restart to load them.
- `raidiq-companion.exe -update-now` does the same without a window, then exits.

What is trusted: only a release list signed with the release key, whose public half is built into the program
(`internal/update/pubkey.go`), and only files whose size and SHA-256 match that list. The files are not signed for
Windows, so some antivirus programs may question a program that replaces itself.

### Publishing a release (the builder)

1. Raise the version in `internal/companion/companion.go`, `cmd/raidiq-setup/main.go`, the two addon `.toc` files,
   `addon/RaidIQ/Core.lua` and `assets/*.rc`, `assets/app.manifest`. A release with the same version is not seen as
   newer.
2. `scripts/publish-release.sh` builds the companion without any guild invite, copies the MythicSim engine, writes
   and signs `raidiq-update.json`, and uploads everything as release `v<version>` with the GitHub command line
   program. `--no-upload` stops before the upload and leaves the files in `out/release/<version>`.
3. `scripts/build-installer.sh` builds the installer of the same version for new members.

**Release notes.** `release-notes.txt` lists what each version changed, the new version first, each under a line
`RaidIQ 1.2.3`. Add the new version's section at the top and keep the earlier ones. The publish script puts the
engines' change lists under the new version. The companion's What's new window (the What's new button, and once
after an update) offers every version in a drop-down list and shows the notes of the one picked.

The release key is `update-key.local.txt` at the top of the repository (never committed). Keep a copy somewhere
safe: without it no installed companion accepts another update, and everyone would need a new installer.
