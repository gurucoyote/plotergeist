package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func TestEveryDeckCarriesACastThatChecksOut(t *testing.T) {
	for name, db := range decksOfPacks(t) {
		if db.Cast == nil {
			t.Errorf("deck %q carries no cast, so its figures stay letters", name)
			continue
		}
		for _, p := range CheckCast(db) {
			t.Errorf("%s: %s", name, p)
		}
	}
}

func TestDrawCastGivesOneFigurePerRole(t *testing.T) {
	for name, db := range decksOfPacks(t) {
		figures := DrawCast(db, rand.New(rand.NewPCG(1, 2)))
		if len(figures) != len(db.CharacterSymbols) {
			t.Errorf("%s: %d figures for %d roles", name, len(figures), len(db.CharacterSymbols))
		}
		if len(figures) != len(db.Cast.Archetypes) {
			t.Errorf("%s: %d figures for %d archetype lists", name, len(figures), len(db.Cast.Archetypes))
		}
		for _, f := range figures {
			if f.Archetype == "" {
				t.Errorf("%s: figure %s has no archetype", name, f.Symbol)
			}
			if f.Role == "" {
				t.Errorf("%s: figure %s has no role", name, f.Symbol)
			}
			if len(f.Traits) != len(db.Cast.Traits) {
				t.Errorf("%s: figure %s has %d of %d traits", name, f.Symbol, len(f.Traits), len(db.Cast.Traits))
			}
			for _, tr := range f.Traits {
				if tr.Value == "" || tr.Label == "" {
					t.Errorf("%s: figure %s has an empty trait", name, f.Symbol)
				}
			}
		}
	}
}

// Two figures sharing a weakness reads like a copying error, not like a cast.
func TestACastDoesNotRepeatAValueWithinAColumn(t *testing.T) {
	for name, db := range decksOfPacks(t) {
		for seed := uint64(0); seed < 50; seed++ {
			figures := DrawCast(db, rand.New(rand.NewPCG(seed, seed)))
			for i, list := range db.Cast.Traits {
				if len(list.Values) < len(figures) {
					continue // not enough values to be distinct
				}
				seen := map[string]string{}
				for _, f := range figures {
					v := f.Traits[i].Value
					if other, ok := seen[v]; ok {
						t.Fatalf("%s seed %d: %s and %s share %q", name, seed, other, f.Symbol, v)
					}
					seen[v] = f.Symbol
				}
			}
		}
	}
}

func TestACastIsRepeatable(t *testing.T) {
	db := decksOfPacks(t)["heist"]
	draw := func() string {
		var b strings.Builder
		for _, f := range DrawCast(db, rand.New(rand.NewPCG(9, 9))) {
			b.WriteString(f.Symbol + "=" + f.Archetype + ";")
			for _, tr := range f.Traits {
				b.WriteString(tr.Value + "|")
			}
		}
		return b.String()
	}
	if draw() != draw() {
		t.Fatal("the same seed drew two different casts")
	}
}

func TestTwoSeedsDrawDifferentFigures(t *testing.T) {
	db := decksOfPacks(t)["heist"]
	a := DrawCast(db, rand.New(rand.NewPCG(1, 1)))
	b := DrawCast(db, rand.New(rand.NewPCG(2, 2)))
	same := 0
	for i := range a {
		if a[i].Archetype == b[i].Archetype {
			same++
		}
		for j := range a[i].Traits {
			if a[i].Traits[j].Value == b[i].Traits[j].Value {
				same++
			}
		}
	}
	if same == 0 {
		t.Fatal("two seeds drew the very same cast")
	}
}

// Nobody should have to replace A and B by hand at the table.
func TestTheRosterPutsTheNamesIntoTheText(t *testing.T) {
	figures := []Figure{{Symbol: "A"}, {Symbol: "B"}, {Symbol: "C"}}
	roster := NewRoster(figures, []string{"Rosi Drescher", "Christa Bacher", "Liesel Steiner"})
	cases := []struct{ in, want string }{
		{"A legt die Hand auf Bs Arm.", "Rosi legt die Hand auf Christas Arm."},
		{"C sagt die andere Hälfte.", "Liesel sagt die andere Hälfte."},
		{"Was A gesagt hat, war die halbe Wahrheit.", "Was Rosi gesagt hat, war die halbe Wahrheit."},
		{"Es regnet, und D ist nicht da.", "Es regnet, und D ist nicht da."},
		{"Am Abend", "Am Abend"},
	}
	for _, c := range cases {
		if got := roster.Apply(c.in); got != c.want {
			t.Errorf("%q\n got: %q\nwant: %q", c.in, got, c.want)
		}
	}
	if roster.Name("B") != "Christa Bacher" {
		t.Errorf("full name missing: %q", roster.Name("B"))
	}
	if roster.Name("Z") != "Z" {
		t.Errorf("unknown symbol should stay: %q", roster.Name("Z"))
	}
}

func TestARosterWithoutNamesChangesNothing(t *testing.T) {
	roster := NewRoster([]Figure{{Symbol: "A"}}, nil)
	if !roster.Empty() {
		t.Fatal("a roster without names should be empty")
	}
	if got := roster.Apply("A geht"); got != "A geht" {
		t.Errorf("unexpected change: %q", got)
	}
}

func TestCastCheckCatchesShapeErrors(t *testing.T) {
	db := &DB{
		CharacterSymbols: []CharacterSymbol{{Symbol: "A"}, {Symbol: "B"}},
		Cast: &Cast{
			Traits: []TraitList{
				{Label: "Schwäche", Values: []string{"nur ein Wert"}},
				{Label: "", Values: []string{"a", "b"}},
				{Label: "Zug", Values: []string{"", "b"}},
			},
			Archetypes: []Archetype{
				{Symbol: "A", Values: []string{"a", "b"}},
				{Symbol: "X", Values: []string{"a", "b"}},
			},
		},
	}
	var joined strings.Builder
	for _, p := range CheckCast(db) {
		joined.WriteString(p.String() + "\n")
	}
	for _, want := range []string{
		"fewer than two values",
		"no label",
		"an empty value",
		`no such character in the deck`,
		`no archetypes for "B"`,
	} {
		if !strings.Contains(joined.String(), want) {
			t.Errorf("missing finding %q in:\n%s", want, joined.String())
		}
	}
}

// The romance deck names figures without a gender; its cast has to hold to that
// as well, or the figures would come out as men and women after all.
func TestRomanceCastCarriesNoGender(t *testing.T) {
	db := decksOfPacks(t)["romance"]
	for _, list := range db.Cast.Traits {
		for _, v := range list.Values {
			for _, w := range genderedWords {
				if hasWord(v, w) {
					t.Errorf("cast value %q uses %q", v, w)
				}
			}
		}
	}
	for _, a := range db.Cast.Archetypes {
		for _, v := range a.Values {
			for _, w := range genderedWords {
				if hasWord(v, w) {
					t.Errorf("archetype %q uses %q", v, w)
				}
			}
		}
	}
}
