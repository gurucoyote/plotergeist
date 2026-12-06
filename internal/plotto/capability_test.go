package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// Ein Korpus ohne Preisschicht ist eine andere Engine, kein kaputter Korpus: der
// Bericht nennt die Schicht, macht aber keinen Fehler daraus.
func TestTheReportJudgesOnlyWhatTheFormatPromises(t *testing.T) {
	plotto, err := Load("../../data/plotto.json")
	if err != nil {
		t.Fatal(err)
	}
	r := NewReport(plotto)
	if plotto.Caps.Cost || plotto.Caps.Threads {
		t.Fatalf("the Plotto export claims a layer it does not have: %+v", plotto.Caps)
	}
	for _, f := range r.Faults {
		if strings.Contains(f, "name no cost") {
			t.Errorf("a corpus without a price layer is reported as faulty: %q", f)
		}
	}
	if !strings.Contains(r.Layers, "no price") || !strings.Contains(r.Layers, "no threads") {
		t.Errorf("the report does not name the absent layers: %q", r.Layers)
	}

	// Das Gegenteil muss auch gelten: ein Deck ohne Kosten ist ein Fehler.
	db := loadPackFile(t, "../../packs/heist.json")
	if !db.Caps.Cost || !db.Caps.Threads || !db.Caps.EndingFinal {
		t.Fatalf("a deck does not promise its layers: %+v", db.Caps)
	}
	// Und ein Deck, in dem eine Karte keinen Preis nennt, wird benannt - das ist der
	// Unterschied zwischen "keine Schicht" und "Lücke in der Schicht".
	kostenlos := *db
	kostenlos.Conflicts = append([]Conflict(nil), db.Conflicts...)
	kostenlos.Conflicts[3].Cost = ""
	if f := NewReport(&kostenlos).Faults; len(f) == 0 {
		t.Error("a card without a cost was not reported in a corpus that promises costs")
	}
}

// Ein Plotto-Plot endet mit einer c-clause, ist damit aber nicht fertig: die
// Fortsetzung ist erlaubt, weil das Format sein Ende nicht als endgültig erklärt.
func TestAPlottoPlotCanBeContinued(t *testing.T) {
	db, err := Load("../../data/plotto.json")
	if err != nil {
		t.Fatal(err)
	}
	gen := NewGenerator(db, rand.New(rand.NewPCG(9, 9)), 3)
	chain, err := gen.Chain("Love and Courtship")
	if err != nil {
		t.Fatal(err)
	}
	weiter, err := gen.Resume(chain, 2)
	if err != nil {
		t.Fatalf("a Plotto plot could not be continued: %v", err)
	}
	if len(weiter.Steps) <= len(chain.Steps) {
		t.Errorf("%d steps after continuing %d", len(weiter.Steps), len(chain.Steps))
	}

	// Ein Deck bleibt bei seiner Regel.
	deck := loadPackFile(t, "../../packs/heist.json")
	deckGen := NewGenerator(deck, rand.New(rand.NewPCG(1, 1)), 0)
	fertig, err := deckGen.Chain(deck.Conflicts[0].Group)
	if err != nil {
		t.Fatal(err)
	}
	if !fertig.Climax.Earned {
		t.Skip("this seed drew no ending, so the refusal cannot be shown")
	}
	if _, err := deckGen.Resume(fertig, 1); err == nil {
		t.Error("a finished deck plot was continued")
	}
}

// Ein fremder Korpus kann Figuren bekommen, ohne dass seine Datei angefasst wird.
func TestACorpusCanBeGivenFigures(t *testing.T) {
	db, err := Load("../../data/plotto.json")
	if err != nil {
		t.Fatal(err)
	}
	if db.Cast != nil {
		t.Fatal("the Plotto export carries figures; the test proves nothing")
	}
	cast, symbols, lang, err := LoadCast("../../data/plotto-cast.json")
	if err != nil {
		t.Fatal(err)
	}
	if lang != "en" {
		t.Errorf("the cast is %q, the corpus is %q", lang, db.Language)
	}
	db.AttachCast(cast, symbols)
	if !db.Caps.Cast {
		t.Error("attaching a cast did not raise the capability")
	}
	if len(DrawCast(db, rand.New(rand.NewPCG(1, 1)))) == 0 {
		t.Fatal("the attached cast drew no figures")
	}

	// Eine Figur mit Suffix ist dieselbe Person: A-2 erbt A's Namen.
	figures := DrawCast(db, rand.New(rand.NewPCG(1, 1)))
	roster := NewRoster(figures, []string{"Ida Lind", "Oda Rell", "Jori Kürs", "Ben Ash", "Siv Holt"})
	if got := roster.Apply("A-2 speaks"); !strings.HasPrefix(got, "Ida-2") {
		t.Errorf("a transformed figure got no name: %q", got)
	}
}

// Die englische Figurenschicht hält, was die Pack-Regeln verlangen.
func TestTheEnglishCastHasTheShapeTheDecksHave(t *testing.T) {
	cast, symbols, lang, err := LoadCast("../../data/plotto-cast.json")
	if err != nil {
		t.Fatal(err)
	}
	if lang != "en" {
		t.Errorf("language %q", lang)
	}
	if len(symbols) < 4 || len(cast.Archetypes) != len(symbols) {
		t.Fatalf("%d symbols, %d archetype lists", len(symbols), len(cast.Archetypes))
	}
	if len(cast.Traits) != 4 {
		t.Errorf("%d trait columns, the decks have 4", len(cast.Traits))
	}
	for _, t2 := range cast.Traits {
		if len(t2.Values) != 6 {
			t.Errorf("column %q has %d values, the decks have 6", t2.Label, len(t2.Values))
		}
	}
	if len(cast.Scales) != 4 || len(cast.Magnitudes) != 3 {
		t.Errorf("%d scales, %d magnitudes", len(cast.Scales), len(cast.Magnitudes))
	}
	if len(cast.Synthesis) < 16 {
		t.Errorf("%d synthesis rules, the decks have at least 16", len(cast.Synthesis))
	}
	if len(cast.Positions) < 8 || len(cast.Bonds) < 8 {
		t.Errorf("%d positions, %d bonds", len(cast.Positions), len(cast.Bonds))
	}
	for _, b := range cast.Bonds {
		if !strings.Contains(b, "{other}") {
			t.Errorf("bond %q does not name {other}", b)
		}
	}
	// Keine deutsche Zeichensetzung im englischen Text.
	for _, t2 := range cast.Traits {
		for _, v := range t2.Values {
			if strings.ContainsAny(v, "äöüß") {
				t.Errorf("German in an English cast: %q", v)
			}
		}
	}
}

// Die Datei sagt, welche Engine sie geschrieben hat.
func TestThePlotFileNamesItsEngine(t *testing.T) {
	db, err := Load("../../data/plotto.json")
	if err != nil {
		t.Fatal(err)
	}
	gen := NewGenerator(db, rand.New(rand.NewPCG(3, 3)), 3)
	chain, err := gen.Chain("Enterprise")
	if err != nil {
		t.Fatal(err)
	}
	pf, err := NewPlotFile(db, chain, "../../data/plotto.json", "Enterprise", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if pf.Engine != "plotto-json" {
		t.Errorf("engine %q", pf.Engine)
	}
	pfade := t.TempDir() + "/plot.json"
	if err := pf.Write(pfade); err != nil {
		t.Fatal(err)
	}
	zurueck, err := LoadPlotFile(pfade)
	if err != nil {
		t.Fatal(err)
	}
	if zurueck.Engine != "plotto-json" {
		t.Errorf("the engine did not survive the file: %q", zurueck.Engine)
	}
}
