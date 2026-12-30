package main

import (
	"strings"
	"testing"
	"time"
)

func TestNextStep(t *testing.T) {
	t0 := time.Now()
	base := stepInput{WowFound: true, AddonInstalled: true, GameRunning: true, HasSnapshot: true, HasResults: true, SnapshotAt: t0, ResultsAt: t0.Add(time.Minute)}
	mod := func(f func(*stepInput)) stepInput { in := base; f(&in); return in }
	for _, c := range []struct {
		name   string
		in     stepInput
		kind   string
		word   string
		reload bool
	}{
		{"results newer than the game's save", base, "action", "/reload", true},
		{"game reloaded after the results", mod(func(i *stepInput) { i.SnapshotAt = t0.Add(2 * time.Minute) }), "ok", "UP TO DATE", false},
		{"new results, game closed", mod(func(i *stepInput) { i.GameRunning = false }), "ok", "next start", false},
		{"simulating", mod(func(i *stepInput) { i.Busy = true; i.ResultsAt = t0.Add(-time.Hour) }), "working", "keep playing", false},
		{"first pass written, second running", mod(func(i *stepInput) { i.Busy = true }), "working", "first results", false},
		{"no snapshot", mod(func(i *stepInput) { i.HasSnapshot, i.HasResults = false, false }), "action", "/raidiq sync", false},
		{"addon missing", mod(func(i *stepInput) { i.AddonInstalled = false }), "action", "Install addon", false},
		{"no game folder", mod(func(i *stepInput) { i.WowFound = false }), "problem", "game folder", false},
		{"snapshot waiting", mod(func(i *stepInput) { i.Pending = true }), "action", "Simulate now", false},
		{"update ready", mod(func(i *stepInput) { i.SelfUpdate, i.Pending = true, true }), "problem", "UPDATE NOW", false},
		{"update ready while simulating", mod(func(i *stepInput) { i.SelfUpdate, i.Busy = true, true; i.ResultsAt = t0.Add(-time.Hour) }), "working", "keep playing", false},
		{"updating", mod(func(i *stepInput) { i.SelfUpdate, i.Updating = true, true }), "working", "UPDATING", false},
		{"paused", mod(func(i *stepInput) { i.Paused = true }), "action", "PAUSED", false},
	} {
		kind, text, reload := nextStep(c.in)
		if kind != c.kind || !strings.Contains(text, c.word) || reload != c.reload {
			t.Errorf("%s: got %s %q reload=%v", c.name, kind, text, reload)
		}
	}
}
