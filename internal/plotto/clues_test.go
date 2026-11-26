package plotto

import (
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"
)

func mysteryDeck(t *testing.T) *DB {
	t.Helper()
	db, err := Load("../../packs/mystery.json")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return db
}

func TestTheMysteryDeckHasAClueLayer(t *testing.T) {
	db := mysteryDeck(t)
	if len(db.Clues) < 12 {
		t.Fatalf("a case needs a pool to draw from, found %d clues", len(db.Clues))
	}
	if len(db.Suspects) < 2 {
		t.Fatalf("a case needs at least two suspects, found %d", len(db.Suspects))
	}
	if problems := CheckClues(db); len(problems) > 0 {
		for _, p := range problems {
			t.Errorf("%s", p)
		}
	}
	if problems := Validate(db); len(problems) > 0 {
		for _, p := range problems {
			t.Errorf("%s", p)
		}
	}
}

// A clue that names the guilty party would end the case before the table has
// told it, so no clue may contain a verdict.
func TestCluesDoNotNameTheGuiltyParty(t *testing.T) {
	banned := []string{"war es", "hat es getan", "ist schuldig", "der Täter ist", "die Täterin ist"}
	db := mysteryDeck(t)
	for _, c := range db.Clues {
		low := strings.ToLower(c.Text)
		for _, b := range banned {
			if strings.Contains(low, b) {
				t.Errorf("clue %s decides the case: %s", c.ID, c.Text)
			}
		}
	}
}

// The clue texts use the same placeholders as the cards, so a background covers
// them too and nothing shows {{ORT}} at the table.
func TestBackgroundsAlsoFillTheClues(t *testing.T) {
	db := mysteryDeck(t)
	files, err := filepath.Glob("../../packs/backgrounds/mystery-*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no mystery settings: %v", err)
	}
	for _, file := range files {
		bg, err := LoadBackground(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckBackground(db, bg); err != nil {
			t.Fatalf("%s: %v", filepath.Base(file), err)
		}
		res := NewResolver(bg, rand.New(rand.NewPCG(3, 4)))
		for _, c := range db.Clues {
			if out := res.Text(c.Text); strings.Contains(out, "{{") {
				t.Errorf("clue %s: %s", c.ID, out)
			}
		}
		for _, s := range db.Suspects {
			for _, st := range s.Statements {
				if out := res.Text(st); strings.Contains(out, "{{") {
					t.Errorf("suspect %s: %s", s.Symbol, out)
				}
			}
		}
	}
}

// A case in which one suspect is never touched is a guess, not a case.
func TestDrawCluesTouchesEverySuspect(t *testing.T) {
	db := mysteryDeck(t)
	for seed := uint64(0); seed < 100; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed))
		drawn := DrawClues(db, rng, len(db.Suspects)*2)
		got := map[string]int{}
		for _, c := range drawn {
			for _, s := range c.PointsTo {
				got[s]++
			}
		}
		for _, symbol := range db.ClueSuspects() {
			if got[symbol] == 0 {
				t.Fatalf("seed %d: no clue points at %s (%d drawn)", seed, symbol, len(drawn))
			}
		}
	}
}

func TestDrawCluesIsRepeatable(t *testing.T) {
	db := mysteryDeck(t)
	draw := func() []string {
		rng := rand.New(rand.NewPCG(77, 77))
		var ids []string
		for _, c := range DrawClues(db, rng, 6) {
			ids = append(ids, c.ID)
		}
		return ids
	}
	first, second := draw(), draw()
	if strings.Join(first, ",") != strings.Join(second, ",") {
		t.Fatalf("same seed, other case: %v vs %v", first, second)
	}
}

func TestDrawCluesAsksForNothingWithoutAClueLayer(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	if drawn := DrawClues(db, rand.New(rand.NewPCG(1, 1)), 5); drawn != nil {
		t.Fatalf("a deck without clues drew %d", len(drawn))
	}
}

func TestTheoryValueCountsAHardClueTwice(t *testing.T) {
	clues := []Clue{{ID: "a", Weight: "hard"}, {ID: "b", Weight: "soft"}, {ID: "c", Weight: "soft"}}
	if got := TheoryValue(clues); got != 4 {
		t.Fatalf("value %d, want 4", got)
	}
}

func TestClueCheckCatchesShapeErrors(t *testing.T) {
	db := &DB{
		Suspects: []Suspect{
			{Symbol: "C", Name: "erste Person", Statements: []string{"eins", "zwei"}},
			{Symbol: "D", Name: "stille Person", Statements: []string{"eins"}},
		},
		Clues: []Clue{
			{ID: "c1", Text: "etwas", Weight: "hart", PointsTo: []string{"C"}},
			{ID: "c2", Text: "etwas anderes", Weight: "hard", PointsTo: []string{"X"}},
			{ID: "c1", Text: "doppelt", Weight: "soft", PointsTo: []string{"D"}},
		},
	}
	problems := CheckClues(db)
	joined := ""
	for _, p := range problems {
		joined += p.String() + "\n"
	}
	for _, want := range []string{
		`weight "hart" is neither hard nor soft`,
		`points at "X", which is not a suspect`,
		`duplicate id`,
		`fewer than two statements`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing finding %q in:\n%s", want, joined)
		}
	}
	// D is only touched by a duplicate id; the check must still count it.
	if !strings.Contains(joined, `suspect "D"`) {
		t.Errorf("a suspect with too few clues went unreported:\n%s", joined)
	}
}
