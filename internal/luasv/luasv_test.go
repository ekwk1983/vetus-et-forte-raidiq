package luasv

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

const sample = "\nRaidIQDB = {\n[\"characters\"] = {\n[\"Player-1-0A\"] = {\n[\"json\"] = \"{\\\"a\\\":\\\"x\\\\ny\\\",\\\"n\\\":1}\",\n[\"pending\"] = true,\n[\"n\"] = -1.5e2,\n},\n},\n[\"history\"] = {\n\"one\", -- [1]\n\"two\", -- [2]\n},\nident = 0x10,\n}\nOther = nil\n"

func TestParseSavedVariables(t *testing.T) {
	g, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if got := Str(g, "RaidIQDB", "characters", "Player-1-0A", "json"); got != `{"a":"x\ny","n":1}` {
		t.Fatalf("json string: %q", got)
	}
	if Get(g, "RaidIQDB", "characters", "Player-1-0A", "n") != -150.0 || Get(g, "RaidIQDB", "ident") != 16.0 {
		t.Fatal("numbers")
	}
	if Str(g, "RaidIQDB", "history", "2") != "two" {
		t.Fatal("positional entries")
	}
}

func TestRejectsCode(t *testing.T) {
	for _, src := range []string{`X = os.execute("calc")`, `X = { f = function() end }`, `X = 1 + 1`, `print("hi")`, `X = {`} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
	if _, err := Parse([]byte("X = " + strings.Repeat("{", 60) + strings.Repeat("}", 60))); err == nil {
		t.Error("accepted very deep nesting")
	}
}

// What Write produces must load in a real Lua 5.1 and read back the same.
func TestWriteLoadsInLua(t *testing.T) {
	in := map[string]any{
		"schema": 1,
		"name":   "Wyr'raendor, the \"Rot\\cleaver\"\nline2 Köln",
		"pct":    map[string]any{"wowsims": 3.79, "mythicsim": -0.5},
		"list":   []any{"a", int32(2), true, map[string]any{"k": "v"}},
		"none":   nil,
		"empty":  []string{},
	}
	out, err := Write("T", in)
	if err != nil {
		t.Fatal(err)
	}
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	if err := L.DoString(string(out)); err != nil {
		t.Fatalf("lua rejected it: %v\n%s", err, out)
	}
	tbl := L.GetGlobal("T").(*lua.LTable)
	if tbl.RawGetString("name").String() != in["name"] {
		t.Fatalf("name round trip: %q", tbl.RawGetString("name").String())
	}
	if float64(tbl.RawGetString("pct").(*lua.LTable).RawGetString("wowsims").(lua.LNumber)) != 3.79 {
		t.Fatal("number round trip")
	}
	if tbl.RawGetString("list").(*lua.LTable).Len() != 4 {
		t.Fatal("list length")
	}
	back, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if Str(back, "T", "name") != in["name"] || Str(back, "T", "list", "4", "k") != "v" {
		t.Fatal("own parser round trip")
	}
}
