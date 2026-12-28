// Command raidiq-setup is the RaidIQ installer and uninstaller for Windows.
//
// It installs for the current user only (no administrator rights): the
// companion and the MythicSim engine into %LOCALAPPDATA%\Programs\RaidIQ,
// Start Menu and optional Desktop shortcuts, an entry in Windows' "Installed
// apps" list, and the addon into the game folder. Run again to update.
//
// Flags, mainly for testing: -silent (no window), -dir (install folder),
// -wow (game folder), -no-register (no shortcuts, no registry),
// -no-start, -uninstall.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"raidiq/internal/gamedir"
)

// Version is the product version shown in Windows' list of installed apps.
const Version = "0.2.0"

const (
	appName      = "RaidIQ"
	companionExe = "raidiq-companion.exe"
	uninstallExe = "uninstall.exe"
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\RaidIQ`
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
)

// The files to install. scripts/build-installer.sh fills this folder.
//
//go:embed payload
var payload embed.FS

type options struct {
	Dir        string // install folder
	Wow        string // game folder, "" for none
	Addon      bool
	Desktop    bool
	AutoStart  bool
	StartNow   bool
	NoRegister bool
}

func defaultDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", appName)
}

func main() {
	uninstall := flag.Bool("uninstall", false, "remove RaidIQ")
	silent := flag.Bool("silent", false, "no window; install with the defaults or the flags given")
	dir := flag.String("dir", "", "install folder (default: %LOCALAPPDATA%\\Programs\\RaidIQ)")
	wow := flag.String("wow", "", "game folder (default: found automatically)")
	noRegister := flag.Bool("no-register", false, "no shortcuts and no registry entries")
	preview := flag.Bool("preview", false, "show the window without activating it (for screenshots)")
	noStart := flag.Bool("no-start", false, "do not start the companion afterwards")
	flag.Parse()

	o := options{Dir: *dir, Wow: *wow, Addon: true, Desktop: true, AutoStart: true, StartNow: !*noStart, NoRegister: *noRegister}
	if o.Dir == "" {
		o.Dir = defaultDir()
	}
	if o.Wow == "" {
		o.Wow = gamedir.Detect()
	}

	if *uninstall {
		// Windows runs the uninstaller from the install folder; its own folder is what it removes.
		if *dir == "" {
			if exe, err := os.Executable(); err == nil {
				o.Dir = filepath.Dir(exe)
			}
		}
		if !*silent && !confirm("Remove RaidIQ from this computer?\n\nYour settings and simulated results are kept.") {
			return
		}
		if err := doUninstall(o, *silent); err != nil {
			report(*silent, "RaidIQ could not be removed completely:\n\n"+err.Error(), true)
			os.Exit(1)
		}
		report(*silent, "RaidIQ has been removed.", false)
		return
	}

	if *silent {
		if err := doInstall(o, func(string) {}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	runWizard(o, *preview)
}

func report(silent bool, text string, isError bool) {
	if silent {
		fmt.Fprintln(os.Stderr, text)
		return
	}
	messageBox(0, text, isError)
}

// doInstall performs the installation. step receives one short line per stage.
func doInstall(o options, step func(string)) error {
	if o.Addon {
		wow := gamedir.Resolve(o.Wow)
		if wow == "" {
			return fmt.Errorf("the game folder %q has no Interface\\AddOns folder. Choose the World of Warcraft folder, or untick the addon", o.Wow)
		}
		o.Wow = wow
	}

	// A running companion is closed when its file must be replaced or when the new one is about to be started
	// (only one runs at a time). Otherwise it is left alone.
	if locked(filepath.Join(o.Dir, companionExe)) || o.StartNow {
		step("Closing the running RaidIQ companion...")
		if err := stopCompanion(); err != nil {
			return err
		}
	}

	step("Copying the program...")
	if err := os.MkdirAll(o.Dir, 0o755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(payload, "payload")
	if err != nil {
		return err
	}
	var size int64
	found := false
	for _, e := range entries {
		if e.IsDir() || e.Name() == "placeholder.txt" {
			continue
		}
		b, err := payload.ReadFile("payload/" + e.Name())
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(o.Dir, e.Name()), b); err != nil {
			return err
		}
		size += int64(len(b))
		found = found || e.Name() == companionExe
	}
	if !found {
		return errors.New("this installer was built without the program files (see scripts/build-installer.sh)")
	}
	// The uninstaller is this program.
	self, err := os.Executable()
	if err != nil {
		return err
	}
	me, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Clean(self), filepath.Join(o.Dir, uninstallExe)) {
		if err := writeFile(filepath.Join(o.Dir, uninstallExe), me); err != nil {
			return err
		}
	}
	size += int64(len(me))

	if o.Addon {
		step("Installing the addon into the game folder...")
		if err := gamedir.InstallAddon(o.Wow); err != nil {
			return err
		}
		if !o.NoRegister {
			if err := rememberGameFolder(o.Wow); err != nil {
				return err
			}
		}
	}

	if !o.NoRegister {
		step("Creating shortcuts...")
		target := filepath.Join(o.Dir, companionExe)
		if err := shortcut(startMenuLink(), target, ""); err != nil {
			return fmt.Errorf("Start Menu shortcut: %w", err)
		}
		if o.Desktop {
			if err := shortcut(desktopLink(), target, ""); err != nil {
				return fmt.Errorf("Desktop shortcut: %w", err)
			}
		}
		step("Registering with Windows...")
		if err := register(o, size); err != nil {
			return err
		}
	}

	if o.StartNow {
		step("Starting RaidIQ...")
		cmd := exec.Command(filepath.Join(o.Dir, companionExe))
		cmd.Dir = o.Dir
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("RaidIQ is installed but could not be started: %w", err)
		}
		_ = cmd.Process.Release()
	}
	return nil
}

// writeFile replaces a file, retrying briefly: a program that has just
// closed can keep its file locked for a moment.
func writeFile(path string, b []byte) error {
	var err error
	for i := 0; i < 20; i++ {
		if err = os.WriteFile(path, b, 0o755); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("%s could not be written (is RaidIQ still running?): %w", path, err)
}

// rememberGameFolder puts the chosen game folder into the companion's
// settings, keeping every other setting.
func rememberGameFolder(wow string) error {
	path := filepath.Join(os.Getenv("APPDATA"), appName, "config.json")
	cfg := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			return nil // a settings file we cannot read is left alone; the companion reports it
		}
	}
	if cfg["wowDir"] == wow {
		return nil
	}
	cfg["wowDir"] = wow
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func startMenuLink() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk")
}

func desktopLink() string {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
	if err != nil {
		dir = filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	}
	return filepath.Join(dir, appName+".lnk")
}

// shortcut creates a .lnk file through the Windows Script Host object, the
// documented way to make one without extra libraries. Paths travel in
// environment variables, so nothing needs quoting.
func shortcut(link, target, args string) error {
	script := `$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:RIQ_LINK);$s.TargetPath=$env:RIQ_TARGET;$s.Arguments=$env:RIQ_ARGS;` +
		`$s.WorkingDirectory=(Split-Path $env:RIQ_TARGET);$s.IconLocation=$env:RIQ_TARGET+',0';$s.Description='RaidIQ companion';$s.Save()`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Env = append(os.Environ(), "RIQ_LINK="+link, "RIQ_TARGET="+target, "RIQ_ARGS="+args)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func register(o options, size int64) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	un := filepath.Join(o.Dir, uninstallExe)
	for name, v := range map[string]string{
		"DisplayName":          appName,
		"DisplayVersion":       Version,
		"Publisher":            appName,
		"InstallLocation":      o.Dir,
		"DisplayIcon":          filepath.Join(o.Dir, companionExe) + ",0",
		"UninstallString":      `"` + un + `" -uninstall`,
		"QuietUninstallString": `"` + un + `" -uninstall -silent`,
	} {
		if err := k.SetStringValue(name, v); err != nil {
			return err
		}
	}
	for name, v := range map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": uint32(size / 1024)} {
		if err := k.SetDWordValue(name, v); err != nil {
			return err
		}
	}
	r, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer r.Close()
	if o.AutoStart {
		// -hidden: at sign-in it starts in the tray, without its window.
		return r.SetStringValue(appName, `"`+filepath.Join(o.Dir, companionExe)+`" -hidden`)
	}
	if err := r.DeleteValue(appName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func doUninstall(o options, silent bool) error {
	if _, err := os.Stat(filepath.Join(o.Dir, companionExe)); err != nil {
		return fmt.Errorf("%s does not hold a RaidIQ installation", o.Dir)
	}
	if err := stopCompanion(); err != nil {
		return err
	}
	var problems []string
	note := func(err error) {
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, registry.ErrNotExist) {
			problems = append(problems, err.Error())
		}
	}
	if !o.NoRegister {
		note(os.Remove(startMenuLink()))
		note(os.Remove(desktopLink()))
		note(registry.DeleteKey(registry.CURRENT_USER, uninstallKey))
		if r, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
			note(r.DeleteValue(appName))
			r.Close()
		}
		// The addon is removed only on request: its results folder holds the player's simulated results.
		if wow := gamedir.Resolve(o.Wow); wow != "" && !silent {
			if _, err := os.Stat(filepath.Join(gamedir.AddOns(wow), "RaidIQ")); err == nil &&
				confirm("Also remove the RaidIQ addon from the game folder?\n\n"+gamedir.AddOns(wow)) {
				note(os.RemoveAll(filepath.Join(gamedir.AddOns(wow), "RaidIQ")))
				note(os.RemoveAll(filepath.Join(gamedir.AddOns(wow), "RaidIQ_Results")))
			}
		}
	}
	entries, _ := os.ReadDir(o.Dir)
	self, _ := os.Executable()
	for _, e := range entries {
		p := filepath.Join(o.Dir, e.Name())
		if strings.EqualFold(p, filepath.Clean(self)) {
			continue // a running program cannot delete itself; see below
		}
		note(os.RemoveAll(p))
	}
	if strings.EqualFold(filepath.Dir(filepath.Clean(self)), filepath.Clean(o.Dir)) {
		// Remove this program and its folder once it has exited.
		cmd := exec.Command("cmd.exe")
		cmd.Env = append(os.Environ(), "RIQ_SELF="+self, "RIQ_DIR="+o.Dir)
		// The command line is given whole: cmd.exe does not read Go's quoting of arguments.
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000,
			CmdLine: `cmd.exe /c ping -n 3 127.0.0.1 >nul & del /q "%RIQ_SELF%" & rmdir "%RIQ_DIR%"`}
		note(cmd.Start())
	} else {
		note(os.Remove(o.Dir))
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// locked reports whether an existing file cannot be opened for writing, as
// is the case for a program that is running.
func locked(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return true
	}
	f.Close()
	return false
}
