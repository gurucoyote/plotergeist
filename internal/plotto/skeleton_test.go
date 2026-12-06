package plotto

import (
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// Ein Gerüst, das nicht gültig ist, wäre die Falle, die es verhindern soll.
func TestTheSkeletonDeckIsValid(t *testing.T) {
	data, err := Skeleton(SkeletonOptions{Genre: "adventure", Stages: 4, Cards: 3})
	if err != nil {
		t.Fatal(err)
	}
	db := loadPackBytes(t, data)
	if problems := Validate(db); len(problems) > 0 {
		t.Fatalf("the skeleton does not validate:\n%s", CheckLines(problems))
	}
	if len(db.Conflicts) != 12 {
		t.Errorf("%d cards, expected 12", len(db.Conflicts))
	}
	if len(db.EndRequires) != 0 {
		t.Errorf("a skeleton without threads should declare no requirements: %v", db.EndRequires)
	}
}

// Jeder gezogene Plot endet im Finale. Sonst wäre das Gerüst nicht benutzbar,
// sondern nur gültig.
func TestTheSkeletonDeckPlots(t *testing.T) {
	data, err := Skeleton(SkeletonOptions{Genre: "adventure", Stages: 5, Cards: 4})
	if err != nil {
		t.Fatal(err)
	}
	db := loadPackBytes(t, data)
	finale := db.Conflicts[len(db.Conflicts)-1].Group
	group := db.Conflicts[0].Group
	ohneEnde := 0
	for seed := uint64(1); seed <= 300; seed++ {
		chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 0).Chain(group)
		if err != nil {
			t.Fatal(err)
		}
		letzte := chain.Steps[len(chain.Steps)-1].Group
		if letzte != finale {
			ohneEnde++
		}
		if problems := chain.Check(db); len(problems) > 0 {
			t.Fatalf("seed %d: a skeleton plot fails the check:\n%s", seed, CheckLines(problems))
		}
	}
	if ohneEnde > 0 {
		t.Fatalf("%d of 300 skeleton plots ended before the finale", ohneEnde)
	}
}

// Ein Deck ohne Figurenschicht und ohne Fäden muss plotten: das ist das
// Versprechen des Schnellstarts und war bisher ein ungetesteter Weg.
func TestADeckWithoutCastAndThreadsStillPlots(t *testing.T) {
	data, err := Skeleton(SkeletonOptions{Genre: "mystery", Stages: 3, Cards: 2})
	if err != nil {
		t.Fatal(err)
	}
	db := loadPackBytes(t, data)
	if db.Cast != nil {
		t.Fatal("the skeleton carries a cast")
	}
	if len(db.Bridges) != 0 {
		t.Fatal("the skeleton carries bridges")
	}
	chain, err := NewGenerator(db, rand.New(rand.NewPCG(1, 1)), 4).Chain(db.Conflicts[0].Group)
	if err != nil {
		t.Fatalf("a deck without cast and threads does not plot: %v", err)
	}
	if len(chain.Steps) == 0 {
		t.Fatal("empty plot")
	}
	if chain.Climax.Clause == 0 {
		t.Error("no ending: a deck without requirements should still reach one")
	}
	if problems := chain.Check(db); len(problems) > 0 {
		t.Fatalf("the plot fails the check:\n%s", CheckLines(problems))
	}
}

// Das committete Gerüst muss dasselbe leisten wie ein frisch geschriebenes.
func TestTheCommittedTemplateIsValid(t *testing.T) {
	data, err := os.ReadFile("../../packs/_template.json")
	if err != nil {
		t.Fatalf("packs/_template.json is missing: %v", err)
	}
	db := loadPackBytes(t, data)
	if problems := Validate(db); len(problems) > 0 {
		t.Fatalf("the committed template does not validate:\n%s", CheckLines(problems))
	}
	// Ein Gerüst mit Platzhaltertext, damit niemand versehentlich fertigen Text
	// für bare Münze nimmt.
	for _, c := range db.Conflicts {
		if !strings.HasPrefix(c.Situation, "Platzhalter") {
			t.Fatalf("card %s does not read as a placeholder: %q", c.ID, c.Situation)
		}
	}
	chain, err := NewGenerator(db, rand.New(rand.NewPCG(7, 7)), 0).Chain(db.Conflicts[0].Group)
	if err != nil {
		t.Fatal(err)
	}
	if chain.Steps[len(chain.Steps)-1].Group != db.Conflicts[len(db.Conflicts)-1].Group {
		t.Error("the template does not reach its finale")
	}
}

func loadPackBytes(t *testing.T, data []byte) *DB {
	t.Helper()
	path := t.TempDir() + "/deck.json"
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return loadPackFile(t, path)
}
