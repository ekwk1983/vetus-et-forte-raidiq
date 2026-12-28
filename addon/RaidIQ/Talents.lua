-- Talent reading for WoW Forever.
--
-- Adapted from wowsims/exporter, Flavors/Forever/Talents.lua and Flavors/Forever/Flavor.lua
-- (MIT, Copyright (c) 2022 General Wrex, see THIRD_PARTY.md), at commit
-- b27481ce3a3e1108803af1d9cf5cbfc8c441f7d8. The generated table below is copied unchanged,
-- including its own source revision line.
--
-- The sim reads talents as a positional string: digit i of tree t is the i-th talent of tree t.
-- The client exposes talents through C_Traits, so each tree lists TraitDefinition IDs in sim order.

local _, ns = ...

-- BEGIN GENERATED TALENTS
-- Source: wowsims/forever@8298ab833f02
local talentDefinitionIds = {
    DRUID = {
        { 134384, 134385, 134386, 134392, 134388, 134390, 134387, 134389, 134391, 134393, 134394, 142590, 134395, 134396, 134397, 134398 }, -- Balance
        { 134399, 134400, 134404, 134401, 134402, 134403, 134406, 134409, 134405, 134407, 134413, 134410, 134412, 134408, 134416, 134411, 134414, 134415, 134417, 145859 }, -- Feral Combat
        { 134418, 134419, 134383, 134381, 134380, 134378, 134377, 134379, 134376, 134375, 134373, 134382, 134372, 134370, 134374, 134371 }, -- Restoration
    },
    HUNTER = {
        { 134422, 134438, 134437, 134436, 134434, 134435, 134432, 134431, 134430, 134429, 134428, 134427, 134426, 134425, 134424, 134423 }, -- Beast Mastery
        { 134478, 134477, 134476, 142622, 134474, 134473, 134470, 134471, 134472, 134469, 134467, 134464, 134466, 134465, 134463, 134462 }, -- Marksmanship
        { 134461, 134460, 134459, 134458, 134457, 134455, 134456, 134452, 134451, 134453, 142607, 134454, 134448, 134450, 142606, 134446, 142605, 134449 }, -- Survival
    },
    MAGE = {
        { 135345, 135343, 135332, 135342, 135341, 135340, 135339, 135338, 135337, 135336, 135335, 135334, 135333, 145958, 135331, 135330, 135329, 135328 }, -- Arcane
        { 135326, 135325, 135324, 135323, 135322, 135319, 135321, 135320, 135327, 135318, 135317, 135316, 135315, 135314, 135313, 135312, 135311 }, -- Fire
        { 135310, 135309, 135308, 135307, 135304, 135305, 135306, 135302, 135301, 135297, 135300, 135299, 135298, 135295, 135296, 135294, 135293, 135292 }, -- Frost
    },
    PALADIN = {
        { 134830, 145961, 134828, 142623, 134829, 134822, 134820, 134824, 135234, 134819, 142625, 134825, 142624, 134818, 145962, 134816, 134815 }, -- Holy
        { 134827, 135151, 135163, 135162, 135157, 135150, 135158, 142626, 135155, 142630, 135159, 135161, 135164, 135153, 135152, 142631, 142627 }, -- Protection
        { 135237, 135236, 135235, 135233, 135231, 135232, 134826, 135226, 135229, 135228, 135230, 135227, 145960, 135224, 135223, 142634, 135222 }, -- Retribution
    },
    PRIEST = {
        { 142599, 135380, 135379, 135378, 142598, 135367, 135375, 135372, 135374, 135376, 135373, 135371, 135368, 135369, 135364, 135365, 135370, 135366 }, -- Discipline
        { 135397, 135396, 142601, 135394, 135393, 135392, 135391, 135390, 135389, 135388, 135387, 135386, 135385, 135384, 135383, 135382, 135381 }, -- Holy
        { 142597, 135362, 135363, 135361, 135360, 135359, 135358, 135356, 135355, 135353, 135350, 135351, 135354, 135349, 142600, 135348, 135347 }, -- Shadow
    },
    ROGUE = {
        { 135272, 135253, 135252, 135251, 135247, 135269, 135250, 135248, 135246, 135244, 135245, 135243, 145964, 135242, 135241, 135240, 135239 }, -- Assassination
        { 135238, 135271, 145370, 135249, 135268, 135267, 135262, 135266, 135265, 135289, 135263, 138268, 135256, 135260, 145965, 135258, 135257, 135270, 135254 }, -- Combat
        { 135281, 135291, 135290, 135275, 135286, 135279, 135287, 135285, 135273, 135282, 135283, 135284, 142619, 135277, 135276, 135278, 135280, 142618 }, -- Subtlety
    },
    SHAMAN = {
        { 134234, 134233, 134230, 134228, 134232, 134231, 134229, 134226, 134225, 134224, 134223, 134222, 134221, 134220, 134227, 134219 }, -- Elemental
        { 134218, 134214, 134217, 134215, 134216, 134212, 134211, 134210, 134209, 134207, 134208, 134204, 134213, 134206, 134205, 134203, 134202, 134201 }, -- Enhancement
        { 134200, 134190, 134195, 134197, 134196, 134198, 134192, 134194, 134193, 134199, 134191, 134189, 134188, 134187, 134186, 134185 }, -- Restoration
    },
    WARLOCK = {
        { 135452, 135456, 135455, 135454, 135453, 135451, 135450, 135449, 135447, 135448, 142628, 135445, 135444, 135443, 135442, 135441, 135440 }, -- Affliction
        { 135436, 135439, 135438, 135437, 135433, 135435, 135434, 135430, 135432, 135431, 135429, 135428, 135426, 135427, 135425, 135423, 135424, 135422, 135421 }, -- Demonology
        { 135412, 135420, 135419, 135416, 135418, 135417, 135414, 135415, 135413, 135410, 135411, 135409, 135407, 135408, 135406, 135405 }, -- Destruction
    },
    WARRIOR = {
        { 135489, 135488, 135487, 135486, 135485, 135483, 135482, 135481, 135480, 135479, 135478, 141974, 135476, 135475, 142604, 135473, 135472 }, -- Arms
        { 135469, 135470, 142603, 135468, 135484, 135466, 135465, 135462, 135464, 145966, 135463, 135509, 135458, 145863, 135457, 135508, 135459, 135461 }, -- Fury
        { 135505, 135507, 145864, 135506, 135500, 135503, 135501, 135502, 135498, 142602, 135499, 135497, 135494, 135495, 135496, 135492, 135493, 135490 }, -- Protection
    },
}
-- END GENERATED TALENTS

local function GetActiveTalentConfigID()
    if C_ClassTalents and C_ClassTalents.GetActiveConfigID then
        return C_ClassTalents.GetActiveConfigID()
    end
    if C_SpecializationInfo and C_SpecializationInfo.GetCombatConfigIDForSpecGroup then
        local specGroup = C_SpecializationInfo.GetActiveSpecGroup and C_SpecializationInfo.GetActiveSpecGroup() or 1
        return C_SpecializationInfo.GetCombatConfigIDForSpecGroup(specGroup)
    end
    return nil
end

---Every talent with at least one rank.
---@return table|nil list { definitionId, rank, maxRank, spellId, name }, nil if talents can't be read
local function ReadRanks()
    if not C_Traits then return nil end
    local configID = GetActiveTalentConfigID()
    if not configID then return nil end
    local configInfo = C_Traits.GetConfigInfo(configID)
    if not configInfo or not configInfo.treeIDs then return nil end

    local list = {}
    for _, treeID in ipairs(configInfo.treeIDs) do
        for _, nodeID in ipairs(C_Traits.GetTreeNodes(treeID)) do
            local node = C_Traits.GetNodeInfo(configID, nodeID)
            -- currentRank also counts ranks granted without spending points.
            local rank = node and (node.currentRank or node.ranksPurchased) or 0
            if rank > 0 and node.activeEntry then
                local entry = C_Traits.GetEntryInfo(configID, node.activeEntry.entryID)
                if entry and entry.definitionID then
                    local talent = {
                        definitionId = entry.definitionID,
                        rank = rank,
                        maxRank = ns.Number(node.maxRanks),
                    }
                    local definition = ns.Try(C_Traits.GetDefinitionInfo, entry.definitionID)
                    if type(definition) == "table" then
                        talent.spellId = ns.Number(definition.spellID)
                        talent.name = ns.String(definition.overrideName)
                        if not talent.name and talent.spellId and C_Spell then
                            talent.name = ns.String((ns.Try(C_Spell.GetSpellName, talent.spellId)))
                        end
                    end
                    list[#list + 1] = talent
                end
            end
        end
    end
    return list
end

---Read the active talents.
---@param classFile string e.g. "PALADIN"
---@return table talents { string, points, ranks } as in the canonical schema
---@return table<integer, integer>|nil rankByDefinition nil when talents could not be read
function ns.ReadTalents(classFile)
    local trees = talentDefinitionIds[classFile]
    local list = ns.Try(ReadRanks)
    if not trees or not list then
        return { string = "--" }, nil
    end

    local rankByDefinition, position = {}, {}
    for _, talent in ipairs(list) do
        rankByDefinition[talent.definitionId] = talent.rank
    end

    local points, treeStrings = { 0, 0, 0 }, { "", "", "" }
    for treeIndex, definitionIds in ipairs(trees) do
        local digits = {}
        for talentIndex, definitionId in ipairs(definitionIds) do
            local rank = rankByDefinition[definitionId] or 0
            digits[talentIndex] = rank
            points[treeIndex] = points[treeIndex] + rank
            position[definitionId] = { treeIndex, talentIndex }
        end
        treeStrings[treeIndex] = (table.concat(digits):gsub("0+$", ""))
    end

    -- A talent the sim's trees don't know keeps its IDs but gets no tree or index.
    for _, talent in ipairs(list) do
        local place = position[talent.definitionId]
        if place then talent.tree, talent.index = place[1], place[2] end
    end
    table.sort(list, function(a, b)
        local treeA, treeB = a.tree or 99, b.tree or 99
        if treeA ~= treeB then return treeA < treeB end
        local indexA, indexB = a.index or 0, b.index or 0
        if indexA ~= indexB then return indexA < indexB end
        return a.definitionId < b.definitionId
    end)

    return {
        string = table.concat(treeStrings, "-"),
        points = points,
        ranks = list,
    }, rankByDefinition
end

-- Spec names per tree, as wowsims/exporter registers them for Forever.
local specByTree = {
    DRUID   = { "balance", "feral", "restoration" },
    HUNTER  = { "beast_mastery", "marksman", "survival" },
    MAGE    = { "arcane", "fire", "frost" },
    PALADIN = { "holy", "protection", "retribution" },
    PRIEST  = { "holy_disc", "holy_disc", "shadow" },
    ROGUE   = { "assassination", "combat", "subtlety" },
    SHAMAN  = { "elemental", "enhancement", "restoration" },
    WARLOCK = { "affliction", "demonology", "destruction" },
    WARRIOR = { "arms", "fury", "protection" },
}

local THICK_HIDE, SHREDDING_ATTACKS = 134403, 134406 -- TraitDefinition IDs

---The spec with the most points; the first tree wins a tie. "" when talents could not be read.
function ns.DetectSpec(classFile, talents, rankByDefinition)
    local specs, points = specByTree[classFile], talents.points
    if not specs or not points or not rankByDefinition then return "" end
    local best = 1
    for i = 2, 3 do
        if points[i] > points[best] then best = i end
    end
    -- Bears take Thick Hide and skip Shredding Attacks.
    if classFile == "DRUID" and best == 2
        and (rankByDefinition[THICK_HIDE] or 0) > 0
        and (rankByDefinition[SHREDDING_ATTACKS] or 0) == 0 then
        return "feral_bear"
    end
    return specs[best]
end
