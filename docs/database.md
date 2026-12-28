# Database guide

The schema is in `migrations/0001_init.up.sql`. It needs PostgreSQL 15 or newer. The SQL has been checked by reading only. It has not been run yet.

## Conventions

- Run each migration file in one transaction. The files contain no `BEGIN` or `COMMIT`. The up file inserts its own row in `schema_migrations`, so the runner must not insert it a second time.
- Rows owned by a user or guild have uuid keys. Reference data and append-only logs have bigint identity keys. Game objects keep their game ids, scoped by `game_data_version_id`.
- All times are `timestamptz`.
- Status lists are enum types. Adding a value needs a migration.
- Hashes are 32-byte SHA-256 values in `bytea`.

## Entities by area

| Area | Tables | Notes |
| --- | --- | --- |
| Accounts | `users`, `auth_identities`, `user_sessions`, `companion_devices`, `companion_pairings`, `idempotency_keys` | OAuth subject ids only. Tokens are stored as hashes. |
| Guilds | `guilds`, `guild_memberships`, `guild_member_roles`, `guild_invites` | A membership is a RaidIQ account in a guild workspace. It is not the in-game roster. |
| Game data | `game_data_versions`, `items`, `item_sets`, `set_bonus_thresholds`, `random_suffixes`, `enchantments`, `raid_instances`, `bosses`, `loot_table_entries` | One full copy per WoWSims git revision. |
| Published BiS | `bis_sources`, `bis_lists`, `bis_list_entries` | A new guide version is a new list. |
| Characters | `characters`, `character_verifications`, `character_claims`, `character_snapshots`, `snapshot_submissions`, `character_profiles`, `equipment_loadouts`, `loadout_items`, `inventory_items` | A snapshot has one loadout per profile. |
| Sharing | `sharing_grants`, view `guild_visible_characters` | See `permissions.md`. |
| Rosters | `guild_roster_imports`, `guild_roster_entries`, `raid_rosters`, `raid_roster_members` | Imported in-game roster, and planned raid groups. |
| Presets | `encounter_presets`, `encounter_preset_versions` | `scope` is system, guild or player. |
| Simulation | `simulation_engines`, `engine_versions`, `engine_spec_support`, `simulation_batches`, `simulation_batch_runs`, `simulation_jobs`, `simulation_results`, `simulation_comparisons`, view `simulation_comparison_details` | See below. |
| Recommendations | `item_recommendations`, `item_recommendation_engines`, `optimized_equipment_configs`, `optimized_equipment_config_items`, `optimized_equipment_config_results`, `personal_bis_configs`, `gear_progression_plans`, `gear_progression_steps` | Personal BiS and progression steps point at optimized sets. |
| Loot | `loot_policies`, `loot_decisions`, `loot_decision_candidates`, `loot_acquisitions` | Decisions are made by officers. |
| Operations | `audit_log`, `schema_migrations` | |

## Notes on the game data

These come from reading the current `db.json`.

- One enchant effect id can have several rows for different slots. `effect_id` alone is not a key.
- NPCs carry no boss flag. `bosses` holds every NPC that drops loot in an instance zone.
- Many drops have no NPC. They have a zone and a label such as "Trash", or no zone at all for a world drop.
- There are no drop chances.
- Set bonus thresholds are not in `db.json`. The importer reads them from the engine's registered sets. A registered set can also require a profession.
- A loadout can hold an item that the database does not know. For that reason `loadout_items.item_id` has no foreign key. The API reports such items.

## Character identity

A character is region + realm + GUID. The export schema makes GUID and region optional, so two cases need care:

- **No GUID.** The row is provisional. It is unique by owner, region, realm and name. When the same owner later uploads that character with a GUID, the server fills in the GUID on the same row.
- **No region.** The companion or the upload form supplies it. If nobody does, it is stored as `unknown`.

## Snapshots and hashes

`content_hash` is the SHA-256 of the canonical JSON (sorted keys, no spaces) without `snapshotAt`. Without that exception, every export would look new.

When an upload arrives:

1. If the hash is new for the character, insert the snapshot, loadouts and inventory.
2. Always insert a `snapshot_submissions` row.
3. If the upload's `snapshotAt` is later than `characters.current_taken_at`, point the character at this snapshot.

A player who swaps gear and swaps back therefore returns to an existing snapshot. The submissions keep the true order.

`jsonb` keeps unknown fields, but not key order or spacing. Compare hashes, not text.

| Loadout hash | Covers |
| --- | --- |
| `equipment_hash` | Items by slot, enchants, suffixes, gems, modifiers. Not `uniqueId` or names. |
| `talents_hash` | Talent string |
| `build_hash` | Race, class, spec, level, professions |

## Simulation records

There are two levels:

- `simulation_results` is **one engine run of one full equipment set**. It is unique on `cache_key`.
- `simulation_comparisons` is **a baseline result against a candidate result**. It records both DPS values. PostgreSQL computes the absolute and percent difference.

This lets fifty candidates share one baseline run. Foreign keys force both sides to have the same engine version, game data version and `config_hash`. `config_hash` covers every cache key input except equipment. The view `simulation_comparison_details` returns the full record in one row.

`difference_se` is the standard error of the difference. Its method is `independent` when it is combined from two separate standard errors, and `paired` when it comes from per-iteration values with shared seeds.

A run that an engine declines is also a result:

| MythicSim exit code | `outcome` | Cached |
| --- | --- | --- |
| 3 | `refused` | Yes |
| 4 | `rejected` | Yes |
| 5 | `not_prepared` | Yes, except refusal code `prepare_fault`, which is a failed job |

Crashes and timeouts are job failures. They never create a result.

## Queue

`simulation_batches` is a user's request. `simulation_batch_runs` lists the runs it needs. `simulation_jobs` is the work. Two batches that need the same run share one job.

Claim one job:

```sql
UPDATE simulation_jobs SET
    status = 'running', attempts = attempts + 1, started_at = now(),
    locked_by = $1, locked_until = now() + $2::interval
WHERE id = (
    SELECT id FROM simulation_jobs
    WHERE status = 'queued' AND run_after <= now()
    ORDER BY priority DESC, run_after, created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;
```

- A worker extends `locked_until` while it runs.
- When it saves, it checks `id`, `locked_by`, `attempts` and `status = 'running'`. A worker that lost its lock then changes nothing.
- A sweeper finds running jobs with an expired lock. It returns them to `queued`, or sets `failed` when `attempts = max_attempts`. Both changes clear the lock columns.
- `dedupe_key` is `sim:<cache key hex>` or `finalize:<batch id>`. It is unique among open jobs. Enqueue with `ON CONFLICT DO NOTHING`, then read the open job.
- Before running a job, the worker looks up the cache key again. It cancels a job that no batch run refers to.
- When a run ends, the worker locks the batch row and counts open runs. The last one enqueues the `finalize_batch` job.
- Inserting a result uses `ON CONFLICT (cache_key) DO NOTHING`. The first result stays.

## Cache key and invalidation

The key is the SHA-256 of a canonical JSON object with a format version and these inputs:

- equipment with enchants and suffixes, talents, race, class, spec, level, professions
- encounter, rotation, consumables, buffs, debuffs (contents, not preset ids)
- engine id, engine version, game data version
- iterations tier, seed policy

It has no character id or name. The adapter must also remove the character name from the engine request.

Nothing is invalidated by deleting. When the current engine or game data version changes, new keys differ, old rows stop matching and new runs add rows. If a fault is found in the adapter, raise the format version in the key. That retires every old key at once.

## History

- Triggers reject updates to snapshots, loadouts, preset versions, results, comparisons, recommendations, loot decisions, their candidates and the audit log. A few columns are exempt, so that foreign keys can set them to null and labels can be scrubbed.
- `loot_policies` rows are fixed too, apart from `is_active`.
- A corrected loot decision is a new row with `supersedes_id`.
- Old personal BiS targets and plans stay with `is_current = false`.
- Triggers do not block `DELETE`, because privacy deletion needs it. The application's database role should have `DELETE` only where the deletion flows below use it.

## Freshness

`character_freshness(character_id, preset_version_id)` returns the status of the active profile. The first match wins:

1. `never_submitted`: no snapshot.
2. `spec_unsupported`: every enabled engine is known not to support the spec. Unknown support does not count.
3. `sim_running`, then `sim_queued`: an open batch for the current state.
4. `up_to_date` or `sim_failed`: the latest batch for the current state.
5. `equipment_changed`, then `talents_changed`: compared with the last good batch for this profile.
6. `submitted_never_simulated`.

"Current state" means all three loadout hashes match. If only race, level or professions changed, the result is `submitted_never_simulated`, because no status in the list describes that case.

The function does not check sharing or rosters. Guild queries add two rules:

- No visible character, but the name is on a roster: `never_submitted`. In a guild view this means "nothing shared with this guild". The API also returns `sharing: "none"`, and must not reveal that private data exists.
- No visible character and no roster import: `roster_unavailable`.

Neither may be shown as "not participating".

## Deletion

| Action | What happens |
| --- | --- |
| Delete a profile | The profile's loadouts, batches, recommendations and plans go. The snapshots stay, and their raw JSON still contains the profile. To remove it fully, delete the snapshots or the character. The next export brings the profile back. |
| Delete a character | Snapshots, loadouts, inventory, batches, recommendations, plans, grants and private acquisitions go. In guild loot history the link is removed and the label becomes "Deleted character". |
| Delete an account | Sessions, devices, identities, memberships, roles, player presets and all characters go, as above. In the audit log and "created by" columns the user becomes null. |
| Revoke sharing | `revoked_at` is set. The character leaves `guild_visible_characters` at once. Ranked lists already saved with a loot decision stay, with verdicts and DPS figures. |
| Member leaves or is removed | The membership gets an end date. The server deletes its role rows and revokes the member's grants in the same transaction. The view hides the characters even if that step fails. |
| Delete a guild | Memberships, roles, grants, rosters, presets, policies and decisions go. Players keep their characters and results. |

What stays after deletion:

- Simulation results have no link to a person. They contain gear, talents and settings only.
- Roster names stay, because officers supplied them. Entries lose the link to the character. Old `guild_roster_imports` need a retention period.
- `reason` in loot decisions is free text and can contain a name. An officer must correct that by hand.
- Backups keep deleted rows until they expire.

A deleted guild leader leaves the guild without one. The API asks the leader to transfer the role first. If the account is deleted anyway, a platform admin assigns a new leader.
