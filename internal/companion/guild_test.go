//go:build with_db

package companion

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	lua "github.com/yuin/gopher-lua"

	"raidiq/internal/gamedir"
	"raidiq/internal/guildsync"
	"raidiq/internal/luasv"
)

// fakeStore answers like docs/google-sheets/Code.gs, including the redirect
// Google sends before the answer.
type fakeStore struct {
	raider, officer string
	members         map[string]guildsync.Member
	uploads         int
	latest          string
	raidersRead     bool // the current sheet script: either code reads the guild results
}

func (f *fakeStore) handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/answer" {
		_, _ = io.WriteString(w, r.URL.Query().Get("body"))
		return
	}
	answer := func(v any) {
		b, _ := json.Marshal(v)
		http.Redirect(w, r, "/answer?body="+urlQuery(string(b)), http.StatusFound)
	}
	var req struct {
		Action string           `json:"action"`
		Code   string           `json:"code"`
		Member guildsync.Member `json:"member"`
	}
	b, _ := io.ReadAll(r.Body)
	if json.Unmarshal(b, &req) != nil {
		answer(map[string]any{"ok": false, "error": "bad request"})
		return
	}
	officer := req.Code == f.officer
	if !officer && req.Code != f.raider {
		answer(map[string]any{"ok": false, "error": "wrong guild code"})
		return
	}
	switch req.Action {
	case "ping":
		answer(map[string]any{"ok": true, "officer": officer, "latest": f.latest})
	case "upload":
		f.uploads++
		f.members[strings.ToLower(req.Member.Name+"-"+req.Member.Realm)] = req.Member
		answer(map[string]any{"ok": true})
	case "download":
		if !officer && !f.raidersRead {
			answer(map[string]any{"ok": false, "error": "the officer code is needed to read the guild results"})
			return
		}
		var out []guildsync.Member
		for _, m := range f.members {
			out = append(out, m)
		}
		answer(map[string]any{"ok": true, "fetchedAt": "2026-12-28T13:40:00Z", "members": out})
	}
}

func urlQuery(s string) string {
	r := strings.NewReplacer("%", "%25", "&", "%26", "+", "%2B", " ", "%20", "#", "%23", "\"", "%22")
	return r.Replace(s)
}

func guildService(t *testing.T, g GuildConfig) *Service {
	t.Helper()
	wow := filepath.Join(t.TempDir(), "_forever_")
	if err := os.MkdirAll(gamedir.AddOns(wow), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := gamedir.InstallAddon(wow); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.WowDir, cfg.Guild = wow, g
	s := &Service{DataDir: t.TempDir(), Cfg: cfg, state: map[string]*charState{}}
	s.setEntry("Player-1", "fp1", map[string]any{
		"name": "Waza", "realm": "Wuwu", "class": "PALADIN", "spec": "retribution", "status": "complete", "computedAt": "2026-12-28T13:16:00Z",
		"preset": "Test preset", "engines": []any{map[string]any{"id": "wowsims", "name": "WoWSims", "baselineDps": 930.3}},
		"items": []any{map[string]any{"itemId": 123, "name": "Test Helm", "slot": "head", "pct": map[string]any{"wowsims": 1.5},
			"verdict": "single_engine", "direction": "upgrade", "explanation": "stays on this computer", "dps": map[string]any{"wowsims": 14.0}}},
	})
	return s
}

func TestGuildUploadAndOfficerDownload(t *testing.T) {
	store := &fakeStore{raider: "raider-code", officer: "officer-code", members: map[string]guildsync.Member{
		"other-wuwu": {Name: "Other", Realm: "Wuwu", Class: "MAGE", Status: "complete",
			Items: []map[string]any{{"itemId": 123.0, "name": `Tricky "name" ]] --`, "pct": map[string]any{"wowsims": -0.4}}}},
	}}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()

	// A raider uploads and reads nothing back.
	s := guildService(t, GuildConfig{URL: srv.URL, Code: "raider-code"})
	if err := s.guildSync(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	got, ok := store.members["waza-wuwu"]
	if !ok || got.Class != "PALADIN" || len(got.Items) != 1 {
		t.Fatalf("upload: %+v", got)
	}
	if _, leaked := got.Items[0]["explanation"]; leaked {
		t.Error("the explanation was uploaded; only the listed fields should be")
	}
	if _, leaked := got.Items[0]["dps"]; leaked {
		t.Error("per-engine DPS was uploaded")
	}
	if got.Engines[0]["baselineDps"] != nil {
		t.Error("the baseline DPS was uploaded")
	}
	if err := s.guildSync(context.Background(), true); err != nil || store.uploads != 1 {
		t.Fatalf("unchanged results were uploaded again: %d uploads, err %v", store.uploads, err)
	}
	if s.guildTable() != nil {
		t.Error("a raider's results file must hold no guild table")
	}

	// An officer uploads and gets everyone.
	o := guildService(t, GuildConfig{URL: srv.URL, OfficerCode: "officer-code"})
	// Guild results arriving are not new results of the player's own: the reload prompt goes by the time of
	// the results file, so the download keeps it.
	results := filepath.Join(gamedir.AddOns(o.Cfg.WowDir), "RaidIQ_Results", "Results.lua")
	if err := o.writeResults(); err != nil {
		t.Fatal(err)
	}
	earlier := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(results, earlier, earlier); err != nil {
		t.Fatal(err)
	}
	if err := o.guildSync(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if at, _ := o.ResultsWrittenAt(); !at.Equal(earlier) {
		t.Errorf("the guild download moved the results file's time from %v to %v", earlier, at)
	}
	out, err := os.ReadFile(filepath.Join(gamedir.AddOns(o.Cfg.WowDir), "RaidIQ_Results", "Results.lua"))
	if err != nil {
		t.Fatal(err)
	}
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	if err := L.DoString(string(out)); err != nil {
		t.Fatalf("Results.lua is not valid Lua: %v", err)
	}
	g, err := luasv.Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	members, _ := luasv.Get(g, "RaidIQ_Results", "guild", "members").(luasv.Table)
	if len(members) != 2 {
		t.Fatalf("guild members in the results file: %d, want 2", len(members))
	}
	if !strings.Contains(string(out), "Waza") || !strings.Contains(string(out), "Other") {
		t.Error("member names missing from the results file")
	}
}

func TestGuildWrongCodeAndBadAddress(t *testing.T) {
	store := &fakeStore{raider: "r", officer: "o", members: map[string]guildsync.Member{}}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()
	s := guildService(t, GuildConfig{URL: srv.URL, Code: "nope"})
	if err := s.guildSync(context.Background(), true); err == nil || !strings.Contains(err.Error(), "wrong guild code") {
		t.Errorf("wrong code: %v", err)
	}
	// A raider code must not read the guild's results.
	if _, _, err := guildsync.Download(context.Background(), srv.URL, "r"); err == nil {
		t.Error("the raider code downloaded the guild results")
	}
	for _, addr := range []string{"http://example.com/exec", "ftp://x", "not a url"} {
		if guildsync.CheckURL(addr) == nil {
			t.Errorf("%q was accepted", addr)
		}
	}
	if err := guildsync.CheckURL("https://script.google.com/macros/s/abc/exec"); err != nil {
		t.Error(err)
	}
	// No guild settings: nothing is sent anywhere.
	n := guildService(t, GuildConfig{})
	if err := n.guildSync(context.Background(), true); err != nil || store.uploads != 0 {
		t.Errorf("without settings: err %v, uploads %d", err, store.uploads)
	}
}

func TestJoinGuildWithInvite(t *testing.T) {
	store := &fakeStore{raider: "r-code", officer: "o-code", members: map[string]guildsync.Member{}}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()
	s := guildService(t, GuildConfig{})
	g, err := s.JoinGuild(context.Background(), "paste: "+guildsync.MakeInvite(guildsync.Invite{URL: srv.URL, Code: "o-code", Officer: true}))
	if err != nil || g.OfficerCode != "o-code" || g.Code != "" || g.URL != srv.URL {
		t.Fatalf("officer invite: %+v, %v", g, err)
	}
	if err := s.guildSync(context.Background(), true); err != nil || store.uploads != 1 {
		t.Fatalf("sync after joining: %v, %d uploads", err, store.uploads)
	}
	g, err = s.JoinGuild(context.Background(), guildsync.MakeInvite(guildsync.Invite{URL: srv.URL, Code: "r-code"}))
	if err != nil || g.Code != "r-code" || g.OfficerCode != "" {
		t.Fatalf("raider invite: %+v, %v", g, err)
	}
	if _, err := s.JoinGuild(context.Background(), guildsync.MakeInvite(guildsync.Invite{URL: srv.URL, Code: "wrong"})); err == nil {
		t.Error("an invite with a wrong code was accepted")
	}
	if s.guildCfg().Code != "r-code" {
		t.Error("a refused invite changed the settings")
	}
}

// The guild sync runs beside a simulation: results being written and the
// guild being read at the same moment must not disturb each other.
func TestGuildSyncBesideResultWrites(t *testing.T) {
	store := &fakeStore{raider: "r-code", officer: "o-code", members: map[string]guildsync.Member{}}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()
	s := guildService(t, GuildConfig{URL: srv.URL, OfficerCode: "o-code"})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 40; i++ {
			if err := s.guildSync(context.Background(), true); err != nil {
				t.Errorf("sync: %v", err)
				return
			}
		}
	}()
	for i := 0; i < 40; i++ {
		s.setEntry("Player-1-000000AA", "fp", map[string]any{"name": "Waza", "realm": "Wuwu", "status": "complete",
			"computedAt": time.Now().UTC().Format(time.RFC3339Nano), "items": []any{}})
		_ = s.writeResults()
	}
	<-done
}

// With the current sheet script a raider's code reads the guild results too, so every member gets the Loot
// council page. (Against the earlier script a raider just gets no list: TestGuildUploadAndOfficerDownload.)
func TestRaiderReadsGuildResults(t *testing.T) {
	store := &fakeStore{raider: "raider-code", officer: "officer-code", raidersRead: true, members: map[string]guildsync.Member{
		"other-wuwu": {Name: "Other", Realm: "Wuwu", Class: "MAGE", Status: "complete"},
	}}
	srv := httptest.NewServer(http.HandlerFunc(store.handler))
	defer srv.Close()
	s := guildService(t, GuildConfig{URL: srv.URL, Code: "raider-code"})
	if err := s.guildSync(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	g := s.guildTable()
	if g == nil || len(g["members"].([]any)) != 2 {
		t.Fatalf("a raider's results file holds no guild table: %v", g)
	}
	if line := s.GuildStatus(); !strings.Contains(line, "Raider (results of 2 raiders") {
		t.Errorf("status line: %s", line)
	}
}

func TestBuiltInInvite(t *testing.T) {
	defer func() { BuiltInInvite = "" }()
	const url = "https://script.google.com/macros/s/abc/exec"
	saved := GuildConfig{URL: url, Code: "old"}
	if got := saved.WithBuiltInInvite(); got != saved {
		t.Errorf("a plain build changed the settings: %+v", got)
	}
	BuiltInInvite = guildsync.MakeInvite(guildsync.Invite{URL: url, Code: "r-code"})
	if got := (GuildConfig{}).WithBuiltInInvite(); got.URL != url || got.Code != "r-code" || got.OfficerCode != "" {
		t.Errorf("a fresh install is not a raider: %+v", got)
	}
	if got := saved.WithBuiltInInvite(); got.Code != "r-code" {
		t.Errorf("a replaced raider code was not taken from the build: %+v", got)
	}
	officer := GuildConfig{URL: url, OfficerCode: "o-code"}
	if got := officer.WithBuiltInInvite(); got != officer {
		t.Errorf("an officer was demoted: %+v", got)
	}
	BuiltInInvite = guildsync.MakeInvite(guildsync.Invite{URL: url, Code: "o-code", Officer: true})
	if got := (GuildConfig{}).WithBuiltInInvite(); got != (GuildConfig{}) {
		t.Errorf("an officer invite was accepted as the built-in one: %+v", got)
	}
	BuiltInInvite = "RIQ1-broken"
	if got := saved.WithBuiltInInvite(); got != saved {
		t.Errorf("a damaged built-in invite changed the settings: %+v", got)
	}
}
