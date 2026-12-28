// raidiq is the phase 1 command-line tool: validate a snapshot, convert it for
// the public simulators, simulate it, and rank candidate items.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"raidiq/internal/adapters"
	"raidiq/internal/engine"
	"raidiq/internal/engine/mythicsim"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/preset"
	"raidiq/internal/recommend"
	"raidiq/internal/sets"
	"raidiq/internal/snapshot"
)

const usage = `raidiq <command> [flags]

  validate  -in snapshot.json
  export    -in snapshot.json -format raidiq|wowsims|mythicsim|wowsims-request [-preset p.json]
  sim       -in snapshot.json -preset p.json [-iterations N]
  upgrades  -in snapshot.json -preset p.json [-items "name or id; ..."] [-zones "Zone A; Zone B"]
            [-min-ilvl N] [-out report.json] [-md report.md]

Common flags: -templates presets/wowsims  -mythicsim <path to forever-engine>
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	in := fs.String("in", "", "canonical RaidIQ snapshot JSON")
	format := fs.String("format", "raidiq", "export format")
	presetPath := fs.String("preset", "presets/encounters/raid-st-4min-external-judgements.json", "simulation preset")
	templates := fs.String("templates", "presets/wowsims", "WoWSims spec templates")
	mythic := fs.String("mythicsim", "engines/mythicsim-engine/target/release/forever-engine.exe", "MythicSim engine binary")
	iterations := fs.Int("iterations", 0, "iterations for sim (default: the preset's refine count)")
	items := fs.String("items", "", "candidate items: names or ids separated by ';'")
	zones := fs.String("zones", "", "add every usable drop from these zones, separated by ';'")
	minIlvl := fs.Int("min-ilvl", 0, "skip zone drops below this item level")
	published := fs.String("published", "", "published BiS lists JSON (default: presets/published-bis/<spec>_<class>.json)")
	out := fs.String("out", "", "write the JSON report here")
	md := fs.String("md", "", "write a Markdown report here")
	_ = fs.Parse(os.Args[2:])

	if err := run(os.Args[1], *in, *format, *presetPath, *templates, *mythic, *iterations, *items, *zones, *minIlvl, *published, *out, *md); err != nil {
		fmt.Fprintln(os.Stderr, "raidiq:", err)
		os.Exit(1)
	}
}

func run(cmd, in, format, presetPath, templates, mythic string, iterations int, items, zones string, minIlvl int, published, out, md string) error {
	if in == "" {
		return fmt.Errorf("-in is required\n%s", usage)
	}
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	snap, err := snapshot.Parse(data)
	if err != nil {
		return err
	}
	prof := snap.ActiveProfile()

	if cmd == "validate" {
		fmt.Printf("valid: %s-%s, level %d %s %s, %d items worn\n", snap.Character.Name, snap.Character.Realm,
			snap.Character.Level, prof.Spec, strings.ToLower(snap.Character.Class.File), len(prof.Equipment))
		return nil
	}
	if cmd == "export" {
		switch format {
		case "raidiq":
			b, _ := json.MarshalIndent(snap, "", "  ")
			fmt.Println(string(b))
			return nil
		case "wowsims":
			b, err := adapters.WoWSims(snap)
			if err != nil {
				return err
			}
			fmt.Println(string(b))
			return nil
		case "mythicsim":
			b, err := adapters.MythicSim(snap)
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "note: the MythicSim import format is not verified against the site yet")
			fmt.Println(string(b))
			return nil
		case "wowsims-request":
		default:
			return fmt.Errorf("unknown format %q", format)
		}
	}

	ws, err := wowsims.New(templates)
	if err != nil {
		return err
	}
	db := gamedata.Load()
	pre, err := preset.Load(presetPath)
	if err != nil {
		return err
	}

	// The client's own set report, when present, must match the game data.
	for _, cs := range prof.Sets {
		got := sets.Evaluate(db, prof.Loadout().ItemIDs())[cs.SetID]
		if int(got.Pieces) != cs.Equipped {
			fmt.Fprintf(os.Stderr, "warning: the client reports %d pieces of set %d (%s), the game data counts %d\n", cs.Equipped, cs.SetID, cs.Name, got.Pieces)
		}
	}

	switch cmd {
	case "export":
		b, err := ws.RequestJSON(engine.Request{Snapshot: snap, Loadout: prof.Loadout(), Preset: pre, Iterations: pre.Iterations.Refine})
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	case "sim":
		n := pre.Iterations.Refine
		if iterations > 0 {
			n = int32(iterations)
		}
		for _, e := range []engine.Engine{ws, mythicsim.New(mythic, "presets/mythicsim")} {
			r, err := e.Simulate(context.Background(), engine.Request{Snapshot: snap, Loadout: prof.Loadout(), Preset: pre, Iterations: n})
			if err != nil {
				fmt.Printf("%-10s not run: %v\n", e.ID(), err)
				continue
			}
			fmt.Printf("%-10s %.2f DPS  (± %.2f standard error, %d iterations, seed %d, engine %s)\n", e.ID(), r.DPS, r.StdErr, r.Iterations, r.Seed, r.EngineVersion)
			for _, w := range r.Warnings {
				fmt.Printf("           warning: %s\n", w)
			}
		}
		var st []sets.State
		for _, s := range sets.Evaluate(db, prof.Loadout().ItemIDs()) {
			st = append(st, s)
		}
		sort.Slice(st, func(i, j int) bool { return st[i].SetID < st[j].SetID })
		for _, s := range st {
			fmt.Printf("set        %s: %d pieces, active bonuses %v, next at %d\n", s.Name, s.Pieces, s.Active, s.Next)
		}
		return nil
	case "upgrades":
		var ids []int32
		for _, raw := range strings.Split(items, ";") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if n, err := strconv.Atoi(raw); err == nil {
				ids = append(ids, int32(n))
				continue
			}
			it, err := db.ItemByName(raw)
			if err != nil {
				return err
			}
			ids = append(ids, it.Id)
		}
		for _, z := range strings.Split(zones, ";") {
			z = strings.TrimSpace(z)
			if z == "" {
				continue
			}
			zid := db.ZoneID(z)
			if zid == 0 {
				return fmt.Errorf("no zone named %q in the game data", z)
			}
			n := 0
			db.Items(func(it *protoItem) {
				if int(db.Ilvl(it)) < minIlvl {
					return
				}
				for _, s := range db.Sources(it) {
					if s.ZoneID == zid {
						ids = append(ids, it.Id)
						n++
						return
					}
				}
			})
			fmt.Fprintf(os.Stderr, "%s: %d items with a source there\n", z, n)
		}
		if len(ids) == 0 {
			return fmt.Errorf("no candidates: give -items or -zones")
		}
		var pub *recommend.Published
		if published == "" {
			published = "presets/published-bis/" + wowsims.SpecKey(snap.Character.Class.File, prof.Spec) + ".json"
		}
		if b, err := os.ReadFile(published); err == nil {
			pub = &recommend.Published{}
			if err := json.Unmarshal(b, pub); err != nil {
				return fmt.Errorf("%s: %w", published, err)
			}
		}
		rep, err := recommend.Run(context.Background(), recommend.Input{
			Snapshot: snap, Preset: pre, DB: db, Candidates: ids, Published: pub,
			Engines: []engine.Engine{ws, mythicsim.New(mythic, "presets/mythicsim")},
			Progress: func(done, total int, name string) {
				fmt.Fprintf(os.Stderr, "\r[%d/%d] %-60s", done, total, name)
			},
		})
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return err
		}
		if out != "" {
			b, _ := json.MarshalIndent(rep, "", "  ")
			if err := os.WriteFile(out, b, 0o644); err != nil {
				return err
			}
		}
		text := recommend.Markdown(rep)
		if md != "" {
			if err := os.WriteFile(md, []byte(text), 0o644); err != nil {
				return err
			}
		}
		fmt.Print(text)
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
}
