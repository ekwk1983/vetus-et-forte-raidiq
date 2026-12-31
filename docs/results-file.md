# Results hand-over file (`RaidIQ_Results`)

The companion writes simulation results where the addon can read them at the next `/reload`.

## Why a separate addon folder

The game overwrites `SavedVariables\RaidIQ.lua` at every reload and logout, so the companion never writes there.
It writes a second, data-only addon instead:

```
<WoW>\_forever_\Interface\AddOns\RaidIQ_Results\RaidIQ_Results.toc
<WoW>\_forever_\Interface\AddOns\RaidIQ_Results\Results.lua
```

The game only reads addon files, and reads them again at `/reload`. `RaidIQ.toc` lists `RaidIQ_Results` as an optional
dependency so it loads first. A new addon folder is only noticed when the game starts, so the folder is installed
together with the addon; afterwards only `Results.lua` changes.

`Results.lua` contains one assignment and no code:

```lua
RaidIQ_Results = {
  schema = 1,
  generatedAt = "2026-12-28T10:00:00Z",
  companionVersion = "0.1.0",
  engineVersions = { wowsims = "f9b04ca8d953", mythicsim = "6015392c959a" }, -- the engines built into that companion; officers compare raiders with these
  characters = {
    ["Player-1234-0ABCDEF0"] = { ... },   -- same key as RaidIQDB.characters (ns.CharacterKey())
  },
}
```

## Character entry

| Field | Type | Meaning |
|---|---|---|
| `name`, `realm` | string | For display |
| `status` | string | `complete`, `partial`, `unsupported`, `error` |
| `statusText` | string | One plain sentence to show under the header |
| `computedAt` | string | UTC time the results were written |
| `snapshotAt` | string | `snapshotAt` of the snapshot the results belong to |
| `gearHash` | string | Copied from `RaidIQDB.characters[key].gearHash`; the gear the results were simulated for (the addon no longer marks results stale from it) |
| `preset` | string | Name of the simulation preset |
| `engines` | list | `{ id, name, version, baselineDps, stdErr, iterations }`, one per engine that produced a baseline |
| `sets` | list of string | Worn sets, ready to show |
| `items` | list | Results, best first (see below) |
| `best` | table or nil | `{ changes = { { slot, from, to } }, pct = { wowsims = 11.53 }, note }`: best configuration evaluated |
| `skippedCount` | number | Candidates not simulated (wrong class, weapon type and so on) |
| `notes` | list of string | Limitations to show at the bottom |

`status` values: `partial` means the first engine has finished and the cross-check is still running; `unsupported`
means the character's class and spec have no simulation template yet (`items` is empty); `error` carries the reason
in `statusText`.

## Item entry

| Field | Type | Meaning |
|---|---|---|
| `itemId` | number | |
| `name` | string | |
| `slot` | string | Slot key, for example `mainHand`, `finger2` |
| `replaces`, `replacesId` | string, number | The worn item it was compared against; absent for an empty slot |
| `verdict` | string | `confirmed_upgrade`, `confirmed_downgrade`, `negligible`, `conflicting`, `insufficient_confidence`, `unsupported_mechanic`, `single_engine`, `not_simulated` |
| `verdictText` | string | The verdict in words, for example `Confirmed upgrade` |
| `direction` | string | `upgrade`, `downgrade`, `negligible`, `unclear` |
| `pct` | table | Percent change per engine id against that engine's own baseline, for example `{ wowsims = 3.79, mythicsim = 2.89 }`. An engine that did not run the item is absent |
| `err` | table | Standard error of `pct`, in percentage points, per engine id |
| `dps` | table | DPS change per engine id |
| `classes` | list of string | Classifications in words, for example `Personal BiS` |
| `classIds` | list of string | The same classifications as stable ids: `personal_bis`, `published_bis_candidate`, `near_bis`, `temporary_upgrade`, `future_set_progression`, `current_downgrade`, `already_owned`, `not_evaluated`, `immediate_upgrade`. Use these for logic, `classes` for display |
| `itemLevel` | number or nil | |
| `zones` | list of string or nil | Zone names the item comes from, for filtering |
| `enchantNote` | string or nil | What happened to the worn enchant in the comparison |
| `setChange` | string or nil | For example `Soulforge Armor 6 to 5, loses 6-piece` |
| `source` | string or nil | Where it drops |
| `owned` | boolean or nil | True when the item is in the character's bags or bank |
| `explanation` | string | One or two sentences |

The same `itemId` can appear twice with different `slot` values (rings, trinkets).

All numbers are real simulation output. An item that was not simulated is not in the list, and the addon shows
nothing for it.

## `setBreak` (optional, per item)

Present when the item replaces a set piece and a set bonus is lost. It splits the net result of one engine in two:

| Field | Meaning |
| --- | --- |
| `engine` | Display name of the engine the split comes from (WoWSims; MythicSim has no way to do this) |
| `costPct` | Simulated: the worn loadout with the replaced piece no longer counting toward its set, against the worn loadout. Negative when the bonus is worth something |
| `stdErrPct` | Standard error of `costPct` |
| `itemAlonePct` | Derived: that engine's net percentage minus `costPct`. It ignores any interaction between the new item and the lost bonus |
| `iterations` | Iterations of the set-cost simulation |

The set cost depends only on the slot, so it is simulated once per slot. The companion test
`TestSetlessCopyIsolatesTheSetBonus` checks that the set-less copy of an item is otherwise identical (a non-set
item's copy gives exactly the baseline figure).

## Items added by the player

- `custom = true` on an item the player added with `/raidiq add` or the box on the Upgrades page; its `classes` also holds "Added by you".
- `customNotSimulated` (entry level, optional): a list of `{ itemId, name, reason }` for added items that were
  skipped, for example "not in the game data".

## Which snapshot the results stand for

Each character entry carries `snapshotHash` (the addon's `contentHash` of the snapshot that was simulated) and
`watchKey` (the ids of the items the player added, sorted, joined with commas). The addon compares both with what
it holds now: equal means "this snapshot has already been simulated", different means "not simulated yet". Entries
written by older companions have neither field, and the addon then says nothing about it.
