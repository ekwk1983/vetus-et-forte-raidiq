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
	"raidiq/internal/snapshot"
)

type Engine struct {
	Binary      string
	TemplateDir string

	once    sync.Once
	version string

	dataOnce    sync.Once
	dataVersion string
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
	data, err := os.ReadFile(filepath.Join(e.TemplateDir, key+".request.json"))
	if err != nil {
		return nil, nil, &engine.UnsupportedError{Reason: "no MythicSim request template for " + key}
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

	if w := templatePet(player); w != "" {
		warnings = append(warnings, w)
	}

	rot := req.Preset.MythicSimRotation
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

// templatePet says which pet a hunter or warlock is simulated with. The
// snapshot does not record one, so it is the template's, and it may not be the
// player's own: the report has to say so.
func templatePet(player map[string]any) string {
	classOptions := func(class string) map[string]any {
		c, _ := player[class].(map[string]any)
		o, _ := c["options"].(map[string]any)
		co, _ := o["classOptions"].(map[string]any)
		return co
	}
	pet := ""
	if o := classOptions("hunter"); o != nil {
		if pet, _ = o["petType"].(string); pet == "" || pet == "PetNone" {
			pet = "no pet"
		}
	} else if o := classOptions("warlock"); o != nil {
		if pet, _ = o["summon"].(string); pet == "" || pet == "NoSummon" {
			pet = "no demon"
		} else if s, _ := o["sacrificeSummon"].(bool); s {
			pet += ", sacrificed before the pull"
		}
	}
	if pet == "" {
		return ""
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
