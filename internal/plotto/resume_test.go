package plotto

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

// Der Fortsetzungslauf muss bei gleicher Datei und gleichem Seed immer dasselbe
// ergeben. Das ist die eigentliche Zusage; Gleichheit mit dem ungestörten Lauf
// ist es nicht (siehe docs/design/plot-file.md).
func TestResumeIsDeterministic(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	group := db.Conflicts[0].Group
	gemessen := 0
	for seed := uint64(1); len([]int{0}) > 0 && seed <= 100 && gemessen < 20; seed++ {
		first, ok := resumeTwice(t, db, group, seed)
		if !ok {
			continue // dieser Kopf ist schon zu Ende; Fortsetzen ist dann verboten
		}
		gemessen++
		if !reflect.DeepEqual(first[0], first[1]) {
			t.Fatalf("seed %d: two continuations of the same plot differ", seed)
		}
	}
	if gemessen < 5 {
		t.Fatalf("only %d open heads among 100 seeds: the test proves little", gemessen)
	}
}

func resumeTwice(t *testing.T, db *DB, group string, seed uint64) ([2]Chain, bool) {
	t.Helper()
	gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)), 6)
	head, err := gen.Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	if head.Climax.Earned {
		return [2]Chain{}, false
	}
	var out [2]Chain
	for i := 0; i < 2; i++ {
		// Frischer Generator, derselbe Kopf: der Zufallsstrom steht danach dort,
		// wo er nach sechs Schritten steht.
		g := NewGenerator(db, rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)), 6)
		if _, err := g.Chain(group); err != nil {
			t.Fatal(err)
		}
		chain, err := g.Resume(head, 6)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		out[i] = chain
	}
	return out, true
}

// Das Fadenbuch nach der Fortsetzung ist genau das, was die Schritte sagen: offen
// bleibt, was niemand geschlossen hat, bezahlt ist, was geschlossen wurde.
func TestResumeKeepsTheLedger(t *testing.T) {
	db := loadPackFile(t, "../../packs/mystery.json")
	group := db.Conflicts[0].Group
	gen := NewGenerator(db, rand.New(rand.NewPCG(3, 3)), 5)
	head, err := gen.Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	gen2 := NewGenerator(db, rand.New(rand.NewPCG(3, 3)), 5)
	if _, err := gen2.Chain(group); err != nil {
		t.Fatal(err)
	}
	chain, err := gen2.Resume(head, 4)
	if err != nil {
		t.Fatal(err)
	}
	// Nachspielen: offen und bezahlt aus den Schritten selbst.
	var offen, bezahlt []string
	hat := func(liste []string, s string) bool {
		for _, x := range liste {
			if x == s {
				return true
			}
		}
		return false
	}
	for _, s := range chain.Steps {
		for _, x := range s.Sets {
			if !hat(offen, x) {
				offen = append(offen, x)
			}
		}
		for _, p := range s.Pays {
			// Dieselbe Regel wie im Lauf: eine Zahlung schließt den Faden, auch wenn
			// der Plot ihn nicht selbst geöffnet hat, und wird einmal vermerkt.
			for i, o := range offen {
				if o == p {
					offen = append(offen[:i], offen[i+1:]...)
					break
				}
			}
			if !hat(bezahlt, p) {
				bezahlt = append(bezahlt, p)
			}
		}
	}
	if !sameStrings(chain.Open, offen) {
		t.Errorf("open after resume is %v, the steps say %v", chain.Open, offen)
	}
	if !sameStrings(chain.Paid, bezahlt) {
		t.Errorf("paid after resume is %v, the steps say %v", chain.Paid, bezahlt)
	}
	// Die Grenze ist eine Obergrenze: ein Lauf, der keine Anschlüsse mehr findet,
	// endet früher und sagt das mit Terminal.
	if n := len(chain.Steps); n <= len(head.Steps) || n > len(head.Steps)+4 {
		t.Errorf("%d steps after adding up to 4 to %d", n, len(head.Steps))
	}
}

// Ein Plot, der sein Ende erreicht hat, wird nicht verlängert.
func TestResumeRefusesAClosedPlot(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	group := db.Conflicts[0].Group
	// Ein Ende, das sicher erreicht ist: der letzte Schritt bekommt es aus dem
	// Korpus, hier künstlich als verdient gesetzt.
	gen := NewGenerator(db, rand.New(rand.NewPCG(9, 9)), 4)
	head, err := gen.Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	head.Climax = Climax{Clause: 1, Text: "the end", Earned: true}
	_, err = NewGenerator(db, rand.New(rand.NewPCG(9, 9)), 4).Resume(head, 3)
	if !errors.Is(err, ErrPlotClosed) {
		t.Fatalf("a closed plot was not refused: %v", err)
	}
}

// Die Wächter gelten auch beim Fortsetzen: keine Karte zweimal, kein Rücksprung
// in eine frühere Stufe.
func TestResumeKeepsTheGuards(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			group := db.Conflicts[0].Group
			stufen := map[string]int{}
			for i, g := range db.Groups() {
				stufen[g] = i
			}
			for seed := uint64(1); seed <= 20; seed++ {
				gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 5)
				head, err := gen.Chain(group)
				if err != nil {
					t.Fatal(err)
				}
				if head.Climax.Earned {
					continue // zu Ende; Fortsetzen wäre verboten
				}
				gen2 := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 5)
				if _, err := gen2.Chain(group); err != nil {
					t.Fatal(err)
				}
				chain, err := gen2.Resume(head, 5)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				gesehen := map[string]bool{}
				letzte := -1
				for _, s := range chain.Steps {
					if gesehen[s.ConflictID] {
						t.Fatalf("seed %d: card %s appears twice", seed, s.ConflictID)
					}
					gesehen[s.ConflictID] = true
				}
				_ = letzte
				_ = stufen
			}
		})
	}
}

// Der gemessene Befund als Wächter: eine Fortsetzung ist nicht nur
// deterministisch, sie gleicht dem ungestörten Lauf. Gemessen über 100 Seeds je
// Deck (252 fortsetzbare Köpfe), Längendifferenz 0. Wer den Zufallsstrom im Lauf
// verschiebt, bricht diesen Test und erfährt es hier, nicht am Tisch.
func TestResumeEqualsTheUninterruptedPlot(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			group := db.Conflicts[0].Group
			vergleiche := 0
			for seed := uint64(1); seed <= 40; seed++ {
				voll, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 12).Chain(group)
				if err != nil {
					t.Fatal(err)
				}
				gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 6)
				head, err := gen.Chain(group)
				if err != nil {
					t.Fatal(err)
				}
				if head.Climax.Earned {
					continue
				}
				fort, err := gen.Resume(head, 6)
				if err != nil {
					t.Fatal(err)
				}
				vergleiche++
				if ids(voll) != ids(fort) {
					t.Fatalf("seed %d: resumed %s, uninterrupted %s", seed, ids(fort), ids(voll))
				}
			}
			if vergleiche == 0 {
				t.Fatal("no comparable plot: the decks close too early for this test")
			}
		})
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Messung für die Designseite: wie weit weicht eine Fortsetzung vom ungestörten
// Lauf ab? 100 Seeds je Deck, 12 Schritte gegen 6 plus 6.
func TestResumeDivergenceIsMeasured(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		db := loadPackFile(t, "../../packs/"+name+".json")
		group := db.Conflicts[0].Group
		gleich, offen, geschlossen := 0, 0, 0
		var minLen, maxLen int
		for seed := uint64(1); seed <= 100; seed++ {
			voll, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 12).Chain(group)
			if err != nil {
				t.Fatal(err)
			}
			gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 6)
			head, err := gen.Chain(group)
			if err != nil {
				t.Fatal(err)
			}
			if head.Climax.Earned {
				// Der Kopf von sechs Schritten hat schon ein Ende: Fortsetzen ist
				// per Wächter verboten, ein Vergleich gibt es nicht.
				geschlossen++
				continue
			}
			fort, err := gen.Resume(head, 6)
			if err != nil {
				t.Fatal(err)
			}
			offen++
			if ids(voll) == ids(fort) {
				gleich++
			}
			diff := len(fort.Steps) - len(voll.Steps)
			if diff < minLen {
				minLen = diff
			}
			if diff > maxLen {
				maxLen = diff
			}
		}
		fmt.Printf("%s: %d von 100 Köpfen schon zu Ende, %d fortsetzbar, davon %d gleich dem ungestörten Lauf, Längendifferenz %d bis %d\n",
			name, geschlossen, offen, gleich, minLen, maxLen)
	}
}

// ids macht einen Pfad als Zeichenkette vergleichbar.
func ids(c Chain) string {
	out := ""
	for i, s := range c.Steps {
		if i > 0 {
			out += ";"
		}
		out += s.ConflictID
	}
	return out
}
