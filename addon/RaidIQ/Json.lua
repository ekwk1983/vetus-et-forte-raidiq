-- Minimal JSON encoder.
--
-- The array rule follows wowsims/exporter Core/Json.lua (MIT, see THIRD_PARTY.md): a table whose
-- keys are all positive integers is an array up to its highest index, with null in the gaps, and an
-- empty table is []. Any other table is an object with sorted keys. Tables made with Json.Object are
-- always objects, so an empty one is {}.

local _, ns = ...

local Json = {}
ns.Json = Json

local objectMeta = {}

---Sentinel for an explicit null inside an object.
Json.null = {}

---Mark a table so it always encodes as an object. Returns the same table.
function Json.Object(t)
    return setmetatable(t or {}, objectMeta)
end

local escapes = {
    ["\b"] = "\\b",
    ["\t"] = "\\t",
    ["\n"] = "\\n",
    ["\f"] = "\\f",
    ["\r"] = "\\r",
    ['"'] = '\\"',
    ["\\"] = "\\\\",
    ["/"] = "\\/",
    -- WoW edit boxes read "|" as the start of an escape sequence, which would corrupt a copy.
    ["|"] = "\\u007C",
}

local function EncodeString(s)
    local escaped = s:gsub('[%c\\"/|]', function(c)
        return escapes[c] or ("\\u%04X"):format(c:byte())
    end)
    return '"' .. escaped .. '"'
end

local Encode

local function EncodeTable(t, out)
    local keys, isArray, count = {}, getmetatable(t) ~= objectMeta, 0
    for key in pairs(t) do
        if type(key) == "number" and key > 0 and key % 1 == 0 then
            count = math.max(count, key)
        else
            isArray = false
        end
        keys[#keys + 1] = key
    end

    if isArray then
        out[#out + 1] = "["
        for i = 1, count do
            if i > 1 then out[#out + 1] = "," end
            Encode(t[i], out)
        end
        out[#out + 1] = "]"
        return
    end

    table.sort(keys, function(a, b) return tostring(a) < tostring(b) end)
    out[#out + 1] = "{"
    for i, key in ipairs(keys) do
        if i > 1 then out[#out + 1] = "," end
        out[#out + 1] = EncodeString(tostring(key))
        out[#out + 1] = ":"
        Encode(t[key], out)
    end
    out[#out + 1] = "}"
end

function Encode(value, out)
    local valueType = type(value)
    if value == nil or value == Json.null then
        out[#out + 1] = "null"
    elseif valueType == "boolean" then
        out[#out + 1] = value and "true" or "false"
    elseif valueType == "number" then
        if value ~= value or value == math.huge or value == -math.huge then
            out[#out + 1] = "null"
        else
            -- %.14g writes integers without a decimal point.
            out[#out + 1] = ("%.14g"):format(value)
        end
    elseif valueType == "string" then
        out[#out + 1] = EncodeString(value)
    elseif valueType == "table" then
        EncodeTable(value, out)
    else
        error("RaidIQ: cannot encode a " .. valueType .. " as JSON")
    end
end

---@param value any
---@return string
function Json.Encode(value)
    local out = {}
    Encode(value, out)
    return table.concat(out)
end
