-- Slash commands, event tracking and combat deferral.

local _, ns = ...

local DEBOUNCE_SECONDS = 2
local ROSTER_DEBOUNCE_SECONDS = 5
local ROSTER_MIN_INTERVAL = 60
local MAX_RETRIES = 3

local bankOpen = false
local autoDeferred, bankDeferred, syncDeferred = false, false, false
local retries = 0
local lastRosterScan

--------------------------------------------------------------------------------
-- Snapshots
--------------------------------------------------------------------------------

local ScheduleUpdate

local function RunUpdate()
    if InCombatLockdown() then
        autoDeferred = true
        return
    end
    if not ns.EquipmentReady() then
        if retries < MAX_RETRIES then
            retries = retries + 1
            ScheduleUpdate()
        end
        return
    end

    ns.TrackEquipment()
    local missing = 0
    if ns.db.settings.autoSnapshot then
        local _
        _, missing = ns.StoreSnapshot("auto")
    end
    -- Item data arrives late after a login; look again so the sets are complete.
    if missing > 0 and retries < MAX_RETRIES then
        retries = retries + 1
        ScheduleUpdate()
    end
    ns.RefreshWindow()
end

function ScheduleUpdate()
    ns.Debounce("update", DEBOUNCE_SECONDS, RunUpdate)
end

local function OnCharacterChanged()
    retries = 0
    ScheduleUpdate()
end

---Take a snapshot now and store it for the companion app.
function ns.Sync()
    if InCombatLockdown() then
        syncDeferred = true
        ns.Print("You are in combat. The snapshot will be taken when combat ends.")
        return
    end
    ns.TrackEquipment()
    ns.StoreSnapshot("sync")
    local entry = ns.Results()
    if entry and entry.status == "complete" and ns.SnapshotSimulated(entry) and ns.ResultsStale(entry) == false then
        ns.Print("Nothing changed: this snapshot has already been simulated. No reload or new run is needed.")
        ns.OpenWindow("overview")
        return
    end
    ns.Print("Snapshot stored. Now reload (the Reload UI button or /reload) so the companion can pick it up, "
        .. "then press Simulate now in the companion. Reload again when it says results are ready.")
    ns.OpenWindow("overview")
end

--------------------------------------------------------------------------------
-- Bank
--------------------------------------------------------------------------------

local function IsBankOpen()
    return bankOpen or (BankFrame ~= nil and BankFrame:IsShown())
end

local function RunBankScan()
    if not IsBankOpen() then return end
    if InCombatLockdown() then
        bankDeferred = true
        return
    end
    if ns.ScanBank() then OnCharacterChanged() end
end

--------------------------------------------------------------------------------
-- Loot
--------------------------------------------------------------------------------

---Turn a client format string such as "%s receives loot: %s." into a Lua pattern.
local function ToPattern(format)
    if type(format) ~= "string" then return nil end
    local pattern = format:gsub("%%%d%$", "%%")
    pattern = pattern:gsub("[%^%$%(%)%.%[%]%*%+%-%?]", "%%%0")
    pattern = pattern:gsub("%%s", ".+"):gsub("%%d", "%%d+")
    return "^" .. pattern .. "$"
end

local function Patterns(names)
    local patterns = {}
    for _, name in ipairs(names) do
        patterns[#patterns + 1] = ToPattern(_G[name])
    end
    return patterns
end

-- CHAT_MSG_LOOT also carries roll and pass messages. Only these mean that somebody got the item.
local selfPatterns = Patterns({
    "LOOT_ITEM_SELF", "LOOT_ITEM_SELF_MULTIPLE", "LOOT_ITEM_PUSHED_SELF", "LOOT_ITEM_PUSHED_SELF_MULTIPLE",
    "LOOT_ITEM_BONUS_ROLL_SELF", "LOOT_ITEM_BONUS_ROLL_SELF_MULTIPLE",
})
local otherPatterns = Patterns({
    "LOOT_ITEM", "LOOT_ITEM_MULTIPLE", "LOOT_ITEM_PUSHED", "LOOT_ITEM_PUSHED_MULTIPLE",
    "LOOT_ITEM_BONUS_ROLL", "LOOT_ITEM_BONUS_ROLL_MULTIPLE",
})

local function MatchesAny(text, patterns)
    for _, pattern in ipairs(patterns) do
        if text:find(pattern) then return true end
    end
    return false
end

---Record a looted item. This never says anything about it being equipped.
local function OnLoot(message, playerName, _, _, _, _, _, _, _, _, _, guid)
    message = ns.String(message)
    if not message then return end
    local link = message:match("|H(item:[^|]+)|h")
    if not link then return end

    local isPlayer
    if MatchesAny(message, selfPatterns) then
        isPlayer = true
    elseif MatchesAny(message, otherPatterns) then
        isPlayer = false
    else
        return
    end

    guid = ns.String(guid)
    local item = ns.ParseItemLink(message)
    ns.AddHistory({
        type = "loot",
        itemId = item and item.itemId,
        itemString = link,
        name = item and item.name,
        count = tonumber(message:match("|h|rx(%d+)")) or 1,
        isPlayer = isPlayer,
        player = isPlayer and UnitName("player") or ns.String(playerName),
        playerGuid = isPlayer and UnitGUID("player") or guid,
    })
end

--------------------------------------------------------------------------------
-- Guild roster
--------------------------------------------------------------------------------

---Store names, ranks, classes and levels. Notes are never read.
local function ScanRoster()
    if InCombatLockdown() then return end
    if not GetNumGuildMembers or not GetGuildRosterInfo then return end
    local guildName = ns.String((ns.Try(GetGuildInfo, "player")))
    if not guildName then return end

    local members = {}
    for i = 1, GetNumGuildMembers() or 0 do
        local name, rankName, rankIndex, level, _, _, _, _, _, _, classFile, _, _, _, _, _, guid = GetGuildRosterInfo(i)
        if ns.String(name) then
            members[#members + 1] = {
                name = name,
                rankName = ns.String(rankName),
                rankIndex = ns.Number(rankIndex),
                level = ns.Number(level),
                class = ns.String(classFile),
                guid = ns.String(guid),
            }
        end
    end
    if #members == 0 then return end
    lastRosterScan = GetTime()
    local realm = ns.String(ns.Try(GetNormalizedRealmName)) or ns.String(ns.Try(GetRealmName)) or "Unknown"
    ns.db.rosters[guildName .. "-" .. realm] = {
        guild = guildName,
        realm = realm,
        scannedAt = ns.UtcNow(),
        members = members,
    }
end

local function OnRosterUpdate()
    if lastRosterScan and GetTime() - lastRosterScan < ROSTER_MIN_INTERVAL then return end
    ns.Debounce("roster", ROSTER_DEBOUNCE_SECONDS, function() ns.Try(ScanRoster) end)
end

--------------------------------------------------------------------------------
-- Results message
--------------------------------------------------------------------------------

local ANNOUNCE_RETRIES = 5

local announced, announceTries = false, 0

---Say once per login or reload what the results file holds for this character.
local function AnnounceResults()
    if announced then return end
    local entry, problem = ns.Results()
    if not entry then
        announced = true
        if problem then ns.Print(problem) end
        return
    end

    local stale = ns.ResultsStale(entry)
    local failed = entry.status == "unsupported" or entry.status == "error"
    if stale == nil and not failed and announceTries < ANNOUNCE_RETRIES then
        -- Item links arrive late after a login.
        announceTries = announceTries + 1
        ns.Debounce("announce", DEBOUNCE_SECONDS, AnnounceResults)
        return
    end
    announced = true
    if stale == nil and not failed then return end
    if stale then
        ns.Print("Your gear changed since the last results. /raidiq sync then reload.")
    elseif failed then
        ns.Print((ns.Text(entry.statusText) or "The last simulation gave no results.") .. " /raidiq upgrades")
    else
        local count = ns.CountUpgrades(entry)
        ns.Print(("Results ready: %d %s%s. /raidiq upgrades"):format(count, count == 1 and "upgrade" or "upgrades",
            entry.status == "partial" and " so far, cross-check still running" or ""))
    end
end

--------------------------------------------------------------------------------
-- Events
--------------------------------------------------------------------------------

local handlers = {
    PLAYER_EQUIPMENT_CHANGED = OnCharacterChanged,
    -- Talent and enchant events wowsims/exporter registers on Forever.
    PLAYER_TALENT_UPDATE = OnCharacterChanged,
    TRAIT_CONFIG_UPDATED = OnCharacterChanged,
    ACTIVE_COMBAT_CONFIG_CHANGED = OnCharacterChanged,
    ENCHANT_SPELL_COMPLETED = OnCharacterChanged,
    CHAT_MSG_LOOT = OnLoot,
    GUILD_ROSTER_UPDATE = OnRosterUpdate,
}

function handlers.PLAYER_ENTERING_WORLD()
    OnCharacterChanged()
    if not announced then ns.Debounce("announce", DEBOUNCE_SECONDS, AnnounceResults) end
end

---Item names and colors in the results list, once the client has loaded them.
function handlers.GET_ITEM_INFO_RECEIVED(itemId, success)
    itemId = ns.Number(itemId)
    if not itemId or not ns.pendingItems[itemId] then return end
    ns.pendingItems[itemId] = nil
    -- Not after a failure: drawing the row asks for the item again.
    if success then ns.Debounce("rows", 0.2, ns.RedrawResultRows) end
end

function handlers.BAG_UPDATE_DELAYED()
    if IsBankOpen() then ns.Debounce("bank", DEBOUNCE_SECONDS, RunBankScan) end
    if ns.db.settings.scanBags then OnCharacterChanged() end
end

function handlers.BANKFRAME_OPENED()
    bankOpen = true
    -- Shorter than the usual delay, so a quick visit to the bank still counts.
    ns.Debounce("bank", 0.5, RunBankScan)
end

function handlers.BANKFRAME_CLOSED()
    bankOpen = false
end

function handlers.PLAYER_REGEN_ENABLED()
    if bankDeferred then
        bankDeferred = false
        ns.Debounce("bank", 0.5, RunBankScan)
    end
    if autoDeferred then
        autoDeferred = false
        ScheduleUpdate()
    end
    if syncDeferred then
        syncDeferred = false
        ns.Sync()
    end
end

local frame = CreateFrame("Frame")

local function RegisterEventIfValid(event)
    if C_EventUtils and C_EventUtils.IsEventValid and not C_EventUtils.IsEventValid(event) then return end
    pcall(frame.RegisterEvent, frame, event)
end

local function HandleSlash(input)
    local raw = strtrim(input or "")
    local command = raw:lower()
    local lootItem = command:match("^loot%s+(.+)$")
    -- The item text keeps its capitals: an item link is case-sensitive.
    local addItem, removeItem = raw:match("^[Aa][Dd][Dd]%s+(.+)$"), raw:match("^[Rr][Ee][Mm][Oo][Vv][Ee]%s+(.+)$")
    if addItem then
        ns.WatchAdd(addItem)
    elseif removeItem then
        ns.WatchRemove(removeItem)
    elseif command == "added" or command == "add" or command == "remove" then
        ns.WatchPrint()
    elseif command == "" then
        ns.ToggleWindow()
    elseif command == "sync" then
        ns.Sync()
    elseif ns.IsPage(command) then
        ns.OpenWindow(command)
    elseif lootItem then
        ns.OpenWindow("loot")
        ns.UI.built.loot:Pick(lootItem)
    else
        ns.Print("Commands: /raidiq opens or closes the window. /raidiq sync takes a snapshot. "
            .. "/raidiq loot <item name or id> compares an item across the raid. "
            .. "/raidiq add <item link or number> adds an item to your simulations; /raidiq remove takes it off; /raidiq added lists them. "
            .. "Pages: /raidiq overview, upgrades, bis, owned, sets, loot, export, settings, about, help.")
    end
end

local function Start()
    if not ns.IS_FOREVER then
        ns.Print("RaidIQ only supports World of Warcraft: Forever. It stays off on this client.")
        return
    end
    ns.InitDB()
    for event in pairs(handlers) do RegisterEventIfValid(event) end
    ns.UpdateMinimapButton()
    ns.UpdateLauncher()
    ns.ShowWelcome()
    ns.HookTooltips()
    SLASH_RAIDIQ1 = "/raidiq"
    SlashCmdList["RAIDIQ"] = HandleSlash
end

frame:RegisterEvent("ADDON_LOADED")
frame:SetScript("OnEvent", function(self, event, ...)
    if event == "ADDON_LOADED" then
        if ... == ns.name then
            self:UnregisterEvent("ADDON_LOADED")
            Start()
        end
        return
    end
    local handler = handlers[event]
    if handler then handler(...) end
end)
