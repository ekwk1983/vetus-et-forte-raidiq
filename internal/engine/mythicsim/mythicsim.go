// Package mythicsim will run the MythicSim Forever engine
// (github.com/sage3648/mythicsim-forever-engine, Rust, MIT) as a subprocess:
//
//	forever-engine sim --request <RaidSimRequest protojson> --outfile <result>
//
// The engine has a coverage gate: exit status 3 means it refuses a valid input
// it cannot simulate faithfully, 4 an input that fails validation, 5 a request
// its Rust preparation does not cover. Those map to engine.UnsupportedError.
//
// Status: NOT WIRED. The binary needs the Rust toolchain (1.100.1) to build,
// which is not installed on the development machine, and the request adapter
// has not been checked against the engine's own schema (data/proto-schema.json
// differs from current WoWSims protos, e.g. boolean judgementOfTheCrusader).
// Until both are done this engine reports itself unavailable; it never
// returns a number.
package mythicsim

import (
	"context"
	"fmt"
	"os"

	"raidiq/internal/engine"
)

type Engine struct{ Binary string }

// New looks for the engine binary. A missing binary is not an error here:
// Simulate reports engine.ErrUnavailable so reports show a single-engine result.
func New(binary string) *Engine { return &Engine{Binary: binary} }

func (e *Engine) ID() string              { return "mythicsim" }
func (e *Engine) Version() string         { return "not built" }
func (e *Engine) GameDataVersion() string { return "not built" }

func (e *Engine) Simulate(ctx context.Context, req engine.Request) (*engine.Result, error) {
	if _, err := os.Stat(e.Binary); err != nil {
		return nil, fmt.Errorf("%w: MythicSim engine binary not found at %s (needs the Rust toolchain to build)", engine.ErrUnavailable, e.Binary)
	}
	return nil, fmt.Errorf("%w: MythicSim binary found, but the RaidIQ request adapter for it is not verified yet", engine.ErrUnavailable)
}
