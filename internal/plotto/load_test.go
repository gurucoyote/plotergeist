package plotto

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const packFile = "../../testdata/heist-pack.json"

func loadPack(t *testing.T) *DB {
	t.Helper()
	db, err := Load(packFile)
	if err != nil {
		t.Fatalf("load pack: %v", err)
	}
	return db
}

func TestPackLoadsAsOwnFormat(t *testing.T) {
	db := loadPack(t)
	if db.Meta.Source != "plotgen-cards/1" {
		t.Errorf("format: got %q", db.Meta.Source)
	}
	if got := len(db.Conflicts); got != 6 {
		t.Errorf("items: got %d, want 6", got)
	}
	if got := db.Groups(); len(got) != 3 || got[0] != "Climax" {
		t.Errorf("groups: %v", got)
	}
	if got := len(db.CClauseNumbers()); got != 3 {
		t.Errorf("endings: got %d, want 3", got)
	}
	// The situation comes from the card itself, not from a numbered clause.
	if got := db.Conflicts[0].Situation; got != "A job is offered and the terms are wrong" {
		t.Errorf("situation: %q", got)
	}
}

func TestPackDrawsAPlotWithItsOwnEndings(t *testing.T) {
	db := loadPack(t)
	rnd := rand.New(rand.NewPCG(5, 5))
	chain, err := NewGenerator(db, rnd, 4).Chain("Setup")
	if err != nil {
		t.Fatalf("chain: %v", err)
	}
	if len(chain.Steps) == 0 {
		t.Fatal("empty chain")
	}
	if chain.Steps[0].Group != "Setup" {
		t.Errorf("first step group: %q", chain.Steps[0].Group)
	}
	if chain.Climax.Text == "" {
		t.Error("no ending drawn")
	}
	if !strings.Contains(strings.Join([]string{db.CClause(1), db.CClause(2), db.CClause(3)}, "|"), chain.Climax.Text) {
		t.Errorf("ending %q does not come from the pack", chain.Climax.Text)
	}
}

func TestPackTransformsAreCarried(t *testing.T) {
	db := loadPack(t)
	// Which card the draw starts on is random, so probe seeds until the chain
	// walks the h1 -> h2 link that carries the transform.
	found := ""
	for seed := uint64(0); seed < 60 && found == ""; seed++ {
		chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 4).Chain("Setup")
		if err != nil {
			t.Fatalf("chain: %v", err)
		}
		for _, s := range chain.Steps {
			if s.Transform != "" {
				found = s.Transform
			}
		}
	}
	if found != "ch A to A-2" {
		t.Fatalf("transform not carried, got %q", found)
	}
}

func TestValidateAcceptsThePack(t *testing.T) {
	db := loadPack(t)
	if problems := Validate(db); len(problems) != 0 {
		t.Fatalf("pack should be clean, got %v", problems)
	}
}

func TestValidateAcceptsTheShippedCorpusButNamesItsOneFault(t *testing.T) {
	db := loadReal(t)
	problems := Validate(db)
	if len(problems) != 1 {
		t.Fatalf("want the one known problem, got %v", problems)
	}
	if !strings.Contains(problems[0].String(), "3633") {
		t.Errorf("expected the 3633 fault, got %v", problems[0])
	}
}

func TestValidateFindsBrokenCorpora(t *testing.T) {
	// One card with a link into nowhere, a duplicate id, a card without a group,
	// a card with blank wording, and an ending that names a card that is gone.
	broken := `{"format":"plotgen-cards/1","cards":[
	  {"id":"x","group":"G","situation":"s","variants":[{"text":"t"}],"carryOns":["nowhere"]},
	  {"id":"x","group":"G","situation":"s","variants":[{"text":"t"}]},
	  {"id":"y","group":"","situation":"s","variants":[{"text":"  "}]}
	],"endings":[{"number":1,"text":"end","cards":["gone"]}]}`
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := Load(path)
	if err != nil {
		t.Fatalf("load broken: %v", err)
	}
	problems := Validate(db)
	want := []string{"duplicate id", "does not exist", "no group", "no wording"}
	for _, w := range want {
		hit := false
		for _, p := range problems {
			if strings.Contains(p.String(), w) {
				hit = true
			}
		}
		if !hit {
			t.Errorf("validate missed %q, got %v", w, problems)
		}
	}
}

func TestUnknownFormatIsReported(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	if err := os.WriteFile(path, []byte(`{"hello":"world"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "unknown corpus format") {
		t.Fatalf("want an unknown-format error, got %v", err)
	}
}
