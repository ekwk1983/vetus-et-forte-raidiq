package main

import "time"

// stepInput is what decides the "what to do now" banner.
type stepInput struct {
	WowFound, AddonInstalled bool
	Busy, Paused, Pending    bool
	NewVersion               bool // the guild announced a newer RaidIQ than this one
	SelfUpdate               bool // a newer RaidIQ is published and UPDATE NOW installs it
	Updating                 bool // that update is being installed
	GameRunning              bool
	HasSnapshot, HasResults  bool
	SnapshotAt, ResultsAt    time.Time // when the game last saved, and when results were last written
}

// nextStep says what the user should do now. kind is "ok", "action",
// "working" or "problem"; reload is true when the one thing to do is to
// type /reload in game.
//
// The game saves its data when it reloads or closes, and reads the results
// file at the same moment. So results written after the game's last save
// have not been loaded yet.
func nextStep(in stepInput) (kind, text string, reload bool) {
	fresh := in.HasResults && in.ResultsAt.After(in.SnapshotAt)
	switch {
	case !in.WowFound:
		return "problem", "PROBLEM: game folder not found. Press Settings folder and set wowDir in config.json.", false
	case !in.AddonInstalled:
		return "action", "ACTION: the addon is missing. Right-click the RaidIQ icon next to the clock, choose Install addon, restart the game.", false
	case in.Paused:
		return "action", "PAUSED: press Resume to continue simulating.", false
	case in.Updating:
		return "working", "UPDATING: downloading the new RaidIQ. It restarts by itself in a moment.", false
	case in.SelfUpdate && !in.Busy:
		return "problem", "UPDATE: a newer RaidIQ is ready. Press the red UPDATE NOW button. Simulating is off until then.", false
	case in.Busy && fresh && in.GameRunning:
		return "working", "WORKING: first results are ready. Type /reload in game to see them now; more are coming.", false
	case in.Busy:
		return "working", "WORKING: simulating. Nothing to do; you can keep playing. The red Stop button ends the run.", false
	case !in.HasSnapshot:
		return "action", "ACTION: in game type /raidiq sync, then /reload.", false
	case in.Pending:
		return "action", "ACTION: a new snapshot from the game is waiting. Press the green Simulate now button.", false
	case fresh && in.GameRunning:
		return "action", "ACTION: type /reload in game to load the new results.", true
	case in.NewVersion && !(fresh && in.GameRunning):
		return "action", "UPDATE: a newer RaidIQ is out. Get the new installer from the guild Discord and run it.", false
	case fresh:
		return "ok", "READY: new results are waiting. They load when you next start the game.", false
	case !in.HasResults:
		return "working", "WAITING: no results yet. They start once the game has saved a snapshot (/reload).", false
	default:
		return "ok", "UP TO DATE: the game has the latest results. Nothing to do.", false
	}
}
