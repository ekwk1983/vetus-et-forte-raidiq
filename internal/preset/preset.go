// Package preset holds a guild's standard simulation settings. One preset is
// applied unchanged to the baseline and to every candidate, so comparisons
// differ only in gear.
package preset

import (
	"encoding/json"
	"fmt"
	"os"
)

type Preset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Scope is "guild" for a standard preset, "player" for a personal override.
	Scope string `json:"scope"`

	Encounter struct {
		DurationSec          float64 `json:"durationSec"`
		DurationVariationSec float64 `json:"durationVariationSec"`
		Targets              int     `json:"targets"` // only 1 is supported in phase 1
	} `json:"encounter"`

	// Debuffs overrides boss debuffs by their WoWSims proto JSON name.
	// Values: true/false, or "TristateEffectRegular" / "TristateEffectImproved".
	// Anything not named keeps the engine's spec default.
	Debuffs map[string]any `json:"debuffs,omitempty"`

	// RotationVariables overrides named variables of the spec's default
	// rotation, the same way the WoWSims site's simple rotation settings do.
	RotationVariables map[string]string `json:"rotationVariables,omitempty"`

	// MythicSimRotation names the MythicSim rotation preset: "default" (the
	// site default), another preset id, or "template" for the rotation of
	// the request template itself.
	MythicSimRotation string `json:"mythicsimRotation,omitempty"`

	// Seed is used for the baseline and every candidate alike.
	Seed int64 `json:"seed"`
	// Iterations: Screen for the first pass over all candidates, Refine for
	// candidates whose difference is not clear after the first pass.
	Iterations struct {
		Screen int32 `json:"screen"`
		Refine int32 `json:"refine"`
	} `json:"iterations"`

	// Phase limits candidates to items available up to this content phase.
	Phase int32 `json:"phase"`
}

func Load(path string) (*Preset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	p := &Preset{}
	if err := json.Unmarshal(data, p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if p.Encounter.DurationSec <= 0 {
		return nil, fmt.Errorf("%s: encounter.durationSec must be positive", path)
	}
	if p.Encounter.Targets == 0 {
		p.Encounter.Targets = 1
	}
	if p.Encounter.Targets != 1 {
		return nil, fmt.Errorf("%s: only single target presets are supported yet", path)
	}
	if p.Iterations.Screen <= 0 {
		p.Iterations.Screen = 5000
	}
	if p.Iterations.Refine < p.Iterations.Screen {
		p.Iterations.Refine = 25000
	}
	if p.Seed == 0 {
		p.Seed = 1
	}
	if p.Phase == 0 {
		p.Phase = 1
	}
	if p.Scope == "" {
		p.Scope = "guild"
	}
	return p, nil
}
