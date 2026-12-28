-- Adds the RaidIQ result to the tooltip of items that have one for this character.

local _, ns = ...

local STALE_SECONDS = 2

local index, entry             -- built once: results only change at a reload
local stale, staleCheckedAt

local function BuildIndex()
    index = {}
    entry = ns.Results()
    if not entry then return end
    for _, item in ipairs(ns.ResultItems(entry)) do
        local list = index[item.itemId]
        if not list then
            list = {}
            index[item.itemId] = list
        end
        list[#list + 1] = item
    end
end

---Tooltips refresh often, so the worn gear is only looked at every few seconds.
local function IsStale()
    local now = GetTime()
    if not staleCheckedAt or now - staleCheckedAt > STALE_SECONDS then
        stale = ns.ResultsStale(entry)
        staleCheckedAt = now
    end
    return stale
end

local function AddLines(tooltip, itemId)
    if not ns.db or not ns.db.settings.showTooltips then return end
    itemId = ns.Number(itemId)
    if not itemId then return end
    if not index then BuildIndex() end
    local items = index[itemId]
    if not items then return end

    local suffix = IsStale() and " (stale: your gear changed)" or ""
    for _, item in ipairs(items) do
        tooltip:AddLine("RaidIQ: " .. ns.ResultLine(entry, item) .. suffix)
        local replaces = ns.Text(item.replaces)
        local detail = replaces and ("replaces " .. replaces) or "fills an empty slot"
        -- Rings and trinkets can be listed once per slot.
        if #items > 1 then detail = detail .. " (" .. ns.SlotLabel(item.slot) .. ")" end
        local setChange = ns.Text(item.setChange)
        if setChange then detail = detail .. ns.DOT .. setChange end
        tooltip:AddLine(detail, 0.7, 0.7, 0.7, true)
    end
end

---Item ID from tooltip data of the retail client.
local function DataItemId(data)
    if type(data) ~= "table" then return nil end
    local id = ns.Number(data.id)
    if id then return id end
    local item = ns.ParseItemLink(data.hyperlink)
    return item and item.itemId
end

local function OnTooltipData(tooltip, data)
    -- Not the comparison tooltips or tooltips of other addons.
    if tooltip ~= GameTooltip and tooltip ~= ItemRefTooltip then return end
    AddLines(tooltip, DataItemId(data))
end

local function OnTooltipSetItem(tooltip)
    local _, link = tooltip:GetItem()
    local item = ns.ParseItemLink(link)
    AddLines(tooltip, item and item.itemId)
end

local hooked = false

---Called once at start. ns.Try around each callback keeps errors out of the client's tooltip code.
function ns.HookTooltips()
    if hooked then return end
    hooked = true
    local itemType = Enum and Enum.TooltipDataType and Enum.TooltipDataType.Item
    if TooltipDataProcessor and TooltipDataProcessor.AddTooltipPostCall and itemType ~= nil then
        ns.Try(TooltipDataProcessor.AddTooltipPostCall, itemType, function(tooltip, data)
            ns.Try(OnTooltipData, tooltip, data)
        end)
        return
    end
    for _, tooltip in pairs({ GameTooltip, ItemRefTooltip }) do
        ns.Try(tooltip.HookScript, tooltip, "OnTooltipSetItem", function(self)
            ns.Try(OnTooltipSetItem, self)
        end)
    end
end
