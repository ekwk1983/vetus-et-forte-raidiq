package companion

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"raidiq/internal/engine"
	"raidiq/internal/snapshot"
)

// simCache remembers finished simulations, so that a run after a small
// change (an item looted or sold, a new item on the list) only simulates
// what is new. A result is reused only for an identical question: same
// engine and versions, character, talents, professions, gear, preset, seed
// and iteration count. Engines are deterministic for a fixed seed, so the
// reused figure is the figure a new run would give.
type simCache struct {
	mu      sync.Mutex
	path    string
	m       map[string]cachedSim
	dirty   int
	hits    int
	misses  int
	loaded  bool
	maxSize int
}

type cachedSim struct {
	Result      *engine.Result `json:"result,omitempty"`
	Unsupported string         `json:"unsupported,omitempty"`
}

func newSimCache(dataDir string) *simCache {
	return &simCache{path: filepath.Join(dataDir, "simcache.json"), m: map[string]cachedSim{}, maxSize: 40000}
}

func (c *simCache) load() {
	if c.loaded {
		return
	}
	c.loaded = true
	if b, err := os.ReadFile(c.path); err == nil {
		_ = json.Unmarshal(b, &c.m)
	}
	if c.m == nil {
		c.m = map[string]cachedSim{}
	}
}

func (c *simCache) save() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dirty == 0 {
		return
	}
	b, _ := json.Marshal(c.m)
	_ = os.MkdirAll(filepath.Dir(c.path), 0o755)
	if writeAtomic(c.path, b) == nil {
		c.dirty = 0
	}
}

// counts returns and resets how many simulations were reused and run.
func (c *simCache) counts() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hits, misses = c.hits, c.misses
	c.hits, c.misses = 0, 0
	return
}

func simKey(e engine.Engine, req engine.Request, kind string) string {
	s := req.Snapshot
	prof := s.ActiveProfile()
	parts := []any{
		e.ID(), e.Version(), e.GameDataVersion(), kind,
		s.Character.Class.File, s.Character.Race.Name, s.Character.Level, prof.Spec, prof.Talents.String, s.Professions,
		req.Loadout, req.Preset, req.Iterations,
	}
	// A chosen playstyle or pet is a different simulation. Nothing chosen adds nothing, so earlier results stay usable.
	if p := s.Prefs(); p != (snapshot.Preferences{}) {
		parts = append(parts, p)
	}
	b, _ := json.Marshal(parts)
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

func (c *simCache) do(key string, run func() (*engine.Result, error)) (*engine.Result, error) {
	c.mu.Lock()
	c.load()
	if v, ok := c.m[key]; ok {
		c.hits++
		c.mu.Unlock()
		if v.Unsupported != "" {
			return nil, &engine.UnsupportedError{Reason: v.Unsupported}
		}
		r := *v.Result
		return &r, nil
	}
	c.misses++
	c.mu.Unlock()

	r, err := run()
	var un *engine.UnsupportedError
	switch {
	case err == nil && r != nil:
		c.put(key, cachedSim{Result: r})
	case errors.As(err, &un):
		// A refusal (for example an item the engine has no data for) is as repeatable as a result.
		c.put(key, cachedSim{Unsupported: un.Reason})
	}
	return r, err
}

func (c *simCache) put(key string, v cachedSim) {
	c.mu.Lock()
	if len(c.m) >= c.maxSize {
		c.m = map[string]cachedSim{} // old gear, old engines: start again rather than grow without end
	}
	c.m[key] = v
	c.dirty++
	save := c.dirty >= 100
	c.mu.Unlock()
	if save {
		c.save()
	}
}

// cachedEngine answers from the cache when it can.
type cachedEngine struct {
	engine.Engine
	c *simCache
}

func (e cachedEngine) Simulate(ctx context.Context, req engine.Request) (*engine.Result, error) {
	return e.c.do(simKey(e.Engine, req, "sim"), func() (*engine.Result, error) { return e.Engine.Simulate(ctx, req) })
}

type setlessEngine interface {
	engine.Engine
	SimulateSetless(ctx context.Context, req engine.Request, slot string) (*engine.Result, error)
}

// cachedSetlessEngine is cachedEngine for an engine that can also price a set bonus.
type cachedSetlessEngine struct {
	cachedEngine
	inner setlessEngine
}

func (e cachedSetlessEngine) SimulateSetless(ctx context.Context, req engine.Request, slot string) (*engine.Result, error) {
	return e.c.do(simKey(e.inner, req, "setless:"+slot), func() (*engine.Result, error) { return e.inner.SimulateSetless(ctx, req, slot) })
}

func (s *Service) cached(e engine.Engine) engine.Engine {
	if s.sims == nil {
		s.sims = newSimCache(s.DataDir)
	}
	if sl, ok := e.(setlessEngine); ok {
		return cachedSetlessEngine{cachedEngine{e, s.sims}, sl}
	}
	return cachedEngine{e, s.sims}
}
