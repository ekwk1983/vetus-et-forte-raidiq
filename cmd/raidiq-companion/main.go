// raidiq-companion sits in the system tray, picks up the snapshots the RaidIQ
// addon saves, simulates them on the local engines and writes the results for
// the addon to show after the next /reload.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/systray"

	"raidiq/internal/companion"
)

func main() {
	exe, _ := os.Executable()
	cfgDir, _ := os.UserConfigDir()
	root := flag.String("root", filepath.Dir(exe), "folder holding presets and the MythicSim engine")
	data := flag.String("data", filepath.Join(cfgDir, "RaidIQ"), "folder for config.json, state and the log")
	wow := flag.String("wow", "", "game folder (…\\_forever_); overrides config.json")
	once := flag.Bool("once", false, "handle the saved snapshots once, then exit (no tray icon)")
	install := flag.Bool("install-addon", false, "copy the addon into the game folder, then exit")
	flag.Parse()

	_ = os.MkdirAll(*data, 0o755)
	logFile, err := os.OpenFile(filepath.Join(*data, "companion.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		log.SetOutput(logFile)
	}
	fail := func(err error) {
		log.Print(err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg, err := companion.LoadConfig(filepath.Join(*data, "config.json"))
	if err != nil {
		fail(err)
	}
	if *wow != "" {
		cfg.WowDir = *wow
	}
	companion.LowerPriority()

	var mu sync.Mutex
	statusLine := "Starting"
	var onStatus func(string)
	svc := &companion.Service{Root: *root, DataDir: *data, Cfg: cfg, GameRunning: companion.GameRunning, Log: log.Printf,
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
	loop := func() {
		idle := func() {
			switch {
			case cfg.WowDir == "":
				svc.Status("Game folder not found. Set wowDir in config.json.")
			case !svc.AddonInstalled():
				svc.Status("Addon not installed. Use Install addon in this menu.")
			case len(svc.SavedVariablesFiles()) == 0:
				svc.Status("Waiting for a first /raidiq sync and reload in game")
			default:
				svc.Status("Up to date. Watching for new snapshots.")
			}
		}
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

	systray.Run(func() {
		systray.SetIcon(icon())
		systray.SetTitle("RaidIQ")
		systray.SetTooltip("RaidIQ companion")
		mStatus := systray.AddMenuItem(statusLine, "")
		mStatus.Disable()
		systray.AddSeparator()
		mCheck := systray.AddMenuItem("Check now", "Read the saved snapshots again")
		mPause := systray.AddMenuItemCheckbox("Pause simulations", "", false)
		mInstall := systray.AddMenuItem("Install or update addon", "Copy the RaidIQ addon into the game folder")
		mFolder := systray.AddMenuItem("Open settings folder", "config.json and the log")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "")
		mu.Lock()
		onStatus = func(s string) {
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
				select {
				case <-mCheck.ClickedCh:
					select {
					case kick <- true:
					default:
					}
				case <-mPause.ClickedCh:
					if svc.Paused() {
						svc.SetPaused(false)
						mPause.Uncheck()
					} else {
						svc.SetPaused(true)
						mPause.Check()
					}
				case <-mInstall.ClickedCh:
					if err := svc.InstallAddon(); err != nil {
						svc.Status("Install failed: " + err.Error())
					} else {
						svc.Status("Addon installed. Restart the game to load it.")
					}
				case <-mFolder.ClickedCh:
					_ = exec.Command("explorer", *data).Start()
				case <-mQuit.ClickedCh:
					cancel()
					systray.Quit()
					return
				}
			}
		}()
	}, func() {})
}
