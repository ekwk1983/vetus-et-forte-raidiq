-- Items the player wants simulated on top of what the companion picks by itself (raid drops, bags, bank).
-- The list is saved per character; the companion reads it at the next /reload. Nothing here simulates anything.

local _, ns = ...

local GetItemInfo = (C_Item and C_Item.GetItemInfo) or GetItemInfo
local MAX = 200

---The saved list of item ids of this character.
function ns.Watchlist()
    local record = ns.CharacterRecord()
    if type(record.watch) ~= "table" then record.watch = {} end
    return record.watch
end

---The random affix ("of Shadow Wrath") the player's link had for an added item: [item id] = affix id.
function ns.WatchSuffixes()
    local record = ns.CharacterRecord()
    if type(record.watchSuffix) ~= "table" then record.watchSuffix = {} end
    return record.watchSuffix
end

---The affix id in an item link, or nil. The same item drops with many affixes, and only the link says which.
---@return number|nil suffix
---@return string|nil itemString the "item:..." part of the link, for the companion to read the affix from
local function SuffixId(text)
    local parsed = ns.ParseItemLink and ns.ParseItemLink(ns.String(text))
    if not parsed then return nil end
    -- Forever names the affix as a bonus id and leaves the suffix field empty; older links fill the field.
    local suffix = parsed.suffixId or (parsed.bonusIds and parsed.bonusIds[1]) or nil
    return suffix, suffix and ns.String(parsed.itemString) or nil
end

---The link each added item was added with: [item id] = "item:...". Only kept for items with an affix.
function ns.WatchLinks()
    local record = ns.CharacterRecord()
    if type(record.watchLink) ~= "table" then record.watchLink = {} end
    return record.watchLink
end

---An item id from a link, a number, or a name the client already knows.
local function ItemId(text)
    text = ns.String(text)
    if not text then return nil end
    local id = tonumber(text:match("item:(%d+)") or text:match("^%s*(%d+)%s*$") or "")
    if id then return id end
    local _, link = ns.Try(GetItemInfo, text)
    link = ns.String(link)
    return link and tonumber(link:match("item:(%d+)") or "") or nil
end

local function Label(id)
    local suffix = ns.WatchSuffixes()[id]
    local name, link = ns.Try(GetItemInfo, ns.WatchLinks()[id] or (suffix and ("item:%d:0:0:0:0:0:%d"):format(id, suffix)) or id)
    return ns.String(link) or ns.String(name) or ("item " .. id)
end

---Items the player took off their results: the companion no longer simulates them, even while they are in
---the bags or drop in a raid. /raidiq add brings one back.
function ns.HiddenItems()
    local record = ns.CharacterRecord()
    if type(record.hidden) ~= "table" then record.hidden = {} end
    return record.hidden
end

local function Find(list, id)
    for index, value in ipairs(list) do
        if value == id then return index end
    end
end

function ns.WatchAdd(text)
    local id = ItemId(text)
    if not id then
        ns.Print("That item was not recognised. Shift-click the item into the command, or use its number: /raidiq add 12345")
        return
    end
    local list = ns.Watchlist()
    local hidden = ns.HiddenItems()
    local wasHidden = Find(hidden, id)
    if wasHidden then table.remove(hidden, wasHidden) end
    local suffix, itemString = SuffixId(text)
    local suffixes, links = ns.WatchSuffixes(), ns.WatchLinks()
    if Find(list, id) and suffix and suffixes[id] ~= suffix then
        -- The same item with another affix: the new affix replaces the old one.
        suffixes[id], links[id] = suffix, itemString
        ns.Print("Changed to " .. Label(id) .. ". Type /reload so the companion simulates it.")
    elseif Find(list, id) then
        ns.Print(Label(id) .. " is already on your list.")
    elseif #list >= MAX then
        ns.Print("Your list is full (" .. MAX .. " items). Remove one first: /raidiq remove <item>")
    else
        list[#list + 1] = id
        suffixes[id], links[id] = suffix, itemString
        ns.Print("Added " .. Label(id) .. ". Type /reload so the companion simulates it; its result appears on the Upgrades page.")
    end
end

function ns.WatchRemove(text)
    local id = ItemId(text)
    local list = ns.Watchlist()
    local index = id and Find(list, id)
    if not id then
        ns.Print("That item was not recognised. Shift-click the item into the command, or use its number: /raidiq remove 12345")
        return
    end
    if not index then
        -- Not added by hand: it is in the results because it is in the bags or bank, or drops in a raid.
        local hidden = ns.HiddenItems()
        if Find(hidden, id) then
            ns.Print(Label(id) .. " is already taken off your results.")
        elseif #hidden >= MAX then
            ns.Print("You have taken " .. MAX .. " items off your results; that is the most.")
        else
            hidden[#hidden + 1] = id
            ns.Print("Took " .. Label(id) .. " off your results. It leaves after the next /reload and companion run. "
                .. "/raidiq add brings it back.")
        end
        return
    end
    local label = Label(id)
    table.remove(list, index)
    ns.WatchSuffixes()[id] = nil
    ns.WatchLinks()[id] = nil
    ns.Print("Removed " .. label .. ". It leaves the results after the next /reload and companion run.")
end

---Print the list, and for each item what the latest results say about it.
function ns.WatchPrint()
    local list = ns.Watchlist()
    if #list == 0 then
        ns.Print("You have added no items. /raidiq add <item link or number> adds one to the simulations.")
        return
    end
    local entry = ns.Results()
    local byId, missing = {}, {}
    if entry then
        for _, item in ipairs(ns.ResultItems(entry)) do byId[item.itemId] = item end
        for _, item in ipairs(ns.List(entry.customNotSimulated)) do
            if type(item) == "table" and ns.Number(item.itemId) then missing[item.itemId] = ns.String(item.reason) or "no reason given" end
        end
    end
    ns.Print("Items you added (" .. #list .. "):")
    for _, id in ipairs(list) do
        local state
        if byId[id] then
            state = ns.ResultLine(entry, byId[id])
        elseif missing[id] then
            state = "not simulated: " .. missing[id]
        else
            state = "no result yet: /reload, then wait for the companion"
        end
        ns.Print("  " .. Label(id) .. ns.DASH .. state)
    end
end
