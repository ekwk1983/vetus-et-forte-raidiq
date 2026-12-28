// Package engine is the boundary between RaidIQ and a simulation engine.
// Every engine gets the same canonical inputs and returns the same Result.
package engine

import (
	"context"
	"errors"
	"math"

	"raidiq/internal/preset"
	"raidiq/internal/snapshot"
)

// ErrUnavailable means the engine is not installed on this machine.
var ErrUnavailable = errors.New("engine not available")

// UnsupportedError means the engine refuses the input rather than return a
// number it does not trust.
type UnsupportedError struct{ Reason string }

func (e *UnsupportedError) Error() string { return "unsupported: " + e.Reason }

type Request struct {
	Snapshot   *snapshot.Snapshot
	Loadout    snapshot.Loadout // the gear to simulate; the snapshot's own gear is ignored
	Preset     *preset.Preset
	Iterations int32
}

type Result struct {
	Engine           string   `json:"engine"`
	EngineVersion    string   `json:"engineVersion"`
	GameDataVersion  string   `json:"gameDataVersion"`
	DPS              float64  `json:"dps"`
	StdDev           float64  `json:"stdDev"`
	StdErr           float64  `json:"stdErr"`
	Iterations       int32    `json:"iterations"`
	Seed             int64    `json:"seed"`
	AvgDurationSec   float64  `json:"avgDurationSec"`
	ActiveSetBonuses []string `json:"activeSetBonuses,omitempty"`
	Warnings         []string `json:"warnings,omitempty"`
	SimulatedAt      string   `json:"simulatedAt"`
}

type Engine interface {
	ID() string
	Version() string
	GameDataVersion() string
	Simulate(ctx context.Context, req Request) (*Result, error)
}

// StdErrOf is the standard error of a mean.
func StdErrOf(stdDev float64, n int32) float64 {
	if n <= 0 {
		return 0
	}
	return stdDev / math.Sqrt(float64(n))
}
