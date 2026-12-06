package plotto

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Die Prompt-Verträge liegen als Schemata neben den Prompts. Ein Schema, das nicht
// mehr parst oder ein Feld vergessen hat, macht die Prompt-Kette wertlos, ohne dass
// es jemandem auffällt - deshalb steht hier ein Test darauf.
func TestTheDeckSchemasAreIntact(t *testing.T) {
	ordner := "../../docs/prompts/deck/schemas"
	lesen := func(name string) map[string]any {
		t.Helper()
		pfad := filepath.Join(ordner, name)
		data, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatalf("%s fehlt: %v", name, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s ist kein JSON: %v", name, err)
		}
		if doc["$schema"] == nil {
			t.Fatalf("%s nennt kein $schema", name)
		}
		return doc
	}

	// Schicht 2: jede Karte trägt die Felder, die der Loader braucht.
	cards := lesen("cards.json")
	req := requiredOf(t, cards, "cards", "items")
	muss := []string{"id", "group", "tags", "situation", "characters", "variants", "heat", "cost", "sets", "pays"}
	for _, feld := range muss {
		if !enthaelt(req, feld) {
			t.Errorf("cards.json: %q fehlt in required", feld)
		}
	}

	// Schicht 3: genau zwölf Enden.
	endings := lesen("endings.json")
	props := endings["properties"].(map[string]any)["endings"].(map[string]any)
	if props["minItems"].(float64) != 12 || props["maxItems"].(float64) != 12 {
		t.Errorf("endings.json erlaubt %v bis %v Enden, erwartet 12", props["minItems"], props["maxItems"])
	}

	// Schicht 4: die sechs Blöcke der Figurenschicht.
	cast := lesen("cast.json")
	castProps := cast["properties"].(map[string]any)["cast"].(map[string]any)
	castReq := requiredOf(t, castProps, "")
	for _, feld := range []string{"archetypes", "traits", "scales", "synthesis", "positions", "bonds"} {
		if !enthaelt(castReq, feld) {
			t.Errorf("cast.json: %q fehlt in required", feld)
		}
	}

	// Schicht 1: mindestens vier Stufen.
	ladder := lesen("ladder.json")
	stages := ladder["properties"].(map[string]any)["stages"].(map[string]any)
	if stages["minItems"].(float64) < 4 {
		t.Errorf("ladder.json erlaubt %v Stufen, das Minimum ist 4", stages["minItems"])
	}

	// Und die vier Prompt-Dateien, auf die das README verweist, müssen da sein.
	for _, name := range []string{"README.md", "01-ladder.md", "02-cards.md", "03-endings.md", "04-cast.md"} {
		if _, err := os.Stat(filepath.Join("../../docs/prompts/deck", name)); err != nil {
			t.Errorf("%s fehlt: %v", name, err)
		}
	}
}

// requiredOf liest die required-Liste, wahlweise eine Ebene tiefer (z.B. items).
func requiredOf(t *testing.T, doc map[string]any, schluessel string, tiefer ...string) []string {
	t.Helper()
	knoten := any(doc)
	if schluessel != "" {
		props, ok := doc["properties"].(map[string]any)
		if !ok {
			t.Fatalf("kein properties-Block")
		}
		knoten = props[schluessel]
	}
	for _, name := range tiefer {
		m, ok := knoten.(map[string]any)
		if !ok {
			t.Fatalf("%q ist kein Objekt", name)
		}
		knoten = m[name]
	}
	m, ok := knoten.(map[string]any)
	if !ok {
		t.Fatalf("kein Objekt am Ende des Pfades")
	}
	roh, ok := m["required"].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(roh))
	for _, r := range roh {
		if s, ok := r.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func enthaelt(liste []string, want string) bool {
	for _, s := range liste {
		if s == want {
			return true
		}
	}
	return false
}
