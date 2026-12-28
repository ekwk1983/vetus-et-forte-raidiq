// Package addon embeds the game addon so the companion can install it.
package addon

import "embed"

//go:embed RaidIQ RaidIQ_Results
var Files embed.FS
