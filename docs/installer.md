# Installer

`bin/RaidIQ-Setup-<version>.exe` (built by `scripts/build-installer.sh`) installs RaidIQ for the current Windows account. No
administrator rights are needed.

![Setup window](images/setup-window.png)

## What it does

| Step | Where |
| --- | --- |
| Copies `raidiq-companion.exe`, `forever-engine.exe` (MythicSim), `THIRD-PARTY-NOTICES.txt` and `uninstall.exe` | `%LOCALAPPDATA%\Programs\RaidIQ` |
| Installs the addon (`RaidIQ` and `RaidIQ_Results`; an existing results file is kept) | `<game folder>\Interface\AddOns` |
| Writes the chosen game folder into the companion's settings, keeping the other settings | `%APPDATA%\RaidIQ\config.json` |
| Start Menu shortcut, and a Desktop shortcut if ticked | the account's Start Menu and Desktop |
| Entry in Windows' "Installed apps" list, with an uninstaller | `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\RaidIQ` |
| "Start RaidIQ when Windows starts" (if ticked): starts in the tray, without its window | `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` |
| Starts the companion (if ticked); its window opens without taking the keyboard focus | |

Running the installer again updates an existing installation. A running companion is asked to quit first (the same
as pressing its Quit button), because Windows does not replace the file of a running program.

The game must be restarted once after the first install to load the addon.

## Uninstalling

Windows Settings, Apps, Installed apps, RaidIQ, Uninstall. It removes the program folder, the shortcuts and the
registry entries. It asks before removing the addon from the game folder. Settings and simulated results in
`%APPDATA%\RaidIQ` are kept.

## Flags

`-silent` (no window), `-dir <folder>`, `-wow <folder>`, `-no-register` (no shortcuts, no registry), `-no-start`,
`-uninstall`, `-preview` (show the window without activating it).

## Icon

`assets/raidiq.ico` is drawn by `go run ./tools/mkicon assets/raidiq.ico` (RaidIQ's own design: a gold arrow in a
gold ring on a dark disc). It is compiled into both programs through the `.syso` resource files, together with the
version information and a manifest (modern controls, DPI awareness).

## Not done

- The installer and the programs are not code-signed, so Windows SmartScreen will warn ("Windows protected your
  PC"; More info, Run anyway) and some antivirus programs may question it.
- 64-bit Windows only.
