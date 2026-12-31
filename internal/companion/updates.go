package companion

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"raidiq/internal/guildsync"
	"raidiq/internal/update"
)

// EngineSource is where an engine's code is published.
type EngineSource struct {
	Name, Repo, Branch string
	Pinned             func() string // the revision built into this companion
}

type updateState struct {
	checked        time.Time
	releaseChecked time.Time // the last look for a published build
	latest  string   // newest RaidIQ version announced by the guild sheet
	engines []string // one line per engine that has newer code
	told    string   // the version a notification was shown for

	release  *update.Manifest // a published build newer than this one, signed with the release key
	updating bool             // a self-update is being downloaded or put in place
	notesFor string           // the newest published version, and what its release says changed
	notes    string
}

const updateEvery = 6 * time.Hour

// releaseEvery is how often a running companion looks for a newer published
// build: one small signed file from the release page, so it can be often.
const releaseEvery = 15 * time.Minute

// githubSHA is replaced in tests.
var githubSHA = func(ctx context.Context, repo, branch string) (string, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo+"/commits/"+branch, nil)
	if err != nil {
		return "", err
	}
	r.Header.Set("Accept", "application/vnd.github.sha")
	r.Header.Set("User-Agent", "RaidIQ-companion")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(r)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	sha := strings.TrimSpace(string(b))
	if resp.StatusCode != 200 || len(sha) != 40 {
		return "", fmt.Errorf("unexpected answer (%d)", resp.StatusCode)
	}
	return sha, nil
}

func newer(a, b string) bool { return update.Newer(a, b) }

// CheckUpdates looks for a newer published build of RaidIQ (see
// internal/update), asks the guild sheet for the newest RaidIQ version and,
// for officers, looks whether the two engine projects have code newer than
// what is built in. The published build is looked for every fifteen minutes,
// the rest at most once every six hours, unless forced. Nothing
// about the user is sent: the sheet gets the guild code, GitHub nothing.
func (s *Service) CheckUpdates(ctx context.Context, force bool) {
	s.mu.Lock()
	due := force || time.Since(s.upd.checked) >= updateEvery
	if due {
		s.upd.checked = time.Now()
	}
	release := due || time.Since(s.upd.releaseChecked) >= releaseEvery
	if release {
		s.upd.releaseChecked = time.Now()
	}
	s.mu.Unlock()
	if release {
		s.checkRelease(ctx)
	}
	if !due {
		return
	}
	g := s.guildCfg()
	if g.URL == "" {
		return
	}
	latest := ""
	if _, l, err := guildsync.PingInfo(ctx, g.URL, g.uploadCode()); err == nil {
		latest = l
	}
	var engines []string
	if g.OfficerCode != "" {
		for _, src := range s.EngineSources {
			pinned := src.Pinned()
			sha, err := githubSHA(ctx, src.Repo, src.Branch)
			if err != nil || pinned == "" || pinned == "dev" {
				continue
			}
			if !strings.HasPrefix(sha, pinned) {
				engines = append(engines, fmt.Sprintf("%s has newer code (built in %.8s, newest %.8s)", src.Name, pinned, sha))
			}
		}
	}
	s.mu.Lock()
	s.upd.latest, s.upd.engines = latest, engines
	tell := latest != "" && newer(latest, Version) && s.upd.told != latest && s.upd.release == nil
	if tell {
		s.upd.told = latest
	}
	s.mu.Unlock()
	if tell {
		s.notify("RaidIQ "+latest+" is out", "You have "+Version+". Get the new installer from the guild Discord.")
	}
	if s.Log != nil && len(engines) > 0 {
		s.Log("engines: %s", strings.Join(engines, "; "))
	}
}

// checkRelease looks for a published build newer than this one.
func (s *Service) checkRelease(ctx context.Context) {
	if s.Updates == nil {
		return
	}
	m, err := s.Updates.Latest(ctx)
	if err != nil {
		if s.Log != nil {
			s.Log("update check: %v", err)
		}
		return
	}
	s.mu.Lock()
	tell := false
	s.upd.notesFor, s.upd.notes = m.Version, m.Notes
	if newer(m.Version, Version) {
		s.upd.release = &m
		tell = s.upd.told != m.Version
		s.upd.told = m.Version
	} else {
		s.upd.release = nil
	}
	s.mu.Unlock()
	if tell {
		if s.Log != nil {
			s.Log("update: RaidIQ %s is published (this is %s)", m.Version, Version)
		}
		s.notify("RaidIQ "+m.Version+" is ready", "Open the RaidIQ companion and press UPDATE NOW.")
	}
}

// ReleaseNotes is what the newest published release says changed, and its version; "" before the first check.
func (s *Service) ReleaseNotes() (version, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.upd.notesFor, s.upd.notes
}

// UpdateReady is the version of a newer published build that the companion can install by itself, or "".
func (s *Service) UpdateReady() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.upd.release == nil {
		return ""
	}
	return s.upd.release.Version
}

// Updating says whether a self-update is in progress.
func (s *Service) Updating() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.upd.updating
}

// SelfUpdate downloads the newer build, checks every file against the
// signed release list and swaps the files in InstallDir. The caller then
// starts the new program and exits. progress receives 0 to 100.
func (s *Service) SelfUpdate(ctx context.Context, progress func(percent int)) (string, error) {
	s.mu.Lock()
	m := s.upd.release
	if m == nil || s.Updates == nil || s.InstallDir == "" || s.upd.updating {
		s.mu.Unlock()
		return "", fmt.Errorf("no update to install")
	}
	s.upd.updating = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.upd.updating = false
		s.mu.Unlock()
	}()
	stage := update.StageDir(s.InstallDir)
	err := s.Updates.Download(ctx, *m, stage, func(done, total int64) {
		if progress != nil && total > 0 {
			progress(int(done * 100 / total))
		}
	})
	if err != nil {
		return "", err
	}
	if err := update.Apply(stage, s.InstallDir, *m); err != nil {
		return "", err
	}
	if s.Log != nil {
		s.Log("update: RaidIQ %s put in place of %s", m.Version, Version)
	}
	return m.Version, nil
}

// UpdateStatus is the Version row of the window, and whether this copy is out of date.
func (s *Service) UpdateStatus() (text string, outdated bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	text = "RaidIQ " + Version
	switch {
	case s.upd.release != nil:
		text += ". Version " + s.upd.release.Version + " is ready: press UPDATE NOW"
		outdated = true
	case s.upd.latest != "" && newer(s.upd.latest, Version):
		text += ". Version " + s.upd.latest + " is out: get the new installer from the guild Discord"
		outdated = true
	case s.upd.latest != "":
		text += ", the newest"
	}
	if len(s.upd.engines) > 0 {
		text += ". For the builder: " + strings.Join(s.upd.engines, "; ")
	}
	return text, outdated
}
