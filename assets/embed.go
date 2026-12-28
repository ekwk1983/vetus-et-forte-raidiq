// Package assets holds the application icon. Regenerate it with:
// go run ./tools/mkicon assets/raidiq.ico
package assets

import _ "embed"

//go:embed raidiq.ico
var Icon []byte
