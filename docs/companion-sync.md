# Companion application

A WoW addon cannot make HTTP requests. The companion is a small desktop program that moves files between the addon and the RaidIQ server. It is optional. Copy and paste always works without it.

Items marked **to verify** must be checked on a real World of Warcraft: Forever install. They are assumptions until then.

## Data flow

```
addon  -> SavedVariables file -> companion -> HTTPS -> server
server -> HTTPS -> companion -> results file -> addon (at next load)
```

## Files

Expected layout, **to verify**:

```
<WoW folder>\_forever_\WTF\Account\<account folder>\SavedVariables\RaidIQ.lua
```

| File | Companion access | Purpose |
| --- | --- | --- |
| `RaidIQ.lua` | Read only | Snapshots written by the addon |
| `Interface\AddOns\RaidIQ_Results\Results.lua` | Write | Results for the addon to show; see results-file.md and companion.md |

Keep the two apart. The companion never writes to the file that holds the player's snapshots.

The user picks the WoW folder, or confirms one that the companion found. The companion reads only the RaidIQ files in it. The account folder name can identify a game account, so it stays on the computer and is not logged or uploaded.

### Parsing

The file is Lua source. The companion must not execute it. It uses a small parser that accepts only assignments of tables, strings, numbers, booleans and nil, with limits on size and depth.

The addon stores each snapshot as one JSON string that follows `raidiq-character.v1`. The companion takes the string out and checks it against the schema. It uploads the object unchanged, because unknown fields must survive.

## When the game writes and reads

The client writes SavedVariables only at logout or `/reload`. It reads them only when the UI loads. This has two effects.

**Uploads are not instant.** A new item reaches the server only after the next logout or `/reload`.

**Results are not instant.** Even when the companion has new results, the addon sees them only after the next UI load.

Neither the addon nor the companion can shorten this. The addon can show a hint such as "Reload to sync". The player decides when to reload.

### Risk: the game can overwrite the results file

At `/reload` the client writes its in-memory variables to disk and then loads them again. If the companion changed a SavedVariables file while the game was running, that write would probably replace the change before the addon reads it. **To verify.**

Until it is tested, treat it as true:

- While the client is running, the companion holds results back. It writes them after the client has closed.
- "Is the client running" is answered by the operating system's process list. The companion does not open the process.
- The server keeps all results, so a lost write is repeated later.

A possible alternative is a separate data addon, for example `Interface\AddOns\RaidIQ_Data\Data.lua`. The client does not save over addon files, so results could arrive at `/reload`. Two points are **to verify**: that `/reload` reads a changed addon file again, and that the game's addon policy allows it. If both hold, this is the better design.

## Watching the file

1. Watch the folder, not the file, because the client may replace the file.
2. After a change, wait until size and modified time have been stable for 2 seconds.
3. Open the file with shared read access. If it is locked or does not parse, retry with increasing waits up to 1 minute.
4. Also check once at start and every 5 minutes, because file events can be missed.
5. If parsing still fails, keep the last good state and show the error.

The times are starting values, to tune.

## Pairing

1. The companion calls `POST /companion/pairings`. It receives a short user code and a secret poll token.
2. It shows the code. The user signs in on the website and types the code there.
3. The website shows the device name and asks the user to approve.
4. The companion polls with its secret. After approval it receives a device token once.

Codes expire after 10 minutes. The companion never sees a website password, OAuth token or game password.

The website must tell the user to approve only a code from their own screen. Otherwise an attacker could ask a victim to approve the attacker's device.

### Token storage

- The token goes in the operating system's credential store: Windows Credential Manager, or Keychain on macOS. It is never put in a config file or log.
- The server stores only a hash.
- A device token can upload snapshots and read results for its own user. It cannot use guild, sharing, role or loot endpoints.
- The user can revoke a device on the website. On `401` the companion deletes its token, stops and asks to pair again.

## Upload and dedupe

1. Compute the content hash of each snapshot, without `snapshotAt`.
2. Skip it if hash and `snapshotAt` match the last accepted upload for that character.
3. Add the snapshot to a small queue on disk.
4. Send it with an `Idempotency-Key` made from the content hash and `snapshotAt`. A retry is then safe.
5. Remove it from the queue only after a success answer.

| Answer | Companion action |
| --- | --- |
| `200`, `201` | Done |
| `401` | Stop and ask to pair again |
| `409 character_claimed` | Keep it local and tell the user |
| `409 idempotency_in_progress` | Retry shortly |
| `413`, `422` | Do not retry. Show the reason and keep the file for a bug report. |
| `429` | Wait for `Retry-After` |
| `5xx` or no network | Retry with increasing waits and random spread |

The server repeats every check. The companion's checks only save traffic.

The user chooses which characters to upload. A character found for the first time is not uploaded until the user agrees. Uploading does not share it with any guild.

## Writing results

- Ask the server for results changed since the last sync, using `ETag`.
- Write to a temporary file in the same folder, then rename it over the old one.
- Write data only. Escape all text, so that an item or guild name cannot become Lua code.
- Include a format version, the time of writing, the character GUID, the snapshot hash, and the engine and game data versions.
- The addon compares the snapshot hash with the current gear. If they differ, it marks the results as out of date.
- Only the user's own results are written. Other members' data stays on the website.
- Keep the file small, because the client loads all of it. The limit is **to verify**.

## Manual fallback

- **Export:** the addon shows the JSON in a text box. The player copies it and pastes it on the website.
- **Import:** the website gives a results string. The player pastes it into the addon.

This path has the same schema and server checks. A pasted snapshot is marked as pasted, and does not count as `companion_bound`. The text length that the client's edit box can handle is **to verify**. If it is too short, the export needs compression or parts.

## What it must never do

- Inject code or a library into the game process.
- Read or write game memory.
- Change the game client or its files.
- Send key presses, clicks or commands to the game, including `/reload`.
- Read game network traffic.
- Read game credentials, or files of other addons.
- Assign loot or act for an officer.

## Updates and logs

Releases are signed, and the companion checks the signature before it installs an update. Logs stay on the computer and hold no tokens, account folder names or full snapshots. The user can read a log before sending it.

## Open questions for a real client

1. The exact folder name and SavedVariables path.
2. The order of writing and reading at `/reload`, and whether an outside change survives it.
3. Whether a changed file in an addon folder is read at `/reload`.
4. Whether addon policy allows a companion to write a data addon.
5. Whether the file is replaced or rewritten in place, and how long it stays locked.
6. What happens to SavedVariables after a client crash.
7. Practical size limits for SavedVariables and for text boxes.
8. Whether several accounts or clients on one computer cause conflicts.
9. Whether the GUID stays the same after a rename or realm transfer.
10. Whether the addon can read the full guild roster, and with which GUIDs.
11. When bank contents can be read.
