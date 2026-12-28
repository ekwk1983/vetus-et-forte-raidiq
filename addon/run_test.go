package addon

import (
	"os"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// Loads the addon in a stand-in client (testdata/wowstub.lua), with a results
// file the companion really wrote, and opens every page. This catches Lua
// errors on those paths. It is not a test in the real game client.
func TestAddonRunsInStubClient(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	stub, err := os.ReadFile("testdata/wowstub.lua")
	if err != nil {
		t.Fatal(err)
	}
	if err := L.DoString(string(stub)); err != nil {
		t.Fatal(err)
	}
	results, err := os.ReadFile("testdata/Results.sample.lua")
	if err != nil {
		t.Skip("no testdata/Results.sample.lua")
	}
	if err := L.DoString(string(results)); err != nil {
		t.Fatalf("sample results: %v", err)
	}
	toc, _ := Files.ReadFile("RaidIQ/RaidIQ.toc")
	ns := L.NewTable()
	for _, line := range strings.Split(string(toc), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		src, _ := Files.ReadFile("RaidIQ/" + line)
		fn, err := L.LoadString(string(src))
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		L.Push(fn)
		L.Push(lua.LString("RaidIQ"))
		L.Push(ns)
		if err := L.PCall(2, 0, nil); err != nil {
			t.Fatalf("loading %s: %v", line, err)
		}
	}
	run := func(what, code string) {
		if err := L.DoString(code); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	run("ADDON_LOADED", `STUB.fire("ADDON_LOADED", "RaidIQ")`)
	run("PLAYER_LOGIN", `STUB.fire("PLAYER_LOGIN")`)
	run("PLAYER_ENTERING_WORLD", `STUB.fire("PLAYER_ENTERING_WORLD", true, false)`)
	for _, page := range []string{"", "upgrades", "bis", "loot", "settings", "export", "sync", "nonsense"} {
		run("/raidiq "+page, `SlashCmdList["RAIDIQ"]("`+page+`")`)
	}
	run("alltext", `ALLTEXT = STUB.alltext() .. "\n" .. table.concat(STUB.printed, "\n")`)
	text := L.GetGlobal("ALLTEXT").String()
	for _, want := range []string{"Wyr'raendor, the Rotcleaver", "WoWSims", "MythicSim", "Confirmed upgrade", "Soulforge Armor"} {
		if !strings.Contains(text, want) {
			t.Errorf("the pages never showed %q", want)
		}
	}
	if t.Failed() {
		t.Logf("text shown:\n%.3000s", text)
	}
}
