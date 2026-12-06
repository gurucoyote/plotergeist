package plotto

import (
	"math/rand/v2"
	"testing"
)

// heistChains draws n chains of the heist deck with the default limit.
func heistChains(t *testing.T, n int) []Chain {
	t.Helper()
	db := loadPackFile(t, "../../packs/heist.json")
	out := make([]Chain, 0, n)
	for seed := uint64(0); seed < uint64(n); seed++ {
		chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 0).Chain("Der Auftrag")
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		out = append(out, chain)
	}
	return out
}

// The old walk always took a lead-up, so every plot was one card per stage and
// every jump in the pack was dead. A jump has to be taken, and the lengths have to
// differ, or the walk is a slot machine again.
func TestTheWalkTakesJumpsAndVariesInLength(t *testing.T) {
	chains := heistChains(t, 200)
	jumps := 0
	minLen, maxLen := 1<<30, 0
	for _, ch := range chains {
		n := len(ch.Steps)
		if n < minLen {
			minLen = n
		}
		if n > maxLen {
			maxLen = n
		}
		for _, s := range ch.Steps {
			if s.Via == "carry-on" {
				jumps++
			}
		}
	}
	if jumps == 0 {
		t.Error("no carry-on was taken in 200 plots, the jumps are dead again")
	}
	if maxLen <= minLen {
		t.Errorf("every plot has %d steps, the length does not vary", minLen)
	}
	t.Logf("%d jumps, lengths %d..%d", jumps, minLen, maxLen)
}

// An ending says which thread has to be closed. Drawing one anyway was the bug the
// old generator had; a plot without a reachable ending must say so instead. The
// bound is the same for every deck, so a deck whose endings stop fitting its
// threads breaks here and not at the table.
func TestAnEndingIsOnlyGivenWhenItsThreadIsClosed(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			none, total := 0, 0
			for seed := uint64(0); seed < 300; seed++ {
				ch, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 0).Chain(startGroup(db))
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				total++
				if ch.Climax.Clause == 0 {
					none++
					if ch.Climax.Text != "" {
						t.Fatalf("a plot without an ending carries text %q", ch.Climax.Text)
					}
					continue
				}
				for _, thread := range db.EndRequires[ch.Climax.Clause] {
					if !containsString(ch.Paid, thread) {
						t.Fatalf("ending %d was given while %q is unpaid", ch.Climax.Clause, thread)
					}
				}
			}
			if pct := 100 * none / total; pct > 10 {
				t.Errorf("%d%% of plots reached no ending, the deck leaves too many threads open", pct)
			}
			t.Logf("%d of %d plots reached no ending", none, total)
		})
	}
}

// startGroup is the first stage of a deck: the group of its first card. Sorted
// group names are not the stage order, so a test must not take Groups()[0].
func startGroup(db *DB) string {
	return db.Conflicts[0].Group
}

// A bridge is the line that makes a step answer an earlier one. Printed twice it
// reads like a stutter, printed without its thread it would be a lie.
func TestABridgePrintsOnceAndOnlyWhileItsThreadIsOpen(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			byText := map[string]string{}
			for _, b := range db.Bridges {
				byText[b.Say] = b.When
			}
			for seed := uint64(0); seed < 100; seed++ {
				ch, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 0).Chain(startGroup(db))
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				opened := map[string]bool{}
				printed := map[string]bool{}
				for _, s := range ch.Steps {
					if s.Bridge != "" {
						if printed[s.Bridge] {
							t.Fatalf("seed %d: %q was printed twice in one plot", seed, s.Bridge)
						}
						printed[s.Bridge] = true
						thread, known := byText[s.Bridge]
						if !known {
							t.Fatalf("seed %d: bridge %q belongs to no thread", seed, s.Bridge)
						}
						if !opened[thread] {
							t.Fatalf("seed %d: bridge %q printed before %q was opened", seed, s.Bridge, thread)
						}
					}
					for _, set := range s.Sets {
						opened[set] = true
					}
				}
			}
		})
	}
}

// The state layer is only worth anything if the deck fills it in.
func TestTheHeistDeckCarriesTheStateLayer(t *testing.T) {
	checkStateLayer(t, "heist")
}

// The other decks carry the same layer, each in its own vocabulary.
func TestTheOtherDecksCarryTheStateLayer(t *testing.T) {
	for _, name := range []string{"romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) { checkStateLayer(t, name) })
	}
}

func checkStateLayer(t *testing.T, name string) {
	t.Helper()
	db := loadPackFile(t, "../../packs/"+name+".json")
	threads := map[string]bool{}
	withCost, withState := 0, 0
	for _, c := range db.Conflicts {
		if c.Cost != "" {
			withCost++
		}
		if c.Heat < 1 || c.Heat > 5 {
			t.Errorf("card %q has heat %d", c.ID, c.Heat)
		}
		if len(c.Sets) > 0 || len(c.Pays) > 0 {
			withState++
		}
		for _, s := range c.Sets {
			threads[s] = true
		}
	}
	if withCost != len(db.Conflicts) {
		t.Errorf("only %d of %d cards say what they cost", withCost, len(db.Conflicts))
	}
	if withState < len(db.Conflicts)/2 {
		t.Errorf("only %d cards carry a thread, too few for the state to matter", withState)
	}
	if len(threads) < 5 {
		t.Errorf("only %d threads, the deck needs at least five", len(threads))
	}
	if len(db.Bridges) < 5 {
		t.Errorf("only %d bridges, each thread needs a line", len(db.Bridges))
	}
	if len(db.EndRequires) != len(db.CClauseNumbers()) {
		t.Errorf("%d of %d endings carry a requirement", len(db.EndRequires), len(db.CClauseNumbers()))
	}
}

// The guard has to bite, not just pass: a deck whose finale cannot close the
// thread its ending needs must report no ending at all.
func TestAnEndingIsWithheldWhenItsThreadStaysOpen(t *testing.T) {
	db := &DB{
		Conflicts: []Conflict{
			{ID: "a", Group: "start", Sets: []string{"offen"},
				Permutations: []Permutation{{Text: "a", LeadUps: []Link{{TargetConflict: "f"}}}}},
			{ID: "f", Group: "ende", Permutations: []Permutation{{Text: "f"}}},
		},
		Masterplot: Masterplot{
			CClauses:     []Clause{{Number: 1, Text: "es endet"}},
			CClauseIndex: map[string][]string{"1": {"f"}},
		},
		EndRequires: map[int][]string{1: {"offen"}},
	}
	db.build()
	ch, err := NewGenerator(db, rand.New(rand.NewPCG(1, 1)), 0).Chain("start")
	if err != nil {
		t.Fatal(err)
	}
	if ch.Climax.Clause != 0 || ch.Climax.Text != "" {
		t.Fatalf("ending %d %q was given while \"offen\" is unpaid", ch.Climax.Clause, ch.Climax.Text)
	}
	if !containsString(ch.Open, "offen") {
		t.Fatalf("the open thread is not reported: %v", ch.Open)
	}
}
