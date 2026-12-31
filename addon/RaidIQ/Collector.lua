-- Reads the character from the client and builds the canonical snapshot described by
-- schemas/raidiq-character.v1.schema.json.

local _, ns = ...
local Json = ns.Json

-- The retail client (WoW Forever) may only have the C_Item versions.
local GetItemInfo = (C_Item and C_Item.GetItemInfo) or GetItemInfo
local GetItemInfoInstant = (C_Item and C_Item.GetItemInfoInstant) or GetItemInfoInstant
local IsEquippableItem = (C_Item and C_Item.IsEquippableItem) or IsEquippableItem

local REGIONS = { [1] = "us", [2] = "kr", [3] = "eu", [4] = "tw", [5] = "cn" }

local ITEM_CLASS_CONTAINER = 1
local ITEM_CLASS_PROJECTILE = 6
local ITEM_CLASS_QUIVER = 11

--------------------------------------------------------------------------------
-- Items
--------------------------------------------------------------------------------

---Turn an item link into a canonical item. Returns nil when the link holds no item.
---
---Field order after "item": id, enchant, gem 1-4, suffix, unique, link level, spec, modifier mask,
---context, bonus count, bonus IDs, modifier count, modifier type/value pairs. wowsims/exporter
---proves the order up to the suffix on Forever; the rest is the retail layout, so it is only read
---when the counts fit. itemString always keeps the original.
function ns.ParseItemLink(link)
    link = ns.String(link)
    if not link then return nil end
    -- Only the item part: newer clients put a colon in the link's color code as well, and a loot
    -- message can contain the plain text "item:" before the link.
    local raw = link:match("|H(item:[^|]+)|h")
    local numbers = (raw or link):match("item:[%-%d:]*")
    if not numbers then return nil end
    local fields = { strsplit(":", numbers) }

    local function Field(index)
        local value = tonumber(fields[index])
        if value and value ~= 0 then return value end
        return nil
    end

    local itemId = Field(2)
    if not itemId then return nil end
    local item = {
        itemId = itemId,
        enchantId = Field(3),
        suffixId = Field(8),
        uniqueId = Field(9),
        itemString = raw or numbers,
    }

    local lastGem = 0
    for i = 1, 4 do
        if Field(3 + i) then lastGem = i end
    end
    if lastGem > 0 then
        item.gems = {}
        for i = 1, lastGem do item.gems[i] = Field(3 + i) or 0 end
    end

    local modifiers = {}
    local function ReadGroup(countIndex, width)
        local count = tonumber(fields[countIndex]) or 0
        local last = countIndex + count * width
        if count < 0 or last > #fields then return nil end
        for i = countIndex + 1, last do
            modifiers[#modifiers + 1] = tonumber(fields[i]) or 0
        end
        return last + 1
    end
    local nextIndex = ReadGroup(14, 1)
    if nextIndex and #modifiers > 0 then
        -- The bonus ids. On Forever a random affix ("of the Owl") is one of these; the suffix field stays empty.
        item.bonusIds = {}
        for i, value in ipairs(modifiers) do item.bonusIds[i] = value end
    end
    if nextIndex then ReadGroup(nextIndex, 2) end
    if #modifiers > 0 then item.modifiers = modifiers end

    local name = link:match("|h%[(.-)%]|h")
    if name then
        -- Drop icons embedded in the name.
        name = name:gsub("%s*|A.-|a", ""):gsub("%s*|T.-|t", "")
        item.name = ns.String(name)
    end
    return item
end

---False while the client knows a worn item but can't give its link yet (early in login).
function ns.EquipmentReady()
    if not GetInventoryItemID then return true end
    for _, slot in ipairs(ns.SLOTS) do
        if GetInventoryItemID("player", slot.id) and not GetInventoryItemLink("player", slot.id) then
            return false
        end
    end
    return true
end

---Worn items by slot name. This is the only source of "equipped" anywhere in the addon.
function ns.CollectEquipment()
    local equipment = Json.Object({})
    for _, slot in ipairs(ns.SLOTS) do
        equipment[slot.key] = ns.ParseItemLink(GetInventoryItemLink("player", slot.id))
    end
    return equipment
end

local function ItemKey(item)
    if not item then return "" end
    return ("%d:%d:%d:%s"):format(item.itemId, item.enchantId or 0, item.suffixId or 0,
        table.concat(item.gems or {}, "."))
end
ns.ItemKey = ItemKey

---Hash of the worn gear: slot, item, enchant, suffix and gems. Documented in README.md.
function ns.GearHash(equipment)
    local parts = {}
    for i, slot in ipairs(ns.SLOTS) do
        parts[i] = slot.key .. "=" .. ItemKey(equipment[slot.key])
    end
    return ns.Hash(table.concat(parts, ";"))
end

---Sets of the worn items by the set ID the client reports. Never derived from names.
---@return table sets
---@return integer missing worn items whose data the client has not loaded yet
local function CollectSets(equipment)
    local bySet, order, missing = {}, {}, 0
    if not GetItemInfo then return {}, 0 end
    for _, slot in ipairs(ns.SLOTS) do
        local item = equipment[slot.key]
        if item then
            local info = { GetItemInfo(item.itemString) }
            if info[1] == nil then
                missing = missing + 1
            end
            local setId = ns.Number(info[16])
            if setId and setId > 0 then
                local set = bySet[setId]
                if not set then
                    set = { setId = setId, equipped = 0, itemIds = {} }
                    set.name = ns.String((ns.Try((C_Item and C_Item.GetItemSetInfo) or GetItemSetInfo, setId)))
                    bySet[setId] = set
                    order[#order + 1] = set
                end
                set.equipped = set.equipped + 1
                set.itemIds[#set.itemIds + 1] = item.itemId
            end
        end
    end
    table.sort(order, function(a, b) return a.setId < b.setId end)
    return order, missing
end

---Gear only: equippable, and not a bag, quiver or ammunition.
local function IsGear(link)
    if not IsEquippableItem or not IsEquippableItem(link) then return false end
    if GetItemInfoInstant then
        local _, _, _, _, _, classId = GetItemInfoInstant(link)
        if classId == ITEM_CLASS_CONTAINER or classId == ITEM_CLASS_PROJECTILE
            or classId == ITEM_CLASS_QUIVER then
            return false
        end
    end
    return true
end

---@return table items
---@return integer slots how many slots the client reported, 0 when nothing is readable
local function ScanContainers(bagIds)
    local items, slots = {}, 0
    if not C_Container then return items, slots end
    for _, bagId in ipairs(bagIds) do
        local size = C_Container.GetContainerNumSlots(bagId) or 0
        slots = slots + size
        for slotId = 1, size do
            local link = C_Container.GetContainerItemLink(bagId, slotId)
            if link and IsGear(link) then
                local item = ns.ParseItemLink(link)
                if item then
                    item.bag, item.slot, item.count = bagId, slotId, 1
                    local info = ns.Try(C_Container.GetContainerItemInfo, bagId, slotId)
                    if type(info) == "table" then
                        item.count = ns.Number(info.stackCount) or 1
                    end
                    items[#items + 1] = item
                end
            end
        end
    end
    return items, slots
end

local function CollectBags()
    local ids = {}
    for bagId = 0, NUM_BAG_SLOTS or 4 do ids[#ids + 1] = bagId end
    return (ScanContainers(ids))
end

-- Container IDs as in wowsims/exporter ExportStructures/EquipmentSpec.lua.
local function BankContainerIds()
    local ids = {}
    if NUM_BANKBAGSLOTS then
        ids[1] = BANK_CONTAINER or -1
        local bags = NUM_BAG_SLOTS or 4
        for bagId = bags + 1, bags + NUM_BANKBAGSLOTS do ids[#ids + 1] = bagId end
    elseif Enum and Enum.BagIndex then
        for key, bagId in pairs(Enum.BagIndex) do
            if key == "Bank" or key:find("^BankBag_") or key:find("^CharacterBankTab_") then
                ids[#ids + 1] = bagId
            end
        end
        table.sort(ids)
    end
    return ids
end

---Scan the bank and remember it. Only call while the bank is open.
---@return boolean ok false when the client reported no bank slots; the last scan is kept then
function ns.ScanBank()
    local items, slots = ScanContainers(BankContainerIds())
    if slots == 0 then return false end
    ns.CharacterRecord().bank = { items = items, scannedAt = ns.UtcNow() }
    return true
end

--------------------------------------------------------------------------------
-- Character
--------------------------------------------------------------------------------

---The sim's race name. Skyborne rule and Scourge -> Undead from wowsims/exporter
---ExportStructures/Character.lua.
local function RaceForSim(file, localized, faction)
    local names = ((file or "") .. " " .. (localized or "")):lower()
    if names:find("skyborne", 1, true) then
        local compact = names:gsub("[%s_%-]", "")
        if compact:find("highorder", 1, true) then return "HighOrderSkyborne" end
        if compact:find("windshaper", 1, true) then return "WindshaperSkyborne" end
        if faction == "Horde" then return "WindshaperSkyborne" end
        if faction == "Alliance" then return "HighOrderSkyborne" end
    end
    if file == "Scourge" then return "Undead" end
    return file or localized or "Unknown"
end

---Name and realm. On Forever the second value of UnitFullName is what players and the simulator sites treat as
---the realm ("Waza", "Wuwu"); the client's own realm functions gave nothing in a real session (2026-12-28).
---It is added to the name only when the client reports a different realm of its own.
local function NameAndRealm(guid)
    local name, second = UnitFullName("player")
    name = ns.String(name) or ns.String(UnitName("player")) or "Unknown"
    second = ns.String(second)
    local realm
    if guid and GetPlayerInfoByGUID then
        realm = ns.String((select(7, GetPlayerInfoByGUID(guid))))
    end
    realm = realm or ns.String(ns.Try(GetNormalizedRealmName)) or ns.String(ns.Try(GetRealmName))
    if not realm then
        realm = second or "Unknown"
    elseif second and second:gsub("%s", ""):lower() ~= realm:gsub("%s", ""):lower() then
        name = name .. " " .. second
    end
    return name, realm
end

local function CollectCharacter()
    local guid = UnitGUID("player")
    local name, realm = NameAndRealm(guid)
    local raceName, raceFile, raceId = UnitRace("player")
    local _, classFile, classId = UnitClass("player")
    local faction = UnitFactionGroup("player")

    local character = {
        guid = guid,
        name = name,
        realm = realm,
        region = REGIONS[ns.Try(GetCurrentRegion) or 0],
        race = { id = raceId, file = raceFile, name = RaceForSim(raceFile, raceName, faction) },
        class = { id = classId, file = classFile },
        level = UnitLevel("player"),
        guild = Json.null,
    }
    if faction == "Alliance" or faction == "Horde" or faction == "Neutral" then
        character.faction = faction
    end
    local guildName, rankName, rankIndex = ns.Try(GetGuildInfo, "player")
    if ns.String(guildName) then
        character.guild = {
            name = guildName,
            rankName = ns.String(rankName),
            rankIndex = ns.Number(rankIndex),
        }
    end
    return character
end

local function CollectClient()
    local version, build, _, interface = GetBuildInfo()
    return {
        flavor = "forever",
        version = version,
        build = build and tostring(build) or nil,
        interface = ns.Number(interface),
        locale = GetLocale(),
    }
end

-- SkillLine.db2 IDs, from wowsims/exporter Core/Professions.lua.
local PROFESSIONS = {
    [164] = "Blacksmithing",
    [165] = "Leatherworking",
    [171] = "Alchemy",
    [182] = "Herbalism",
    [186] = "Mining",
    [197] = "Tailoring",
    [202] = "Engineering",
    [333] = "Enchanting",
    [393] = "Skinning",
    [755] = "Jewelcrafting",
    [773] = "Inscription",
}

---The two primary professions.
local function CollectProfessions()
    local professions = {}
    if not GetProfessions or not GetProfessionInfo then return professions end
    local first, second = GetProfessions()
    for i = 1, 2 do
        local index = first
        if i == 2 then index = second end
        if index then
            local _, _, level, maxLevel, _, _, skillLine = GetProfessionInfo(index)
            local name = PROFESSIONS[skillLine]
            if name then
                professions[#professions + 1] = {
                    name = name,
                    skillLine = skillLine,
                    level = ns.Number(level),
                    maxLevel = ns.Number(maxLevel),
                }
            end
        end
    end
    return professions
end

---Spell IDs in the player's spellbook through the retail spellbook API. nil when unavailable.
local function CollectSpells()
    local book = C_SpellBook
    if not book or not book.GetNumSpellBookSkillLines or not book.GetSpellBookSkillLineInfo
        or not book.GetSpellBookItemInfo then return nil end
    if not Enum or not Enum.SpellBookSpellBank or not Enum.SpellBookItemType then return nil end

    local bank, spellType = Enum.SpellBookSpellBank.Player, Enum.SpellBookItemType.Spell
    if bank == nil or spellType == nil then return nil end
    local seen, spells = {}, {}
    for line = 1, book.GetNumSpellBookSkillLines() do
        local info = book.GetSpellBookSkillLineInfo(line)
        if info then
            for i = info.itemIndexOffset + 1, info.itemIndexOffset + info.numSpellBookItems do
                local entry = book.GetSpellBookItemInfo(i, bank)
                local spellId = entry and entry.itemType == spellType and not entry.isOffSpec
                    and ns.Number(entry.spellID)
                if spellId and not seen[spellId] then
                    seen[spellId] = true
                    spells[#spells + 1] = spellId
                end
            end
        end
    end
    table.sort(spells)
    return spells
end

local SPELL_SCHOOLS = { [2] = "Holy", [3] = "Fire", [4] = "Nature", [5] = "Frost", [6] = "Shadow", [7] = "Arcane" }

---Character sheet numbers. Anything the client lacks or hides is left out.
local function CollectStats()
    local stats, any = Json.Object({}), false
    local function Add(key, value)
        value = ns.Number(value)
        if value then
            stats[key] = value
            any = true
        end
    end
    local function AttackPower(key, fn)
        local base, positive, negative = ns.Try(fn, "player")
        base, positive, negative = ns.Number(base), ns.Number(positive), ns.Number(negative)
        if base then Add(key, base + (positive or 0) + (negative or 0)) end
    end

    for index, key in ipairs({ "strength", "agility", "stamina", "intellect", "spirit" }) do
        local _, effective = ns.Try(UnitStat, "player", index)
        Add(key, effective)
    end
    local _, armor = ns.Try(UnitArmor, "player")
    Add("armor", armor)
    AttackPower("attackPower", UnitAttackPower)
    AttackPower("rangedAttackPower", UnitRangedAttackPower)
    Add("meleeCritPercent", (ns.Try(GetCritChance)))
    Add("rangedCritPercent", (ns.Try(GetRangedCritChance)))
    Add("meleeHitModifier", (ns.Try(GetHitModifier)))
    Add("spellHitModifier", (ns.Try(GetSpellHitModifier)))
    Add("hastePercent", (ns.Try(GetHaste)))
    Add("dodgePercent", (ns.Try(GetDodgeChance)))
    Add("parryPercent", (ns.Try(GetParryChance)))
    Add("blockPercent", (ns.Try(GetBlockChance)))
    Add("bonusHealing", (ns.Try(GetSpellBonusHealing)))
    for school, name in pairs(SPELL_SCHOOLS) do
        Add("spellPower" .. name, (ns.Try(GetSpellBonusDamage, school)))
        Add("spellCritPercent" .. name, (ns.Try(GetSpellCritChance, school)))
    end
    Add("maxHealth", (ns.Try(UnitHealthMax, "player")))
    Add("maxMana", (ns.Try(UnitPowerMax, "player", 0)))
    return any and stats or nil
end

--------------------------------------------------------------------------------
-- Snapshot
--------------------------------------------------------------------------------

---Build the canonical snapshot. Callers must not call this in combat.
---@return table snapshot
---@return string gearHash
---@return integer missing worn items without loaded item data (their set may be missing)
function ns.BuildSnapshot()
    local character = CollectCharacter()
    local classFile = character.class.file
    local talents, rankByDefinition = ns.ReadTalents(classFile)
    local spec = ns.DetectSpec(classFile, talents, rankByDefinition)
    local equipment = ns.CollectEquipment()
    local sets, missing = CollectSets(equipment)

    local inventory = Json.Object({ bankScannedAt = Json.null })
    if ns.db.settings.scanBags then inventory.bags = CollectBags() end
    local bank = ns.CharacterRecord().bank
    if type(bank) == "table" and type(bank.items) == "table" and bank.scannedAt then
        inventory.bank = bank.items
        inventory.bankScannedAt = bank.scannedAt
    end

    local snapshot = {
        schema = "raidiq.character",
        schemaVersion = 1,
        snapshotAt = ns.UtcNow(),
        addonVersion = ns.VERSION,
        source = "addon",
        client = CollectClient(),
        character = character,
        profiles = {
            {
                id = "current",
                label = "Current",
                active = true,
                spec = spec,
                talents = talents,
                equipment = equipment,
                sets = sets,
            },
        },
        inventory = inventory,
        professions = CollectProfessions(),
        preferences = ns.SnapshotPreferences(character.class.file, spec),
        knownSpells = ns.Try(CollectSpells),
        stats = CollectStats(),
    }
    return snapshot, ns.GearHash(equipment), missing
end

---The active profile of a snapshot.
function ns.ActiveProfile(snapshot)
    for _, profile in ipairs(snapshot.profiles) do
        if profile.active then return profile end
    end
    return snapshot.profiles[1]
end

---Take a snapshot and store it in the saved variables.
---@param reason string "sync" or "auto"
---@return boolean stored false when an automatic snapshot found nothing new
---@return integer missing see ns.BuildSnapshot
function ns.StoreSnapshot(reason)
    local record = ns.CharacterRecord()
    local snapshot, gearHash, missing = ns.BuildSnapshot()

    -- Buffs move the stats and the time always moves, so neither counts as a change.
    local at, stats = snapshot.snapshotAt, snapshot.stats
    snapshot.snapshotAt, snapshot.stats = nil, nil
    local contentHash = ns.Hash(Json.Encode(snapshot))
    snapshot.snapshotAt, snapshot.stats = at, stats
    if reason == "auto" and record.contentHash == contentHash then return false, missing end

    record.name = snapshot.character.name
    record.realm = snapshot.character.realm
    record.class = snapshot.character.class.file
    record.spec = ns.ActiveProfile(snapshot).spec
    record.snapshotAt = at
    record.gearHash = gearHash
    record.contentHash = contentHash
    record.json = Json.Encode(snapshot)
    record.pending = true
    record.pendingReason = reason
    return true, missing
end

---Compare the worn gear with what was last seen and add each change to the history.
function ns.TrackEquipment()
    local record = ns.CharacterRecord()
    local equipment = ns.CollectEquipment()
    local previous = record.equipped
    local current = {}
    for _, slot in ipairs(ns.SLOTS) do
        local item = equipment[slot.key]
        if item then
            current[slot.key] = { key = ItemKey(item), itemId = item.itemId, itemString = item.itemString, name = item.name }
        end
        if type(previous) == "table" then
            local before, after = previous[slot.key], current[slot.key]
            if (before and before.key) ~= (after and after.key) then
                ns.AddHistory({
                    type = "equipment",
                    slot = slot.key,
                    fromItemId = before and before.itemId,
                    fromItemString = before and before.itemString,
                    fromName = before and before.name,
                    toItemId = after and after.itemId,
                    toItemString = after and after.itemString,
                    toName = after and after.name,
                })
            end
        end
    end
    record.equipped = current
end
