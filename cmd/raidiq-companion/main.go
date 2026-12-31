// raidiq-companion picks up the snapshots the RaidIQ addon saves, simulates
// them on the local engines and writes the results for the addon to show
// after the next /reload. It shows a status window and a tray icon.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/systray"
	"golang.org/x/sys/windows"

	"raidiq/internal/companion"
	"raidiq/internal/engine/mythicsim"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/update"
)

var (
	busyMu       sync.Mutex
	busy         bool
	busyPct      int
	promptReload atomic.Bool
	running      atomic.Bool
	stopRun      context.CancelFunc
	pendingNames []string
	lastStatus   string
)

func main() {
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	cfgDir, _ := os.UserConfigDir()
	root := flag.String("root", "", "folder holding presets/ (default: the presets built into the program)")
	data := flag.String("data", filepath.Join(cfgDir, "RaidIQ"), "folder for config.json, state and the log")
	wow := flag.String("wow", "", "game folder (…\\_forever_); overrides config.json")
	once := flag.Bool("once", false, "handle the saved snapshots once, then exit (no window)")
	install := flag.Bool("install-addon", false, "copy the addon into the game folder, then exit")
	hidden := flag.Bool("hidden", false, "start without showing the window (tray icon only)")
	badgeTest := flag.Bool("badge-test", false, "show the progress badge with sample text for 20 seconds, then exit")
	notifyTest := flag.Bool("notify-test", false, "show a sample notification, then exit")
	afterUpdate := flag.Bool("after-update", false, "started by a self-update: wait for the old program to end, then finish the update")
	updateNow := flag.Bool("update-now", false, "look for a newer RaidIQ, install it if there is one, then exit (no window)")
	flag.Parse()
	headless := *once || *install || *updateNow

	_ = os.MkdirAll(*data, 0o755)
	if logFile, err := os.OpenFile(filepath.Join(*data, "companion.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		log.SetOutput(logFile)
	}
	fail := func(err error) {
		log.Print(err)
		fmt.Fprintln(os.Stderr, err)
		if !headless {
			messageBox("RaidIQ companion could not start.\n\n"+err.Error()+"\n\nLog: "+filepath.Join(*data, "companion.log"), true)
		}
		os.Exit(1)
	}

	if !headless && !*notifyTest && !*badgeTest {
		// One companion at a time: a second start just shows the first one's window.
		name, _ := windows.UTF16PtrFromString("Local\\RaidIQCompanionSingleInstance")
		_, err := windows.CreateMutex(nil, false, name)
		// After a self-update the old program is still closing: give it a moment.
		for i := 0; *afterUpdate && err == windows.ERROR_ALREADY_EXISTS && i < 120; i++ {
			time.Sleep(250 * time.Millisecond)
			_, err = windows.CreateMutex(nil, false, name)
		}
		if err == windows.ERROR_ALREADY_EXISTS {
			if !showExisting() {
				messageBox("RaidIQ companion is already running. Look for its icon in the system tray, next to the clock.", false)
			}
			return
		}
	}

	cfg, err := companion.LoadConfig(filepath.Join(*data, "config.json"))
	if err != nil {
		fail(err)
	}
	if g := cfg.Guild.WithBuiltInInvite(); g != cfg.Guild {
		// Saved, so that a later self-update, whose files are public and carry no invite, stays joined.
		cfg.Guild = g
		if err := companion.SaveConfig(filepath.Join(*data, "config.json"), cfg); err != nil {
			log.Printf("the guild invite could not be saved: %v", err)
		}
	}
	if *wow != "" {
		cfg.WowDir = *wow
	}
	presetRoot := *root
	if presetRoot == "" {
		if err := companion.ExtractPresets(*data); err != nil {
			fail(err)
		}
		presetRoot = *data
	}
	companion.LowerPriority()

	var mu sync.Mutex
	statusLine := "Starting"
	var onStatus func(string)
	svc := &companion.Service{Root: presetRoot, DataDir: *data, Cfg: cfg, GameRunning: companion.GameRunning, Log: log.Printf,
		EngineDirs: []string{exeDir, filepath.Dir(exeDir)},
		InstallDir: exeDir, Updates: updateSource(),
		EngineSources: []companion.EngineSource{
			{Name: "WoWSims", Repo: "wowsims/forever", Branch: "master", Pinned: func() string { return wowsims.Version }},
			{Name: "MythicSim", Repo: "sage3648/mythicsim-forever-engine", Branch: "main", Pinned: func() string { return mythicsim.Rev }},
		},
		Status: func(s string) {
			mu.Lock()
			statusLine = s
			f := onStatus
			mu.Unlock()
			if f != nil {
				f(s)
			}
		}}
	if *install {
		if err := svc.InstallAddon(); err != nil {
			fail(err)
		}
		fmt.Println("addon installed in", filepath.Join(cfg.WowDir, "Interface", "AddOns"))
		return
	}
	if *updateNow {
		svc.CheckUpdates(context.Background(), true)
		if svc.UpdateReady() == "" {
			fmt.Println("RaidIQ", companion.Version, "is the newest published version; nothing to do")
			return
		}
		version, err := svc.SelfUpdate(context.Background(), nil)
		if err != nil {
			fail(err)
		}
		fmt.Println("RaidIQ", version, "is installed in", exeDir, "- start RaidIQ again to use it")
		return
	}
	if err := svc.Init(); err != nil {
		fail(err)
	}
	log.Printf("started; game folder %q; MythicSim engine found: %v", cfg.WowDir, svc.MythicSimAvailable())
	if !headless {
		// What an earlier self-update left behind. The old program may need a moment to let go of its file.
		go func() {
			time.Sleep(5 * time.Second)
			update.Cleanup(exeDir)
		}()
	}
	updatedAddon := false
	if *afterUpdate && svc.AddonInstalled() {
		// The addon travels inside the program: a new program brings the addon that belongs to it.
		if err := svc.InstallAddon(); err != nil {
			log.Printf("update: the addon could not be refreshed: %v", err)
		} else {
			updatedAddon = true
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if *once {
		onStatus = func(s string) { fmt.Fprintf(os.Stderr, "\r%-110s", s) }
		n, err := svc.Tick(ctx, true)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			fail(err)
		}
		fmt.Printf("%d character(s) simulated\n", n)
		return
	}

	kick := make(chan bool, 1)
	syncKick := make(chan bool, 1)
	idle := func() {
		switch {
		case svc.UpdateReady() != "":
			svc.Status("RaidIQ " + svc.UpdateReady() + " is ready. Press UPDATE NOW; simulating is off until then.")
		case cfg.WowDir == "":
			svc.Status("Game folder not found. Set wowDir in config.json (Settings folder).")
		case !svc.AddonInstalled():
			svc.Status("Addon not installed. Right-click the RaidIQ icon next to the clock and choose Install addon.")
		case len(svc.SavedVariablesFiles()) == 0:
			svc.Status("Waiting for your first snapshot: in game type /raidiq sync, then /reload.")
		default:
			busyMu.Lock()
			waiting := len(pendingNames) > 0
			busyMu.Unlock()
			if waiting {
				svc.Status("A new snapshot is waiting. Press Simulate now.")
			} else {
				svc.Status("Up to date. Watching for new snapshots.")
			}
		}
	}
	// Nothing is simulated until the user asks (Simulate now), unless autoSimulate is set. Between runs the
	// loop only looks whether a new snapshot is waiting and keeps the guild results in step.
	// The guild sheet is kept in step on its own, whether or not a simulation is running: uploads when there
	// is something new, the officer download every ten minutes, and both at once on Sync guild now.
	guildLoop := func() {
		wait := 2 * time.Second // the first look for a new version comes right after the start
		for {
			force := false
			select {
			case <-ctx.Done():
				return
			case <-syncKick:
				force = true
			case <-time.After(wait):
			}
			wait = 20 * time.Second
			svc.CheckUpdates(ctx, force)
			svc.RefreshPublished(ctx)
			err := svc.SyncGuild(ctx, force)
			switch {
			case ctx.Err() != nil:
				return
			case err != nil && !running.Load():
				svc.Status("Guild sheet: " + err.Error())
			case force && !running.Load():
				svc.Status("Guild sheet synced.")
			}
		}
	}
	loop := func() {
		idle()
		for {
			names := svc.Pending()
			busyMu.Lock()
			pendingNames = names
			busyMu.Unlock()
			want := cfg.AutoSimulate && len(names) > 0 && svc.UpdateReady() == ""
			if !want {
				_ = svc.Refresh(ctx)
				select {
				case <-ctx.Done():
					return
				case <-kick:
					want = svc.UpdateReady() == "" // nothing is simulated on a build that is out of date
				case <-time.After(3 * time.Second):
				}
			}
			if !want {
				continue
			}
			runCtx, stop := context.WithCancel(ctx)
			busyMu.Lock()
			stopRun = stop
			busyMu.Unlock()
			running.Store(true)
			svc.Status("Starting the simulations...")
			n, err := svc.Tick(runCtx, true)
			running.Store(false)
			stopped := runCtx.Err() != nil
			stop()
			if ctx.Err() != nil {
				return
			}
			switch {
			case stopped:
				svc.Status("Stopped. Finished simulations are kept; Simulate now carries on from there.")
			case err != nil:
				svc.Status("Problem: " + err.Error())
			case n == 0:
				idle()
			}
		}
	}

	var win *statusWindow
	quit := func() {
		cancel()
		systray.Quit()
	}
	// selfUpdate downloads the newer build, swaps the files and starts the new program in place of this one.
	selfUpdate := func() {
		version, err := svc.SelfUpdate(ctx, func(p int) {
			win.SetButton(simUpdating, fmt.Sprintf("Updating... %d%%", p))
			svc.Status(fmt.Sprintf("Downloading the new RaidIQ: %d%%", p))
		})
		if err != nil {
			log.Printf("update failed: %v", err)
			svc.Status("Update failed, nothing was changed: " + err.Error())
			return
		}
		svc.Status("RaidIQ " + version + " is in place. Restarting...")
		args := []string{"-after-update"}
		for _, a := range os.Args[1:] {
			// -hidden is decided below from what the window is now: a companion that Windows started hidden
			// and the player then opened must come back open, or the player sees neither it nor the notes.
			if a != "-after-update" && a != "--after-update" && a != "-hidden" && a != "--hidden" {
				args = append(args, a)
			}
		}
		if !win.Visible() {
			args = append(args, "-hidden")
		}
		cmd := exec.Command(exe, args...)
		cmd.Dir = exeDir
		if err := cmd.Start(); err != nil {
			log.Printf("update: the new program could not be started: %v", err)
			svc.Status("Updated, but the new RaidIQ could not be started. Start RaidIQ again from the Start menu.")
			return
		}
		_ = cmd.Process.Release()
		quit()
	}
	command := func(id int) {
		switch id {
		case cmdCheck: // the Simulate now / Stop button
			if running.Load() {
				busyMu.Lock()
				stop := stopRun
				busyMu.Unlock()
				if stop != nil {
					svc.Status("Stopping after the simulation in progress...")
					stop()
				}
			} else if svc.Updating() {
				// the download is under way
			} else if svc.UpdateReady() != "" {
				go selfUpdate()
			} else {
				select {
				case kick <- true:
				default:
				}
			}
		case cmdPause: // Sync guild now
			if !svc.GuildJoined() {
				svc.Status("No guild yet: paste your invite into the Guild invite field and press Join guild.")
				break
			}
			if !running.Load() {
				svc.Status("Syncing with the guild sheet...")
			}
			select {
			case syncKick <- true:
			default:
			}
		case cmdInstall:
			if err := svc.InstallAddon(); err != nil {
				svc.Status("Install failed: " + err.Error())
			} else if svc.GameRunning != nil && svc.GameRunning() {
				svc.Status("Addon installed. Restart the game to load it.")
			} else {
				svc.Status("Addon installed. Start the game to load it.")
			}
		case cmdFolder:
			_ = exec.Command("explorer", *data).Start()
		case cmdJoin:
			joinGuild(ctx, svc, win, filepath.Join(*data, "config.json"), win.InviteText(), syncKick)
		case cmdNotes:
			showNotes(win, svc, true)
		case cmdHide:
			win.Hide()
		case cmdQuit:
			quit()
		}
	}
	win = newStatusWindow(command, cfg.BadgePosition)
	// While a pass runs, the Now line gains a moving row of dots each second, so a slow item never looks like a hang.
	svc.Progress = func(p int) {
		busyMu.Lock()
		busy, busyPct = p >= 0, p
		busyMu.Unlock()
		win.SetProgress(p)
	}
	go func() {
		for n := 0; ; n++ {
			time.Sleep(time.Second)
			if n == 0 || n == 2 {
				win.Repaint() // a window opened without focus can miss its first paint of some controls
			}
			busyMu.Lock()
			b, s, p := busy, lastStatus, busyPct
			busyMu.Unlock()
			if b && s != "" {
				win.Set(0, s+" "+strings.Repeat(".", n%4))
			}
			// The badge is for playing: it shows only while a run is in progress and a game is open.
			if b && s != "" && cfg.Badge && (*badgeTest || companion.GameRunning()) {
				win.badge.Update(s, p)
			} else if cfg.Badge && promptReload.Load() {
				// Results are ready and the game has not loaded them: say so where the player is looking.
				win.badge.Prompt("RaidIQ · new results are ready", "Type /reload in game to load them")
			} else {
				win.badge.Hide()
			}
		}
	}()
	svc.Notify = func(title, text string) {
		log.Printf("notification %q shown: %v", title, win.Notify(title, text))
	}
	if *badgeTest {
		running.Store(true)
		win.SetSimulate(true)
		for i := 0; i < 10; i++ {
			busyMu.Lock()
			busy, busyPct = true, 50+i
			lastStatus = fmt.Sprintf("Waza-Wuwu: pass 2 of 2 (cross-checking), %d%% (item %d of 58), about 4 minutes left", 50+i, 30+i)
			busyMu.Unlock()
			time.Sleep(time.Second)
		}
		busyMu.Lock()
		busy = false
		busyMu.Unlock()
		promptReload.Store(true)
		running.Store(false)
		win.SetSimulate(false)
		win.SetBanner("action", "ACTION: type /reload in game to load the new results.")
		time.Sleep(10 * time.Second)
		return
	}
	if *notifyTest {
		ok := win.Notify("RaidIQ test notification", "This is what you will see when results are ready.")
		log.Printf("test notification accepted by Windows: %v", ok)
		time.Sleep(8 * time.Second)
		return
	}
	if *hidden {
		win.Hide()
	}
	// The facts behind the "what to do now" banner.
	stepNow := func() stepInput {
		in := stepInput{WowFound: cfg.WowDir != "", AddonInstalled: svc.AddonInstalled(), GameRunning: companion.GameRunning()}
		busyMu.Lock()
		in.Busy = busy || running.Load()
		in.Pending = len(pendingNames) > 0
		busyMu.Unlock()
		for _, f := range svc.SavedVariablesFiles() {
			if st, err := os.Stat(f); err == nil && st.ModTime().After(in.SnapshotAt) {
				in.HasSnapshot, in.SnapshotAt = true, st.ModTime()
			}
		}
		in.ResultsAt, in.HasResults = svc.ResultsWrittenAt()
		return in
	}
	// The rows of the window, kept current.
	refresh := func() {
		mu.Lock()
		now := statusLine
		mu.Unlock()
		win.Set(0, now)
		if cfg.WowDir == "" {
			win.Set(1, "not found")
		} else {
			win.Set(1, cfg.WowDir)
		}
		if svc.AddonInstalled() {
			win.Set(2, "installed")
		} else {
			win.Set(2, "not installed")
		}
		win.Set(7, svc.GuildStatus())
		versionText, outdated := svc.UpdateStatus()
		win.Set(8, versionText)
		if companion.GameRunning() {
			win.Set(3, fmt.Sprintf("running, so simulations use %d CPU threads", cfg.ThreadsGame))
		} else {
			win.Set(3, fmt.Sprintf("not running, so simulations use %d CPU threads", cfg.ThreadsIdle))
		}
		in := stepNow()
		if !in.HasSnapshot {
			win.Set(4, "none yet (in game: /raidiq sync, then /reload)")
		} else {
			win.Set(4, "last saved by the game "+in.SnapshotAt.Format("2 Jan 15:04:05"))
		}
		switch {
		case !in.HasResults:
			win.Set(5, "none written yet")
		case in.ResultsAt.After(in.SnapshotAt):
			win.Set(5, "written "+in.ResultsAt.Format("2 Jan 15:04:05")+", not loaded by the game yet")
		default:
			win.Set(5, "written "+in.ResultsAt.Format("2 Jan 15:04:05")+", loaded by the game")
		}
		switch {
		case running.Load():
			win.SetButton(simStop, "")
		case svc.Updating():
			// the progress text is set by the download
		case svc.UpdateReady() != "":
			win.SetButton(simUpdate, "")
		default:
			win.SetButton(simSimulate, "")
		}
		in.NewVersion = outdated
		in.SelfUpdate, in.Updating = svc.UpdateReady() != "", svc.Updating()
		kind, text, reload := nextStep(in)
		win.SetBanner(kind, text)
		// The prompt over the game stays for five minutes at most; the window keeps saying it.
		promptReload.Store(reload && time.Since(in.ResultsAt) < 5*time.Minute)
		if svc.MythicSimAvailable() {
			win.Set(6, "WoWSims and MythicSim")
		} else {
			win.Set(6, "WoWSims only (forever-engine.exe not found, nothing is cross-checked)")
		}
	}

	systray.Run(func() {
		systray.SetIcon(icon())
		systray.SetTitle("RaidIQ")
		systray.SetTooltip(windowTitle)
		systray.SetOnTapped(func() { win.Show() })
		mShow := systray.AddMenuItem("Show window", "")
		mStatus := systray.AddMenuItem(statusLine, "")
		mStatus.Disable()
		systray.AddSeparator()
		mCheck := systray.AddMenuItem("Simulate now / Stop", "Start the simulations, or stop a run in progress")
		mInstall := systray.AddMenuItem("Install addon (repair)", "Copy the RaidIQ addon into the game folder again")
		mFolder := systray.AddMenuItem("Open settings folder", "config.json and the log")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "")
		mu.Lock()
		onStatus = func(s string) {
			busyMu.Lock()
			lastStatus = s
			busyMu.Unlock()
			win.Set(0, s)
			if len(s) > 100 {
				s = s[:100]
			}
			mStatus.SetTitle(s)
			systray.SetTooltip("RaidIQ: " + s)
		}
		mu.Unlock()
		go loop()
		go guildLoop()
		if *afterUpdate {
			// Show once what changed, as soon as the release's notes are read. Only into a window the player
			// has open: they pressed UPDATE NOW there. A hidden companion never opens anything by itself.
			go func() {
				for i := 0; i < 90; i++ {
					if v, text := svc.ReleaseNotes(); v == companion.Version && text != "" {
						break
					}
					time.Sleep(time.Second)
				}
				if v, text := svc.ReleaseNotes(); v != companion.Version || text == "" {
					return
				}
				// A hidden companion shows them when the player next opens its window.
				for !win.Visible() {
					select {
					case <-ctx.Done():
						return
					case <-time.After(2 * time.Second):
					}
				}
				log.Printf("update: showing the notes of RaidIQ %s", companion.Version)
				showNotes(win, svc, false)
			}()
			switch {
			case updatedAddon && companion.GameRunning():
				svc.Status("Updated to RaidIQ " + companion.Version + ". Restart the game to load the new addon, then press Simulate now.")
			case updatedAddon:
				svc.Status("Updated to RaidIQ " + companion.Version + ". The addon is updated too. Press Simulate now.")
			default:
				svc.Status("Updated to RaidIQ " + companion.Version + ".")
			}
		}
		go func() {
			for {
				refresh()
				select {
				case <-ctx.Done():
					return
				case <-time.After(2 * time.Second):
				}
			}
		}()
		go func() {
			for {
				select {
				case <-mShow.ClickedCh:
					win.Show()
				case <-mCheck.ClickedCh:
					command(cmdCheck)
				case <-mInstall.ClickedCh:
					command(cmdInstall)
				case <-mFolder.ClickedCh:
					command(cmdFolder)
				case <-mQuit.ClickedCh:
					quit()
					return
				}
			}
		}()
	}, func() {})
}

// updateSource is where newer builds are read from. RAIDIQ_UPDATE_URL points
// it at another place for testing; the files must still be signed with the
// release key, so it cannot be used to install anything else.
func updateSource() *update.Source {
	key := update.ParsePublicKey(update.PublicKey)
	if key == nil {
		return nil
	}
	return &update.Source{Base: os.Getenv("RAIDIQ_UPDATE_URL"), PublicKey: key}
}

// showNotes opens the What's new window: one entry per version in the newest published release's notes.
// activate is true when the user asked for it with the button.
func showNotes(win *statusWindow, svc *companion.Service, activate bool) {
	version, _ := svc.ReleaseNotes()
	sections := svc.ReleaseNoteSections()
	if len(sections) == 0 {
		text := "No release notes yet. RaidIQ looks for the newest release when it starts and every fifteen minutes."
		if version != "" {
			text = "RaidIQ " + version + " has no release notes."
		}
		sections = []companion.NoteSection{{Version: companion.Version, Text: text}}
	}
	labels := make([]string, len(sections))
	for i, s := range sections {
		labels[i] = "RaidIQ " + s.Version
		switch {
		case s.Version == companion.Version:
			labels[i] += " (the version you have)"
		case i == 0 && s.Version == version && svc.UpdateReady() != "":
			labels[i] += " (new)"
		}
	}
	info := "You have RaidIQ " + companion.Version + ". Pick a version to see what it changed."
	if ready := svc.UpdateReady(); ready != "" {
		info = "You have RaidIQ " + companion.Version + ". Press UPDATE NOW in the main window to get " + ready + "."
	}
	if version != "" {
		sections[0].Text += "\n\nThe release page: https://github.com/" + update.Repo + "/releases/tag/v" + version
	}
	win.ShowNotes(sections, labels, info, activate)
}
