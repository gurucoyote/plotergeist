package plotto

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Der Bericht zählt, was das Deck hat, und erfindet keine Schwellen.
func TestTheReportCountsWhatTheDeckHas(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	r := NewReport(db)
	if r.Cards != 54 {
		t.Errorf("%d cards, expected 54", r.Cards)
	}
	if len(r.Threads) != 6 {
		t.Errorf("%d threads, expected 6: %v", len(r.Threads), r.Threads)
	}
	if len(r.Endings) != 12 {
		t.Errorf("%d endings, expected 12", len(r.Endings))
	}
	if len(r.Stages) != 7 {
		t.Errorf("%d stages, expected 7", len(r.Stages))
	}
	// Jede Stufe hat Karten, und keine ist ein Sackgassen-Zeilenwert.
	for _, s := range r.Stages {
		if s.Cards == 0 {
			t.Errorf("stage %q has no cards", s.Name)
		}
		if s.DeadEnd != 0 {
			t.Errorf("stage %q reports %d dead ends", s.Name, s.DeadEnd)
		}
	}
	// Das Deck ist in Ordnung, also sagt der Bericht das.
	if len(r.Faults) != 0 {
		t.Errorf("the heist deck reports faults: %v", r.Faults)
	}
	if !strings.Contains(strings.Join(r.Lines(), "\n"), "verdict: ready") {
		t.Error("the verdict line is missing")
	}
}

// Ein Faden, den kein Ende verlangt, ist ein Befund - und der Bericht nennt ihn
// beim Namen, statt ihn zu verschweigen.
func TestTheReportNamesAThreadNoEndingRequires(t *testing.T) {
	data, err := Skeleton(SkeletonOptions{Genre: "adventure", Stages: 3, Cards: 3})
	if err != nil {
		t.Fatal(err)
	}
	// Ein Faden, den eine Karte öffnet und schließt, den aber kein Ende verlangt.
	text := strings.Replace(string(data),
		`"situation": "Platzhalter: was auf dieser Karte geschieht (Stufe 1, Karte 1)."`,
		`"situation": "Platzhalter: was auf dieser Karte geschieht (Stufe 1, Karte 1).",
      "sets": ["einsam"], "pays": ["einsam"]`, 1)
	if text == string(data) {
		t.Fatal("the placeholder situation was not found; the test is out of date")
	}
	db := loadPackBytes(t, []byte(text))
	r := NewReport(db)
	gefunden := false
	for _, note := range r.Notes {
		if strings.Contains(note, `"einsam"`) && strings.Contains(note, "required by no ending") {
			gefunden = true
		}
	}
	if !gefunden {
		t.Fatalf("a thread no ending requires was not reported: %v", r.Notes)
	}
}

// Der Bericht läuft auf jedem Deck, das wir ausliefern, ohne Panik und ohne Befund.
func TestTheReportRunsOnEveryDeck(t *testing.T) {
	files, err := filepath.Glob("../../packs/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.HasPrefix(filepath.Base(file), "_") {
			continue
		}
		if _, err := os.Stat(file); err != nil {
			t.Fatal(err)
		}
		db := loadPackFile(t, file)
		r := NewReport(db)
		if len(r.Lines()) < 5 {
			t.Errorf("%s: the report is %d lines", file, len(r.Lines()))
		}
	}
}
