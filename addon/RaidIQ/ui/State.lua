-- Where the player is between "no snapshot" and "results shown", in words.
-- Every page and the status strip read the same state, so they can't contradict each other.

local _, ns = ...
local UI = ns.UI

--------------------------------------------------------------------------------
-- Time
--------------------------------------------------------------------------------

---Seconds since 1970 of a time such as 2026-12-28T09:30:00Z. Not through time(), which uses the local zone.
local function IsoSeconds(text)
    text = ns.String(text)
    if not text then return nil end
    local year, month, day, hour, minute, second = text:match("^(%d+)%-(%d+)%-(%d+)T(%d+):(%d+):(%d+)")
    if not year then return nil end
    year, month, day = tonumber(year), tonumber(month), tonumber(day)
    if month <= 2 then year, month = year - 1, month + 12 end
    local days = 365 * year + math.floor(year / 4) - math.floor(year / 100) + math.floor(year / 400)
        + math.floor((153 * (month - 3) + 2) / 5) + day - 1 - 719468
    return days * 86400 + tonumber(hour) * 3600 + tonumber(minute) * 60 + tonumber(second)
end

local function Count(number, unit)
    return ("%d %s%s ago"):format(number, unit, number == 1 and "" or "s")
end

---Seconds since a time in the results, or nil when it can't be read or lies in the future.
function UI.AgeSeconds(text)
    local at, now = IsoSeconds(text), IsoSeconds(ns.UtcNow())
    if not at or not now then return nil end
    local seconds = now - at
    return seconds >= -60 and seconds or nil
end

---"5 minutes ago", or nil when the time can't be read or lies in the future.
function UI.Age(text)
    local seconds = UI.AgeSeconds(text)
    if not seconds then return nil end
    if seconds < 60 then return "less than a minute ago" end
    if seconds < 3600 then return Count(math.floor(seconds / 60), "minute") end
    if seconds < 86400 then return Count(math.floor(seconds / 3600), "hour") end
    return Count(math.floor(seconds / 86400), "day")
end

---"2026-12-28 09:30 UTC (5 minutes ago)"
function UI.When(text)
    local shown = ns.Text(text)
    if not shown then return "unknown time" end
    local day, clock = shown:match("^(%d+%-%d+%-%d+)T(%d+:%d+)")
    if day then shown = day .. " " .. clock .. " UTC" end
    local age = UI.Age(text)
    return age and (shown .. " (" .. age .. ")") or shown
end

local MONTHS = { "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec" }

---"29 Dec 03:45" in GMT+8 (the guild's time) for a UTC time of the results, or nil when it can't be read.
function UI.StampGmt8(text)
    local seconds = IsoSeconds(text)
    if not seconds then return nil end
    seconds = seconds + 8 * 3600
    local days = math.floor(seconds / 86400)
    local rest = seconds - days * 86400
    -- Days since 1970 to a calendar date.
    local z = days + 719468
    local era = math.floor(z / 146097)
    local doe = z - era * 146097
    local yoe = math.floor((doe - math.floor(doe / 1460) + math.floor(doe / 36524) - math.floor(doe / 146096)) / 365)
    local doy = doe - (365 * yoe + math.floor(yoe / 4) - math.floor(yoe / 100))
    local mp = math.floor((5 * doy + 2) / 153)
    local day = doy - math.floor((153 * mp + 2) / 5) + 1
    local month = mp < 10 and mp + 3 or mp - 9
    return ("%d %s %02d:%02d"):format(day, MONTHS[month], math.floor(rest / 3600), math.floor(rest % 3600 / 60))
end

--------------------------------------------------------------------------------
-- State
--------------------------------------------------------------------------------

UI.STEPS = {
    "Snapshot taken",
    "Reload, so the game saves the snapshot",
    "The companion simulates it on your PC",
    "Reload, so the game reads the results",
    "Results shown",
}

---What has to happen before results for the worn gear can appear.
local function WaitingStep(state)
    if not state.snapshotAt then
        return 1, "Press Take snapshot on the Overview page, then type /reload."
    elseif state.gearHash and state.record.gearHash ~= state.gearHash then
        return 1, "Your gear is newer than your snapshot. Press Take snapshot on the Overview page, then type /reload."
    elseif state.unsaved then
        return 2, "Type /reload so the companion can read your snapshot."
    end
    return 3, "In the RaidIQ companion press Simulate now. When it says results are ready, type /reload."
end

---@return table state
---  word, color, sentence: the condition of the results in words
---  step, next: position in UI.STEPS (6 = all done) and what the player should do
---  usable: whether the item results can be shown
function UI.ReadState()
    local record = ns.CharacterRecord()
    local entry, problem = ns.Results()
    local state = {
        record = record,
        entry = entry,
        snapshotAt = ns.String(record.snapshotAt),
        gearHash = ns.WornGearHash(),
    }
    -- The game only writes saved data at a reload, so a snapshot newer than this login isn't on disk yet.
    state.unsaved = state.snapshotAt ~= nil and ns.loadedAt ~= nil and state.snapshotAt >= ns.loadedAt

    if not entry then
        state.step, state.next = WaitingStep(state)
        state.color = UI.ORANGE
        if problem then
            state.word, state.sentence = "UNREADABLE", problem
            state.next = problem
        else
            state.word = "MISSING"
            state.sentence = "There are no results for this character yet."
        end
        return state
    end

    local statusText = ns.Text(entry.statusText)
    local newer = state.unsaved and state.snapshotAt > (ns.String(entry.snapshotAt) or "")
    state.stale = ns.ResultsStale(entry)
    state.simulated = ns.SnapshotSimulated(entry)

    if entry.status == "unsupported" or entry.status == "error" then
        state.color = UI.ORANGE
        if entry.status == "error" then
            state.word = "ERROR"
            state.sentence = statusText or "The simulation failed and gave no reason."
            state.next = "Press Take snapshot and type /reload to try again. "
                .. "If it stays, the companion's companion.log holds the details."
        else
            state.word = "NOT SUPPORTED"
            state.sentence = statusText or "This class and spec has no simulation settings yet."
            state.next = "Nothing to do. After a change of spec, take a new snapshot and type /reload."
        end
        state.step = 3
        if state.stale or newer then state.step, state.next = WaitingStep(state) end
        return state
    end

    state.usable = true
    state.sentence = statusText or (entry.status == "partial"
        and "The first engine has finished. The cross-check is still running." or "The simulation is finished.")
    local partial = entry.status == "partial"
    if state.stale then
        state.word, state.color = partial and "STALE and PARTIAL" or "STALE", UI.ORANGE
        state.sentence = "Your gear changed since these results were computed. The figures below are for your old gear."
        state.step, state.next = WaitingStep(state)
    elseif state.simulated == false then
        state.word, state.color = partial and "NEW SNAPSHOT and PARTIAL" or "NEW SNAPSHOT", UI.ORANGE
        state.sentence = "Your snapshot changed since these results (bags, talents or added items) and has not been simulated yet. "
            .. "The figures below are from the earlier snapshot."
        state.step, state.next = WaitingStep(state)
    elseif partial then
        state.word, state.color = "PARTIAL", UI.ORANGE
        state.step = 3
        state.next = "Keep the RaidIQ companion running. Type /reload when it says results are ready, for checked verdicts."
    elseif state.stale == nil then
        state.word, state.color = "NOT CHECKED", UI.ORANGE
        state.sentence = "Your worn gear could not be compared with these results, so they may be out of date. " .. state.sentence
        state.step = 6
        state.next = "Open this window again in a moment. If this stays, take a new snapshot and type /reload."
    else
        state.word, state.color = "FRESH", UI.GREEN
        state.step = 6
        state.next = "Nothing. The results match the gear you wear."
        if state.simulated then
            state.sentence = "This snapshot has already been simulated. " .. state.sentence
            state.next = "Nothing. This snapshot has already been simulated; running it again would give the same results."
        elseif newer then
            state.next = "Optional: your bags or talents may have changed. Type /reload to have the new snapshot simulated."
        end
    end
    return state
end

--------------------------------------------------------------------------------
-- Shared texts
--------------------------------------------------------------------------------

function UI.SnapshotText(state)
    if not state.snapshotAt then return "none yet" end
    local text = UI.Age(state.snapshotAt) or UI.When(state.snapshotAt)
    return text .. (state.unsaved and ", not saved to disk yet" or "")
end

---The two or three lines above every results page.
function UI.BannerText(state)
    local text = "Results: " .. UI.Color(state.color, state.word) .. ns.DASH .. state.sentence
    if state.usable then
        text = text .. "\n" .. UI.Color(UI.GREY, "Computed " .. UI.When(state.entry.computedAt)
            .. ns.DOT .. "Preset: " .. (ns.Text(state.entry.preset) or "unknown"))
        if state.simulated == true then
            text = text .. ns.DOT .. UI.Color(UI.GREEN, "Snapshot: already simulated")
        elseif state.simulated == false then
            text = text .. ns.DOT .. UI.Color(UI.ORANGE, "Snapshot: not simulated yet")
        end
    end
    return text
end

---What a results page shows when there is nothing to list.
function UI.NothingText(state)
    return UI.Color(UI.GOLD, "No item results to show") .. "\n\nResults: " .. UI.Color(state.color, state.word)
        .. ns.DASH .. state.sentence .. "\n\nWhat to do next: " .. state.next
end

---Engines of an entry that have a usable id, each once.
function UI.Engines(entry)
    local engines, seen = {}, {}
    for _, engine in ipairs(ns.List(entry and entry.engines)) do
        local id = type(engine) == "table" and ns.String(engine.id)
        if id and not seen[id] then
            seen[id] = true
            engines[#engines + 1] = { id = id, name = ns.EngineName(engine), data = engine }
        end
    end
    return engines
end

---Baseline lines, one per engine.
function UI.BaselineLines(entry)
    local lines = {}
    for _, engine in ipairs(UI.Engines(entry)) do
        local dps, stdErr = ns.Number(engine.data.baselineDps), ns.Number(engine.data.stdErr)
        local iterations = ns.Number(engine.data.iterations)
        local text = engine.name .. ": " .. (dps and ("%.1f DPS"):format(dps) or "no baseline figure")
        if dps and stdErr then text = text .. (" \194\177 %.2f"):format(stdErr) end
        if iterations then text = text .. (", %.0f iterations"):format(iterations) end
        lines[#lines + 1] = text
        lines[#lines + 1] = UI.Color(UI.GREY, "   version " .. (ns.Text(engine.data.version) or "not given"))
    end
    if #lines == 0 then lines[1] = "No engine baseline in the results." end
    return lines
end

---Worn sets as the results file words them.
function UI.SetLines(entry)
    local lines = {}
    for _, set in ipairs(ns.List(entry and entry.sets)) do lines[#lines + 1] = ns.Text(set) end
    if #lines == 0 then lines[1] = "No worn set in the results." end
    return lines
end

---A short, colored cell that says what an item does to set bonuses, in words: LOSES in red, GAINS in green,
---any other change in orange, and a grey dash for none. The full sentence stays in the detail panel.
function UI.SetCell(item, short)
    local change = ns.String(item.setChange)
    if not change then return UI.Color(UI.GREY, "no change") end
    local parts, worst = {}, UI.ORANGE
    for part in (change .. ";"):gmatch("%s*(.-)%s*;") do
        if part ~= "" then
            local name = part:match("^(.-)%s+%d+ to %d+") or part
            local lost = part:match("loses ([^,]+)")
            local gained = part:match("gains ([^,]+)")
            if lost then
                parts[#parts + 1] = "LOSES " .. lost .. (short and "" or (" " .. name))
                worst = UI.RED
            end
            if gained then
                parts[#parts + 1] = "GAINS " .. gained .. (short and "" or (" " .. name))
                if worst ~= UI.RED then worst = UI.GREEN end
            end
            if not lost and not gained and not short then
                parts[#parts + 1] = part
            end
        end
    end
    -- A lost bonus goes first, so it is never the part that gets cut off.
    table.sort(parts, function(a, b)
        local la, lb = a:sub(1, 5) == "LOSES", b:sub(1, 5) == "LOSES"
        if la ~= lb then return la end
        return false
    end)
    if #parts == 0 then return UI.Color(UI.GREY, "no bonus change") end
    return UI.Color(worst, table.concat(parts, "; "))
end

local function SetBreak(item)
    local sb = item.setBreak
    if type(sb) ~= "table" or type(sb.costPct) ~= "number" or type(sb.itemAlonePct) ~= "number" then return nil end
    return sb
end

---One figure of the set-break split for a table cell: "itemAlonePct" or "costPct". A dash when the item breaks no set.
function UI.SetBreakCell(item, field)
    local sb = SetBreak(item)
    if not sb then return UI.Color(UI.GREY, "-") end
    local value = sb[field]
    local color = value > 0 and UI.GREEN or value < 0 and UI.RED or UI.GREY
    return UI.Color(color, ("%+.2f%%"):format(value))
end

---The split in words, for the detail panel.
function UI.SetBreakLine(item)
    local sb = SetBreak(item)
    if not sb then return "Set-break split: none; this item breaks no set bonus, or the split was not simulated." end
    local engine = ns.Text(sb.engine) or "one engine"
    return ("Set-break split (%s): the item alone %+.2f%%, breaking the set %+.2f%% (plus or minus %.2f%%), net %+.2f%%. "
        .. "The set cost is simulated; the item-alone figure is the net minus that cost."):format(
        engine, sb.itemAlonePct, sb.costPct, tonumber(sb.stdErrPct) or 0, sb.itemAlonePct + sb.costPct)
end
