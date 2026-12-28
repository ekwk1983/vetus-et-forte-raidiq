// Package gamedir finds the game folder and installs the addon into it. It
// is small on purpose: the installer uses it without the simulation engines.
package gamedir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"raidiq/addon"
)

// Detect looks for a World of Warcraft: Forever folder in the usual places.
func Detect() string {
	for d := 'C'; d <= 'Z'; d++ {
		for _, p := range []string{`Games\World of Warcraft`, `World of Warcraft`, `Program Files (x86)\World of Warcraft`, `Program Files\World of Warcraft`, `Blizzard\World of Warcraft`} {
			dir := filepath.Join(string(d)+`:\`, p, "_forever_")
			if st, err := os.Stat(dir); err == nil && st.IsDir() {
				return dir
			}
		}
	}
	return ""
}

// Resolve accepts the game's _forever_ folder or the World of Warcraft
// folder above it, and returns the _forever_ folder, or "" when neither
// holds Interface\AddOns.
func Resolve(dir string) string {
	if dir == "" {
		return ""
	}
	for _, d := range []string{dir, filepath.Join(dir, "_forever_")} {
		if st, err := os.Stat(AddOns(d)); err == nil && st.IsDir() {
			return d
		}
	}
	return ""
}

// AddOns is the addon folder of a game folder.
func AddOns(wowDir string) string { return filepath.Join(wowDir, "Interface", "AddOns") }

// InstallAddon copies the embedded addon into the game folder. An existing
// results file is kept: it holds the player's simulated results.
func InstallAddon(wowDir string) error {
	if wowDir == "" {
		return errors.New("the game folder is not set")
	}
	dir := AddOns(wowDir)
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("no AddOns folder at %s", dir)
	}
	return fs.WalkDir(addon.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == "." {
			return err
		}
		dst := filepath.Join(dir, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if p == "RaidIQ_Results/Results.lua" {
			if _, err := os.Stat(dst); err == nil {
				return nil
			}
		}
		b, err := addon.Files.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
}
