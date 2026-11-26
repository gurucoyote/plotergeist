package plotto

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

const realData = "../../data/plotto.json"

func loadReal(t *testing.T) *DB {
	t.Helper()
	db, err := Load(realData)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return db
}

func TestLoadCountsMatchMeta(t *testing.T) {
	db := loadReal(t)
	if got, want := len(db.Conflicts), db.Meta.Counts["conflicts"]; got != want {
		t.Errorf("conflicts: got %d, want %d", got, want)
	}
	perms := 0
	for _, c := range db.Conflicts {
		perms += len(c.Permutations)
	}
	if got, want := perms, db.Meta.Counts["permutations"]; got != want {
		t.Errorf("permutations: got %d, want %d", got, want)
	}
}

func TestGroupsCoverEveryConflict(t *testing.T) {
	db := loadReal(t)
	sum := 0
	for _, g := range db.Groups() {
		sum += len(db.InGroup(g))
	}
	if sum != len(db.Conflicts) {
		t.Errorf("groups hold %d conflicts, corpus has %d", sum, len(db.Conflicts))
	}
	if got := len(db.InGroup("Love and Courtship")); got != 368 {
		t.Errorf("Love and Courtship: got %d conflicts, want 368", got)
	}
}

func TestEveryBClauseResolves(t *testing.T) {
	db := loadReal(t)
	for _, c := range db.Conflicts {
		if db.BClause(c.BClause) == "" {
			t.Fatalf("conflict %s names b-clause %d, which has no text", c.ID, c.BClause)
		}
	}
}

func TestLinksPointAtConflicts(t *testing.T) {
	db := loadReal(t)
	missing := map[string]bool{}
	for _, c := range db.Conflicts {
		for _, p := range c.Permutations {
			for _, links := range [][]Link{p.LeadUps, p.CarryOns} {
				for _, l := range links {
					if _, ok := db.Conflict(l.TargetConflict); !ok {
						missing[l.TargetConflict] = true
						t.Logf("dangling: conflict %s, permutation %q, raw %q, kind %q, target %q",
							c.ID, p.Letter, l.Raw, l.Kind, l.TargetConflict)
					}
				}
			}
		}
	}
	if len(missing) != db.Meta.Counts["danglingLinks"] {
		t.Errorf("dangling targets: %d found %v, meta says %d",
			len(missing), missing, db.Meta.Counts["danglingLinks"])
	}
	// The one broken ref in the source: conflict 214 points at 3633, the corpus
	// ends at 1462. It has to stay the only one.
	if _, only := missing["3633"]; len(missing) != 1 || !only {
		t.Errorf("dangling targets should be exactly {3633}, got %v", missing)
	}
}

func TestSequenceLinksAreExpanded(t *testing.T) {
	db := loadReal(t)
	seqs := 0
	for _, c := range db.Conflicts {
		for _, p := range c.Permutations {
			for _, links := range [][]Link{p.LeadUps, p.CarryOns} {
				for _, l := range links {
					if l.Kind == "sequence" || len(l.Sequence) > 0 {
						t.Fatalf("conflict %s still holds a sequence link %q", c.ID, l.Raw)
					}
				}
			}
		}
		if len(c.Permutations) > 0 && len(c.Permutations[0].LeadUps) > 0 {
			seqs++
		}
	}
	if seqs == 0 {
		t.Fatal("no permutation with lead-ups at all")
	}
}

func TestChainIsRepeatableForASeed(t *testing.T) {
	db := loadReal(t)
	first := chainWithSeed(db, 42, "Love and Courtship", 4)
	second := chainWithSeed(db, 42, "Love and Courtship", 4)
	if len(first.Steps) != len(second.Steps) {
		t.Fatalf("lengths differ: %d vs %d", len(first.Steps), len(second.Steps))
	}
	for i := range first.Steps {
		if first.Steps[i].ConflictID != second.Steps[i].ConflictID ||
			first.Steps[i].Permutation != second.Steps[i].Permutation {
			t.Fatalf("step %d differs: %+v vs %+v", i, first.Steps[i], second.Steps[i])
		}
	}
}

func TestChainVisitsEachConflictOnce(t *testing.T) {
	db := loadReal(t)
	for seed := uint64(0); seed < 200; seed++ {
		chain := chainWithSeed(db, seed, "Love and Courtship", 6)
		seen := map[string]bool{}
		for _, s := range chain.Steps {
			if seen[s.ConflictID] {
				t.Fatalf("seed %d repeats conflict %s", seed, s.ConflictID)
			}
			seen[s.ConflictID] = true
		}
	}
}

func TestChainStartsInTheChosenGroup(t *testing.T) {
	db := loadReal(t)
	chain := chainWithSeed(db, 7, "Enterprise", 3)
	if len(chain.Steps) == 0 {
		t.Fatal("empty chain")
	}
	if got := chain.Steps[0].Group; got != "Enterprise" {
		t.Errorf("first step group: got %q, want Enterprise", got)
	}
}

func TestChainReportsEveryStep(t *testing.T) {
	db := loadReal(t)
	chain := chainWithSeed(db, 11, "Married Life", 3)
	for i, s := range chain.Steps {
		if s.Text == "" {
			t.Errorf("step %d has no text", i)
		}
		if s.BClauseText == "" {
			t.Errorf("step %d has no situation", i)
		}
		if i == 0 && s.Via != "start" {
			t.Errorf("step 0 via: got %q, want start", s.Via)
		}
		if i > 0 && s.Via != "lead-up" && s.Via != "carry-on" {
			t.Errorf("step %d via: got %q", i, s.Via)
		}
	}
}

func TestUnknownGroupIsReported(t *testing.T) {
	db := loadReal(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	if _, err := NewGenerator(db, rnd, 3).Chain("Nonsense"); err == nil {
		t.Fatal("expected an error for an unknown group")
	}
}

func TestVariantsSplitsMaleAndFemaleWording(t *testing.T) {
	got := Variants("A, poor, is in love with wealthy B * A, poor, in love with B, pretends to be rich **")
	if len(got) != 2 {
		t.Fatalf("got %d variants, want 2: %q", len(got), got)
	}
	if got[0] != "A, poor, is in love with wealthy B" {
		t.Errorf("first variant: %q", got[0])
	}
	if got[1] != "A, poor, in love with B, pretends to be rich" {
		t.Errorf("second variant: %q", got[1])
	}
}

func TestCleanDropsAnnotations(t *testing.T) {
	in := "A, and his friend, A-2, meet with an accident (130 ch A to A-2) (112 ch A to A-2). A proceeds."
	want := "A, and his friend, A-2, meet with an accident. A proceeds."
	if got := Clean(in); got != want {
		t.Errorf("Clean:\n got %q\nwant %q", got, want)
	}
	if got := Clean("plain text"); got != "plain text" {
		t.Errorf("Clean changed a text without annotations: %q", got)
	}
}

func TestNeutralizeRewritesPronouns(t *testing.T) {
	cases := []struct{ in, want string }{
		{"He gives his hand to her, and she laughs.", "They give their hand to them, and they laugh."},
		{"A, in love with B, finds that B considers him too perfect.", "A, in love with B, finds that B considers them too perfect."},
		{"She dies before he arrives.", "They die before they arrive."},
		{"He is sure that his wife will forgive him.", "They are sure that their spouse will forgive them."},
		{"A rescues his son from the fire.", "A rescues their child from the fire."},
		{"B is near A, whom she secretly adores.", "B is near A, whom they secretly adore."},
		{"He is her son-in-law.", "They are their child-in-law."},
	}
	for _, c := range cases {
		if got := Neutralize(c.in); got != c.want {
			t.Errorf("Neutralize(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestNeutralizeLeavesNoGenderedWord(t *testing.T) {
	db := loadReal(t)
	for _, c := range db.Conflicts {
		for _, p := range c.Permutations {
			for _, variant := range Variants(p.Text) {
				got := Neutralize(variant)
				if left := CountGendered(got); len(left) > 0 {
					t.Fatalf("conflict %s (%s) keeps %v in\n  %s", c.ID, p.Letter, left, got)
				}
			}
		}
	}
}

func TestNeutralizeKeepsVerbAgreement(t *testing.T) {
	db := loadReal(t)
	bad := []string{"they gives", "they has", "they is", "they was", "they does",
		"they dies", "they tries", "they goes", "they loves", "they wants"}
	for _, c := range db.Conflicts {
		for _, p := range c.Permutations {
			for _, variant := range Variants(p.Text) {
				got := strings.ToLower(Neutralize(variant))
				for _, b := range bad {
					if strings.Contains(got, b) {
						t.Fatalf("conflict %s keeps %q in\n  %s", c.ID, b, got)
					}
				}
			}
		}
	}
}

func TestEveryChainHasAClimax(t *testing.T) {
	db := loadReal(t)
	for seed := uint64(0); seed < 100; seed++ {
		chain := chainWithSeed(db, seed, "Love and Courtship", 3)
		if chain.Climax.Text == "" {
			t.Fatalf("seed %d: no climax", seed)
		}
		if chain.Climax.Clause < 1 || chain.Climax.Clause > 15 {
			t.Fatalf("seed %d: climax %d outside 1..15", seed, chain.Climax.Clause)
		}
		if chain.Climax.Text != db.CClause(chain.Climax.Clause) {
			t.Fatalf("seed %d: climax text does not match the clause", seed)
		}
	}
}

func TestFiledClimaxBelongsToTheLastConflict(t *testing.T) {
	db := loadReal(t)
	checked := 0
	for seed := uint64(0); seed < 300; seed++ {
		chain := chainWithSeed(db, seed, "Love and Courtship", 3)
		if !chain.Climax.Planned {
			continue
		}
		last := chain.Steps[len(chain.Steps)-1].ConflictID
		if !slices.Contains(db.ClimaxesFor(last), chain.Climax.Clause) {
			t.Fatalf("seed %d: clause %d is not filed under conflict %s",
				seed, chain.Climax.Clause, last)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no planned climax among 300 chains - the index is probably empty")
	}
}

func TestClimaxCoverage(t *testing.T) {
	db := loadReal(t)
	filed := 0
	for _, c := range db.Conflicts {
		if len(db.ClimaxesFor(c.ID)) > 0 {
			filed++
		}
	}
	if want := db.Meta.Counts["terminalConflicts"]; filed != want {
		t.Errorf("conflicts with a filed climax: got %d, meta says %d", filed, want)
	}
	// Clause 15 carries no entry in the corpus index; the fallback has to be
	// there for the other 589 conflicts and for this clause.
	if db.CClause(15) == "" {
		t.Error("c-clause 15 has no text")
	}
	if got := len(db.CClauseNumbers()); got != 15 {
		t.Errorf("c-clauses: got %d, want 15", got)
	}
}

func TestParseTransform(t *testing.T) {
	ops := ParseTransform("ch A to A-2 & A-3 to A")
	if len(ops) != 2 {
		t.Fatalf("got %d operations, want 2: %+v", len(ops), ops)
	}
	if ops[0] != (Transform{Kind: "rename", A: "A", B: "A-2"}) {
		t.Errorf("first op: %+v", ops[0])
	}
	swap := ParseTransform("tr A & B-3")
	if len(swap) != 1 || swap[0].Kind != "swap" || swap[0].A != "A" || swap[0].B != "B-3" {
		t.Errorf("swap parse: %+v", swap)
	}
	for _, raw := range []string{"-1", ", with the clause in parentheses", "-2-3"} {
		if got := ParseTransform(raw); len(got) != 0 {
			t.Errorf("%q should carry no operation, got %+v", raw, got)
		}
	}
}

func TestApplyTransformKeepsTheCastStable(t *testing.T) {
	ops := ParseTransform("ch B to B-3")
	got := ApplyTransform("A sends a gift to B, the woman he loves; B intercepts it", ops)
	want := "A sends a gift to B-3, the woman he loves; B-3 intercepts it"
	if got != want {
		t.Errorf("ApplyTransform:\n got %q\nwant %q", got, want)
	}
	if got := ApplyToCharacters([]string{"A", "B"}, ops); got[1] != "B-3" {
		t.Errorf("characters: %+v", got)
	}
}

func TestSwapDoesNotChain(t *testing.T) {
	ops := ParseTransform("tr A & B")
	got := ApplyTransform("A meets B", ops)
	if got != "B meets A" {
		t.Errorf("swap chained: %q", got)
	}
}

func chainWithSeed(db *DB, seed uint64, group string, steps int) Chain {
	rnd := rand.New(rand.NewPCG(seed, seed))
	chain, err := NewGenerator(db, rnd, steps).Chain(group)
	if err != nil {
		panic(err)
	}
	return chain
}
