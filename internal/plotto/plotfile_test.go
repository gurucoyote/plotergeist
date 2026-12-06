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

// Ein Plot muss die Datei überleben: was geschrieben wird, kommt unverändert
// zurück. 50 Seeds je Deck, weil ein Feld, das nur bei bestimmten Zügen gefüllt
// wird, mit einem Seed allein nicht auffällt.
func TestAPlotSurvivesTheFile(t *testing.T) {
	decks := []string{"heist", "romance", "mystery", "adventure"}
	dir := t.TempDir()
	for _, name := range decks {
		t.Run(name, func(t *testing.T) {
			path := "../../packs/" + name + ".json"
			db := loadPackFile(t, path)
			group := db.Conflicts[0].Group
			for seed := uint64(1); seed <= 50; seed++ {
				rnd := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
				chain, err := NewGenerator(db, rnd, 7).Chain(group)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				pf, err := NewPlotFile(db, chain, path, group, seed, 7)
				if err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(dir, "plot.json")
				if err := pf.Write(file); err != nil {
					t.Fatal(err)
				}
				back, err := LoadPlotFile(file)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				if !reflect.DeepEqual(back.Chain, chain) {
					t.Fatalf("seed %d: the chain changed on the way through the file\ngot  %+v\nwant %+v", seed, back.Chain, chain)
				}
				if back.Seed != seed || back.Group != group || back.MaxSteps != 7 {
					t.Fatalf("seed %d: header lost: %+v", seed, back)
				}
			}
		})
	}
}

// Ein Plot aus einem anderen Deck wird abgelehnt, und die Meldung nennt beide.
func TestAPlotFileFromAnotherDeckIsRefused(t *testing.T) {
	heistPath := "../../packs/heist.json"
	heist := loadPackFile(t, heistPath)
	rnd := rand.New(rand.NewPCG(42, 42))
	chain, err := NewGenerator(heist, rnd, 5).Chain("Der Auftrag")
	if err != nil {
		t.Fatal(err)
	}
	pf, err := NewPlotFile(heist, chain, heistPath, "Der Auftrag", 42, 5)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "heist.json")
	if err := pf.Write(file); err != nil {
		t.Fatal(err)
	}
	back, err := LoadPlotFile(file)
	if err != nil {
		t.Fatal(err)
	}
	err = back.CheckDeck("../../packs/romance.json")
	if err == nil {
		t.Fatal("a heist plot was accepted against the romance deck")
	}
	for _, want := range []string{"heist.json", "romance.json"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message does not name %s: %v", want, err)
		}
	}
	// Dieselbe Datei muss durchgehen, sonst wäre die Prüfung nur eine Bremse.
	if err := back.CheckDeck(heistPath); err != nil {
		t.Errorf("the plot was refused against its own deck: %v", err)
	}
}

// Ein unbekannter Stand wird abgelehnt statt geraten.
func TestAPlotFileOfAnotherVersionIsRefused(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plot.json")
	if err := os.WriteFile(file, []byte(`{"version":"plotgen-plot/0","chain":{"steps":[{"conflict_id":"x"}]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPlotFile(file); err == nil {
		t.Fatal("a plot of an older version was read as if it were current")
	}
}

// Jedes Feld, das die Kette füllt, steht auch in der Datei. Ein vergessener
// Struct-Tag fällt sonst erst auf, wenn ein Leser den Plot nachbaut.
func TestAPlotFileCarriesEveryStep(t *testing.T) {
	path := "../../packs/heist.json"
	db := loadPackFile(t, path)
	rnd := rand.New(rand.NewPCG(11, 11))
	chain, err := NewGenerator(db, rnd, 8).Chain("Der Auftrag")
	if err != nil {
		t.Fatal(err)
	}
	pf, err := NewPlotFile(db, chain, path, "Der Auftrag", 11, 8)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "plot.json")
	if err := pf.Write(file); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Chain struct {
			Steps  []map[string]json.RawMessage `json:"steps"`
			Climax map[string]json.RawMessage   `json:"climax"`
		} `json:"chain"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Chain.Steps) != len(chain.Steps) {
		t.Fatalf("%d steps in the file, %d in the chain", len(doc.Chain.Steps), len(chain.Steps))
	}
	// Ein Feld, das im Speicher gesetzt ist, darf in der Datei nicht fehlen.
	for i, step := range chain.Steps {
		got := doc.Chain.Steps[i]
		gesetzt := map[string]bool{
			"conflict_id":   step.ConflictID != "",
			"group":         step.Group != "",
			"subgroup":      step.Subgroup != "",
			"b_clause":      step.BClause != 0,
			"b_clause_text": step.BClauseText != "",
			"permutation":   step.Permutation != "",
			"text":          step.Text != "",
			"via":           step.Via != "",
			"characters":    len(step.Characters) > 0,
			"transform":     step.Transform != "",
			"bridge":        step.Bridge != "",
			"cost":          step.Cost != "",
			"sets":          len(step.Sets) > 0,
			"pays":          len(step.Pays) > 0,
			"heat":          step.Heat != 0,
		}
		for feld, da := range gesetzt {
			if !da {
				continue
			}
			if _, ok := got[feld]; !ok {
				t.Errorf("step %d: %q is set in the chain but missing in the file", i+1, feld)
			}
		}
	}
	for _, feld := range []string{"clause", "text"} {
		if _, ok := doc.Chain.Climax[feld]; !ok {
			t.Errorf("climax: %q missing in the file", feld)
		}
	}
}

// Dieselbe Datei zweimal geschrieben ergibt dieselben Bytes: ein Plot, den man
// versionieren will, darf nicht bei jedem Lauf anders aussehen.
func TestTheSamePlotWritesTheSameBytes(t *testing.T) {
	path := "../../packs/mystery.json"
	db := loadPackFile(t, path)
	group := db.Conflicts[0].Group
	chain, err := NewGenerator(db, rand.New(rand.NewPCG(5, 5)), 6).Chain(group)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var first []byte
	for i := 0; i < 2; i++ {
		pf, err := NewPlotFile(db, chain, path, group, 5, 6)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "p.json")
		if err := pf.Write(file); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = data
			continue
		}
		if string(data) != string(first) {
			t.Error("two writes of the same plot differ")
		}
	}
}
