package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// Ein frisch gezogener Plot muss die Prüfung bestehen, sonst wäre sie nur eine
// Bremse für Handarbeit. 50 Seeds je Deck, weil die Regeln je nach Zug greifen.
func TestEveryGeneratedPlotPassesTheCheck(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			group := db.Conflicts[0].Group
			for seed := uint64(1); seed <= 50; seed++ {
				chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 8).Chain(group)
				if err != nil {
					t.Fatal(err)
				}
				if problems := chain.Check(db); len(problems) > 0 {
					t.Fatalf("seed %d: a generated plot fails its own check:\n%s", seed, CheckLines(problems))
				}
			}
		})
	}
}

// Eine Karte zweimal ist der häufigste Fehler einer Handarbeit: eine Zeile kopiert
// und die alte stehen gelassen.
func TestAnEditedPlotWithADuplicateCardIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	chain := plotFor(t, db, "Der Auftrag", 42, 6)
	chain.Steps = append(chain.Steps[:2], append([]Step{chain.Steps[1]}, chain.Steps[2:]...)...)
	problems := chain.Check(db)
	if !hasProblem(problems, "appears twice") {
		t.Fatalf("a duplicate card was not reported:\n%s", CheckLines(problems))
	}
}

// Ein Faden, den das Deck nicht kennt, ist ein Tippfehler der Handarbeit.
func TestAnUnknownThreadIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/mystery.json")
	chain := plotFor(t, db, db.Conflicts[0].Group, 7, 6)
	chain.Steps[1].Pays = append(chain.Steps[1].Pays, "faden_den_es_nicht_gibt")
	problems := chain.Check(db)
	if !hasProblem(problems, "is not one this deck knows") {
		t.Fatalf("a payment without an opener was not reported:\n%s", CheckLines(problems))
	}
}

// Ein Ende, dessen Fäden nicht geschlossen sind, ist kein Ende, sondern ein
// Wunsch.
func TestAnEndingWithoutItsRequirementIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	// Ein Ende suchen, das Fäden verlangt.
	var clause int
	var needs []string
	for n := 1; n <= 30 && clause == 0; n++ {
		if requires, ok := db.EndRequires[n]; ok && len(requires) > 0 {
			clause, needs = n, requires
		}
	}
	if clause == 0 {
		t.Fatal("this deck declares no ending with requirements")
	}
	chain := plotFor(t, db, "Der Auftrag", 3, 6)
	// Kein Schritt dieser Kette öffnet oder zahlt noch etwas, also kann keine
	// Bedingung erfüllt sein - unabhängig davon, was der Lauf gezogen hat.
	for i := range chain.Steps {
		chain.Steps[i].Sets = nil
		chain.Steps[i].Pays = nil
	}
	chain.Climax = Climax{Clause: clause, Text: "gesetzt", Planned: true, Earned: true}
	problems := chain.Check(db)
	found := false
	for _, want := range needs {
		if hasProblem(problems, want) {
			found = true
		}
	}
	if !found {
		t.Fatalf("an ending without %v was not reported:\n%s", needs, CheckLines(problems))
	}
}

// Umformulieren ist erlaubt: die Prüfung ist strukturell, nicht textlich.
func TestARewordingStillPasses(t *testing.T) {
	db := loadPackFile(t, "../../packs/adventure.json")
	chain := plotFor(t, db, db.Conflicts[0].Group, 5, 6)
	for i := range chain.Steps {
		chain.Steps[i].Text = "umformuliert " + chain.Steps[i].Text
		chain.Steps[i].BClauseText = "eine andere Situation"
		chain.Steps[i].Cost = "ein anderer Preis"
		chain.Steps[i].Bridge = "inzwischen: etwas anderes"
	}
	if problems := chain.Check(db); len(problems) > 0 {
		t.Fatalf("a reworded plot was refused:\n%s", CheckLines(problems))
	}
}

// Ein Schritt zurück in eine frühere Stufe ist im Lauf verboten und nach einer
// Handarbeit ein Befund.
func TestAStepBackAStageIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	chain := plotFor(t, db, "Der Auftrag", 11, 8)
	// Den ersten und den letzten Schritt tauschen: der Plot beginnt dann beim
	// Finale und endet im Auftrag - ein Rücksprung, den es nicht geben darf.
	chain.Steps[0], chain.Steps[len(chain.Steps)-1] = chain.Steps[len(chain.Steps)-1], chain.Steps[0]
	problems := chain.Check(db)
	if !hasProblem(problems, "walks back") {
		t.Fatalf("a step back a stage was not reported:\n%s", CheckLines(problems))
	}
}

func plotFor(t *testing.T, db *DB, group string, seed uint64, steps int) Chain {
	t.Helper()
	chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), steps).Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	return chain
}

func hasProblem(problems []Problem, want string) bool {
	for _, p := range problems {
		if strings.Contains(p.String(), want) {
			return true
		}
	}
	return false
}
