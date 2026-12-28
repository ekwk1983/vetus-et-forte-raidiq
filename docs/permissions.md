# Permissions and privacy

## Roles

Roles belong to a guild membership. A member can hold several, and the rights add up.

| Role | Purpose |
| --- | --- |
| `guild_leader` | Owns the guild workspace. At most one per guild. |
| `officer` | Runs members, rosters, presets, policies and loot decisions. |
| `raid_leader` | Runs raid rosters and presets. |
| `loot_council` | Reads loot council data and advises. |
| `guild_member` | Reads the guild basics and controls their own data. |

A platform admin manages game data, engines and ownership disputes. This is an account flag, not a guild role. It gives no routine access to guild data, and every use is audited.

In-game ranks never grant a RaidIQ role. An addon export can be forged, so it cannot carry rights.

## Matrix

"Own" means the member's own characters only. A dash means no.

| Action | Leader | Officer | Raid leader | Loot council | Member |
| --- | --- | --- | --- | --- | --- |
| See guild name and member list | Yes | Yes | Yes | Yes | Yes |
| Edit guild details | Yes | Yes | - | - | - |
| Delete guild, transfer leadership | Yes | - | - | - | - |
| Create and revoke invites | Yes | Yes | - | - | - |
| Remove a member | Yes | Yes, not the leader or another officer | - | - | - |
| Grant or remove `officer` | Yes | - | - | - | - |
| Grant or remove `raid_leader`, `loot_council` | Yes | Yes | - | - | - |
| Share a character, change or revoke sharing | Own | Own | Own | Own | Own |
| Import the in-game roster | Yes | Yes | Yes | - | - |
| Create and edit raid rosters | Yes | Yes | Yes | - | - |
| See raid rosters | Yes | Yes | Yes | Yes | Yes |
| See participation and freshness | Yes | Yes | Yes | Yes | Own |
| See shared gear, talents and results | Yes | Yes | Yes | Yes | Own |
| See shared bags and bank | If shared | If shared | - | If shared | Own |
| Queue simulations for shared characters | Yes | Yes | Yes | Yes | Own |
| Open the loot council view | Yes | Yes | Yes | Yes | - |
| Create and edit guild presets | Yes | Yes | Yes | - | - |
| Set the guild standard preset | Yes | Yes | - | - | - |
| Edit loot policies | Yes | Yes | - | - | - |
| See the active loot policy | Yes | Yes | Yes | Yes | Yes |
| Record or correct a loot decision | Yes | Yes | - | - | - |
| See loot decisions (item, winner, date) | Yes | Yes | Yes | Yes | Yes |
| See saved candidates and the reason | Yes | Yes | Yes | Yes | - |
| Confirm a character's owner | Yes | Yes | - | - | - |
| Read the guild audit log | Yes | Yes | - | - | - |

Loot decisions are always made by a person. The system orders candidates and never assigns an item.

## Sharing grants

- A grant is for one character and one guild. There is no "share everything".
- Only the owner can create it, and only while they are an active member.
- It covers worn gear, talents, professions, results and freshness. Bags and bank need the extra `shareInventory` option, which is off by default.
- Joining a guild shares nothing.
- Revoking works at once for all reads. Rejoining a guild does not restore an old grant.
- Simulations that a guild queued stop being visible to it. Running jobs may finish.
- Ranked lists saved with a past loot decision stay as the record of that decision. The app must say this before the member shares.
- Data that an officer already exported cannot be recalled.

## Server-side filtering

Every guild request goes through the same steps:

1. Resolve the user from the session. A companion token cannot call guild endpoints.
2. Load the active membership for the guild in the path. If there is none, return `404`.
3. Check the matrix for the action. If it fails, return `403`.
4. Read character data only by joining `guild_visible_characters` on both `guild_id` and `character_id`.

```sql
SELECT r.*
FROM guild_visible_characters v
JOIN item_recommendations r ON r.character_id = v.character_id
WHERE v.guild_id = $1 AND r.item_id = $2;
```

Further rules:

- Ids in a request body, such as a roster or policy id, are checked against the guild in the path.
- A raid roster link does not allow reading a character. A grant does.
- An unshared character looks the same as one that does not exist in RaidIQ.
- Inventory queries also check `share_inventory`. Ownership labels such as `already_owned` can reveal bag contents. Without that option they are based on worn gear only.
- Exports use the same filters as the screens.
- Tests must cover a member of guild A asking for data of guild B, for every guild endpoint. Row-level security in PostgreSQL is a possible second layer. It is not in the first migration.

## Character ownership

An addon export is a file on the player's own computer. **It can be edited or forged.** RaidIQ cannot prove who owns a character, or that the gear is real. The checks below make false data harder to submit and easier to notice.

| Check | What it shows | Limit |
| --- | --- | --- |
| `companion_bound`: uploaded by a paired companion | The file came through a paired device of this account | The file itself can be edited first. The companion can be imitated by someone with the device token. |
| `roster_matched`: the GUID, or the name and realm, is in the guild roster import | The character exists in that guild | It does not show who plays it. The roster is also an addon export. |
| `officer_confirmed`: an officer confirms the owner | A person vouches for it, for example after asking in guild chat | It depends on the officer's care. It counts in that guild only. |

Other mitigations:

- The loot council view shows the source of the data (companion, pasted or reconstructed) and which checks passed.
- The backend recomputes item sets and reports differences from the export.
- Unknown items, enchants that do not fit the slot and impossible talent totals are flagged.
- Sudden gear changes between snapshots are visible in the history.
- Officers can inspect the character in game before a decision. This is still the best check.

No check blocks a player from simulating. Each guild decides in its loot policy which checks it wants to see.

An official account link that proves ownership would be better. Whether one exists for this game is to verify.

### Disputes

The first account to upload a GUID owns the row. A second account gets `409 character_claimed` and can open a claim. A platform admin decides. If the claim is upheld, the character row and its data are deleted, and the claimant uploads again. The new owner never receives the old owner's history. A pattern of false claims is visible in the audit log.

The `409` reveals that someone has already uploaded that GUID. It never says who.

## Privacy

| Data | Kept |
| --- | --- |
| OAuth provider and subject id | Yes |
| Email | Only if the provider returns it and the user agrees. It is optional. |
| Game account name or password | Never. The companion must not send the account folder name. |
| Character name, realm, GUID, gear, talents, inventory | Yes, private to the owner until shared |
| Chat, friends, mail | Never collected |

Imported guild rosters contain names of people who may not use RaidIQ. Only name, realm, GUID, class, level and rank are kept. They are visible inside that guild only.

Users can download all their data and delete a character or the whole account without contacting support. `database.md` lists what each deletion removes and what stays.

## Audit

These actions write to `audit_log`: sign-in, device pairing and revocation, sharing changes, membership and role changes, guild deletion, roster imports, preset and policy changes, loot decisions, ownership confirmations and claims, exports of guild data, character and account deletion, and all platform admin actions.

Entries hold ids and changed field names. They hold no character names, gear or tokens.
