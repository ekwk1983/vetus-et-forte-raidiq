package companion

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/siml"

	"raidiq/internal/published"
	"raidiq/internal/recommend"
)

// Published best-in-slot lists are read from the two engine projects by the
// companion itself, per class and spec, and kept under <data>/published. A
// new list therefore needs no new RaidIQ build. The lists built into the
// program are only the fallback for a machine that is offline.

const publishedMaxAge = 24 * time.Hour

var (
	publishedMu    sync.Mutex
	publishedSpecs = map[string][2]string{} // spec key -> class file, spec: the characters seen
	publishedTried = map[string]time.Time{}
)

// PublishedSources can be replaced by tests.
var PublishedSources = func() published.Sources {
	var byName func(string) (int32, bool)
	if names, err := siml.DefaultNames(); err == nil {
		byName = names.Item
	}
	return published.Default(byName)
}

func (s *Service) publishedPath(specKey string) string {
	return filepath.Join(s.Root, "published", specKey+".json")
}

// publishedLists returns the lists for a spec: the fetched copy, else the built-in one, else nil. With no fetched
// copy yet it reads the sources once, so a character's first results already carry the lists.
func (s *Service) publishedLists(ctx context.Context, classFile, spec, specKey string) *recommend.Published {
	publishedMu.Lock()
	publishedSpecs[specKey] = [2]string{classFile, spec}
	publishedMu.Unlock()
	if _, err := os.Stat(s.publishedPath(specKey)); err != nil {
		s.fetchPublished(ctx, classFile, spec, specKey)
	}
	for _, p := range []string{s.publishedPath(specKey), filepath.Join(s.Root, "presets", "published-bis", specKey+".json")} {
		if b, err := os.ReadFile(p); err == nil {
			pub := &recommend.Published{}
			if json.Unmarshal(b, pub) == nil && len(pub.Lists) > 0 {
				return pub
			}
		}
	}
	return nil
}

func (s *Service) fetchPublished(ctx context.Context, classFile, spec, specKey string) {
	publishedMu.Lock()
	if time.Since(publishedTried[specKey]) < 30*time.Minute {
		publishedMu.Unlock()
		return // a source that was down a moment ago is not asked again at once
	}
	publishedTried[specKey] = time.Now()
	publishedMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	doc, err := PublishedSources().Fetch(ctx, classFile, spec)
	if err != nil {
		s.note("published lists for %s: %v", specKey, err)
		return
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.MkdirAll(filepath.Dir(s.publishedPath(specKey)), 0o755); err == nil {
		err = writeAtomic(s.publishedPath(specKey), b)
		if err != nil {
			s.note("published lists for %s: %v", specKey, err)
			return
		}
	}
	s.note("published lists for %s: %d lists read (%s)%s", specKey, len(doc.Lists), doc.SourceRevision, problems(doc.Problems))
}

func problems(p []string) string {
	if len(p) == 0 {
		return ""
	}
	return "; " + strings.Join(p, "; ")
}

// RefreshPublished reads the lists again for every character seen, once a day. It runs beside the simulations.
func (s *Service) RefreshPublished(ctx context.Context) {
	publishedMu.Lock()
	specs := map[string][2]string{}
	for k, v := range publishedSpecs {
		specs[k] = v
	}
	publishedMu.Unlock()
	for key, cs := range specs {
		if st, err := os.Stat(s.publishedPath(key)); err == nil && time.Since(st.ModTime()) < publishedMaxAge {
			continue
		}
		s.fetchPublished(ctx, cs[0], cs[1], key)
	}
}

func (s *Service) note(f string, a ...any) {
	if s.Log != nil {
		s.Log(f, a...)
	}
}
