package companion

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"raidiq/internal/guildsync"
)

// EngineSource is where an engine's code is published.
type EngineSource struct {
	Name, Repo, Branch string
	Pinned             func() string // the revision built into this companion
}

type updateState struct {
	checked time.Time
	latest  string   // newest RaidIQ version announced by the guild sheet
	engines []string // one line per engine that has newer code
	told    string   // the version a notification was shown for
}

const updateEvery = 6 * time.Hour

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

// newer reports whether version a is newer than b ("0.2.0" against "0.1.9").
func newer(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// CheckUpdates asks the guild sheet for the newest RaidIQ version and, for
// officers, looks whether the two engine projects have code newer than
// what is built in. At most once every six hours unless forced. Nothing
// about the user is sent: the sheet gets the guild code, GitHub nothing.
func (s *Service) CheckUpdates(ctx context.Context, force bool) {
	s.mu.Lock()
	due := force || time.Since(s.upd.checked) >= updateEvery
	if due {
		s.upd.checked = time.Now()
	}
	s.mu.Unlock()
	g := s.guildCfg()
	if !due || g.URL == "" {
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
	tell := latest != "" && newer(latest, Version) && s.upd.told != latest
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

// UpdateStatus is the Version row of the window, and whether this copy is out of date.
func (s *Service) UpdateStatus() (text string, outdated bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	text = "RaidIQ " + Version
	switch {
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
