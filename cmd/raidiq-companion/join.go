package main

import (
	"context"
	"time"

	"raidiq/internal/companion"
	"raidiq/internal/guildsync"
)

// joinGuild handles the Join guild button: the invite line pasted into the
// window's field is shown to the user for a yes, checked with the guild's
// store, and saved in the settings.
func joinGuild(ctx context.Context, svc *companion.Service, win *statusWindow, cfgPath, clip string, kick chan bool) {
	in, err := guildsync.ParseInvite(clip)
	if err != nil {
		win.tell("To join your guild's results sheet, paste the invite line you were sent into the Guild invite field (it starts with RIQ1-), then press Join guild.\n\nThe field does not hold a usable invite: "+err.Error()+".", false)
		return
	}
	role := "Raider: your results are uploaded, and everyone's results are downloaded for the Loot council page"
	if in.Officer {
		role = "Officer: the same as a raider, plus a notice when the simulation engines have an update"
	}
	if !win.ask("Join the " + companion.GuildName + " results sheet?\n\nAccess: " + role +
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
		win.ClearInvite()
		win.tell("Joined. Your results are sent after each run; they are uploaded now if a run has already finished.", false)
	}
	select {
	case kick <- true:
	default:
	}
}
