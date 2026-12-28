-- A small stand-in for the game client, enough to load the addon and open its pages.
-- It proves the Lua runs without errors on these paths; it does not prove the real client behaves the same.
local frames, printed = {}, {}
STUB = { frames = frames, printed = printed, errors = {} }

local function newFrame(kind, name)
    local f = { __kind = kind, __scripts = {}, __events = {}, __text = "", __shown = true }
    local mt = {}
    mt.__index = function(t, k)
        if type(k) ~= "string" then return nil end
        if k == "SetScript" or k == "HookScript" then return function(self, what, fn) self.__scripts[what] = fn end end
        if k == "GetScript" then return function(self, what) return self.__scripts[what] end end
        if k == "RegisterEvent" then return function(self, e) self.__events[e] = true end end
        if k == "SetText" then return function(self, s) self.__text = tostring(s or "") end end
        if k == "GetText" then return function(self) return self.__text end end
        if k == "Show" then return function(self) self.__shown = true; if self.__scripts.OnShow then self.__scripts.OnShow(self) end end end
        if k == "Hide" then return function(self) self.__shown = false end end
        if k == "SetShown" then return function(self, v) self.__shown = v and true or false end end
        if k == "IsShown" or k == "IsVisible" then return function(self) return self.__shown end end
        if k:match("^Create") then return function(self, ...) return newFrame(k) end end
        if k == "GetName" then return function() return name end end
        if k:match("^Get") then return function() return 0 end end
        if k:match("^Is") or k:match("^Has") then return function() return false end end
        return function() end
    end
    setmetatable(f, mt)
    frames[#frames + 1] = f
    if name then _G[name] = f end
    return f
end

function CreateFrame(kind, name, parent, template) return newFrame(kind, name) end
UIParent = newFrame("Frame", "UIParent")
GameTooltip = newFrame("GameTooltip", "GameTooltip")
ItemRefTooltip = newFrame("GameTooltip", "ItemRefTooltip")
Minimap = newFrame("Frame", "Minimap")
DEFAULT_CHAT_FRAME = { AddMessage = function(self, text) printed[#printed + 1] = tostring(text) end }
C_Timer = { After = function(delay, fn) fn() end, NewTicker = function() return {} end }
SlashCmdList = {}
WOW_PROJECT_CAMELOT, WOW_PROJECT_ID = 99, 99
function UnitGUID() return "Player-9999-0TEST001" end
function UnitName() return "Waza" end
function GetRealmName() return "Wuwu" end
function UnitClass() return "Paladin", "PALADIN", 2 end
function UnitRace() return "Undead", "Scourge", 5 end
function UnitLevel() return 60 end
function UnitFactionGroup() return "Horde", "Horde" end
function UnitAffectingCombat() return false end
function InCombatLockdown() return false end
function GetServerTime() return os.time() end
time, date = os.time, os.date
function GetInventoryItemLink() return nil end
function GetInventoryItemID() return nil end
function strtrim(s) return (s:gsub("^%s+", ""):gsub("%s+$", "")) end
strsplit = function(sep, s) local out = {} for p in (s .. sep):gmatch("(.-)" .. sep) do out[#out + 1] = p end return unpack(out) end
format, strlower, strupper, strsub, strfind, strmatch, gsub = string.format, string.lower, string.upper, string.sub, string.find, string.match, string.gsub
tinsert, tremove, wipe = table.insert, table.remove, function(t) for k in pairs(t) do t[k] = nil end return t end
function GetItemInfo() return nil end
function IsInGuild() return false end
function GetNumGuildMembers() return 0 end
function hooksecurefunc() end
function ReloadUI() end
function PlaySound() end

-- Fire an event at every frame that registered for it.
function STUB.fire(event, ...)
    for _, f in ipairs(frames) do
        if f.__events[event] and f.__scripts.OnEvent then f.__scripts.OnEvent(f, event, ...) end
    end
end

-- All text currently set on any frame, for assertions.
function STUB.alltext()
    local parts = {}
    for _, f in ipairs(frames) do if f.__text ~= "" then parts[#parts + 1] = f.__text end end
    return table.concat(parts, "\n")
end
function UnitFullName() return "Waza", nil end
UISpecialFrames = {}
function GetBuildInfo() return "1.60.1", "70425", "Dec 1 2026", 16001 end
function GetLocale() return "enUS" end
