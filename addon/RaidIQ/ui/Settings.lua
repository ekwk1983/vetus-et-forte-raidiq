-- Settings.

local _, ns = ...
local UI = ns.UI

local MIN_SCALE, MAX_SCALE, SCALE_STEP = 0.8, 1.5, 0.05

---A usable window scale from the saved value.
---Make the whole window, text included, one step larger (1) or smaller (-1).
function UI.ChangeScale(change)
    local settings = ns.db.settings
    -- Whole steps, so repeated clicks don't drift.
    local steps = math.floor(UI.Scale(settings.windowScale) / SCALE_STEP + 0.5) + change
    settings.windowScale = UI.Scale(steps * SCALE_STEP)
    if UI.window then UI.window:SetScale(settings.windowScale) end
end

function UI.Scale(value)
    value = ns.Number(value) or 1
    return math.max(MIN_SCALE, math.min(MAX_SCALE, value))
end

UI.pages.settings = function(page)
    local settings = ns.db.settings
    local y = 0
    local function Heading(text)
        local line = UI.CreateLine(page, UI.PAGE_WIDTH, 18, "normal")
        line:SetPoint("TOPLEFT", 0, y)
        line:SetText(UI.Color(UI.GOLD, text))
        y = y - 26
    end

    local toggles = {}
    local function Toggle(key, label, apply)
        local toggle = UI.CreateToggle(page, label, 470, function(on)
            settings[key] = on
            if apply then apply() end
        end)
        toggle:SetPoint("TOPLEFT", 0, y)
        toggles[key] = toggle
        y = y - 30
    end

    -- How the character is simulated. Shown for the class and spec of the last snapshot.
    Heading("Simulation")
    local classFile = ns.String(select(2, UnitClass("player")))
    local function SpecKey() return ns.SpecKey(classFile, ns.String(ns.CharacterRecord().spec)) end
    local function Changed()
        ns.Print("Saved. Press Sync, then reload, so the companion simulates you this way.")
    end
    local playstyle = UI.CreateDropdown(page, 470, "Playstyle", function() return ns.PlaystyleOptions(SpecKey()) end, function(value)
        ns.SetPlaystyle(SpecKey(), value)
        Changed()
    end)
    playstyle:SetPoint("TOPLEFT", 0, y)
    y = y - 30
    local pet, sacrificed
    if ns.PetList(classFile) then
        pet = UI.CreateDropdown(page, 300, classFile == "WARLOCK" and "Demon" or "Pet", function() return ns.PetOptions(classFile) end, function(value)
            ns.Preferences().pet = value ~= "" and value or nil
            Changed()
        end)
        pet:SetPoint("TOPLEFT", 0, y)
        y = y - 30
        if classFile == "WARLOCK" then
            sacrificed = UI.CreateToggle(page, "I sacrifice my demon before the pull", 470, function(on)
                ns.Preferences().petSacrificed = on or nil
                Changed()
            end)
            sacrificed:SetPoint("TOPLEFT", 0, y)
            y = y - 30
        end
    end
    y = y - 10

    Heading("Snapshots")
    Toggle("autoSnapshot", "Take a snapshot automatically when gear, talents or bags change")
    Toggle("scanBags", "Include gear from your bags in snapshots and exports")
    y = y - 10
    Heading("Display")
    Toggle("showTooltips", "Show results in item tooltips")
    Toggle("showMinimap", "Show the minimap button", function() ns.UpdateMinimapButton() end)
    Toggle("showLauncher", "Show the large RaidIQ button on screen", function() ns.UpdateLauncher() end)
    Toggle("launcherLocked", "Lock the large button in place")
    local smaller = UI.CreateButton(page, "Button smaller", 130, function() ns.ResizeLauncher(-1) end)
    smaller:SetPoint("TOPLEFT", 0, y)
    local larger = UI.CreateButton(page, "Button larger", 130, function() ns.ResizeLauncher(1) end)
    larger:SetPoint("LEFT", smaller, "RIGHT", 8, 0)
    local recenter = UI.CreateButton(page, "Reset button position", 190, function() ns.ResetLauncher() end)
    recenter:SetPoint("LEFT", larger, "RIGHT", 8, 0)
    y = y - 32
    y = y - 10

    Heading("Upgrades page")
    local filter = UI.CreateDropdown(page, 300, "Show at first", function() return UI.VERDICT_FILTERS end, function(value)
        settings.upgradesFilter = value
        -- The page may already be built; show it with the new choice.
        local upgrades = UI.built.upgrades
        if upgrades then upgrades:SetVerdictFilter(value) end
    end)
    filter:SetPoint("TOPLEFT", 0, y)
    y = y - 40

    Heading("Window")
    local scaleText = UI.CreateLine(page, 200, 24)
    local function SetScale(change)
        UI.ChangeScale(change)
        page:Refresh()
    end
    local smaller = UI.CreateButton(page, "Smaller", 80, function() SetScale(-1) end)
    smaller:SetPoint("TOPLEFT", 0, y)
    local larger = UI.CreateButton(page, "Larger", 80, function() SetScale(1) end)
    larger:SetPoint("LEFT", smaller, "RIGHT", 6, 0)
    scaleText:SetPoint("LEFT", larger, "RIGHT", 12, 0)
    y = y - 32
    local reset = UI.CreateButton(page, "Reset window position", 166, function() UI.ResetPosition() end)
    reset:SetPoint("TOPLEFT", 0, y)

    function page:Refresh()
        for key, toggle in pairs(toggles) do toggle:SetOn(settings[key]) end
        local entry = ns.ChosenPlaystyle(SpecKey())
        playstyle:SetValue((entry and not entry.default) and entry.id or "")
        if pet then pet:SetValue(ns.String(ns.Preferences().pet) or "") end
        if sacrificed then sacrificed:SetOn(ns.Preferences().petSacrificed and true or false) end
        filter:SetValue(UI.VerdictFilter(settings.upgradesFilter))
        local scale = UI.Scale(settings.windowScale)
        local limit = ""
        if scale <= MIN_SCALE then limit = " (smallest)" elseif scale >= MAX_SCALE then limit = " (largest)" end
        scaleText:SetText(("Window scale: %.0f%%%s"):format(scale * 100, limit))
    end
end
