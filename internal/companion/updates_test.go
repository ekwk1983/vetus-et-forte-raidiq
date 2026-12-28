package companion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"raidiq/internal/guildsync"
)

func TestNewerVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.2.0", "0.1.9", true}, {"0.1.0", "0.1.0", false}, {"0.1", "0.1.0", false}, {"1.0", "0.9.9", true}, {"0.1.0", "0.2.0", false}, {"0.10.0", "0.9.0", true}} {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

func TestUpdateNotices(t *testing.T) {
	store := &fakeStore{raider: "r-code", officer: "o-code", members: map[string]guildsync.Member{}, latest: "9.0.0"}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()
	old := githubSHA
	defer func() { githubSHA = old }()
	asked := 0
	githubSHA = func(ctx context.Context, repo, branch string) (string, error) {
		asked++
		if repo == "a/new" {
			return "ffffffffffffffffffffffffffffffffffffffff", nil
		}
		return "1234567890ab000000000000000000000000cdef", nil
	}
	sources := []EngineSource{
		{Name: "EngineA", Repo: "a/new", Branch: "main", Pinned: func() string { return "1234567890ab" }},
		{Name: "EngineB", Repo: "b/same", Branch: "main", Pinned: func() string { return "1234567890ab" }},
	}

	// A raider is told about a newer RaidIQ, and never asks about the engines.
	s := guildService(t, GuildConfig{URL: srv.URL, Code: "r-code"})
	s.EngineSources = sources
	var notes []string
	s.Cfg.Notify, s.Notify = true, func(title, text string) { notes = append(notes, title) }
	s.CheckUpdates(context.Background(), true)
	s.CheckUpdates(context.Background(), true)
	text, outdated := s.UpdateStatus()
	if !outdated || !strings.Contains(text, "Version 9.0.0 is out") || strings.Contains(text, "Engine") || asked != 0 {
		t.Errorf("raider: %q outdated=%v, engines asked %d", text, outdated, asked)
	}
	if len(notes) != 1 || notes[0] != "RaidIQ 9.0.0 is out" {
		t.Errorf("notifications: %v", notes)
	}

	// An officer also sees which engine has newer code.
	o := guildService(t, GuildConfig{URL: srv.URL, OfficerCode: "o-code"})
	o.EngineSources = sources
	o.CheckUpdates(context.Background(), true)
	text, _ = o.UpdateStatus()
	if !strings.Contains(text, "EngineA has newer code (built in 12345678, newest ffffffff)") || strings.Contains(text, "EngineB") {
		t.Errorf("officer: %q", text)
	}

	// The same version, or a sheet that says nothing: no notice.
	store.latest = Version
	s.CheckUpdates(context.Background(), true)
	if text, outdated := s.UpdateStatus(); outdated || !strings.Contains(text, "the newest") {
		t.Errorf("same version: %q %v", text, outdated)
	}
	store.latest = ""
	s.CheckUpdates(context.Background(), true)
	if text, outdated := s.UpdateStatus(); outdated || text != "RaidIQ "+Version {
		t.Errorf("no announcement: %q %v", text, outdated)
	}
}
