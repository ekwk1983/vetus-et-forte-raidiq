-- Reads the results the companion wrote into the RaidIQ_Results addon and turns them into text.
-- The format is described in docs/results-file.md. The data only changes at a reload.

local _, ns = ...

-- The retail client (WoW Forever) may only have the C_Item version.
local GetItemInfo = (C_Item and C_Item.GetItemInfo) or GetItemInfo

local RESULTS_SCHEMA = 1

-- UTF-8 bytes, so this file stays plain ASCII.
ns.DOT = " \194\183 "       -- middle dot
ns.DASH = " \226\128\148 "  -- em dash

local SLOT_LABELS = {
    head = "Head", neck = "Neck", shoulder = "Shoulder", back = "Back", chest = "Chest", wrist = "Wrist",
    hands = "Hands", waist = "Waist", legs = "Legs", feet = "Feet", finger1 = "Finger 1", finger2 = "Finger 2",
    trinket1 = "Trinket 1", trinket2 = "Trinket 2", mainHand = "Main hand", offHand = "Off hand", ranged = "Ranged",
}

local ENGINE_NAMES = { wowsims = "WoWSims", mythicsim = "MythicSim" }

-- Only used when the file has no verdictText.
local VERDICT_TEXT = {
    confirmed_upgrade = "Confirmed upgrade",
    confirmed_downgrade = "Confirmed downgrade",
    negligible = "Negligible difference",
    conflicting = "The engines disagree",
    insufficient_confidence = "Not enough confidence",
    unsupported_mechanic = "Uses an unsupported mechanic",
    single_engine = "Only one engine ran this item",
    not_simulated = "Not simulated",
}

local DIRECTION_COLORS = {
    upgrade = "|cff40ff40",
    downgrade = "|cffff6060",
    negligible = "|cffb0b0b0",
    unclear = "|cffffd100",
}

--------------------------------------------------------------------------------
-- Access
--------------------------------------------------------------------------------

---The value if it is a table, else an empty one.
function ns.List(value)
    if type(value) == "table" then return value end
    return {}
end

---A string from the results file, safe to show, or nil when it is missing or not a string.
function ns.Text(value)
    value = ns.String(value)
    return value and ns.Shown(value) or nil
end

---Results of the current character.
---@return table|nil entry
---@return string|nil problem why the file can't be used; nil when there simply are no results
function ns.Results()
    local data = RaidIQ_Results
    if data == nil then return nil end
    if type(data) ~= "table" then
        return nil, "The results file is damaged. Let the RaidIQ companion write it again, then reload."
    end
    if data.schema ~= RESULTS_SCHEMA then
        return nil, "The results file has a format this addon does not know. The RaidIQ addon needs updating."
    end
    local entry = ns.List(data.characters)[ns.CharacterKey()]
    if type(entry) ~= "table" then return nil end
    return entry
end

---Hash of the gear worn now, or nil while the client can't tell.
function ns.WornGearHash()
    if not ns.EquipmentReady() then return nil end
    for _, slot in ipairs(ns.SLOTS) do
        if ns.IsSecret(GetInventoryItemLink("player", slot.id)) then return nil end
    end
    return ns.GearHash(ns.CollectEquipment())
end

---Results are no longer marked stale when the worn gear differs from the simulated gear: players swap gear all
---the time, and a changed snapshot already shows as NEW SNAPSHOT until it is simulated. Kept so callers stay simple.
---@return boolean stale always false
function ns.ResultsStale()
    return false
end

---Signature of the items the player added by hand, the same way the companion writes it.
function ns.WatchKey()
    local ids = {}
    for _, id in ipairs(ns.Watchlist and ns.Watchlist() or {}) do
        if type(id) == "number" then ids[#ids + 1] = id end
    end
    table.sort(ids)
    -- An added item with a random affix is "id:affix", as the companion writes it.
    local suffixes = ns.WatchSuffixes and ns.WatchSuffixes() or {}
    for index, id in ipairs(ids) do
        local suffix = tonumber(suffixes[id])
        ids[index] = (suffix and suffix ~= 0) and (id .. ":" .. suffix) or tostring(id)
    end
    local key = table.concat(ids, ",")
    -- Items taken off the results are part of what the results stand for.
    local hidden = {}
    for _, id in ipairs(ns.HiddenItems and ns.HiddenItems() or {}) do
        if type(id) == "number" then hidden[#hidden + 1] = id end
    end
    if #hidden > 0 then
        table.sort(hidden)
        key = key .. "|hide:" .. table.concat(hidden, ",")
    end
    return key
end

---Whether the stored snapshot is the one these results were simulated from.
---@return boolean|nil simulated nil when the results do not say (written by an older companion) or no snapshot exists
function ns.SnapshotSimulated(entry)
    local record = ns.CharacterRecord()
    local have, used = ns.String(record.contentHash), ns.String(entry.snapshotHash)
    if not have or not used then return nil end
    return have == used and ns.WatchKey() == (ns.String(entry.watchKey) or "")
end

---The usable item entries, in file order.
function ns.ResultItems(entry)
    local items = {}
    for _, item in ipairs(ns.List(entry.items)) do
        if type(item) == "table" and ns.Number(item.itemId) then items[#items + 1] = item end
    end
    return items
end

---How many different items are upgrades. A ring listed for both fingers counts once.
function ns.CountUpgrades(entry)
    local seen, count = {}, 0
    for _, item in ipairs(ns.ResultItems(entry)) do
        if item.direction == "upgrade" and not seen[item.itemId] then
            seen[item.itemId] = true
            count = count + 1
        end
    end
    return count
end

--------------------------------------------------------------------------------
-- Text
--------------------------------------------------------------------------------

function ns.SlotLabel(slot)
    slot = ns.String(slot)
    if not slot then return "Unknown slot" end
    return SLOT_LABELS[slot] or ns.Shown(slot)
end

function ns.EngineName(engine)
    return ns.Text(engine.name) or ENGINE_NAMES[engine.id] or ns.Text(engine.id) or "Unknown engine"
end

---Percentages per engine, "WoWSims +3.79% (dot) MythicSim +2.89%", in the order of entry.engines.
function ns.PercentText(entry, percents)
    percents = ns.List(percents)
    local parts, seen = {}, {}
    local function Add(engine)
        local id = ns.String(engine.id)
        if not id or seen[id] then return end
        seen[id] = true
        local value = ns.Number(percents[id])
        if value then parts[#parts + 1] = ("%s %+.2f%%"):format(ns.EngineName(engine), value) end
    end

    for _, engine in ipairs(ns.List(entry.engines)) do
        if type(engine) == "table" then Add(engine) end
    end
    -- Engines the header list doesn't mention.
    local others = {}
    for id in pairs(percents) do
        if type(id) == "string" and not seen[id] then others[#others + 1] = id end
    end
    table.sort(others)
    for _, id in ipairs(others) do Add({ id = id }) end

    if #parts == 0 then return "No figures" end
    return table.concat(parts, ns.DOT)
end

---The verdict in words, and its color. The direction is always there as a word too, unless short is true.
local function Verdict(item, short)
    local verdict = ns.Text(item.verdictText) or VERDICT_TEXT[item.verdict] or "No verdict"
    local color = DIRECTION_COLORS[item.direction]
    if color and not short and not verdict:lower():find(item.direction, 1, true) then
        verdict = verdict .. " (" .. item.direction .. ")"
    end
    return verdict, color or "|cffffffff"
end

---The colored verdict of one item.
---@param short boolean|nil leave the direction out, where the page already says it
function ns.VerdictText(item, short)
    local verdict, color = Verdict(item, short)
    return color .. verdict .. "|r"
end

---Percentages and verdict of one item.
function ns.ResultLine(entry, item)
    local verdict, color = Verdict(item)
    return color .. ns.PercentText(entry, item.pct) .. ns.DASH .. verdict .. "|r"
end

ns.pendingItems = {}  -- [itemId] = true while the client is loading the item's data

---The client's colored item link, or the name in the file until the client has the item.
function ns.ItemLabel(item)
    local _, link = ns.Try(GetItemInfo, item.itemId)
    link = ns.String(link)
    if link then return link end
    ns.pendingItems[item.itemId] = true
    return ns.Text(item.name) or ("Item " .. item.itemId)
end

---Name and effect of an enchant, from the game data shipped with the addon (data/Enchants.lua).
---@param id number enchant effect id, as in an item link
---@param slotKey string|nil slot the item is worn in; one id can be a different enchant on another slot
---@return table|nil info { name, full, text }; text is "" when the game data does not describe the effect
function ns.EnchantInfo(id, slotKey)
    local rows = type(id) == "number" and ns.ENCHANTS and ns.ENCHANTS[id]
    if not rows then return nil end
    if slotKey then
        for _, row in ipairs(rows) do
            if row.slots:find("," .. slotKey .. ",", 1, true) then return row end
        end
    end
    return rows[1]
end
