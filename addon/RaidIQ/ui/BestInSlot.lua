-- Best in slot: the best simulated item per slot, and the best configuration the companion evaluated.

local _, ns = ...
local UI = ns.UI

local PAIRS = { finger1 = "finger2", finger2 = "finger1", trinket1 = "trinket2", trinket2 = "trinket1" }

---The upgrade with the highest average percent per slot, and which slots have any result.
local function BestPerSlot(entry, engines)
    local best, value, simulated = {}, {}, {}
    for _, item in ipairs(ns.ResultItems(entry)) do
        local slot = ns.String(item.slot)
        if slot then
            simulated[slot] = true
            local mean = item.direction == "upgrade" and UI.MeanPercent(item, engines)
            if mean and (not best[slot] or mean > value[slot]) then best[slot], value[slot] = item, mean end
        end
    end
    return best, simulated
end

---Why a slot has no better item. Rings and trinkets are listed for one slot of the pair only.
local function NoItemText(slot, simulated, stale)
    -- After a gear change the results can't say anything about what is worn now.
    if simulated[slot] then return stale and "Nothing beat your old item" or "Keep what you wear" end
    local other = PAIRS[slot]
    if other and simulated[other] then return "Compared in " .. ns.SlotLabel(other) .. " only" end
    return "Nothing simulated for this slot"
end

local function BestText(entry, engines)
    local best = entry.best
    local lines = {
        "Get: the order to chase these items, #1 is the biggest gain. The figures are net: where an item breaks "
            .. "a set bonus, the loss (Set cost) is already deducted.",
        UI.Color(UI.GOLD, "Best configuration evaluated (not a proven optimum)"),
    }
    if type(best) ~= "table" then
        lines[#lines + 1] = "The results hold no combined configuration."
        return table.concat(lines, "\n")
    end
    local figures = {}
    for _, engine in ipairs(engines) do figures[#figures + 1] = engine.name .. " " .. UI.PercentCell(best, engine.id) end
    lines[#lines + 1] = "All changes together: " .. (#figures > 0 and table.concat(figures, ns.DOT) or "no figure")
    local note = ns.Text(best.note)
    if note then lines[#lines + 1] = note end
    local listed = false
    for _, change in ipairs(ns.List(best.changes)) do
        if type(change) == "table" then
            listed = true
            lines[#lines + 1] = ("%s: %s -> %s"):format(ns.SlotLabel(change.slot),
                ns.Text(change.from) or "empty slot", ns.Text(change.to) or "empty slot")
        end
    end
    if not listed then lines[#lines + 1] = "No changes listed." end
    return table.concat(lines, "\n")
end

UI.pages.bis = function(page)
    local banner = UI.CreateText(page, UI.PAGE_WIDTH)
    banner:SetPoint("TOPLEFT")
    banner:SetHeight(42)
    local nothing = UI.CreateText(page, UI.PAGE_WIDTH - 40, "normal")
    nothing:SetPoint("TOPLEFT", 0, -10)

    local body = CreateFrame("Frame", nil, page)
    body:SetPoint("TOPLEFT", 0, -46)
    body:SetPoint("BOTTOMRIGHT")
    local grid = UI.CreateTable(body, { width = UI.PAGE_WIDTH, rows = #ns.SLOTS, rowHeight = 18 })
    grid:SetPoint("TOPLEFT")
    local panelTop = UI.TableHeight(#ns.SLOTS, 18) + 6
    local panelHeight = UI.PAGE_HEIGHT - 46 - panelTop
    local panel = UI.CreatePanel(body)
    panel:SetPoint("TOPLEFT", 0, -panelTop)
    panel:SetSize(UI.PAGE_WIDTH, panelHeight)
    local best = UI.CreateTextArea(panel, UI.PAGE_WIDTH - 16, panelHeight - 12)
    best:SetPoint("TOPLEFT", 8, -6)

    local engines

    local function BuildColumns()
        local columns = {
            { key = "slot", label = "Slot", width = 66, text = function(row) return ns.SlotLabel(row.slot) end },
            -- Which slot to fill first: 1 is the biggest net gain (a broken set bonus already deducted).
            { key = "priority", label = "Get", width = 30, right = true,
                text = function(row) return row.priority and UI.Color(row.priority == 1 and UI.GREEN or UI.GOLD, "#" .. row.priority) or "" end },
            { key = "worn", label = "Worn now", width = 124, text = function(row) return row.label end },
            { key = "best", label = "Best simulated", width = 150,
                text = function(row) return row.item and ns.ItemLabel(row.item) or row.none end },
        }
        for i = 1, math.min(#engines, 3) do
            local id = engines[i].id
            columns[#columns + 1] = { key = id, label = engines[i].name, width = 74, right = true,
                text = function(row) return row.item and UI.PercentCell(row.item, id) or "-" end }
        end
        -- The engine figures are net: the whole loadout was simulated, so a broken set bonus is already taken off.
        -- This column says how much of the figure that deduction is; the item alone is in the line under the table.
        columns[#columns + 1] = { key = "setCost", label = "Set cost", width = 58, right = true,
            text = function(row) return row.item and UI.SetBreakCell(row.item, "costPct") or "-" end }
        local used = 30 + 78
        for _, column in ipairs(columns) do used = used + column.width end
        columns[#columns + 1] = { key = "verdict", label = "Verdict", width = UI.PAGE_WIDTH - used,
            text = function(row) return row.verdict end }
        columns[#columns + 1] = { key = "mark", label = "Class", width = 78,
            text = function(row) return row.item and UI.IsPersonalBis(row.item) and "Personal BiS" or "" end }
        grid:SetColumns(columns)
    end

    function page:Refresh(state)
        banner:SetShown(state.usable == true)
        body:SetShown(state.usable == true)
        nothing:SetText(state.usable and "" or UI.NothingText(state))
        if not state.usable then return end
        banner:SetText(UI.BannerText(state))

        local entry = state.entry
        if not engines then
            engines = UI.Engines(entry)
            BuildColumns()
        end
        local perSlot, simulated = BestPerSlot(entry, engines)
        local rows = {}
        for i, slot in ipairs(ns.SLOTS) do
            local row = UI.WornRow(slot)
            local item = perSlot[slot.key]
            row.item = item
            row.verdict = "-"
            if not item then
                row.none = NoItemText(slot.key, simulated, state.stale)
            elseif state.stale and ns.Number(item.replacesId) ~= row.itemId then
                row.verdict = "Stale: old gear"
            else
                row.verdict = ns.VerdictText(item, true)
            end
            rows[i] = row
        end
        -- Priority: the slots with a better item, biggest average net gain first.
        local ranked = {}
        for _, row in ipairs(rows) do
            if row.item then ranked[#ranked + 1] = row end
        end
        table.sort(ranked, function(a, b)
            local ma, mb = UI.MeanPercent(a.item, engines) or 0, UI.MeanPercent(b.item, engines) or 0
            if ma ~= mb then return ma > mb end
            return a.slot < b.slot
        end)
        for index, row in ipairs(ranked) do row.priority = index end
        grid:SetList(rows)
        best:SetText(BestText(entry, engines), true)
    end

    function page:DrawRows() grid:Draw() end
end
