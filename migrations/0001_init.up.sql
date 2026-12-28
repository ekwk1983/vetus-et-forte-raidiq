-- RaidIQ schema, version 1. Requires PostgreSQL 15 or newer
-- (column lists in ON DELETE SET NULL).
--
-- Run the whole file in one transaction. The file has no BEGIN/COMMIT of its own,
-- so the migration runner (or `psql -1`) must supply it.
--
-- Key rule: rows owned by a user or a guild use uuid keys, because their ids appear
-- in the API. Reference data and append-only logs use bigint identity keys. Game
-- objects keep their game ids, scoped by game_data_version_id.

CREATE TABLE IF NOT EXISTS schema_migrations (
    version     bigint PRIMARY KEY,
    name        text NOT NULL,
    applied_at  timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE schema_migrations IS 'Applied migrations. Each up file inserts its own row; the down file removes it.';

-- ---------------------------------------------------------------------------
-- Types
-- ---------------------------------------------------------------------------

CREATE TYPE guild_role AS ENUM ('guild_leader', 'officer', 'raid_leader', 'loot_council', 'guild_member');
CREATE TYPE membership_status AS ENUM ('active', 'left', 'removed');
CREATE TYPE verification_method AS ENUM ('companion_bound', 'roster_matched', 'officer_confirmed');
CREATE TYPE claim_status AS ENUM ('open', 'rejected', 'withdrawn');
CREATE TYPE snapshot_source AS ENUM ('addon', 'manual', 'reconstructed');
CREATE TYPE submission_channel AS ENUM ('companion', 'web_paste', 'api');

-- Same spelling as the slot keys in raidiq-character.v1.
CREATE TYPE equip_slot AS ENUM (
    'head', 'neck', 'shoulder', 'back', 'chest', 'wrist', 'hands', 'waist', 'legs', 'feet',
    'finger1', 'finger2', 'trinket1', 'trinket2', 'mainHand', 'offHand', 'ranged'
);
CREATE TYPE inventory_location AS ENUM ('bags', 'bank');

CREATE TYPE item_source_type AS ENUM ('drop', 'crafted', 'quest', 'sold_by', 'rep', 'pvp', 'trainer');
CREATE TYPE preset_scope AS ENUM ('system', 'guild', 'player');

CREATE TYPE batch_kind AS ENUM (
    'baseline', 'item_upgrades', 'loot_council', 'optimize', 'progression', 'resimulation'
);
CREATE TYPE batch_status AS ENUM ('queued', 'running', 'completed', 'partial', 'failed', 'cancelled');
CREATE TYPE run_role AS ENUM ('baseline', 'candidate');
CREATE TYPE job_kind AS ENUM ('simulate', 'finalize_batch');
CREATE TYPE job_status AS ENUM ('queued', 'running', 'succeeded', 'failed', 'cancelled');
CREATE TYPE sim_outcome AS ENUM ('completed', 'refused', 'rejected', 'not_prepared');

CREATE TYPE comparison_verdict AS ENUM (
    'confirmed_upgrade', 'confirmed_downgrade', 'negligible', 'conflicting',
    'insufficient_confidence', 'unsupported_mechanic', 'single_engine', 'not_simulated'
);
CREATE TYPE item_classification AS ENUM (
    'personal_bis', 'published_bis_candidate', 'near_bis', 'temporary_upgrade',
    'future_set_progression', 'current_downgrade', 'already_owned', 'not_evaluated'
);
CREATE TYPE freshness_status AS ENUM (
    'never_submitted', 'submitted_never_simulated', 'up_to_date', 'equipment_changed',
    'talents_changed', 'sim_queued', 'sim_running', 'sim_failed', 'spec_unsupported',
    'roster_unavailable'
);

CREATE TYPE optimized_config_kind AS ENUM ('best_owned', 'personal_bis', 'progression_step');
CREATE TYPE acquisition_source AS ENUM ('addon_detected', 'inferred_from_snapshot', 'officer_entered');
CREATE TYPE loot_outcome AS ENUM ('awarded', 'disenchanted', 'banked', 'not_awarded', 'voided');
CREATE TYPE roster_source AS ENUM ('manual', 'addon_import');
CREATE TYPE roster_attendance AS ENUM ('confirmed', 'standby', 'unknown');

-- ---------------------------------------------------------------------------
-- Users, sessions, companion devices
-- ---------------------------------------------------------------------------

CREATE TABLE users (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name       text NOT NULL CHECK (length(display_name) BETWEEN 1 AND 100),
    email              text,
    is_platform_admin  boolean NOT NULL DEFAULT false,
    created_at         timestamptz NOT NULL DEFAULT now(),
    last_seen_at       timestamptz
);
COMMENT ON TABLE users IS 'RaidIQ accounts. Deleting a row deletes the account and everything it owns.';

CREATE TABLE auth_identities (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider    text NOT NULL,
    subject     text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, subject)
);
CREATE INDEX auth_identities_user_idx ON auth_identities (user_id);
COMMENT ON TABLE auth_identities IS 'OAuth provider and subject id for a user. Game passwords and provider tokens are never stored.';

CREATE TABLE user_sessions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash  bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL,
    revoked_at  timestamptz
);
CREATE INDEX user_sessions_user_idx ON user_sessions (user_id);
CREATE INDEX user_sessions_expiry_idx ON user_sessions (expires_at);
COMMENT ON TABLE user_sessions IS 'Web sessions. Only the SHA-256 of the session token is stored.';

CREATE TABLE companion_devices (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    token_hash    bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    app_version   text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz,
    revoked_at    timestamptz
);
CREATE INDEX companion_devices_user_idx ON companion_devices (user_id);
COMMENT ON TABLE companion_devices IS 'Paired companion installs. Only the SHA-256 of the device token is stored.';

CREATE TABLE companion_pairings (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_code_hash    bytea NOT NULL CHECK (octet_length(user_code_hash) = 32),
    poll_secret_hash  bytea NOT NULL CHECK (octet_length(poll_secret_hash) = 32),
    device_name       text NOT NULL,
    approved_by       uuid REFERENCES users (id) ON DELETE CASCADE,
    approved_at       timestamptz,
    device_id         uuid REFERENCES companion_devices (id) ON DELETE CASCADE,
    created_at        timestamptz NOT NULL DEFAULT now(),
    expires_at        timestamptz NOT NULL,
    CHECK ((approved_by IS NULL) = (approved_at IS NULL)),
    CHECK (device_id IS NULL OR approved_by IS NOT NULL)
);
CREATE UNIQUE INDEX companion_pairings_pending_code_idx ON companion_pairings (user_code_hash)
    WHERE device_id IS NULL;
CREATE INDEX companion_pairings_expiry_idx ON companion_pairings (expires_at);
COMMENT ON TABLE companion_pairings IS 'Short-lived pairing attempts. A row with device_id set has issued its token. Expired rows are purged.';

CREATE TABLE idempotency_keys (
    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key              text NOT NULL CHECK (length(key) BETWEEN 1 AND 200),
    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response_status  smallint,
    response_body    jsonb,
    created_at       timestamptz NOT NULL DEFAULT now(),
    expires_at       timestamptz NOT NULL,
    PRIMARY KEY (user_id, key)
);
CREATE INDEX idempotency_keys_expiry_idx ON idempotency_keys (expires_at);
COMMENT ON TABLE idempotency_keys IS 'Stored responses for repeated POST requests. response_status is null while the first request is still running.';

-- ---------------------------------------------------------------------------
-- Guilds, members, roles
-- ---------------------------------------------------------------------------

CREATE TABLE guilds (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name         text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    realm        text NOT NULL,
    region       text NOT NULL CHECK (region IN ('us', 'eu', 'kr', 'tw', 'cn', 'unknown')),
    faction      text CHECK (faction IN ('Alliance', 'Horde', 'Neutral')),
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    verified_at  timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX guilds_verified_identity_idx ON guilds (region, lower(realm), lower(name))
    WHERE verified_at IS NOT NULL;
CREATE INDEX guilds_created_by_idx ON guilds (created_by);
COMMENT ON TABLE guilds IS 'Guild workspaces. Anyone can create one under any name, so only a verified workspace reserves its name.';

CREATE TABLE guild_memberships (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id   uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status     membership_status NOT NULL DEFAULT 'active',
    joined_at  timestamptz NOT NULL DEFAULT now(),
    ended_at   timestamptz,
    UNIQUE (id, guild_id),
    CHECK ((status = 'active') = (ended_at IS NULL))
);
CREATE UNIQUE INDEX guild_memberships_active_idx ON guild_memberships (guild_id, user_id)
    WHERE status = 'active';
CREATE INDEX guild_memberships_user_idx ON guild_memberships (user_id);
COMMENT ON TABLE guild_memberships IS 'RaidIQ users in a guild workspace, past and present. This is not the in-game guild roster.';

CREATE TABLE guild_member_roles (
    membership_id  uuid NOT NULL,
    guild_id       uuid NOT NULL,
    role           guild_role NOT NULL,
    granted_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    granted_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (membership_id, role),
    FOREIGN KEY (membership_id, guild_id) REFERENCES guild_memberships (id, guild_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX guild_member_roles_one_leader_idx ON guild_member_roles (guild_id)
    WHERE role = 'guild_leader';
CREATE INDEX guild_member_roles_granted_by_idx ON guild_member_roles (granted_by);
COMMENT ON TABLE guild_member_roles IS 'Roles held by a membership. A member can hold several. A guild has at most one leader. Rows are deleted when the membership ends.';

CREATE TABLE guild_invites (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id    uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    code_hash   bytea NOT NULL UNIQUE CHECK (octet_length(code_hash) = 32),
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    max_uses    integer NOT NULL DEFAULT 1 CHECK (max_uses > 0),
    use_count   integer NOT NULL DEFAULT 0 CHECK (use_count BETWEEN 0 AND max_uses),
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL,
    revoked_at  timestamptz
);
CREATE INDEX guild_invites_guild_idx ON guild_invites (guild_id);
CREATE INDEX guild_invites_created_by_idx ON guild_invites (created_by);
COMMENT ON TABLE guild_invites IS 'Invite codes for joining a guild workspace. An invite only ever gives the guild_member role.';

-- ---------------------------------------------------------------------------
-- Game data (one full copy per game data version)
-- ---------------------------------------------------------------------------

CREATE TABLE game_data_versions (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source          text NOT NULL,
    git_revision    text NOT NULL,
    content_sha256  bytea NOT NULL CHECK (octet_length(content_sha256) = 32),
    is_current      boolean NOT NULL DEFAULT false,
    imported_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (source, git_revision)
);
CREATE UNIQUE INDEX game_data_versions_current_idx ON game_data_versions (source) WHERE is_current;
COMMENT ON TABLE game_data_versions IS 'Imported WoWSims db.json files, identified by the engine git revision they came from.';

CREATE TABLE item_sets (
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id) ON DELETE CASCADE,
    set_id                integer NOT NULL,
    name                  text NOT NULL,
    required_profession   text,
    PRIMARY KEY (game_data_version_id, set_id)
);
COMMENT ON TABLE item_sets IS 'Item sets named by items in db.json. required_profession comes from the engine registration, when it has one.';

CREATE TABLE set_bonus_thresholds (
    game_data_version_id  bigint NOT NULL,
    set_id                integer NOT NULL,
    pieces                smallint NOT NULL CHECK (pieces > 0),
    description           text,
    PRIMARY KEY (game_data_version_id, set_id, pieces),
    FOREIGN KEY (game_data_version_id, set_id)
        REFERENCES item_sets (game_data_version_id, set_id) ON DELETE CASCADE
);
COMMENT ON TABLE set_bonus_thresholds IS 'Piece counts at which the WoWSims engine registers a bonus. Any count is allowed. A set with no rows has no bonus in the engine, which does not prove it has none in game.';

CREATE TABLE items (
    game_data_version_id   bigint NOT NULL REFERENCES game_data_versions (id) ON DELETE CASCADE,
    item_id                integer NOT NULL,
    name                   text NOT NULL,
    icon                   text,
    quality                smallint,
    item_type              smallint,
    armor_type             smallint,
    weapon_type            smallint,
    hand_type              smallint,
    ranged_weapon_type     smallint,
    item_level             integer,
    required_level         integer,
    phase                  integer,
    set_id                 integer,
    is_unique              boolean NOT NULL DEFAULT false,
    limit_category         integer,
    limit_quantity         integer,
    class_allowlist        integer[] NOT NULL DEFAULT '{}',
    faction_restriction    smallint,
    random_suffix_options  integer[] NOT NULL DEFAULT '{}',
    raw                    jsonb NOT NULL,
    PRIMARY KEY (game_data_version_id, item_id),
    FOREIGN KEY (game_data_version_id, set_id) REFERENCES item_sets (game_data_version_id, set_id)
);
CREATE INDEX items_set_idx ON items (game_data_version_id, set_id) WHERE set_id IS NOT NULL;
CREATE INDEX items_name_idx ON items (game_data_version_id, lower(name) text_pattern_ops);
COMMENT ON TABLE items IS 'Items from db.json. Numeric type columns hold the engine protobuf enum values. raw keeps the full source object.';

CREATE TABLE random_suffixes (
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id) ON DELETE CASCADE,
    suffix_id             integer NOT NULL,
    name                  text NOT NULL,
    raw                   jsonb NOT NULL,
    PRIMARY KEY (game_data_version_id, suffix_id)
);
COMMENT ON TABLE random_suffixes IS 'Random suffixes from db.json.';

CREATE TABLE enchantments (
    id                    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id) ON DELETE CASCADE,
    effect_id             integer NOT NULL,
    item_id               integer NOT NULL DEFAULT 0,
    spell_id              integer NOT NULL DEFAULT 0,
    item_type             smallint NOT NULL,
    enchant_type          smallint NOT NULL DEFAULT 0,
    extra_item_types      smallint[] NOT NULL DEFAULT '{}',
    name                  text NOT NULL,
    raw                   jsonb NOT NULL,
    UNIQUE (game_data_version_id, effect_id, item_id, spell_id, item_type, enchant_type)
);
COMMENT ON TABLE enchantments IS 'Permanent enchants from db.json. One effect_id can have several rows for different slots, so effect_id alone is not a key. item_id and spell_id are 0 when absent.';

CREATE TABLE raid_instances (
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id) ON DELETE CASCADE,
    zone_id               integer NOT NULL,
    name                  text NOT NULL,
    instance_type         smallint NOT NULL,
    raw                   jsonb NOT NULL,
    PRIMARY KEY (game_data_version_id, zone_id)
);
COMMENT ON TABLE raid_instances IS 'Zones with an instance type in db.json. instance_type holds the engine enum: 1 dungeon, 2 raid, 3 battleground, 4 arena.';

CREATE TABLE bosses (
    game_data_version_id  bigint NOT NULL,
    npc_id                integer NOT NULL,
    zone_id               integer NOT NULL,
    name                  text NOT NULL,
    PRIMARY KEY (game_data_version_id, npc_id),
    FOREIGN KEY (game_data_version_id, zone_id)
        REFERENCES raid_instances (game_data_version_id, zone_id) ON DELETE CASCADE
);
CREATE INDEX bosses_zone_idx ON bosses (game_data_version_id, zone_id);
COMMENT ON TABLE bosses IS 'NPCs that drop loot in an instance zone. db.json has no boss flag, so a row can be a non-boss NPC.';

CREATE TABLE loot_table_entries (
    id                    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_data_version_id  bigint NOT NULL,
    item_id               integer NOT NULL,
    source_type           item_source_type NOT NULL,
    zone_id               integer,
    npc_id                integer,
    difficulty            smallint,
    other_name            text,
    category              text,
    raw                   jsonb NOT NULL,
    FOREIGN KEY (game_data_version_id, item_id)
        REFERENCES items (game_data_version_id, item_id) ON DELETE CASCADE
);
CREATE INDEX loot_table_entries_item_idx ON loot_table_entries (game_data_version_id, item_id);
CREATE INDEX loot_table_entries_zone_idx ON loot_table_entries (game_data_version_id, zone_id, npc_id);
COMMENT ON TABLE loot_table_entries IS 'Where an item comes from, one row per source in db.json. zone_id and npc_id have no foreign key because sources also name open-world zones and vendors. Drop chances are not in the source data.';

-- ---------------------------------------------------------------------------
-- Published BiS lists
-- ---------------------------------------------------------------------------

CREATE TABLE bis_sources (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text NOT NULL UNIQUE,
    url         text,
    created_at  timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE bis_sources IS 'External publishers of Best-in-Slot guides.';

CREATE TABLE bis_lists (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source_id       bigint NOT NULL REFERENCES bis_sources (id) ON DELETE CASCADE,
    class_file      text NOT NULL,
    spec            text NOT NULL,
    label           text NOT NULL,
    guide_version   text NOT NULL,
    guide_url       text,
    published_on    date,
    retrieved_at    timestamptz NOT NULL,
    is_current      boolean NOT NULL DEFAULT false,
    UNIQUE (source_id, class_file, spec, label, guide_version)
);
CREATE UNIQUE INDEX bis_lists_current_idx ON bis_lists (source_id, class_file, spec, label) WHERE is_current;
COMMENT ON TABLE bis_lists IS 'One version of one guide for one spec. A changed guide is a new row, so old classifications stay explainable. published_on is null when the guide shows no date.';

CREATE TABLE bis_list_entries (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    list_id            bigint NOT NULL REFERENCES bis_lists (id) ON DELETE CASCADE,
    slot               equip_slot NOT NULL,
    rank               smallint NOT NULL DEFAULT 1 CHECK (rank > 0),
    item_id            integer NOT NULL,
    enchant_effect_id  integer,
    note               text,
    UNIQUE (list_id, slot, rank, item_id)
);
CREATE INDEX bis_list_entries_item_idx ON bis_list_entries (item_id);
COMMENT ON TABLE bis_list_entries IS 'Items a guide lists per slot; rank 1 is its first choice. item_id has no foreign key because a guide is not tied to a game data version.';

-- ---------------------------------------------------------------------------
-- Characters and snapshots
-- ---------------------------------------------------------------------------

CREATE TABLE characters (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    guid                 text,
    region               text NOT NULL DEFAULT 'unknown'
                         CHECK (region IN ('us', 'eu', 'kr', 'tw', 'cn', 'unknown')),
    realm                text NOT NULL,
    name                 text NOT NULL,
    faction              text CHECK (faction IN ('Alliance', 'Horde', 'Neutral')),
    class_file           text NOT NULL CHECK (class_file = upper(class_file)),
    race_name            text NOT NULL,
    level                integer NOT NULL CHECK (level >= 1),
    current_snapshot_id  uuid,
    current_taken_at     timestamptz,
    created_at           timestamptz NOT NULL DEFAULT now(),
    CHECK (current_snapshot_id IS NULL OR current_taken_at IS NOT NULL)
);
CREATE UNIQUE INDEX characters_identity_idx ON characters (region, lower(realm), guid)
    WHERE guid IS NOT NULL;
CREATE UNIQUE INDEX characters_provisional_idx ON characters (owner_user_id, region, lower(realm), lower(name))
    WHERE guid IS NULL;
CREATE INDEX characters_owner_idx ON characters (owner_user_id);
CREATE INDEX characters_name_idx ON characters (lower(realm), lower(name));
COMMENT ON TABLE characters IS 'Characters, identified by region, realm and GUID. A row without a GUID is provisional: it came from a manual or reconstructed import and is unique only within its owner.';

CREATE TABLE character_verifications (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id  uuid NOT NULL REFERENCES characters (id) ON DELETE CASCADE,
    method        verification_method NOT NULL,
    guild_id      uuid REFERENCES guilds (id) ON DELETE CASCADE,
    verified_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    verified_at   timestamptz NOT NULL DEFAULT now(),
    revoked_at    timestamptz,
    CHECK ((method = 'companion_bound') = (guild_id IS NULL))
);
CREATE UNIQUE INDEX character_verifications_guild_idx
    ON character_verifications (character_id, guild_id, method)
    WHERE revoked_at IS NULL AND guild_id IS NOT NULL;
CREATE UNIQUE INDEX character_verifications_global_idx
    ON character_verifications (character_id, method)
    WHERE revoked_at IS NULL AND guild_id IS NULL;
CREATE INDEX character_verifications_guild_fk_idx ON character_verifications (guild_id);
CREATE INDEX character_verifications_verified_by_idx ON character_verifications (verified_by);
COMMENT ON TABLE character_verifications IS 'Evidence that the owner plays the character. Roster matches and officer confirmations count only in the guild that made them. None of these is proof.';

CREATE TABLE character_claims (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id  uuid NOT NULL REFERENCES characters (id) ON DELETE CASCADE,
    claimant_id   uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status        claim_status NOT NULL DEFAULT 'open',
    note          text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    resolved_at   timestamptz,
    CHECK ((status = 'open') = (resolved_at IS NULL))
);
CREATE UNIQUE INDEX character_claims_open_idx ON character_claims (character_id, claimant_id)
    WHERE status = 'open';
CREATE INDEX character_claims_claimant_idx ON character_claims (claimant_id);
COMMENT ON TABLE character_claims IS 'Ownership disputes. Upholding a claim deletes the character row and its data, so the claim row goes too; audit_log keeps the outcome.';

CREATE TABLE character_snapshots (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id    uuid NOT NULL REFERENCES characters (id) ON DELETE CASCADE,
    content_hash    bytea NOT NULL CHECK (octet_length(content_hash) = 32),
    schema_version  integer NOT NULL,
    source          snapshot_source NOT NULL,
    taken_at        timestamptz NOT NULL,
    addon_version   text NOT NULL,
    client_version  text,
    client_build    text,
    raw             jsonb NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (character_id, content_hash),
    UNIQUE (id, character_id)
);
COMMENT ON TABLE character_snapshots IS 'Immutable canonical exports. content_hash leaves out snapshotAt, so the same character state is stored once; taken_at is the first time that state was seen. Later sightings are in snapshot_submissions.';

ALTER TABLE characters
    ADD CONSTRAINT characters_current_snapshot_fk
    FOREIGN KEY (current_snapshot_id, id) REFERENCES character_snapshots (id, character_id)
    ON DELETE SET NULL (current_snapshot_id);
CREATE INDEX characters_current_snapshot_idx ON characters (current_snapshot_id);

CREATE TABLE snapshot_submissions (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    snapshot_id   uuid NOT NULL REFERENCES character_snapshots (id) ON DELETE CASCADE,
    channel       submission_channel NOT NULL,
    device_id     uuid REFERENCES companion_devices (id) ON DELETE SET NULL,
    taken_at      timestamptz NOT NULL,
    submitted_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (device_id IS NULL OR channel = 'companion')
);
CREATE INDEX snapshot_submissions_snapshot_idx ON snapshot_submissions (snapshot_id, taken_at DESC);
CREATE INDEX snapshot_submissions_device_idx ON snapshot_submissions (device_id);
COMMENT ON TABLE snapshot_submissions IS 'Every accepted upload, including repeats of a known state. This gives the true order of gear changes when a player swaps back.';

CREATE TABLE character_profiles (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id       uuid NOT NULL REFERENCES characters (id) ON DELETE CASCADE,
    client_profile_id  text NOT NULL,
    label              text,
    spec               text NOT NULL CHECK (spec = lower(spec)),
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (character_id, client_profile_id),
    UNIQUE (id, character_id)
);
COMMENT ON TABLE character_profiles IS 'A specialization or saved equipment profile of a character, keyed by the profile id in the export. Holds the latest label and spec.';

CREATE TABLE equipment_loadouts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id    uuid NOT NULL,
    snapshot_id     uuid NOT NULL,
    profile_id      uuid NOT NULL,
    is_active       boolean NOT NULL,
    spec            text NOT NULL CHECK (spec = lower(spec)),
    talents         text NOT NULL CHECK (talents ~ '^[0-9]*-[0-9]*-[0-9]*$'),
    equipment_hash  bytea NOT NULL CHECK (octet_length(equipment_hash) = 32),
    talents_hash    bytea NOT NULL CHECK (octet_length(talents_hash) = 32),
    build_hash      bytea NOT NULL CHECK (octet_length(build_hash) = 32),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (snapshot_id, profile_id),
    UNIQUE (id, character_id),
    FOREIGN KEY (snapshot_id, character_id)
        REFERENCES character_snapshots (id, character_id) ON DELETE CASCADE,
    FOREIGN KEY (profile_id, character_id)
        REFERENCES character_profiles (id, character_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX equipment_loadouts_active_idx ON equipment_loadouts (snapshot_id) WHERE is_active;
CREATE INDEX equipment_loadouts_profile_idx ON equipment_loadouts (profile_id, created_at DESC);
CREATE INDEX equipment_loadouts_character_idx ON equipment_loadouts (character_id);
COMMENT ON TABLE equipment_loadouts IS 'Worn gear and talents of one profile in one snapshot. build_hash covers race, class, spec, level and professions.';

CREATE TABLE loadout_items (
    loadout_id         uuid NOT NULL REFERENCES equipment_loadouts (id) ON DELETE CASCADE,
    slot               equip_slot NOT NULL,
    item_id            integer NOT NULL CHECK (item_id > 0),
    enchant_effect_id  integer,
    suffix_id          integer,
    unique_id          bigint,
    gems               integer[] NOT NULL DEFAULT '{}',
    modifiers          integer[] NOT NULL DEFAULT '{}',
    item_string        text,
    PRIMARY KEY (loadout_id, slot)
);
CREATE INDEX loadout_items_item_idx ON loadout_items (item_id);
COMMENT ON TABLE loadout_items IS 'Items in a loadout. A missing slot is empty. item_id has no foreign key: a player can wear an item that the item database does not know.';

CREATE TABLE inventory_items (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    snapshot_id        uuid NOT NULL REFERENCES character_snapshots (id) ON DELETE CASCADE,
    location           inventory_location NOT NULL,
    bag                integer,
    bag_slot           integer,
    item_id            integer NOT NULL CHECK (item_id > 0),
    item_count         integer NOT NULL DEFAULT 1 CHECK (item_count > 0),
    enchant_effect_id  integer,
    suffix_id          integer,
    unique_id          bigint,
    modifiers          integer[] NOT NULL DEFAULT '{}',
    item_string        text
);
CREATE INDEX inventory_items_snapshot_idx ON inventory_items (snapshot_id, location);
CREATE INDEX inventory_items_item_idx ON inventory_items (item_id);
COMMENT ON TABLE inventory_items IS 'Bag and bank contents of a snapshot. Whether the bank was ever scanned is in the snapshot raw JSON (bankScannedAt).';

-- ---------------------------------------------------------------------------
-- Sharing
-- ---------------------------------------------------------------------------

CREATE TABLE sharing_grants (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id     uuid NOT NULL REFERENCES characters (id) ON DELETE CASCADE,
    guild_id         uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    granted_by       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    share_inventory  boolean NOT NULL DEFAULT false,
    granted_at       timestamptz NOT NULL DEFAULT now(),
    revoked_at       timestamptz
);
CREATE UNIQUE INDEX sharing_grants_active_idx ON sharing_grants (guild_id, character_id)
    WHERE revoked_at IS NULL;
CREATE INDEX sharing_grants_character_idx ON sharing_grants (character_id);
CREATE INDEX sharing_grants_granted_by_idx ON sharing_grants (granted_by);
COMMENT ON TABLE sharing_grants IS 'Opt-in consent to show one character to one guild. A grant covers worn gear, talents and results; bags and bank need share_inventory. Changing the options makes a new row.';

CREATE VIEW guild_visible_characters AS
SELECT g.guild_id,
       g.character_id,
       g.id AS grant_id,
       g.share_inventory,
       m.id AS membership_id,
       m.user_id
FROM sharing_grants g
JOIN characters c ON c.id = g.character_id AND c.owner_user_id = g.granted_by
JOIN guild_memberships m ON m.guild_id = g.guild_id AND m.user_id = c.owner_user_id AND m.status = 'active'
WHERE g.revoked_at IS NULL;
COMMENT ON VIEW guild_visible_characters IS 'The only characters a guild-scoped query may read: active grant, given by the current owner, who is an active member.';

-- ---------------------------------------------------------------------------
-- Rosters
-- ---------------------------------------------------------------------------

CREATE TABLE guild_roster_imports (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id     uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    imported_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    source       roster_source NOT NULL,
    taken_at     timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX guild_roster_imports_guild_idx ON guild_roster_imports (guild_id, taken_at DESC);
CREATE INDEX guild_roster_imports_imported_by_idx ON guild_roster_imports (imported_by);
COMMENT ON TABLE guild_roster_imports IS 'Copies of the in-game guild roster. No row means the roster is unknown, not that the guild is empty.';

CREATE TABLE guild_roster_entries (
    import_id       uuid NOT NULL REFERENCES guild_roster_imports (id) ON DELETE CASCADE,
    character_name  text NOT NULL,
    realm           text NOT NULL,
    guid            text,
    class_file      text,
    level           integer,
    rank_name       text,
    rank_index      integer,
    PRIMARY KEY (import_id, realm, character_name)
);
CREATE INDEX guild_roster_entries_guid_idx ON guild_roster_entries (guid) WHERE guid IS NOT NULL;
COMMENT ON TABLE guild_roster_entries IS 'Characters listed in one roster copy. They may belong to people who do not use RaidIQ, so only name, class, level and rank are kept.';

CREATE TABLE raid_rosters (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id      uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    zone_id       integer,
    scheduled_at  timestamptz,
    source        roster_source NOT NULL DEFAULT 'manual',
    created_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    archived_at   timestamptz,
    UNIQUE (id, guild_id)
);
CREATE INDEX raid_rosters_guild_idx ON raid_rosters (guild_id, scheduled_at DESC);
CREATE INDEX raid_rosters_created_by_idx ON raid_rosters (created_by);
COMMENT ON TABLE raid_rosters IS 'Raid groups planned by a guild. zone_id is the raid zone id, without a foreign key because rosters outlive game data versions.';

CREATE TABLE raid_roster_members (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    roster_id       uuid NOT NULL REFERENCES raid_rosters (id) ON DELETE CASCADE,
    character_id    uuid REFERENCES characters (id) ON DELETE SET NULL,
    character_name  text NOT NULL,
    realm           text NOT NULL,
    class_file      text,
    spec            text,
    raid_role       text CHECK (raid_role IN ('dps', 'tank', 'healer')),
    attendance      roster_attendance NOT NULL DEFAULT 'unknown'
);
CREATE UNIQUE INDEX raid_roster_members_name_idx
    ON raid_roster_members (roster_id, lower(realm), lower(character_name));
CREATE INDEX raid_roster_members_character_idx ON raid_roster_members (character_id);
COMMENT ON TABLE raid_roster_members IS 'Characters in a raid roster. character_id is null when the name is not linked to a RaidIQ character. A link alone does not allow reading the character: a sharing grant is still needed.';

-- ---------------------------------------------------------------------------
-- Encounter presets
-- ---------------------------------------------------------------------------

CREATE TABLE encounter_presets (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    scope           preset_scope NOT NULL,
    guild_id        uuid REFERENCES guilds (id) ON DELETE CASCADE,
    owner_user_id   uuid REFERENCES users (id) ON DELETE CASCADE,
    base_preset_id  uuid REFERENCES encounter_presets (id) ON DELETE SET NULL,
    name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    class_file      text,
    spec            text,
    is_standard     boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now(),
    archived_at     timestamptz,
    CHECK (
        (scope = 'system' AND guild_id IS NULL AND owner_user_id IS NULL)
        OR (scope = 'guild' AND guild_id IS NOT NULL AND owner_user_id IS NULL)
        OR (scope = 'player' AND guild_id IS NULL AND owner_user_id IS NOT NULL)
    ),
    CHECK (scope = 'guild' OR NOT is_standard),
    CHECK (spec IS NULL OR class_file IS NOT NULL)
);
CREATE UNIQUE INDEX encounter_presets_guild_standard_idx
    ON encounter_presets (guild_id, COALESCE(class_file, ''), COALESCE(spec, ''))
    WHERE is_standard AND archived_at IS NULL;
CREATE INDEX encounter_presets_guild_idx ON encounter_presets (guild_id);
CREATE INDEX encounter_presets_owner_idx ON encounter_presets (owner_user_id);
CREATE INDEX encounter_presets_base_idx ON encounter_presets (base_preset_id);
COMMENT ON TABLE encounter_presets IS 'Named simulation settings. scope says who set them: system, guild (is_standard marks the one used for loot council) or player. A player preset can point at the guild preset it overrides and never replaces it.';

CREATE TABLE encounter_preset_versions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    preset_id     uuid NOT NULL REFERENCES encounter_presets (id) ON DELETE CASCADE,
    version       integer NOT NULL CHECK (version > 0),
    content_hash  bytea NOT NULL CHECK (octet_length(content_hash) = 32),
    encounter     jsonb NOT NULL,
    rotation      jsonb,
    consumables   jsonb NOT NULL DEFAULT '{}',
    buffs         jsonb NOT NULL DEFAULT '{}',
    debuffs       jsonb NOT NULL DEFAULT '{}',
    created_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (preset_id, version)
);
CREATE INDEX encounter_preset_versions_created_by_idx ON encounter_preset_versions (created_by);
COMMENT ON TABLE encounter_preset_versions IS 'Immutable contents of a preset. Editing a preset adds a version. rotation is null when the engine default for the spec is used.';

-- ---------------------------------------------------------------------------
-- Simulation engines, queue and results
-- ---------------------------------------------------------------------------

CREATE TABLE simulation_engines (
    id              text PRIMARY KEY,
    name            text NOT NULL,
    repository_url  text NOT NULL,
    enabled         boolean NOT NULL DEFAULT true
);
COMMENT ON TABLE simulation_engines IS 'Simulation engines. They share ancestry, so agreement between them is corroboration and not independent proof.';

INSERT INTO simulation_engines (id, name, repository_url) VALUES
    ('wowsims', 'WoWSims Forever', 'https://github.com/wowsims/forever'),
    ('mythicsim', 'MythicSim Forever engine', 'https://github.com/sage3648/mythicsim-forever-engine');

CREATE TABLE engine_versions (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    engine_id      text NOT NULL REFERENCES simulation_engines (id),
    git_revision   text NOT NULL,
    label          text,
    is_current     boolean NOT NULL DEFAULT false,
    registered_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (engine_id, git_revision),
    UNIQUE (id, engine_id)
);
CREATE UNIQUE INDEX engine_versions_current_idx ON engine_versions (engine_id) WHERE is_current;
COMMENT ON TABLE engine_versions IS 'Builds of an engine. New jobs use the current one. Old rows stay because results refer to them.';

CREATE TABLE engine_spec_support (
    engine_version_id  bigint NOT NULL REFERENCES engine_versions (id) ON DELETE CASCADE,
    class_file         text NOT NULL,
    spec               text NOT NULL,
    supported          boolean NOT NULL,
    note               text,
    PRIMARY KEY (engine_version_id, class_file, spec)
);
COMMENT ON TABLE engine_spec_support IS 'Whether an engine build supports a spec. No row means not known, which is not the same as unsupported.';

CREATE TABLE simulation_results (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cache_key             bytea NOT NULL UNIQUE CHECK (octet_length(cache_key) = 32),
    config_hash           bytea NOT NULL CHECK (octet_length(config_hash) = 32),
    engine_version_id     bigint NOT NULL REFERENCES engine_versions (id),
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id),
    equipment             jsonb NOT NULL,
    config                jsonb NOT NULL,
    iterations_tier       text NOT NULL,
    iterations            integer NOT NULL CHECK (iterations > 0),
    seed_policy           text NOT NULL,
    seed                  bigint,
    outcome               sim_outcome NOT NULL,
    dps                   double precision CHECK (dps >= 0 AND dps < 'Infinity'),
    dps_stdev             double precision CHECK (dps_stdev >= 0),
    dps_se                double precision CHECK (dps_se >= 0),
    refusal_code          text,
    refusal_reason        text,
    unsupported_effects   jsonb NOT NULL DEFAULT '[]',
    limitations           jsonb NOT NULL DEFAULT '[]',
    wall_ms               integer CHECK (wall_ms >= 0),
    created_at            timestamptz NOT NULL DEFAULT now(),
    CHECK ((outcome = 'completed') = (dps IS NOT NULL)),
    CHECK (outcome = 'completed' OR refusal_reason IS NOT NULL),
    UNIQUE (id, engine_version_id, game_data_version_id, config_hash)
);
CREATE INDEX simulation_results_engine_idx ON simulation_results (engine_version_id, created_at DESC);
CREATE INDEX simulation_results_game_data_idx ON simulation_results (game_data_version_id);
COMMENT ON TABLE simulation_results IS 'One engine run of one full equipment set. Never updated. Holds no character name or id, so equal inputs share a row. config_hash covers every cache key input except equipment. Refusals are stored too, with the reason the engine gave.';

CREATE TABLE simulation_comparisons (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    baseline_result_id    uuid NOT NULL,
    candidate_result_id   uuid NOT NULL,
    engine_version_id     bigint NOT NULL,
    game_data_version_id  bigint NOT NULL,
    config_hash           bytea NOT NULL,
    baseline_dps          double precision NOT NULL CHECK (baseline_dps >= 0),
    candidate_dps         double precision NOT NULL CHECK (candidate_dps >= 0),
    dps_difference        double precision GENERATED ALWAYS AS (candidate_dps - baseline_dps) STORED,
    percent_difference    double precision GENERATED ALWAYS AS (
        CASE WHEN baseline_dps > 0 THEN (candidate_dps - baseline_dps) / baseline_dps * 100 END
    ) STORED,
    difference_se         double precision CHECK (difference_se >= 0),
    difference_se_method  text CHECK (difference_se_method IN ('paired', 'independent')),
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (baseline_result_id, candidate_result_id),
    CHECK (baseline_result_id <> candidate_result_id),
    CHECK ((difference_se IS NULL) = (difference_se_method IS NULL)),
    FOREIGN KEY (baseline_result_id, engine_version_id, game_data_version_id, config_hash)
        REFERENCES simulation_results (id, engine_version_id, game_data_version_id, config_hash),
    FOREIGN KEY (candidate_result_id, engine_version_id, game_data_version_id, config_hash)
        REFERENCES simulation_results (id, engine_version_id, game_data_version_id, config_hash)
);
CREATE INDEX simulation_comparisons_candidate_idx ON simulation_comparisons (candidate_result_id);
COMMENT ON TABLE simulation_comparisons IS 'Baseline against candidate on one engine. The foreign keys force both runs to share engine version, game data and every setting except equipment. Never updated.';

CREATE VIEW simulation_comparison_details AS
SELECT x.id,
       ev.engine_id,
       ev.git_revision AS engine_revision,
       gd.git_revision AS game_data_revision,
       x.baseline_dps,
       x.candidate_dps,
       x.dps_difference,
       x.percent_difference,
       x.difference_se,
       x.difference_se_method,
       b.iterations AS baseline_iterations,
       r.iterations AS candidate_iterations,
       b.dps_se AS baseline_se,
       r.dps_se AS candidate_se,
       r.config,
       b.equipment AS baseline_equipment,
       r.equipment AS candidate_equipment,
       b.unsupported_effects AS baseline_unsupported_effects,
       r.unsupported_effects AS candidate_unsupported_effects,
       b.limitations AS baseline_limitations,
       r.limitations AS candidate_limitations,
       x.created_at
FROM simulation_comparisons x
JOIN simulation_results b ON b.id = x.baseline_result_id
JOIN simulation_results r ON r.id = x.candidate_result_id
JOIN engine_versions ev ON ev.id = x.engine_version_id
JOIN game_data_versions gd ON gd.id = x.game_data_version_id;
COMMENT ON VIEW simulation_comparison_details IS 'The full record of a comparison in one row, as the API returns it.';

CREATE TABLE simulation_batches (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind                  batch_kind NOT NULL,
    status                batch_status NOT NULL DEFAULT 'queued',
    character_id          uuid NOT NULL,
    loadout_id            uuid NOT NULL,
    requested_by          uuid REFERENCES users (id) ON DELETE SET NULL,
    guild_id              uuid REFERENCES guilds (id) ON DELETE SET NULL,
    preset_version_id     uuid REFERENCES encounter_preset_versions (id) ON DELETE SET NULL,
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id),
    iterations_tier       text NOT NULL,
    error_message         text,
    created_at            timestamptz NOT NULL DEFAULT now(),
    finished_at           timestamptz,
    CHECK ((status IN ('queued', 'running')) = (finished_at IS NULL)),
    FOREIGN KEY (loadout_id, character_id)
        REFERENCES equipment_loadouts (id, character_id) ON DELETE CASCADE
);
CREATE INDEX simulation_batches_character_idx ON simulation_batches (character_id, created_at DESC);
CREATE INDEX simulation_batches_loadout_idx ON simulation_batches (loadout_id, created_at DESC);
CREATE INDEX simulation_batches_guild_idx ON simulation_batches (guild_id, created_at DESC);
CREATE INDEX simulation_batches_requested_by_idx ON simulation_batches (requested_by);
CREATE INDEX simulation_batches_preset_idx ON simulation_batches (preset_version_id);
CREATE INDEX simulation_batches_open_idx ON simulation_batches (created_at) WHERE status IN ('queued', 'running');
COMMENT ON TABLE simulation_batches IS 'One request to simulate a character: a baseline plus any candidates, on every enabled engine. partial means some runs were refused or failed but a baseline completed. guild_id is set when a guild asked for it.';

CREATE TABLE simulation_jobs (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind                  job_kind NOT NULL DEFAULT 'simulate',
    status                job_status NOT NULL DEFAULT 'queued',
    parent_batch_id       uuid REFERENCES simulation_batches (id) ON DELETE SET NULL,
    finalize_batch_id     uuid REFERENCES simulation_batches (id) ON DELETE CASCADE,
    engine_version_id     bigint REFERENCES engine_versions (id),
    game_data_version_id  bigint REFERENCES game_data_versions (id),
    cache_key             bytea CHECK (octet_length(cache_key) = 32),
    request               jsonb,
    dedupe_key            text NOT NULL,
    priority              smallint NOT NULL DEFAULT 0,
    attempts              smallint NOT NULL DEFAULT 0,
    max_attempts          smallint NOT NULL DEFAULT 3 CHECK (max_attempts > 0),
    run_after             timestamptz NOT NULL DEFAULT now(),
    locked_by             text,
    locked_until          timestamptz,
    result_id             uuid REFERENCES simulation_results (id),
    error_code            text,
    error_message         text,
    created_at            timestamptz NOT NULL DEFAULT now(),
    started_at            timestamptz,
    finished_at           timestamptz,
    CHECK (attempts BETWEEN 0 AND max_attempts),
    CHECK ((status = 'running') = (locked_by IS NOT NULL)),
    CHECK ((locked_by IS NULL) = (locked_until IS NULL)),
    CHECK ((status IN ('queued', 'running')) = (finished_at IS NULL)),
    CHECK (
        (kind = 'simulate' AND finalize_batch_id IS NULL
            AND num_nulls(engine_version_id, game_data_version_id, cache_key, request) = 0)
        OR (kind = 'finalize_batch' AND finalize_batch_id IS NOT NULL
            AND num_nonnulls(engine_version_id, game_data_version_id, cache_key, request, result_id) = 0)
    ),
    CHECK (kind <> 'simulate' OR (status = 'succeeded') = (result_id IS NOT NULL))
);
CREATE UNIQUE INDEX simulation_jobs_dedupe_idx ON simulation_jobs (dedupe_key)
    WHERE status IN ('queued', 'running');
CREATE INDEX simulation_jobs_claim_idx ON simulation_jobs (priority DESC, run_after, created_at)
    WHERE status = 'queued';
CREATE INDEX simulation_jobs_expired_idx ON simulation_jobs (locked_until) WHERE status = 'running';
CREATE INDEX simulation_jobs_parent_idx ON simulation_jobs (parent_batch_id);
CREATE INDEX simulation_jobs_finalize_idx ON simulation_jobs (finalize_batch_id);
CREATE INDEX simulation_jobs_result_idx ON simulation_jobs (result_id);
CREATE INDEX simulation_jobs_finished_idx ON simulation_jobs (finished_at) WHERE finished_at IS NOT NULL;
COMMENT ON TABLE simulation_jobs IS 'Work queue, claimed with FOR UPDATE SKIP LOCKED. A simulate job is one engine run; a finalize_batch job computes verdicts when a batch has all its runs. An engine refusal is a succeeded job whose result says refused. request must not contain a character name.';

CREATE TABLE simulation_batch_runs (
    batch_id   uuid NOT NULL REFERENCES simulation_batches (id) ON DELETE CASCADE,
    run_no     integer NOT NULL CHECK (run_no >= 0),
    role       run_role NOT NULL,
    engine_id  text NOT NULL REFERENCES simulation_engines (id),
    changes    jsonb NOT NULL DEFAULT '[]',
    cache_key  bytea NOT NULL CHECK (octet_length(cache_key) = 32),
    job_id     uuid REFERENCES simulation_jobs (id) ON DELETE SET NULL,
    result_id  uuid REFERENCES simulation_results (id),
    PRIMARY KEY (batch_id, run_no)
);
CREATE UNIQUE INDEX simulation_batch_runs_baseline_idx ON simulation_batch_runs (batch_id, engine_id)
    WHERE role = 'baseline';
CREATE INDEX simulation_batch_runs_job_idx ON simulation_batch_runs (job_id);
CREATE INDEX simulation_batch_runs_result_idx ON simulation_batch_runs (result_id);
COMMENT ON TABLE simulation_batch_runs IS 'Runs a batch needs. Several batches can wait for one job, and a cache hit has a result and no job. changes lists the slots that differ from the baseline.';

-- ---------------------------------------------------------------------------
-- Recommendations
-- ---------------------------------------------------------------------------

CREATE TABLE item_recommendations (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id              uuid REFERENCES simulation_batches (id) ON DELETE SET NULL,
    character_id          uuid NOT NULL,
    loadout_id            uuid NOT NULL,
    preset_version_id     uuid REFERENCES encounter_preset_versions (id) ON DELETE SET NULL,
    game_data_version_id  bigint NOT NULL,
    item_id               integer NOT NULL,
    suffix_id             integer NOT NULL DEFAULT 0,
    enchant_effect_id     integer NOT NULL DEFAULT 0,
    slot                  equip_slot NOT NULL,
    replaced_slots        equip_slot[] NOT NULL,
    verdict               comparison_verdict NOT NULL,
    classifications       item_classification[] NOT NULL,
    set_changes           jsonb NOT NULL DEFAULT '[]',
    explanation           jsonb NOT NULL DEFAULT '{}',
    bis_list_entry_id     bigint REFERENCES bis_list_entries (id) ON DELETE SET NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (batch_id, item_id, suffix_id, enchant_effect_id, slot),
    CHECK (cardinality(classifications) > 0),
    CHECK (NOT ('not_evaluated' = ANY (classifications)) OR cardinality(classifications) = 1),
    FOREIGN KEY (loadout_id, character_id)
        REFERENCES equipment_loadouts (id, character_id) ON DELETE CASCADE,
    FOREIGN KEY (game_data_version_id, item_id) REFERENCES items (game_data_version_id, item_id)
);
CREATE INDEX item_recommendations_council_idx
    ON item_recommendations (item_id, character_id, created_at DESC);
CREATE INDEX item_recommendations_character_idx
    ON item_recommendations (character_id, created_at DESC);
CREATE INDEX item_recommendations_loadout_idx ON item_recommendations (loadout_id);
CREATE INDEX item_recommendations_preset_idx ON item_recommendations (preset_version_id);
CREATE INDEX item_recommendations_items_idx ON item_recommendations (game_data_version_id, item_id);
CREATE INDEX item_recommendations_bis_idx ON item_recommendations (bis_list_entry_id);
COMMENT ON TABLE item_recommendations IS 'Verdict and classifications for one item in one slot, for one loadout and preset. New simulations add rows. set_changes lists set bonuses gained and lost.';

CREATE TABLE item_recommendation_engines (
    recommendation_id  uuid NOT NULL REFERENCES item_recommendations (id) ON DELETE CASCADE,
    engine_id          text NOT NULL REFERENCES simulation_engines (id),
    comparison_id      uuid REFERENCES simulation_comparisons (id),
    refused_result_id  uuid REFERENCES simulation_results (id),
    error_message      text,
    PRIMARY KEY (recommendation_id, engine_id),
    CHECK (num_nonnulls(comparison_id, refused_result_id, error_message) = 1)
);
CREATE INDEX item_recommendation_engines_comparison_idx ON item_recommendation_engines (comparison_id);
CREATE INDEX item_recommendation_engines_refused_idx ON item_recommendation_engines (refused_result_id);
COMMENT ON TABLE item_recommendation_engines IS 'What each engine said for a recommendation: a comparison, a refusal, or an error. No row means the engine was not asked.';

CREATE TABLE optimized_equipment_configs (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind                  optimized_config_kind NOT NULL,
    character_id          uuid NOT NULL,
    source_loadout_id     uuid NOT NULL,
    preset_version_id     uuid REFERENCES encounter_preset_versions (id) ON DELETE SET NULL,
    game_data_version_id  bigint NOT NULL REFERENCES game_data_versions (id),
    item_pool             jsonb NOT NULL,
    search_method         text NOT NULL,
    configs_simulated     integer NOT NULL CHECK (configs_simulated >= 0),
    is_exhaustive         boolean NOT NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, character_id),
    FOREIGN KEY (source_loadout_id, character_id)
        REFERENCES equipment_loadouts (id, character_id) ON DELETE CASCADE
);
CREATE INDEX optimized_equipment_configs_character_idx
    ON optimized_equipment_configs (character_id, kind, created_at DESC);
CREATE INDEX optimized_equipment_configs_loadout_idx ON optimized_equipment_configs (source_loadout_id);
CREATE INDEX optimized_equipment_configs_preset_idx ON optimized_equipment_configs (preset_version_id);
COMMENT ON TABLE optimized_equipment_configs IS 'Full equipment sets found by the optimizer. item_pool records which items were allowed. When is_exhaustive is false the set is the best one found, not proven best.';

CREATE TABLE optimized_equipment_config_items (
    config_id          uuid NOT NULL REFERENCES optimized_equipment_configs (id) ON DELETE CASCADE,
    slot               equip_slot NOT NULL,
    item_id            integer NOT NULL,
    enchant_effect_id  integer,
    suffix_id          integer,
    is_owned           boolean NOT NULL,
    PRIMARY KEY (config_id, slot)
);
COMMENT ON TABLE optimized_equipment_config_items IS 'Items of an optimized set.';

CREATE TABLE optimized_equipment_config_results (
    config_id  uuid NOT NULL REFERENCES optimized_equipment_configs (id) ON DELETE CASCADE,
    engine_id  text NOT NULL REFERENCES simulation_engines (id),
    result_id  uuid NOT NULL REFERENCES simulation_results (id),
    PRIMARY KEY (config_id, engine_id)
);
CREATE INDEX optimized_equipment_config_results_result_idx ON optimized_equipment_config_results (result_id);
COMMENT ON TABLE optimized_equipment_config_results IS 'Each engine result for an optimized set.';

CREATE TABLE personal_bis_configs (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id  uuid NOT NULL,
    profile_id    uuid NOT NULL,
    config_id     uuid NOT NULL,
    label         text NOT NULL,
    is_current    boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (profile_id, character_id)
        REFERENCES character_profiles (id, character_id) ON DELETE CASCADE,
    FOREIGN KEY (config_id, character_id)
        REFERENCES optimized_equipment_configs (id, character_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX personal_bis_configs_current_idx ON personal_bis_configs (profile_id, label)
    WHERE is_current;
CREATE INDEX personal_bis_configs_config_idx ON personal_bis_configs (config_id);
COMMENT ON TABLE personal_bis_configs IS 'The personal BiS target of a profile. label separates targets with different item pools. Replaced targets stay with is_current false.';

CREATE TABLE gear_progression_plans (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id      uuid NOT NULL,
    profile_id        uuid NOT NULL,
    start_loadout_id  uuid NOT NULL,
    target_config_id  uuid NOT NULL,
    is_current        boolean NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (profile_id, character_id)
        REFERENCES character_profiles (id, character_id) ON DELETE CASCADE,
    FOREIGN KEY (start_loadout_id, character_id)
        REFERENCES equipment_loadouts (id, character_id) ON DELETE CASCADE,
    FOREIGN KEY (target_config_id, character_id)
        REFERENCES optimized_equipment_configs (id, character_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX gear_progression_plans_current_idx ON gear_progression_plans (profile_id)
    WHERE is_current;
CREATE INDEX gear_progression_plans_loadout_idx ON gear_progression_plans (start_loadout_id);
CREATE INDEX gear_progression_plans_target_idx ON gear_progression_plans (target_config_id);
COMMENT ON TABLE gear_progression_plans IS 'A path from the worn gear to a target set.';

CREATE TABLE gear_progression_steps (
    plan_id            uuid NOT NULL REFERENCES gear_progression_plans (id) ON DELETE CASCADE,
    step_no            integer NOT NULL CHECK (step_no > 0),
    config_id          uuid NOT NULL REFERENCES optimized_equipment_configs (id) ON DELETE CASCADE,
    acquired_item_ids  integer[] NOT NULL CHECK (cardinality(acquired_item_ids) > 0),
    explanation        jsonb NOT NULL DEFAULT '{}',
    PRIMARY KEY (plan_id, step_no)
);
CREATE INDEX gear_progression_steps_config_idx ON gear_progression_steps (config_id);
COMMENT ON TABLE gear_progression_steps IS 'Steps of a plan: the items gained and the full set to wear after them. A step can lose DPS on the way to a set bonus.';

-- ---------------------------------------------------------------------------
-- Loot
-- ---------------------------------------------------------------------------

CREATE TABLE loot_policies (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id    uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    version     integer NOT NULL CHECK (version > 0),
    rules       jsonb NOT NULL,
    is_active   boolean NOT NULL DEFAULT false,
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (guild_id, name, version),
    UNIQUE (id, guild_id)
);
CREATE UNIQUE INDEX loot_policies_active_idx ON loot_policies (guild_id) WHERE is_active;
CREATE INDEX loot_policies_created_by_idx ON loot_policies (created_by);
COMMENT ON TABLE loot_policies IS 'Guild rules for ordering candidates. An edit adds a version. A policy orders a list; it never awards an item.';

CREATE TABLE loot_decisions (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guild_id              uuid NOT NULL REFERENCES guilds (id) ON DELETE CASCADE,
    roster_id             uuid,
    policy_id             uuid,
    supersedes_id         uuid UNIQUE,
    item_id               integer NOT NULL,
    suffix_id             integer NOT NULL DEFAULT 0,
    item_name             text NOT NULL,
    zone_id               integer,
    npc_id                integer,
    outcome               loot_outcome NOT NULL,
    awarded_character_id  uuid REFERENCES characters (id) ON DELETE SET NULL,
    awarded_label         text,
    reason                text,
    decided_by            uuid REFERENCES users (id) ON DELETE SET NULL,
    decided_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, guild_id),
    CHECK ((outcome = 'awarded') = (awarded_label IS NOT NULL)),
    CHECK (awarded_character_id IS NULL OR outcome = 'awarded'),
    CHECK (outcome <> 'voided' OR supersedes_id IS NOT NULL),
    FOREIGN KEY (roster_id, guild_id)
        REFERENCES raid_rosters (id, guild_id) ON DELETE SET NULL (roster_id),
    FOREIGN KEY (policy_id, guild_id) REFERENCES loot_policies (id, guild_id),
    FOREIGN KEY (supersedes_id, guild_id) REFERENCES loot_decisions (id, guild_id)
);
CREATE INDEX loot_decisions_guild_idx ON loot_decisions (guild_id, decided_at DESC);
CREATE INDEX loot_decisions_item_idx ON loot_decisions (guild_id, item_id, decided_at DESC);
CREATE INDEX loot_decisions_awarded_idx ON loot_decisions (awarded_character_id);
CREATE INDEX loot_decisions_roster_idx ON loot_decisions (roster_id);
CREATE INDEX loot_decisions_policy_idx ON loot_decisions (policy_id);
CREATE INDEX loot_decisions_decided_by_idx ON loot_decisions (decided_by);
COMMENT ON TABLE loot_decisions IS 'Decisions made by officers. Never edited: a correction is a new row that supersedes the old one, and voided withdraws it.';

CREATE TABLE loot_decision_candidates (
    decision_id        uuid NOT NULL REFERENCES loot_decisions (id) ON DELETE CASCADE,
    list_position      integer NOT NULL CHECK (list_position > 0),
    character_id       uuid REFERENCES characters (id) ON DELETE SET NULL,
    character_label    text NOT NULL,
    recommendation_id  uuid REFERENCES item_recommendations (id) ON DELETE SET NULL,
    verdict            comparison_verdict NOT NULL,
    classifications    item_classification[] NOT NULL,
    freshness          freshness_status NOT NULL,
    engine_figures     jsonb NOT NULL DEFAULT '{}',
    PRIMARY KEY (decision_id, list_position)
);
CREATE INDEX loot_decision_candidates_character_idx ON loot_decision_candidates (character_id);
CREATE INDEX loot_decision_candidates_recommendation_idx ON loot_decision_candidates (recommendation_id);
COMMENT ON TABLE loot_decision_candidates IS 'The ranked list as officers saw it when they decided. engine_figures copies the numbers and must not contain names or gear.';

CREATE TABLE loot_acquisitions (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id     uuid REFERENCES characters (id) ON DELETE SET NULL,
    character_label  text NOT NULL,
    guild_id         uuid REFERENCES guilds (id) ON DELETE SET NULL,
    decision_id      uuid REFERENCES loot_decisions (id) ON DELETE SET NULL,
    item_id          integer NOT NULL,
    suffix_id        integer NOT NULL DEFAULT 0,
    source           acquisition_source NOT NULL,
    acquired_at      timestamptz NOT NULL,
    recorded_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX loot_acquisitions_character_idx ON loot_acquisitions (character_id, acquired_at DESC);
CREATE INDEX loot_acquisitions_guild_idx ON loot_acquisitions (guild_id, acquired_at DESC);
CREATE INDEX loot_acquisitions_decision_idx ON loot_acquisitions (decision_id);
CREATE INDEX loot_acquisitions_recorded_by_idx ON loot_acquisitions (recorded_by);
COMMENT ON TABLE loot_acquisitions IS 'Items a character received. guild_id is set only for loot the guild may see. For inferred_from_snapshot, acquired_at is when the item was first seen, not when it dropped.';

-- ---------------------------------------------------------------------------
-- Audit log
-- ---------------------------------------------------------------------------

CREATE TABLE audit_log (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at    timestamptz NOT NULL DEFAULT now(),
    actor_user_id  uuid REFERENCES users (id) ON DELETE SET NULL,
    actor_kind     text NOT NULL CHECK (actor_kind IN ('user', 'companion', 'worker', 'system')),
    guild_id       uuid REFERENCES guilds (id) ON DELETE SET NULL,
    action         text NOT NULL,
    target_type    text NOT NULL,
    target_id      text,
    details        jsonb NOT NULL DEFAULT '{}',
    request_id     text
);
CREATE INDEX audit_log_guild_idx ON audit_log (guild_id, occurred_at DESC);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_user_id, occurred_at DESC);
CREATE INDEX audit_log_target_idx ON audit_log (target_type, target_id);
COMMENT ON TABLE audit_log IS 'Append-only record of security and loot actions. details holds ids and changed fields, never character names, gear or tokens.';

-- ---------------------------------------------------------------------------
-- Immutable rows
-- ---------------------------------------------------------------------------

-- Trigger arguments are the columns that may still change. They are the columns that
-- foreign keys set to null, plus labels scrubbed when a character is deleted.
-- The trigger runs AFTER UPDATE because generated columns are not computed before that.
CREATE FUNCTION raidiq_forbid_update() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    allowed text[] := COALESCE(TG_ARGV::text[], ARRAY[]::text[]);
BEGIN
    IF (to_jsonb(OLD) - allowed) IS DISTINCT FROM (to_jsonb(NEW) - allowed) THEN
        RAISE EXCEPTION 'rows of % cannot be changed', TG_TABLE_NAME
            USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NULL;
END;
$$;

CREATE TRIGGER character_snapshots_immutable AFTER UPDATE ON character_snapshots
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update();
CREATE TRIGGER equipment_loadouts_immutable AFTER UPDATE ON equipment_loadouts
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update();
CREATE TRIGGER loadout_items_immutable AFTER UPDATE ON loadout_items
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update();
CREATE TRIGGER encounter_preset_versions_immutable AFTER UPDATE ON encounter_preset_versions
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('created_by');
CREATE TRIGGER simulation_results_immutable AFTER UPDATE ON simulation_results
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update();
CREATE TRIGGER simulation_comparisons_immutable AFTER UPDATE ON simulation_comparisons
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update();
CREATE TRIGGER item_recommendations_immutable AFTER UPDATE ON item_recommendations
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('batch_id', 'preset_version_id', 'bis_list_entry_id');
CREATE TRIGGER loot_policies_immutable AFTER UPDATE ON loot_policies
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('created_by', 'is_active');
CREATE TRIGGER loot_decisions_immutable AFTER UPDATE ON loot_decisions
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('roster_id', 'awarded_character_id', 'awarded_label', 'decided_by');
CREATE TRIGGER loot_decision_candidates_immutable AFTER UPDATE ON loot_decision_candidates
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('character_id', 'character_label', 'recommendation_id');
CREATE TRIGGER audit_log_immutable AFTER UPDATE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION raidiq_forbid_update('actor_user_id', 'guild_id');

-- ---------------------------------------------------------------------------
-- Character deletion: keep guild loot history, remove the identity
-- ---------------------------------------------------------------------------

CREATE FUNCTION raidiq_anonymise_character() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM loot_acquisitions WHERE character_id = OLD.id AND guild_id IS NULL;
    UPDATE loot_acquisitions SET character_id = NULL, character_label = 'Deleted character'
        WHERE character_id = OLD.id;
    UPDATE loot_decision_candidates SET character_id = NULL, character_label = 'Deleted character'
        WHERE character_id = OLD.id;
    UPDATE loot_decisions SET awarded_character_id = NULL, awarded_label = 'Deleted character'
        WHERE awarded_character_id = OLD.id;
    RETURN OLD;
END;
$$;

CREATE TRIGGER characters_anonymise BEFORE DELETE ON characters
    FOR EACH ROW EXECUTE FUNCTION raidiq_anonymise_character();

-- ---------------------------------------------------------------------------
-- Freshness
-- ---------------------------------------------------------------------------

-- Status of the active profile. With a preset version, only batches for that preset
-- count. The function knows nothing about sharing or rosters: the caller must first
-- check guild_visible_characters, and decides never_submitted (for an unshared
-- character) and roster_unavailable itself.
CREATE FUNCTION character_freshness(p_character_id uuid, p_preset_version_id uuid DEFAULT NULL)
RETURNS freshness_status
LANGUAGE sql STABLE AS $$
    WITH cur AS (
        SELECT l.profile_id, l.equipment_hash, l.talents_hash, l.build_hash, l.spec, c.class_file
        FROM characters c
        JOIN equipment_loadouts l ON l.snapshot_id = c.current_snapshot_id AND l.is_active
        WHERE c.id = p_character_id
    ),
    engines AS (
        SELECT COALESCE(s.supported, true) AS may_work
        FROM cur
        CROSS JOIN engine_versions v
        JOIN simulation_engines e ON e.id = v.engine_id AND e.enabled
        LEFT JOIN engine_spec_support s
            ON s.engine_version_id = v.id AND s.class_file = cur.class_file AND s.spec = cur.spec
        WHERE v.is_current
    ),
    batches AS (
        SELECT b.status,
               b.created_at,
               l.profile_id = cur.profile_id AS same_profile,
               l.equipment_hash = cur.equipment_hash AS same_equipment,
               l.talents_hash = cur.talents_hash AS same_talents,
               l.build_hash = cur.build_hash AS same_build
        FROM cur
        JOIN simulation_batches b ON b.character_id = p_character_id AND b.status <> 'cancelled'
        JOIN equipment_loadouts l ON l.id = b.loadout_id
        WHERE p_preset_version_id IS NULL OR b.preset_version_id = p_preset_version_id
    ),
    same_state AS (
        SELECT status, created_at FROM batches WHERE same_equipment AND same_talents AND same_build
    ),
    last_good AS (
        SELECT same_equipment, same_talents
        FROM batches
        WHERE same_profile AND status IN ('completed', 'partial')
        ORDER BY created_at DESC
        LIMIT 1
    )
    SELECT (CASE
        WHEN NOT EXISTS (SELECT 1 FROM cur) THEN 'never_submitted'
        WHEN EXISTS (SELECT 1 FROM engines)
             AND NOT EXISTS (SELECT 1 FROM engines WHERE may_work) THEN 'spec_unsupported'
        WHEN EXISTS (SELECT 1 FROM same_state WHERE status = 'running') THEN 'sim_running'
        WHEN EXISTS (SELECT 1 FROM same_state WHERE status = 'queued') THEN 'sim_queued'
        WHEN (SELECT status FROM same_state ORDER BY created_at DESC LIMIT 1)
             IN ('completed', 'partial') THEN 'up_to_date'
        WHEN EXISTS (SELECT 1 FROM same_state) THEN 'sim_failed'
        WHEN EXISTS (SELECT 1 FROM last_good WHERE NOT same_equipment) THEN 'equipment_changed'
        WHEN EXISTS (SELECT 1 FROM last_good WHERE NOT same_talents) THEN 'talents_changed'
        ELSE 'submitted_never_simulated'
    END)::freshness_status;
$$;
COMMENT ON FUNCTION character_freshness(uuid, uuid) IS 'Freshness of a character from its current snapshot and its simulation batches.';

INSERT INTO schema_migrations (version, name) VALUES (1, 'init') ON CONFLICT (version) DO NOTHING;
