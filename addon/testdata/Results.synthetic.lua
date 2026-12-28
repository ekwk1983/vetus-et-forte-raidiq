-- MADE-UP results for the interface tests. No figure here comes from a simulation. It holds every verdict, every
-- optional field, items with fields missing, and enough rows to scroll.
local items = {
    { itemId = 101, name = "Test Blade", slot = "mainHand", replaces = "Worn Sword", replacesId = 901, itemLevel = 71,
      verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade",
      pct = { wowsims = 4.00, mythicsim = 3.00 }, err = { wowsims = 0.10, mythicsim = 0.20 }, dps = { wowsims = 40.5, mythicsim = 30.5 },
      classes = { "Immediate upgrade", "Personal BiS" }, classIds = { "immediate_upgrade", "personal_bis" },
      zones = { "Alpha Halls" }, enchantNote = "carries over Test Enchant", source = "drop: Boss One, Alpha Halls",
      explanation = "Test Blade explanation text." },
    { itemId = 102, name = "Test Crown", slot = "head", replaces = "Worn Helm", replacesId = 902, itemLevel = 66,
      verdict = "single_engine", verdictText = "Single engine only", direction = "upgrade",
      pct = { wowsims = 2.50 }, err = { wowsims = 0.10 }, dps = { wowsims = 25 },
      classes = { "Immediate upgrade" }, classIds = { "immediate_upgrade" }, zones = { "Beta Depths" },
      source = "drop: Boss Two, Beta Depths", explanation = "Test Crown explanation text." },
    { itemId = 103, name = "Test Helm", slot = "head", replaces = "Worn Helm", replacesId = 902, itemLevel = 68,
      verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade", owned = true,
      pct = { wowsims = 1.00, mythicsim = 1.50 }, err = { wowsims = 0.10, mythicsim = 0.10 }, dps = { wowsims = 10, mythicsim = 15 },
      classes = { "Already owned" }, classIds = { "already_owned" }, zones = { "Alpha Halls", "Beta Depths" },
      setChange = "Test Armor 6 to 5, loses 6-piece", source = "quest", explanation = "Test Helm explanation text.",
      setBreak = { engine = "WoWSims", costPct = -0.80, itemAlonePct = 1.80, stdErrPct = 0.05, iterations = 2000 } },
    { itemId = 104, name = "Test Ring", slot = "finger2", itemLevel = 60, owned = true,
      verdict = "negligible", verdictText = "Negligible difference", direction = "negligible",
      pct = { wowsims = 0.02, mythicsim = 0.01 }, err = { wowsims = 0.10, mythicsim = 0.10 }, dps = { wowsims = 0.2, mythicsim = 0.1 },
      classes = {}, classIds = {}, explanation = "Test Ring explanation text." },
    { itemId = 105, name = "Test Band", slot = "finger2", replaces = "Worn Ring", replacesId = 903, itemLevel = 61,
      verdict = "conflicting", verdictText = "Engines disagree", direction = "unclear",
      pct = { wowsims = 0.90, mythicsim = -0.90 }, err = {}, dps = {}, explanation = "Test Band explanation text." },
    { itemId = 106, name = "Test Cloak", slot = "back", replaces = "Worn Cloak", itemLevel = 62,
      verdict = "insufficient_confidence", verdictText = "Not enough confidence", direction = "unclear",
      pct = { wowsims = 0.30, mythicsim = 0.05 }, err = { wowsims = 0.10, mythicsim = 0.10 }, explanation = "Test Cloak explanation text." },
    { itemId = 107, name = "Test Boots", slot = "feet", replaces = "Worn Boots", itemLevel = 55,
      verdict = "single_engine", verdictText = "Single engine only", direction = "downgrade", pct = { wowsims = -1.25 },
      setChange = "Other Set 1 to 2, gains 2-piece", explanation = "Test Boots explanation text." },
    { itemId = 108, name = "Test Gloves", slot = "hands", replaces = "Worn Gloves", itemLevel = 56,
      verdict = "confirmed_downgrade", verdictText = "Confirmed downgrade", direction = "downgrade",
      pct = { wowsims = -2.25, mythicsim = -2.75 },
      setChange = "Test Armor 6 to 5, loses 6-piece; Other Set 1 to 2, gains 2-piece", explanation = "Test Gloves explanation text." },
    -- As little as an item can have.
    { itemId = 109, slot = "waist", verdict = "not_simulated", setChange = "Lone Set 0 to 1" },
    "not an item",
}
for i = 1, 40 do
    items[#items + 1] = { itemId = 200 + i, name = ("Filler %02d"):format(i), slot = "legs", replaces = "Worn Legs", itemLevel = 40,
        verdict = "single_engine", verdictText = "Single engine only", direction = "downgrade", pct = { wowsims = -10 - i },
        explanation = "Filler explanation text." }
end
RaidIQ_Results = {
    schema = 1,
    generatedAt = "2026-12-28T11:00:00Z",
    companionVersion = "9.9.9-test",
    characters = {
        ["Player-9999-0TEST001"] = {
            name = "Waza", realm = "Wuwu", status = "complete", statusText = "Status sentence from the companion.",
            computedAt = "2026-12-28T10:59:00Z", snapshotAt = "2026-12-28T10:00:00Z", gearHash = "set by the test",
            preset = "Test preset",
            engines = {
                { id = "wowsims", name = "WoWSims", version = "ws-test-1", baselineDps = 1000.5, stdErr = 0.25, iterations = 1234 },
                { id = "mythicsim", name = "MythicSim", version = "ms-test-2", baselineDps = 1010.5, stdErr = 0.35, iterations = 4321 },
            },
            sets = { "Test Armor: 6 pieces (bonuses active at 2, 4, 6)" },
            items = items,
            best = {
                changes = { { slot = "head", from = "Worn Helm", to = "Test Crown" }, { slot = "neck", to = "Test Amulet" } },
                pct = { wowsims = 6.75 },
                note = "Verbatim note about the best configuration.",
            },
            skippedCount = 17,
            notes = { "First limitation.", "Second limitation." },
        },
    },
}
