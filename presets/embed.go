// Package presets embeds the simulation presets so the companion is self-contained.
package presets

import "embed"

//go:embed encounters mythicsim published-bis wowsims
var Files embed.FS
