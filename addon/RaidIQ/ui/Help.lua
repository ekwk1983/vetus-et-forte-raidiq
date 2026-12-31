-- Help page and the prompt shown once, at the first login with the addon.

local _, ns = ...
local UI = ns.UI

local STEPS = {
    "Start the RaidIQ companion on your PC (raidiq-companion.exe). It sits in the system tray, next to the clock. "
        .. "It does the simulating; this addon only shows the results.",
    "In game, click Take snapshot on the Overview page, or type /raidiq sync.",
    "Type /reload. The game only saves addon data when the interface reloads or you log out, so the companion "
        .. "cannot see your snapshot before that.",
    "Wait. The companion's tray tooltip shows its progress. A full pass takes several minutes.",
    "When the tray tooltip says results are ready, type /reload again.",
    "Open Upgrades or Best in slot, or hover any item: simulated items show their result in the tooltip.",
}

local function HelpText()
    local lines = { UI.Color(UI.GOLD, "How to use RaidIQ"), "" }
    for i, step in ipairs(STEPS) do
        lines[#lines + 1] = i .. ". " .. step
        lines[#lines + 1] = ""
    end
    local function Section(title, ...)
        lines[#lines + 1] = UI.Color(UI.GOLD, title)
        for _, text in ipairs({ ... }) do lines[#lines + 1] = text end
        lines[#lines + 1] = ""
    end
    Section("Where am I in these steps?",
        "The strip at the bottom of this window always says what to do next. The Overview page has the same steps "
        .. "as a checklist.")
    Section("When to do it again",
        "After you change gear or talents, take a new snapshot and reload, as above; the Overview says NEW SNAPSHOT until it is simulated. "
        .. "With automatic snapshots on (Settings), only the reload is needed.")
    Section("Reading a result",
        "Each percentage is the change in simulated damage against what you wear now, in that engine.",
        "Confirmed upgrade or downgrade: both engines agree and the difference is clear.",
        "Single engine only: one engine has a figure. Clear downgrades are not cross-checked, to save time.",
        "Engines disagree, Not enough confidence, Negligible difference: treat these as a coin toss.",
        "No figure: that engine could not simulate the item. Nothing is ever estimated or made up.")
    Section("The pages",
        "Upgrades: every simulated item, with sorting, filters and a detail panel. Shift-click links an item in chat.",
        "Best in slot: the best simulated item for each slot.",
        "Owned: items in your bags or bank worth wearing now. Open your bank once so it is included.",
        "Sets: what each item would do to your set bonuses.",
        "Loot council: one item, with every raider's own result side by side. It only informs; officers decide.",
        "Roster check: tick guild ranks and see who has uploaded results, how old they are and on which engines.",
        "Export: text for the RaidIQ, WoWSims and MythicSim websites, to copy by hand.")
    Section("Commands",
        "/raidiq opens or closes this window. /raidiq sync takes a snapshot.",
        "/raidiq overview, upgrades, bis, owned, sets, loot, export, settings, about, help open a page.",
        "/raidiq add <item link or number> adds any item to your simulations (shift-click an item to put its link in, or paste its Wowhead address). The Upgrades page has a box for the same: click it and shift-click an item, or type the number or paste the address, then press Add item. The second box is optional: it takes the affix number, which is the number after bonus= in the Wowhead address of an item with a random affix. The button Items you added beside it lists the items you added, each with its result and a Remove button. "
            .. "/raidiq remove takes it off, and also takes off an item that is listed because it is in your bags. "
            .. "/raidiq added lists them with their results.")
    Section("If nothing happens",
        "Check that the companion is running and that its tray menu does not show a problem.",
        "Check that you reloaded after the snapshot, and again after the companion finished.",
        "Every damage spec is simulated. Healers and tanks are not yet and get a NOT SUPPORTED message.",
        "Each spec is simulated with its standard playstyle unless you pick another on the Settings page "
            .. "(for example turret or melee for Survival, Backstab for Combat). Hunters and warlocks can pick their pet there too. "
            .. "After a change press Sync and reload. A playstyle marked WoWSims only is simulated by that engine alone.")
    return table.concat(lines, "\n")
end

UI.pages.help = function(page)
    local panel = UI.CreatePanel(page)
    panel:SetAllPoints()
    local area = UI.CreateTextArea(panel, UI.PAGE_WIDTH - 20, UI.PAGE_HEIGHT - 20)
    area:SetPoint("TOPLEFT", 10, -10)
    area:SetText(HelpText(), true)
end

local prompt

local function CreatePrompt()
    prompt = CreateFrame("Frame", "RaidIQWelcome", UIParent)
    prompt:SetSize(440, 170)
    prompt:SetPoint("CENTER", UIParent, "CENTER", 0, 120)
    prompt:SetFrameStrata("DIALOG")
    prompt:SetClampedToScreen(true)
    prompt:EnableMouse(true)
    UI.PaintWindow(prompt)
    local title = UI.CreateLine(prompt, 400, 24, "large")
    title:SetPoint("TOPLEFT", 14, -10)
    title:SetText("Welcome to RaidIQ")
    local text = UI.CreateText(prompt, 410, "normal")
    text:SetPoint("TOPLEFT", 14, -42)
    text:SetText("RaidIQ shows which items are real upgrades for your character, from simulations run by the "
        .. "RaidIQ companion on your PC. It takes six short steps to get your first results.")
    local function Done()
        ns.db.settings.welcomeShown = true
        prompt:Hide()
    end
    local show = UI.CreateButton(prompt, "Show me how", 150, function()
        Done()
        ns.OpenWindow("help")
    end, 26)
    show:SetPoint("BOTTOMLEFT", 14, 12)
    local later = UI.CreateButton(prompt, "Not now", 110, Done, 26)
    later:SetPoint("LEFT", show, "RIGHT", 10, 0)
    local hint = UI.CreateLine(prompt, 150, 16)
    hint:SetPoint("LEFT", later, "RIGHT", 10, 0)
    hint:SetText("Later: /raidiq help")
end

---Show the welcome prompt once per account. Either button, or opening Help, stops it coming back.
function ns.ShowWelcome()
    if not ns.db or ns.db.settings.welcomeShown then return end
    if not prompt then CreatePrompt() end
    prompt:Show()
end
