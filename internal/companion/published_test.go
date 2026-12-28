package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"raidiq/internal/published"
)

// Tests never read the real sites: by default both sources refuse at once.
func init() {
	PublishedSources = func() published.Sources {
		s := published.Default(nil)
		s.GitHubAPI, s.MythicSim = "http://127.0.0.1:1", "http://127.0.0.1:1"
		return s
	}
}

func TestPublishedListsAreFetchedPerSpecAndKept(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		switch {
		case r.URL.Path == "/wow-forever/bis":
			fmt.Fprint(w, `<a href="/wow-forever/bis/fire-mage">x</a><a href="/wow-forever/bis/retribution-paladin">y</a>`)
		case r.URL.Path == "/wow-forever/bis/fire-mage":
			fmt.Fprint(w, `<script type="application/ld+json">{"@type":"ItemList","name":"Fire Mage Tier 1 raid best in slot, WoW Forever","itemListElement":[{"url":"https://www.wowhead.com/forever/item=111"},{"url":"https://www.wowhead.com/forever/item=222"}]}</script>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := PublishedSources
	defer func() { PublishedSources = old }()
	PublishedSources = func() published.Sources {
		s := published.Default(nil)
		s.GitHubAPI, s.MythicSim = srv.URL, srv.URL
		return s
	}
	publishedMu.Lock()
	delete(publishedTried, "fire_mage")
	publishedMu.Unlock()

	s := &Service{Root: t.TempDir()}
	pub := s.publishedLists(context.Background(), "MAGE", "fire", "fire_mage")
	if pub == nil || len(pub.Lists) != 1 || fmt.Sprint(pub.Lists[0].Items) != "[111 222]" || !strings.Contains(pub.Lists[0].Label, "Fire Mage Tier 1") {
		t.Fatalf("lists: %+v", pub)
	}
	// The kept copy answers the next run without asking again.
	before := asked
	if pub := s.publishedLists(context.Background(), "MAGE", "fire", "fire_mage"); pub == nil || asked != before {
		t.Fatalf("second read asked the sources again (%d -> %d)", before, asked)
	}
	b, _ := os.ReadFile(s.publishedPath("fire_mage"))
	var doc published.Doc
	if json.Unmarshal(b, &doc) != nil || len(doc.Problems) == 0 || !strings.Contains(doc.Problems[0], "WoWSims") {
		t.Errorf("the kept file should say WoWSims gave nothing: %s", b)
	}
}
