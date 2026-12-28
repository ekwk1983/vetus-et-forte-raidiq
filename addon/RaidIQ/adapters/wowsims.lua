-- WoWSims export, in the shape wowsims/exporter writes for Forever
-- (tools/test/snapshots/forever.txt, commit b27481ce3a3e1108803af1d9cf5cbfc8c441f7d8).

local _, ns = ...

local function SimItem(item)
    if not item then return nil end
    return { id = item.itemId, enchant = item.enchantId, random_suffix = item.suffixId }
end

local function Build(snapshot)
    local profile = ns.ActiveProfile(snapshot)
    local character = snapshot.character

    -- Positional: an empty slot stays nil here and becomes null in the JSON.
    local items = {}
    for index, slot in ipairs(ns.SLOTS) do
        items[index] = SimItem(profile.equipment[slot.key])
    end

    local professions = {}
    for index, profession in ipairs(snapshot.professions or {}) do
        professions[index] = { name = profession.name, level = profession.level or 0 }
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
        -- The canonical string always has three trees; WoWSims trims trailing dashes.
        talents = (profile.talents.string:gsub("%-+$", "")),
        spec = profile.spec,
        professions = professions,
        gear = { items = items },
    }
end

ns.Adapters = ns.Adapters or {}
ns.Adapters.wowsims = {
    label = "WoWSims",
    note = "Paste into the addon import on wowsims.com/forever. The site may warn about the addon version, "
        .. "because it compares it with the WoWSims Exporter's own version.",
    Export = function(snapshot)
        return ns.Json.Encode(Build(snapshot))
    end,
}
