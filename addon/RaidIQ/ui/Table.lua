-- A table with a header, a fixed pool of row frames and a scroll bar. However long the list is, only the
-- rows that fit are frames; scrolling fills them again.

local _, ns = ...
local UI = ns.UI

local GetItemInfo = (C_Item and C_Item.GetItemInfo) or GetItemInfo

local HEADER_HEIGHT = 20
local GAP, RIGHT_GAP = 6, 14  -- after a column; numbers on the right need more
local MARKER = 10   -- room for the ">" of the selected row

--------------------------------------------------------------------------------
-- Item actions
--------------------------------------------------------------------------------

---Show the client's own tooltip for a row: a result item, else the worn item of its slot.
local function ShowTooltip(row)
    local data = row.data
    if not data or not (data.item or data.link) then return end
    GameTooltip:SetOwner(row, "ANCHOR_RIGHT")
    if data.item then
        local itemId = data.item.itemId
        local shown = type(GameTooltip.SetItemByID) == "function"
            and pcall(GameTooltip.SetItemByID, GameTooltip, itemId)
        if not shown then ns.Try(GameTooltip.SetHyperlink, GameTooltip, "item:" .. itemId) end
    else
        ns.Try(GameTooltip.SetInventoryItem, GameTooltip, "player", data.slotId)
    end
    GameTooltip:Show()
end

---Put the row's item link into the open chat box.
---@return boolean handled false when no chat box is open
local function InsertLink(data)
    -- Newer retail clients moved these functions into ChatFrameUtil.
    local util = type(ChatFrameUtil) == "table" and ChatFrameUtil or {}
    local getActive = util.GetActiveWindow or ChatEdit_GetActiveWindow
    local insert = util.InsertLink or ChatEdit_InsertLink
    if not insert or not ns.Try(getActive) then return false end

    local link = data.link
    if data.item then
        local _, itemLink = ns.Try(GetItemInfo, data.item.itemId)
        link = ns.String(itemLink)
    end
    if link then
        ns.Try(insert, link)
    else
        ns.Print("The game has not loaded this item yet. Try again in a moment.")
    end
    return true
end

--------------------------------------------------------------------------------
-- Table
--------------------------------------------------------------------------------

---@param options table { width, rows, rowHeight, lines = number|nil, onSelect = function(data)|nil, onHeader = function(column)|nil }
---With `lines` a long cell wraps onto that many lines before it is cut off; rowHeight must have room for them.
---Rows are tables: { group = "text" } for a heading, else anything the columns can read. `item` (a results
---item) or `link` with `slotId` (a worn item) give the row a tooltip and a chat link.
function UI.CreateTable(parent, options)
    local rowHeight, rowCount = options.rowHeight or 19, options.rows
    local grid = UI.CreatePanel(parent)
    grid:SetSize(options.width, HEADER_HEIGHT + rowCount * rowHeight + 4)
    grid.list = {}
    grid.offset = 0

    local columns, headers, rows = {}, {}, {}

    function grid:Draw()
        for i, row in ipairs(rows) do
            local data = self.list[self.offset + i]
            row.data = data
            row:SetShown(data ~= nil)
            if data then
                local isGroup = data.group ~= nil
                local selected = not isGroup and data == self.selected
                row.group:SetText(isGroup and UI.Color(UI.GOLD, data.group) or "")
                row.marker:SetText(selected and ">" or "")
                row.selection:SetShown(selected)
                for c, cell in ipairs(row.cells) do
                    cell:SetText(isGroup and "" or columns[c].text(data) or "")
                end
                -- The row under the mouse may show another item now.
                if GameTooltip:IsOwned(row) then
                    if isGroup then GameTooltip:Hide() else ShowTooltip(row) end
                end
            end
        end
    end

    local bar = UI.CreateScrollBar(grid, function(position)
        if position ~= grid.offset then
            grid.offset = position
            grid:Draw()
        end
    end)
    bar:SetPoint("TOPRIGHT", -2, -HEADER_HEIGHT - 2)
    bar:SetPoint("BOTTOMRIGHT", -2, 2)
    grid:EnableMouseWheel(true)
    grid:SetScript("OnMouseWheel", function(_, delta)
        if bar:IsShown() then bar:SetValue(grid.offset - delta * 3) end
    end)

    for i = 1, rowCount do
        local row = CreateFrame("Button", nil, grid)
        row:SetSize(options.width - 18, rowHeight)
        row:SetPoint("TOPLEFT", 2, -HEADER_HEIGHT - 2 - (i - 1) * rowHeight)
        UI.AddHighlight(row)
        row.selection = row:CreateTexture(nil, "BACKGROUND")
        row.selection:SetAllPoints()
        row.selection:SetColorTexture(1, 0.82, 0, 0.14)
        row.selection:Hide()
        row.marker = UI.CreateLine(row, MARKER, rowHeight)
        row.marker:SetPoint("LEFT", 2, 0)
        row.group = UI.CreateLine(row, options.width - 40, rowHeight)
        row.group:SetPoint("LEFT", MARKER, 0)
        row.cells = {}
        row:SetScript("OnEnter", ShowTooltip)
        row:SetScript("OnLeave", function() GameTooltip:Hide() end)
        row:SetScript("OnClick", function(self)
            local data = self.data
            if not data or data.group then return end
            if (data.item or data.link) and IsShiftKeyDown() and InsertLink(data) then return end
            if options.onSelect then options.onSelect(data) end
        end)
        row:Hide()
        rows[i] = row
    end

    ---Call once. A column is { key, label, width, text = function(data), right = boolean|nil, sortable = boolean|nil }.
    function grid:SetColumns(list)
        columns = list
        local x = MARKER + 2
        for c, column in ipairs(list) do
            local textWidth = column.width - (column.right and RIGHT_GAP or GAP)
            local header = CreateFrame("Button", nil, self)
            header:SetSize(column.width, HEADER_HEIGHT)
            header:SetPoint("TOPLEFT", x, -1)
            header.label = UI.CreateLine(header, textWidth, HEADER_HEIGHT)
            header.label:SetPoint("LEFT")
            header.label:SetText(UI.Color(UI.GOLD, column.label))
            if column.right then header.label:SetJustifyH("RIGHT") end
            if column.sortable and options.onHeader then
                UI.AddHighlight(header)
                header:SetScript("OnClick", function() options.onHeader(column) end)
            end
            headers[c] = header
            for _, row in ipairs(rows) do
                local cell = UI.CreateLine(row, textWidth, rowHeight)
                cell:SetPoint("LEFT", x - 2, 0)
                if options.lines then
                    -- Guarded: a client without these methods shows one line, it does not raise an error.
                    if cell.SetWordWrap then cell:SetWordWrap(true) end
                    if cell.SetMaxLines then cell:SetMaxLines(options.lines) end
                end
                if column.right then cell:SetJustifyH("RIGHT") end
                row.cells[c] = cell
            end
            x = x + column.width
        end
    end

    ---Mark the sorted column: "^" smallest or A first, "v" largest or Z first.
    function grid:SetSortMark(key, ascending)
        for c, column in ipairs(columns) do
            local mark = ""
            if column.key == key then mark = ascending and " ^" or " v" end
            headers[c].label:SetText(UI.Color(UI.GOLD, column.label .. mark))
        end
    end

    ---@param toTop boolean|nil go back to the first row
    function grid:SetList(list, toTop)
        self.list = list
        local max = math.max(0, #list - rowCount)
        self.offset = toTop and 0 or math.min(self.offset, max)
        bar:SetRange(max, self.offset)
        self:Draw()
    end

    function grid:Select(data)
        self.selected = data
        self:Draw()
    end

    return grid
end

---Height of a table with this many rows.
function UI.TableHeight(rows, rowHeight)
    return HEADER_HEIGHT + rows * (rowHeight or 19) + 4
end
