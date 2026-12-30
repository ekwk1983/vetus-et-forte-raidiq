-- The window: title, navigation, status strip and the functions the rest of the addon calls.
-- The pages are in ui/. A page is built the first time it is opened.

local _, ns = ...
local UI = ns.UI

local PAGES = {
    { key = "overview", label = "Overview" },
    { key = "upgrades", label = "Upgrades" },
    { key = "bis",      label = "Best in slot" },
    { key = "owned",    label = "Owned" },
    { key = "sets",     label = "Sets" },
    { key = "loot",     label = "Loot council" },
    { key = "roster",   label = "Roster check" },
    { key = "export",   label = "Export" },
    { key = "settings", label = "Settings" },
    { key = "about",    label = "About" },
    { key = "help",     label = "Help" },
}

local NAV_WIDTH = 116
local AGE_SECONDS = 30

local window, statusLine, nextLine, ticker
local navButtons = {}
local currentPage

UI.built = {}  -- [key] = page frame

local function IsPage(key)
    return type(key) == "string" and UI.pages[key] ~= nil
end
ns.IsPage = IsPage

--------------------------------------------------------------------------------
-- Pages
--------------------------------------------------------------------------------

local function DrawStatus(state)
    statusLine:SetText("Snapshot: " .. UI.SnapshotText(state) .. ns.DOT .. "Results: "
        .. UI.Color(state.color, state.word))
    nextLine:SetText("Next: " .. state.next)
end

local function RefreshPage()
    local state = UI.ReadState()
    DrawStatus(state)
    local page = UI.built[currentPage]
    if page.Refresh then page:Refresh(state) end
end

local function ShowPage(key)
    UI.CloseMenu()
    if not UI.built[key] then
        local page = CreateFrame("Frame", nil, window)
        page:SetPoint("TOPLEFT", NAV_WIDTH + 22, -36)
        page:SetSize(UI.PAGE_WIDTH, UI.PAGE_HEIGHT)
        UI.pages[key](page)
        UI.built[key] = page
    end
    currentPage = key
    ns.db.settings.lastPage = key
    for pageKey, page in pairs(UI.built) do page:SetShown(pageKey == key) end
    for _, info in ipairs(PAGES) do
        local selected = info.key == key
        navButtons[info.key].label:SetText(selected and UI.Color(UI.GOLD, "> " .. info.label) or info.label)
    end
    RefreshPage()
    if UI.built[key].OnOpen then UI.built[key].OnOpen() end
end

--------------------------------------------------------------------------------
-- Window
--------------------------------------------------------------------------------

local function RestorePosition()
    local saved = ns.db.settings.windowPosition
    window:ClearAllPoints()
    if type(saved) == "table" and ns.String(saved.point) and ns.String(saved.relativePoint)
        and ns.Number(saved.x) and ns.Number(saved.y)
        and pcall(window.SetPoint, window, saved.point, UIParent, saved.relativePoint, saved.x, saved.y) then
        return
    end
    window:SetPoint("CENTER")
end

local function SavePosition()
    window:StopMovingOrSizing()
    -- The position is ours to remember, not the client's layout cache.
    ns.Try(window.SetUserPlaced, window, false)
    local point, _, relativePoint, x, y = window:GetPoint(1)
    if point then
        ns.db.settings.windowPosition = { point = point, relativePoint = relativePoint, x = x, y = y }
    end
end

function UI.ResetPosition()
    ns.db.settings.windowPosition = nil
    RestorePosition()
end

local function StopTicker()
    if ticker then
        ticker:Cancel()
        ticker = nil
    end
end

local function CreateWindow()
    window = CreateFrame("Frame", "RaidIQFrame", UIParent)
    UI.window = window
    window:Hide()
    window:SetSize(UI.WIDTH, UI.HEIGHT)
    window:SetScale(UI.Scale(ns.db.settings.windowScale))
    window:SetFrameStrata("DIALOG")
    window:SetToplevel(true)
    window:SetClampedToScreen(true)
    window:SetMovable(true)
    window:EnableMouse(true)
    window:RegisterForDrag("LeftButton")
    window:SetScript("OnDragStart", window.StartMoving)
    window:SetScript("OnDragStop", SavePosition)
    UI.PaintWindow(window)
    RestorePosition()
    -- Escape closes the window.
    table.insert(UISpecialFrames, "RaidIQFrame")

    local title = UI.CreateLine(window, 400, 24, "large")
    title:SetPoint("TOPLEFT", 12, -6)
    title:SetText("RaidIQ " .. ns.VERSION)
    local close = UI.CreateButton(window, "Close X", 66, function() window:Hide() end, 22)
    close:SetPoint("TOPRIGHT", -8, -7)
    -- Text size, where it is found without opening Settings. The whole window scales, so the text grows with it.
    local larger = UI.CreateButton(window, "A+", 34, function() UI.ChangeScale(1); ns.RefreshWindow() end, 22)
    larger:SetPoint("RIGHT", close, "LEFT", -6, 0)
    local smaller = UI.CreateButton(window, "A-", 34, function() UI.ChangeScale(-1); ns.RefreshWindow() end, 22)
    smaller:SetPoint("RIGHT", larger, "LEFT", -4, 0)
    local sizeLabel = UI.CreateLine(window, 64, 22)
    sizeLabel:SetPoint("RIGHT", smaller, "LEFT", -4, 0)
    sizeLabel:SetJustifyH("RIGHT")
    sizeLabel:SetText("Text size")

    local nav = UI.CreatePanel(window)
    nav:SetPoint("TOPLEFT", 10, -36)
    nav:SetSize(NAV_WIDTH, UI.PAGE_HEIGHT)
    for i, info in ipairs(PAGES) do
        local button = UI.CreateButton(nav, info.label, NAV_WIDTH - 8, function() ShowPage(info.key) end, 28)
        button.label:SetJustifyH("LEFT")
        button:SetPoint("TOPLEFT", 4, -4 - (i - 1) * 32)
        navButtons[info.key] = button
    end

    local strip = UI.CreatePanel(window)
    strip:SetPoint("BOTTOMLEFT", 10, 8)
    strip:SetSize(UI.WIDTH - 20, 40)
    statusLine = UI.CreateLine(strip, UI.WIDTH - 40, 16)
    statusLine:SetPoint("TOPLEFT", 8, -4)
    nextLine = UI.CreateLine(strip, UI.WIDTH - 40, 16)
    nextLine:SetPoint("TOPLEFT", 8, -20)

    -- Keeps the snapshot age right while the window is open. Nothing runs while it is closed.
    window:SetScript("OnShow", function()
        StopTicker()
        ticker = C_Timer.NewTicker(AGE_SECONDS, function() DrawStatus(UI.ReadState()) end)
    end)
    window:SetScript("OnHide", function()
        StopTicker()
        UI.CloseMenu()
    end)
end

--------------------------------------------------------------------------------
-- For the rest of the addon
--------------------------------------------------------------------------------

---Open the window on a page, or on the page that was open last.
function ns.OpenWindow(key)
    if not window then CreateWindow() end
    window:Show()
    if not IsPage(key) then key = ns.db.settings.lastPage end
    ShowPage(IsPage(key) and key or "overview")
end

function ns.ToggleWindow()
    if window and window:IsShown() then
        window:Hide()
    else
        ns.OpenWindow()
    end
end

---Update the visible page and the status strip after the data changed.
function ns.RefreshWindow()
    if ns.UpdateLauncher then ns.UpdateLauncher() end
    if window and window:IsShown() then RefreshPage() end
end

---Draw the visible result rows again, after the client loaded the data of an item in them.
function ns.RedrawResultRows()
    if not window or not window:IsShown() then return end
    local page = UI.built[currentPage]
    if page.DrawRows then page:DrawRows() end
end
