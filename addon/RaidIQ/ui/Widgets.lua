-- Building blocks of the window: flat panels, text, buttons, toggles, drop-down lists and scroll areas.
-- Only plain frames and the client's own font objects; no templates and no libraries.

local _, ns = ...

local UI = {}
ns.UI = UI

UI.WIDTH, UI.HEIGHT = 920, 620
-- The area of a page, to the right of the navigation and above the status strip.
UI.PAGE_WIDTH, UI.PAGE_HEIGHT = 770, 530

UI.pages = {}  -- [key] = function that fills a page frame; see UI.lua

UI.GOLD, UI.ORANGE, UI.GREEN, UI.RED, UI.GREY = "|cffffd100", "|cffff9a33", "|cff40ff40", "|cffff6060", "|cffb0b0b0"

local BACKGROUND = { 0.05, 0.055, 0.07, 0.97 }
local PANEL = { 0.09, 0.10, 0.125, 1 }
local CONTROL = { 0.15, 0.165, 0.20, 1 }
local BORDER = { 0.27, 0.29, 0.34, 1 }

function UI.Color(color, text)
    return color .. text .. "|r"
end

--------------------------------------------------------------------------------
-- Panels and text
--------------------------------------------------------------------------------

---Fill a frame with a flat colour and a one-pixel border.
local function Paint(frame, color)
    local fill = frame:CreateTexture(nil, "BACKGROUND")
    fill:SetAllPoints()
    fill:SetColorTexture(color[1], color[2], color[3], color[4])
    for _, edge in ipairs({
        { "TOPLEFT", "TOPRIGHT", false }, { "BOTTOMLEFT", "BOTTOMRIGHT", false },
        { "TOPLEFT", "BOTTOMLEFT", true }, { "TOPRIGHT", "BOTTOMRIGHT", true },
    }) do
        local line = frame:CreateTexture(nil, "BORDER")
        line:SetColorTexture(BORDER[1], BORDER[2], BORDER[3], BORDER[4])
        line:SetPoint(edge[1])
        line:SetPoint(edge[2])
        if edge[3] then line:SetWidth(1) else line:SetHeight(1) end
    end
end

function UI.PaintWindow(frame) Paint(frame, BACKGROUND) end

function UI.CreatePanel(parent)
    local panel = CreateFrame("Frame", nil, parent)
    Paint(panel, PANEL)
    return panel
end

---@param font string|nil "small" (default), "normal" or "large"
function UI.CreateText(parent, width, font)
    local object = "GameFontHighlightSmall"
    if font == "normal" then object = "GameFontHighlight" elseif font == "large" then object = "GameFontNormalLarge" end
    local text = parent:CreateFontString(nil, "OVERLAY", object)
    text:SetWidth(width)
    text:SetJustifyH("LEFT")
    text:SetJustifyV("TOP")
    return text
end

---One line that is cut off instead of wrapping.
function UI.CreateLine(parent, width, height, font)
    local text = UI.CreateText(parent, width, font)
    text:SetHeight(height)
    text:SetWordWrap(false)
    text:SetJustifyV("MIDDLE")
    return text
end

--------------------------------------------------------------------------------
-- Buttons
--------------------------------------------------------------------------------

local function AddHighlight(button)
    local highlight = button:CreateTexture(nil, "HIGHLIGHT")
    highlight:SetAllPoints()
    highlight:SetColorTexture(1, 1, 1, 0.08)
end
UI.AddHighlight = AddHighlight

function UI.CreateButton(parent, text, width, onClick, height)
    height = height or 24
    local button = CreateFrame("Button", nil, parent)
    button:SetSize(width, height)
    Paint(button, CONTROL)
    AddHighlight(button)
    button.label = UI.CreateLine(button, width - 12, height)
    button.label:SetPoint("LEFT", 6, 0)
    button.label:SetJustifyH("CENTER")
    button.label:SetText(text)
    button:SetScript("OnClick", onClick)
    return button
end

---A check box whose state is written as [x] or [  ].
---@param onChange function called with the new state after a click
function UI.CreateToggle(parent, text, width, onChange)
    local toggle
    toggle = UI.CreateButton(parent, "", width, function()
        toggle:SetOn(not toggle.on)
        onChange(toggle.on)
    end)
    toggle.label:SetJustifyH("LEFT")
    function toggle:SetOn(on)
        self.on = on and true or false
        self.label:SetText((self.on and "[x] " or "[  ] ") .. text)
    end
    toggle:SetOn(false)
    return toggle
end

---A one-line edit box with a hint shown while it is empty.
function UI.CreateSearchBox(parent, width, hintText, onChange)
    local box = CreateFrame("EditBox", nil, parent)
    box:SetSize(width, 24)
    Paint(box, CONTROL)
    box:SetFontObject(GameFontHighlightSmall)
    box:SetTextInsets(6, 6, 0, 0)
    box:SetAutoFocus(false)
    box:SetMaxLetters(60)
    local hint = UI.CreateLine(box, width - 12, 22)
    hint:SetPoint("LEFT", 6, 0)
    hint:SetText(UI.Color(UI.GREY, hintText))
    box:SetScript("OnTextChanged", function(self)
        local text = self:GetText() or ""
        hint:SetShown(text == "")
        onChange(text)
    end)
    box:SetScript("OnEscapePressed", function(self) self:ClearFocus() end)
    box:SetScript("OnEnterPressed", function(self) self:ClearFocus() end)
    box:SetScript("OnHide", function(self) self:ClearFocus() end)
    return box
end

--------------------------------------------------------------------------------
-- Scrolling
--------------------------------------------------------------------------------

---A vertical scroll bar. It hides itself when there is nothing to scroll.
---@param onChange function called with the new whole-number position
function UI.CreateScrollBar(parent, onChange)
    local bar = CreateFrame("Slider", nil, parent)
    bar:SetOrientation("VERTICAL")
    bar:EnableMouse(true)
    bar:SetWidth(12)
    local track = bar:CreateTexture(nil, "BACKGROUND")
    track:SetAllPoints()
    track:SetColorTexture(CONTROL[1], CONTROL[2], CONTROL[3], 0.6)
    local thumb = bar:CreateTexture(nil, "ARTWORK")
    thumb:SetSize(10, 28)
    thumb:SetColorTexture(0.50, 0.53, 0.60, 1)
    bar:SetThumbTexture(thumb)
    bar:SetMinMaxValues(0, 0)
    bar:SetValueStep(1)
    bar:SetObeyStepOnDrag(true)
    bar:SetValue(0)
    bar:SetScript("OnValueChanged", function(_, value) onChange(math.floor(value + 0.5)) end)

    ---Set the range and move to a position without leaving the range.
    function bar:SetRange(max, position)
        self:SetMinMaxValues(0, max)
        self:SetValue(math.max(0, math.min(max, position)))
        self:SetShown(max > 0)
    end
    return bar
end

---Text of any length in a fixed area, scrolled with the mouse wheel or the bar.
function UI.CreateTextArea(parent, width, height, font)
    local area = CreateFrame("Frame", nil, parent)
    area:SetSize(width, height)
    local scroll = CreateFrame("ScrollFrame", nil, area)
    scroll:SetPoint("TOPLEFT")
    scroll:SetSize(width - 18, height)
    local content = CreateFrame("Frame", nil, scroll)
    content:SetSize(width - 18, height)
    scroll:SetScrollChild(content)
    local text = UI.CreateText(content, width - 18, font)
    text:SetPoint("TOPLEFT")
    text:SetSpacing(2)

    local bar = UI.CreateScrollBar(area, function(position) scroll:SetVerticalScroll(position) end)
    bar:SetPoint("TOPRIGHT")
    bar:SetPoint("BOTTOMRIGHT")
    area:EnableMouseWheel(true)
    area:SetScript("OnMouseWheel", function(_, delta)
        if bar:IsShown() then bar:SetValue(bar:GetValue() - delta * 30) end
    end)

    ---@param keep boolean|nil keep the scroll position
    function area:SetText(value, keep)
        text:SetText(value)
        local needed = math.ceil((text:GetStringHeight() or 0) + 4)
        content:SetHeight(math.max(needed, height))
        bar:SetRange(math.max(0, needed - height), keep and bar:GetValue() or 0)
    end
    return area
end

--------------------------------------------------------------------------------
-- Drop-down lists
--------------------------------------------------------------------------------

local MENU_ROWS, MENU_ROW_HEIGHT = 16, 20
local menu, catcher

local function CloseMenu()
    if menu then
        menu:Hide()
        catcher:Hide()
    end
end
UI.CloseMenu = CloseMenu

---One list is shared by every drop-down. A click anywhere else in the window closes it.
local function CreateMenu()
    catcher = CreateFrame("Button", nil, UI.window)
    catcher:SetAllPoints(UI.window)
    catcher:SetFrameStrata("FULLSCREEN_DIALOG")
    catcher:SetFrameLevel(10)
    catcher:SetScript("OnClick", CloseMenu)

    menu = CreateFrame("Frame", nil, UI.window)
    menu:SetFrameStrata("FULLSCREEN_DIALOG")
    menu:SetFrameLevel(20)
    menu:EnableMouse(true)
    menu:SetClampedToScreen(true)
    Paint(menu, PANEL)

    menu.rows = {}
    for i = 1, MENU_ROWS do
        local row
        row = UI.CreateButton(menu, "", 100, function()
            local option = row.option
            CloseMenu()
            menu.onSelect(option.value)
        end, MENU_ROW_HEIGHT)
        row.label:SetJustifyH("LEFT")
        row:SetPoint("TOPLEFT", 2, -2 - (i - 1) * MENU_ROW_HEIGHT)
        menu.rows[i] = row
    end

    menu.offset = 0
    local function Draw()
        for i, row in ipairs(menu.rows) do
            local option = menu.options[menu.offset + i]
            row.option = option
            row:SetShown(option ~= nil)
            if option then
                row.label:SetText((option.value == menu.selected and "> " or "   ") .. option.label)
            end
        end
    end
    menu.Draw = Draw
    menu.options = {}
    menu.bar = UI.CreateScrollBar(menu, function(position)
        menu.offset = position
        Draw()
    end)
    menu.bar:SetPoint("TOPRIGHT", -2, -2)
    menu.bar:SetPoint("BOTTOMRIGHT", -2, 2)
    menu:EnableMouseWheel(true)
    menu:SetScript("OnMouseWheel", function(_, delta)
        if menu.bar:IsShown() then menu.bar:SetValue(menu.offset - delta * 3) end
    end)
end

local function OpenMenu(owner, options, selected, onSelect)
    if not menu then CreateMenu() end
    menu.options, menu.selected, menu.onSelect = options, selected, onSelect
    local shown = math.min(#options, MENU_ROWS)
    local width = math.max(owner:GetWidth(), 190)
    menu:SetSize(width, shown * MENU_ROW_HEIGHT + 4)
    local rowWidth = width - 4 - (#options > MENU_ROWS and 14 or 0)
    for _, row in ipairs(menu.rows) do
        row:SetWidth(rowWidth)
        row.label:SetWidth(rowWidth - 12)
    end
    menu:ClearAllPoints()
    menu:SetPoint("TOPLEFT", owner, "BOTTOMLEFT", 0, -2)
    menu.offset = 0
    menu.bar:SetRange(math.max(0, #options - MENU_ROWS), 0)
    menu.Draw()
    catcher:Show()
    menu:Show()
end

---A button that shows "Prefix: choice" and opens a list.
---@param getOptions function returns a list of { value = , label = }
---@param onSelect function called with the chosen value
function UI.CreateDropdown(parent, width, prefix, getOptions, onSelect)
    local dropdown
    dropdown = UI.CreateButton(parent, "", width, function()
        if menu and menu:IsShown() then
            CloseMenu()
            return
        end
        OpenMenu(dropdown, getOptions(), dropdown.value, function(value)
            dropdown:SetValue(value)
            onSelect(value)
        end)
    end)
    dropdown.label:SetJustifyH("LEFT")
    dropdown.label:SetWidth(width - 26)
    local arrow = UI.CreateLine(dropdown, 12, 22)
    arrow:SetPoint("RIGHT", -4, 0)
    arrow:SetText("v")

    function dropdown:SetValue(value)
        self.value = value
        local label = tostring(value)
        for _, option in ipairs(getOptions()) do
            if option.value == value then
                label = option.label
                break
            end
        end
        self.label:SetText(prefix .. ": " .. label)
    end
    return dropdown
end
