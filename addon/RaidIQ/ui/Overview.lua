-- Overview: the character, the worn gear, the baselines and where the player is in the process.

local _, ns = ...
local UI = ns.UI

local GEAR_WIDTH = 424

---The worn item of a slot as a table row. "empty" is only said when the client says so.
---@return table row { slot, slotId, label, link, itemId, enchantId }
function UI.WornRow(slot)
    local row = { slot = slot.key, slotId = slot.id }
    local link = GetInventoryItemLink("player", slot.id)
    if ns.IsSecret(link) then
        row.label = "hidden by the game right now"
        return row
    end
    link = ns.String(link)
    local item = ns.ParseItemLink(link)
    if item then
        row.link, row.label = link, link
        row.itemId, row.enchantId = item.itemId, item.enchantId
    elseif GetInventoryItemID and GetInventoryItemID("player", slot.id) then
        row.label = "still loading"
    else
        row.label = "empty"
    end
    return row
end

---The snapshot keeps the item, enchant, suffix and gems of a slot as "item:enchant:suffix:gems".
local function SnapshotEnchant(record, row)
    local saved = ns.List(ns.List(record.equipped)[row.slot])
    local itemId, enchantId = (ns.String(saved.key) or ""):match("^(%d+):(%d+):")
    if tonumber(itemId) ~= row.itemId then return nil end
    return tonumber(enchantId)
end

UI.pages.overview = function(page)
    local character = UI.CreateLine(page, UI.PAGE_WIDTH, 18, "normal")
    character:SetPoint("TOPLEFT")

    local grid = UI.CreateTable(page, { width = GEAR_WIDTH, rows = #ns.SLOTS, rowHeight = 18 })
    grid:SetPoint("TOPLEFT", 0, -24)
    grid:SetColumns({
        { key = "slot", label = "Worn now", width = 76, text = function(row) return ns.SlotLabel(row.slot) end },
        { key = "item", label = "Item", width = 186, text = function(row) return row.label end },
        { key = "enchant", label = "Enchant", width = 134, text = function(row) return row.enchant end },
    })

    local help = UI.CreateTextArea(page, GEAR_WIDTH, 128)
    help:SetPoint("TOPLEFT", 0, -24 - UI.TableHeight(#ns.SLOTS, 18) - 10)

    local panel = UI.CreatePanel(page)
    panel:SetPoint("TOPRIGHT", 0, -24)
    panel:SetSize(UI.PAGE_WIDTH - GEAR_WIDTH - 10, UI.PAGE_HEIGHT - 24 - 32)
    local info = UI.CreateTextArea(panel, UI.PAGE_WIDTH - GEAR_WIDTH - 26, UI.PAGE_HEIGHT - 24 - 32 - 16)
    info:SetPoint("TOPLEFT", 8, -8)

    local sync = UI.CreateButton(page, "Take snapshot", 140, function() ns.Sync() end)
    sync:SetPoint("BOTTOMLEFT")
    local reload = UI.CreateButton(page, "Reload UI", 140, function() ReloadUI() end)
    reload:SetPoint("LEFT", sync, "RIGHT", 8, 0)

    local function Steps(state)
        local lines = {}
        for i, step in ipairs(UI.STEPS) do
            local mark = "to do"
            if i < state.step then mark = "done" elseif i == state.step then mark = "YOU ARE HERE" end
            local line = ("%d. %s [%s]"):format(i, step, mark)
            lines[i] = i == state.step and UI.Color(UI.GOLD, line) or line
        end
        return lines
    end

    function page:Refresh(state)
        local record, entry = state.record, state.entry
        local name = ns.Text(record.name) or ns.Text(UnitName("player")) or "Unknown character"
        local realm, class = ns.Text(record.realm), ns.Text((UnitClass("player")))
        local level = ns.Number(UnitLevel("player"))
        local parts = { realm and (name .. " (" .. realm .. ")") or name }
        if class then parts[#parts + 1] = (level and ("Level %d "):format(level) or "") .. class end
        parts[#parts + 1] = "Snapshot: " .. UI.SnapshotText(state)
        character:SetText(table.concat(parts, ns.DOT))

        local rows, enchants = {}, {}
        for i, slot in ipairs(ns.SLOTS) do
            local row = UI.WornRow(slot)
            if row.itemId then
                local enchantId = row.enchantId or SnapshotEnchant(record, row)
                row.enchant = "none"
                if enchantId and enchantId > 0 then
                    local known = ns.EnchantInfo(enchantId, slot.key)
                    row.enchant = known and known.name or ("ID " .. enchantId)
                    local effect = known and known.text ~= "" and (known.text:sub(1, 1):upper() .. known.text:sub(2))
                        or (known and "The game data does not describe its effect." or "Not in the game data RaidIQ ships with.")
                    enchants[#enchants + 1] = ns.SlotLabel(slot.key) .. ": " .. UI.Color(UI.GREEN, known and known.full or ("Enchant ID " .. enchantId))
                        .. "\n    " .. effect
                end
            end
            rows[i] = row
        end
        grid:SetList(rows)

        local lines = { UI.Color(UI.GOLD, "How it works") }
        for _, line in ipairs(Steps(state)) do lines[#lines + 1] = line end
        lines[#lines + 1] = "Next: " .. state.next
        lines[#lines + 1] = ""
        lines[#lines + 1] = UI.Color(UI.GOLD, "Enchants you wear")
        if #enchants == 0 then lines[#lines + 1] = "None." end
        for _, line in ipairs(enchants) do lines[#lines + 1] = line end
        lines[#lines + 1] = ""
        lines[#lines + 1] = UI.Color(UI.GOLD, "Results")
        lines[#lines + 1] = UI.Color(state.color, state.word) .. ns.DASH .. state.sentence
        if state.usable then
            lines[#lines + 1] = "Computed: " .. UI.When(entry.computedAt)
            lines[#lines + 1] = "Preset: " .. (ns.Text(entry.preset) or "unknown")
            if ns.Text(entry.playstyle) then
                local how = "Simulated as: " .. ns.Text(entry.playstyle)
                if ns.Text(entry.pet) then how = how .. ", pet: " .. ns.Text(entry.pet) end
                lines[#lines + 1] = how .. " (change it on the Settings page)"
            end
            lines[#lines + 1] = ""
            lines[#lines + 1] = UI.Color(UI.GOLD, state.stale and "Baseline of your OLD gear, per engine" or "Baseline of your gear, per engine")
            for _, line in ipairs(UI.BaselineLines(entry)) do lines[#lines + 1] = line end
            lines[#lines + 1] = ""
            lines[#lines + 1] = UI.Color(UI.GOLD, "Sets worn when computed")
            for _, line in ipairs(UI.SetLines(entry)) do lines[#lines + 1] = line end
        end
        info:SetText(table.concat(lines, "\n"), true)

        local bank = record.bank
        local scanned = type(bank) == "table" and ns.String(bank.scannedAt)
        help:SetText("Bank: " .. (scanned and ("last read " .. UI.When(scanned)) or "not read yet. Open your bank once to include it.")
            .. "\n\nThe game saves a snapshot to disk only at a /reload or a logout. Take a snapshot, then press Reload UI."
            .. "\n\nWithout the companion: open Export, press Ctrl+C and paste the text into the website.", true)
    end
end
