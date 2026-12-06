package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// The chart is judged by bookcraft's own checker, not by this file. These tests
// are the fast guard: they replicate the five rules internal/flow/Check enforces,
// so a broken mapping fails here in a second instead of in another repository.
// The proof stays the external run, and its result is pinned in the last test.

var chartKinds = map[string]bool{
	KindScene: true, KindEncounter: true, KindDecision: true,
	KindReveal: true, KindDowntime: true, KindHub: true,
}

func TestTheChartFollowsTheFlowchartSchema(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			chart, err := BuildChart(db)
			if err != nil {
				t.Fatal(err)
			}
			if chart.WorkKind == "" {
				t.Error("work_kind is required by 5.16")
			}
			if len(chart.Nodes) != len(db.Conflicts) {
				t.Errorf("%d nodes for %d cards", len(chart.Nodes), len(db.Conflicts))
			}
			if len(chart.EntryNodes) == 0 || len(chart.ExitNodes) == 0 {
				t.Fatalf("entry %d, exit %d: 5.16 wants at least one of each", len(chart.EntryNodes), len(chart.ExitNodes))
			}
			known := map[string]bool{}
			for _, n := range chart.Nodes {
				if known[n.ID] {
					t.Errorf("node %q twice", n.ID)
				}
				known[n.ID] = true
				if !chartKinds[n.Kind] {
					t.Errorf("node %q has kind %q, which 5.16 does not allow", n.ID, n.Kind)
				}
				if n.Title == "" {
					t.Errorf("node %q has no title", n.ID)
				}
			}
			for _, id := range append(append([]string{}, chart.EntryNodes...), chart.ExitNodes...) {
				if !known[id] {
					t.Errorf("entry or exit %q is no node", id)
				}
			}
			for _, e := range chart.Edges {
				if !known[e.From] || !known[e.To] {
					t.Errorf("edge %s -> %s names an unknown node", e.From, e.To)
				}
				if e.Condition == "" && !e.Unconditional {
					t.Errorf("edge %s -> %s neither conditional nor unconditional (Nachtrag 41)", e.From, e.To)
				}
			}
		})
	}
}

// TestEveryDeckPassesTheFlowRules is the replica of internal/flow/Check: no node
// unreachable from an entry, no dead end outside the exits, no edge into nothing,
// no node without an incoming edge that is not an entry.
func TestEveryDeckPassesTheFlowRules(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			chart, err := BuildChart(loadPackFile(t, "../../packs/"+name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if loose := ChartUnreachable(chart); len(loose) > 0 {
				t.Errorf("unreachable: %v", loose)
			}
			exits := map[string]bool{}
			for _, id := range chart.ExitNodes {
				exits[id] = true
			}
			entries := map[string]bool{}
			for _, id := range chart.EntryNodes {
				entries[id] = true
			}
			out, in := map[string]int{}, map[string]int{}
			for _, e := range chart.Edges {
				out[e.From]++
				in[e.To]++
			}
			for _, n := range chart.Nodes {
				if out[n.ID] == 0 && !exits[n.ID] {
					t.Errorf("%s is a dead end and no exit", n.ID)
				}
				if in[n.ID] == 0 && !entries[n.ID] {
					t.Errorf("%s has no incoming edge and is no entry", n.ID)
				}
			}
		})
	}
}

// The Plotto export's own defects, pinned. A chart of the corpus keeps all three
// cards and reports them; repairing them here would hide 1928's text behind a
// cleaner-looking export.
func TestThePlottoChartNamesItsIsolatedCards(t *testing.T) {
	chart, err := BuildChart(loadReal(t))
	if err != nil {
		t.Fatal(err)
	}
	loose := ChartUnreachable(chart)
	want := []string{"1020", "1125", "843"}
	if len(loose) != len(want) {
		t.Fatalf("unreachable %v, want %v", loose, want)
	}
	for i := range want {
		if loose[i] != want[i] {
			t.Fatalf("unreachable %v, want %v", loose, want)
		}
	}
	if chart.Dropped != 1 {
		t.Errorf("%d links dropped, the corpus has exactly one broken reference", chart.Dropped)
	}
}

// A chart that still holds {{ZIEL}} cannot become a prompt: bookcraft refuses it
// (measured with plan session --dry-run). Every deck has a background for this,
// so the export has no excuse to ship placeholders.
func TestAFilledChartHoldsNoPlaceholder(t *testing.T) {
	pairs := []struct{ deck, bg string }{
		{"heist", "heist-kleinstadt"}, {"heist", "heist-grossstadt"},
		{"romance", "romance-kleinstadt"}, {"romance", "romance-grossstadt"},
		{"mystery", "mystery-kleinstadt"}, {"mystery", "mystery-grossstadt"},
		{"adventure", "adventure-wildnis"}, {"adventure", "adventure-hafenstadt"},
	}
	for _, p := range pairs {
		t.Run(p.deck+"/"+p.bg, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+p.deck+".json")
			bg, err := LoadBackground("../../packs/backgrounds/" + p.bg + ".json")
			if err != nil {
				t.Fatal(err)
			}
			if err := CheckBackgroundAllowing(db, bg, false); err != nil {
				t.Fatal(err)
			}
			chart, err := BuildChart(db)
			if err != nil {
				t.Fatal(err)
			}
			FillChart(chart, NewResolver(bg, rand.New(rand.NewPCG(8, 8))))
			for _, n := range chart.Nodes {
				for _, field := range []string{n.Title, n.Goal, n.Conflict} {
					if strings.Contains(field, "{{") {
						t.Fatalf("node %s still holds a placeholder: %s", n.ID, field)
					}
				}
			}
		})
	}
}

func TestThePathNamesThePlottedCards(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	chart, err := BuildChart(db)
	if err != nil {
		t.Fatal(err)
	}
	for seed := uint64(0); seed < 20; seed++ {
		ch, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 0).Chain("Der Auftrag")
		if err != nil {
			t.Fatal(err)
		}
		path := PathOf(ch)
		if err := ChartPath(chart, path); err != nil {
			t.Fatalf("seed %d: the plotted path is no path of the chart: %v", seed, err)
		}
	}
}

// A path that jumps a link the deck does not have has to be refused, otherwise
// bookcraft would cut scenes from a plot nobody drew.
func TestAFalseJumpIsRefused(t *testing.T) {
	chart, err := BuildChart(loadPackFile(t, "../../packs/heist.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ChartPath(chart, "job1;job2"); err == nil {
		t.Error("a jump without a link was accepted")
	}
	if err := ChartPath(chart, ""); err == nil {
		t.Error("an empty path was accepted")
	}
}
