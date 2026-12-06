package plotto

import (
	"math/rand/v2"
	"testing"
)

// Eine Stufe ist eine Stufe, nicht der Index ihrer ersten Karte. Der Sprungwächter
// vergleicht Deltas gegen 2, also muss die Einheit stimmen (plotergeist-8ub).
func TestStagesAreNumberedNotIndexed(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			g := NewGenerator(db, rand.New(rand.NewPCG(1, 1)), 5)
			gesehen := map[int]bool{}
			for _, stufe := range db.Groups() {
				rang := g.stageOf(stufe)
				if rang < 0 || rang >= len(db.Groups()) {
					t.Fatalf("stage %q has rank %d, the deck has %d stages", stufe, rang, len(db.Groups()))
				}
				if gesehen[rang] {
					t.Fatalf("rank %d is given to two stages", rang)
				}
				gesehen[rang] = true
			}
			if len(gesehen) != len(db.Groups()) {
				t.Fatalf("%d ranks for %d stages", len(gesehen), len(db.Groups()))
			}
			// Die Datei ist in Stufenfolge geschrieben: "Auflösung" darf nicht
			// Rang 0 bekommen, nur weil sie alphabetisch vorn steht.
			erste := db.Conflicts[0].Group
			if g.stageOf(erste) != 0 {
				t.Errorf("the first stage %q has rank %d", erste, g.stageOf(erste))
			}
		})
	}
}

// Eine Zahlung schließt den Faden, auch wenn der Plot ihn nie geöffnet hat: die
// Decks schreiben Finale so. Vor dem Fix verpuffte jede solche Zahlung.
func TestAPaymentClosesAThreadThePlotNeverOpened(t *testing.T) {
	var tr trail
	tr.apply(nil, []string{"beweis"}, 0)
	if len(tr.paid) != 1 || tr.paid[0] != "beweis" {
		t.Fatalf("a payment on a closed thread left the ledger at %v", tr.paid)
	}
	// Zweimal zahlen zählt einmal.
	tr.apply(nil, []string{"beweis"}, 0)
	if len(tr.paid) != 1 {
		t.Errorf("a second payment was counted twice: %v", tr.paid)
	}
	// Zahlen, was offen ist, räumt es weg und vermerkt es.
	var offen trail
	offen.apply([]string{"geld"}, nil, 2)
	offen.apply(nil, []string{"geld"}, 1)
	if len(offen.open) != 0 || len(offen.paid) != 1 {
		t.Errorf("open %v, paid %v after closing the thread", offen.open, offen.paid)
	}
}

// Die Regel, auf der die Enden rechnen: eine Karte, unter der ein Ende geführt
// ist, zahlt die Fäden, die dieses Ende verlangt. Ohne sie erreicht ein Plot das
// Finale und verdient trotzdem kein Ende.
func TestEveryEndingCardPaysWhatItRequires(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			fehlt := 0
			geprueft := 0
			for i := range db.Conflicts {
				card := &db.Conflicts[i]
				for _, clause := range db.ClimaxesFor(card.ID) {
					needs := db.EndRequires[clause]
					if len(needs) == 0 {
						continue
					}
					geprueft++
					for _, thread := range needs {
						if !containsString(card.Pays, thread) {
							t.Errorf("ending %d is filed under %s, which does not pay %q", clause, card.ID, thread)
							fehlt++
						}
					}
				}
			}
			if geprueft == 0 {
				t.Fatal("no ending with requirements is filed under a card")
			}
			if fehlt > 0 {
				t.Logf("%d missing payments", fehlt)
			}
		})
	}
}
