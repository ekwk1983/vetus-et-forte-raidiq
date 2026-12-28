package main

import (
	"context"
	"time"

	"raidiq/internal/companion"
	"raidiq/internal/guildsync"
)

// joinGuild handles the Join guild button: the invite line is taken from
// the clipboard, shown to the user for a yes, checked with the guild's
// store, and saved in the settings.
func joinGuild(ctx context.Context, svc *companion.Service, win *statusWindow, cfgPath, clip string, kick chan bool) {
	in, err := guildsync.ParseInvite(clip)
	if err != nil {
		win.tell("To join your guild's results sheet:\n\n1. Copy the invite line you were sent (it starts with RIQ1-).\n2. Press Join guild again.\n\nNothing usable is on the clipboard right now: "+err.Error()+".", false)
		return
	}
	role := "raider: your simulation results are uploaded to the guild"
	if in.Officer {
		role = "officer: your results are uploaded, and everyone's results are downloaded for the Loot council page"
	}
	if !win.ask("Join this guild's results sheet?\n\nAddress: " + in.URL + "\nRole: " + role +
		"\n\nWhat is sent: your character's name, realm, class, spec and its simulated item results. Nothing else.") {
		return
	}
	svc.Status("Checking the invite with the guild's sheet...")
	c, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	g, err := svc.JoinGuild(c, clip)
	if err != nil {
		svc.Status("Not joined: " + err.Error())
		win.tell("The invite was not accepted:\n\n"+err.Error(), true)
		return
	}
	cfg, err := companion.LoadConfig(cfgPath)
	if err == nil {
		cfg.Guild = g
		err = companion.SaveConfig(cfgPath, cfg)
	}
	if err != nil {
		win.tell("Joined, but the settings could not be saved, so it will be forgotten at the next start:\n\n"+err.Error(), true)
	} else {
		win.tell("Joined. Your results are sent after each run; the first upload starts now.", false)
	}
	select {
	case kick <- true:
	default:
	}
}
