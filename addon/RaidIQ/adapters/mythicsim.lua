-- MythicSim export. NOT VERIFIED.
--
-- MythicSim says its site accepts an addon character export with race, class, level, talents,
-- professions, equipped IDs, enchants, random suffixes and optional bag candidates, but the exact
-- import schema has not been seen or tested. Its engine descends from the WoWSims lineage, so this
-- writes that shape plus a "bags" list. The key "bags" and its item shape are our assumption.
-- Kept separate from adapters/wowsims.lua so either can change without touching the other.

local _, ns = ...

local function SimItem(item)
    if not item then return nil end
    return { id = item.itemId, enchant = item.enchantId, random_suffix = item.suffixId }
end

local function Build(snapshot)
    local profile = ns.ActiveProfile(snapshot)
    local character = snapshot.character

    local items = {}
    for index, slot in ipairs(ns.SLOTS) do
        items[index] = SimItem(profile.equipment[slot.key])
    end

    local professions = {}
    for index, profession in ipairs(snapshot.professions or {}) do
        professions[index] = { name = profession.name, level = profession.level or 0 }
    end

    local bags
    if snapshot.inventory and snapshot.inventory.bags then
        bags = {}
        for index, item in ipairs(snapshot.inventory.bags) do
            bags[index] = SimItem(item)
        end
    end

    return {
        version = snapshot.addonVersion,
        flavor = "forever",
        unit = "player",
        id = character.guid or "",
        name = character.name,
        realm = character.realm,
        race = character.race.name,
        class = character.class.file:lower(),
        level = character.level,
        talents = (profile.talents.string:gsub("%-+$", "")),
        spec = profile.spec,
        professions = professions,
        gear = { items = items },
        bags = bags,
    }
end

ns.Adapters = ns.Adapters or {}
ns.Adapters.mythicsim = {
    label = "MythicSim",
    note = "|cffff8800MythicSim format not yet verified against the site.|r",
    Export = function(snapshot)
        return ns.Json.Encode(Build(snapshot))
    end,
}
