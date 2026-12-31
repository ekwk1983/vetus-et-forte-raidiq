-- The item list with filters, sorting and a detail panel, used by Upgrades, Owned and Sets.

local _, ns = ...
local UI = ns.UI

local BANNER_HEIGHT = 46
local DETAIL_HEIGHT = 158
local ADD_ROW_HEIGHT = 57  -- what the add controls and their explanation push the table down by: exactly three table rows
local MAX_ENGINE_COLUMNS = 3  -- more would leave no room; the detail panel shows every engine

UI.VERDICT_FILTERS = {
    { value = "upgrades",   label = "Upgrades only" },
    { value = "confirmed",  label = "Confirmed upgrades" },
    { value = "uncertain",  label = "Uncertain" },
    { value = "downgrades", label = "Downgrades" },
    { value = "all",        label = "All" },
}

local UNCERTAIN = { conflicting = true, insufficient_confidence = true, negligible = true }

local VERDICT_TESTS = {
    upgrades = function(item) return item.direction == "upgrade" end,
    confirmed = function(item) return item.verdict == "confirmed_upgrade" end,
    uncertain = function(item)
        return UNCERTAIN[item.verdict] or item.direction == "unclear" or item.direction == "negligible"
    end,
    downgrades = function(item) return item.direction == "downgrade" end,
    all = function() return true end,
}

---A valid key of VERDICT_FILTERS.
function UI.VerdictFilter(value)
    return VERDICT_TESTS[value] and value or "upgrades"
end

--------------------------------------------------------------------------------
-- Figures of one item
--------------------------------------------------------------------------------

---Average percent over the engines that simulated the item, or nil.
function UI.MeanPercent(item, engines)
    local sum, count = 0, 0
    for _, engine in ipairs(engines) do
        local value = ns.Number(ns.List(item.pct)[engine.id])
        if value then sum, count = sum + value, count + 1 end
    end
    return count > 0 and sum / count or nil
end

function UI.PercentCell(item, engineId)
    local value = ns.Number(ns.List(item.pct)[engineId])
    if not value then return "no figure" end
    -- Green for a gain, red for a loss; the sign says the same in words.
    return UI.Color(value > 0 and UI.GREEN or value < 0 and UI.RED or UI.GREY, ("%+.2f%%"):format(value))
end

---Whether the results class the item as Personal BiS. Older files only have the words.
function UI.IsPersonalBis(item)
    for _, id in ipairs(ns.List(item.classIds)) do
        if id == "personal_bis" then return true end
    end
    for _, class in ipairs(ns.List(item.classes)) do
        if class == "Personal BiS" then return true end
    end
    return false
end

local function EngineLine(item, engine)
    local percent = ns.Number(ns.List(item.pct)[engine.id])
    if not percent then return engine.name .. ": not simulated in this engine" end
    local err, dps = ns.Number(ns.List(item.err)[engine.id]), ns.Number(ns.List(item.dps)[engine.id])
    return ("%s: %+.2f%%%s%s"):format(engine.name, percent,
        err and (" \194\177 %.2f"):format(err) or " (error not given)",
        dps and (", %+.1f DPS"):format(dps) or "")
end

local function FactsText(item, engines)
    local level = ns.Number(item.itemLevel)
    local replaces = ns.Text(item.replaces)
    local lines = {
        ns.ItemLabel(item),
        "Slot: " .. ns.SlotLabel(item.slot) .. ns.DOT .. "Item level: " .. (level and ("%.0f"):format(level) or "not given"),
        replaces and ("Replaces: " .. replaces) or "Replaces: nothing, the slot was empty",
    }
    for _, engine in ipairs(engines) do lines[#lines + 1] = EngineLine(item, engine) end
    lines[#lines + 1] = "Verdict: " .. ns.VerdictText(item)
    lines[#lines + 1] = "Owned: " .. (item.owned == true and "yes, in your bags or bank" or "no, not in the bags or bank that were read")
    return table.concat(lines, "\n")
end

local function ReasonText(item)
    local classes = {}
    for _, class in ipairs(ns.List(item.classes)) do classes[#classes + 1] = ns.Text(class) end
    return table.concat({
        "Classed as: " .. (#classes > 0 and table.concat(classes, ", ") or "nothing"),
        "Set change: " .. (ns.Text(item.setChange) or "none"),
        UI.SetBreakLine(item),
        "Enchant: " .. (ns.Text(item.enchantNote) or "no note"),
        "Source: " .. (ns.Text(item.source) or "not given"),
        "",
        ns.Text(item.explanation) or "The results give no explanation.",
    }, "\n")
end

--------------------------------------------------------------------------------
-- Sorting
--------------------------------------------------------------------------------

local SLOT_ORDER = {}
for i, slot in ipairs(ns.SLOTS) do SLOT_ORDER[slot.key] = i end

-- Best news first.
local VERDICT_ORDER = {
    confirmed_upgrade = 1, single_engine = 2, conflicting = 3, insufficient_confidence = 4, negligible = 5,
    confirmed_downgrade = 7, unsupported_mechanic = 8, not_simulated = 9,
}

local function VerdictOrder(item)
    if item.verdict == "single_engine" and item.direction ~= "upgrade" then return 6 end
    return VERDICT_ORDER[item.verdict] or 10
end

---Sort rows by a key of their `sort` table. Rows without a value come last in both directions, and equal rows
---keep the order of the file.
local function SortRows(rows, key, ascending)
    table.sort(rows, function(a, b)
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
-- Items the player added
--------------------------------------------------------------------------------

local ADDED_WIDTH, ADDED_ROWS, ADDED_ROW_HEIGHT = 720, 14, 24
local ADDED_TOP, ADDED_BOTTOM = 34, 38  -- room for the title and for the Close button

---The pop-up list of added items, each with its latest result and a Remove button. A click beside it closes it.
local function CreateAddedPanel(body, y)
    local catcher = CreateFrame("Button", nil, body)
    catcher:SetAllPoints(UI.window)
    catcher:SetFrameStrata("FULLSCREEN_DIALOG")
    catcher:SetFrameLevel(10)
    catcher:Hide()

    local panel = UI.CreatePanel(body)
    panel:Hide()
    panel:SetFrameStrata("FULLSCREEN_DIALOG")
    panel:SetFrameLevel(20)
    panel:EnableMouse(true)
    panel:SetPoint("TOPLEFT", (UI.PAGE_WIDTH - ADDED_WIDTH) / 2, -y)
    panel:SetSize(ADDED_WIDTH, ADDED_TOP + ADDED_ROWS * ADDED_ROW_HEIGHT + ADDED_BOTTOM)
    catcher:SetScript("OnClick", function() panel:Hide() end)
    -- Also runs when the page or the window is hidden, so the list is closed when they come back.
    panel:SetScript("OnHide", function()
        panel:Hide()
        catcher:Hide()
    end)

    local title = UI.CreateLine(panel, 300, 20, "normal")
    title:SetPoint("TOPLEFT", 12, -8)
    title:SetText(UI.Color(UI.GOLD, "Items you added"))
    local empty = UI.CreateText(panel, ADDED_WIDTH - 40, "normal")
    empty:SetPoint("TOPLEFT", 12, -ADDED_TOP - 6)
    local note = UI.CreateLine(panel, ADDED_WIDTH - 120, 22)
    note:SetPoint("BOTTOMLEFT", 12, 8)
    note:SetText(UI.Color(UI.GREY, "An item you remove leaves the results after the next /reload and companion run."))
    UI.CreateButton(panel, "Close", 80, function() panel:Hide() end, 22):SetPoint("BOTTOMRIGHT", -8, 8)

    local lines, offset, rows = {}, 0, {}
    local function Draw()
        for i, row in ipairs(rows) do
            local line = lines[offset + i]
            row.line = line
            row:SetShown(line ~= nil)
            if line then
                row.name:SetText(line.label)
                row.state:SetText(line.state)
            end
        end
    end
    local width = ADDED_WIDTH - 32
    for i = 1, ADDED_ROWS do
        local row = CreateFrame("Frame", nil, panel)
        row:SetSize(width, ADDED_ROW_HEIGHT)
        row:SetPoint("TOPLEFT", 8, -ADDED_TOP - (i - 1) * ADDED_ROW_HEIGHT)
        row.name = UI.CreateLine(row, 230, ADDED_ROW_HEIGHT)
        row.name:SetPoint("LEFT", 4, 0)
        row.state = UI.CreateLine(row, width - 320, ADDED_ROW_HEIGHT)
        row.state:SetPoint("LEFT", 242, 0)
        UI.CreateButton(row, "Remove", 68, function() ns.WatchRemove(tostring(row.line.id)) end, 20):SetPoint("RIGHT", -2, 0)
        -- A long name or reason is cut off on the line; the tooltip has all of it.
        row:EnableMouse(true)
        row:SetScript("OnEnter", function()
            GameTooltip:SetOwner(row, "ANCHOR_RIGHT")
            GameTooltip:SetText(row.line.label)
            GameTooltip:AddLine(row.line.state, 1, 1, 1, true)
            GameTooltip:Show()
        end)
        row:SetScript("OnLeave", function() GameTooltip:Hide() end)
        rows[i] = row
    end

    local bar = UI.CreateScrollBar(panel, function(position)
        offset = position
        Draw()
    end)
    bar:SetPoint("TOPRIGHT", -6, -ADDED_TOP)
    bar:SetPoint("BOTTOMRIGHT", -6, ADDED_BOTTOM)
    panel:EnableMouseWheel(true)
    panel:SetScript("OnMouseWheel", function(_, delta)
        if bar:IsShown() then bar:SetValue(offset - delta * 3) end
    end)

    ---Read the list again and keep the scroll position.
    function panel:Update()
        lines = ns.WatchLines()
        empty:SetText(#lines > 0 and "" or "You have added no items.\n\nTo add one, close this list and paste a Wowhead address, "
            .. "an item number or a name into the box above the table. Then press Add item.")
        bar:SetRange(math.max(0, #lines - ADDED_ROWS), offset)
        Draw()
    end

    function panel:Open()
        offset = 0
        self:Update()
        catcher:Show()
        self:Show()
    end
    return panel
end

local ADD_HELP = 'Item: click the box, then shift-click an item. Or type the number after "item=" in its Wowhead address, or paste the whole address.\n'
    .. 'Affix / bonus number (optional): for a random affix like "of Shadow Wrath". It is the number after "bonus=" in the Wowhead address.\n'
    .. "Leave it empty for an item without an affix. Also leave it empty after a shift-click or a full address: those already carry the affix."

---Put the link of a shift-clicked item into the box while the player is typing in it. The client itself only
---puts links into chat boxes.
local function TakeItemLinks(box)
    local function OnLink(link)
        link = ns.String(link)
        if link and box:IsVisible() and box:HasFocus() then box:SetText(link) end
    end
    -- Newer clients moved the function into ChatFrameUtil; where both exist the second call changes nothing.
    if type(ChatEdit_InsertLink) == "function" then hooksecurefunc("ChatEdit_InsertLink", OnLink) end
    if type(ChatFrameUtil) == "table" and type(ChatFrameUtil.InsertLink) == "function" then
        hooksecurefunc(ChatFrameUtil, "InsertLink", OnLink)
    end
end

---The boxes to add an item, how to use them, and the button that opens the list of added items.
---@return table added added:Update() reads the list again
local function CreateAddRow(body, y)
    local addBox, affixBox
    local function Add()
        local text = strtrim(addBox:GetText() or "")
        if text == "" then return end
        if not ns.WatchAdd(text, affixBox:GetText()) then return end  -- the text stays, to be corrected
        for _, box in ipairs({ addBox, affixBox }) do
            box:SetText("")
            box:ClearFocus()
        end
    end
    addBox = UI.CreateSearchBox(body, 336, "Add an item: paste a Wowhead address, number or name", function() end)
    addBox:SetHeight(18)
    addBox:SetMaxLetters(300)
    addBox:SetPoint("TOPLEFT", 0, -y)
    addBox:SetScript("OnEnterPressed", Add)
    TakeItemLinks(addBox)
    affixBox = UI.CreateSearchBox(body, 190, "Affix / bonus number (optional)", function() end)
    affixBox:SetHeight(18)
    affixBox:SetPoint("LEFT", addBox, "RIGHT", 6, 0)
    affixBox:SetScript("OnEnterPressed", Add)
    local addButton = UI.CreateButton(body, "Add item", 76, Add, 18)
    addButton:SetPoint("LEFT", affixBox, "RIGHT", 6, 0)
    local help = UI.CreateText(body, UI.PAGE_WIDTH)
    help:SetPoint("TOPLEFT", 0, -y - 21)
    help:SetHeight(37)
    help:SetText(UI.Color(UI.GREY, ADD_HELP))

    local panel = CreateAddedPanel(body, y + 21)
    local listButton = UI.CreateButton(body, "", 150, function() panel:Open() end, 18)
    listButton:SetPoint("LEFT", addButton, "RIGHT", 6, 0)

    local added = {}
    function added:Update()
        listButton.label:SetText(("Items you added (%d)"):format(#ns.Watchlist()))
        if panel:IsShown() then panel:Update() end
    end
    return added
end

--------------------------------------------------------------------------------
-- Page
--------------------------------------------------------------------------------

---@param options table
---  include function(item): which results belong on the page
---  verdict function(): the verdict filter to start with
---  zone, owned boolean: show these filters
---  add boolean: show the boxes to add items and the button to list and remove the added ones
---  lastColumn "source" or "setChange"
---  group function(item): number of the group the item belongs to; groups: their headings
---  intro function(state, count, upgrades): text above the filters; introHeight: its height
---  empty string: shown when no result belongs on the page
function UI.CreateItemPage(page, options)
    local banner = UI.CreateText(page, UI.PAGE_WIDTH)
    banner:SetPoint("TOPLEFT")
    banner:SetHeight(BANNER_HEIGHT - 4)
    local nothing = UI.CreateText(page, UI.PAGE_WIDTH - 40, "normal")
    nothing:SetPoint("TOPLEFT", 0, -10)

    local body = CreateFrame("Frame", nil, page)
    body:SetPoint("TOPLEFT", 0, -BANNER_HEIGHT)
    body:SetPoint("BOTTOMRIGHT")

    local introHeight = options.introHeight or 0
    local intro
    if introHeight > 0 then
        intro = UI.CreateText(body, UI.PAGE_WIDTH)
        intro:SetPoint("TOPLEFT")
        intro:SetHeight(introHeight - 4)
    end

    local rows = {}     -- every row that belongs on the page
    local engines, zones, slots = {}, {}, {}
    local filters = { slot = "all", zone = "all", verdict = UI.VerdictFilter(options.verdict()), owned = false, search = "" }
    local sortKey, ascending, sortLabel = "mean", false, nil
    local grid, count, facts, reason
    local Apply

    -- Filters ----------------------------------------------------------------

    local previous
    local function Place(control)
        if previous then
            control:SetPoint("LEFT", previous, "RIGHT", 6, 0)
        else
            control:SetPoint("TOPLEFT", 0, -introHeight)
        end
        previous = control
        return control
    end

    local function SlotOptions()
        local list = { { value = "all", label = "All" } }
        for _, slot in ipairs(slots) do list[#list + 1] = { value = slot, label = ns.SlotLabel(slot) } end
        return list
    end
    local function ZoneOptions()
        local list = { { value = "all", label = "All" } }
        for _, zone in ipairs(zones) do list[#list + 1] = { value = zone, label = ns.Shown(zone) } end
        if #zones == 0 then list[2] = { value = "none", label = "(this file names no zones)" } end
        return list
    end

    local slotMenu, zoneMenu
    slotMenu = Place(UI.CreateDropdown(body, 126, "Slot", SlotOptions, function(value)
        filters.slot = value
        Apply(true)
    end))
    local verdictMenu = Place(UI.CreateDropdown(body, 182, "Verdict", function() return UI.VERDICT_FILTERS end, function(value)
        filters.verdict = value
        Apply(true)
    end))
    if options.zone then
        zoneMenu = Place(UI.CreateDropdown(body, 180, "Zone", ZoneOptions, function(value)
            if value == "none" then
                value = "all"
                zoneMenu:SetValue(value)
            end
            filters.zone = value
            Apply(true)
        end))
    end
    if options.owned then
        Place(UI.CreateToggle(body, "Owned only", 98, function(on)
            filters.owned = on
            Apply(true)
        end))
    end
    Place(UI.CreateSearchBox(body, 156, "Search by name", function(text)
        filters.search = strtrim(text):lower()
        Apply(true)
    end))

    -- Count line and table ---------------------------------------------------

    local addHeight = options.add and ADD_ROW_HEIGHT or 0
    count = UI.CreateLine(body, UI.PAGE_WIDTH - 100, 18)
    count:SetPoint("TOPLEFT", 0, -introHeight - 28 - addHeight)
    local best = UI.CreateButton(body, "Best first", 80, function()
        sortKey, ascending, sortLabel = "mean", false, nil
        Apply(true)
    end, 18)
    best:SetPoint("TOPRIGHT", 0, -introHeight - 28 - addHeight)
    local added = options.add and CreateAddRow(body, introHeight + 26)

    local top = introHeight + 49 + addHeight
    local space = UI.PAGE_HEIGHT - BANNER_HEIGHT - top - DETAIL_HEIGHT - 6
    local rowCount = math.floor((space - UI.TableHeight(0)) / 19)
    local function ShowDetail(row)
        grid:Select(row)
        if row then
            facts:SetText(FactsText(row.item, engines))
            reason:SetText(ReasonText(row.item))
        else
            facts:SetText(UI.Color(UI.GREY, "Click an item to see its details here.\nShift-click puts its link into an open chat box."))
            reason:SetText("")
        end
    end
    grid = UI.CreateTable(body, {
        width = UI.PAGE_WIDTH,
        rows = rowCount,
        onSelect = ShowDetail,
        onHeader = function(column)
            if sortKey == column.key then
                ascending = not ascending
            else
                sortKey, ascending = column.key, column.ascending == true
            end
            sortLabel = column.label
            Apply(true)
        end,
    })
    grid:SetPoint("TOPLEFT", 0, -top)
    local none = UI.CreateText(grid, UI.PAGE_WIDTH - 60)
    none:SetPoint("TOPLEFT", 14, -34)

    local detail = UI.CreatePanel(body)
    detail:SetPoint("BOTTOMLEFT")
    detail:SetSize(UI.PAGE_WIDTH, DETAIL_HEIGHT)
    facts = UI.CreateTextArea(detail, 330, DETAIL_HEIGHT - 12)
    facts:SetPoint("TOPLEFT", 8, -6)
    reason = UI.CreateTextArea(detail, UI.PAGE_WIDTH - 356, DETAIL_HEIGHT - 12)
    reason:SetPoint("TOPRIGHT", -8, -6)

    -- Data -------------------------------------------------------------------

    local function Matches(item)
        if filters.slot ~= "all" and item.slot ~= filters.slot then return false end
        if not VERDICT_TESTS[filters.verdict](item) then return false end
        if filters.owned and item.owned ~= true then return false end
        if filters.zone ~= "all" then
            local found = false
            for _, zone in ipairs(ns.List(item.zones)) do found = found or zone == filters.zone end
            if not found then return false end
        end
        if filters.search ~= "" then
            local name = ns.String(item.name) or ""
            if not name:lower():find(filters.search, 1, true) then return false end
        end
        return true
    end

    ---Filter and sort. Runs on a click or a key in the search box, never while scrolling.
    function Apply(toTop)
        if not page.entry then return end
        local shown = {}
        for _, row in ipairs(rows) do
            if Matches(row.item) then shown[#shown + 1] = row end
        end
        SortRows(shown, sortKey, ascending)

        local list = shown
        if options.group then
            list = {}
            local buckets = {}
            for i = 1, #options.groups do buckets[i] = {} end
            for _, row in ipairs(shown) do
                local bucket = buckets[options.group(row.item)]
                bucket[#bucket + 1] = row
            end
            for i, label in ipairs(options.groups) do
                if #buckets[i] > 0 then
                    list[#list + 1] = { group = ("%s (%d)"):format(label, #buckets[i]) }
                    for _, row in ipairs(buckets[i]) do list[#list + 1] = row end
                end
            end
        end

        local order = "best average percent first"
        if sortLabel then order = ("sorted by %s, %s"):format(sortLabel, ascending and "ascending ^" or "descending v") end
        count:SetText(("Showing %d of %d"):format(#shown, #rows) .. ns.DOT .. order)
        grid:SetSortMark(sortLabel and sortKey, ascending)

        if #rows == 0 then
            none:SetText(options.empty)
        elseif #shown == 0 then
            none:SetText(("No item matches these filters. %d %s hidden; set Verdict to All and the other filters to All to see everything.")
                :format(#rows, #rows == 1 and "item is" or "items are"))
        else
            none:SetText("")
        end

        -- Keep the selection only while its row is still in the list.
        local selected
        for _, row in ipairs(shown) do
            if row == grid.selected then selected = row end
        end
        if selected ~= grid.selected then ShowDetail(selected) end
        grid:SetList(list, toTop)
    end

    local function BuildColumns()
        local isSet = options.lastColumn == "setChange"
        local columns = {
            { key = "name", label = "Item", width = isSet and 170 or 140, ascending = true, sortable = true,
                text = function(row) return ns.ItemLabel(row.item) end },
        }
        -- The set change needs the room more than the item level, which the detail panel has too.
        if not isSet then
            columns[2] = { key = "level", label = "iLvl", width = 34, sortable = true,
                text = function(row) return row.sort.level and ("%.0f"):format(row.sort.level) or "-" end }
        end
        columns[#columns + 1] = { key = "slot", label = "Slot", width = isSet and 62 or 58, ascending = true, sortable = true,
            text = function(row) return ns.SlotLabel(row.item.slot) end }
        for i = 1, math.min(#engines, MAX_ENGINE_COLUMNS) do
            local id = engines[i].id
            columns[#columns + 1] = { key = "engine:" .. id, label = engines[i].name, width = 68, sortable = true, right = true,
                text = function(row) return UI.PercentCell(row.item, id) end }
        end
        -- A result that breaks a set is two things at once; these two columns pull them apart.
        columns[#columns + 1] = { key = "itemAlone", label = "Item alone", width = 64, sortable = true, right = true,
            text = function(row) return UI.SetBreakCell(row.item, "itemAlonePct") end }
        columns[#columns + 1] = { key = "setCost", label = "Set cost", width = 58, sortable = true, right = true,
            text = function(row) return UI.SetBreakCell(row.item, "costPct") end }
        columns[#columns + 1] = { key = "verdict", label = "Verdict", width = isSet and 110 or 170, ascending = true, sortable = true,
            text = function(row) return ns.VerdictText(row.item, isSet) end }
        local used = 30
        for _, column in ipairs(columns) do used = used + column.width end
        -- Every item page ends with the set change, because a lost bonus is what a bare percentage hides.
        -- Where an item comes from is in the detail panel and the zone filter.
        columns[#columns + 1] = { key = "last", label = isSet and "Set change" or "Set bonus", width = UI.PAGE_WIDTH - used,
            ascending = true, sortable = true,
            text = function(row)
                if isSet then return ns.Text(row.item.setChange) or "not given" end
                return UI.SetCell(row.item, true)
            end }
        grid:SetColumns(columns)
    end

    ---Read the results once; they only change at a reload.
    local function Load(entry)
        engines = UI.Engines(entry)
        rows, zones, slots = {}, {}, {}
        local seenZone, seenSlot = {}, {}
        for index, item in ipairs(ns.ResultItems(entry)) do
            if options.include(item) then
                local name = ns.String(item.name)
                local sort = {
                    name = name and name:lower(),
                    level = ns.Number(item.itemLevel),
                    slot = SLOT_ORDER[item.slot],
                    verdict = VerdictOrder(item),
                    mean = UI.MeanPercent(item, engines),
                    last = ns.String(item.setChange),
                    itemAlone = type(item.setBreak) == "table" and ns.Number(item.setBreak.itemAlonePct) or nil,
                    setCost = type(item.setBreak) == "table" and ns.Number(item.setBreak.costPct) or nil,
                }
                for _, engine in ipairs(engines) do sort["engine:" .. engine.id] = ns.Number(ns.List(item.pct)[engine.id]) end
                rows[#rows + 1] = { item = item, index = index, sort = sort }
                for _, zone in ipairs(ns.List(item.zones)) do
                    if ns.String(zone) and not seenZone[zone] then
                        seenZone[zone] = true
                        zones[#zones + 1] = zone
                    end
                end
                if sort.slot then seenSlot[item.slot] = true end
            end
        end
        table.sort(zones)
        for _, slot in ipairs(ns.SLOTS) do
            if seenSlot[slot.key] then slots[#slots + 1] = slot.key end
        end
        if not page.entry then BuildColumns() end
        page.entry = entry
        slotMenu:SetValue(filters.slot)
        verdictMenu:SetValue(filters.verdict)
        if zoneMenu then zoneMenu:SetValue(filters.zone) end
        ShowDetail(nil)
    end

    function page:Refresh(state)
        banner:SetShown(state.usable == true)
        body:SetShown(state.usable == true)
        nothing:SetText(state.usable and "" or UI.NothingText(state))
        if not state.usable then return end
        banner:SetText(UI.BannerText(state))
        if self.entry ~= state.entry then Load(state.entry) end
        if intro then
            local upgrades = 0
            for _, row in ipairs(rows) do
                if row.item.direction == "upgrade" then upgrades = upgrades + 1 end
            end
            intro:SetText(options.intro(state, #rows, upgrades))
        end
        if added then added:Update() end
        Apply(false)
    end

    function page:DrawRows()
        grid:Draw()
        if added then added:Update() end
    end

    function page:SetVerdictFilter(value)
        filters.verdict = UI.VerdictFilter(value)
        verdictMenu:SetValue(filters.verdict)
        Apply(true)
    end
end

--------------------------------------------------------------------------------
-- The three pages
--------------------------------------------------------------------------------

UI.pages.upgrades = function(page)
    UI.CreateItemPage(page, {
        include = function() return true end,
        verdict = function() return ns.db.settings.upgradesFilter end,
        zone = true,
        owned = true,
        add = true,
        lastColumn = "source",
        empty = "The results list no items. Nothing the companion looked at could be simulated for this character.",
    })
end

UI.pages.owned = function(page)
    UI.CreateItemPage(page, {
        include = function(item) return item.owned == true end,
        verdict = function() return "all" end,
        lastColumn = "source",
        introHeight = 32,
        intro = function(state, count, upgrades)
            local bank = state.record.bank
            local scanned = type(bank) == "table" and ns.String(bank.scannedAt)
            return ("Items you have in your bags or bank but do not wear: %d simulated, %d %s now."):format(count, upgrades,
                    upgrades == 1 and "is an upgrade" or "are upgrades")
                .. "\nBank: " .. (scanned and ("last read " .. UI.When(scanned))
                    or "not read yet. Bank items appear after you have opened your bank once.")
        end,
        empty = "No simulated item is in your bags or bank.\n\nBank items appear after you have opened your bank once. "
            .. "Then take a snapshot and type /reload. Items you already wear are not listed.",
    })
end

local LOSES, GAINS, SWAPS, OTHER = 1, 2, 3, 4

UI.pages.sets = function(page)
    UI.CreateItemPage(page, {
        include = function(item) return ns.String(item.setChange) ~= nil end,
        verdict = function() return "all" end,
        lastColumn = "setChange",
        introHeight = 44,
        intro = function(state)
            return UI.Color(UI.GOLD, "Sets worn when the results were computed: ") .. table.concat(UI.SetLines(state.entry), "; ")
                .. "\nThe percentages already include the set change: the whole loadout was simulated."
        end,
        groups = { "Would lose a bonus", "Would gain a bonus", "Would lose one bonus and gain another", "Other set change" },
        group = function(item)
            local text = item.setChange:lower()
            local loses, gains = text:find("loses", 1, true), text:find("gains", 1, true)
            if loses and gains then return SWAPS end
            return loses and LOSES or gains and GAINS or OTHER
        end,
        empty = "No simulated item changes how many pieces of a set you wear.",
    })
end
