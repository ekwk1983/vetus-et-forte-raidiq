-- Main window: overview, export, cached results and settings. Plain frames, no libraries.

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

---Text from outside the addon, made safe to show: "|" would start an escape sequence.
local function Shown(value)
    if value == nil then return "" end
    return (tostring(value):gsub("|", "||"))
end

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
-- Cached results
--------------------------------------------------------------------------------

---One result as a line of text. Entries are written by the companion app; see README.md.
local function ResultLine(entry)
    if type(entry) ~= "table" then return Shown(entry) end
    local name = entry.name or (entry.itemId and "Item " .. tostring(entry.itemId)) or "Unknown item"
    local parts = { Shown(name) }
    if entry.slot then parts[#parts + 1] = "(" .. Shown(entry.slot) .. ")" end
    local delta, percent = tonumber(entry.dpsDelta), tonumber(entry.dpsDeltaPercent)
    if delta then
        local color = delta >= 0 and "|cff40ff40" or "|cffff4040"
        local text = ("%+.1f DPS"):format(delta)
        if percent then text = text .. (" (%+.2f%%)"):format(percent) end
        parts[#parts + 1] = color .. text .. "|r"
    end
    if entry.classification then parts[#parts + 1] = "- " .. Shown(entry.classification) end
    local line = table.concat(parts, " ")
    if entry.source then line = line .. "\n    From: " .. Shown(entry.source) end
    if entry.note then line = line .. "\n    " .. Shown(entry.note) end
    return line
end

local function CreateResults(key, title)
    local page = CreatePage(key)
    local header = CreateText(page, "GameFontNormal")
    header:SetPoint("TOPLEFT")

    local scroll = CreateFrame("ScrollFrame", "RaidIQResults" .. key, page, "UIPanelScrollFrameTemplate")
    scroll:SetPoint("TOPLEFT", 0, -52)
    scroll:SetPoint("BOTTOMRIGHT", -26, 0)
    local content = CreateFrame("Frame", nil, scroll)
    content:SetSize(CONTENT_WIDTH, 10)
    scroll:SetScrollChild(content)
    local body = CreateText(content)
    body:SetPoint("TOPLEFT")

    function page:Refresh()
        local results = ns.db.results[ns.CharacterKey()]
        local entries = type(results) == "table" and results[key]
        if type(entries) ~= "table" then
            header:SetText(title)
            body:SetText("No results yet.")
        else
            local headerText = title .. "\nComputed: " .. Shown(results.computedAt or "unknown time")
            if results.gearHash ~= ns.GearHash(ns.CollectEquipment()) then
                headerText = headerText .. "  |cffff8800STALE: computed for different gear than you wear now|r"
            end
            header:SetText(headerText)
            local lines = {}
            for _, entry in ipairs(entries) do lines[#lines + 1] = ResultLine(entry) end
            if #lines == 0 then lines[1] = "The last run found nothing to show here." end
            body:SetText(table.concat(lines, "\n"))
        end
        content:SetHeight(math.max(10, body:GetStringHeight() or 10))
    end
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
    CreateResults("bis", "Personal best in slot")
    CreateResults("upgrades", "Upgrades")
    CreateResults("loot", "Loot priorities")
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
