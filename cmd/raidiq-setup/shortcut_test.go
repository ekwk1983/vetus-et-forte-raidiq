package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShortcutIsCreated(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "some program.exe")
	if err := os.WriteFile(target, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "Raid IQ's link.lnk")
	if err := shortcut(link, target, "-hidden"); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(link); err != nil || st.Size() == 0 {
		t.Fatalf("no shortcut file: %v", err)
	}
}
