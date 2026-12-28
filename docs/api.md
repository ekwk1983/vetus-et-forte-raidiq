# REST API

JSON over HTTPS. Base path: `/api/v1`. This is a design. Values in the examples are placeholders, not game data.

## Conventions

**Fields** use camelCase. Times are UTC in RFC 3339 format. Ids are uuids unless noted. Item, zone and NPC ids are game ids. Clients must ignore fields they do not know.

**Callers**

| Name | Credential |
| --- | --- |
| Public | None |
| User | Session cookie: `HttpOnly`, `Secure`, `SameSite=Lax`. Requests that change data also need the `X-CSRF-Token` header. |
| Companion | `Authorization: Bearer <device token>`. It works only where this document says so. |
| Admin | User with the platform admin flag |

Guild roles are in `permissions.md`. "Member" below means any active member of the guild in the path.

**Errors** have one shape:

```json
{"error":{"code":"validation_failed","message":"Snapshot does not match the schema.","requestId":"req_example","details":[{"path":"/profiles/0/spec","problem":"required"}]}}
```

| Status | Codes |
| --- | --- |
| 400 | `bad_request`, `invalid_cursor` |
| 401 | `unauthenticated` |
| 403 | `forbidden`, `csrf_failed` |
| 404 | `not_found`. Also used when the caller may not know that the thing exists. |
| 409 | `conflict` and the specific codes listed with an endpoint |
| 413 | `payload_too_large` |
| 422 | `validation_failed`, `idempotency_key_reused` |
| 429 | `rate_limited`, with a `Retry-After` header |
| 500, 503 | `internal`, `unavailable` |

The tables list only extra codes. Any endpoint can return 400, 401, 403, 404, 422, 429 and 5xx.

**Pagination.** Lists take `limit` (default 50, maximum 200) and `cursor`. The cursor is opaque. The answer is `{"items":[...],"nextCursor":null}`. Order is newest first unless noted.

**Idempotency.** `POST` endpoints marked **I** accept an `Idempotency-Key` header. Snapshot uploads and loot decisions require it. Keys belong to the user and last 24 hours. The same key and body returns the first answer. The same key with another body returns `422 idempotency_key_reused`. A repeat while the first request is running returns `409 idempotency_in_progress`.

**Rate limits.** These are starting values, to tune under real load.

| Group | Limit |
| --- | --- |
| Sign-in and pairing | 10 per minute per IP address |
| Pairing code attempts | 5 per 10 minutes per user |
| Snapshot uploads | 30 per hour per user |
| Simulation requests | 20 per hour per user, 200 per hour per guild |
| Open simulation runs | 500 per user |
| Other requests | 300 per minute per user |

**Long work** returns `202` with a batch. Poll `GET /simulation-batches/{id}`. Phase 1 has no push channel.

## Auth and session

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /auth/{provider}/start?returnTo=/path` | Public | Redirects to the OAuth provider, with `state` and PKCE. `returnTo` must be a local path. |
| `GET /auth/{provider}/callback` | Public | Checks `state`, sets the session cookie, redirects |
| `GET /session` | User | Current user, guilds and CSRF token |
| `DELETE /session` | User | Signs out. `204` |
| `PATCH /me` | User | Body `{"displayName":"Example User"}`. Returns the user. |
| `GET /me/export` | User | Downloads all the user's data as one JSON file |
| `DELETE /me` | User | Body `{"confirm":"DELETE"}`. `204`. `409 leader_must_transfer` if the user leads a guild with other members; add `"leaveGuildsLeaderless":true` to go on. |

`GET /session` returns:

```json
{"user":{"id":"00000000-0000-0000-0000-000000000001","displayName":"Example User","isPlatformAdmin":false},
 "guilds":[{"id":"00000000-0000-0000-0000-0000000000a1","name":"Example Guild","roles":["guild_member"]}],
 "csrfToken":"example"}
```

## Companion devices

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `POST /companion/pairings` | Public | Starts pairing. `201` |
| `POST /companion/pairings/lookup` | User | Body `{"userCode":"ABCD-EFGH"}`. Returns `pairingId`, device name and start time, to show before approval. |
| `POST /companion/pairings/{id}/approve` | User | Body `{"userCode":"ABCD-EFGH"}`. `204`. `409 pairing_expired` |
| `POST /companion/pairings/{id}/token` | Public, with poll token | Body `{"pollToken":"..."}`. `202` while waiting, then `200` once with the device token. `409 pairing_expired`, `409 pairing_used` |
| `GET /companion/devices` | User | Lists devices |
| `DELETE /companion/devices/{id}` | User | Revokes a device. `204` |
| `GET /companion/results` | Companion | Results for the user's own characters, for the addon's file. Supports `ETag` and `If-None-Match`. |

```json
// POST /companion/pairings
{"deviceName":"Example PC","appVersion":"0.0.0"}
// 201
{"pairingId":"00000000-0000-0000-0000-0000000000b1","userCode":"ABCD-EFGH","pollToken":"example-secret","pollIntervalSeconds":5,"expiresAt":"2000-01-01T00:10:00Z"}
// token, 200
{"deviceId":"00000000-0000-0000-0000-0000000000b2","deviceToken":"example-secret"}
```

## Characters and snapshots

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /characters` | User, Companion | Own characters |
| `GET /characters/{id}` | Owner | Character, profiles, current gear, freshness |
| `DELETE /characters/{id}` | Owner | Deletes it and its data. `204` |
| `DELETE /characters/{id}/profiles/{profileId}` | Owner | Deletes a profile and its loadouts. `204` |
| `POST /snapshots` **I** | User, Companion | Uploads one canonical snapshot |
| `POST /snapshots/validate` | User | Same body as an upload. Checks it and stores nothing. |
| `GET /characters/{id}/snapshots` | Owner | Snapshot history, one row per submission |
| `GET /snapshots/{id}` | Owner | Snapshot with raw JSON |
| `POST /characters/claims` | User | Opens an ownership claim. Body `{"region":"eu","realm":"Example Realm","guid":"Player-0000-00000000","note":"..."}`. `201` |

### Upload

`POST /snapshots` takes the document defined in `schemas/raidiq-character.v1.schema.json`, inside a wrapper. The manual import form sends the pasted text through the same endpoint. The maximum body is 2 MiB.

```json
{"channel":"companion","region":"eu","snapshot":{"schema":"raidiq.character","schemaVersion":1,"...":"..."}}
```

- `channel` is `companion` or `web_paste`. The server checks it against the credential.
- `region` is used only when the snapshot has none. If both exist and differ, the answer is `422`.
- Exactly one profile must be active. JSON Schema does not check this, so the server does.
- A `snapshotAt` more than 10 minutes in the future is rejected.

```json
// 201 for a new state, 200 for a known state
{"characterId":"00000000-0000-0000-0000-0000000000c1",
 "snapshotId":"00000000-0000-0000-0000-0000000000d1",
 "contentHash":"<64 hex characters>",
 "isNewState":true,"isCurrent":true,
 "changed":["equipment"],
 "warnings":[{"code":"unknown_item","slot":"head","itemId":1}]}
```

`changed` can hold `equipment`, `talents` and `build`. `isCurrent` is false when a newer snapshot is already stored. Other warning codes: `unknown_enchant`, `set_mismatch`, `missing_guid`, `missing_region`, `spec_unsupported`.

Errors: `409 character_claimed`, `413 payload_too_large`, `422 unsupported_schema_version`.

An upload does not start a simulation. The caller requests one.

## Simulations

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `POST /characters/{id}/simulations` **I** | Owner | Starts a batch. `202` |
| `POST /guilds/{guildId}/simulations` **I** | Leader, officer, raid leader, loot council | Starts batches for shared characters with a guild preset. `202` |
| `GET /simulation-batches/{id}` | Owner, or the guild that asked for it | Status, runs and comparisons |
| `DELETE /simulation-batches/{id}` | The user who asked | Cancels open work. `204`. `409 batch_finished` |
| `GET /characters/{id}/simulations` | Owner | Batch history |
| `GET /simulation-comparisons/{id}` | Owner, or a guild role that may see the character's results | Full record of one comparison |

```json
// POST /characters/{id}/simulations
{"kind":"item_upgrades","profileId":"00000000-0000-0000-0000-0000000000e1",
 "presetVersionId":"00000000-0000-0000-0000-0000000000f1",
 "iterationsTier":"standard",
 "candidates":[{"slot":"head","itemId":1,"suffixId":0,"enchantEffectId":0}]}
// 202
{"batches":[{"id":"00000000-0000-0000-0000-000000000101","status":"queued","runsTotal":4,"runsCached":2}]}
```

`kind` is `baseline`, `item_upgrades`, `optimize` or `progression`. The guild endpoint also takes `itemIds` and `characterIds`, and uses kind `loot_council`. It reports characters that are not visible to the guild as `not_found`.

Errors: `409 no_snapshot`, `422 item_not_usable`, `422 too_many_candidates`, `429 queue_limit_reached`.

```json
// GET /simulation-batches/{id}
{"id":"00000000-0000-0000-0000-000000000101","kind":"item_upgrades","status":"partial",
 "runs":[
  {"runNo":0,"role":"baseline","engine":"wowsims","state":"completed","resultId":"00000000-0000-0000-0000-000000000111"},
  {"runNo":1,"role":"baseline","engine":"mythicsim","state":"refused","reason":"example reason from the engine"}],
 "createdAt":"2000-01-01T00:00:00Z","finishedAt":"2000-01-01T00:01:00Z"}
```

A run's `state` is `queued`, `running`, `failed`, `cancelled`, or the engine outcome: `completed`, `refused`, `rejected`, `not_prepared`. A refusal is a normal answer and always has a reason.

```json
// GET /simulation-comparisons/{id}
{"id":"00000000-0000-0000-0000-000000000121",
 "engine":"wowsims","engineRevision":"0000000","gameDataRevision":"0000000",
 "baselineDps":100.0,"candidateDps":101.0,"dpsDifference":1.0,"percentDifference":1.0,
 "differenceStandardError":0.5,"standardErrorMethod":"independent",
 "iterations":{"baseline":1000,"candidate":1000},
 "configuration":{"...":"..."},
 "unsupportedEffects":[],"limitations":[],
 "createdAt":"2000-01-01T00:00:00Z"}
```

## Recommendations

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /characters/{id}/upgrades` | Owner | Latest recommendation per item and slot. Filters: `profileId`, `presetVersionId`, `slot`, `verdict`, `classification`, `zoneId`. |
| `GET /recommendations/{id}` | Owner, or a guild role that may see the character's results | One recommendation with its explanation |
| `GET /characters/{id}/personal-bis` | Owner | Current personal BiS set for `profileId` and `label` |
| `GET /characters/{id}/progression` | Owner | Current progression plan for `profileId` |

A recommendation:

```json
{"id":"00000000-0000-0000-0000-000000000131",
 "item":{"itemId":1,"name":"Example Item","suffixId":0,"enchantEffectId":0},
 "slot":"head","replacedSlots":["head"],
 "verdict":"single_engine",
 "classifications":["temporary_upgrade","published_bis_candidate"],
 "engines":{
  "wowsims":{"state":"completed","comparisonId":"00000000-0000-0000-0000-000000000121","dpsDifference":1.0,"percentDifference":1.0,"differenceStandardError":0.5},
  "mythicsim":{"state":"refused","reason":"example reason from the engine"}},
 "setChanges":[{"setId":1,"name":"Example Set","piecesBefore":3,"piecesAfter":2,"bonusesLost":[3],"bonusesGained":[]}],
 "explanation":{"summary":"Example text.","facts":[{"code":"set_bonus_lost","setId":1,"pieces":3}]},
 "publishedBis":{"source":"Example Guide","guideVersion":"1","publishedOn":null},
 "isStale":false,"createdAt":"2000-01-01T00:00:00Z"}
```

`verdict` and `classifications` use the enum values in the migration. `isStale` is true when gear, talents, build, engine version or game data has changed since. An item that has not been simulated has the verdict `not_simulated` and the classification `not_evaluated`. It is never shown as "no upgrade".

`personal-bis` returns the items, each engine's result, the item pool, `isExhaustive`, and `isStale`. When `isExhaustive` is false, a client must say "best set found". `progression` returns ordered steps. Each has the acquired items, the full set, the engine results and the set changes. Both return `404 not_computed` if nothing exists yet.

## Guilds, members and sharing

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `POST /guilds` | User | Body `{"name":"Example Guild","realm":"Example Realm","region":"eu"}`. The creator becomes leader. `201`. `409 guild_exists` if a verified guild has the name. |
| `GET /guilds/{guildId}` | Member | Details and own roles |
| `PATCH /guilds/{guildId}` | Leader, officer | Edits details |
| `DELETE /guilds/{guildId}` | Leader | Body `{"confirm":"Example Guild"}`. `204` |
| `POST /guilds/{guildId}/invites` | Leader, officer | Body `{"maxUses":1,"expiresInHours":24}`. Returns the code once. `201` |
| `GET /guilds/{guildId}/invites` | Leader, officer | Lists invites, without codes |
| `DELETE /guilds/{guildId}/invites/{id}` | Leader, officer | Revokes an invite. `204` |
| `POST /guild-invites/accept` | User | Body `{"code":"example"}`. `200`. `409 invite_expired`, `409 already_member` |
| `GET /guilds/{guildId}/members` | Member | Members and roles |
| `PUT /guilds/{guildId}/members/{membershipId}/roles` | Leader, officer | Body `{"roles":["guild_member","raid_leader"]}`. Limits are in `permissions.md`. |
| `POST /guilds/{guildId}/leader` | Leader | Body `{"membershipId":"..."}`. Transfers leadership. `204` |
| `DELETE /guilds/{guildId}/members/{membershipId}` | Leader, officer, or the member | Removes or leaves. Revokes that member's sharing. `204`. `409 leader_must_transfer` |
| `GET /characters/{id}/sharing` | Owner | Active and past grants |
| `PUT /characters/{id}/sharing/{guildId}` | Owner | Body `{"shareInventory":false}`. Creates or changes the grant. `409 not_a_member` |
| `DELETE /characters/{id}/sharing/{guildId}` | Owner | Revokes at once. `204` |
| `GET /guilds/{guildId}/characters` | Leader, officer, raid leader, loot council | Shared characters |
| `GET /guilds/{guildId}/characters/{characterId}` | Same | Shared gear, talents, results. Inventory only if shared. |
| `PUT /guilds/{guildId}/characters/{characterId}/confirmation` | Leader, officer | Confirms the owner. `204` |
| `DELETE /guilds/{guildId}/characters/{characterId}/confirmation` | Leader, officer | Withdraws it. `204` |
| `GET /guilds/{guildId}/audit` | Leader, officer | Audit entries |

Guild names in the invite and member answers come from users. Clients must escape them.

## Rosters

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `POST /guilds/{guildId}/roster-imports` **I** | Leader, officer, raid leader | Stores a copy of the in-game roster. `201` |
| `GET /guilds/{guildId}/roster-imports/latest` | Leader, officer, raid leader, loot council | Latest copy. `404 roster_unavailable` |
| `POST /guilds/{guildId}/rosters` | Leader, officer, raid leader | Creates a raid roster. `201` |
| `GET /guilds/{guildId}/rosters` | Member | Lists raid rosters |
| `GET /guilds/{guildId}/rosters/{id}` | Member | Roster with members |
| `PATCH /guilds/{guildId}/rosters/{id}` | Leader, officer, raid leader | Edits name, zone, time, or archives |
| `PUT /guilds/{guildId}/rosters/{id}/members` | Leader, officer, raid leader | Replaces the member list. Uses `If-Match`; `409 roster_changed` |

```json
// PUT members
{"members":[{"name":"Examplechar","realm":"Example Realm","classFile":"PALADIN","spec":"retribution","raidRole":"dps","attendance":"confirmed"}]}
```

The server links a name to a character only if that character is shared with the guild. Whether the addon can export the full guild roster is to verify. Officers can type it in.

## Participation and freshness

`GET /guilds/{guildId}/participation?rosterId=&presetVersionId=`

Callers: leader, officer, raid leader, loot council. Without `rosterId` it covers the latest roster import plus shared characters. Without `presetVersionId` it uses the guild standard preset.

```json
{"roster":{"state":"available","takenAt":"2000-01-01T00:00:00Z","source":"addon_import"},
 "counts":{"up_to_date":1,"never_submitted":1},
 "items":[
  {"name":"Examplechar","realm":"Example Realm","characterId":"00000000-0000-0000-0000-0000000000c1","sharing":"active","freshness":"up_to_date","engineDataOutdated":false,"lastSnapshotAt":"2000-01-01T00:00:00Z","lastSimulatedAt":"2000-01-01T00:01:00Z","verification":["companion_bound"]},
  {"name":"Examplealt","realm":"Example Realm","characterId":null,"sharing":"none","freshness":"never_submitted"}],
 "nextCursor":null}
```

- `roster.state` is `available` or `unavailable`. When it is unavailable, the list holds only shared characters and is not complete. Clients must say so.
- A person the server cannot place, because there is no roster data, has `roster_unavailable`.
- `never_submitted` means nothing is shared with this guild. It does not mean that the player refused or is absent.
- `engineDataOutdated` is true when the last result used an older engine or game data version. The status can still be `up_to_date`, because the character has not changed.

## Loot council

`GET /guilds/{guildId}/loot-council/items/{itemId}?rosterId=&suffixId=&presetVersionId=`

Callers: leader, officer, raid leader, loot council. It returns the eligible characters in the order of the active policy.

```json
{"item":{"itemId":1,"name":"Example Item"},
 "presetVersionId":"00000000-0000-0000-0000-0000000000f1",
 "policy":{"id":"00000000-0000-0000-0000-000000000141","name":"Example Policy","version":1},
 "candidates":[
  {"position":1,"characterId":"00000000-0000-0000-0000-0000000000c1","name":"Examplechar","spec":"retribution",
   "verdict":"conflicting","classifications":["near_bis"],
   "engines":{"wowsims":{"state":"completed","dpsDifference":1.0,"percentDifference":1.0,"differenceStandardError":0.5},
              "mythicsim":{"state":"completed","dpsDifference":-1.0,"percentDifference":-1.0,"differenceStandardError":0.5}},
   "setChanges":[],"freshness":"equipment_changed","dataSource":"addon","verification":[],
   "recentLoot":[{"itemId":2,"acquiredAt":"2000-01-01T00:00:00Z"}],
   "orderReasons":[{"rule":"percent_difference","value":1.0}]}],
 "notRanked":[{"name":"Examplealt","characterId":null,"freshness":"never_submitted","reason":"no_shared_data"}],
 "ineligibleCount":0,"rosterState":"available"}
```

- The two engines' numbers are never averaged into one.
- Everyone who cannot be ranked is in `notRanked` with a reason. Nobody is dropped silently.
- Reasons: `no_shared_data`, `not_simulated`, `spec_unsupported`, `sim_failed`, `role_not_supported`. The last one is for tanks and healers, who are not ranked by DPS.
- Old data stays in the list, with its freshness shown.
- Characters whose class cannot use the item are left out. Their number is in `ineligibleCount`.
- The read starts no simulations. Use `POST /guilds/{guildId}/simulations`.

`GET /guilds/{guildId}/loot-council/zones/{zoneId}` lists the zone's loot from the current game data, by NPC or by the source label. For each item it gives the number of characters with an upgrade verdict.

## Loot policies

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /guilds/{guildId}/loot-policies` | Member | Active policy. Leader and officers also see old versions. |
| `POST /guilds/{guildId}/loot-policies` | Leader, officer | Adds a version. `201` |
| `POST /guilds/{guildId}/loot-policies/{id}/activate` | Leader, officer | Makes it active. `204` |

```json
{"name":"Example Policy","rules":{"order":["classification","percent_difference","recent_loot"],"recentLootDays":14,"requireFreshData":false}}
```

The rule list above is an example of the shape. The final set of rules is not decided.

## Loot decisions

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `POST /guilds/{guildId}/loot-decisions` **I** | Leader, officer | Records a decision. `201` |
| `GET /guilds/{guildId}/loot-decisions` | Member | History. Filters: `itemId`, `characterId`, `rosterId`, `from`, `to`. |
| `GET /guilds/{guildId}/loot-decisions/{id}` | Member | One decision. Candidates and reason need a council role or higher. |
| `POST /guilds/{guildId}/loot-decisions/{id}/corrections` **I** | Leader, officer | Adds a decision that replaces this one. `409 already_corrected` |
| `GET /characters/{id}/loot-history` | Owner | Items received |

```json
{"itemId":1,"suffixId":0,"rosterId":"00000000-0000-0000-0000-000000000151",
 "outcome":"awarded","awardedTo":{"characterId":"00000000-0000-0000-0000-0000000000c1"},
 "reason":"Example reason."}
```

- `outcome` is `awarded`, `disenchanted`, `banked` or `not_awarded`. A correction can also be `voided`.
- `awardedTo` can be `{"name":"Examplechar","realm":"Example Realm"}` for a player without shared data.
- The officer may choose anyone. The order of the list does not limit the choice.
- The server saves the ranked list with the decision. It builds the list itself and does not accept one from the client.
- A decision does nothing in game. An officer still hands out the item.

## Presets

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /presets?classFile=&spec=&guildId=` | User | System presets, own presets, and those of a guild the user is in |
| `POST /presets` | User | Creates a player preset. `basePresetId` can name the guild preset it overrides. `201` |
| `POST /guilds/{guildId}/presets` | Leader, officer, raid leader | Creates a guild preset. `201` |
| `GET /presets/{id}` | Anyone who can see it | Preset with all versions |
| `POST /presets/{id}/versions` | Owner; for guild presets leader, officer, raid leader | Adds a version. `201` |
| `PUT /guilds/{guildId}/presets/{id}/standard` | Leader, officer | Makes it the guild standard for its class and spec. `204` |
| `DELETE /presets/{id}` | Same as adding a version | Archives it. `204`. `409 preset_is_standard` |

```json
{"name":"Example Preset","classFile":"PALADIN","spec":"retribution",
 "encounter":{"...":"..."},"rotation":null,"consumables":{},"buffs":{},"debuffs":{}}
```

Every preset has `scope`: `system`, `guild` or `player`. Results made with a player preset are labelled so and are not used in the loot council.

## Exports

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /snapshots/{id}/export?format=native` | Owner | The canonical JSON |
| `GET /snapshots/{id}/export?format=wowsims&profileId=` | Owner | Input for WoWSims |
| `GET /snapshots/{id}/export?format=mythicsim&profileId=` | Owner | Input for MythicSim |
| `GET /characters/{id}/results-string` | Owner | Text to paste into the addon |

```json
{"format":"wowsims","formatVersion":"example","content":{"...":"..."},"warnings":[{"code":"unknown_enchant","slot":"head"}]}
```

Warnings name every field that the target format cannot hold. If a needed field is missing, the answer is `422 export_not_possible` with the reason.

## Game data and admin

| Method and path | Caller | Purpose |
| --- | --- | --- |
| `GET /game-data/versions/current` | Public | Current game data and engine versions |
| `GET /game-data/items?query=&slot=&setId=` | User | Item search, by name |
| `GET /game-data/items/{itemId}` | User | Item, set, thresholds and sources |
| `GET /game-data/instances` | User | Instances and their NPCs |
| `GET /game-data/spec-support` | Public | Specs per engine: `supported`, `unsupported` or `unknown` |
| `GET /game-data/bis-lists?classFile=&spec=` | User | Published lists with guide, version and date |
| `GET /admin/game-data/versions` | Admin | All versions |
| `POST /admin/game-data/versions/{id}/activate` | Admin | Makes a version current. `204` |
| `GET /admin/engine-versions` | Admin | All engine builds |
| `POST /admin/engine-versions/{id}/activate` | Admin | Makes a build current. `204` |
| `GET /admin/queue` | Admin | Queue length, age of the oldest job, failures by code |
| `POST /admin/simulation-jobs/{id}/retry` | Admin | Queues a failed job again as a new job. `202` |
| `GET /admin/claims` | Admin | Open ownership claims |
| `POST /admin/claims/{id}/resolve` | Admin | Body `{"decision":"upheld"}` or `"rejected"`. `upheld` deletes the character. `204` |

Game data is imported by a command on the server, not by upload. WoWSims is linked into the worker, so its engine version and game data must come from the same git revision. Activation returns `409 revision_mismatch` if they do not. Activating a version starts no simulations by itself.
