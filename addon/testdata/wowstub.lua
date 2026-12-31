-- A small stand-in for the game client, enough to load the addon and use its window.
-- It proves the Lua runs without errors on these paths; it does not prove the real client behaves the same.
--
-- Widgets are strict: they only have the methods listed here, which are methods of the real widget API. A
-- misspelled or missing method is an error here, as it would be in the game. The stub also works out where
-- everything is on the screen, so the test can find overlapping text and draw a rough picture of a page.
local frames, printed = {}, {}
STUB = { frames = frames, printed = printed, gear = {}, items = {}, now = 1798459200, inserted = {}, combat = false }

--------------------------------------------------------------------------------
-- Widget methods
--------------------------------------------------------------------------------

local Region, FontString, Texture, Frame = {}, {}, {}, {}
local Button, Slider, EditBox, ScrollFrame, Tooltip = {}, {}, {}, {}, {}

local function inherit(class, ...)
    for _, base in ipairs({ ... }) do
        for k, v in pairs(base) do if class[k] == nil then class[k] = v end end
    end
end
local function ignore(class, names)
    for name in names:gmatch("%S+") do class[name] = function() end end
end
local function call(self, what, ...)
    local fn = self.__scripts[what]
    if fn then return fn(self, ...) end
end

local function visible(self)
    while self do
        if not self.__shown then return false end
        self = self.__parent
    end
    return true
end
STUB.visible = visible

-- Fire OnShow/OnHide on a frame and its children when their visibility changes.
local function setShown(self, shown)
    shown = shown and true or false
    if self.__shown == shown then return end
    local affected = {}
    local parentVisible = not self.__parent or visible(self.__parent)
    local function walk(f)
        if f.__scripts and (f.__shown or f == self) then
            affected[#affected + 1] = f
            for _, child in ipairs(f.__children) do walk(child) end
        end
    end
    walk(self)
    self.__shown = shown
    if parentVisible then
        for _, f in ipairs(affected) do call(f, shown and "OnShow" or "OnHide") end
    end
end

function Region:Show() setShown(self, true) end
function Region:Hide() setShown(self, false) end
function Region:SetShown(v) setShown(self, v) end
function Region:IsShown() return self.__shown end
function Region:IsVisible() return visible(self) end
function Region:GetName() return self.__name end
function Region:GetParent() return self.__parent end
function Region:SetSize(w, h) assert(w and h); self.__w, self.__h = w, h end
function Region:SetWidth(w) assert(w); self.__w = w end
function Region:SetHeight(h) assert(h); self.__h = h end
function Region:GetWidth() return self.__w or 0 end
function Region:GetHeight() return self.__h or 0 end
function Region:ClearAllPoints() self.__points = {} end
local POINTS = { TOPLEFT = 1, TOP = 1, TOPRIGHT = 1, LEFT = 1, CENTER = 1, RIGHT = 1, BOTTOMLEFT = 1, BOTTOM = 1, BOTTOMRIGHT = 1 }
function Region:SetPoint(point, a, b, c, d)
    assert(POINTS[point], "SetPoint: bad point " .. tostring(point))
    local rel, relPoint, x, y = self.__parent, point, 0, 0
    if type(a) == "number" then x, y = a, b
    elseif type(a) == "table" then
        rel = a
        if type(b) == "string" then relPoint, x, y = b, c or 0, d or 0 else x, y = b or 0, c or 0 end
    end
    assert(POINTS[relPoint], "SetPoint: bad relative point")
    assert(rel ~= self, "SetPoint: anchored to itself")
    self.__points[point] = { rel, relPoint, x or 0, y or 0 }
end
function Region:SetAllPoints(rel)
    rel = rel or self.__parent
    self.__points = { TOPLEFT = { rel, "TOPLEFT", 0, 0 }, BOTTOMRIGHT = { rel, "BOTTOMRIGHT", 0, 0 } }
end
function Region:GetPoint()
    for point, p in pairs(self.__points) do return point, p[1], p[2], p[3], p[4] end
end
function Region:GetCenter() return 0, 0 end

function FontString:SetText(s) self.__text = s == nil and "" or tostring(s) end
function FontString:GetText() return self.__text end
function FontString:SetJustifyH(v) self.__justify = v end
function FontString:SetJustifyV(v) self.__justifyV = v end
function FontString:SetWordWrap(v) self.__nowrap = not v end
function FontString:SetSpacing(v) self.__spacing = v end
function FontString:SetMaxLines(n) self.__maxLines = n end
ignore(FontString, "SetTextColor SetFontObject")
ignore(Texture, "SetTexture SetColorTexture SetVertexColor SetTexCoord")

-- Text as the player sees it, without colors and link codes.
local function plain(text)
    text = text:gsub("|c%x%x%x%x%x%x%x%x", ""):gsub("|r", ""):gsub("|H.-|h", ""):gsub("|h", ""):gsub("||", "|")
    return text
end
STUB.plain = plain
local function chars(text) return (text:gsub("[\128-\191]", "")):len() end
local function metrics(self)
    local size = tostring(self.__font):find("Large") and 16 or tostring(self.__font):find("Small") and 10 or 12
    return size * 0.55, size + 2 + (self.__spacing or 0)  -- average character width, line height
end
-- The lines after word wrap.
local function lines(self)
    local out = {}
    local cw = metrics(self)
    local max = self.__w and math.max(1, math.floor(self.__w / cw)) or 1e9
    if self.__text == "" then return out end
    local text = plain(self.__text) .. "\n"
    for line in text:gmatch("([^\n]*)\n") do
        if self.__nowrap or chars(line) <= max then
            out[#out + 1] = line
        else
            local current = ""
            for word in line:gmatch("%S+") do
                if current ~= "" and chars(current) + 1 + chars(word) > max then
                    out[#out + 1] = current
                    current = word
                else
                    current = current == "" and word or current .. " " .. word
                end
            end
            out[#out + 1] = current
        end
    end
    while (self.__maxLines or 0) > 0 and #out > self.__maxLines do out[#out] = nil end
    return out, max
end
function FontString:GetStringHeight()
    local _, lh = metrics(self)
    return #lines(self) * lh
end
function FontString:GetStringWidth()
    local cw = metrics(self)
    local widest = 0
    for _, line in ipairs(lines(self)) do widest = math.max(widest, chars(line) * cw) end
    return widest
end

function Frame:SetScript(what, fn) self.__scripts[what] = fn end
function Frame:GetScript(what) return self.__scripts[what] end
function Frame:HookScript(what, fn)
    local old = self.__scripts[what]
    self.__scripts[what] = old and function(...) old(...); fn(...) end or fn
end
function Frame:RegisterEvent(e) self.__events[e] = true end
function Frame:UnregisterEvent(e) self.__events[e] = nil end
function Frame:SetScale(v) assert(v > 0); self.__scale = v end
function Frame:GetScale() return self.__scale or 1 end
function Frame:GetEffectiveScale() return 1 end
function Frame:EnableMouse(v) self.__mouse = v end
function Frame:EnableMouseWheel(v) self.__wheel = v end
function Frame:SetFrameStrata(v) self.__strata = v end
ignore(Frame, "SetFrameLevel SetToplevel SetClampedToScreen SetMovable RegisterForDrag StartMoving StopMovingOrSizing SetUserPlaced SetAlpha")

function Button:Click(mouse) call(self, "OnClick", mouse or "LeftButton") end
ignore(Button, "RegisterForClicks SetHighlightTexture")

function Slider:SetMinMaxValues(min, max)
    assert(min <= max)
    self.__min, self.__max = min, max
    if self.__value then self:SetValue(self.__value) end
end
function Slider:SetValue(v)
    v = math.max(self.__min, math.min(self.__max, v))
    if v ~= self.__value then
        self.__value = v
        call(self, "OnValueChanged", v, false)
    end
end
function Slider:GetValue() return self.__value end
ignore(Slider, "SetOrientation SetThumbTexture SetValueStep SetObeyStepOnDrag")

function EditBox:SetText(s)
    self.__text = tostring(s)
    call(self, "OnTextChanged", false)
end
function EditBox:GetText() return self.__text end
function EditBox:SetFocus()
    if STUB.focus ~= self then
        STUB.focus = self
        call(self, "OnEditFocusGained")
    end
end
function EditBox:HasFocus() return STUB.focus == self end
function EditBox:ClearFocus() if STUB.focus == self then STUB.focus = nil end end
function EditBox:HighlightText() self.__highlighted = self.__text end
ignore(EditBox, "SetMultiLine SetAutoFocus SetMaxLetters SetFontObject SetTextInsets")

function ScrollFrame:SetScrollChild(child) self.__child = child; child.__scroller = self end
function ScrollFrame:SetVerticalScroll(v) assert(v >= 0); self.__offset = v; call(self, "OnVerticalScroll", v) end
function ScrollFrame:GetVerticalScroll() return self.__offset or 0 end

function Tooltip:SetOwner(owner) self.__owner = owner; self.__lines = {} end
function Tooltip:IsOwned(frame) return self.__shown and self.__owner == frame end
function Tooltip:SetText(text) self.__lines = { text } end
function Tooltip:AddLine(text) self.__lines[#self.__lines + 1] = text end
function Tooltip:SetItemByID(id)
    assert(type(id) == "number")
    self.__lines = { "item " .. id }
    if STUB.tooltipCallback then STUB.tooltipCallback(self, { id = id }) end
end
function Tooltip:SetInventoryItem(unit, slot) self.__lines = { "worn " .. slot } end
function Tooltip:SetHyperlink(link) self.__lines = { link } end
function STUB.tooltip()
    return GameTooltip.__shown and table.concat(GameTooltip.__lines, "\n") or ""
end

inherit(FontString, Region)
inherit(Texture, Region)
inherit(Frame, Region)
for _, class in ipairs({ Button, Slider, EditBox, ScrollFrame, Tooltip }) do inherit(class, Frame) end
local CLASSES = { Frame = Frame, Button = Button, Slider = Slider, EditBox = EditBox, ScrollFrame = ScrollFrame, GameTooltip = Tooltip }

local function newWidget(kind, class, name, parent)
    local f = { __kind = kind, __name = name, __parent = parent, __children = {}, __points = {}, __text = "", __shown = true }
    if parent then parent.__children[#parent.__children + 1] = f end
    if name then _G[name] = f end
    return setmetatable(f, { __index = class })
end

local FONTS = { GameFontHighlight = 1, GameFontHighlightSmall = 1, GameFontNormal = 1, GameFontNormalSmall = 1, GameFontNormalLarge = 1 }
function Frame:CreateFontString(name, layer, font)
    assert(FONTS[font], "unknown font " .. tostring(font))
    local f = newWidget("FontString", FontString, name, self)
    f.__font = font
    frames[#frames + 1] = f
    return f
end
function Frame:CreateTexture(name) return newWidget("Texture", Texture, name, self) end
for _, class in ipairs({ Button, Slider, EditBox, ScrollFrame, Tooltip }) do
    class.CreateFontString, class.CreateTexture = Frame.CreateFontString, Frame.CreateTexture
end

function CreateFrame(kind, name, parent, template)
    local class = assert(CLASSES[kind], "CreateFrame: unknown kind " .. tostring(kind))
    assert(template == nil or template == "UIPanelScrollFrameTemplate", "unexpected template")
    local f = newWidget(kind, class, name, parent)
    f.__scripts, f.__events = {}, {}
    f.__font = "GameFontHighlightSmall"
    f.__mouse = kind == "Button" or kind == "EditBox" or kind == "Slider"
    if kind == "Slider" then f.__min, f.__max = 0, 0 end
    frames[#frames + 1] = f
    return f
end

--------------------------------------------------------------------------------
-- Where things are
--------------------------------------------------------------------------------

local FX = { TOPLEFT = 0, LEFT = 0, BOTTOMLEFT = 0, TOP = 0.5, CENTER = 0.5, BOTTOM = 0.5, TOPRIGHT = 1, RIGHT = 1, BOTTOMRIGHT = 1 }
local FY = { TOPLEFT = 0, TOP = 0, TOPRIGHT = 0, LEFT = 0.5, CENTER = 0.5, RIGHT = 0.5, BOTTOMLEFT = 1, BOTTOM = 1, BOTTOMRIGHT = 1 }

-- Left, top, width, height; y grows downwards. Scale is ignored.
local function rect(f)
    if f == UIParent then return 0, 0, 1920, 1080 end
    if f.__scroller then
        local x, y = rect(f.__scroller)
        return x, y - (f.__scroller.__offset or 0), f:GetWidth(), f:GetHeight()
    end
    local w, h = f.__w, f.__h
    if f.__kind == "FontString" then w, h = w or f:GetStringWidth(), h or f:GetStringHeight() end
    local xs, ys = {}, {}
    for point, p in pairs(f.__points) do
        local rx, ry, rw, rh = rect(p[1])
        xs[FX[point]] = rx + rw * FX[p[2]] + p[3]
        ys[FY[point]] = ry + rh * FY[p[2]] - p[4]
    end
    local function solve(at, size)
        if at[0] and at[1] then return at[0], at[1] - at[0] end
        size = size or 0
        if at[0] then return at[0], size end
        if at[1] then return at[1] - size, size end
        if at[0.5] then return at[0.5] - size / 2, size end
        error("a visible region has no position: " .. f.__kind .. " " .. f.__text)
    end
    local x, width = solve(xs, w)
    local y, height = solve(ys, h)
    return x, y, width, height
end
STUB.rect = rect

-- The area a region can be seen in: the smallest scroll frame around it, or the window.
local function clip(f)
    local x1, y1, x2, y2 = -1e9, -1e9, 1e9, 1e9
    while f do
        if f.__scroller then
            local x, y, w, h = rect(f.__scroller)
            x1, y1, x2, y2 = math.max(x1, x), math.max(y1, y), math.min(x2, x + w), math.min(y2, y + h)
        end
        f = f.__parent
    end
    return x1, y1, x2, y2
end

local function isPopup(f)
    while f do
        if f.__strata == "FULLSCREEN_DIALOG" then return true end
        f = f.__parent
    end
    return false
end

-- Every visible text with the box its letters fill.
local function boxes()
    local out = {}
    for _, f in ipairs(frames) do
        if f.__kind == "FontString" and f.__text ~= "" and visible(f) then
            local x, y, w, h = rect(f)
            local cw, lh = metrics(f)
            local wrapped, max = lines(f)
            local x1, y1, x2, y2 = clip(f)
            local top = y
            if f.__justifyV ~= "TOP" then top = y + (h - #wrapped * lh) / 2 end
            for i, line in ipairs(wrapped) do
                local n = math.min(chars(line), max)
                local left = x
                if f.__justify == "RIGHT" then left = x + w - n * cw elseif f.__justify == "CENTER" then left = x + (w - n * cw) / 2 end
                local box = { f = f, text = line, n = n, x = left, y = top + (i - 1) * lh, w = n * cw, h = lh, cut = chars(line) > max }
                box.overflow = f.__h and (box.y + lh > y + h + 4)
                if box.y + lh > y1 + 1 and box.y < y2 - 1 and box.x < x2 and not box.overflow then out[#out + 1] = box end
                if box.overflow then out.overflow = out.overflow or {}; table.insert(out.overflow, line) end
            end
        end
    end
    return out
end

-- Text outside the window, on top of other text, or cut off at the bottom of its area. Empty when all is well.
-- Only text that belongs to the RaidIQ window is checked against it; the on-screen button lives outside it.
local function inWindow(f)
    while f do
        if f == RaidIQFrame then return true end
        f = f.__parent
    end
    return false
end

function STUB.layoutProblems()
    local problems, found = {}, boxes()
    local all = { overflow = found.overflow }
    for _, box in ipairs(found) do
        if inWindow(box.f) or isPopup(box.f) then all[#all + 1] = box end
    end
    local wx, wy, ww, wh = rect(RaidIQFrame)
    for _, line in ipairs(all.overflow or {}) do problems[#problems + 1] = "does not fit its height: " .. line end
    for i, a in ipairs(all) do
        if not isPopup(a.f) then
            if a.x < wx or a.y < wy - 1 or a.x + a.w > wx + ww or a.y + a.h > wy + wh + 1 then
                problems[#problems + 1] = "outside the window: " .. a.text
            end
            for j = i + 1, #all do
                local b = all[j]
                if not isPopup(b.f) and a.x + 1 < b.x + b.w and b.x + 1 < a.x + a.w and a.y + 3 < b.y + b.h and b.y + 3 < a.y + a.h then
                    problems[#problems + 1] = ("overlap: %q and %q"):format(a.text, b.text)
                end
            end
        end
    end
    return problems
end

-- A rough picture of the window in letters: 6 by 13 units per character.
function STUB.picture()
    local wx, wy, ww, wh = rect(RaidIQFrame)
    local grid = {}
    for r = 1, math.ceil(wh / 13) do
        grid[r] = {}
        for c = 1, math.ceil(ww / 6) do grid[r][c] = " " end
    end
    for pass = 1, 2 do
        for _, box in ipairs(boxes()) do
            if (pass == 2) == isPopup(box.f) then
                local r = math.floor((box.y + box.h / 2 - wy) / 13) + 1
                local c = math.floor((box.x - wx) / 6) + 1
                local n = 0
                for ch in box.text:gmatch("[%z\1-\127\194-\244][\128-\191]*") do
                    n = n + 1
                    if n > box.n then break end
                    if grid[r] and grid[r][c] then grid[r][c] = (box.cut and n == box.n) and "~" or ch end
                    c = c + 1
                end
            end
        end
    end
    for r, row in ipairs(grid) do grid[r] = (table.concat(row):gsub("%s+$", "")) end
    return table.concat(grid, "\n")
end

--------------------------------------------------------------------------------
-- What the player does and sees
--------------------------------------------------------------------------------

-- Fire an event at every frame that registered for it.
function STUB.fire(event, ...)
    for i = 1, #frames do
        local f = frames[i]
        if f.__events and f.__events[event] and f.__scripts.OnEvent then f.__scripts.OnEvent(f, event, ...) end
    end
end

-- All text on the screen, without colors.
function STUB.text()
    local parts = {}
    for _, f in ipairs(frames) do
        if (f.__kind == "FontString" or f.__kind == "EditBox") and f.__text ~= "" and visible(f) then
            parts[#parts + 1] = plain(f.__text)
        end
    end
    return table.concat(parts, "\n")
end

-- The visible button whose text starts with the given text (after a "> " mark), topmost list first.
function STUB.button(text)
    local found
    for _, f in ipairs(frames) do
        if f.__kind == "FontString" and visible(f) and f.__text ~= "" then
            local shown = plain(f.__text):gsub("^[>%s]+", "")
            if shown:sub(1, #text) == text then
                local b = f.__parent
                while b and b.__kind ~= "Button" do b = b.__parent end
                if b and (not found or isPopup(b)) then found = b end
            end
        end
    end
    return assert(found, "no visible button " .. text .. "\n" .. STUB.text())
end
function STUB.click(text) STUB.button(text):Click() end

-- The text of the pop-up line that shows the given text, and the button on that line.
function STUB.line(text)
    for _, f in ipairs(frames) do
        if f.__kind == "FontString" and visible(f) and isPopup(f) and plain(f.__text):find(text, 1, true) then
            local parts, button = {}, nil
            for _, child in ipairs(f.__parent.__children) do
                if child.__kind == "FontString" then parts[#parts + 1] = plain(child.__text) end
                if child.__kind == "Button" then button = child end
            end
            if button then return table.concat(parts, " | "), button end
        end
    end
    error("no line with a button shows " .. text)
end

-- Turn the mouse wheel over a visible text; the first parent that listens gets it.
function STUB.wheel(text, delta)
    local f = STUB.button(text)
    while f and not f.__wheel do f = f.__parent end
    assert(f, "nothing scrolls at " .. text).__scripts.OnMouseWheel(f, delta)
end
function STUB.hover(text)
    local f = STUB.button(text)
    f.__scripts.OnEnter(f)
end
function STUB.type(hint, text)
    local box = STUB.box(hint)
    box:SetText(text)
    return box
end
-- The box whose hint contains the word; the first box when none does.
function STUB.box(hint)
    local first
    for _, f in ipairs(frames) do
        if f.__kind == "EditBox" and visible(f) and not f.__scroller then
            first = first or f
            for _, child in ipairs(frames) do
                if child.__parent == f and type(child.__text) == "string" and child.__text:lower():find(hint:lower(), 1, true) then
                    return f
                end
            end
        end
    end
    return assert(first, "no edit box")
end

--------------------------------------------------------------------------------
-- Client functions
--------------------------------------------------------------------------------

UIParent = CreateFrame("Frame", "UIParent")
GameTooltip = CreateFrame("GameTooltip", "GameTooltip", UIParent)
GameTooltip:Hide()
ItemRefTooltip = CreateFrame("GameTooltip", "ItemRefTooltip", UIParent)
Minimap = CreateFrame("Frame", "Minimap", UIParent)
Minimap:SetSize(140, 140)
Minimap:SetPoint("TOPRIGHT")
GameFontHighlightSmall, ChatFontNormal = {}, {}
DEFAULT_CHAT_FRAME = { AddMessage = function(self, text) printed[#printed + 1] = tostring(text) end }
C_Timer = {
    After = function(delay, fn) fn() end,
    NewTicker = function(seconds, fn)
        local t = { fn = fn }
        function t:Cancel() if STUB.ticker == self then STUB.ticker = nil end end
        STUB.ticker = t
        return t
    end,
}
Enum = { TooltipDataType = { Item = 0 } }
TooltipDataProcessor = { AddTooltipPostCall = function(kind, fn) STUB.tooltipCallback = fn end }
SlashCmdList = {}
UISpecialFrames = {}
WOW_PROJECT_CAMELOT, WOW_PROJECT_ID = 99, 99
function UnitGUID() return "Player-9999-0TEST001" end
function UnitName() return "Waza" end
function UnitFullName() return "Waza", nil end
function GetRealmName() return "Wuwu" end
function UnitClass() return "Paladin", "PALADIN", 2 end
function UnitRace() return "Undead", "Scourge", 5 end
function UnitLevel() return 60 end
function UnitFactionGroup() return "Horde", "Horde" end
function UnitAffectingCombat() return STUB.combat end
function InCombatLockdown() return STUB.combat end
function GetServerTime() return STUB.now end
function GetTime() return STUB.now end
time, date = os.time, os.date
function GetInventoryItemLink(unit, slot) return STUB.gear[slot] end
function GetInventoryItemID(unit, slot)
    return STUB.gear[slot] and tonumber(STUB.gear[slot]:match("item:(%d+)")) or nil
end
function strtrim(s) return (s:gsub("^%s+", ""):gsub("%s+$", "")) end
strsplit = function(sep, s) local out = {} for p in (s .. sep):gmatch("(.-)" .. sep) do out[#out + 1] = p end return unpack(out) end
format, strlower, strupper, strsub, strfind, strmatch, gsub = string.format, string.lower, string.upper, string.sub, string.find, string.match, string.gsub
tinsert, tremove, wipe = table.insert, table.remove, function(t) for k in pairs(t) do t[k] = nil end return t end
-- Only items in STUB.items are cached: [itemId] = name, or ["item:..."] = name for one link of an item.
function STUB.link(id, name, enchant)
    return ("|cffa335ee|Hitem:%d:%s::::::::60:::::|h[%s]|h|r"):format(id, enchant or "", name)
end
C_Item = { GetItemInfo = function(item)
    local id = tonumber(item) or tonumber(tostring(item):match("item:(%d+)") or "")
    if not id then  -- a name: the client knows the items it has cached
        for key, cached in pairs(STUB.items) do if cached == item and type(key) == "number" then id = key end end
    end
    local name = STUB.items[item] or STUB.items[id]
    if name then return name, STUB.link(id, name) end
end }
function IsInGuild() return false end
function GetNumGuildMembers() return 0 end
function GetBuildInfo() return "1.60.1", "70425", "Dec 1 2026", 16001 end
function GetLocale() return "enUS" end
function ReloadUI() STUB.reloaded = true end
function IsShiftKeyDown() return STUB.shift == true end
function ChatEdit_GetActiveWindow() return STUB.chatOpen and {} or nil end
-- Runs fn after the function, as the client does: hooksecurefunc([table,] name, fn).
function hooksecurefunc(owner, name, fn)
    if type(owner) == "string" then return hooksecurefunc(_G, owner, name) end
    local old = assert(owner[name], "hooksecurefunc: no function " .. tostring(name))
    owner[name] = function(...)
        local result = old(...)
        fn(...)
        return result
    end
end
function ChatEdit_InsertLink(link) STUB.inserted[#STUB.inserted + 1] = link return true end
