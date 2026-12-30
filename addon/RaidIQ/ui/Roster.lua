-- Roster check: the guild roster the game shows, filtered by rank, beside the results each member has uploaded.
-- It answers "who has not submitted, and who is on old engines?". It only shows; nothing is sent or announced.
-- The roster is what this client last saw in game (names, ranks, classes; notes are never read). The results
-- are the `guild` table the companion downloads. Other people wrote it, so nothing in it is trusted.

local _, ns = ...
local UI = ns.UI

local MAX_RANKS = 10 -- the game allows ten guild ranks
local RANKS_PER_ROW = 5
local ROWS = 17
local OLD_SECONDS = 7 * 86400

local NO_ROSTER = UI.Color(UI.GOLD, "No guild roster yet")
    .. "\n\nThis page lists your guild's members by rank and shows who has uploaded simulated results."
    .. "\n\nThe roster is read from the game. Open the guild window once (press J), then come back here."

--------------------------------------------------------------------------------
-- Data
--------------------------------------------------------------------------------

---One key for a character however it is written. This game shows a character as "Waza Wuwu" in the guild
---roster, while results carry the name "Waza" and the realm "Wuwu"; elsewhere it is "Waza-Wuwu". All three
---give "wazawuwu".
local function Key(name, realm)
    name = ns.String(name)
    if not name then return nil end
    local key = (name .. (ns.String(realm) or "")):lower():gsub("[%s%p]", "")
    return key ~= "" and key or nil
end

---The roster of the guild this character is in, or else the one scanned last.
local function ReadRoster()
    local rosters = ns.List(ns.db and ns.db.rosters)
    local guildName = ns.String((ns.Try(GetGuildInfo, "player")))
    local best
    for _, roster in pairs(rosters) do
        if type(roster) == "table" and type(roster.members) == "table" then
            if guildName and roster.guild == guildName then return roster end
            if not best or (ns.String(roster.scannedAt) or "") > (ns.String(best.scannedAt) or "") then best = roster end
        end
    end
    return best
end

---Uploaded results by character key.
local function Submissions()
    local byKey = {}
    local guild = UI.ReadGuild()
    for _, member in ipairs(ns.List(guild and guild.members)) do
        if type(member) == "table" then
            local key = Key(member.name, member.realm)
            if key then byKey[key] = member end
        end
    end
    return byKey, guild
end

---Roster entries that are usable: a table with a name.
local function Members(roster)
    local list = {}
    for _, member in ipairs(ns.List(roster.members)) do
        if type(member) == "table" and ns.String(member.name) then list[#list + 1] = member end
    end
    return list
end

---The ranks of a roster in the game's order, each with its number of members.
local function Ranks(roster)
    local byName, list = {}, {}
    for _, member in ipairs(Members(roster)) do
        do
            local name = ns.String(member.rankName) or "No rank"
            local rank = byName[name]
            if not rank then
                rank = { name = name, index = ns.Number(member.rankIndex) or 99, count = 0 }
                byName[name] = rank
                list[#list + 1] = rank
            end
            rank.count = rank.count + 1
        end
    end
    table.sort(list, function(a, b)
        if a.index ~= b.index then return a.index < b.index end
        return a.name < b.name
    end)
    return list
end

local function Capitalized(value)
    local text = ns.Text(value)
    return text and (text:lower():gsub("(%a)(%w*)", function(first, rest) return first:upper() .. rest end))
end

---One row per roster member of the ticked ranks.
local function BuildRows(roster, ticked, onlyMissing)
    local submissions = Submissions()
    local rows, total, submitted = {}, 0, 0
    for _, member in ipairs(Members(roster)) do
        local rankName = ns.String(member.rankName) or "No rank"
        if ticked[rankName] then
            total = total + 1
            -- The roster's name usually is the whole character already; otherwise its realm completes it.
            local result = submissions[Key(member.name) or ""] or submissions[Key(member.name, roster.realm) or ""]
            if result then submitted = submitted + 1 end
            if not (onlyMissing and result) then
                local name = ns.String(member.name) or "Unknown"
                rows[#rows + 1] = {
                    name = name:match("^([^-]+)") or name,
                    rank = rankName,
                    rankIndex = ns.Number(member.rankIndex) or 99,
                    class = Capitalized(member.class) or "unknown",
                    level = ns.Number(member.level),
                    result = result,
                }
            end
        end
    end
    -- Who has not submitted comes first; then by rank as the game orders them, then by name.
    table.sort(rows, function(a, b)
        if (a.result == nil) ~= (b.result == nil) then return a.result == nil end
        if a.rankIndex ~= b.rankIndex then return a.rankIndex < b.rankIndex end
        return a.name < b.name
    end)
    return rows, total, submitted
end

--------------------------------------------------------------------------------
-- Cells
--------------------------------------------------------------------------------

local function SubmittedCell(row)
    return row.result and UI.Color(UI.GREEN, "Yes") or UI.Color(UI.RED, "NO")
end

---When the member's results were last simulated, in GMT+8, and how long ago; orange when older than a week.
local function UpdatedCell(row)
    local result = row.result
    if not result then return "-" end
    local stamp, age = UI.StampGmt8(result.computedAt), UI.Age(result.computedAt)
    if not stamp then return UI.Color(UI.ORANGE, "unknown") end
    local text = stamp
    if age then text = text .. " (" .. age:gsub("less than a minute", "1 minute"):gsub(" ago$", "") .. ")" end
    if (UI.AgeSeconds(result.computedAt) or 0) > OLD_SECONDS then return UI.Color(UI.ORANGE, "OLD " .. text) end
    return text
end

local function SpecCell(row)
    return row.result and Capitalized(row.result.spec) or "-"
end

local function RaidIQCell(row)
    if not row.result then return "-" end
    return (UI.MemberVersions(row.result)) or UI.Color(UI.ORANGE, "unknown")
end

local function EnginesCell(row)
    if not row.result then return "-" end
    local differs, text, compared = UI.CompareEngines(row.result)
    if differs == nil then return UI.Color(UI.ORANGE, "unknown") end
    if differs then return UI.Color(UI.ORANGE, "differs: " .. text) end
    if compared then return "same as yours" end
    return text
end

--------------------------------------------------------------------------------
-- Page
--------------------------------------------------------------------------------

UI.pages.roster = function(page)
    local nothing = UI.CreateText(page, UI.PAGE_WIDTH)
    nothing:SetPoint("TOPLEFT")

    local note = UI.CreateLine(page, UI.PAGE_WIDTH, 16)
    note:SetPoint("BOTTOMLEFT")
    note:SetText("Healers and tanks are not simulated, so they show as not submitted. Nothing here is announced or sent.")

    local body = CreateFrame("Frame", nil, page)
    body:SetPoint("TOPLEFT")
    body:SetPoint("BOTTOMRIGHT", 0, 20)

    local settings = ns.db.settings
    if type(settings.rosterRanks) ~= "table" then settings.rosterRanks = {} end
    local ticked = settings.rosterRanks -- [rank name] = true
    local onlyMissing = settings.rosterOnlyMissing == true
    local Show

    local heading = UI.CreateLine(body, UI.PAGE_WIDTH, 16)
    heading:SetPoint("TOPLEFT")

    local pick = UI.CreateLine(body, UI.PAGE_WIDTH, 16)
    pick:SetPoint("TOPLEFT", 0, -20)
    pick:SetText(UI.Color(UI.GOLD, "Ranks to check:"))

    local width = math.floor(UI.PAGE_WIDTH / RANKS_PER_ROW) - 4
    local rankButtons = {}
    for i = 1, MAX_RANKS do
        local button
        button = UI.CreateButton(body, "", width, function()
            if not button.rank then return end
            ticked[button.rank] = not ticked[button.rank] or nil
            Show()
        end)
        button.label:SetJustifyH("LEFT")
        button:SetPoint("TOPLEFT", ((i - 1) % RANKS_PER_ROW) * (width + 4), -40 - math.floor((i - 1) / RANKS_PER_ROW) * 26)
        rankButtons[i] = button
    end

    local all = UI.CreateButton(body, "Tick all", 80, function()
        for _, button in ipairs(rankButtons) do
            if button.rank then ticked[button.rank] = true end
        end
        Show()
    end)
    all:SetPoint("TOPLEFT", 0, -96)
    local none = UI.CreateButton(body, "Untick all", 80, function()
        for name in pairs(ticked) do ticked[name] = nil end
        Show()
    end)
    none:SetPoint("TOPLEFT", 84, -96)
    local missing = UI.CreateToggle(body, "Show only who has not submitted", 250, function(on)
        onlyMissing = on
        settings.rosterOnlyMissing = on
        Show()
    end)
    missing:SetPoint("TOPLEFT", 172, -96)
    missing:SetOn(onlyMissing)

    local summary = UI.CreateLine(body, UI.PAGE_WIDTH, 16)
    summary:SetPoint("TOPLEFT", 0, -126)

    local grid = UI.CreateTable(body, { width = UI.PAGE_WIDTH, rows = ROWS })
    grid:SetPoint("TOPLEFT", 0, -146)
    local hint = UI.CreateText(grid, UI.PAGE_WIDTH - 60)
    hint:SetPoint("TOPLEFT", 14, -34)
    local columns = {
        { key = "name", label = "Character", width = 100, text = function(row) return row.name end },
        { key = "rank", label = "Rank", width = 80, text = function(row) return row.rank end },
        { key = "class", label = "Class", width = 62, text = function(row) return row.class end },
        { key = "spec", label = "Spec", width = 80, text = SpecCell },
        { key = "submitted", label = "Sent", width = 36, text = SubmittedCell },
        { key = "updated", label = "Last updated (GMT+8)", width = 176, text = UpdatedCell },
        { key = "raidiq", label = "RaidIQ", width = 50, text = RaidIQCell },
    }
    local used = 30
    for _, column in ipairs(columns) do used = used + column.width end
    columns[#columns + 1] = { key = "engines", label = "Engines", width = UI.PAGE_WIDTH - used, text = EnginesCell }
    grid:SetColumns(columns)

    local roster

    function Show()
        if not roster then return end
        local ranks = Ranks(roster)
        for i, button in ipairs(rankButtons) do
            local rank = ranks[i]
            button.rank = rank and rank.name
            button:SetShown(rank ~= nil)
            if rank then
                button.label:SetText((ticked[rank.name] and "[x] " or "[  ] ") .. ("%s (%d)"):format(rank.name, rank.count))
            end
        end
        local rows, total, submitted = BuildRows(roster, ticked, onlyMissing)
        local _, guild = Submissions()
        if total == 0 then
            summary:SetText("")
            hint:SetText("Tick one or more ranks above to list their members.")
        else
            local missingCount = total - submitted
            local line = ("Submitted: %d of %d"):format(submitted, total) .. ns.DOT
                .. (missingCount == 0 and UI.Color(UI.GREEN, "everyone has submitted")
                    or UI.Color(UI.RED, ("%d not submitted"):format(missingCount)))
            if not guild then line = line .. ns.DOT .. UI.Color(UI.ORANGE, "no guild results loaded yet") end
            summary:SetText(line)
            hint:SetText(#rows == 0 and "Everyone in the ticked ranks has submitted." or "")
        end
        grid:SetList(rows, true)
    end

    function page:Refresh()
        roster = ReadRoster()
        body:SetShown(roster ~= nil)
        nothing:SetText(roster and "" or NO_ROSTER)
        if not roster then return end
        local count = #Members(roster)
        local when = ns.String(roster.scannedAt) and UI.Age(roster.scannedAt)
        local _, guild = Submissions()
        local results = "guild results not loaded"
        if guild then
            local fetched = ns.String(guild.fetchedAt) and UI.When(guild.fetchedAt)
            results = "guild results updated " .. (fetched or "at an unknown time")
        end
        heading:SetText(UI.Color(UI.GOLD, ns.Text(roster.guild) or "Guild") .. ns.DOT
            .. ("%d members, roster read %s"):format(count, when or "at an unknown time") .. ns.DOT .. results)
        Show()
    end

    ---Ask the game for a fresh roster; the list redraws when it arrives.
    function page.OnOpen()
        if C_GuildInfo and C_GuildInfo.GuildRoster then
            ns.Try(C_GuildInfo.GuildRoster)
        elseif GuildRoster then
            ns.Try(GuildRoster)
        end
    end
end
