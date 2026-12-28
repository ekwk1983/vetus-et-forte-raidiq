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
)

var (
	busyMu       sync.Mutex
	busy         bool
	busyPct      int
	promptReload atomic.Bool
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
	flag.Parse()
	headless := *once || *install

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
		if _, err := windows.CreateMutex(nil, false, name); err == windows.ERROR_ALREADY_EXISTS {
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
	if err := svc.Init(); err != nil {
		fail(err)
	}
	log.Printf("started; game folder %q; MythicSim engine found: %v", cfg.WowDir, svc.MythicSimAvailable())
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
	idle := func() {
		switch {
		case cfg.WowDir == "":
			svc.Status("Game folder not found. Set wowDir in config.json (Settings folder).")
		case !svc.AddonInstalled():
			svc.Status("Addon not installed. Press Install or update addon.")
		case len(svc.SavedVariablesFiles()) == 0:
			svc.Status("Waiting for your first snapshot: in game type /raidiq sync, then /reload.")
		default:
			svc.Status("Up to date. Watching for new snapshots.")
		}
	}
	loop := func() {
		idle()
		force := false
		for {
			n, err := svc.Tick(ctx, force)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				svc.Status("Problem: " + err.Error())
			} else if n == 0 && force {
				idle()
			}
			force = false
			select {
			case <-ctx.Done():
				return
			case force = <-kick:
			case <-time.After(3 * time.Second):
			}
		}
	}

	var win *statusWindow
	var mPause *systray.MenuItem
	quit := func() {
		cancel()
		systray.Quit()
	}
	togglePause := func() {
		paused := !svc.Paused()
		svc.SetPaused(paused)
		label := "Pause"
		if paused {
			label = "Resume"
			svc.Status("Paused. Press Resume to continue.")
		} else {
			idle()
		}
		win.SetPauseLabel(label)
		if mPause != nil {
			if paused {
				mPause.Check()
			} else {
				mPause.Uncheck()
			}
		}
	}
	command := func(id int) {
		switch id {
		case cmdCheck:
			svc.Status("Checking the saved snapshots...")
			select {
			case kick <- true:
			default:
			}
		case cmdPause:
			togglePause()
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
			joinGuild(ctx, svc, win, filepath.Join(*data, "config.json"), win.clipboardText(), kick)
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
		win.SetBanner("action", "ACTION: type /reload in game to load the new results.")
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
		in := stepInput{WowFound: cfg.WowDir != "", AddonInstalled: svc.AddonInstalled(), Paused: svc.Paused(), GameRunning: companion.GameRunning()}
		busyMu.Lock()
		in.Busy = busy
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
		systray.SetTooltip("RaidIQ companion")
		systray.SetOnTapped(func() { win.Show() })
		mShow := systray.AddMenuItem("Show window", "")
		mStatus := systray.AddMenuItem(statusLine, "")
		mStatus.Disable()
		systray.AddSeparator()
		mCheck := systray.AddMenuItem("Check now", "Read the saved snapshots again")
		mPause = systray.AddMenuItemCheckbox("Pause simulations", "", false)
		mInstall := systray.AddMenuItem("Install or update addon", "Copy the RaidIQ addon into the game folder")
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
				case <-mPause.ClickedCh:
					command(cmdPause)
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
