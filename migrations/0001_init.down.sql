-- Reverts 0001_init.up.sql. This deletes all RaidIQ data. Run it in one transaction.
-- schema_migrations stays, without the row for version 1, because the runner uses it.

DROP VIEW IF EXISTS simulation_comparison_details;
DROP VIEW IF EXISTS guild_visible_characters;
DROP FUNCTION IF EXISTS character_freshness(uuid, uuid);

-- One statement, so the circular reference between characters and
-- character_snapshots needs no CASCADE.
DROP TABLE IF EXISTS
    audit_log,
    loot_acquisitions,
    loot_decision_candidates,
    loot_decisions,
    loot_policies,
    gear_progression_steps,
    gear_progression_plans,
    personal_bis_configs,
    optimized_equipment_config_results,
    optimized_equipment_config_items,
    optimized_equipment_configs,
    item_recommendation_engines,
    item_recommendations,
    simulation_batch_runs,
    simulation_jobs,
    simulation_batches,
    simulation_comparisons,
    simulation_results,
    engine_spec_support,
    engine_versions,
    simulation_engines,
    encounter_preset_versions,
    encounter_presets,
    raid_roster_members,
    raid_rosters,
    guild_roster_entries,
    guild_roster_imports,
    sharing_grants,
    inventory_items,
    loadout_items,
    equipment_loadouts,
    character_profiles,
    snapshot_submissions,
    character_snapshots,
    character_claims,
    character_verifications,
    characters,
    bis_list_entries,
    bis_lists,
    bis_sources,
    loot_table_entries,
    bosses,
    raid_instances,
    enchantments,
    random_suffixes,
    items,
    set_bonus_thresholds,
    item_sets,
    game_data_versions,
    guild_invites,
    guild_member_roles,
    guild_memberships,
    guilds,
    idempotency_keys,
    companion_pairings,
    companion_devices,
    user_sessions,
    auth_identities,
    users;

DROP FUNCTION IF EXISTS raidiq_anonymise_character();
DROP FUNCTION IF EXISTS raidiq_forbid_update();

DROP TYPE IF EXISTS roster_attendance;
DROP TYPE IF EXISTS roster_source;
DROP TYPE IF EXISTS loot_outcome;
DROP TYPE IF EXISTS acquisition_source;
DROP TYPE IF EXISTS optimized_config_kind;
DROP TYPE IF EXISTS freshness_status;
DROP TYPE IF EXISTS item_classification;
DROP TYPE IF EXISTS comparison_verdict;
DROP TYPE IF EXISTS sim_outcome;
DROP TYPE IF EXISTS job_status;
DROP TYPE IF EXISTS job_kind;
DROP TYPE IF EXISTS run_role;
DROP TYPE IF EXISTS batch_status;
DROP TYPE IF EXISTS batch_kind;
DROP TYPE IF EXISTS preset_scope;
DROP TYPE IF EXISTS item_source_type;
DROP TYPE IF EXISTS inventory_location;
DROP TYPE IF EXISTS equip_slot;
DROP TYPE IF EXISTS submission_channel;
DROP TYPE IF EXISTS snapshot_source;
DROP TYPE IF EXISTS claim_status;
DROP TYPE IF EXISTS verification_method;
DROP TYPE IF EXISTS membership_status;
DROP TYPE IF EXISTS guild_role;

DELETE FROM schema_migrations WHERE version = 1;
