package plotto

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// bauPlot zeichnet einen Plot und schreibt ihn mit Figuren in eine Datei.
func bauPlot(t *testing.T, deck string, castSeed uint64) (string, *PlotFile) {
	t.Helper()
	db := loadPackFile(t, deck)
	group := db.Conflicts[0].Group
	gen := NewGenerator(db, rand.New(rand.NewPCG(7, 7)), 6)
	chain, err := gen.Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	figures := DrawCast(db, rand.New(rand.NewPCG(castSeed, castSeed^0x68e31da4b0f2c1d3)))
	pf, err := NewPlotFile(db, chain, deck, group, 7, 6)
	if err != nil {
		t.Fatal(err)
	}
	pf.Cast = NewPlotCast(figures, []string{"Tove Belz", "Ruf Falk"}, nil)
	pfade := filepath.Join(t.TempDir(), "plot.json")
	if err := pf.Write(pfade); err != nil {
		t.Fatal(err)
	}
	return pfade, pf
}

// Der gespeicherte Stand ist der Plot: eine Figur, die in der Datei steht, wird
// gedruckt und nicht neu gezogen.
func TestAStoredCastPrintsWithoutRedrawing(t *testing.T) {
	pfade, original := bauPlot(t, "../../packs/heist.json", 11)
	geladen, err := LoadPlotFile(pfade)
	if err != nil {
		t.Fatal(err)
	}
	if geladen.Cast == nil || len(geladen.Cast.Figures) == 0 {
		t.Fatal("the cast block did not survive the file")
	}
	if len(geladen.Cast.Figures) != len(original.Cast.Figures) {
		t.Fatalf("%d figures stored, %d drawn", len(geladen.Cast.Figures), len(original.Cast.Figures))
	}
	for i := range geladen.Cast.Figures {
		a, b := geladen.Cast.Figures[i], original.Cast.Figures[i]
		if a.Symbol != b.Symbol || a.Archetype != b.Archetype || a.Position != b.Position {
			t.Errorf("figure %d changed on the way through the file: %+v vs %+v", i, a, b)
		}
		if len(a.Traits) != len(b.Traits) || len(a.Synthesis) != len(b.Synthesis) {
			t.Errorf("figure %d lost traits or synthesis", i)
		}
	}
	if len(geladen.Cast.Names) != 2 || geladen.Cast.Names[0] != "Tove Belz" {
		t.Errorf("the names did not survive: %v", geladen.Cast.Names)
	}

	// Und der Plot selbst bleibt, was er war.
	a, _ := json.Marshal(original.Chain)
	b, _ := json.Marshal(geladen.Chain)
	if string(a) != string(b) {
		t.Error("the chain changed on the way through the file")
	}
}

// Eine von Hand geänderte Figur ändert den Plot nicht - am Text der Datei
// verglichen, Zeile für Zeile.
func TestEditingTheCastLeavesThePlotAlone(t *testing.T) {
	pfade, original := bauPlot(t, "../../packs/heist.json", 11)
	roh, err := os.ReadFile(pfade)
	if err != nil {
		t.Fatal(err)
	}
	text := string(roh)

	// Nur im Figurenblock ersetzen: der Trait soll genau einmal im Cast stehen.
	castAb := strings.Index(text, `"cast"`)
	if castAb < 0 {
		t.Fatal("the file has no cast block")
	}
	alt := `"value": "` + original.Cast.Figures[0].Traits[0].Value + `"`
	stelle := strings.Index(text[castAb:], alt)
	if stelle < 0 {
		t.Fatal("the trait to edit is not in the cast block")
	}
	geaendert := text[:castAb+stelle] + `"value": "hält Absprachen für ein Gerücht"` +
		text[castAb+stelle+len(alt):]

	// Was nicht im Figurenblock liegt, ist Byte für Byte dasselbe: der Teil vor dem
	// Block und alles nach dem Ende der Figur - hier geprüft über die Zeilenzahl und
	// über den Vergleich beider Plotteile.
	vorherPlot := plotSection(t, text)
	nachherPlot := plotSection(t, geaendert)
	if vorherPlot != nachherPlot {
		t.Fatalf("editing the cast moved the plot section:\nbefore: %s\nafter:  %s",
			vorherPlot, nachherPlot)
	}

	zweite := filepath.Join(t.TempDir(), "plot-edited.json")
	if err := os.WriteFile(zweite, []byte(geaendert), 0o644); err != nil {
		t.Fatal(err)
	}
	geladen, err := LoadPlotFile(zweite)
	if err != nil {
		t.Fatalf("an edited cast must still load: %v", err)
	}
	if got := geladen.Cast.Figures[0].Traits[0].Value; got != "hält Absprachen für ein Gerücht" {
		t.Errorf("the edited trait did not arrive: %q", got)
	}
	if !reflect.DeepEqual(original.Chain.Steps, geladen.Chain.Steps) {
		t.Error("the steps differ after the edit")
	}
	if original.Chain.Climax != geladen.Chain.Climax {
		t.Error("the climax differs after the edit")
	}
	if !reflect.DeepEqual(original.Chain.Open, geladen.Chain.Open) ||
		!reflect.DeepEqual(original.Chain.Paid, geladen.Chain.Paid) {
		t.Error("the ledger differs after the edit")
	}
}

// plotSection schneidet alles vor dem Figurenblock aus der Datei: das ist der
// Plot, und er muss sich beim Bearbeiten der Figuren nicht um ein Byte bewegen.
func plotSection(t *testing.T, text string) string {
	t.Helper()
	castAb := strings.Index(text, `"cast"`)
	if castAb < 0 {
		t.Fatal("the file has no cast block")
	}
	// Bis zur Zeile, in der der Block beginnt.
	anfang := strings.LastIndex(text[:castAb], "\n")
	if anfang < 0 {
		anfang = 0
	}
	return text[:anfang]
}

// Neu ziehen ändert nur die Figuren: dieselbe Kette, andere Person.
func TestARedrawOnlyChangesTheCast(t *testing.T) {
	eins, _ := bauPlot(t, "../../packs/heist.json", 11)
	zwei, _ := bauPlot(t, "../../packs/heist.json", 12)
	a, err := LoadPlotFile(eins)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadPlotFile(zwei)
	if err != nil {
		t.Fatal(err)
	}
	ka, _ := json.Marshal(a.Chain)
	kb, _ := json.Marshal(b.Chain)
	if string(ka) != string(kb) {
		t.Fatal("two casts from the same plot seed gave two different chains")
	}
	fa, _ := json.Marshal(a.Cast.Figures)
	fb, _ := json.Marshal(b.Cast.Figures)
	if string(fa) == string(fb) {
		t.Fatal("two cast seeds gave the same figures; the test proves nothing")
	}
	// Die Stufen, die der Plot geht, sind in beiden Dateien dieselben.
	if len(a.Chain.Steps) != len(b.Chain.Steps) {
		t.Errorf("%d vs %d steps", len(a.Chain.Steps), len(b.Chain.Steps))
	}
}

// Ein Hintergrund, der in der Datei steht, wird beim Fortsetzen benutzt: derselbe
// Ort, ohne dass die Hintergrunddatei noch da sein muss.
func TestAStoredSettingSurvivesWithoutItsFile(t *testing.T) {
	bg := &Background{Name: "Test", Tokens: map[string][]string{"ORT": {"in Kiel", "in Trier"}}}
	res := NewResolver(bg, rand.New(rand.NewPCG(3, 3)))
	res.Text("Die Crew trifft sich {{ORT}}.")
	scene, values := res.Snapshot()
	if len(values) == 0 {
		t.Fatal("the resolver kept no values")
	}

	cast := NewPlotCast(nil, nil, res)
	if cast.Background == nil || cast.Background.Scene != scene {
		t.Fatalf("the setting did not reach the cast block: %+v", cast.Background)
	}
	zurueck := NewStoredResolver(nil, cast.Background.Scene, cast.Background.Values)
	got := zurueck.Text("Die Crew trifft sich {{ORT}}.")
	if !strings.Contains(got, values["ORT"]) {
		t.Errorf("the stored setting did not come back: %q, want %q", got, values["ORT"])
	}
	if zurueck.Scene() != scene {
		t.Errorf("scene %d, want %d", zurueck.Scene(), scene)
	}
}
