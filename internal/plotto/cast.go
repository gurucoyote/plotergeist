package plotto

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// A cast turns the letters a deck uses into people. It takes the idea of
// DiversePerspectives: several independent lists, one value from each, and the
// combination is a figure nobody would have written down. Two figures rarely
// collide, because each list multiplies the others.
//
// What it does not do is join the values into a sentence. German declension
// breaks as soon as a list value has to fit an invented frame, so the traits stay
// labelled lines on a card: the table reads "Schwäche: ...", not a sentence the
// generator made up.
type Cast struct {
	Traits     []TraitList `json:"traits"`
	Archetypes []Archetype `json:"archetypes"`
}

// TraitList is one column of the dossier: a label and the values it can take.
type TraitList struct {
	Label  string   `json:"label"`
	Values []string `json:"values"`
}

// Archetype is the column that belongs to one letter of the deck: who that figure
// is before any trait is drawn.
type Archetype struct {
	Symbol string   `json:"symbol"`
	Values []string `json:"values"`
}

// Figure is one drawn person: its letter, its archetype and one value per list.
type Figure struct {
	Symbol    string
	Role      string
	Archetype string
	Traits    []FigureTrait
}

type FigureTrait struct {
	Label string
	Value string
}

// Roster puts the drawn names into the card texts, so nobody has to replace A and B
// by hand at the table.
type Roster struct {
	bySymbol map[string]string
	patterns []struct {
		re   *regexp.Regexp
		name string
	}
}

// skipWords are words a symbol would otherwise eat. "Es" is the German word for
// "it" and looks exactly like the symbol E with a genitive s.
var skipWords = map[string]bool{"Es": true}

// NewRoster pairs the figures of a cast with drawn names. Fewer names than figures
// is allowed: the last ones keep their letter instead of getting a wrong name.
func NewRoster(figures []Figure, names []string) *Roster {
	r := &Roster{bySymbol: map[string]string{}}
	for i, f := range figures {
		if i >= len(names) || f.Symbol == "" || names[i] == "" {
			continue
		}
		r.bySymbol[f.Symbol] = names[i]
		// The cards use the given name only: "Rosi legt die Hand auf Christas Arm"
		// reads as play, while the full name belongs in the cast list.
		short := names[i]
		if cut, _, ok := strings.Cut(short, " "); ok {
			short = cut
		}
		// A symbol appears as "A" and as "As" (the genitive the deck writes without
		// an apostrophe), so both have to be caught in one pattern.
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(f.Symbol) + `(s?)\b`)
		r.patterns = append(r.patterns, struct {
			re   *regexp.Regexp
			name string
		}{re, short})
	}
	return r
}

// Name is the full name of a symbol, or the symbol itself when it has none.
func (r *Roster) Name(symbol string) string {
	if r == nil {
		return symbol
	}
	if name, ok := r.bySymbol[symbol]; ok {
		return name
	}
	return symbol
}

// Empty reports whether the roster would change nothing.
func (r *Roster) Empty() bool { return r == nil || len(r.patterns) == 0 }

// Apply replaces the figure letters with their names.
func (r *Roster) Apply(s string) string {
	if r.Empty() {
		return s
	}
	for _, p := range r.patterns {
		s = p.re.ReplaceAllStringFunc(s, func(m string) string {
			if skipWords[m] {
				return m
			}
			if strings.HasSuffix(m, "s") {
				return p.name + "s"
			}
			return p.name
		})
	}
	return s
}

// DrawnCast fills every role of the deck with a figure. Values are drawn per
// figure, not per deck: the archetypes and the traits of A and B are independent,
// which is what makes the cast feel assembled rather than repeated.
func DrawCast(db *DB, rng *rand.Rand) []Figure {
	if db.Cast == nil {
		return nil
	}
	roleOf := map[string]string{}
	for _, s := range db.CharacterSymbols {
		roleOf[s.Symbol] = s.Description
	}
	// Each trait list is drawn without repetition across the figures: with five
	// figures and five values, two of them sharing a weakness reads like a copying
	// error, not like characterisation.
	orders := make([][]int, len(db.Cast.Traits))
	for i, t := range db.Cast.Traits {
		orders[i] = rng.Perm(len(t.Values))
	}
	var out []Figure
	for n, a := range db.Cast.Archetypes {
		f := Figure{
			Symbol:    a.Symbol,
			Role:      roleOf[a.Symbol],
			Archetype: a.Values[rng.IntN(len(a.Values))],
		}
		for i, t := range db.Cast.Traits {
			order := orders[i]
			f.Traits = append(f.Traits, FigureTrait{
				Label: t.Label,
				Value: t.Values[order[n%len(order)]],
			})
		}
		out = append(out, f)
	}
	return out
}

// CheckCast reports the shape errors of the cast section.
func CheckCast(db *DB) []Problem {
	if db.Cast == nil {
		return nil
	}
	var problems []Problem
	known := map[string]bool{}
	for _, s := range db.CharacterSymbols {
		known[s.Symbol] = true
	}
	if len(db.Cast.Traits) == 0 {
		problems = append(problems, Problem{"cast", "no trait list, so every figure would be only its archetype"})
	}
	seenLabel := map[string]bool{}
	for _, t := range db.Cast.Traits {
		where := fmt.Sprintf("cast trait %q", t.Label)
		if strings.TrimSpace(t.Label) == "" {
			problems = append(problems, Problem{where, "no label"})
			continue
		}
		if seenLabel[t.Label] {
			problems = append(problems, Problem{where, "duplicate label"})
		}
		seenLabel[t.Label] = true
		if len(t.Values) < 2 {
			problems = append(problems, Problem{where, "fewer than two values, so the column always says the same"})
		}
		for _, v := range t.Values {
			if strings.TrimSpace(v) == "" {
				problems = append(problems, Problem{where, "an empty value"})
			}
		}
	}
	seenSymbol := map[string]bool{}
	for _, a := range db.Cast.Archetypes {
		where := fmt.Sprintf("cast archetypes %q", a.Symbol)
		if !known[a.Symbol] {
			problems = append(problems, Problem{where, "no such character in the deck"})
		}
		if seenSymbol[a.Symbol] {
			problems = append(problems, Problem{where, "duplicate symbol"})
		}
		seenSymbol[a.Symbol] = true
		if len(a.Values) < 2 {
			problems = append(problems, Problem{where, "fewer than two archetypes, so the figure is always the same"})
		}
		for _, v := range a.Values {
			if strings.TrimSpace(v) == "" {
				problems = append(problems, Problem{where, "an empty archetype"})
			}
		}
	}
	// A figure without an archetype would come out as a letter with traits, which
	// is exactly what this layer is meant to replace.
	for _, s := range db.CharacterSymbols {
		if !seenSymbol[s.Symbol] {
			problems = append(problems, Problem{"cast",
				fmt.Sprintf("no archetypes for %q, so that figure would stay a letter", s.Symbol)})
		}
	}
	return problems
}
