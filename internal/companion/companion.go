// Package companion is the desktop side of the addon: it reads the snapshots
// the addon saved, simulates them on the local engines and writes the results
// where the addon reads them at the next reload. It never writes to the
// game's SavedVariables and never touches the game process.
package companion

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"raidiq/internal/engine"
	"raidiq/internal/engine/mythicsim"
	"raidiq/internal/engine/wowsims"
	"raidiq/internal/gamedata"
	"raidiq/internal/gamedir"
	"raidiq/internal/luasv"
	"raidiq/internal/playstyle"
	"raidiq/internal/preset"
	"raidiq/internal/recommend"
	"raidiq/internal/snapshot"
	"raidiq/internal/update"
	"raidiq/presets"
)

const Version = "0.4.3"

type Config struct {
	// WowDir is the game flavour folder, for example D:\Games\World of Warcraft\_forever_.
	WowDir string `json:"wowDir"`
	// Zones whose drops are simulated for every character. Items in bags and bank are always added.
	Zones   []string `json:"zones"`
	MinIlvl int      `json:"minItemLevel"`
	Preset  string   `json:"preset"`
	// CPU threads used when no game is running, and while one is.
	ThreadsIdle int `json:"threadsIdle"`
	ThreadsGame int `json:"threadsWhileGameRuns"`
	// WhileGameRuns: "slow" simulates on ThreadsGame threads, "wait" holds until the game closes.
	WhileGameRuns string `json:"whileGameRuns"`
	CrossCheck    bool   `json:"crossCheck"`
	// Notify shows a Windows notification when results are ready.
	Notify bool `json:"notify"`
	// AutoSimulate starts a run by itself when the game saves a new snapshot. Off by default: the user presses
	// Simulate now.
	AutoSimulate bool `json:"autoSimulate"`
	// Badge shows a small progress strip on top of the game while a run is in progress.
	Badge bool `json:"badge"`
	// BadgePosition: "top" (default), "top-left", "top-right", "bottom", "bottom-left", "bottom-right".
	BadgePosition string `json:"badgePosition"`
	// Guild is the guild's shared store for the loot council; empty means none.
	Guild GuildConfig `json:"guild"`
}

func DefaultConfig() Config {
	n := runtime.NumCPU()
	return Config{
		Zones:         []string{"Hyjal Summit", "The Barrow Deeps"},
		Preset:        "presets/encounters/raid-st-4min-external-judgements.json",
		ThreadsIdle:   max(1, n*3/4),
		ThreadsGame:   max(1, n/2),
		WhileGameRuns: "slow",
		CrossCheck:    true,
		Notify:        true,
		Badge:         true,
		BadgePosition: "top",
	}
}

// LoadConfig reads path, creating it with defaults when missing.
func LoadConfig(path string) (Config, error) {
	c := DefaultConfig()
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		c.WowDir = DetectWow()
		return c, SaveConfig(path, c)
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if c.WowDir == "" {
		c.WowDir = DetectWow()
	}
	return c, nil
}

func SaveConfig(path string, c Config) error {
	b, _ := json.MarshalIndent(c, "", "  ")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// DetectWow looks for a World of Warcraft: Forever folder in the usual places.
func DetectWow() string { return gamedir.Detect() }

type charState struct {
	Fingerprint string         `json:"fingerprint"`
	Entry       map[string]any `json:"entry"`
}

type Service struct {
	Root string // folder holding presets/ and the MythicSim binary

	preMu     sync.Mutex
	preBySpec map[string]*preset.Preset
	// EngineDirs are searched, in order, for the MythicSim engine binary.
	EngineDirs []string
	DataDir    string
	Cfg        Config
	// Status receives one short line whenever what the companion is doing changes.
	Status func(string)
	// GameRunning reports whether a game client is running; nil means never.
	GameRunning func() bool
	// Progress receives the percentage of the current pass, or -1 when no pass is running.
	Progress func(percent int)
	// Notify shows a desktop notification; nil means none.
	Notify func(title, text string)
	Log    func(string, ...any)

	mu        sync.Mutex
	paused    bool
	db        *gamedata.DB
	ws        *wowsims.Engine
	ms        *mythicsim.Engine
	pre       *preset.Preset
	state     map[string]*charState
	lastGame  time.Time
	gameNow   bool
	seen      map[string]time.Time // SavedVariables file -> modified time already handled
	guild     guildState
	guildLine string // for GuildStatus; guarded by mu
	sims      *simCache
	upd       updateState
	// Updates is where newer builds of RaidIQ are published; nil turns the self-update off.
	Updates *update.Source
	// InstallDir is the folder of the running program, where a self-update puts the new files.
	InstallDir string
	// EngineSources is where the built-in engines are published, for the officers' update check.
	EngineSources []EngineSource
	dataMu        sync.Mutex // guards state, guild and the results file; never held across a network call
	guildMu       sync.Mutex // one guild sync at a time
	holdSims      bool       // Refresh is running: update markers, simulate nothing
	snapHash      string     // the addon's hash of the snapshot being handled
	pending       map[string]pendingSeen
	pendingDirty  bool             // results changed since Pending last looked
	watch         []int32          // items the player asked for, of the character being handled
	watchSuffix   map[int32]int32  // the random affix of those items, where the player's link had one
	watchLink     map[int32]string // the link each was added with, where the addon kept it
	hidden        []int32          // items the player took off their results; never simulated unless added again
}

func (s *Service) status(f string, a ...any) {
	msg := fmt.Sprintf(f, a...)
	if s.Log != nil {
		s.Log("%s", msg)
	}
	if s.Status != nil {
		s.Status(msg)
	}
}

func (s *Service) SetPaused(p bool) { s.mu.Lock(); s.paused = p; s.mu.Unlock() }
func (s *Service) Paused() bool     { s.mu.Lock(); defer s.mu.Unlock(); return s.paused }

func (s *Service) mythicBinary() string {
	for _, dir := range append(append([]string{}, s.EngineDirs...), s.Root) {
		for _, p := range []string{"forever-engine.exe", "engines/forever-engine.exe", "engines/mythicsim-engine/target/release/forever-engine.exe"} {
			full := filepath.Join(dir, p)
			if _, err := os.Stat(full); err == nil {
				return full
			}
		}
	}
	return filepath.Join(s.Root, "forever-engine.exe")
}

// Init loads the engines, game data, preset and saved state.
func (s *Service) Init() error {
	wowsims.Register()
	ws, err := wowsims.New(filepath.Join(s.Root, "presets", "wowsims"))
	if err != nil {
		return err
	}
	// Without the list a chosen playstyle would silently run as the standard one.
	if _, err := playstyle.Load(filepath.Join(s.Root, "presets", "playstyles.json")); err != nil {
		return fmt.Errorf("the playstyle list is missing or broken: %w", err)
	}
	s.ws = ws
	s.ms = mythicsim.New(s.mythicBinary(), filepath.Join(s.Root, "presets", "mythicsim"))
	s.db = gamedata.Load()
	if s.pre, err = preset.Load(filepath.Join(s.Root, s.Cfg.Preset)); err != nil {
		return err
	}
	s.state = map[string]*charState{}
	s.seen = map[string]time.Time{}
	if b, err := os.ReadFile(filepath.Join(s.DataDir, "state.json")); err == nil {
		_ = json.Unmarshal(b, &s.state)
	}
	return nil
}

func (s *Service) saveState() {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	b, _ := json.Marshal(s.state)
	_ = os.MkdirAll(s.DataDir, 0o755)
	_ = writeAtomic(filepath.Join(s.DataDir, "state.json"), b)
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Service) addonsDir() string { return filepath.Join(s.Cfg.WowDir, "Interface", "AddOns") }

// AddonInstalled reports whether both addon folders are in the game folder.
func (s *Service) AddonInstalled() bool {
	for _, d := range []string{"RaidIQ/RaidIQ.toc", "RaidIQ_Results/RaidIQ_Results.toc"} {
		if _, err := os.Stat(filepath.Join(s.addonsDir(), d)); err != nil {
			return false
		}
	}
	return true
}

// InstallAddon copies the addon and the results folder into the game's AddOns
// folder. An existing Results.lua is kept.
func (s *Service) InstallAddon() error { return gamedir.InstallAddon(s.Cfg.WowDir) }

// writeResults regenerates Results.lua from the saved state.
// writeResults writes the results file. dataMu keeps the guild sync, which runs beside a simulation, from
// reading or writing the same data at the same moment.
func (s *Service) writeResults() error {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return s.writeResultsLocked()
}

func (s *Service) writeResultsLocked() error {
	dir := filepath.Join(s.addonsDir(), "RaidIQ_Results")
	if _, err := os.Stat(filepath.Join(dir, "RaidIQ_Results.toc")); err != nil {
		return fmt.Errorf("the addon is not installed in %s (use Install addon)", s.addonsDir())
	}
	chars := map[string]any{}
	for k, st := range s.state {
		if st.Entry != nil {
			chars[k] = st.Entry
		}
	}
	doc := map[string]any{
		"schema": 1, "generatedAt": time.Now().UTC().Format(time.RFC3339), "companionVersion": Version, "characters": chars,
	}
	// The engines built into this companion, so officers can compare every raider's results with their own build.
	built := map[string]any{}
	for id, rev := range map[string]string{"wowsims": wowsims.Version, "mythicsim": mythicsim.Rev} {
		if rev != "" && rev != "dev" {
			built[id] = rev
		}
	}
	if len(built) > 0 {
		doc["engineVersions"] = built
	}
	if g := s.guildTable(); g != nil {
		doc["guild"] = g
	}
	out, err := luasv.Write("RaidIQ_Results", doc)
	if err != nil {
		return err
	}
	head := "-- Written by the RaidIQ companion. Data only; do not edit. See docs/results-file.md.\n"
	return writeAtomic(filepath.Join(dir, "Results.lua"), append([]byte(head), out...))
}

// SavedVariablesFiles lists the addon's saved files of every account folder.
func (s *Service) SavedVariablesFiles() []string {
	m, _ := filepath.Glob(filepath.Join(s.Cfg.WowDir, "WTF", "Account", "*", "SavedVariables", "RaidIQ.lua"))
	return m
}

// Tick handles every saved file that changed since the last call. force
// handles them all again. It returns how many characters were simulated.
func (s *Service) Tick(ctx context.Context, force bool) (int, error) {
	if s.Cfg.WowDir == "" {
		s.status("Game folder not found. Set wowDir in config.json.")
		return 0, nil
	}
	done := 0
	var firstErr error
	for _, f := range s.SavedVariablesFiles() {
		st, err := os.Stat(f)
		if err != nil {
			continue
		}
		if !force && s.seen[f].Equal(st.ModTime()) {
			continue
		}
		// Let the game finish writing.
		if time.Since(st.ModTime()) < 2*time.Second {
			continue
		}
		n, err := s.handleFile(ctx, f)
		done += n
		if err != nil {
			if ctx.Err() != nil {
				return done, ctx.Err()
			}
			if s.Log != nil {
				s.Log("saved file not handled: %v", err)
			}
			if firstErr == nil {
				firstErr = err
			}
			continue // retried on the next tick
		}
		s.seen[f] = st.ModTime()
	}
	if err := s.guildSync(ctx, force); err != nil && firstErr == nil && ctx.Err() == nil {
		firstErr = err
	}
	return done, firstErr
}

func (s *Service) handleFile(ctx context.Context, path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	g, err := luasv.Parse(b)
	if err != nil {
		return 0, err
	}
	chars, _ := luasv.Get(g, "RaidIQDB", "characters").(luasv.Table)
	keys := make([]string, 0, len(chars))
	for k := range chars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	done := 0
	for _, key := range keys {
		rec := chars[key]
		js := luasv.Str(rec, "json")
		if js == "" {
			continue
		}
		s.watch, s.watchSuffix, s.watchLink = watchIDs(luasv.Get(rec, "watch")), watchSuffixes(luasv.Get(rec, "watchSuffix")), watchLinks(luasv.Get(rec, "watchLink"))
		s.hidden = watchIDs(luasv.Get(rec, "hidden"))
		s.snapHash = luasv.Str(rec, "contentHash")
		ran, err := s.handleCharacter(ctx, key, js, luasv.Str(rec, "gearHash"))
		if ran {
			done++
		}
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

func (s *Service) fingerprint(snap *snapshot.Snapshot) string {
	prof := snap.ActiveProfile()
	pre := s.presetFor(wowsims.SpecKey(snap.Character.Class.File, prof.Spec))
	var owned []string
	for id := range ownedIDs(snap) {
		owned = append(owned, fmt.Sprint(id))
	}
	sort.Strings(owned)
	// The playstyle and pet change the simulation, so they are part of what a result stands for. Left out when
	// nothing is chosen, so results from before the picker stay valid.
	prefs := ""
	if p := snap.Prefs(); p != (snapshot.Preferences{}) {
		prefs = fmt.Sprintf("prefs:%s:%s:%v", p.Playstyle, p.Pet, p.PetSacrificed)
	}
	parts := []string{Version, "setbreak1", fmt.Sprint(s.watch), prof.Loadout().Hash(), prof.Spec, prof.Talents.String + prefs, strings.Join(owned, ","),
		s.ws.Version(), pre.ID, fmt.Sprint(pre.Seed, pre.Iterations, s.Cfg.MinIlvl, s.Cfg.CrossCheck), strings.Join(s.Cfg.Zones, ";")}
	if len(s.hidden) > 0 {
		parts = append(parts, "hide:"+fmt.Sprint(s.hidden))
	}
	if k := s.suffixKey(snap); k != "" {
		parts = append(parts, "affix:"+k) // left out when there is none, so earlier results stay valid
	}
	if s.crossCheck() {
		parts = append(parts, s.ms.Version())
	}
	h := sha1.Sum([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(h[:])
}

func (s *Service) crossCheck() bool {
	if !s.Cfg.CrossCheck {
		return false
	}
	_, err := os.Stat(s.ms.Binary)
	return err == nil
}

func ownedIDs(snap *snapshot.Snapshot) map[int32]bool {
	out := map[int32]bool{}
	if snap.Inventory != nil {
		for _, it := range snap.Inventory.Bags {
			out[it.ItemID] = true
		}
		for _, it := range snap.Inventory.Bank {
			out[it.ItemID] = true
		}
	}
	return out
}

// suffixes is the random affix of each item the character holds or added by hand: item id -> affix id. Of two
// copies with different affixes the first in the bags counts; an added item's own affix wins over both.
func (s *Service) suffixes(snap *snapshot.Snapshot) map[int32]int32 {
	out := map[int32]int32{}
	if snap.Inventory != nil {
		for _, list := range [][]snapshot.Item{snap.Inventory.Bags, snap.Inventory.Bank} {
			for _, it := range list {
				if out[it.ItemID] == 0 {
					if sid := s.affixOf(it); sid != 0 {
						out[it.ItemID] = sid
					}
				}
			}
		}
	}
	for _, id := range s.watch {
		// The link the player added, when the addon kept it; else the number it read from that link.
		if sid := s.affixOf(snapshot.Item{ItemID: id, SuffixID: s.watchSuffix[id], ItemString: s.watchLink[id]}); sid != 0 {
			out[id] = sid
		}
	}
	return out
}

// affixOf is the random affix an item's link names, as the game data knows it, or 0. The link holds several
// numbers; the affix is the one the game data lists for that item.
func (s *Service) affixOf(it snapshot.Item) int32 {
	item := s.db.Item(it.ItemID)
	if item == nil || len(item.RandomSuffixOptions) == 0 {
		return 0
	}
	for _, id := range it.AffixIDs() {
		if sid, _ := s.db.Suffix(item, id); sid != 0 {
			return sid
		}
	}
	return 0
}

// resolveAffixes gives every worn item its random affix in the form the engines take. The addon may have read
// none from the link, or a number that is not the affix.
func (s *Service) resolveAffixes(snap *snapshot.Snapshot) {
	for i := range snap.Profiles {
		for slot, it := range snap.Profiles[i].Equipment {
			if sid := s.affixOf(it); sid != 0 && sid != it.SuffixID {
				it.SuffixID = sid
				snap.Profiles[i].Equipment[slot] = it
			}
		}
	}
}

// suffixKey is suffixes as text, for the fingerprint: a changed affix is a new simulation.
func (s *Service) suffixKey(snap *snapshot.Snapshot) string {
	m := s.suffixes(snap)
	parts := make([]string, 0, len(m))
	for id, suffix := range m {
		parts = append(parts, fmt.Sprintf("%d:%d", id, suffix))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func (s *Service) candidates(snap *snapshot.Snapshot) ([]int32, error) {
	seen := map[int32]bool{}
	var ids []int32
	add := func(id int32) {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, z := range s.Cfg.Zones {
		zid := s.db.ZoneID(z)
		if zid == 0 {
			return nil, fmt.Errorf("no zone named %q in the game data", z)
		}
		s.db.Items(func(it *gamedata.Item) {
			if int(s.db.Ilvl(it)) < s.Cfg.MinIlvl {
				return
			}
			for _, src := range s.db.Sources(it) {
				if src.ZoneID == zid {
					add(it.Id)
					return
				}
			}
		})
	}
	// Items the character already owns, when the game data knows them as equipment.
	var owned []int32
	for id := range ownedIDs(snap) {
		if it := s.db.Item(id); it != nil && len(gamedata.SlotsFor(it)) > 0 {
			owned = append(owned, id)
		}
	}
	sort.Slice(owned, func(i, j int) bool { return owned[i] < owned[j] })
	for _, id := range owned {
		add(id)
	}
	// Items the player took off their list are left out, whether a raid drops them or the bags hold them.
	if len(s.hidden) > 0 {
		kept := ids[:0]
		for _, id := range ids {
			if !slices.Contains(s.hidden, id) {
				kept = append(kept, id)
			}
		}
		ids, seen = kept, map[int32]bool{}
		for _, id := range ids {
			seen[id] = true
		}
	}
	// Items the player added by hand. An unknown one is passed on too, so the run reports why it was skipped.
	for _, id := range s.watch {
		add(id)
	}
	return ids, nil
}

// throttle applies the pause switch and the game-running rule before each simulation.
func (s *Service) throttle(ctx context.Context) {
	for {
		s.mu.Lock()
		if s.GameRunning != nil && time.Since(s.lastGame) > 3*time.Second {
			s.gameNow, s.lastGame = s.GameRunning(), time.Now()
		}
		game, paused := s.gameNow, s.paused
		s.mu.Unlock()
		hold := paused || (game && s.Cfg.WhileGameRuns == "wait")
		if !hold {
			n := s.Cfg.ThreadsIdle
			if game {
				n = s.Cfg.ThreadsGame
			}
			runtime.GOMAXPROCS(max(1, n))
			return
		}
		if paused {
			s.status("Paused")
		} else {
			s.status("Waiting for the game to close")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (s *Service) handleCharacter(ctx context.Context, key, js, gearHash string) (bool, error) {
	defer func() {
		if s.Progress != nil {
			s.Progress(-1)
		}
	}()
	snap, err := snapshot.Parse([]byte(js))
	if err != nil {
		s.setEntry(key, "", map[string]any{"status": "error", "statusText": "The snapshot could not be read: " + err.Error(), "computedAt": now(), "items": []any{}})
		return false, s.writeResults()
	}
	s.resolveAffixes(snap)
	who := snap.Character.Name + "-" + snap.Character.Realm
	fp := s.fingerprint(snap)
	if st := s.state[key]; st != nil && st.Fingerprint == fp && st.Entry != nil && st.Entry["status"] != "partial" {
		// Same simulation inputs: only tell the addon which snapshot these results now stand for.
		same := func(k, v string) bool { cur, _ := st.Entry[k].(string); return cur == v }
		if (gearHash != "" && !same("gearHash", gearHash)) || (s.snapHash != "" && (!same("snapshotHash", s.snapHash) || !same("watchKey", s.watchKey()))) {
			s.dataMu.Lock()
			if gearHash != "" {
				st.Entry["gearHash"] = gearHash
			}
			if s.snapHash != "" {
				st.Entry["snapshotHash"], st.Entry["watchKey"] = s.snapHash, s.watchKey()
			}
			s.dataMu.Unlock()
			s.saveState()
			return false, s.writeResults()
		}
		return false, nil
	}
	if s.holdSims {
		return false, nil // only looking; a run starts when the user asks
	}
	prof := snap.ActiveProfile()
	base := map[string]any{"name": snap.Character.Name, "realm": snap.Character.Realm, "snapshotAt": snap.SnapshotAt, "gearHash": gearHash, "snapshotHash": s.snapHash, "watchKey": s.watchKey(), "preset": s.presetFor(wowsims.SpecKey(snap.Character.Class.File, snap.ActiveProfile().Spec)).Name,
		"class": snap.Character.Class.File, "spec": snap.ActiveProfile().Spec}
	specKey := wowsims.SpecKey(snap.Character.Class.File, prof.Spec)
	// What the player chose, in words, so the results say how they were simulated.
	if style, _ := s.ws.Playstyles.Resolve(specKey, snap.Prefs().Playstyle); style.Label != "" {
		base["playstyle"] = style.Label
	}
	if p := snap.Prefs(); p.Pet != "" {
		pet := p.Pet
		if known, ok := s.ws.Playstyles.Pet(snap.Character.Class.File, p.Pet); ok {
			pet = known.Label
		}
		if p.PetSacrificed {
			pet += " (sacrificed)"
		}
		base["pet"] = pet
	}
	if !s.ws.Supports(specKey) {
		e := clone(base)
		e["status"], e["computedAt"], e["items"] = "unsupported", now(), []any{}
		e["statusText"] = unsupportedText(snap.Character.Class.File, prof.Spec)
		s.setEntry(key, fp, e)
		return false, s.writeResults()
	}
	ids, err := s.candidates(snap)
	if err != nil {
		return false, err
	}
	pub := s.publishedLists(ctx, snap.Character.Class.File, prof.Spec, specKey)
	owned := ownedIDs(snap)
	run := func(label string, engines []engine.Engine, cands []int32) (*recommend.Report, error) {
		start := time.Now()
		last := time.Time{}
		rep, err := recommend.Run(ctx, recommend.Input{Snapshot: snap, Preset: s.presetFor(specKey), DB: s.db, Candidates: cands, Suffixes: s.suffixes(snap), Published: pub, Engines: engines,
			Progress: func(done, total int, name string) {
				s.throttle(ctx)
				if time.Since(last) > time.Second {
					last = time.Now()
					if s.Status != nil {
						pct := 0
						if total > 0 {
							pct = (done - 1) * 100 / total
						}
						s.Status(fmt.Sprintf("%s: %s, %d%% (item %d of %d)%s", who, label, pct, done, total, timeLeft(time.Since(start), done-1, total)))
						if s.Progress != nil {
							s.Progress(pct)
						}
					}
				}
			}})
		s.sims.save()
		if hits, misses := s.sims.counts(); s.Log != nil && err == nil {
			s.Log("%s: %s: %d simulations run, %d reused from earlier runs", who, label, misses, hits)
		}
		if s.Log != nil && err == nil {
			s.Log("%s: %s finished, %d candidates in %s", who, label, len(cands), time.Since(start).Round(time.Second))
		}
		return rep, err
	}

	s.throttle(ctx)
	cross := s.crossCheck()
	rep1, err := run(passLabel(1, s.crossCheck(), "simulating"), []engine.Engine{s.cached(s.ws)}, ids)
	if err != nil {
		return false, err
	}
	e := s.entry(base, rep1, nil, owned)
	if cross {
		e["status"], e["statusText"] = "partial", "WoWSims has finished. The MythicSim cross-check is still running; reload again later for confirmed verdicts."
	} else {
		e["status"], e["statusText"] = "complete", "Single engine: the MythicSim engine is not installed, so nothing is cross-checked."
	}
	s.setEntry(key, fp, e)
	if err := s.writeResults(); err != nil {
		return true, err
	}
	if !cross {
		s.notify(who+": results ready", "Type /reload in game, then open /raidiq upgrades.")
		s.status("%s: results ready. Type /reload in game.", who)
		return true, nil
	}
	s.status("%s: first results ready (/reload). Cross-checking...", who)
	s.notify(who+": first results ready", "Type /reload in game to see them. The cross-check is still running.")

	var subset []int32
	for _, r := range rep1.Recommendations {
		if r.Direction != "downgrade" {
			subset = append(subset, r.ItemID)
		}
	}
	var rep2 *recommend.Report
	if len(subset) > 0 {
		if rep2, err = run(passLabel(2, true, "cross-checking"), []engine.Engine{s.cached(s.ws), s.cached(s.ms)}, subset); err != nil {
			return true, err
		}
	}
	e = s.entry(base, rep1, rep2, owned)
	e["status"] = "complete"
	e["statusText"] = fmt.Sprintf("%d items that were not clear downgrades in WoWSims were cross-checked in MythicSim. Clear downgrades were simulated in WoWSims only.", len(subset))
	s.setEntry(key, fp, e)
	if err := s.writeResults(); err != nil {
		return true, err
	}
	s.status("%s: results ready. Type /reload in game.", who)
	s.notify(who+": results ready", "Type /reload in game, then open /raidiq upgrades.")
	return true, nil
}

func (s *Service) setEntry(key, fp string, e map[string]any) {
	s.pendingDirty = true
	// Through JSON, so the saved state and the written file hold the same shapes.
	b, _ := json.Marshal(e)
	var norm map[string]any
	_ = json.Unmarshal(b, &norm)
	s.dataMu.Lock()
	s.state[key] = &charState{Fingerprint: fp, Entry: norm}
	s.dataMu.Unlock()
	s.saveState()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func clone(m map[string]any) map[string]any {
	out := make(map[string]any, len(m)+8)
	for k, v := range m {
		out[k] = v
	}
	return out
}

var verdictText = map[string]string{
	recommend.ConfirmedUpgrade: "Confirmed upgrade", recommend.ConfirmedDowngrade: "Confirmed downgrade", recommend.Negligible: "Negligible difference",
	recommend.Conflicting: "Engines disagree", recommend.InsufficientConfidence: "Not enough confidence", recommend.UnsupportedMechanic: "Unsupported mechanic",
	recommend.SingleEngine: "Single engine only", recommend.NotSimulated: "Not simulated",
}

var classText = map[string]string{
	recommend.ClassPersonalBis: "Personal BiS", recommend.ClassPublishedBis: "Published BiS candidate", recommend.ClassNearBis: "Near-BiS",
	recommend.ClassTemporary: "Temporary upgrade", recommend.ClassFutureSet: "Future set progression", recommend.ClassDowngrade: "Current downgrade",
	recommend.ClassOwned: "Already owned", recommend.ClassNotEvaluated: "Not yet evaluated", recommend.ClassImmediate: "Immediate upgrade",
}

var engineNames = map[string]string{"wowsims": "WoWSims", "mythicsim": "MythicSim"}

// entry builds the character entry of docs/results-file.md. rep2, when
// given, holds the dual-engine results that replace rep1's for its items.
func (s *Service) entry(base map[string]any, rep1, rep2 *recommend.Report, owned map[int32]bool) map[string]any {
	e := clone(base)
	e["computedAt"] = now()
	final := rep1
	recs := map[int32]recommend.Recommendation{}
	var order []int32
	for _, r := range rep1.Recommendations {
		recs[r.ItemID] = r
		order = append(order, r.ItemID)
	}
	if rep2 != nil {
		final = rep2
		for _, r := range rep2.Recommendations {
			recs[r.ItemID] = r
		}
	}
	var engines []any
	for _, b := range final.Baselines {
		engines = append(engines, map[string]any{"id": b.Engine, "name": engineNames[b.Engine], "version": b.EngineVersion,
			"baselineDps": round(b.DPS, 2), "stdErr": round(b.StdErr, 2), "iterations": b.Iterations})
	}
	e["engines"] = engines
	var worn []any
	for _, st := range rep1.WornSets {
		line := fmt.Sprintf("%s: %d pieces", st.Name, st.Pieces)
		if len(st.Active) > 0 {
			var a []string
			for _, n := range st.Active {
				a = append(a, fmt.Sprint(n))
			}
			line += " (bonuses active at " + strings.Join(a, ", ") + ")"
		}
		worn = append(worn, line)
	}
	e["sets"] = worn

	mean := func(r recommend.Recommendation) float64 {
		sum, n := 0.0, 0
		for _, o := range r.Engines {
			if o.Status == "ok" {
				sum += o.DeltaPct
				n++
			}
		}
		if n == 0 {
			return -1e9
		}
		return sum / float64(n)
	}
	sort.SliceStable(order, func(i, j int) bool { return mean(recs[order[i]]) > mean(recs[order[j]]) })
	items := []any{}
	for _, id := range order {
		r := recs[id]
		it := map[string]any{"itemId": r.ItemID, "name": r.Name, "slot": r.Slot, "verdict": r.Verdict, "verdictText": verdictText[r.Verdict],
			"direction": r.Direction, "explanation": r.Explanation}
		if r.Replaces != nil {
			it["replaces"], it["replacesId"] = r.Replaces.Name, r.Replaces.ItemID
		}
		pct, se, dps := map[string]any{}, map[string]any{}, map[string]any{}
		for _, o := range r.Engines {
			if o.Status == "ok" {
				pct[o.Engine], se[o.Engine], dps[o.Engine] = round(o.DeltaPct, 2), round(o.StdErrPct, 2), round(o.DeltaDPS, 1)
			}
		}
		it["pct"], it["err"], it["dps"] = pct, se, dps
		var cls []any
		for _, c := range r.Classifications {
			if t := classText[c]; t != "" {
				cls = append(cls, t)
			}
		}
		if owned[r.ItemID] {
			it["owned"] = true
		}
		if slices.Contains(s.watch, r.ItemID) {
			it["custom"] = true
			cls = append(cls, "Added by you")
		}
		it["classes"] = cls
		var clsIDs []any
		for _, c := range r.Classifications {
			clsIDs = append(clsIDs, c)
		}
		it["classIds"] = clsIDs
		if r.Ilvl > 0 {
			it["itemLevel"] = r.Ilvl
		}
		if r.EnchantNote != "" {
			it["enchantNote"] = r.EnchantNote
		}
		if dbit := s.db.Item(r.ItemID); dbit != nil {
			seenZone := map[string]bool{}
			var zones []any
			for _, src := range s.db.Sources(dbit) {
				if src.Zone != "" && !seenZone[src.Zone] {
					seenZone[src.Zone] = true
					zones = append(zones, src.Zone)
				}
			}
			if len(zones) > 0 {
				it["zones"] = zones
			}
		}
		if t := recommend.SetText(r); t != "" {
			it["setChange"] = t
		}
		if sb := r.SetBreak; sb != nil {
			it["setBreak"] = map[string]any{"engine": engineNames[sb.Engine], "costPct": round(sb.CostPct, 2), "itemAlonePct": round(sb.ItemAlonePct, 2),
				"stdErrPct": round(sb.StdErrPct, 2), "iterations": int(sb.Iterations)}
		}
		if len(r.Sources) > 0 {
			it["source"] = strings.Join(r.Sources, "; ")
		}
		items = append(items, it)
	}
	e["items"] = items
	// Added items that could not be simulated, each with the reason. Never a made-up figure.
	var missing []any
	for _, id := range s.watch {
		for _, sk := range rep1.Skipped {
			if sk.ItemID == id && sk.Reason != "already worn" {
				missing = append(missing, map[string]any{"itemId": id, "name": sk.Name, "reason": sk.Reason})
			}
		}
	}
	if missing != nil {
		e["customNotSimulated"] = missing
	}
	if b := final.BestEvaluated; b != nil {
		var ch []any
		for _, c := range b.Changes {
			ch = append(ch, map[string]any{"slot": c.Slot, "from": c.From.Name, "to": c.To.Name, "toId": c.To.ItemID})
		}
		note := b.Note
		pct := map[string]any{}
		for _, o := range b.Engines {
			if o.Status == "ok" {
				pct[o.Engine] = round(o.DeltaPct, 2)
			} else {
				note += " " + engineNames[o.Engine] + " gave no figure for this combination: " + plainReason(o.Detail) + "."
			}
		}
		e["best"] = map[string]any{"changes": ch, "pct": pct, "note": note}
	}
	e["skippedCount"] = len(rep1.Skipped)
	e["notes"] = []any{
		"Each percentage is against that engine's own baseline. The two engines share ancestry, so agreement is strong evidence, not proof.",
		"Each item was simulated alone in place of the worn item, with the worn enchant carried over where it fits.",
	}
	return e
}

func round(f float64, places int) float64 {
	p := 1.0
	for i := 0; i < places; i++ {
		p *= 10
	}
	if f < 0 {
		return float64(int64(f*p-0.5)) / p
	}
	return float64(int64(f*p+0.5)) / p
}

// plainReason turns an engine's refusal detail into words a player can read.
func plainReason(detail string) string {
	if strings.Contains(detail, "unknown_item") {
		return "its game data does not contain one of the items"
	}
	if i := strings.IndexByte(detail, '{'); i >= 0 {
		detail = detail[:i]
	}
	detail = strings.TrimRight(strings.TrimSpace(detail), ":. ")
	if detail == "" {
		return "the engine refused it without a reason"
	}
	return detail
}

// ExtractPresets writes the presets built into the program under dir/presets,
// replacing what is there, so the program needs no files beside it.
func ExtractPresets(dir string) error {
	return fs.WalkDir(presets.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == "." {
			return err
		}
		dst := filepath.Join(dir, "presets", filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := presets.Files.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
}

// MythicSimAvailable reports whether the second engine was found.
func (s *Service) MythicSimAvailable() bool {
	_, err := os.Stat(s.mythicBinary())
	return err == nil
}

// ResultsWrittenAt is when the results file in the game folder last changed, if it holds results.
func (s *Service) ResultsWrittenAt() (time.Time, bool) {
	st, err := os.Stat(filepath.Join(s.addonsDir(), "RaidIQ_Results", "Results.lua"))
	if err != nil || st.Size() < 200 {
		return time.Time{}, false
	}
	return st.ModTime(), true
}

func passLabel(n int, two bool, what string) string {
	if !two {
		return what
	}
	return fmt.Sprintf("pass %d of 2 (%s)", n, what)
}

func (s *Service) notify(title, text string) {
	if s.Notify != nil && s.Cfg.Notify {
		s.Notify(title, text)
	}
}

// timeLeft estimates the rest of a pass from its pace so far. It says
// nothing until a few items are done, because the first ones include the
// baselines and would give a wild figure.
func timeLeft(elapsed time.Duration, finished, total int) string {
	if finished < 3 || total <= finished {
		return ""
	}
	left := time.Duration(float64(elapsed) / float64(finished) * float64(total-finished))
	switch {
	case left < 50*time.Second:
		return ", under a minute left"
	case left < 90*time.Second:
		return ", about 1 minute left"
	default:
		return fmt.Sprintf(", about %d minutes left", int(left.Minutes()+0.5))
	}
}

// watchSuffixes reads the random affix the player's link had for an added item: item id -> affix id.
func watchSuffixes(v any) map[int32]int32 {
	t, _ := v.(luasv.Table)
	out := map[int32]int32{}
	for k, x := range t {
		id, err := strconv.Atoi(k)
		f, ok := x.(float64)
		if err == nil && ok && id > 0 && id < 1e7 && f != 0 && f > -1e7 && f < 1e7 && len(out) < 200 {
			out[int32(id)] = int32(f)
		}
	}
	return out
}

// watchLinks reads the link each added item was added with: item id -> "item:14330::::::::60:1486::1:1:12761".
func watchLinks(v any) map[int32]string {
	t, _ := v.(luasv.Table)
	out := map[int32]string{}
	for k, x := range t {
		id, err := strconv.Atoi(k)
		link, ok := x.(string)
		if err == nil && ok && id > 0 && id < 1e7 && len(link) < 400 && strings.HasPrefix(link, "item:") && len(out) < 200 {
			out[int32(id)] = link
		}
	}
	return out
}

// watchIDs reads the list of item ids the player added in the addon.
func watchIDs(v any) []int32 {
	t, _ := v.(luasv.Table)
	var ids []int32
	for _, x := range t {
		if f, ok := x.(float64); ok && f > 0 && f < 1e7 && f == float64(int32(f)) {
			ids = append(ids, int32(f))
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if len(ids) > 200 {
		ids = ids[:200]
	}
	return ids
}

// presetFor returns the fight settings for a spec. A spec may have its own file under presets/encounters/by-spec
// (Retribution has: judgements kept up by others, and its seal-twisting rotation). Without one, the configured
// preset applies when it overrides nothing class-specific; otherwise the plain raid boss preset does, so one
// class's debuffs and rotation choices never leak into another's simulation.
func (s *Service) presetFor(specKey string) *preset.Preset {
	s.preMu.Lock()
	defer s.preMu.Unlock()
	if p, ok := s.preBySpec[specKey]; ok {
		return p
	}
	if s.preBySpec == nil {
		s.preBySpec = map[string]*preset.Preset{}
	}
	p, err := preset.Load(filepath.Join(s.Root, "presets", "encounters", "by-spec", specKey+".json"))
	if err != nil {
		p = s.pre
		if len(p.Debuffs) > 0 || len(p.RotationVariables) > 0 || p.MythicSimRotation != "" {
			if g, err := preset.Load(filepath.Join(s.Root, "presets", "encounters", "raid-st-4min.json")); err == nil {
				p = g
			}
		}
	}
	s.preBySpec[specKey] = p
	return p
}

// unsupportedText says why a spec is not simulated. Damage is the only thing simulated so far, so a healer or a
// tank is told that plainly instead of being told to wait for settings.
func unsupportedText(classFile, spec string) string {
	name := strings.ReplaceAll(spec, "_", " ") + " " + strings.ToLower(classFile)
	switch {
	case spec == "":
		return "RaidIQ could not tell this character's spec from its talents."
	case spec == "restoration" || spec == "holy" || spec == "holy_disc":
		return "RaidIQ simulates damage only so far: a healer (" + name + ") is not simulated."
	case spec == "protection" || spec == "feral_bear":
		return "RaidIQ simulates damage only so far: a tank (" + name + ") is not simulated."
	}
	return "RaidIQ has no simulation settings for " + name + " yet."
}
