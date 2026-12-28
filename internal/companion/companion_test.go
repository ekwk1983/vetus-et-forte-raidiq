//go:build with_db

package companion

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	lua "github.com/yuin/gopher-lua"

	"raidiq/internal/luasv"
)

// End to end without a game: a saved-variables file as the addon writes it
// goes in, a Results.lua that real Lua can load comes out.
func TestSavedSnapshotToResultsFile(t *testing.T) {
	root := "../.."
	wow := filepath.Join(t.TempDir(), "_forever_")
	sv := filepath.Join(wow, "WTF", "Account", "TESTACCOUNT", "SavedVariables")
	for _, d := range []string{sv, filepath.Join(wow, "Interface", "AddOns")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := DefaultConfig()
	cfg.WowDir, cfg.Zones, cfg.ThreadsIdle = wow, nil, 4
	var lines []string
	s := &Service{Root: root, DataDir: t.TempDir(), Cfg: cfg, Status: func(m string) { lines = append(lines, m) }}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.pre.Iterations.Screen, s.pre.Iterations.Refine = 2000, 4000
	if err := s.InstallAddon(); err != nil || !s.AddonInstalled() {
		t.Fatalf("install: %v", err)
	}

	// Waza with three items in the bags: two upgrades and a downgrade.
	raw, err := os.ReadFile(filepath.Join(root, "testdata", "waza", "waza.raidiq.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snap map[string]any
	_ = json.Unmarshal(raw, &snap)
	var bags []any
	ids := map[string]int32{}
	for _, name := range []string{"Wyr'raendor, the Rotcleaver", "Undertow Legplates", "Worldbreaker Belt"} {
		it, err := s.db.ItemByName(name)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = it.Id
		bags = append(bags, map[string]any{"itemId": it.Id, "name": name})
	}
	snap["inventory"] = map[string]any{"bags": bags, "bankScannedAt": nil}
	js, _ := json.Marshal(snap)
	const key = "Player-9999-0TEST001"
	file, _ := luasv.Write("RaidIQDB", map[string]any{"version": 1, "characters": map[string]any{
		key: map[string]any{"json": string(js), "gearHash": "abcd1234", "snapshotAt": "2026-12-28T10:00:00Z"}}})
	if err := os.WriteFile(filepath.Join(sv, "RaidIQ.lua"), file, 0o644); err != nil {
		t.Fatal(err)
	}

	old := time.Now().Add(-time.Minute)
	_ = os.Chtimes(filepath.Join(sv, "RaidIQ.lua"), old, old)
	n, err := s.Tick(context.Background(), true)
	if err != nil || n != 1 {
		t.Fatalf("tick: %d simulated, err %v, status %v", n, err, lines)
	}

	out, err := os.ReadFile(filepath.Join(wow, "Interface", "AddOns", "RaidIQ_Results", "Results.lua"))
	if err != nil {
		t.Fatal(err)
	}
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	if err := L.DoString(string(out)); err != nil {
		t.Fatalf("Results.lua is not valid Lua: %v", err)
	}
	g, err := luasv.Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	e := luasv.Get(g, "RaidIQ_Results", "characters", key)
	if luasv.Str(e, "status") != "complete" || luasv.Str(e, "gearHash") != "abcd1234" || luasv.Str(e, "name") != "Waza" {
		t.Fatalf("entry header: %v / %v", luasv.Str(e, "status"), luasv.Str(e, "statusText"))
	}
	items, _ := luasv.Get(e, "items").(luasv.Table)
	if len(items) != 3 {
		t.Fatalf("want 3 items, got %d", len(items))
	}
	first := items["1"]
	if luasv.Get(first, "itemId") != float64(ids["Wyr'raendor, the Rotcleaver"]) || luasv.Str(first, "direction") != "upgrade" || luasv.Get(first, "owned") != true {
		t.Fatalf("best item: %v", first)
	}
	cross := s.crossCheck()
	for _, it := range items {
		pct, _ := luasv.Get(it, "pct").(luasv.Table)
		name, dir := luasv.Str(it, "name"), luasv.Str(it, "direction")
		if _, ok := pct["wowsims"]; !ok {
			t.Errorf("%s: no WoWSims figure", name)
		}
		_, hasM := pct["mythicsim"]
		if cross && hasM != (dir != "downgrade") {
			t.Errorf("%s (%s): MythicSim figure present=%v", name, dir, hasM)
		}
		if name == "Undertow Legplates" && luasv.Str(it, "setChange") == "" {
			t.Errorf("Undertow must report the Soulforge change")
		}
	}
	if cross && luasv.Str(first, "verdict") != "confirmed_upgrade" {
		t.Errorf("verdict with both engines: %s", luasv.Str(first, "verdict"))
	}

	// Nothing changed: nothing is simulated again.
	if n, err := s.Tick(context.Background(), true); err != nil || n != 0 {
		t.Fatalf("second tick: %d, %v", n, err)
	}
}

func TestUnsupportedSpecSaysSo(t *testing.T) {
	root := "../.."
	wow := filepath.Join(t.TempDir(), "_forever_")
	_ = os.MkdirAll(filepath.Join(wow, "Interface", "AddOns"), 0o755)
	cfg := DefaultConfig()
	cfg.WowDir, cfg.Zones = wow, nil
	s := &Service{Root: root, DataDir: t.TempDir(), Cfg: cfg}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	if err := s.InstallAddon(); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "testdata", "waza", "waza.raidiq.json"))
	var snap map[string]any
	_ = json.Unmarshal(raw, &snap)
	for _, p := range snap["profiles"].([]any) {
		p.(map[string]any)["spec"] = "Holy"
	}
	js, _ := json.Marshal(snap)
	ran, err := s.handleCharacter(context.Background(), "Player-1-1", string(js), "h")
	if err != nil || ran {
		t.Fatalf("ran=%v err=%v", ran, err)
	}
	e := s.state["Player-1-1"].Entry
	if e["status"] != "unsupported" || len(e["items"].([]any)) != 0 {
		t.Fatalf("entry: %v", e)
	}
}
