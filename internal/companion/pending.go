package companion

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"raidiq/internal/luasv"
	"raidiq/internal/snapshot"
)

type pendingSeen struct {
	mod   time.Time
	names []string
}

// Pending reports, without simulating anything, which characters have a
// saved snapshot whose results are missing, out of date or only half done.
// It is what lets the companion wait for the user to press Simulate now.
// It must not be called while Tick is running.
func (s *Service) Pending() []string {
	if s.pending == nil {
		s.pending = map[string]pendingSeen{}
	}
	var out []string
	for _, f := range s.SavedVariablesFiles() {
		st, err := os.Stat(f)
		if err != nil || time.Since(st.ModTime()) < 2*time.Second {
			continue
		}
		if seen, ok := s.pending[f]; ok && seen.mod.Equal(st.ModTime()) && !s.pendingDirty {
			out = append(out, seen.names...)
			continue
		}
		var names []string
		if b, err := os.ReadFile(f); err == nil {
			if g, err := luasv.Parse(b); err == nil {
				chars, _ := luasv.Get(g, "RaidIQDB", "characters").(luasv.Table)
				for key, rec := range chars {
					js := luasv.Str(rec, "json")
					if js == "" {
						continue
					}
					snap, err := snapshot.Parse([]byte(js))
					if err != nil {
						continue // reported when a run is started
					}
					s.resolveAffixes(snap)
					s.watch, s.watchSuffix, s.watchLink = watchIDs(luasv.Get(rec, "watch")), watchSuffixes(luasv.Get(rec, "watchSuffix")), watchLinks(luasv.Get(rec, "watchLink"))
					s.hidden = watchIDs(luasv.Get(rec, "hidden"))
					fp := s.fingerprint(snap)
					if cur := s.state[key]; cur != nil && cur.Fingerprint == fp && cur.Entry != nil && cur.Entry["status"] != "partial" {
						continue
					}
					names = append(names, snap.Character.Name)
				}
			}
		}
		s.pending[f] = pendingSeen{st.ModTime(), names}
		out = append(out, names...)
	}
	s.pendingDirty = false
	return out
}

// SyncGuild uploads and downloads guild results outside a simulation run.
func (s *Service) SyncGuild(ctx context.Context, force bool) error { return s.guildSync(ctx, force) }

// watchKey is the signature of the items the player added by hand; the
// addon builds the same text to tell whether a snapshot was simulated.
func (s *Service) watchKey() string {
	parts := make([]string, len(s.watch))
	for i, id := range s.watch {
		parts[i] = strconv.Itoa(int(id))
		if suffix := s.watchSuffix[id]; suffix != 0 {
			parts[i] += ":" + strconv.Itoa(int(suffix))
		}
	}
	key := strings.Join(parts, ",")
	if len(s.hidden) > 0 { // as the addon writes it; absent when nothing is hidden, so earlier results still match
		hidden := make([]string, len(s.hidden))
		for i, id := range s.hidden {
			hidden[i] = strconv.Itoa(int(id))
		}
		key += "|hide:" + strings.Join(hidden, ",")
	}
	return key
}

// Refresh reads the saved files that changed and brings the results file's
// markers (which snapshot the results stand for) up to date. It never
// simulates. It must not be called while Tick is running.
func (s *Service) Refresh(ctx context.Context) error {
	s.holdSims = true
	defer func() { s.holdSims = false }()
	_, err := s.Tick(ctx, false)
	return err
}
