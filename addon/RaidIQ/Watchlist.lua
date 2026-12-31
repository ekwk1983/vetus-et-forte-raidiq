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
local function SuffixId(text)
    local parsed = ns.ParseItemLink and ns.ParseItemLink(ns.String(text))
    return parsed and parsed.suffixId or nil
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
    local name, link = ns.Try(GetItemInfo, suffix and ("item:%d:0:0:0:0:0:%d"):format(id, suffix) or id)
    return ns.String(link) or ns.String(name) or ("item " .. id)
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
    local suffix, suffixes = SuffixId(text), ns.WatchSuffixes()
    if Find(list, id) and suffix and suffixes[id] ~= suffix then
        -- The same item with another affix: the new affix replaces the old one.
        suffixes[id] = suffix
        ns.Print("Changed to " .. Label(id) .. ". Type /reload so the companion simulates it.")
    elseif Find(list, id) then
        ns.Print(Label(id) .. " is already on your list.")
    elseif #list >= MAX then
        ns.Print("Your list is full (" .. MAX .. " items). Remove one first: /raidiq remove <item>")
    else
        list[#list + 1] = id
        suffixes[id] = suffix
        ns.Print("Added " .. Label(id) .. ". Type /reload so the companion simulates it; its result appears on the Upgrades page.")
    end
end

function ns.WatchRemove(text)
    local id = ItemId(text)
    local list = ns.Watchlist()
    local index = id and Find(list, id)
    if not index then
        ns.Print("That item is not on your list. /raidiq added shows the list.")
        return
    end
    local label = Label(id)
    table.remove(list, index)
    ns.WatchSuffixes()[id] = nil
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
