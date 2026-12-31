-- RaidIQ core: constants, saved variables and small helpers shared by every other file.

local addonName, ns = ...

ns.name = addonName
ns.FALLBACK_VERSION = "0.4.4"
ns.VERSION = (C_AddOns and C_AddOns.GetAddOnMetadata and C_AddOns.GetAddOnMetadata(addonName, "Version"))
    or ns.FALLBACK_VERSION

-- WoW Forever runs on the retail client and defines WOW_PROJECT_CAMELOT, which other clients lack.
ns.IS_FOREVER = WOW_PROJECT_CAMELOT ~= nil and WOW_PROJECT_ID == WOW_PROJECT_CAMELOT

-- Equipment slots in the order the WoWSims importer uses. Keys are the names in
-- schemas/raidiq-character.v1.schema.json.
ns.SLOTS = {
    { key = "head",     id = INVSLOT_HEAD or 1 },
    { key = "neck",     id = INVSLOT_NECK or 2 },
    { key = "shoulder", id = INVSLOT_SHOULDER or 3 },
    { key = "back",     id = INVSLOT_BACK or 15 },
    { key = "chest",    id = INVSLOT_CHEST or 5 },
    { key = "wrist",    id = INVSLOT_WRIST or 9 },
    { key = "hands",    id = INVSLOT_HAND or 10 },
    { key = "waist",    id = INVSLOT_WAIST or 6 },
    { key = "legs",     id = INVSLOT_LEGS or 7 },
    { key = "feet",     id = INVSLOT_FEET or 8 },
    { key = "finger1",  id = INVSLOT_FINGER1 or 11 },
    { key = "finger2",  id = INVSLOT_FINGER2 or 12 },
    { key = "trinket1", id = INVSLOT_TRINKET1 or 13 },
    { key = "trinket2", id = INVSLOT_TRINKET2 or 14 },
    { key = "mainHand", id = INVSLOT_MAINHAND or 16 },
    { key = "offHand",  id = INVSLOT_OFFHAND or 17 },
    { key = "ranged",   id = INVSLOT_RANGED or 18 },
}

ns.HISTORY_LIMIT = 200

local defaultSettings = {
    showMinimap = true,
    showLauncher = true,
    launcherLocked = false,
    launcherScale = 1,
    minimapAngle = 200,
    autoSnapshot = true,
    scanBags = true,
    showTooltips = true,
    upgradesFilter = "upgrades",  -- see UI.VERDICT_FILTERS
    windowScale = 1,
}

---Create or repair the saved variables. Called once, after the addon's saved variables loaded.
function ns.InitDB()
    if type(RaidIQDB) ~= "table" then RaidIQDB = {} end
    local db = RaidIQDB
    db.version = db.version or 1
    for _, key in ipairs({ "settings", "characters", "history", "rosters" }) do
        if type(db[key]) ~= "table" then db[key] = {} end
    end
    for key, value in pairs(defaultSettings) do
        if db.settings[key] == nil then db.settings[key] = value end
    end
    ns.db = db
    -- Snapshots from before this moment are on disk; later ones wait for the next reload.
    ns.loadedAt = ns.UtcNow()
end

function ns.Print(text)
    DEFAULT_CHAT_FRAME:AddMessage("|cff33ccff[RaidIQ]|r " .. tostring(text))
end

local function StripStatus(ok, ...)
    if ok then return ... end
end

---Call a client function that may be missing or may fail. Returns nothing in either case.
function ns.Try(fn, ...)
    if type(fn) ~= "function" then return end
    return StripStatus(pcall(fn, ...))
end

---True for values the retail client marks as secret (addons may not read them).
function ns.IsSecret(value)
    return issecretvalue ~= nil and issecretvalue(value) and true or false
end

---The value if it is a readable, finite number, else nil.
function ns.Number(value)
    if value == nil or ns.IsSecret(value) or type(value) ~= "number" then return nil end
    if value ~= value or value == math.huge or value == -math.huge then return nil end
    return value
end

---The value if it is a readable, non-empty string, else nil.
function ns.String(value)
    if value == nil or ns.IsSecret(value) or type(value) ~= "string" or value == "" then return nil end
    return value
end

---Text from outside the addon, made safe to show: "|" would start an escape sequence.
function ns.Shown(value)
    if value == nil then return "" end
    return (tostring(value):gsub("|", "||"))
end

---Current time as UTC, e.g. 2026-12-28T09:30:00Z.
function ns.UtcNow()
    local now = (GetServerTime and GetServerTime()) or time()
    return date("!%Y-%m-%dT%H:%M:%SZ", now)
end

---32-bit djb2 hash as 8 hex digits. Doubles hold every intermediate value exactly.
function ns.Hash(text)
    local hash = 5381
    for i = 1, #text do
        hash = (hash * 33 + text:byte(i)) % 4294967296
    end
    -- Two halves, because %x is not reliable above 2^31 in every client.
    return ("%04x%04x"):format(math.floor(hash / 65536), hash % 65536)
end

---Key of the current character in the saved variables.
function ns.CharacterKey()
    return UnitGUID("player") or UnitName("player") or "unknown"
end

---Saved record of the current character, created when missing.
function ns.CharacterRecord()
    local key = ns.CharacterKey()
    local record = ns.db.characters[key]
    if type(record) ~= "table" then
        record = {}
        ns.db.characters[key] = record
    end
    return record
end

---Append to the capped history list.
function ns.AddHistory(entry)
    entry.at = ns.UtcNow()
    entry.character = ns.CharacterKey()
    local history = ns.db.history
    history[#history + 1] = entry
    while #history > ns.HISTORY_LIMIT do
        table.remove(history, 1)
    end
end

local tokens = {}

---Run fn once, delay seconds after the last call made with the same key.
function ns.Debounce(key, delay, fn)
    local token = (tokens[key] or 0) + 1
    tokens[key] = token
    C_Timer.After(delay, function()
        if tokens[key] == token then fn() end
    end)
end
