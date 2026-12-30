# Loot council (guild results on a private Google Sheet)

When an item drops, officers open `/raidiq loot`, pick the item, and see every raider's simulated result for it side
by side. RaidIQ only shows numbers. It never rolls, assigns or announces loot.

## How it fits together

```
raider's companion --upload (raider code)--> Apps Script web app --> private Google Sheet
every companion  <--download (either code)-- Apps Script web app
every companion  --> RaidIQ_Results\Results.lua (guild table) --> addon: Loot council page
```

- The sheet is never shared. Companions talk only to the script in front of it, and the script checks a code.
- **Raider code**: lets a companion upload its own character's results. It cannot read anything.
- **Officer code**: uploads, and reads everyone's results.
- Each raider's percentages are against that raider's own baseline, with the guild preset their companion used.

## What is sent

Per character: name, realm, class, spec, when the results were computed, the preset name, engine names, and per
simulated item: item id, name, slot, the replaced item's name, percent per engine, verdict, whether it is already
owned, and the set change. Nothing else: no account name, no e-mail, no gear list, no explanations, no DPS figures.
Nothing is sent at all unless `guild.url` is set in the companion's settings.

## Set-up by the guild's owner of the sheet (once, about ten minutes)

1. In Google Drive create a new Google Sheet, for example "RaidIQ guild". Do not share it.
2. In the sheet: Extensions, Apps Script. Delete the sample code, paste all of
   [`docs/google-sheets/Code.gs`](google-sheets/Code.gs), and save.
3. In the script editor choose the function `setup` and press Run. Google asks you to authorise the script for
   this spreadsheet; accept. The sheet gets three tabs: `Config` (with the two codes), `Members`, `Items`.
4. Deploy, New deployment, type **Web app**. Execute as: **Me**. Who has access: **Anyone**. Deploy, and copy the
   **Web app URL** (it ends in `/exec`).
   "Anyone" is needed because companions do not sign in to Google; the codes are what protect the data.
5. Back in the sheet, paste the Web app URL into cell B3 of the `Config` tab. In the script editor run `invites`.
   The `Config` tab now shows two invite lines (they start with `RIQ1-`): one for raiders, one for officers.
6. Send the raider invite to every raider. That one line is all they need: it uploads their results and reads the guild's for the Loot council page. The officer invite does the same and adds the notice about newer engine code; give it to officers.

To replace the codes (someone left the guild): run `newCodes` in the script editor. The old invites stop working at
once; the `Config` tab shows the new invite lines to hand out.
After changing the script, use Deploy, Manage deployments, Edit, Version: New version, so the URL stays the same.

## Set-up in each companion

**Built-in raider invite.** Put the raider invite line in a file named `guild-invite.local.txt` at the top of the
repository (it is ignored by git; never commit it) and run `scripts/build-installer.sh`. The installer made that way
joins everyone as a Raider with nothing to paste; officers paste their officer invite once. Anyone who has that
installer can read and upload guild results, so share it only inside the guild. After `newCodes`, put the new raider
invite in the file and build a new installer: it replaces the old raider code on each PC by itself. The build refuses
an officer invite in that file.

Without that file:

Paste the invite line into the **Guild invite** field of the companion window and press **Join guild**. The companion shows the address and the
role (raider or officer), asks for a yes, checks the invite with the sheet, and saves it. Nothing else to do.

The same by hand: open the settings folder (button in the companion window), edit `config.json`, and add:

```json
"guild": {
  "url": "https://script.google.com/macros/s/....../exec",
  "code": "the raider code",
  "officerCode": ""
}
```

Officers put the officer code in `officerCode` (the raider code can then be left empty). Either code reads the guild's results. Restart the companion.

- Results are uploaded when a simulation finishes, once per result.
- Officers' companions read the guild's results every 10 minutes and on **Check now**, and write them into the
  addon's results file. `/reload` in game to see new data.
- Problems (wrong code, wrong address) are shown on the companion's **Now** line and in `companion.log`.

## Reading the page honestly

- A raider with no result for an item reads **not simulated**. It does not mean the item is no upgrade for them:
  their companion may not have run, or the item was not among the zones it simulates.
- Results carry their age. Gear changes after that are not reflected until that raider's companion runs again.
- A raider marked "partial" has WoWSims figures only; the cross-check had not finished when they uploaded.

## Limits and what is not verified

- The script was written against Google's documented Apps Script services but has **not been run on Google**
  from this repository; the companion side is tested against a stand-in store that follows the same protocol
  (`internal/companion/guild_test.go`), including Google's redirect before the answer.
- Anyone who has the URL and a code can upload under any character name; the codes are shared secrets, not
  per-person accounts.
- The whole table is rewritten on each upload, which is fine for a guild (a few thousand rows), not for thousands
  of raiders.
- Apps Script has daily quotas on a free Google account; a guild's use is far below them.

## About the invite line

An invite is the sheet's address and a code, packed into one line. Treat it like a password: anyone who has the
invite, raider or officer, can read the guild's results. It is not encrypted, only encoded.

## The Engines column

Each raider's row says whether their results were made with the same simulation engines as the officer's own
companion: `same as yours`, `differs` (orange) or `unknown`. The RaidIQ version is shown in the detail text but is not
compared: what changes the figures is the engine code. Click a raider to see the full versions. A raider who shows
`differs` should press UPDATE NOW in their companion and simulate again.

## Roster check: who has not submitted

The **Roster check** page (`/raidiq roster`) lists the guild's members by rank beside the results they uploaded.

1. Tick the ranks that count, for example Raider, Trial and Officer. The choice is remembered.
2. The line above the list says how many of them have submitted. Members who have not are listed first, in red.
3. For each member who submitted it shows the spec, when the results were last simulated in GMT+8 and how long ago
   (older than 7 days is marked OLD), the RaidIQ version they were made with and whether their engines are the same
   as yours.
4. **Show only who has not submitted** leaves just the names to chase.

The roster is read from the game by the addon (names, ranks, classes and levels; notes are never read) and refreshes
when the page is opened. It needs no Blizzard web API and no key. Members are matched by character name and realm, so
someone who simulated on an alt shows under that alt. Healers and tanks are not simulated and show as not submitted.
Nothing on this page is announced or sent.
