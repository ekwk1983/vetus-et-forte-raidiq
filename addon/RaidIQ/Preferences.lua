-- What the player tells RaidIQ about how they play: the game does not report a playstyle, and a pet only while it
-- is out. The choice is saved per character and travels in the snapshot; the companion simulates with it on both
-- engines. Nothing here simulates anything. The lists come from data/Playstyles.lua, generated from the builds
-- the two engine projects publish.

local _, ns = ...

local STANDARD = ""

---The saved choices of this character: { playstyle = { [specKey] = id }, pet = string, petSacrificed = boolean }.
function ns.Preferences()
    local record = ns.CharacterRecord()
    if type(record.preferences) ~= "table" then record.preferences = {} end
    local prefs = record.preferences
    if type(prefs.playstyle) ~= "table" then prefs.playstyle = {} end
    return prefs
end

---"survival_hunter" for the character as last seen, or nil before the first snapshot.
function ns.SpecKey(classFile, spec)
    classFile, spec = ns.String(classFile), ns.String(spec)
    if not classFile or not spec or spec == "" then return nil end
    return spec .. "_" .. classFile:lower()
end

local function Playstyles(specKey)
    local all = ns.PLAYSTYLES
    return (all and specKey and all[specKey]) or {}
end

---The playstyle entry chosen for a spec, or the spec's standard one. nil when the spec has none.
function ns.ChosenPlaystyle(specKey)
    local list = Playstyles(specKey)
    local id = specKey and ns.Preferences().playstyle[specKey]
    local standard
    for _, entry in ipairs(list) do
        if entry.id == id then return entry, true end
        if entry.default then standard = entry end
    end
    return standard or list[1], false
end

---Dropdown options for a spec: the standard first, marked as such.
function ns.PlaystyleOptions(specKey)
    local options = {}
    for _, entry in ipairs(Playstyles(specKey)) do
        local label = entry.label
        if entry.default then label = label .. " (standard)" end
        if entry.engines and entry.engines ~= "both engines" then label = label .. " (" .. entry.engines .. ")" end
        options[#options + 1] = { value = entry.default and STANDARD or entry.id, label = label }
    end
    if #options == 0 then options[1] = { value = STANDARD, label = "Standard" } end
    return options
end

function ns.SetPlaystyle(specKey, id)
    if not specKey then return end
    local prefs = ns.Preferences()
    if id == STANDARD then id = nil end
    prefs.playstyle[specKey] = id
end

---The pets a class can be simulated with, or nil for a class without pets.
function ns.PetList(classFile)
    local pets = ns.PETS
    return pets and classFile and pets[classFile] or nil
end

---Dropdown options: what the playstyle uses by itself, no pet, then each pet.
function ns.PetOptions(classFile)
    local options = { { value = STANDARD, label = "As the playstyle assumes" }, { value = "none", label = "No pet" } }
    for _, pet in ipairs(ns.PetList(classFile) or {}) do
        options[#options + 1] = { value = pet.id, label = pet.label }
    end
    return options
end

---The part of the snapshot that carries the choices, or nil when everything is standard.
function ns.SnapshotPreferences(classFile, spec)
    local prefs = ns.Preferences()
    local out, any = {}, false
    local specKey = ns.SpecKey(classFile, spec)
    local entry, chosen = ns.ChosenPlaystyle(specKey)
    if entry and chosen and not entry.default then
        out.playstyle, any = entry.id, true
    end
    if ns.PetList(classFile) then
        local pet = ns.String(prefs.pet)
        if pet and pet ~= STANDARD then
            out.pet, any = pet, true
            if classFile == "WARLOCK" and prefs.petSacrificed and pet ~= "none" then out.petSacrificed = true end
        end
    end
    if any then return out end
    return nil
end
