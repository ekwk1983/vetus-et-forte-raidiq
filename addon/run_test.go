package addon

import (
	"os"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// These tests run the addon in a stand-in client (testdata/wowstub.lua). They
// catch Lua errors, wrong text and rough layout mistakes. They are not a test
// in the real game client.

type client struct {
	t *testing.T
	L *lua.LState
}

const entryLua = `RaidIQ_Results.characters["Player-9999-0TEST001"]`

// start loads the addon with a results file and logs the character in. setup
// is Lua that runs before the addon loads, with ENTRY set to the character's
// results when there are any.
func start(t *testing.T, resultsFile, setup string) *client {
	t.Helper()
	c := &client{t, lua.NewState()}
	t.Cleanup(c.L.Close)
	c.file("testdata/wowstub.lua")
	if resultsFile != "" {
		c.file(resultsFile)
		c.run(`ENTRY = ` + entryLua)
	}
	c.run(setup)
	toc, _ := Files.ReadFile("RaidIQ/RaidIQ.toc")
	ns := c.L.NewTable()
	c.L.SetGlobal("NS", ns)
	for _, line := range strings.Split(string(toc), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		src, _ := Files.ReadFile("RaidIQ/" + line)
		fn, err := c.L.Load(strings.NewReader(string(src)), line)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		c.L.Push(fn)
		c.L.Push(lua.LString("RaidIQ"))
		c.L.Push(ns)
		if err := c.L.PCall(2, 0, nil); err != nil {
			t.Fatalf("loading %s: %v", line, err)
		}
	}
	// The hash the addon would have stored for the worn gear.
	c.run(`if ENTRY and ENTRY.gearHash == "set by the test" then ENTRY.gearHash = NS.GearHash(NS.CollectEquipment()) end`)
	c.run(`STUB.fire("ADDON_LOADED", "RaidIQ")`)
	c.run(`STUB.now = STUB.now + 1`)
	c.run(`STUB.fire("PLAYER_LOGIN")`)
	c.run(`STUB.fire("PLAYER_ENTERING_WORLD", true, false)`)
	return c
}

func (c *client) file(path string) {
	c.t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		c.t.Fatal(err)
	}
	if err := c.L.DoString(string(b)); err != nil {
		c.t.Fatalf("%s: %v", path, err)
	}
}

func (c *client) run(code string) {
	c.t.Helper()
	if err := c.L.DoString(code); err != nil {
		c.t.Fatalf("%s\n%v", code, err)
	}
}

func (c *client) slash(command string) {
	c.t.Helper()
	c.run(`SlashCmdList["RAIDIQ"]("` + command + `")`)
}

func (c *client) click(text string) {
	c.t.Helper()
	c.run(`STUB.click("` + text + `")`)
}

// choose picks an entry of a drop-down list.
func (c *client) choose(dropdown, option string) {
	c.t.Helper()
	c.click(dropdown + ":")
	c.click(option)
}

func (c *client) eval(expr string) string {
	c.t.Helper()
	c.run(`RESULT = tostring(` + expr + `)`)
	return c.L.GetGlobal("RESULT").String()
}

// shows checks the text on the screen; an entry starting with "!" must not be there.
func (c *client) shows(wants ...string) {
	c.t.Helper()
	c.check(c.eval(`STUB.text()`), wants...)
}

func (c *client) check(text string, wants ...string) {
	c.t.Helper()
	failed := false
	for _, want := range wants {
		absent := strings.HasPrefix(want, "!")
		if strings.Contains(text, strings.TrimPrefix(want, "!")) == absent {
			c.t.Errorf("expected %q", want)
			failed = true
		}
	}
	if failed {
		c.t.Logf("text:\n%.6000s", text)
	}
}

// rows returns the first cells of the visible table rows, top to bottom.
func (c *client) rows() string {
	c.t.Helper()
	return c.eval(`(function()
		local out = {}
		for _, f in ipairs(STUB.frames) do
			if f.cells and STUB.visible(f) then
				out[#out + 1] = f.group.__text ~= "" and "[" .. STUB.plain(f.group.__text) .. "]" or STUB.plain(f.cells[1].__text)
			end
		end
		return table.concat(out, ", ")
	end)()`)
}

func (c *client) wantRows(prefix string) {
	c.t.Helper()
	if got := c.rows(); !strings.HasPrefix(got, prefix) {
		c.t.Errorf("rows are %q, want them to start with %q", got, prefix)
	}
}

// layout checks for overlapping or misplaced text. With RAIDIQ_PICTURE set it
// also logs a rough picture of the window.
func (c *client) layout(what string) {
	c.t.Helper()
	if p := c.eval(`table.concat(STUB.layoutProblems(), "\n")`); p != "" {
		c.t.Errorf("%s:\n%.3000s", what, p)
	}
	if os.Getenv("RAIDIQ_PICTURE") != "" {
		c.t.Logf("%s\n%s", what, c.eval(`STUB.picture()`))
	}
}

const synthetic = "testdata/Results.synthetic.lua"

// Worn gear: an enchanted sword and a helm; the rest is empty.
const wearing = `STUB.gear[16] = STUB.link(901, "Worn Sword", 1900); STUB.gear[1] = STUB.link(902, "Worn Helm")`

var pages = []string{"overview", "upgrades", "bis", "owned", "sets", "loot", "roster", "export", "settings", "about", "help"}

func TestEveryPageWithSyntheticResults(t *testing.T) {
	c := start(t, synthetic, wearing)
	want := map[string][]string{
		"overview": {"Waza (Wuwu)", "Level 60 Paladin", "Worn Sword", "Crusader", "Enchant Weapon - Crusader", "Chance on hit: Holy Strength, +100 strength, for 15 s (1 per minute)", "Text size", "A+", "none", "empty", "Ranged", "FRESH",
			"WoWSims: 1000.5 DPS \u00b1 0.25, 1234 iterations", "version ms-test-2", "Preset: Test preset",
			"Test Armor: 6 pieces", "5. Results shown [done]", "Take snapshot", "Reload UI", "Bank: not read yet"},
		"upgrades": {"Add item", "Affix / bonus number (optional)", "click the box, then shift-click an item", "Leave it empty for an item without an affix", "Items you added (0)", "Showing 3 of 49", "best average percent first", "Test Blade", "+4.00%", "71", "Main hand", "Confirmed upgrade",
			"no figure", "Item alone", "Set cost", "Set bonus", "LOSES 6-piece", "+1.80%", "-0.80%", "Click an item", "Status sentence", "Computed 2026-12-28 10:59 UTC (1 hour ago)"},
		"bis": {"Worn Helm", "Test Crown", "Personal BiS", "Set cost", "already deducted", "Get", "#1", "#1 is the biggest gain", "Keep what you wear", "Compared in Finger 2 only", "Nothing simulated for this slot",
			"not a proven optimum", "WoWSims +6.75%", "MythicSim no figure", "Verbatim note about the best configuration.",
			"Head: Worn Helm -> Test Crown", "Neck: empty slot -> Test Amulet"},
		"owned": {"2 simulated, 1 is an upgrade now", "Test Helm", "Test Ring", "!Test Blade", "opened your bank once"},
		"sets": {"Test Armor: 6 pieces", "Would lose a bonus (1)", "Would gain a bonus (1)", "Would lose one bonus and gain another (1)",
			"Other set change (1)", "Other Set 1 to 2, gains 2-piece", "-1.25%"},
		"loot":     {"No guild results yet", "Join guild", "/reload", "RaidIQ never hands out loot."},
		"roster":   {"> Roster check", "No guild roster yet", "press J"},
		"export":   {"raidiq.character", "Ctrl+C", "> RaidIQ"},
		"settings": {"[x] Show results in item tooltips", "[x] Show the minimap button", "Window scale: 100%", "Show at first: Upgrades only", "Reset window position"},
		"about": {"RaidIQ addon 0.4.4", "9.9.9-test", "version ws-test-1", "4321 iterations", "First limitation.", "Second limitation.",
			"Not simulated: 17", "Status sentence from the companion.", "THIRD_PARTY.md", "MIT"},
		"help": {"How to use RaidIQ", "1. Start the RaidIQ companion", "Reading a result", "/raidiq sync"},
	}
	for _, page := range pages {
		c.slash(page)
		if len(want[page]) == 0 {
			t.Errorf("no expectations for %s", page)
		}
		c.shows(want[page]...)
		c.shows("Snapshot: less than a minute ago, not saved to disk yet", "Results: FRESH", "Next: Optional")
		c.layout(page)
	}
	c.slash("nonsense")
	printed := c.eval(`table.concat(STUB.printed, "\n")`)
	c.check(printed, "Results ready: 3 upgrades", "owned, sets, loot, export, settings, about")
	// Navigation by its own buttons.
	for _, label := range []string{"Overview", "Upgrades", "Best in slot", "Owned", "Sets", "Loot council", "Export", "Settings", "About"} {
		c.click(label)
		c.shows("> " + label)
	}
}

func TestUpgradesSortFilterSelect(t *testing.T) {
	c := start(t, synthetic, wearing)
	c.slash("upgrades")
	c.wantRows("Test Blade, Test Crown, Test Helm")

	// Every verdict group.
	c.choose("Verdict", "Confirmed upgrades")
	c.shows("Showing 2 of 49")
	c.wantRows("Test Blade, Test Helm")
	c.choose("Verdict", "Uncertain")
	c.shows("Showing 3 of 49", "Engines disagree (unclear)", "Not enough confidence (unclear)", "Negligible difference")
	c.choose("Verdict", "Downgrades")
	c.shows("Showing 42 of 49", "Single engine only (downgrade)")
	c.choose("Verdict", "All")
	c.shows("Showing 49 of 49")

	// Every column, both directions. Rows without a value stay last.
	for _, s := range []struct{ header, first, second string }{
		{"Item", "Filler 01, Filler 02", "Test Ring, Test Helm, Test Gloves"},
		{"iLvl", "Test Blade, Test Helm", "Filler 01"},
		{"Slot", "Test Crown, Test Helm, Test Cloak", "Test Blade, Test Ring"},
		{"WoWSims", "Test Blade, Test Crown, Test Helm, Test Band", "Filler 40, Filler 39"},
		{"MythicSim", "Test Blade, Test Helm, Test Cloak", "Test Gloves, Test Band, Test Ring"},
		{"Verdict", "Test Blade, Test Helm, Test Crown, Test Band", "Item 109, Test Gloves"},
		{"Item alone", "Test Helm, Test Blade", "Test Helm, Test Blade"},
		{"Set cost", "Test Helm, Test Blade", "Test Helm, Test Blade"},
		{"Set bonus", "Item 109, Test Boots, Test Helm, Test Gloves", "Test Gloves, Test Helm, Test Boots, Item 109"},
	} {
		// Drop-down buttons start with "Slot:" and "Verdict:"; the header is the one in the table.
		click := `for _, f in ipairs(STUB.frames) do
			if f.label and STUB.visible(f) and f.__scripts.OnClick then
				local text = STUB.plain(f.label.__text)
				if text == "` + s.header + `" or text == "` + s.header + ` ^" or text == "` + s.header + ` v" then f:Click() return end
			end
		end error("no header ` + s.header + `")`
		c.run(click)
		c.wantRows(s.first)
		c.shows("sorted by " + s.header + ", ")
		c.run(click)
		c.wantRows(s.second)
		c.layout("sorted by " + s.header)
	}
	c.shows("Set bonus v")
	c.click("Best first")
	c.wantRows("Test Blade, Test Crown, Test Helm")
	c.shows("best average percent first", "!Set bonus v")

	// Scrolling reuses the same frames and keeps rows without figures last.
	before := c.eval(`#STUB.frames`)
	c.run(`for i = 1, 40 do STUB.wheel("Filler", -1) end`)
	c.shows("Filler 40", "Item 109", "!Test Blade")
	c.run(`for i = 1, 40 do STUB.wheel("Filler", 1) end`)
	c.wantRows("Test Blade")
	if after := c.eval(`#STUB.frames`); after != before {
		t.Errorf("scrolling made frames: %s before, %s after", before, after)
	}

	// Slot, zone, owned and name filters.
	c.choose("Slot", "Head")
	c.shows("Slot: Head", "Showing 2 of 49")
	c.click("Slot:")
	c.shows("> Head", "Finger 2", "Waist", "!Trinket 1")
	c.layout("slot list open")
	c.click("Slot:") // the same button closes it
	c.shows("!Waist")
	c.choose("Slot", "All")
	c.choose("Zone", "Beta Depths")
	c.shows("Showing 2 of 49")
	c.wantRows("Test Crown, Test Helm")
	c.click("[  ] Owned only")
	c.shows("[x] Owned only", "Showing 1 of 49")
	c.choose("Zone", "Alpha Halls")
	c.wantRows("Test Helm")
	c.choose("Zone", "All")
	c.shows("Showing 2 of 49")
	c.click("[x] Owned only")
	c.run(`STUB.type("search", " BAND ")`)
	c.shows("Showing 1 of 49", "Test Band")
	c.run(`STUB.type("search", "zzz")`)
	c.shows("Showing 0 of 49", "No item matches these filters")
	c.layout("no match")
	c.run(`STUB.type("search", "")`)
	c.shows("Showing 49 of 49", "Search by name")

	// Selection and the detail panel.
	c.click("Test Blade")
	c.shows("Slot: Main hand \u00b7 Item level: 71", "Replaces: Worn Sword", "WoWSims: +4.00% \u00b1 0.10, +40.5 DPS",
		"MythicSim: +3.00% \u00b1 0.20, +30.5 DPS", "Verdict: Confirmed upgrade", "Owned: no", "Classed as: Immediate upgrade, Personal BiS",
		"Set change: none", "Enchant: carries over Test Enchant", "Source: drop: Boss One", "Test Blade explanation text.", "!Click an item")
	c.layout("detail")
	c.click("Test Helm")
	c.shows("Set-break split (WoWSims): the item alone +1.80%, breaking the set -0.80% (plus or minus 0.05%), net +1.00%.")
	c.layout("detail with a set-break split")
	c.click("Test Crown")
	c.shows("MythicSim: not simulated in this engine", "Test Crown explanation text.", "!Test Blade explanation")
	c.click("Test Ring")
	c.shows("Replaces: nothing, the slot was empty", "Owned: yes", "Classed as: nothing")
	c.click("Test Band")
	c.shows("WoWSims: +0.90% (error not given)")
	c.run(`STUB.type("search", "109")`)
	c.shows("Showing 0 of 49", "Click an item") // the name is missing from the file, and the selection is gone
	c.run(`STUB.type("search", "")`)
	c.choose("Slot", "Waist")
	c.click("Item 109")
	c.shows("Item level: not given", "WoWSims: not simulated in this engine", "The results give no explanation.", "Verdict: Not simulated")
	c.choose("Slot", "All")

	// Hover, and chat links.
	c.run(`STUB.hover("Test Blade")`)
	c.check(c.eval(`STUB.tooltip()`), "item 101", "RaidIQ: ", "Confirmed upgrade", "replaces Worn Sword")
	c.run(`STUB.shift = true; STUB.click("Test Helm")`)
	c.shows("Test Helm explanation text.") // no chat box open: a normal click
	c.run(`STUB.chatOpen = true; STUB.click("Test Blade")`)
	c.check(c.eval(`table.concat(STUB.printed, "\n")`), "has not loaded this item yet")
	c.run(`STUB.items[101] = "Test Blade"; STUB.fire("GET_ITEM_INFO_RECEIVED", 101, true); STUB.click("[Test Blade]")`)
	c.check(c.eval(`table.concat(STUB.inserted)`), "|Hitem:101")
	c.shows("Test Helm explanation text.")
}

func TestOtherPagesInteract(t *testing.T) {
	c := start(t, synthetic, wearing)
	c.slash("owned")
	c.wantRows("Test Helm, Test Ring")
	c.click("Test Helm")
	c.shows("Test Helm explanation text.")
	c.choose("Verdict", "Uncertain")
	c.wantRows("Test Ring")
	c.slash("sets")
	c.wantRows("[Would lose a bonus (1)], Test Helm, [Would gain a bonus (1)], Test Boots")
	c.click("Would lose a bonus") // headings do nothing
	c.shows("Click an item")
	c.click("Test Gloves")
	c.shows("Test Gloves explanation text.")
	c.slash("bis")
	c.run(`STUB.hover("Head")`)
	c.check(c.eval(`STUB.tooltip()`), "item 102")
	c.slash("overview")
	c.run(`STUB.hover("Main hand")`)
	c.check(c.eval(`STUB.tooltip()`), "worn 16")
	c.click("Reload UI")
	if c.eval(`STUB.reloaded`) != "true" {
		t.Error("Reload UI did nothing")
	}
	// Export tabs, and the text can't be changed by typing.
	c.slash("export")
	// The on-screen button is also titled RaidIQ; keep it out of the way of the tab of that name.
	c.run(`RaidIQLauncher:Hide()`)
	for _, tab := range []string{"WoWSims", "MythicSim", "RaidIQ"} {
		c.click(tab)
		c.shows("> " + tab)
	}
	c.run(`local box = STUB.focus; local text = box:GetText(); box.__text = "typed"; box.__scripts.OnTextChanged(box, true)
		assert(box:GetText() == text and #text > 100, "typing changed the export")`)
	c.run(`STUB.combat = true`)
	c.slash("export")
	c.shows("You are in combat")
}

func TestSettingsAndWindow(t *testing.T) {
	c := start(t, synthetic, wearing)
	c.slash("upgrades")
	c.shows("Verdict: Upgrades only")
	c.slash("settings")
	c.click("[x] Show results in item tooltips")
	c.click("[x] Show the minimap button")
	c.shows("[  ] Show results in item tooltips", "[  ] Show the minimap button")
	c.check(c.eval(`tostring(RaidIQDB.settings.showTooltips) .. tostring(RaidIQMinimapButton:IsShown())`), "falsefalse")
	c.choose("Show at first", "Downgrades")
	c.run(`for i = 1, 14 do STUB.click("Larger") end`)
	c.shows("Window scale: 150% (largest)")
	c.run(`for i = 1, 18 do STUB.click("Smaller") end`)
	c.shows("Window scale: 80% (smallest)")
	c.check(c.eval(`RaidIQFrame:GetScale()`), "0.8")
	c.slash("upgrades")
	c.shows("Verdict: Downgrades", "Showing 42 of 49")

	// Dragging saves the position; Reset clears it.
	c.run(`RaidIQFrame:ClearAllPoints(); RaidIQFrame:SetPoint("TOPLEFT", UIParent, "TOPLEFT", 30, -40)
		RaidIQFrame:GetScript("OnDragStop")(RaidIQFrame)
		local p = RaidIQDB.settings.windowPosition
		assert(p.point == "TOPLEFT" and p.x == 30 and p.y == -40)`)
	c.slash("settings")
	c.click("Reset window position")
	c.check(c.eval(`tostring(RaidIQDB.settings.windowPosition) .. (RaidIQFrame:GetPoint())`), "nilCENTER")

	// Close, and open again on the last page. The age ticker only runs while the window is open.
	c.run(`assert(STUB.ticker); STUB.ticker.fn()`)
	c.click("Close X")
	c.run(`assert(not RaidIQFrame:IsShown() and not STUB.ticker and UISpecialFrames[1] == "RaidIQFrame")`)
	c.slash("")
	c.shows("> Settings")
	c.slash("")
	c.run(`assert(not RaidIQFrame:IsShown())`)
}

func TestSavedWindowSettings(t *testing.T) {
	c := start(t, synthetic, `RaidIQDB = { settings = { lastPage = "sets", windowScale = 5,
		windowPosition = { point = "TOPLEFT", relativePoint = "TOPLEFT", x = 7, y = -8 } } }`)
	c.slash("")
	c.shows("> Sets")
	c.check(c.eval(`table.concat({ RaidIQFrame:GetScale(), (RaidIQFrame:GetPoint()) }, " ")`), "1.5 TOPLEFT")

	c = start(t, synthetic, `RaidIQDB = { settings = { lastPage = "gone", windowScale = "x", upgradesFilter = "?",
		windowPosition = { point = "NOWHERE", relativePoint = "TOPLEFT", x = 7, y = -8 } } }`)
	c.slash("")
	c.shows("> Overview")
	c.check(c.eval(`(RaidIQFrame:GetPoint())`), "CENTER")
	c.slash("upgrades")
	c.shows("Verdict: Upgrades only")
}

// Every condition of the results is said in words on every results page and in the status strip.
func TestStates(t *testing.T) {
	onDisk := `RaidIQDB = { settings = { autoSnapshot = false }, characters = { ["Player-9999-0TEST001"] = {
		snapshotAt = "2026-12-28T09:00:00Z", gearHash = HASH } } };`
	for _, s := range []struct {
		name, file, setup, after string
		want                     []string // on every page, in the status strip
		sentence                 string   // on the pages about results
		usable                   bool
	}{
		{"no snapshot", "", `RaidIQDB = { settings = { autoSnapshot = false } }`, "",
			[]string{"Snapshot: none yet", "MISSING", "Next: Press Take snapshot"}, "There are no results for this character yet.", false},
		{"snapshot not on disk", "", wearing, "",
			[]string{"not saved to disk yet", "MISSING", "Next: Type /reload so the companion can read your snapshot."}, "There are no results", false},
		{"companion at work", "", onDisk, `RaidIQDB.characters["Player-9999-0TEST001"].gearHash = NS.WornGearHash()`,
			[]string{"Snapshot: 3 hours ago", "MISSING", "Next: In the RaidIQ companion press Simulate now"}, "There are no results", false},
		{"damaged file", "", `RaidIQ_Results = 5`, "", []string{"UNREADABLE", "damaged"}, "damaged", false},
		{"newer format", synthetic, `RaidIQ_Results.schema = 2`, "", []string{"UNREADABLE", "needs updating"}, "needs updating", false},
		{"unsupported", synthetic, `ENTRY.status, ENTRY.items, ENTRY.statusText = "unsupported", {}, "No settings for Holy."`, "",
			[]string{"NOT SUPPORTED"}, "No settings for Holy.", false},
		{"error", synthetic, `ENTRY.status, ENTRY.items, ENTRY.gearHash, ENTRY.statusText = "error", {}, nil, "It broke because."; ENTRY.snapshotAt = "2027"`, "",
			[]string{"ERROR", "companion.log"}, "It broke because.", false},
		{"partial", synthetic, `ENTRY.status = "partial"`, "", []string{"PARTIAL", "Next: Keep the RaidIQ companion running"}, "Status sentence", true},
		{"already simulated", synthetic, "", `local r = NS.CharacterRecord(); r.contentHash = r.contentHash or "abcd0001"; ENTRY.snapshotHash = r.contentHash`,
			[]string{"FRESH", "Next: Nothing. This snapshot has already been simulated"}, "This snapshot has already been simulated.", true},
		{"snapshot not simulated", synthetic, "", `NS.CharacterRecord().contentHash = "abcd0001"; ENTRY.snapshotHash = "abcd0002"`,
			[]string{"NEW SNAPSHOT"}, "has not been simulated yet", true},
		{"added item not simulated", synthetic, "", `local r = NS.CharacterRecord(); r.contentHash = "abcd0001"; r.watch = { 1234 }; ENTRY.snapshotHash = "abcd0001"`,
			[]string{"NEW SNAPSHOT"}, "has not been simulated yet", true},
		{"complete but empty", synthetic, `ENTRY.items, ENTRY.best = {}, nil`, "", []string{"FRESH"}, "Status sentence", true},
	} {
		t.Run(s.name, func(t *testing.T) {
			c := start(t, s.file, s.setup)
			c.run(s.after)
			for _, page := range pages {
				c.slash(page)
				c.shows(s.want...)
				c.layout(page)
				switch page {
				case "overview", "about":
					c.shows(s.sentence)
				case "upgrades", "bis", "owned", "sets":
					c.shows(s.sentence)
					if s.usable {
						c.shows("!No item results to show")
					} else {
						c.shows("No item results to show", "What to do next: ")
					}
				}
			}
			switch s.name {
			case "complete but empty":
				c.slash("upgrades")
				c.shows("The results list no items.", "Showing 0 of 0")
				c.slash("owned")
				c.shows("No simulated item is in your bags or bank.")
				c.slash("sets")
				c.shows("No simulated item changes")
				c.slash("bis")
				c.shows("The results hold no combined configuration.")
			}
		})
	}
}

// The file the companion really wrote. It may be replaced by a newer one, so
// what to expect is read from the file itself.
func TestRealResultsFile(t *testing.T) {
	const sample = "testdata/Results.sample.lua"
	if _, err := os.Stat(sample); err != nil {
		t.Skip("no " + sample)
	}
	c := start(t, sample, "")
	for _, page := range pages {
		c.slash(page)
		c.layout(page)
	}
	c.slash("about")
	c.run(`local text = STUB.text()
		for _, e in ipairs(ENTRY.engines) do assert(text:find(e.name, 1, true) and text:find(e.version, 1, true), e.name) end`)
	c.slash("upgrades")
	c.choose("Verdict", "All")
	c.run(`local n = #ENTRY.items
		local text = STUB.text()
		assert(text:find(("Showing %d of %d"):format(n, n), 1, true), "count")
		assert(n == 0 or text:find(ENTRY.items[1].name, 1, true), "the best item is not on the first screen")`)
	if c.eval(`#ENTRY.items > 0`) == "true" {
		c.run(`STUB.click(ENTRY.items[1].name)`)
		c.run(`assert(STUB.text():find(ENTRY.items[1].explanation, 1, true))`)
		c.layout("detail")
	}
}

// The large on-screen button: shown from the first login, opens the window, says the state in words,
// and can be moved, locked, resized and hidden.
func TestLauncherButton(t *testing.T) {
	c := start(t, synthetic, wearing)
	c.run(`assert(RaidIQLauncher and RaidIQLauncher:IsShown(), "the button must be on screen after login")
		assert((RaidIQLauncher:GetPoint()) == "LEFT")
		assert(RaidIQLauncher.title:GetText() == "RaidIQ")
		assert(RaidIQLauncher.label:GetText():find("upgrade"), RaidIQLauncher.label:GetText())`)
	// Left click opens and closes the window; right click opens Settings.
	c.run(`RaidIQLauncher:Click(); assert(RaidIQFrame:IsShown())
		RaidIQLauncher:Click(); assert(not RaidIQFrame:IsShown())
		RaidIQLauncher:Click("RightButton")`)
	c.shows("> Settings", "[x] Show the large RaidIQ button on screen", "[  ] Lock the large button in place")
	// Hover says what to do next.
	c.run(`RaidIQLauncher:GetScript("OnEnter")(RaidIQLauncher); RaidIQLauncher:GetScript("OnLeave")(RaidIQLauncher)`)
	// Dragging saves the position.
	c.run(`RaidIQLauncher:GetScript("OnDragStart")(RaidIQLauncher)
		RaidIQLauncher:ClearAllPoints(); RaidIQLauncher:SetPoint("TOPLEFT", UIParent, "TOPLEFT", 50, -60)
		RaidIQLauncher:GetScript("OnDragStop")(RaidIQLauncher)
		local p = RaidIQDB.settings.launcherPosition
		assert(p.point == "TOPLEFT" and p.x == 50 and p.y == -60)`)
	// Size, within limits.
	c.run(`for i = 1, 9 do STUB.click("Button larger") end`)
	c.check(c.eval(`RaidIQLauncher:GetScale()`), "2")
	c.run(`for i = 1, 9 do STUB.click("Button smaller") end`)
	c.check(c.eval(`RaidIQLauncher:GetScale()`), "0.75")
	c.click("Reset button position")
	c.check(c.eval(`tostring(RaidIQDB.settings.launcherPosition) .. (RaidIQLauncher:GetPoint())`), "nilLEFT")
	c.click("[  ] Lock the large button in place")
	c.check(c.eval(`tostring(RaidIQDB.settings.launcherLocked)`), "true")
	c.click("[x] Show the large RaidIQ button on screen")
	c.run(`assert(not RaidIQLauncher:IsShown())`)

	// No results yet: the button says so. A saved hidden setting keeps it off.
	c = start(t, "", wearing)
	c.check(c.eval(`RaidIQLauncher.label:GetText()`), "No results yet")
	c = start(t, synthetic, `RaidIQDB = { settings = { showLauncher = false } }`)
	c.run(`assert(RaidIQLauncher == nil)`)
}

// The welcome prompt shows once, at the first login, and leads to the Help page.
func TestWelcomeAndHelp(t *testing.T) {
	c := start(t, "", wearing)
	c.run(`assert(RaidIQWelcome and RaidIQWelcome:IsShown(), "no welcome prompt at first login")`)
	c.shows("Welcome to RaidIQ", "Show me how", "Not now", "Later: /raidiq help")
	c.click("Show me how")
	c.run(`assert(not RaidIQWelcome:IsShown() and RaidIQFrame:IsShown() and RaidIQDB.settings.welcomeShown == true)`)
	c.shows("> Help", "How to use RaidIQ", "1. Start the RaidIQ companion", "6. Open Upgrades or Best in slot",
		"Reading a result", "If nothing happens")
	c.layout("help")

	c = start(t, "", wearing)
	c.click("Not now")
	c.run(`assert(not RaidIQWelcome:IsShown() and RaidIQDB.settings.welcomeShown == true and not RaidIQFrame)`)
	c.slash("help")
	c.shows("> Help")

	// Seen before: it does not come back.
	c = start(t, "", `RaidIQDB = { settings = { welcomeShown = true } }`)
	c.run(`assert(RaidIQWelcome == nil)`)
}

const guild = "testdata/Results.guild.lua"

// raider returns the cells of a raider's row in the loot council table.
func (c *client) raider(name string) string {
	c.t.Helper()
	return c.eval(`(function()
		for _, f in ipairs(STUB.frames) do
			if f.cells and STUB.visible(f) and STUB.plain(f.cells[1].__text) == "` + name + `" then
				local out = {}
				for i, cell in ipairs(f.cells) do out[i] = STUB.plain(cell.__text) end
				return table.concat(out, " | ")
			end
		end
		return "no row"
	end)()`)
}

func (c *client) wantRaider(name, want string) {
	c.t.Helper()
	if got := c.raider(name); got != want {
		c.t.Errorf("row of %s\n got %q\nwant %q", name, got, want)
	}
}

func TestLootCouncil(t *testing.T) {
	const advice = "RaidIQ never hands out loot. Percentages are each raider's own simulation against their own gear; officers decide."
	const items = "Test Band, Test Blade, Test Helm, Test Wand"
	c := start(t, guild, wearing)
	c.slash("loot")
	c.shows("> Loot council", "Last updated: 2026-12-28 11:40 UTC (20 minutes ago), 4 raiders", "Showing 4 of 4 items", "Search item by name",
		"3 raiders simulated it, 2 upgrades", "1 raider simulated it, 0 upgrades", "Finger 1, Finger 2", "No item chosen",
		"Click an item above", advice)
	if got := c.rows(); got != items {
		t.Errorf("rows are %q", got)
	}
	c.layout("no item chosen")

	c.click("Test Helm")
	if got, want := c.rows(), items+", Brakk-Otherrealm, Waza-Wuwu, Mirelle-Wuwu, Tovin-Wuwu"; got != want {
		t.Errorf("rows are %q, want %q", got, want)
	}
	c.shows("3 of 4 raiders simulated it", "best average percent first", advice, "Click a raider", "!Click an item above")
	c.wantRaider("Brakk-Otherrealm", "Brakk-Otherrealm | Fury Warrior | +2.40% | +2.00% | - | - | Confirmed upgrade | 1 day | unknown | ")
	c.wantRaider("Waza-Wuwu", "Waza-Wuwu | Retribution Paladin | +1.00% | +1.50% | +1.80% | -0.80% | Confirmed upgrade | 2 hours | unknown | LOSES 6-piece")
	c.wantRaider("Mirelle-Wuwu", "Mirelle-Wuwu | Combat Rogue | -0.90% | - | - | - | Single engine only (downgrade) | OLD, 10 days | unknown | already owns it")
	// A raider without a result: no figure and no judgement anywhere in the row.
	c.wantRaider("Tovin-Wuwu", "Tovin-Wuwu | Frost Mage | - | - | - | - | not simulated | 30 minutes | unknown | cross-check not finished")
	c.check(c.raider("Tovin-Wuwu"), "not simulated", "!not an upgrade", "!0.00%", "!upgrade", "!downgrade")
	c.shows("!not an upgrade", "!0.00%")
	c.layout("item chosen")

	// The detail panel.
	c.click("Waza-Wuwu")
	c.shows("WoWSims +1.00% \u00b7 MythicSim +1.50%", "Head, replaces Worn Helm", "Set change: Test Armor 6 to 5, loses 6-piece",
		"Item alone +1.80%, set cost -0.80% (WoWSims)", "Preset: Test preset")
	c.layout("raider detail")
	c.click("Tovin-Wuwu")
	c.shows("say nothing about this item, good or bad", "!Worn Helm", "!not an upgrade", "!0.00%")

	// Sorting by any column, both ways, keeps the raider without a result last.
	for _, s := range []struct{ header, first, second string }{
		{"Raider", "Brakk-Otherrealm, Mirelle-Wuwu, Waza-Wuwu", "Waza-Wuwu, Mirelle-Wuwu, Brakk-Otherrealm"},
		{"Class/spec", "Mirelle-Wuwu, Brakk-Otherrealm, Waza-Wuwu", "Waza-Wuwu, Brakk-Otherrealm, Mirelle-Wuwu"},
		{"MythicSim", "Brakk-Otherrealm, Waza-Wuwu, Mirelle-Wuwu", "Waza-Wuwu, Brakk-Otherrealm, Mirelle-Wuwu"},
		{"Age", "Waza-Wuwu, Brakk-Otherrealm, Mirelle-Wuwu", "Mirelle-Wuwu, Brakk-Otherrealm, Waza-Wuwu"},
	} {
		c.click(s.header)
		c.wantRows(items + ", " + s.first + ", Tovin-Wuwu")
		c.shows("sorted by " + s.header)
		c.click(s.header)
		c.wantRows(items + ", " + s.second + ", Tovin-Wuwu")
		c.layout("sorted by " + s.header)
	}

	// Search. The chosen item stays until another one is chosen.
	c.run(`STUB.type("search", " BLA ")`)
	c.shows("Showing 1 of 4 items")
	c.wantRows("Test Blade, ")
	c.shows("3 of 4 raiders simulated it")
	c.click("Test Blade")
	c.wantRows("Test Blade, Brakk-Otherrealm, ")
	c.wantRaider("Brakk-Otherrealm", "Brakk-Otherrealm | Fury Warrior | +3.00% | -3.00% | - | - | Engines disagree (unclear) | 1 day | unknown | ")
	c.wantRaider("Waza-Wuwu", "Waza-Wuwu | Retribution Paladin | - | - | - | - | not simulated | 2 hours | unknown | ")
	c.run(`STUB.type("search", "zzz")`)
	c.shows("Showing 0 of 4 items", "No item matches this search.")
	c.layout("no match")
	c.run(`STUB.type("search", "")`)
	c.wantRows(items)

	// A ring compared for both fingers counts once, with the better figure.
	c.click("Test Band")
	c.shows("1 of 4 raiders simulated it")
	c.wantRaider("Waza-Wuwu", "Waza-Wuwu | Retribution Paladin | +0.60% | +0.60% | - | - | Confirmed upgrade | 2 hours | unknown | ")
}

func TestLootCouncilPick(t *testing.T) {
	c := start(t, guild, wearing)
	for _, item := range []string{"Test Helm", "helm", "103", "|cffa335ee|Hitem:103:0:0|h[Test Helm]|h|r"} {
		c.slash("overview")
		c.slash("loot " + item)
		c.shows("Showing 1 of 4 items")
		c.wantRows("Test Helm, Brakk-Otherrealm, Waza-Wuwu, Mirelle-Wuwu, Tovin-Wuwu")
	}
	c.slash("loot test b") // two matches: both stay in the list, none is chosen
	if got := c.rows(); got != "Test Band, Test Blade" {
		t.Errorf("rows are %q", got)
	}
	c.shows("No item chosen")
	c.slash("loot 999")
	c.check(c.eval(`table.concat(STUB.printed, "\n")`), "No raider's results include that item.")
	c = start(t, "", wearing)
	c.slash("loot helm")
	c.shows("No guild results yet")
}

func TestLootCouncilEmptyAndDamaged(t *testing.T) {
	for _, s := range []struct {
		name, setup string
		want        []string
	}{
		{"no results file", "RaidIQ_Results = nil", []string{"No guild results yet"}},
		{"no guild", "RaidIQ_Results.guild = nil", []string{"No guild results yet", "Join guild", "Reload guild results", "/reload"}},
		{"no members", "RaidIQ_Results.guild.members = {}", []string{"No raider has uploaded results yet."}},
		{"members missing", "RaidIQ_Results.guild = {}", []string{"No raider has uploaded results yet."}},
		{"members not a list", "RaidIQ_Results.guild.members = 5", []string{"No raider has uploaded results yet."}},
		{"guild not a table", "RaidIQ_Results.guild = 'x'", []string{"guild results are damaged"}},
		{"newer format", "RaidIQ_Results.guild.schema = 2", []string{"needs updating"}},
		{"no items", "RaidIQ_Results.guild.members = { 5, 'x', { items = 'x', name = {}, engines = 3 } }",
			[]string{"1 raider", "The uploaded results list no items."}},
	} {
		t.Run(s.name, func(t *testing.T) {
			c := start(t, guild, s.setup)
			c.slash("loot")
			c.shows(s.want...)
			c.shows("RaidIQ never hands out loot.")
			c.layout(s.name)
		})
	}

	c := start(t, guild, `
		local g = RaidIQ_Results.guild
		g.fetchedAt = {}
		local bad = { pct = 7, name = {}, slot = 4, verdict = {}, verdictText = 9, direction = {}, owned = "yes", setChange = {}, setBreak = "x", replaces = {} }
		bad.itemId = 103
		local worse = { itemId = 777, pct = { wowsims = "1", [3] = 4, mythicsim = 0/0 }, setBreak = { costPct = "a", itemAlonePct = {}, engine = {} },
			direction = "upgrade", verdict = "confirmed_upgrade" }
		table.insert(g.members, { name = 5, realm = {}, class = {}, spec = 3, computedAt = 12, status = {}, preset = {},
			engines = { 1, "x", { id = {} }, { id = "odd", name = {} } }, items = { bad, worse, 3, "x", { itemId = "103" }, {} } })
		table.insert(g.members, { name = "|TInterface\\Icons\\x:99|t", computedAt = "2027-01-01T00:00:00Z",
			items = { { itemId = 777, setChange = "Set 6 to 5, loses |cffff0000x", pct = { odd = 1 } } } })
		table.insert(g.members, false)`)
	c.slash("loot")
	c.shows("Last updated: at an unknown time, 6 raiders", "Item 777")
	c.click("Test Helm")
	c.wantRaider("Unknown raider", "Unknown raider | unknown | - | - | - | - | not simulated | unknown | unknown | ")
	c.click("Unknown raider")
	c.layout("damaged helm")
	c.click("Item 777")
	c.wantRaider("Unknown raider", "Unknown raider | unknown | - | - | - | - | Confirmed upgrade | unknown | unknown | ")
	c.click("Unknown raider")
	c.shows("No figures")
	c.wantRows("Item 777, Test Band, Test Blade, Test Helm, Test Wand, |TInterface") // shown as text, not as a picture
	c.click("|TInterface")
	c.shows("odd +1.00%")
	c.layout("damaged item")
}

func TestAddedItems(t *testing.T) {
	c := start(t, synthetic, wearing)
	said := func(want string) {
		t.Helper()
		if got := c.eval(`table.concat(STUB.printed, "\n")`); !strings.Contains(got, want) {
			t.Errorf("chat lacks %q:\n%s", want, got)
		}
	}
	c.slash("added")
	said("You have added no items")
	c.run(`STUB.items[777] = "Shiny Test Sword"`)
	c.run(`SlashCmdList["RAIDIQ"]("add |cffa335ee|Hitem:777::::::::60:::::|h[Shiny Test Sword]|h|r")`)
	said("Added")
	c.slash("add 103") // Test Helm, which the synthetic results hold
	c.slash("add 777")
	said("already on your list")
	c.slash("add no such thing")
	said("was not recognised")
	c.run(`local w = RaidIQDB.characters[UnitGUID("player")].watch; assert(#w == 2 and w[1] == 777 and w[2] == 103, #w)`)
	c.slash("added")
	said("no result yet")
	said("Confirmed upgrade")
	c.slash("remove 777")
	said("Removed")
	c.run(`local w = RaidIQDB.characters[UnitGUID("player")].watch; assert(#w == 1 and w[1] == 103)`)
	// An item that was not added by hand is taken off the results instead; adding it brings it back.
	c.slash("remove 5")
	said("off your results")
	c.check(c.eval(`NS.WatchKey()`), "103|hide:5")
	c.slash("remove 5")
	said("already taken off")
	c.slash("add 5")
	c.check(c.eval(`NS.WatchKey() .. " " .. #RaidIQDB.characters[UnitGUID("player")].hidden`), "5,103 0")
	c.slash("remove 5")
	c.slash("remove nonsense words")
	said("was not recognised")
	// A random-affix item, with the link as this game writes it: the affix is a bonus id (12761), the suffix
	// field is empty. The list keeps the affix and the link. Another affix replaces it.
	c.run(`STUB.items[888] = "Test Bindings"`)
	c.run(`SlashCmdList["RAIDIQ"]("add |cff1eff00|Hitem:888::::::::60:1486::1:1:12761:1:28:7566:::::|h[Test Bindings of Shadow Wrath]|h|r")`)
	rec := `RaidIQDB.characters[UnitGUID("player")]`
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. NS.WatchKey() .. " " .. tostring(`+rec+`.watchLink[888])`),
		"12761 103,888:12761 item:888::::::::60:1486::1:1:12761:1:28:7566:::::")
	c.run(`SlashCmdList["RAIDIQ"]("add |cff1eff00|Hitem:888::::::::60:1486::1:1:12718:1:28:7566:::::|h[Test Bindings of the Eagle]|h|r")`)
	said("Changed to")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. #`+rec+`.watch`), "12718 2")
	// The older link form, with the suffix field filled, still works.
	c.run(`STUB.items[889] = "Old Bindings"`)
	c.run(`SlashCmdList["RAIDIQ"]("add |cff1eff00|Hitem:889:0:0:0:0:0:12761:0:60|h[Old Bindings of Shadow Wrath]|h|r")`)
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[889])`), "12761")
	c.slash("remove 889")
	c.slash("remove 888")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. tostring(`+rec+`.watchLink[888]) .. " " .. NS.WatchKey()`), "nil nil 103")
	// An item database's web address names the item and, as its bonus, the affix.
	c.slash("add https://www.wowhead.com/forever/item=888/test-bindings?bonus=12761")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. NS.WatchKey() .. " " .. tostring(`+rec+`.watchLink[888])`),
		"12761 103,888:12761 item:888::::::::60:::1:1:12761")
	c.slash("remove 888")
	c.slash("add https://www.wowhead.com/forever/item=889/old-bindings")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[889]) .. " " .. NS.WatchKey()`), "nil 103,889")
	c.slash("remove 889")
	// The same from the box on the Upgrades page: paste, press Add item, and the box empties.
	c.slash("upgrades")
	c.run(`STUB.type("add an item", " https://www.wowhead.com/forever/item=888/test-bindings?bonus=12718 ")`)
	c.click("Add item")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. NS.WatchKey() .. " [" .. STUB.box("add an item"):GetText() .. "]"`), "12718 103,888:12718 []")
	c.run(`STUB.type("add an item", "")`)
	c.click("Add item")
	c.check(c.eval(`NS.WatchKey()`), "103,888:12718")

	// The button beside the box counts the added items and opens the list, one line per item.
	c.shows("Items you added (2)")
	c.layout("add row")
	c.run(`STUB.items["item:888::::::::60:::1:1:12718"] = "Test Bindings of the Eagle"`)
	c.click("Items you added")
	c.shows("Close")
	c.check(c.eval(`(STUB.line("Test Bindings"))`), "[Test Bindings of the Eagle] | no result yet: /reload, then wait for the companion")
	c.check(c.eval(`(STUB.line("Confirmed upgrade"))`), "item 103 | WoWSims ", "Confirmed upgrade")
	// The client loads the other item's name while the list is open.
	c.run(`STUB.items[103] = "Test Helm"; STUB.fire("GET_ITEM_INFO_RECEIVED", 103, true)`)
	c.check(c.eval(`(STUB.line("Confirmed upgrade"))`), "[Test Helm] | ")
	// Remove takes off the item on its own line, with its affix and link, and updates the list and the count.
	c.run(`select(2, STUB.line("Test Bindings")):Click()`)
	said("Removed |cffa335ee|Hitem:888")
	c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. tostring(`+rec+`.watchLink[888]) .. " " .. NS.WatchKey() .. "."`), "nil nil 103.")
	c.shows("Items you added (1)", "[Test Helm]", "!Test Bindings")
	c.run(`select(2, STUB.line("[Test Helm]")):Click()`)
	c.check(c.eval(`"[" .. NS.WatchKey() .. "] " .. #`+rec+`.watch`), "[] 0")
	c.shows("Items you added (0)", "You have added no items.", "To add one, close this list")
	c.click("Close")
	c.shows("!You have added no items.", "Items you added (0)", "Close X")

	// The chat command updates an open list too, and the reason an item has no figure is on its line.
	c.run(`ENTRY.customNotSimulated = { { itemId = 889, name = "Old Bindings", reason = "not in the game data" } }`)
	c.click("Items you added")
	c.slash("add 889")
	c.check(c.eval(`(STUB.line("Old Bindings"))`), "not simulated: not in the game data")
	c.shows("Items you added (1)")

	// A full list scrolls to its last item; removing that one keeps the end in view.
	c.run(`for id = 1001, 1199 do NS.WatchAdd(tostring(id)) end`)
	c.shows("Items you added (200)", "item 1001", "!item 1199")
	c.run(`NS.WatchAdd("1200")`)
	said("Your list is full (200 items)")
	c.run(`for i = 1, 70 do STUB.wheel("Remove", -1) end`)
	c.shows("item 1199", "item 1186", "!item 1185")
	c.run(`select(2, STUB.line("item 1199")):Click()`)
	c.shows("Items you added (199)", "item 1198", "item 1185", "!item 1199")
	c.layout("list of added items")
	// Its parts stay inside the panel, clear of each other.
	c.run(`local _, button = STUB.line("item 1198")
		local row = button.__parent
		local px, py, pw, ph = STUB.rect(row.__parent)
		local x, y, w, h = STUB.rect(row)
		local wx, wy, ww, wh = STUB.rect(RaidIQFrame)
		local sx, _, sw = STUB.rect(row.state)
		local nx, _, nw = STUB.rect(row.name)
		assert(x >= px and y >= py and x + w <= px + pw and y + h <= py + ph - 30, "row outside the panel")
		assert(nx + nw <= sx and sx + sw <= (STUB.rect(button)), "parts of the line overlap")
		assert(px >= wx and py + ph <= wy + wh, "panel outside the window")`)

	c.click("Close")
	c.run(`for id = 1001, 1198 do NS.WatchRemove(tostring(id)) end`)
	c.shows("Items you added (1)") // 889

	// The optional affix box. The entries are the item box, the affix box, and then the affix, link and both
	// boxes after Add item.
	for _, s := range []struct{ item, affix, want string }{
		{"888", " 12761 ", "12761 item:888::::::::60:::1:1:12761 [] []"},
		{"888", "", "nil nil [] []"},
		{"https://www.wowhead.com/forever/item=888/test-bindings", "12718", "12718 item:888::::::::60:::1:1:12718 [] []"},
		{"https://www.wowhead.com/forever/item=888/test-bindings?bonus=12761", "12718", "12761 item:888::::::::60:::1:1:12761 [] []"},
	} {
		c.run(`STUB.type("add an item", "` + s.item + `"); STUB.type("affix", "` + s.affix + `")`)
		c.click("Add item")
		c.check(c.eval(`NS.Watchlist()[2]`), "888")
		c.check(c.eval(`tostring(`+rec+`.watchSuffix[888]) .. " " .. tostring(`+rec+`.watchLink[888])
			.. " [" .. STUB.box("add an item"):GetText() .. "] [" .. STUB.box("affix"):GetText() .. "]"`), s.want)
		c.slash("remove 888")
	}
	// By name, with Enter in the affix box.
	c.run(`STUB.type("add an item", "no such name"); STUB.type("affix", "12761")
		local box = STUB.box("affix"); box.__scripts.OnEnterPressed(box)`)
	c.check(c.eval(`#NS.Watchlist() .. " [" .. STUB.box("add an item"):GetText() .. "]"`), "1 [no such name]")
	c.run(`STUB.type("add an item", "Test Bindings")
		local box = STUB.box("affix"); box.__scripts.OnEnterPressed(box)`)
	c.check(c.eval(`NS.WatchKey()`), "888:12761,889")
	c.slash("remove 888")
	// An affix that is not a number adds nothing and keeps both texts.
	for _, affix := range []string{"of the Eagle", "0", "-5"} {
		c.run(`STUB.printed[#STUB.printed + 1] = "mark"; STUB.type("add an item", "888"); STUB.type("affix", "` + affix + `")`)
		c.click("Add item")
		c.check(c.eval(`STUB.printed[#STUB.printed]`), "the affix must be a number")
		c.check(c.eval(`#NS.Watchlist() .. " " .. STUB.box("add an item"):GetText() .. " " .. STUB.box("affix"):GetText()`), "1 888 "+affix)
	}
	// A shift-clicked item lands in the box only while the player is typing in it.
	c.run(`STUB.type("add an item", ""); STUB.type("affix", "")
		LINK = "|cff1eff00|Hitem:888::::::::60:1486::1:1:12761:1:28:7566:::::|h[Test Bindings of Shadow Wrath]|h|r"
		ChatEdit_InsertLink(LINK)`)
	c.check(c.eval(`"[" .. STUB.box("add an item"):GetText() .. "]"`), "[]")
	c.run(`STUB.box("add an item"):SetFocus(); ChatEdit_InsertLink(LINK)`)
	c.shows("[Test Bindings of Shadow Wrath]")
	c.layout("link in the box")
	c.click("Add item")
	c.check(c.eval(`NS.WatchKey()`), "888:12761,889")
	c.slash("remove 888")
	c.click("Items you added")

	// Hiding the page or the window (Escape) closes the list.
	c.slash("owned")
	c.shows("!Items you added")
	c.slash("upgrades")
	c.shows("Items you added (1)", "!Old Bindings")
	c.click("Items you added")
	c.shows("Old Bindings")
	c.run(`RaidIQFrame:Hide()`)
	c.slash("")
	c.shows("> Upgrades", "!Old Bindings")
}

// The A+ and A- buttons beside Close change the size of the whole window, text included.
func TestTextSizeButtons(t *testing.T) {
	c := start(t, synthetic, "")
	c.slash("")
	c.run(`STUB.click("A+"); STUB.click("A+")`)
	c.check(c.eval(`RaidIQFrame:GetScale()`), "1.1")
	c.run(`STUB.click("A-")`)
	c.check(c.eval(`tostring(RaidIQFrame:GetScale()) .. " " .. tostring(RaidIQDB.settings.windowScale)`), "1.05 1.05")
}

// Officers see whether each raider's results were made with the same engines as their own. The RaidIQ version
// is shown but not compared: the engine code is what changes the figures.
func TestLootCouncilShowsVersions(t *testing.T) {
	c := start(t, guild, `RaidIQ_Results.companionVersion = "0.4.0"
		RaidIQ_Results.engineVersions = { wowsims = "aaaa1111bbbb", mythicsim = "cccc2222dddd" }
		for _, m in ipairs(RaidIQ_Results.guild.members) do
			if m.name == "Waza" then m.engines = { { id = "wowsims", name = "WoWSims", version = "aaaa1111bbbb", companion = "0.1.0" },
				{ id = "mythicsim", name = "MythicSim", version = "forever-rust-prototype-0.1.0 source-ffff git-cccc2222dddd", companion = "0.1.0" } } end
			if m.name == "Brakk" then m.engines = { { id = "wowsims", name = "WoWSims", version = "bbbb2222cccc", companion = "0.4.0" } } end
		end`)
	c.slash("loot")
	c.click("Test Helm")
	c.shows("Engines")
	// Same engines, older RaidIQ: not flagged. Same RaidIQ, other engine: flagged.
	c.check(c.raider("Waza-Wuwu"), "same as yours", "!differs")
	c.check(c.raider("Brakk-Otherrealm"), "differs")
	c.check(c.raider("Tovin-Wuwu"), "unknown")
	c.click("Brakk-Otherrealm")
	c.shows("Made with: RaidIQ 0.4.0, WoWSims bbbb2222cccc", "DIFFERS from your engines (MythicSim cccc2222, WoWSims aaaa1111)")
	c.click("Waza-Wuwu")
	c.shows("Made with: MythicSim forever-rust-prototype-0.1.0 source-ffff git-cccc2222dddd, RaidIQ 0.1.0, WoWSims aaaa1111bbbb", "!DIFFERS")
	c.layout("versions")
}

// The playstyle picker: the list is the one for the character's spec, the choice is saved per character and
// travels in the next snapshot; back on standard, the snapshot carries nothing.
func TestPlaystylePicker(t *testing.T) {
	c := start(t, synthetic, wearing)
	// The test client has no talent trees; the spec is what the real client would have detected.
	c.run(`NS.DetectSpec = function() return "retribution" end`)
	c.slash("sync")
	stored := func() string {
		return c.eval(`(function() for _, r in pairs(RaidIQDB.characters) do return r.json end end)()`)
	}
	if strings.Contains(stored(), `"preferences"`) {
		t.Fatalf("nothing chosen, yet the snapshot carries preferences")
	}
	c.slash("settings")
	c.shows("Simulation", "Playstyle: Seal twisting (Unsealed Wrath) (standard)")
	c.choose("Playstyle", "Holy Shock (Shockadin)")
	c.shows("Playstyle: Holy Shock (Shockadin)")
	c.slash("sync")
	c.check(stored(), `"preferences":{"playstyle":"holy_shock"}`)
	c.slash("settings")
	c.choose("Playstyle", "Unsealed Wrath with Seal of Righteousness (WoWSims only)")
	c.slash("sync")
	c.check(stored(), `"playstyle":"sor_sof"`)
	c.slash("settings")
	c.choose("Playstyle", "Seal twisting (Unsealed Wrath) (standard)")
	c.slash("sync")
	if strings.Contains(stored(), `"preferences"`) {
		t.Errorf("back on standard, the snapshot still carries preferences")
	}
	// A paladin has no pet controls.
	c.slash("settings")
	if text := c.eval(`STUB.text()`); strings.Contains(text, "Pet:") || strings.Contains(text, "Demon:") {
		t.Errorf("a paladin is offered a pet")
	}
	// The lists themselves: every spec has exactly one standard playstyle, and both pet classes have pets.
	c.check(c.eval(`(function()
		local n = 0
		for key, list in pairs(NS.PLAYSTYLES) do
			local standard = 0
			for _, e in ipairs(list) do if e.default then standard = standard + 1 end end
			assert(standard == 1, key)
			n = n + 1
		end
		return n .. " specs, " .. #NS.PETS.HUNTER .. " hunter pets, " .. #NS.PETS.WARLOCK .. " demons"
	end)()`), "20 specs, 19 hunter pets, 4 demons")
}

// The roster the game showed, filtered by rank, beside who has uploaded results and with which versions.
func TestRosterCheck(t *testing.T) {
	c := start(t, guild, `RaidIQ_Results.engineVersions = { wowsims = "aaaa1111bbbb" }
		for _, m in ipairs(RaidIQ_Results.guild.members) do
			if m.name == "Waza" then m.engines = { { id = "wowsims", name = "WoWSims", version = "aaaa1111bbbb", companion = "0.4.0" } } end
			if m.name == "Mirelle" then m.engines = { { id = "wowsims", name = "WoWSims", version = "bbbb2222cccc", companion = "0.3.0" } } end
		end
		RaidIQDB = { rosters = { ["Vetus-Wuwu"] = { guild = "Vetus", realm = "Wuwu", scannedAt = "2026-12-28T11:00:00Z", members = {
			{ name = "Waza-Wuwu", rankName = "Officer", rankIndex = 1, level = 60, class = "PALADIN" },
			{ name = "Mirelle-Wuwu", rankName = "Raider", rankIndex = 3, level = 60, class = "ROGUE" },
			{ name = "Zed-Wuwu", rankName = "Raider", rankIndex = 3, level = 60, class = "PRIEST" },
			{ name = "Abel", rankName = "Raider", rankIndex = 3, level = 60, class = "WARLOCK" },
			{ name = "Tovin Wuwu", rankName = "Alt", rankIndex = 5, level = 60, class = "MAGE" }, -- as this game writes it
			5, "x", { rankName = "Raider" },
		} } } }`)
	c.slash("roster")
	c.shows("> Roster check", "Vetus", "5 members", "Ranks to check:", "[  ] Officer (1)", "[  ] Raider (3)", "[  ] Alt (1)",
		"Tick one or more ranks above", "Healers and tanks are not simulated")
	if got := c.rows(); got != "" {
		t.Errorf("rows before any rank is ticked: %q", got)
	}
	c.layout("no rank ticked")

	c.click("[  ] Raider (3)")
	c.shows("[x] Raider (3)", "Submitted: 1 of 3", "2 not submitted")
	// Not submitted first, then by name.
	if got := c.rows(); got != "Abel, Zed, Mirelle" {
		t.Errorf("rows are %q", got)
	}
	c.click("[  ] Officer (1)")
	c.shows("Submitted: 2 of 4")
	if got := c.rows(); got != "Abel, Zed, Waza, Mirelle" {
		t.Errorf("rows are %q", got)
	}
	c.shows("NO", "same as yours", "differs: bbbb2222", "0.3.0", "Retribution", "Combat")
	// When each member's results were last simulated, in GMT+8.
	c.shows("Last updated (GMT+8)")
	c.check(c.eval(`NS.UI.StampGmt8("2026-12-28T19:45:05Z") .. " / " .. NS.UI.StampGmt8("2026-02-28T16:00:00Z") .. " / " .. NS.UI.StampGmt8("2024-02-28T16:05:00Z") .. " / " .. tostring(NS.UI.StampGmt8("x"))`),
		"29 Dec 03:45 / 1 Mar 00:00 / 29 Feb 00:05 / nil")
	c.layout("two ranks ticked")

	c.click("[  ] Show only who has not submitted")
	if got := c.rows(); got != "Abel, Zed" {
		t.Errorf("only missing: %q", got)
	}
	// The choice is kept for the next session.
	c.check(c.eval(`tostring(RaidIQDB.settings.rosterRanks.Raider) .. tostring(RaidIQDB.settings.rosterRanks.Officer) .. tostring(RaidIQDB.settings.rosterOnlyMissing)`), "truetruetrue")
	c.click("Untick all")
	c.shows("Tick one or more ranks above")
	c.click("Tick all")
	c.shows("Submitted: 3 of 5")
}

// Without a roster the page says how to get one.
func TestRosterCheckWithoutRoster(t *testing.T) {
	c := start(t, guild, "")
	c.slash("roster")
	c.shows("No guild roster yet", "press J")
	c.layout("no roster")
}
