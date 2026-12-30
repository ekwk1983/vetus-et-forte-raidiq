-- Loot council: one item, and every raider's own simulated result for it side by side. It only shows; it never
-- rolls, assigns or announces anything. The data is the `guild` table the companion downloads. Other people
-- wrote it, so nothing in it is trusted to be there or to have the right type.

local _, ns = ...
local UI = ns.UI

local GUILD_SCHEMA = 1
local OLD_SECONDS = 7 * 86400
local MAX_ENGINE_COLUMNS = 2  -- more would leave no room; the detail panel shows every engine
local ITEM_ROWS, RAIDER_ROWS, RAIDER_ROW_HEIGHT = 6, 8, 27
local DETAIL_HEIGHT = 46

local ENGINE_ORDER = { wowsims = 1, mythicsim = 2 }

-- Rows sort by this first, whatever column is chosen: a raider without a result is never placed among the others.
local HAS_FIGURES, NO_FIGURES, NOT_SIMULATED = 1, 2, 3

local NOT_SET_UP = UI.Color(UI.GOLD, "No guild results yet")
    .. "\n\nPick an item here and see every raider's own simulated result for it side by side."
    .. "\n\nGuild results appear here once you have joined the guild in the RaidIQ companion (paste your "
    .. "invite into its Guild invite field, press Join guild, then Sync guild now). Then press Reload guild results."
    .. "\n\nYour own figures for an item are on the Upgrades page and in its tooltip."

--------------------------------------------------------------------------------
-- Data
--------------------------------------------------------------------------------

---The guild results, or nil and what to show instead.
local function ReadGuild()
    local guild = ns.List(RaidIQ_Results).guild
    if guild == nil then return nil, NOT_SET_UP end
    if type(guild) ~= "table" then
        return nil, "The guild results are damaged. Let the RaidIQ companion write them again, then type /reload."
    end
    if guild.schema ~= nil and guild.schema ~= GUILD_SCHEMA then
        return nil, "The guild results have a format this addon does not know. The RaidIQ addon needs updating."
    end
    return guild
end

---"beast mastery" or "HUNTER" as "Beast Mastery" and "Hunter".
local function Capitalized(value)
    local text = ns.Text(value)
    return text and (text:lower():gsub("(%a)(%w*)", function(first, rest) return first:upper() .. rest end))
end

local function RaiderName(member)
    local name, realm = ns.Text(member.name) or "Unknown raider", ns.Text(member.realm)
    return realm and (name .. "-" .. realm) or name
end

local function ClassText(member)
    local class, spec = Capitalized(member.class), Capitalized(member.spec)
    if class and spec then return spec .. " " .. class end
    return class or spec or "unknown"
end

---Engines of all members, each once: the known ones first, so one odd upload can't push them out of the table.
local function UnionEngines(members)
    local engines, seen = {}, {}
    local function Add(id, name)
        if seen[id] then return end
        seen[id] = true
        engines[#engines + 1] = { id = id, name = name }
    end
    for _, member in ipairs(members) do
        for _, engine in ipairs(UI.Engines(member)) do Add(engine.id, engine.name) end
    end
    -- Engines that have figures but are missing from the lists.
    for _, member in ipairs(members) do
        for _, item in ipairs(ns.ResultItems(member)) do
            for id, value in pairs(ns.List(item.pct)) do
                if ns.String(id) and ns.Number(value) then Add(id, ns.EngineName({ id = id })) end
            end
        end
    end
    table.sort(engines, function(a, b)
        local x, y = ENGINE_ORDER[a.id] or 99, ENGINE_ORDER[b.id] or 99
        if x ~= y then return x < y end
        return a.id < b.id
    end)
    return engines
end

---Whether an entry says anything about the item. One without a figure and without a verdict does not.
local function IsSimulated(result, mean)
    if mean then return true end
    return result.verdict ~= "not_simulated" and (ns.String(result.verdict) or ns.String(result.verdictText)) ~= nil
end

---Every item any member has, sorted by name. row.results[member] is that member's entry; a member that has the
---item for two slots (rings, trinkets) counts with the better one.
local function BuildItems(members, engines)
    local rows, byId = {}, {}
    for _, member in ipairs(members) do
        for _, entry in ipairs(ns.ResultItems(member)) do
            local row = byId[entry.itemId]
            if not row then
                row = { item = { itemId = entry.itemId }, results = {}, slots = {}, seenSlot = {}, simulated = 0, upgrades = 0 }
                byId[entry.itemId] = row
                rows[#rows + 1] = row
            end
            row.item.name = row.item.name or ns.String(entry.name)
            local slot = ns.String(entry.slot)
            if slot and not row.seenSlot[slot] then
                row.seenSlot[slot] = true
                row.slots[#row.slots + 1] = ns.SlotLabel(slot)
            end
            local mean = UI.MeanPercent(entry, engines)
            if IsSimulated(entry, mean) then
                local result = row.results[member]
                local owned = entry.owned == true or (result ~= nil and result.owned)
                if not result or (mean and (not result.mean or mean > result.mean)) then
                    result = { entry = entry, mean = mean }
                    row.results[member] = result
                end
                result.owned = owned
            end
        end
    end
    for _, row in ipairs(rows) do
        for _, result in pairs(row.results) do
            row.simulated = row.simulated + 1
            if result.entry.direction == "upgrade" then row.upgrades = row.upgrades + 1 end
        end
        table.sort(row.slots)
        row.slotText = #row.slots > 0 and table.concat(row.slots, ", ") or ns.SlotLabel(nil)
        row.key = (row.item.name or ("Item " .. row.item.itemId)):lower()
    end
    table.sort(rows, function(a, b)
        if a.key ~= b.key then return a.key < b.key end
        return a.item.itemId < b.item.itemId
    end)
    return rows
end

---One row per member for an item, with or without a result.
local function BuildRaiders(members, engines, itemRow)
    local rows = {}
    for index, member in ipairs(members) do
        local result = itemRow.results[member]
        local entry = result and result.entry
        local row = {
            member = member, entry = entry, owned = result ~= nil and result.owned, index = index,
            name = RaiderName(member), class = ClassText(member),
            rank = not result and NOT_SIMULATED or result.mean and HAS_FIGURES or NO_FIGURES,
        }
        row.sort = { name = row.name:lower(), class = row.class:lower(), age = UI.AgeSeconds(member.computedAt) }
        if entry then
            local split = ns.List(entry.setBreak)
            row.sort.mean = result.mean
            row.sort.itemAlone, row.sort.setCost = ns.Number(split.itemAlonePct), ns.Number(split.costPct)
            for _, engine in ipairs(engines) do row.sort["engine:" .. engine.id] = ns.Number(ns.List(entry.pct)[engine.id]) end
        end
        rows[index] = row
    end
    return rows
end

local function SortRaiders(rows, key, ascending)
    table.sort(rows, function(a, b)
        if a.rank ~= b.rank then return a.rank < b.rank end
        local x, y = a.sort[key], b.sort[key]
        if x ~= y then
            if x == nil then return false end
            if y == nil then return true end
            if ascending then return x < y end
            return x > y
        end
        return a.index < b.index
    end)
end

--------------------------------------------------------------------------------
-- Text
--------------------------------------------------------------------------------

local DASH_CELL = UI.Color(UI.GREY, "-")

local function Plural(count, word)
    return ("%d %s%s"):format(count, word, count == 1 and "" or "s")
end

local function PercentCell(row, engineId)
    local value = row.entry and ns.Number(ns.List(row.entry.pct)[engineId])
    if not value then return DASH_CELL end
    return UI.Color(value > 0 and UI.GREEN or value < 0 and UI.RED or UI.GREY, ("%+.2f%%"):format(value))
end

local function VerdictCell(row)
    -- Nothing is known about this raider and the item. That must never look like a bad result.
    if not row.entry then return UI.Color(UI.GREY, "not simulated") end
    return ns.VerdictText(row.entry)
end

---The most important note first, because a long cell is cut off at the end.
local function NoteCell(row)
    local notes = {}
    if row.owned then notes[1] = UI.Color(UI.ORANGE, "already owns it") end
    if row.member.status == "partial" then notes[#notes + 1] = UI.Color(UI.ORANGE, "cross-check not finished") end
    local change = row.entry and ns.Text(row.entry.setChange)
    if change then notes[#notes + 1] = UI.SetCell({ setChange = change }, true) end
    return table.concat(notes, "; ")
end

---The RaidIQ version a raider's results were made with, and the engine versions, as their companion sent them.
local function Versions(member)
    local companion, engines = nil, {}
    for _, engine in ipairs(ns.List(member.engines)) do
        if type(engine) == "table" then
            companion = companion or ns.String(engine.companion)
            local id, version = ns.String(engine.id), ns.String(engine.version)
            if id and version then engines[id] = version end
        end
    end
    return companion, engines
end

---This officer's own versions, to compare the others with: the engines built into their companion, which the
---companion writes into the results file, or else the engines their own character was simulated with.
local function OwnVersions()
    local data = ns.List(RaidIQ_Results)
    local engines = {}
    for id, version in pairs(ns.List(data.engineVersions)) do
        if type(id) == "string" and ns.String(version) then engines[id] = ns.String(version) end
    end
    if next(engines) == nil then
        local _, simulated = Versions(ns.Results() or {})
        engines = simulated
    end
    return ns.String(data.companionVersion), engines
end

---A short form of an engine version: the first eight characters of its revision.
local function ShortRevision(version)
    return (version:match("git%-(%x+)") or version):sub(1, 8)
end

---Whether a raider's engines are the ones this officer's own results were made with. The RaidIQ version is not
---compared: what changes the figures is the engine code, and a new build is a new engine.
---Returns nil when the raider's engines are unknown, else whether they differ, and a short text of them.
local function CompareEngines(member)
    local _, engines = Versions(member)
    local _, own = OwnVersions()
    local ids = {}
    for id in pairs(engines) do ids[#ids + 1] = id end
    if #ids == 0 then return nil end
    table.sort(ids, function(a, b) return a > b end) -- WoWSims before MythicSim
    local parts, differs, compared = {}, false, false
    for _, id in ipairs(ids) do
        parts[#parts + 1] = ShortRevision(engines[id])
        if own[id] then
            compared = true
            if ShortRevision(own[id]) ~= ShortRevision(engines[id]) then differs = true end
        end
    end
    return differs, table.concat(parts, " "), compared
end

---Orange when the engines differ from the officer's own: such results may not be comparable.
local function VersionCell(row)
    local differs, text, compared = CompareEngines(row.member)
    if differs == nil then return UI.Color(UI.ORANGE, "unknown") end
    if differs then return UI.Color(UI.ORANGE, "differs") end
    if compared then return "same as yours" end
    return text
end

---One line for the detail text: every version, with a warning when the engines differ from the officer's own.
local function VersionLine(member)
    local version, engines = Versions(member)
    local parts = { "RaidIQ " .. (version or "version unknown") }
    for id, v in pairs(engines) do
        parts[#parts + 1] = ns.EngineName({ id = id }) .. " " .. v
    end
    table.sort(parts)
    local line = "Made with: " .. table.concat(parts, ", ")
    local differs = CompareEngines(member)
    if differs == nil then
        line = line .. ". " .. UI.Color(UI.ORANGE, "Engine versions unknown: figures may not be comparable")
    elseif differs then
        local _, own = OwnVersions()
        local mine = {}
        for id, v in pairs(own) do mine[#mine + 1] = ns.EngineName({ id = id }) .. " " .. ShortRevision(v) end
        table.sort(mine)
        line = line .. ". " .. UI.Color(UI.ORANGE, "DIFFERS from your engines (" .. table.concat(mine, ", ")
            .. "): figures may not be comparable")
    end
    return line
end

-- The Roster page reads the same guild results and compares versions the same way.
UI.ReadGuild, UI.MemberVersions, UI.CompareEngines = ReadGuild, Versions, CompareEngines

local function AgeCell(row)
    local age = UI.Age(row.member.computedAt)
    if not age then return "unknown" end
    age = age:gsub("less than a minute", "1 minute"):gsub(" ago$", "")
    if UI.AgeSeconds(row.member.computedAt) > OLD_SECONDS then return UI.Color(UI.ORANGE, "OLD, " .. age) end
    return age
end

local function DetailText(row)
    local member, entry = row.member, row.entry
    local computed = "Results computed " .. UI.When(member.computedAt)
    if (UI.AgeSeconds(member.computedAt) or 0) > OLD_SECONDS then
        computed = computed .. ", " .. UI.Color(UI.ORANGE, "OLD")
    end
    computed = computed .. ns.DOT .. "Preset: " .. (ns.Text(member.preset) or "unknown")
    if member.status == "partial" then computed = computed .. ns.DOT .. "cross-check not finished" end
    computed = computed .. "\n" .. VersionLine(member)
    local who = UI.Color(UI.GOLD, row.name) .. ns.DOT .. row.class .. ns.DOT
    if not entry then
        return who .. "not simulated\nThis raider's results say nothing about this item, good or bad.\n" .. computed
    end
    local facts = {
        ns.SlotLabel(entry.slot) .. ", replaces " .. (ns.Text(entry.replaces) or "nothing or not given"),
        "Set change: " .. (ns.Text(entry.setChange) or "none"),
    }
    local split = ns.List(entry.setBreak)
    if ns.Number(split.itemAlonePct) and ns.Number(split.costPct) then
        facts[#facts + 1] = ("Item alone %+.2f%%, set cost %+.2f%% (%s)"):format(split.itemAlonePct, split.costPct,
            ns.Text(split.engine) or "engine not given")
    end
    if row.owned then facts[#facts + 1] = "already owns it" end
    return who .. ns.PercentText({ engines = member.engines }, entry.pct) .. ns.DOT .. ns.VerdictText(entry)
        .. "\n" .. table.concat(facts, ns.DOT) .. "\n" .. computed
end

--------------------------------------------------------------------------------
-- Page
--------------------------------------------------------------------------------

UI.pages.loot = function(page)
    local nothing = UI.CreateText(page, UI.PAGE_WIDTH - 40, "normal")
    nothing:SetPoint("TOPLEFT", 0, -36)
    nothing:SetSpacing(3)
    -- The game reads the results file only when the interface loads, so the newest guild download needs a reload.
    local reloadGuild = UI.CreateButton(page, "Reload guild results", 180, function() ReloadUI() end, 20)
    reloadGuild:SetPoint("TOPRIGHT")
    local advice = UI.CreateLine(page, UI.PAGE_WIDTH, 16)
    advice:SetPoint("BOTTOMLEFT")
    advice:SetText("RaidIQ never hands out loot. Percentages are each raider's own simulation against their own gear; "
        .. "officers decide.")

    local body = CreateFrame("Frame", nil, page)
    body:SetPoint("TOPLEFT")
    body:SetPoint("BOTTOMRIGHT", 0, 20)

    local loaded  -- the guild table the page was built from
    local members, engines, itemRows = {}, {}, {}
    local search = ""
    local selected  -- row of the chosen item; it stays chosen while the search hides it
    local sortKey, ascending, sortLabel = "mean", false, nil
    local ApplySearch, ShowRaiders

    local downloaded = UI.CreateLine(body, UI.PAGE_WIDTH - 190, 16)
    downloaded:SetPoint("TOPLEFT")
    local box = UI.CreateSearchBox(body, 240, "Search item by name", function(text)
        search = strtrim(text):lower()
        ApplySearch()
    end)
    box:SetPoint("TOPLEFT", 0, -20)
    local count = UI.CreateLine(body, UI.PAGE_WIDTH - 250, 24)
    count:SetPoint("TOPLEFT", 250, -20)

    -- Items ------------------------------------------------------------------

    local itemGrid = UI.CreateTable(body, {
        width = UI.PAGE_WIDTH,
        rows = ITEM_ROWS,
        onSelect = function(row)
            selected = row
            ShowRaiders()
        end,
    })
    itemGrid:SetPoint("TOPLEFT", 0, -48)
    itemGrid:SetColumns({
        { key = "name", label = "Item", width = 280, text = function(row) return ns.ItemLabel(row.item) end },
        { key = "slot", label = "Slot", width = 170, text = function(row) return row.slotText end },
        { key = "count", label = "Results", width = 290, text = function(row)
            return Plural(row.simulated, "raider") .. " simulated it, " .. Plural(row.upgrades, "upgrade")
        end },
    })
    local noItems = UI.CreateText(itemGrid, UI.PAGE_WIDTH - 60)
    noItems:SetPoint("TOPLEFT", 14, -34)

    function ApplySearch()
        local list = {}
        for _, row in ipairs(itemRows) do
            if row.key:find(search, 1, true) then list[#list + 1] = row end
        end
        count:SetText(("Showing %d of %s"):format(#list, Plural(#itemRows, "item")) .. ns.DOT
            .. "click one to compare it across the raid")
        noItems:SetText(#itemRows == 0 and "The uploaded results list no items."
            or #list == 0 and "No item matches this search." or "")
        itemGrid:SetList(list, true)
    end

    -- Raiders ----------------------------------------------------------------

    local heading = UI.CreateLine(body, UI.PAGE_WIDTH, 16)
    heading:SetPoint("TOPLEFT", 0, -190)
    local detail
    local raiderGrid
    local function ShowDetail(row)
        raiderGrid:Select(row)
        detail:SetText(row and DetailText(row) or UI.Color(UI.GREY, "Click a raider to see the full text here."))
    end
    raiderGrid = UI.CreateTable(body, {
        width = UI.PAGE_WIDTH,
        rows = RAIDER_ROWS,
        rowHeight = RAIDER_ROW_HEIGHT,
        lines = 2,
        onSelect = ShowDetail,
        onHeader = function(column)
            if sortKey == column.key then
                ascending = not ascending
            else
                sortKey, ascending = column.key, column.ascending == true
            end
            sortLabel = column.label
            ShowRaiders()
        end,
    })
    raiderGrid:SetPoint("TOPLEFT", 0, -210)
    local pick = UI.CreateText(raiderGrid, UI.PAGE_WIDTH - 60)
    pick:SetPoint("TOPLEFT", 14, -34)

    local panel = UI.CreatePanel(body)
    panel:SetPoint("BOTTOMLEFT")
    panel:SetSize(UI.PAGE_WIDTH, DETAIL_HEIGHT)
    detail = UI.CreateTextArea(panel, UI.PAGE_WIDTH - 16, DETAIL_HEIGHT - 4)
    detail:SetPoint("TOPLEFT", 8, -2)

    local function DrawHeading()
        if not selected then
            heading:SetText(UI.Color(UI.GOLD, "No item chosen"))
            return
        end
        local order = "best average percent first"
        if sortLabel then order = ("sorted by %s, %s"):format(sortLabel, ascending and "ascending ^" or "descending v") end
        heading:SetText(ns.ItemLabel(selected.item) .. ns.DOT
            .. ("%d of %s simulated it"):format(selected.simulated, Plural(#members, "raider")) .. ns.DOT .. order)
    end

    function ShowRaiders()
        itemGrid:Select(selected)
        DrawHeading()
        pick:SetText(selected and "" or "Click an item above to see every raider's result for it.")
        local rows = selected and BuildRaiders(members, engines, selected) or {}
        SortRaiders(rows, sortKey, ascending)
        raiderGrid:SetSortMark(sortLabel and sortKey, ascending)
        raiderGrid:SetList(rows, true)
        ShowDetail(nil)
    end

    local function BuildColumns()
        local columns = {
            { key = "name", label = "Raider", width = 86, ascending = true, sortable = true,
                text = function(row) return row.name end },
            { key = "class", label = "Class/spec", width = 80, ascending = true, sortable = true,
                text = function(row) return row.class end },
        }
        for i = 1, math.min(#engines, MAX_ENGINE_COLUMNS) do
            local id = engines[i].id
            columns[#columns + 1] = { key = "engine:" .. id, label = engines[i].name, width = 64, sortable = true, right = true,
                text = function(row) return PercentCell(row, id) end }
        end
        local function Split(field)
            return function(row) return row.entry and UI.SetBreakCell(row.entry, field) or DASH_CELL end
        end
        columns[#columns + 1] = { key = "itemAlone", label = "Item alone", width = 70, sortable = true, right = true,
            text = Split("itemAlonePct") }
        columns[#columns + 1] = { key = "setCost", label = "Set cost", width = 58, sortable = true, right = true,
            text = Split("costPct") }
        columns[#columns + 1] = { key = "verdict", label = "Verdict", width = 104, text = VerdictCell }
        columns[#columns + 1] = { key = "age", label = "Age", width = 62, ascending = true, sortable = true, text = AgeCell }
        columns[#columns + 1] = { key = "version", label = "Engines", width = 86, text = VersionCell }
        local used = 30
        for _, column in ipairs(columns) do used = used + column.width end
        columns[#columns + 1] = { key = "note", label = "Note", width = UI.PAGE_WIDTH - used, text = NoteCell }
        raiderGrid:SetColumns(columns)
    end

    -- Data -------------------------------------------------------------------

    ---Read the guild results once; they only change at a reload.
    local function Load(guild)
        loaded = guild
        members = {}
        for _, member in ipairs(ns.List(guild.members)) do
            if type(member) == "table" then members[#members + 1] = member end
        end
        if #members == 0 then return end
        engines = UnionEngines(members)
        itemRows = BuildItems(members, engines)
        BuildColumns()
        ApplySearch()
        ShowRaiders()
    end

    function page:Refresh()
        local guild, problem = ReadGuild()
        if guild and not loaded then Load(guild) end
        if guild and #members == 0 then problem = "No raider has uploaded results yet." end
        body:SetShown(problem == nil)
        nothing:SetText(problem or "")
        if problem then return end
        local when = ns.String(guild.fetchedAt) and UI.When(guild.fetchedAt)
        downloaded:SetText("Last updated: " .. (when or "at an unknown time") .. ", " .. Plural(#members, "raider"))
        self:DrawRows()
    end

    function page:DrawRows()
        if #members == 0 then return end
        itemGrid:Draw()
        raiderGrid:Draw()
        DrawHeading()
    end

    ---Choose an item by id, link or name, for /raidiq loot <item>. Several matches stay in the list to pick from.
    function page:Pick(text)
        if #members == 0 then return end
        text = strtrim(text):lower()
        local id = tonumber(text:match("item:(%d+)") or text:match("^%d+$"))
        local found, matches = nil, 0
        for _, row in ipairs(itemRows) do
            if id then
                if row.item.itemId == id then found = row end
            elseif row.key == text then
                found, matches = row, 1
                break
            elseif row.key:find(text, 1, true) then
                found, matches = row, matches + 1
            end
        end
        if id and not found then
            ns.Print("No raider's results include that item. That does not mean it is no upgrade.")
            return
        end
        if not id and matches ~= 1 then found = nil end
        search = found and found.key or text
        box:SetText(found and found.item.name or text)
        ApplySearch()
        selected = found
        ShowRaiders()
    end
end
