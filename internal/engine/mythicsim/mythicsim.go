// Package mythicsim runs the MythicSim Forever engine
// (github.com/sage3648/mythicsim-forever-engine, Rust, MIT) as a subprocess:
//
//	forever-engine sim --request <request.json> --gate --outfile <result.json>
//
// The request is the MythicSim application's RaidSimRequest, which is not the
// same schema as current WoWSims protos, so it is built as plain JSON from a
// request the engine repository itself ships. --gate makes the engine refuse
// what it cannot simulate faithfully: exit status 3 (refused), 4 (invalid
// input) and 5 (not prepared) become engine.UnsupportedError, never a number.
package mythicsim

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"raidiq/internal/engine"
	"raidiq/internal/playstyle"
	"raidiq/internal/snapshot"
)

type Engine struct {
	Binary      string
	TemplateDir string

	once    sync.Once
	version string

	dataOnce    sync.Once
	dataVersion string

	styleOnce  sync.Once
	playstyles *playstyle.Catalog
}

func New(binary, templateDir string) *Engine {
	return &Engine{Binary: binary, TemplateDir: templateDir}
}

func (e *Engine) ID() string { return "mythicsim" }

// Version is what the binary reports about itself.
func (e *Engine) Version() string {
	e.once.Do(func() {
		e.version = "unknown"
		out, err := hide(exec.Command(e.Binary, "version")).Output()
		if err == nil {
			e.version = strings.TrimSpace(string(out))
		}
		// The binary reports the same text for different revisions of its source, so the revision this build was
		// made from is added: results, and stored simulations, must name the engine code that produced them.
		if rev := os.Getenv("RAIDIQ_MYTHICSIM_REV"); rev != "" {
			e.version += " git-" + rev
		} else if Rev != "" {
			e.version += " git-" + Rev
		}
	})
	return e.version
}

// GameDataVersion asks the binary once and remembers the answer.
func (e *Engine) GameDataVersion() string {
	e.dataOnce.Do(func() {
		e.dataVersion = "unknown"
		out, err := hide(exec.Command(e.Binary, "capabilities")).Output()
		if err != nil {
			return
		}
		var c struct {
			ClientBuild string `json:"client_build"`
		}
		_ = json.Unmarshal(out, &c)
		e.dataVersion = "mythicsim-data client " + c.ClientBuild
	})
	return e.dataVersion
}

// DefaultRotation is the rotation used when the preset names none: the one
// MythicSim's catalog marks as the spec default.
const DefaultRotation = "default"

func specKey(classFile, spec string) string {
	return strings.ToLower(spec) + "_" + strings.ToLower(classFile)
}

// BuildRequest returns the request JSON for a loadout.
func (e *Engine) BuildRequest(req engine.Request) ([]byte, []string, error) {
	s := req.Snapshot
	prof := s.ActiveProfile()
	key := specKey(s.Character.Class.File, prof.Spec)
	e.styleOnce.Do(func() { e.playstyles = playstyle.LoadBeside(e.TemplateDir) })
	prefs := s.Prefs()
	style, styleWarning := e.playstyles.Resolve(key, prefs.Playstyle)
	if style.MythicSim == "" {
		return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("MythicSim publishes no matching setup for the playstyle %q", style.Label)}
	}
	data, err := os.ReadFile(filepath.Join(e.TemplateDir, style.MythicSim+".request.json"))
	if err != nil {
		return nil, nil, &engine.UnsupportedError{Reason: "no MythicSim request template for " + style.MythicSim}
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, nil, fmt.Errorf("mythicsim template %s: %w", key, err)
	}
	var warnings []string
	player, err := firstPlayer(root)
	if err != nil {
		return nil, nil, err
	}

	player["race"] = "Race" + strings.ReplaceAll(s.Character.Race.Name, " ", "")
	player["name"] = s.Character.Name
	player["talentsString"] = prof.Talents.String
	items := make([]any, len(snapshot.Slots))
	for i, slot := range snapshot.Slots {
		m := map[string]any{}
		if it, ok := req.Loadout[slot]; ok {
			m["id"] = it.ItemID
			if it.EnchantID != 0 {
				m["enchant"] = it.EnchantID
			}
			if it.SuffixID != 0 {
				m["randomSuffix"] = it.SuffixID
			}
		}
		items[i] = m
	}
	player["equipment"] = map[string]any{"items": items}
	player["enableItemSwap"] = false
	delete(player, "itemSwap")
	delete(player, "profession1")
	delete(player, "profession2")
	for i, p := range s.Professions {
		if i < 2 {
			player["profession"+strconv.Itoa(i+1)] = p.Name
		}
	}
	if len(s.Professions) == 0 {
		warnings = append(warnings, "the snapshot lists no professions; simulated with none")
	}

	if styleWarning != "" {
		warnings = append(warnings, styleWarning)
	}
	if prefs.Pet != "" {
		name := prefs.Pet
		if p, ok := e.playstyles.Pet(s.Character.Class.File, prefs.Pet); ok {
			if name = p.MythicSim; name == "" {
				return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("MythicSim cannot simulate the pet %q", p.Label)}
			}
		}
		w, err := ApplyPet(player, name, prefs.PetSacrificed)
		if err != nil {
			return nil, nil, &engine.UnsupportedError{Reason: err.Error()}
		}
		if w != "" {
			warnings = append(warnings, w)
		}
	}
	if w := templatePet(player, prefs.Pet != ""); w != "" {
		warnings = append(warnings, w)
	}

	rot := req.Preset.MythicSimRotation
	if style.MythicSimRotation != "" {
		rot = style.MythicSimRotation // the playstyle's rotation goes before the fight preset's
	}
	if rot == "" {
		rot = DefaultRotation
	}
	if rot != "template" {
		rdata, err := os.ReadFile(filepath.Join(e.TemplateDir, "rotations", key+"."+rot+".apl.json"))
		if err != nil {
			return nil, nil, &engine.UnsupportedError{Reason: fmt.Sprintf("no MythicSim rotation %q for %s", rot, key)}
		}
		var rotation map[string]any
		if err := json.Unmarshal(rdata, &rotation); err != nil {
			return nil, nil, fmt.Errorf("mythicsim rotation %s: %w", rot, err)
		}
		rotation["type"] = "TypeAPL"
		player["rotation"] = rotation
	}

	enc, _ := root["encounter"].(map[string]any)
	if enc == nil {
		return nil, nil, errors.New("mythicsim template has no encounter")
	}
	enc["duration"] = req.Preset.Encounter.DurationSec
	enc["durationVariation"] = req.Preset.Encounter.DurationVariationSec

	// Boss debuffs are booleans in this schema. A preset value of true or a
	// tristate name turns the debuff on; false turns it off.
	if raid, _ := root["raid"].(map[string]any); raid != nil {
		debuffs, _ := raid["debuffs"].(map[string]any)
		if debuffs == nil {
			debuffs = map[string]any{}
			raid["debuffs"] = debuffs
		}
		for k, v := range req.Preset.Debuffs {
			on := true
			if b, ok := v.(bool); ok {
				on = b
			} else if str, ok := v.(string); ok && str == "TristateEffectMissing" {
				on = false
			}
			if on {
				debuffs[k] = true
			} else {
				delete(debuffs, k)
			}
		}
	}

	root["simOptions"] = map[string]any{"iterations": req.Iterations, "randomSeed": strconv.FormatInt(req.Preset.Seed, 10)}
	out, err := json.Marshal(root)
	return out, warnings, err
}

// HunterPets and WarlockDemons are the values the engine takes and simulates in
// player.hunter.options.classOptions.petType and
// player.warlock.options.classOptions.summon. The first of each is "none".
var (
	HunterPets = []string{"PetNone", "Cat", "WindSerpent", "Wolf", "Bat", "Bear", "Owl", "Boar", "CarrionBird", "Crab",
		"Crocolisk", "Gorilla", "Hyena", "Raptor", "Scorpid", "Spider", "Tallstrider", "Turtle"}
	WarlockDemons = []string{"NoSummon", "Imp", "Voidwalker", "Succubus", "Felhunter"}
)

// petOptions returns the class options that hold the player's pet, the field
// that names it and the names it can have; nil for a class without a pet.
func petOptions(player map[string]any) (options map[string]any, field string, names []string) {
	for _, c := range []struct {
		class, field string
		names        []string
	}{{"hunter", "petType", HunterPets}, {"warlock", "summon", WarlockDemons}} {
		class, _ := player[c.class].(map[string]any)
		o, _ := class["options"].(map[string]any)
		if co, _ := o["classOptions"].(map[string]any); co != nil {
			return co, c.field, c.names
		}
	}
	return nil, "", nil
}

// ApplyPet puts the player's own pet in the request's player object: a hunter's
// pet family or a warlock's demon, by the engine's name (case is ignored).
// "none" is no pet; "" leaves the template's. sacrificed is a warlock's demon
// sacrificed before the pull: it is then not out, and gives its bonus only with
// the Demonic Sacrifice talent. The warning says what the result leaves out.
func ApplyPet(player map[string]any, pet string, sacrificed bool) (warning string, err error) {
	if pet == "" {
		return "", nil
	}
	options, field, names := petOptions(player)
	if options == nil {
		return "", fmt.Errorf("pet %q: the MythicSim template's class has no pet", pet)
	}
	name := ""
	if strings.EqualFold(pet, "none") {
		name = names[0]
	}
	for _, n := range names {
		if strings.EqualFold(pet, n) {
			name = n
		}
	}
	if name == "" {
		return "", fmt.Errorf("MythicSim does not know the pet %q", pet)
	}
	options[field] = name
	if field != "summon" {
		if sacrificed {
			return "only a warlock's demon can be sacrificed; simulated with the pet out", nil
		}
		return "", nil
	}
	none := name == names[0]
	options["sacrificeSummon"] = sacrificed && !none
	switch pact, _ := options["pactSacrifice"].(string); {
	case sacrificed && none:
		return "no demon was chosen, so none is sacrificed", nil
	case sacrificed:
		return "a sacrificed demon gives its bonus only with the Demonic Sacrifice talent", nil
	case pact == name && !none:
		return fmt.Sprintf("the template sacrifices the same demon (%s) for Demonic Pact, which summoning it cancels: simulated without that bonus", name), nil
	}
	return "", nil
}

// templatePet warns that a hunter or warlock is simulated with the template's
// pet, which may not be the player's own. chosen says the player picked one
// (see ApplyPet), and then there is nothing to warn about.
func templatePet(player map[string]any, chosen bool) string {
	options, field, names := petOptions(player)
	if chosen || options == nil {
		return ""
	}
	pet, _ := options[field].(string)
	if pet == "" || pet == names[0] {
		pet = map[string]string{"petType": "no pet", "summon": "no demon"}[field]
	} else if s, _ := options["sacrificeSummon"].(bool); s {
		pet += ", sacrificed before the pull"
	}
	return "the snapshot does not record a pet; simulated with the MythicSim template's: " + pet
}

func firstPlayer(root map[string]any) (map[string]any, error) {
	raid, _ := root["raid"].(map[string]any)
	parties, _ := raid["parties"].([]any)
	if len(parties) == 0 {
		return nil, errors.New("mythicsim template has no party")
	}
	party, _ := parties[0].(map[string]any)
	players, _ := party["players"].([]any)
	if len(players) == 0 {
		return nil, errors.New("mythicsim template has no player")
	}
	p, _ := players[0].(map[string]any)
	if p == nil {
		return nil, errors.New("mythicsim template player is malformed")
	}
	return p, nil
}

func (e *Engine) Simulate(ctx context.Context, req engine.Request) (*engine.Result, error) {
	if _, err := os.Stat(e.Binary); err != nil {
		return nil, fmt.Errorf("%w: MythicSim engine binary not found at %s (build it with cargo; needs Rust 1.100.1)", engine.ErrUnavailable, e.Binary)
	}
	body, warnings, err := e.BuildRequest(req)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "raidiq-mythicsim-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "request.json"), filepath.Join(dir, "result.json")
	if err := os.WriteFile(in, body, 0o600); err != nil {
		return nil, err
	}
	cmd := hide(exec.CommandContext(ctx, e.Binary, "sim", "--request", in, "--gate", "--outfile", out))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			detail := strings.TrimSpace(stdout.String() + " " + stderr.String())
			if len(detail) > 600 {
				detail = detail[:600] + "..."
			}
			switch ee.ExitCode() {
			case 3:
				return nil, &engine.UnsupportedError{Reason: "MythicSim coverage gate refused the input: " + detail}
			case 4:
				return nil, &engine.UnsupportedError{Reason: "MythicSim rejected the input as invalid: " + detail}
			case 5:
				return nil, &engine.UnsupportedError{Reason: "MythicSim could not prepare the request: " + detail}
			}
			return nil, fmt.Errorf("mythicsim exit %d: %s", ee.ExitCode(), detail)
		}
		return nil, err
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	var doc struct {
		SourceRevision string `json:"source_revision"`
		Result         struct {
			AvgIterationDuration float64 `json:"avgIterationDuration"`
			IterationsDone       int32   `json:"iterationsDone"`
			Error                *struct {
				Message string `json:"message"`
			} `json:"error"`
			RaidMetrics struct {
				Parties []struct {
					Players []struct {
						Dps struct {
							Avg   float64 `json:"avg"`
							Stdev float64 `json:"stdev"`
						} `json:"dps"`
					} `json:"players"`
				} `json:"parties"`
			} `json:"raidMetrics"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("mythicsim result: %w", err)
	}
	if doc.Result.Error != nil && doc.Result.Error.Message != "" {
		return nil, fmt.Errorf("mythicsim: %s", doc.Result.Error.Message)
	}
	ps := doc.Result.RaidMetrics.Parties
	if len(ps) == 0 || len(ps[0].Players) == 0 || doc.Result.IterationsDone <= 0 {
		return nil, errors.New("mythicsim: the result holds no player or no iterations")
	}
	dps := ps[0].Players[0].Dps
	if dps.Avg <= 0 {
		return nil, errors.New("mythicsim: the result reports zero DPS")
	}
	return &engine.Result{
		Engine: e.ID(), EngineVersion: e.Version(), GameDataVersion: e.GameDataVersion(),
		DPS: dps.Avg, StdDev: dps.Stdev, StdErr: engine.StdErrOf(dps.Stdev, doc.Result.IterationsDone),
		Iterations: doc.Result.IterationsDone, Seed: req.Preset.Seed, AvgDurationSec: doc.Result.AvgIterationDuration,
		Warnings: warnings, SimulatedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// Rev is the revision of the MythicSim engine source this build was made
// from, set at build time. It is used to tell whether newer code exists.
var Rev = ""
