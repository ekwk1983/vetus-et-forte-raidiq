-- Export: text to copy into RaidIQ, WoWSims or MythicSim.

local _, ns = ...
local UI = ns.UI

local EXPORTS = { "raidiq", "wowsims", "mythicsim" }

UI.pages.export = function(page)
    local selected = "raidiq"
    local output = ""
    local tabs = {}

    local note = UI.CreateText(page, UI.PAGE_WIDTH)
    note:SetPoint("TOPLEFT", 0, -32)
    note:SetHeight(28)

    local panel = UI.CreatePanel(page)
    panel:SetPoint("TOPLEFT", 0, -64)
    panel:SetPoint("BOTTOMRIGHT", 0, 32)
    local scroll = CreateFrame("ScrollFrame", "RaidIQExportScroll", panel, "UIPanelScrollFrameTemplate")
    scroll:SetPoint("TOPLEFT", 6, -6)
    scroll:SetPoint("BOTTOMRIGHT", -28, 6)

    local box = CreateFrame("EditBox", nil, scroll)
    box:SetMultiLine(true)
    box:SetAutoFocus(false)
    box:SetMaxLetters(0)
    box:SetFontObject(ChatFontNormal)
    box:SetWidth(UI.PAGE_WIDTH - 40)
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

    local hint = UI.CreateText(page, 360)
    hint:SetPoint("BOTTOMLEFT", 0, 6)
    hint:SetText("Press Ctrl+C to copy the selected text.")

    local function SelectAll()
        box:SetFocus()
        box:HighlightText()
    end
    local selectButton = UI.CreateButton(page, "Select all", 100, SelectAll)
    selectButton:SetPoint("BOTTOMRIGHT")

    local function Fail(text)
        output = ""
        box:SetText("")
        box:ClearFocus()
        note:SetText(text)
    end

    local function Generate()
        local adapter = ns.Adapters[selected]
        for key, tab in pairs(tabs) do
            tab.label:SetText((key == selected and "> " or "") .. ns.Adapters[key].label)
        end
        if InCombatLockdown() then
            Fail("You are in combat. Open the export again when combat ends.")
            return
        end
        local ok, result = pcall(function() return adapter.Export((ns.BuildSnapshot())) end)
        if not ok then
            Fail("The export failed: " .. ns.Shown(result))
            return
        end
        note:SetText(adapter.note)
        output = result
        box:SetText(output)
        scroll:SetVerticalScroll(0)
        SelectAll()
    end

    local previous
    for _, key in ipairs(EXPORTS) do
        local tab = UI.CreateButton(page, ns.Adapters[key].label, 110, function()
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

    -- Only when the page is opened, so a selection being copied isn't replaced by a refresh.
    page.OnOpen = Generate
end
