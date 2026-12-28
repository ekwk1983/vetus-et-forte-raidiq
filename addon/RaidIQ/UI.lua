-- Main window: overview, export, results and settings. Plain frames, no libraries.

local _, ns = ...

local WIDTH, HEIGHT = 640, 460
local CONTENT_WIDTH = WIDTH - 70

local window
local pages = {}      -- [page] = frame with an optional Refresh method
local navButtons = {}
local currentPage

local PAGES = {
    { key = "overview", label = "Overview" },
    { key = "export",   label = "Export" },
    { key = "bis",      label = "Personal BiS" },
    { key = "upgrades", label = "Upgrades" },
    { key = "loot",     label = "Loot" },
    { key = "settings", label = "Settings" },
}

local EXPORTS = { "raidiq", "wowsims", "mythicsim" }

--------------------------------------------------------------------------------
-- Widgets
--------------------------------------------------------------------------------

local function CreateButton(parent, text, width, onClick)
    local button = CreateFrame("Button", nil, parent, "UIPanelButtonTemplate")
    button:SetSize(width, 24)
    button:SetText(text)
    button:SetScript("OnClick", onClick)
    return button
end

local function CreateText(parent, font, width)
    local text = parent:CreateFontString(nil, "OVERLAY", font or "GameFontHighlight")
    text:SetWidth(width or CONTENT_WIDTH)
    text:SetJustifyH("LEFT")
    text:SetJustifyV("TOP")
    return text
end

local function CreatePage(key)
    local page = CreateFrame("Frame", nil, window)
    page:SetPoint("TOPLEFT", 16, -70)
    page:SetPoint("BOTTOMRIGHT", -16, 16)
    page:Hide()
    pages[key] = page
    return page
end

local Shown = ns.Shown

--------------------------------------------------------------------------------
-- Overview
--------------------------------------------------------------------------------

local function CreateOverview()
    local page = CreatePage("overview")
    local text = CreateText(page)
    text:SetPoint("TOPLEFT")

    local sync = CreateButton(page, "Take snapshot", 140, function() ns.Sync() end)
    sync:SetPoint("BOTTOMLEFT")
    local reload = CreateButton(page, "Reload UI", 140, function() ReloadUI() end)
    reload:SetPoint("LEFT", sync, "RIGHT", 8, 0)

    function page:Refresh()
        local record = ns.CharacterRecord()
        local lines = {}
        if record.snapshotAt then
            lines[#lines + 1] = ("Character: %s (%s)"):format(Shown(record.name), Shown(record.realm))
            lines[#lines + 1] = "Last snapshot: " .. Shown(record.snapshotAt)
        else
            lines[#lines + 1] = "No snapshot of this character yet."
        end
        if type(record.bank) == "table" and record.bank.scannedAt then
            lines[#lines + 1] = "Bank last scanned: " .. Shown(record.bank.scannedAt)
        else
            lines[#lines + 1] = "Bank: not scanned yet. Open your bank once to include it."
        end
        lines[#lines + 1] = ""
        lines[#lines + 1] = "Snapshots reach the companion app only after the game writes its saved data, "
            .. "which happens at a /reload or a logout. Take a snapshot, then press Reload UI."
        lines[#lines + 1] = ""
        lines[#lines + 1] = "Without the companion app: open Export, press Ctrl+C and paste the text into the website."
        text:SetText(table.concat(lines, "\n"))
    end
end

--------------------------------------------------------------------------------
-- Export
--------------------------------------------------------------------------------

local function CreateExport()
    local page = CreatePage("export")
    local selected = "raidiq"
    local output = ""
    local tabs = {}

    local note = CreateText(page, "GameFontHighlightSmall")
    note:SetPoint("TOPLEFT", 0, -32)
    note:SetHeight(28)

    local scroll = CreateFrame("ScrollFrame", "RaidIQExportScroll", page, "UIPanelScrollFrameTemplate")
    scroll:SetPoint("TOPLEFT", 0, -64)
    scroll:SetPoint("BOTTOMRIGHT", -26, 32)

    local box = CreateFrame("EditBox", nil, scroll)
    box:SetMultiLine(true)
    box:SetAutoFocus(false)
    box:SetMaxLetters(0)
    box:SetFontObject(ChatFontNormal)
    box:SetWidth(CONTENT_WIDTH)
    scroll:SetScrollChild(box)
    box:SetScript("OnEscapePressed", function(self) self:ClearFocus() end)
    box:SetScript("OnEditFocusGained", function(self) self:HighlightText() end)
    -- Read only: put the export back when someone types into it.
    box:SetScript("OnTextChanged", function(self, userInput)
        if userInput and self:GetText() ~= output then
            self:SetText(output)
            self:HighlightText()
        end
    end)
    -- Clicking the empty area below the text also selects it.
    scroll:EnableMouse(true)
    scroll:SetScript("OnMouseDown", function() box:SetFocus() end)

    local hint = CreateText(page, "GameFontNormalSmall", 360)
    hint:SetPoint("BOTTOMLEFT", 0, 6)
    hint:SetText("Press Ctrl+C to copy the selected text.")

    local function SelectAll()
        box:SetFocus()
        box:HighlightText()
    end
    local selectButton = CreateButton(page, "Select all", 100, SelectAll)
    selectButton:SetPoint("BOTTOMRIGHT")

    local function Generate()
        local adapter = ns.Adapters[selected]
        for key, tab in pairs(tabs) do
            if key == selected then tab:LockHighlight() else tab:UnlockHighlight() end
        end
        note:SetText(adapter.note)

        if InCombatLockdown() then
            output = ""
            box:SetText("")
            box:ClearFocus()
            note:SetText("You are in combat. Open the export again when combat ends.")
            return
        end
        local ok, result = pcall(function() return adapter.Export((ns.BuildSnapshot())) end)
        if not ok then
            output = ""
            box:SetText("")
            box:ClearFocus()
            note:SetText("The export failed: " .. Shown(result))
            return
        end
        output = result
        box:SetText(output)
        scroll:SetVerticalScroll(0)
        SelectAll()
    end

    local previous
    for _, key in ipairs(EXPORTS) do
        local tab = CreateButton(page, ns.Adapters[key].label, 110, function()
            selected = key
            Generate()
        end)
        if previous then
            tab:SetPoint("LEFT", previous, "RIGHT", 6, 0)
        else
            tab:SetPoint("TOPLEFT")
        end
        tabs[key] = tab
        previous = tab
    end

    page.OnOpen = Generate
end

--------------------------------------------------------------------------------
-- Results
--------------------------------------------------------------------------------

local ROW_HEIGHT = 62
-- Enough to fill the window and one more; the same frames are reused while scrolling.
local ROW_COUNT = math.ceil(HEIGHT / ROW_HEIGHT) + 1

local NO_RESULTS = "No results yet. Run /raidiq sync, reload, and keep the RaidIQ companion running. "
    .. "Reload again when it says results are ready."

local STATUS_TEXT = {
    complete = "The simulation is complete.",
    partial = "The first engine has finished. The cross-check is still running.",
    unsupported = "This class and spec has no simulation template yet.",
    error = "The simulation failed.",
}

local function ShowRowTooltip(row)
    if not row.item then return end
    local itemId = row.item.itemId
    GameTooltip:SetOwner(row, "ANCHOR_RIGHT")
    local shown = type(GameTooltip.SetItemByID) == "function"
        and pcall(GameTooltip.SetItemByID, GameTooltip, itemId)
    if not shown then ns.Try(GameTooltip.SetHyperlink, GameTooltip, "item:" .. itemId) end
    local explanation = ns.Text(row.item.explanation)
    if explanation then GameTooltip:AddLine(explanation, 1, 0.82, 0, true) end
    GameTooltip:Show()
end

local function CreateRow(parent)
    local row = CreateFrame("Frame", nil, parent)
    row:SetSize(CONTENT_WIDTH, ROW_HEIGHT)
    row:EnableMouse(true)
    row:SetScript("OnEnter", ShowRowTooltip)
    row:SetScript("OnLeave", function() GameTooltip:Hide() end)
    local highlight = row:CreateTexture(nil, "HIGHLIGHT")
    highlight:SetAllPoints()
    highlight:SetColorTexture(1, 1, 1, 0.06)

    row.lines = {}
    local y = -3
    for i = 1, 4 do
        local line = CreateText(row, i == 1 and "GameFontHighlight" or "GameFontHighlightSmall")
        line:SetWordWrap(false)
        line:SetHeight(i == 1 and 15 or 13)
        line:SetPoint("TOPLEFT", 0, y)
        y = y - (i == 1 and 15 or 13)
        row.lines[i] = line
    end
    row:Hide()
    return row
end

local function FillRow(row, entry, item)
    row.item = item
    row.lines[1]:SetText(ns.ItemLabel(item) .. "  (" .. ns.SlotLabel(item.slot) .. ")")
    row.lines[2]:SetText(ns.ResultLine(entry, item))

    local replaces, source = ns.Text(item.replaces), ns.Text(item.source)
    local where = { replaces and ("Replaces " .. replaces) or "Fills an empty slot" }
    if source then where[#where + 1] = "From: " .. source end
    if item.owned == true then where[#where + 1] = "In your bags or bank" end
    row.lines[3]:SetText(table.concat(where, ns.DOT))

    local classes, extra = {}, {}
    for _, class in ipairs(ns.List(item.classes)) do classes[#classes + 1] = ns.Text(class) end
    if #classes > 0 then extra[1] = table.concat(classes, ", ") end
    local setChange = ns.Text(item.setChange)
    if setChange then extra[#extra + 1] = "Set change: " .. setChange end
    row.lines[4]:SetText(table.concat(extra, ns.DOT))
end

local function HeaderText(title, entry)
    local name, realm = ns.Text(entry.name) or "This character", ns.Text(entry.realm)
    if realm then name = name .. " (" .. realm .. ")" end
    local lines = {
        "|cffffd100" .. title .. "|r" .. ns.DASH .. name,
        "Computed: " .. (ns.Text(entry.computedAt) or "unknown time")
            .. ns.DOT .. "Preset: " .. (ns.Text(entry.preset) or "unknown"),
    }

    local engines = {}
    for _, engine in ipairs(ns.List(entry.engines)) do
        if type(engine) == "table" then
            local text = ns.EngineName(engine)
            local dps, iterations = ns.Number(engine.baselineDps), ns.Number(engine.iterations)
            text = text .. (dps and (" %.1f DPS"):format(dps) or " baseline unknown")
            if iterations then text = text .. (", %.0f iterations"):format(iterations) end
            engines[#engines + 1] = text
        end
    end
    if #engines > 0 then lines[#lines + 1] = "Your gear now: " .. table.concat(engines, ns.DOT) end

    lines[#lines + 1] = ns.Text(entry.statusText) or STATUS_TEXT[entry.status]

    local stale = ns.ResultsStale(entry)
    if stale then
        -- The baseline belongs to the old gear.
        if #engines > 0 then lines[3] = "Your gear then: " .. table.concat(engines, ns.DOT) end
        lines[#lines + 1] = "|cffff8800STALE: your gear changed since these results were computed. "
            .. "Run /raidiq sync, then reload.|r"
    elseif stale == nil then
        lines[#lines + 1] = "Your worn gear could not be read yet, so these results may be out of date."
    end
    return table.concat(lines, "\n")
end

---Worn sets, skipped candidates and limitations, shown below the items.
local function FooterText(entry)
    local lines, sets = {}, {}
    for _, set in ipairs(ns.List(entry.sets)) do sets[#sets + 1] = ns.Text(set) end
    if #sets > 0 then lines[1] = "Worn sets: " .. table.concat(sets, ", ") end
    local skipped = ns.Number(entry.skippedCount)
    if skipped and skipped > 0 then
        lines[#lines + 1] = ("Not simulated: %.0f items (wrong class, weapon type and so on)"):format(skipped)
    end
    for _, note in ipairs(ns.List(entry.notes)) do
        note = ns.Text(note)
        if note then lines[#lines + 1] = "Note: " .. note end
    end
    return table.concat(lines, "\n")
end

---All items: upgrades first, then the rest, each in file order.
local function UpgradesView(entry)
    local items, rest = {}, {}
    for _, item in ipairs(ns.ResultItems(entry)) do
        local list = item.direction == "upgrade" and items or rest
        list[#list + 1] = item
    end
    for _, item in ipairs(rest) do items[#items + 1] = item end
    return items, #items == 0 and "There are no item results to show." or ""
end

---The best configuration as text and the items classed as Personal BiS.
local function BisView(entry)
    local items = {}
    for _, item in ipairs(ns.ResultItems(entry)) do
        for _, class in ipairs(ns.List(item.classes)) do
            if class == "Personal BiS" then
                items[#items + 1] = item
                break
            end
        end
    end

    local lines = {}
    local best = entry.best
    if type(best) == "table" then
        lines[1] = "|cffffd100Best configuration evaluated|r"
        for _, change in ipairs(ns.List(best.changes)) do
            if type(change) == "table" then
                lines[#lines + 1] = ("%s: %s -> %s"):format(ns.SlotLabel(change.slot),
                    ns.Text(change.from) or "empty slot", ns.Text(change.to) or "empty slot")
            end
        end
        if #lines == 1 then lines[2] = "No changes listed." end
        lines[#lines + 1] = "Combined: " .. ns.PercentText(entry, best.pct)
        lines[#lines + 1] = ns.Text(best.note)
    else
        lines[1] = "There is no best configuration in these results."
    end
    lines[#lines + 1] = ""
    lines[#lines + 1] = #items > 0 and "|cffffd100Items classed as Personal BiS|r"
        or "No item is classed as Personal BiS in these results."
    return items, table.concat(lines, "\n")
end

---A header, then a scrolling area with text, item rows and a footer.
---@param view function returns the items to list and the text above them
local function CreateResults(key, title, view)
    local page = CreatePage(key)
    local header = CreateText(page, "GameFontHighlightSmall")
    header:SetPoint("TOPLEFT")

    local scroll = CreateFrame("ScrollFrame", "RaidIQResults" .. key, page, "UIPanelScrollFrameTemplate")
    scroll:SetPoint("TOPLEFT", 0, -80)
    scroll:SetPoint("BOTTOMRIGHT", -26, 0)
    local content = CreateFrame("Frame", nil, scroll)
    content:SetSize(CONTENT_WIDTH, 10)
    scroll:SetScrollChild(content)
    local intro = CreateText(content, "GameFontHighlightSmall")
    intro:SetPoint("TOPLEFT")
    local footer = CreateText(content, "GameFontHighlightSmall")

    local rows = {}
    for i = 1, ROW_COUNT do rows[i] = CreateRow(content) end

    local entry
    local items, top = {}, 0  -- top: height of the text above the rows

    ---Put the row frames where the visible items are.
    function page:DrawRows()
        local offset = scroll:GetVerticalScroll() or 0
        local first = math.max(0, math.floor((offset - top) / ROW_HEIGHT))
        for i, row in ipairs(rows) do
            local item = items[first + i]
            if item then
                row:SetPoint("TOPLEFT", 0, -(top + (first + i - 1) * ROW_HEIGHT))
                FillRow(row, entry, item)
                row:Show()
                -- The row under the mouse may show another item now.
                if GameTooltip:IsOwned(row) then ShowRowTooltip(row) end
            else
                row.item = nil
                row:Hide()
            end
        end
    end
    scroll:HookScript("OnVerticalScroll", function() page:DrawRows() end)

    function page:Refresh()
        local problem
        entry, problem = ns.Results()
        scroll:SetShown(entry ~= nil)
        if not entry then
            items = {}
            header:SetText("|cffffd100" .. title .. "|r\n\n" .. (problem or NO_RESULTS))
            return
        end

        header:SetText(HeaderText(title, entry))
        scroll:SetPoint("TOPLEFT", 0, -((header:GetStringHeight() or 70) + 8))

        local introText
        items, introText = view(entry)
        intro:SetText(introText)
        top = introText ~= "" and (intro:GetStringHeight() or 0) + 6 or 0

        local bottom = top + #items * ROW_HEIGHT + 6
        footer:SetPoint("TOPLEFT", 0, -bottom)
        footer:SetText(FooterText(entry))
        content:SetHeight(bottom + (footer:GetStringHeight() or 0) + 6)
        self:DrawRows()
    end
end

local function CreateLoot()
    local page = CreatePage("loot")
    local text = CreateText(page)
    text:SetPoint("TOPLEFT")
    text:SetText("|cffffd100Loot priorities|r\n\nNot available yet.")
end

--------------------------------------------------------------------------------
-- Settings
--------------------------------------------------------------------------------

local function CreateSettings()
    local page = CreatePage("settings")
    local options = {
        { key = "showMinimap",  label = "Show minimap button", apply = function() ns.UpdateMinimapButton() end },
        { key = "autoSnapshot", label = "Take a snapshot automatically when gear, talents or bags change" },
        { key = "scanBags",     label = "Include gear from your bags in snapshots and exports" },
        { key = "showTooltips", label = "Show results in item tooltips" },
    }
    local checks = {}
    for i, option in ipairs(options) do
        local check = CreateFrame("CheckButton", nil, page, "UICheckButtonTemplate")
        check:SetSize(26, 26)
        check:SetPoint("TOPLEFT", 0, -(i - 1) * 32)
        local label = CreateText(page, "GameFontHighlight", CONTENT_WIDTH - 40)
        label:SetPoint("LEFT", check, "RIGHT", 6, 0)
        label:SetText(option.label)
        check:SetScript("OnClick", function(self)
            ns.db.settings[option.key] = self:GetChecked() and true or false
            if option.apply then option.apply() end
        end)
        checks[option.key] = check
    end

    function page:Refresh()
        for key, check in pairs(checks) do check:SetChecked(ns.db.settings[key] and true or false) end
    end
end

--------------------------------------------------------------------------------
-- Window
--------------------------------------------------------------------------------

local function ShowPage(key)
    currentPage = key
    for pageKey, page in pairs(pages) do page:SetShown(pageKey == key) end
    for buttonKey, button in pairs(navButtons) do
        if buttonKey == key then button:LockHighlight() else button:UnlockHighlight() end
    end
    local page = pages[key]
    if page.Refresh then page:Refresh() end
    if page.OnOpen then page.OnOpen() end
end

local function CreateWindow()
    window = CreateFrame("Frame", "RaidIQFrame", UIParent, BackdropTemplateMixin and "BackdropTemplate" or nil)
    window:Hide()
    window:SetSize(WIDTH, HEIGHT)
    window:SetPoint("CENTER")
    window:SetFrameStrata("DIALOG")
    window:SetToplevel(true)
    window:SetClampedToScreen(true)
    window:SetMovable(true)
    window:EnableMouse(true)
    window:RegisterForDrag("LeftButton")
    window:SetScript("OnDragStart", window.StartMoving)
    window:SetScript("OnDragStop", window.StopMovingOrSizing)
    if window.SetBackdrop then
        window:SetBackdrop({
            bgFile = "Interface\\DialogFrame\\UI-DialogBox-Background-Dark",
            edgeFile = "Interface\\DialogFrame\\UI-DialogBox-Border",
            tile = true, tileSize = 32, edgeSize = 24,
            insets = { left = 6, right = 6, top = 6, bottom = 6 },
        })
    end
    -- Escape closes the window.
    table.insert(UISpecialFrames, "RaidIQFrame")

    local title = CreateText(window, "GameFontNormalLarge", 300)
    title:SetPoint("TOPLEFT", 16, -14)
    title:SetText("RaidIQ " .. ns.VERSION)
    local close = CreateFrame("Button", nil, window, "UIPanelCloseButton")
    close:SetPoint("TOPRIGHT", -4, -4)

    local previous
    for _, info in ipairs(PAGES) do
        local button = CreateButton(window, info.label, 98, function() ShowPage(info.key) end)
        if previous then
            button:SetPoint("LEFT", previous, "RIGHT", 3, 0)
        else
            button:SetPoint("TOPLEFT", 16, -38)
        end
        navButtons[info.key] = button
        previous = button
    end

    CreateOverview()
    CreateExport()
    CreateResults("bis", "Personal best in slot", BisView)
    CreateResults("upgrades", "Upgrades", UpgradesView)
    CreateLoot()
    CreateSettings()
end

---Open the window on a page: overview, export, bis, upgrades, loot or settings.
function ns.OpenWindow(key)
    if not window then CreateWindow() end
    window:Show()
    ShowPage(key or "overview")
end

function ns.ToggleWindow()
    if window and window:IsShown() then
        window:Hide()
    else
        ns.OpenWindow("overview")
    end
end

---Update the visible page after the data changed. The export page is left alone, so a selection
---being copied isn't replaced.
function ns.RefreshWindow()
    if not window or not window:IsShown() then return end
    local page = pages[currentPage]
    if page and page.Refresh then page:Refresh() end
end

---Draw the visible result rows again, after the client loaded the data of an item in them.
function ns.RedrawResultRows()
    if not window or not window:IsShown() then return end
    local page = pages[currentPage]
    if page and page.DrawRows then page:DrawRows() end
end
