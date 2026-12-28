-- MADE-UP TEST DATA for the loot council page. The raiders do not exist and no figure comes from a simulation.
-- The stand-in client's clock reads 2026-12-28 12:00 UTC.
local ENGINES = { { id = "wowsims", name = "WoWSims" }, { id = "mythicsim", name = "MythicSim" } }
RaidIQ_Results = {
    schema = 1,
    characters = {},
    guild = {
        schema = 1,
        fetchedAt = "2026-12-28T11:40:00Z",
        members = {
            -- No Test Helm here, and the cross-check is not finished. First in the file, so sorting has work to do.
            { name = "Tovin", realm = "Wuwu", class = "MAGE", spec = "frost", status = "partial",
              computedAt = "2026-12-28T11:30:00Z", uploadedAt = "2026-12-28T11:31:00Z", preset = "Test preset",
              engines = { ENGINES[1] },
              items = {
                  { itemId = 304, name = "Test Wand", slot = "ranged", replaces = "Worn Wand", pct = { wowsims = 0.75 },
                    verdict = "single_engine", verdictText = "Single engine only", direction = "upgrade" },
              } },
            -- Ten days old, and already owns the helm.
            { name = "Mirelle", realm = "Wuwu", class = "ROGUE", spec = "combat", status = "complete",
              computedAt = "2026-12-18T11:00:00Z", uploadedAt = "2026-12-18T11:01:00Z", preset = "Test preset",
              engines = ENGINES,
              items = {
                  { itemId = 103, name = "Test Helm", slot = "head", replaces = "Worn Hood", pct = { wowsims = -0.90 },
                    verdict = "single_engine", verdictText = "Single engine only", direction = "downgrade", owned = true },
              } },
            { name = "Waza", realm = "Wuwu", class = "PALADIN", spec = "retribution", status = "complete",
              computedAt = "2026-12-28T10:00:00Z", uploadedAt = "2026-12-28T10:01:00Z", preset = "Test preset",
              engines = ENGINES,
              items = {
                  { itemId = 103, name = "Test Helm", slot = "head", replaces = "Worn Helm",
                    pct = { wowsims = 1.00, mythicsim = 1.50 },
                    verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade",
                    setChange = "Test Armor 6 to 5, loses 6-piece",
                    setBreak = { engine = "WoWSims", costPct = -0.80, itemAlonePct = 1.80 } },
                  -- One ring, both fingers: the better one counts.
                  { itemId = 305, name = "Test Band", slot = "finger1", pct = { wowsims = 0.20, mythicsim = 0.20 },
                    verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade" },
                  { itemId = 305, name = "Test Band", slot = "finger2", pct = { wowsims = 0.60, mythicsim = 0.60 },
                    verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade" },
              } },
            { name = "Brakk", realm = "Otherrealm", class = "WARRIOR", spec = "fury", status = "complete",
              computedAt = "2026-12-27T11:00:00Z", uploadedAt = "2026-12-27T11:01:00Z", preset = "Test preset",
              engines = ENGINES,
              items = {
                  { itemId = 103, name = "Test Helm", slot = "head", replaces = "Worn Cap",
                    pct = { wowsims = 2.40, mythicsim = 2.00 },
                    verdict = "confirmed_upgrade", verdictText = "Confirmed upgrade", direction = "upgrade" },
                  { itemId = 101, name = "Test Blade", slot = "mainHand", replaces = "Worn Axe",
                    pct = { wowsims = 3.00, mythicsim = -3.00 },
                    verdict = "conflicting", verdictText = "Engines disagree", direction = "unclear" },
              } },
        },
    },
}
