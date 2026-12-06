package plotto

import (
	"testing"
)

// Die Beispieldatei ist Dokumentation, die laufen muss: sie wird geladen, gegen das
// Deck geprüft und auf ihre Figuren hin angesehen. Ändert sich das Deck, bricht der
// Test - und nicht der Leser.
func TestTheExamplePlotStillLoads(t *testing.T) {
	pf, err := LoadPlotFile("../../examples/heist-plot.json")
	if err != nil {
		t.Fatalf("the example does not load: %v", err)
	}
	if pf.Version != PlotFileVersion {
		t.Errorf("version %q, want %q", pf.Version, PlotFileVersion)
	}
	if err := pf.CheckDeck("../../packs/heist.json"); err != nil {
		t.Fatalf("the example no longer belongs to the heist deck: %v", err)
	}
	db := loadPackFile(t, "../../packs/heist.json")
	if problems := pf.Chain.Check(db); len(problems) > 0 {
		t.Fatalf("the example plot does not hold:\n%s", CheckLines(problems))
	}
	if pf.Cast == nil || len(pf.Cast.Figures) == 0 {
		t.Fatal("the example carries no figures")
	}
	// Die Handarbeit soll sichtbar bleiben: eine Figur trägt einen Trait und eine
	// Position, die so nie gezogen werden.
	if got := pf.Cast.Figures[0].Traits[0].Value; got != "hält Absprachen für ein Gerücht" {
		t.Errorf("the edited trait is gone: %q", got)
	}
	if got := pf.Cast.Figures[0].Position; got != "sitzt zum ersten Mal auf dieser Seite des Tisches" {
		t.Errorf("the edited position is gone: %q", got)
	}
	// Und der Plot ist noch fortsetzbar, sonst zeigt das Beispiel die Schleife nicht.
	if pf.Chain.Climax.Earned {
		t.Error("the example already has an ending, so it cannot show what resuming does")
	}
	if pf.Cast.Background == nil || len(pf.Cast.Background.Values) == 0 {
		t.Error("the example carries no setting")
	}
}
