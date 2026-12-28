-- A large on-screen button that opens RaidIQ. It can be dragged anywhere, locked, resized or hidden
-- (Settings > Display). It shows the state of the results in words under the icon.

local _, ns = ...
local UI = ns.UI

local ICON = "Interface\\AddOns\\RaidIQ\\icon"  -- the RaidIQ mark, the same as the desktop shortcut
local BASE_SIZE = 64
local SIZE_MIN, SIZE_MAX, SIZE_STEP = 0.75, 2, 0.25
local button

---The saved size factor, kept inside its limits.
function ns.LauncherScale(value)
    value = ns.Number(value) or 1
    if value < SIZE_MIN then return SIZE_MIN end
    if value > SIZE_MAX then return SIZE_MAX end
    return value
end

---A short label for under the icon, and a full sentence for the tooltip.
local function Status()
    local ok, state = pcall(UI.ReadState)
    if not ok or type(state) ~= "table" then return "Open", nil end
    if state.usable then
        local entry = ns.Results()
        local count = entry and ns.CountUpgrades(entry) or 0
        local label = count == 1 and "1 upgrade" or (count .. " upgrades")
        if state.word and state.word ~= "FRESH" then label = label .. "\n(" .. state.word:lower() .. ")" end
        return label, state.next
    end
    if state.word == "MISSING" then return "No results yet", state.next end
    return state.word and state.word:lower() or "Open", state.next
end

local function Restore()
    local saved = ns.db.settings.launcherPosition
    button:ClearAllPoints()
    if type(saved) == "table" and ns.String(saved.point) and ns.String(saved.relativePoint)
        and ns.Number(saved.x) and ns.Number(saved.y)
        and pcall(button.SetPoint, button, saved.point, UIParent, saved.relativePoint, saved.x, saved.y) then
        return
    end
    -- First run: left edge at mid height, in plain sight but clear of the RaidIQ window.
    button:SetPoint("LEFT", UIParent, "LEFT", 60, 80)
end

local function Save()
    button:StopMovingOrSizing()
    ns.Try(button.SetUserPlaced, button, false)
    local point, _, relativePoint, x, y = button:GetPoint(1)
    if point then
        ns.db.settings.launcherPosition = { point = point, relativePoint = relativePoint, x = x, y = y }
    end
end

local function ShowTooltip(self)
    GameTooltip:SetOwner(self, "ANCHOR_RIGHT")
    GameTooltip:SetText("RaidIQ")
    local _, nextStep = Status()
    if nextStep then GameTooltip:AddLine("Next: " .. nextStep, 1, 1, 1, true) end
    GameTooltip:AddLine("Click: open RaidIQ. Right-click: settings.", 0.7, 0.7, 0.7)
    if ns.db.settings.launcherLocked then
        GameTooltip:AddLine("Position locked (Settings > Display).", 0.7, 0.7, 0.7)
    else
        GameTooltip:AddLine("Drag to move.", 0.7, 0.7, 0.7)
    end
    GameTooltip:Show()
end

local function Create()
    button = CreateFrame("Button", "RaidIQLauncher", UIParent)
    button:SetSize(BASE_SIZE, BASE_SIZE)
    button:SetFrameStrata("MEDIUM")
    button:SetClampedToScreen(true)
    button:SetMovable(true)
    button:RegisterForClicks("LeftButtonUp", "RightButtonUp")
    button:RegisterForDrag("LeftButton")

    local border = button:CreateTexture(nil, "BACKGROUND")
    border:SetColorTexture(0, 0, 0, 0.85)
    border:SetPoint("TOPLEFT", -3, 3)
    border:SetPoint("BOTTOMRIGHT", 3, -3)
    local icon = button:CreateTexture(nil, "ARTWORK")
    icon:SetTexture(ICON)
    icon:SetPoint("TOPLEFT")
    icon:SetPoint("BOTTOMRIGHT")
    local glow = button:CreateTexture(nil, "HIGHLIGHT")
    glow:SetColorTexture(1, 1, 1, 0.18)
    glow:SetPoint("TOPLEFT")
    glow:SetPoint("BOTTOMRIGHT")

    button.title = button:CreateFontString(nil, "OVERLAY", "GameFontNormalLarge")
    button.title:SetPoint("BOTTOM", button, "TOP", 0, 5)
    button.title:SetText("RaidIQ")
    button.label = button:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
    button.label:SetPoint("TOP", button, "BOTTOM", 0, -5)

    button:SetScript("OnClick", function(_, mouse)
        if mouse == "RightButton" then
            ns.OpenWindow("settings")
        else
            ns.ToggleWindow()
        end
    end)
    button:SetScript("OnDragStart", function(self)
        if ns.db.settings.launcherLocked then return end
        GameTooltip:Hide()
        self:StartMoving()
    end)
    button:SetScript("OnDragStop", Save)
    button:SetScript("OnEnter", ShowTooltip)
    button:SetScript("OnLeave", function() GameTooltip:Hide() end)
    Restore()
end

---Show, hide, resize and relabel the button to match the settings and the results.
function ns.UpdateLauncher()
    if not ns.db or not UIParent then return end
    local settings = ns.db.settings
    if not button then
        if not settings.showLauncher then return end
        Create()
    end
    button:SetScale(ns.LauncherScale(settings.launcherScale))
    button.label:SetText((Status()))
    button:SetShown(settings.showLauncher and true or false)
end

---Make the button one step larger (1) or smaller (-1).
function ns.ResizeLauncher(change)
    local settings = ns.db.settings
    local steps = math.floor(ns.LauncherScale(settings.launcherScale) / SIZE_STEP + 0.5) + change
    settings.launcherScale = ns.LauncherScale(steps * SIZE_STEP)
    ns.UpdateLauncher()
end

---Put the button back at its first position.
function ns.ResetLauncher()
    ns.db.settings.launcherPosition = nil
    if button then Restore() end
end
