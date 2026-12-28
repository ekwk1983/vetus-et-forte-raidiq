-- About, and the placeholder for loot council.

local _, ns = ...
local UI = ns.UI

UI.pages.loot = function(page)
    local text = UI.CreateText(page, UI.PAGE_WIDTH - 40, "normal")
    text:SetPoint("TOPLEFT")
    text:SetSpacing(3)
    text:SetText(UI.Color(UI.GOLD, "Loot council") .. "\n\nNot available yet."
        .. "\n\nComparing an item across your raid needs every raider's results in one place. That is the job of the "
        .. "RaidIQ guild server, which does not exist yet, so there is nothing to show here."
        .. "\n\nYour own figures for an item are on the Upgrades page and in its tooltip."
        .. "\n\nRaidIQ will never hand out loot by itself. Officers decide.")
end

UI.pages.about = function(page)
    local panel = UI.CreatePanel(page)
    panel:SetAllPoints()
    local area = UI.CreateTextArea(panel, UI.PAGE_WIDTH - 20, UI.PAGE_HEIGHT - 20)
    area:SetPoint("TOPLEFT", 10, -10)

    function page:Refresh(state)
        local file = ns.List(RaidIQ_Results)
        local lines = {
            UI.Color(UI.GOLD, "RaidIQ addon " .. ns.VERSION),
            "It reads your character and shows simulation results. It never equips items, casts anything or hands out loot.",
            "",
            UI.Color(UI.GOLD, "Results file"),
            "Companion version: " .. (ns.Text(file.companionVersion) or "none, the companion has not written results"),
            "File written: " .. (ns.String(file.generatedAt) and UI.When(file.generatedAt) or "not yet"),
            "Results: " .. UI.Color(state.color, state.word) .. ns.DASH .. state.sentence,
        }
        local function Add(text) lines[#lines + 1] = text end

        local entry = state.entry
        if entry then
            local statusText = ns.Text(entry.statusText)
            if statusText then Add("Status from the companion: " .. statusText) end
            if entry.snapshotAt then Add("Snapshot used: " .. UI.When(entry.snapshotAt)) end
            Add("")
            Add(UI.Color(UI.GOLD, "Engines (baseline of the simulated gear)"))
            for _, line in ipairs(UI.BaselineLines(entry)) do Add(line) end
            Add("")
            Add(UI.Color(UI.GOLD, "What was simulated"))
            Add(("Items with a result: %d"):format(#ns.ResultItems(entry)))
            local skipped = ns.Number(entry.skippedCount)
            Add(skipped and ("Not simulated: %.0f items (already worn, wrong class, weapon type and so on)"):format(skipped)
                or "Not simulated: number not given")
            for _, note in ipairs(ns.List(entry.notes)) do
                note = ns.Text(note)
                if note then Add("Note: " .. note) end
            end
        end
        Add("")
        Add(UI.Color(UI.GOLD, "Licences and credits"))
        Add("Parts of this addon are adapted from the WoWSims Exporter (MIT licence, Copyright (c) 2022 General Wrex). "
            .. "Details and the licence text are in THIRD_PARTY.md in the addon folder.")
        area:SetText(table.concat(lines, "\n"), true)
    end
end
