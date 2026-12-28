package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"raidiq/internal/guildsync"
)

// GuildConfig points the companion at the guild's shared store
// (docs/loot-council.md). Finished results are uploaded and everyone's results
// are downloaded for the addon's Loot council page, with either code. The
// officer code only adds the officers' engine update check.
type GuildConfig struct {
	URL         string `json:"url"`
	Code        string `json:"code"`
	OfficerCode string `json:"officerCode"`
}

// BuiltInInvite is the guild's raider invite line, put in by the installer
// build (-ldflags -X) from a file that is kept out of the repository. Empty
// in a plain build: members then paste their invite.
var BuiltInInvite string

// WithBuiltInInvite returns the guild settings this build starts with. With a
// raider invite built in, everyone is a raider of that sheet without pasting
// anything; it also replaces a saved raider code, so a new installer after
// the codes were replaced just works. A saved officer code for the same sheet
// is kept. An officer invite is never accepted as the built-in one.
func (g GuildConfig) WithBuiltInInvite() GuildConfig {
	if BuiltInInvite == "" {
		return g
	}
	in, err := guildsync.ParseInvite(BuiltInInvite)
	if err != nil || in.Officer {
		return g
	}
	if g.OfficerCode != "" && g.URL == in.URL {
		return g
	}
	return GuildConfig{URL: in.URL, Code: in.Code}
}

// readCode is the code used to read the guild's results: either one works.
func (g GuildConfig) readCode() string {
	if g.OfficerCode != "" {
		return g.OfficerCode
	}
	return g.Code
}

func (g GuildConfig) role() string {
	if g.OfficerCode != "" {
		return "Officer"
	}
	return "Raider"
}

func (g GuildConfig) uploadCode() string {
	if g.Code != "" {
		return g.Code
	}
	return g.OfficerCode
}

// guildState is kept in guild.json beside state.json.
type guildState struct {
	Uploaded  map[string]string  `json:"uploaded"` // character key -> what was last sent
	Members   []guildsync.Member `json:"members"`
	FetchedAt string             `json:"fetchedAt"`
	loaded    bool
	lastFetch time.Time
}

// How often an officer's companion reads the guild's results again.
const guildFetchEvery = 10 * time.Minute

func (s *Service) guildFile() string { return filepath.Join(s.DataDir, "guild.json") }

func (s *Service) loadGuild() {
	if s.guild.loaded {
		return
	}
	s.guild.loaded = true
	if b, err := os.ReadFile(s.guildFile()); err == nil {
		_ = json.Unmarshal(b, &s.guild)
	}
	if s.guild.Uploaded == nil {
		s.guild.Uploaded = map[string]string{}
	}
}

func (s *Service) saveGuild() {
	b, _ := json.Marshal(s.guild)
	_ = os.MkdirAll(s.DataDir, 0o755)
	_ = writeAtomic(s.guildFile(), b)
}

// Fields of a result item that go to the guild store. The explanation,
// classifications and per-engine DPS stay on the raider's own computer.
var guildItemFields = []string{"itemId", "name", "slot", "replaces", "pct", "verdict", "verdictText", "direction", "owned", "setChange", "setBreak"}

func guildMember(e map[string]any) (guildsync.Member, bool) {
	str := func(k string) string { v, _ := e[k].(string); return v }
	m := guildsync.Member{Name: str("name"), Realm: str("realm"), Class: str("class"), Spec: str("spec"),
		ComputedAt: str("computedAt"), Status: str("status"), Preset: str("preset"), Items: []map[string]any{}}
	if m.Name == "" || m.Realm == "" {
		return m, false
	}
	if engines, ok := e["engines"].([]any); ok {
		for _, x := range engines {
			if em, ok := x.(map[string]any); ok {
				// The versions travel with the results, so officers can see who simulated with an old build.
				m.Engines = append(m.Engines, map[string]any{"id": em["id"], "name": em["name"], "version": em["version"], "companion": Version})
			}
		}
	}
	items, _ := e["items"].([]any)
	for _, x := range items {
		it, ok := x.(map[string]any)
		if !ok {
			continue
		}
		out := map[string]any{}
		for _, k := range guildItemFields {
			if v, ok := it[k]; ok {
				out[k] = v
			}
		}
		m.Items = append(m.Items, out)
	}
	return m, true
}

// guildSync uploads finished results that have not been sent yet and, for
// officers, reads the guild's results. Nothing happens without a guild
// address in the settings.
func (s *Service) guildSync(ctx context.Context, force bool) error {
	g := s.guildCfg()
	if g.URL == "" || (g.Code == "" && g.OfficerCode == "") {
		return nil
	}
	// It runs beside a simulation: the data is read and written under dataMu, the network is used outside it.
	s.guildMu.Lock()
	defer s.guildMu.Unlock()
	type upload struct {
		key, stamp, status string
		m                  guildsync.Member
	}
	var uploads []upload
	s.dataMu.Lock()
	s.loadGuild()
	for key, st := range s.state {
		if st.Entry == nil {
			continue
		}
		status, _ := st.Entry["status"].(string)
		computed, _ := st.Entry["computedAt"].(string)
		if status != "complete" && status != "partial" {
			continue
		}
		stamp := st.Fingerprint + "|" + status + "|" + computed
		if s.guild.Uploaded[key] == stamp {
			continue
		}
		if m, ok := guildMember(st.Entry); ok {
			uploads = append(uploads, upload{key, stamp, status, m})
		}
	}
	due := g.readCode() != "" && (force || time.Since(s.guild.lastFetch) >= guildFetchEvery)
	if due {
		s.guild.lastFetch = time.Now()
	}
	s.dataMu.Unlock()

	var firstErr error
	for _, u := range uploads {
		key, stamp, status, m := u.key, u.stamp, u.status, u.m
		if err := guildsync.Upload(ctx, g.URL, g.uploadCode(), m); err != nil {
			if s.Log != nil {
				s.Log("guild upload for %s failed: %v", m.Name, err)
			}
			if firstErr == nil {
				firstErr = fmt.Errorf("guild upload: %w", err)
			}
			continue
		}
		s.dataMu.Lock()
		s.guild.Uploaded[key] = stamp
		s.saveGuild()
		s.dataMu.Unlock()
		if s.Log != nil {
			s.Log("guild: uploaded %s-%s, %d items (%s)", m.Name, m.Realm, len(m.Items), status)
		}
	}
	if due {
		members, fetchedAt, err := guildsync.Download(ctx, g.URL, g.readCode())
		if err != nil && g.OfficerCode == "" && strings.Contains(err.Error(), "officer code is needed") {
			// The guild's sheet still runs the earlier script, which lets only officers read. Not a fault of
			// this raider: uploads work, and the list arrives once the sheet's script is updated.
			if s.Log != nil {
				s.Log("guild: the sheet's script does not let raiders read the guild results yet")
			}
			return firstErr
		}
		if err != nil {
			if s.Log != nil {
				s.Log("guild download failed: %v", err)
			}
			if firstErr == nil {
				firstErr = fmt.Errorf("guild download: %w", err)
			}
			return firstErr
		}
		s.mu.Lock()
		s.guildLine = fmt.Sprintf("%s: %s (results of %d raiders, read %s)", GuildName, g.role(), len(members), time.Now().Format("15:04"))
		s.mu.Unlock()
		s.dataMu.Lock()
		defer s.dataMu.Unlock()
		before, _ := json.Marshal(s.guild.Members)
		after, _ := json.Marshal(members)
		s.guild.Members, s.guild.FetchedAt = members, fetchedAt
		s.saveGuild()
		if string(before) != string(after) {
			if s.Log != nil {
				s.Log("guild: downloaded results of %d raiders", len(members))
			}
			// The file's time says when the player's own results last changed: the window and the on-screen
			// badge ask for a reload from it. Guild results arriving are not that, so the time is kept.
			own, had := s.ResultsWrittenAt()
			if err := s.writeResultsLocked(); err != nil && firstErr == nil {
				firstErr = err
			} else if had {
				_ = os.Chtimes(filepath.Join(s.addonsDir(), "RaidIQ_Results", "Results.lua"), own, own)
			}
			s.guildLine += ". New guild results load at your next /reload"
		}
	}
	return firstErr
}

// guildTable is the guild part of the results file, or nil when this
// companion does not read guild results.
func (s *Service) guildTable() map[string]any {
	if g := s.guildCfg(); g.URL == "" || g.readCode() == "" {
		return nil
	}
	s.loadGuild()
	if s.guild.FetchedAt == "" {
		return nil
	}
	// Through JSON, like the characters: plain maps, lists, numbers and strings.
	b, _ := json.Marshal(s.guild.Members)
	var members []any
	_ = json.Unmarshal(b, &members)
	if members == nil {
		members = []any{}
	}
	return map[string]any{"schema": 1, "fetchedAt": s.guild.FetchedAt, "members": members}
}

// GuildName is the guild this build is made for; access is shown as Officer or Raider.
const GuildName = "Vetus et Forte"

// GuildStatus is one line for the companion window.
func (s *Service) GuildStatus() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.Cfg.Guild
	if g.URL == "" || (g.Code == "" && g.OfficerCode == "") {
		return "not joined yet: paste your invite below and press Join guild"
	}
	if s.guildLine != "" {
		return s.guildLine
	}
	return GuildName + ": " + g.role() + " (your results are uploaded; guild results not downloaded yet)"
}

// JoinGuild applies an invite line: it checks the address and code with the
// store, then returns the settings to save. An officer invite fills the
// officer code; a raider invite the raider code.
func (s *Service) JoinGuild(ctx context.Context, text string) (GuildConfig, error) {
	in, err := guildsync.ParseInvite(text)
	if err != nil {
		return GuildConfig{}, err
	}
	officer, err := guildsync.Ping(ctx, in.URL, in.Code)
	if err != nil {
		return GuildConfig{}, err
	}
	g := GuildConfig{URL: in.URL}
	if officer {
		g.OfficerCode = in.Code
	} else {
		g.Code = in.Code
	}
	s.mu.Lock()
	s.Cfg.Guild = g
	s.guildLine = ""
	s.mu.Unlock()
	return g, nil
}

func (s *Service) guildCfg() GuildConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Cfg.Guild
}

// GuildJoined says whether a guild sheet is set up.
func (s *Service) GuildJoined() bool {
	g := s.guildCfg()
	return g.URL != "" && (g.Code != "" || g.OfficerCode != "")
}
