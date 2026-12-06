package plotto

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// A cast turns the letters a deck uses into people. It takes the idea of
// DiversePerspectives: several independent lists, one value from each, and the
// combination is a figure nobody would have written down.
//
// DiversePerspectives gets its depth from two things: breadth (many lists, and
// bipolar scales drawn with a magnitude) and an essay that reconciles the values
// into a life story. plotergeist may not use model text, so the essay is replaced by
// Synthesis rules: pack-authored clauses that only appear when several drawn
// values meet, and that explain how one person lives with the contradiction.
//
// The values are predicates, never noun phrases: a trait is a third-person verb
// phrase ("redet leise, wenn es wichtig wird"), a scale value is a predicate
// adjective ("sehr offen"). Printed as dossier fragments under the figure's name,
// they need no declension, which is what keeps a German sentence intact.
type Cast struct {
	Traits     []TraitList `json:"traits"`
	Scales     []Scale     `json:"scales"`
	Magnitudes []string    `json:"magnitudes"`
	Synthesis  []Synthesis `json:"synthesis"`
	Positions  []string    `json:"positions"`
	Bonds      []string    `json:"bonds"`
	Archetypes []Archetype `json:"archetypes"`
}

// TraitList is one column of the dossier: a label and the values it can take.
type TraitList struct {
	Label  string   `json:"label"`
	Values []string `json:"values"`
}

// Scale is a bipolar pair drawn with a magnitude, like DiversePerspectives'
// "I am moderately generous". Both poles have to be predicate adjectives, so the
// printed value fits every gender and needs no article.
type Scale struct {
	Label string `json:"label"`
	Low   string `json:"low"`
	High  string `json:"high"`
}

// Values returns every printable value of the scale, low pole first, one per
// magnitude. Drawing from this list makes the magnitude part of the draw instead
// of a decoration.
func (s Scale) Values(magnitudes []string) []string {
	out := make([]string, 0, 2*len(magnitudes))
	for _, m := range magnitudes {
		out = append(out, m+" "+s.Low, m+" "+s.High)
	}
	return out
}

// Synthesis is the stand-in for DiversePerspectives' essay. When holds labels and
// the exact printed values, Say is a third-person verb phrase that then follows
// the figure's name. The map is only a set of conditions, and matching walks the
// rules in file order, so the same seed always picks the same clause.
type Synthesis struct {
	When map[string]string `json:"when"`
	Say  string            `json:"say"`
}

// Archetype is the column that belongs to one letter of the deck: who that figure
// is before any trait is drawn.
type Archetype struct {
	Symbol string   `json:"symbol"`
	Values []string `json:"values"`
}

// Figure is one drawn person: its letter, its archetype, one value per list, and
// the lines the pack derives from them.
type Figure struct {
	Symbol    string        `json:"symbol"`
	Role      string        `json:"role"`
	Archetype string        `json:"archetype"`
	Traits    []FigureTrait `json:"traits"`
	Scales    []FigureTrait `json:"scales"`
	// Synthesis holds the clauses the pack derives from the drawn values, in file
	// order. Up to two: one contradiction and one consequence is the most a figure
	// can carry without the dossier turning into a speech.
	Synthesis []string `json:"synthesis,omitempty"`
	Position  string   `json:"position"`
	Bond      string   `json:"bond"`
	// BondOther is the symbol of the figure the bond names. The roster fills in
	// the short name at print time.
	BondOther string `json:"bond_other,omitempty"`
}

type FigureTrait struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Roster puts the drawn names into the card texts, so nobody has to replace A and B
// by hand at the table.
type Roster struct {
	bySymbol map[string]string
	shorts   map[string]string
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
	r := &Roster{bySymbol: map[string]string{}, shorts: map[string]string{}}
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
		r.shorts[f.Symbol] = short
		// A symbol appears as "A" and as "As" (the genitive the deck writes without
		// an apostrophe), so both have to be caught in one pattern.
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(f.Symbol) + `(s?)\b`)
		r.patterns = append(r.patterns, struct {
			re   *regexp.Regexp
			name string
		}{re, short})
		// Plotto writes a transformed figure as "A-2". The figure is the same person,
		// so the name carries over and the suffix stays readable: "Kai-2".
		reSuffix := regexp.MustCompile(`\b` + regexp.QuoteMeta(f.Symbol) + `-(\d+)\b`)
		r.patterns = append(r.patterns, struct {
			re   *regexp.Regexp
			name string
		}{reSuffix, short + "-$1"})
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

// Short is the given name of a symbol, or the symbol itself when it has none. A
// bond names another figure by this, because a full name inside a clause reads
// like a form and not like a memory.
func (r *Roster) Short(symbol string) string {
	if r == nil {
		return symbol
	}
	if name, ok := r.shorts[symbol]; ok {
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

// CastFile is the shape of a cast on disk: the figures plus the symbols they are
// drawn for. It exists so a corpus that is not ours - the Plotto export - can be
// given figures without editing the corpus, and so an English cast can sit next to
// an English corpus.
type CastFile struct {
	Format   string            `json:"format"`
	Language string            `json:"language"`
	Note     string            `json:"note"`
	Symbols  []CharacterSymbol `json:"symbols"`
	Cast     *Cast             `json:"cast"`
}

// LoadCast reads a cast file and hands back the figures and the symbols they belong
// to. A cast that names no archetypes is refused: it would draw nothing and print
// an empty roster.
func LoadCast(path string) (*Cast, []CharacterSymbol, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, "", err
	}
	var cf CastFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return nil, nil, "", fmt.Errorf("parse %s as a cast: %w", path, err)
	}
	if cf.Cast == nil || len(cf.Cast.Archetypes) == 0 {
		return nil, nil, "", fmt.Errorf("%s names no figures", path)
	}
	if len(cf.Symbols) == 0 {
		return nil, nil, "", fmt.Errorf("%s names no symbols, so the figures have no roles", path)
	}
	return cf.Cast, cf.Symbols, cf.Language, nil
}

// AttachCast puts a cast onto a corpus in memory. The corpus file is not touched:
// Plotto's export is data we do not edit, and a cast is our own text.
func (db *DB) AttachCast(cast *Cast, symbols []CharacterSymbol) {
	db.Cast = cast
	if len(symbols) > 0 {
		db.CharacterSymbols = symbols
	}
	db.Caps.Cast = true
}

// DrawCast fills every role of the deck with a figure. Values are drawn per
// figure, not per deck: the archetypes, traits and scales of A and B are
// independent, which is what makes the cast feel assembled rather than repeated.
func DrawCast(db *DB, rng *rand.Rand) []Figure {
	if db.Cast == nil {
		return nil
	}
	c := db.Cast
	roleOf := map[string]string{}
	for _, s := range db.CharacterSymbols {
		roleOf[s.Symbol] = s.Description
	}
	// Each list is drawn without repetition across the figures: with five figures
	// and five values, two of them sharing a weakness reads like a copying error,
	// not like characterisation.
	orders := make([][]int, len(c.Traits))
	for i, t := range c.Traits {
		orders[i] = rng.Perm(len(t.Values))
	}
	// A scale has 2*magnitudes printable values, so a cast of five can occupy five
	// different points of the same scale without falling back on the same word.
	scaleOrders := make([][]string, len(c.Scales))
	for i, s := range c.Scales {
		values := s.Values(c.Magnitudes)
		perm := rng.Perm(len(values))
		ordered := make([]string, len(values))
		for j, k := range perm {
			ordered[j] = values[k]
		}
		scaleOrders[i] = ordered
	}
	positionOrder := rng.Perm(len(c.Positions))
	bondOrder := rng.Perm(len(c.Bonds))
	var out []Figure
	for n, a := range c.Archetypes {
		f := Figure{
			Symbol:    a.Symbol,
			Role:      roleOf[a.Symbol],
			Archetype: a.Values[rng.IntN(len(a.Values))],
		}
		for i, t := range c.Traits {
			order := orders[i]
			f.Traits = append(f.Traits, FigureTrait{
				Label: t.Label,
				Value: t.Values[order[n%len(order)]],
			})
		}
		for i, s := range c.Scales {
			order := scaleOrders[i]
			if len(order) == 0 {
				continue
			}
			f.Scales = append(f.Scales, FigureTrait{
				Label: s.Label,
				Value: order[n%len(order)],
			})
		}
		if len(c.Positions) > 0 {
			f.Position = c.Positions[positionOrder[n%len(positionOrder)]]
		}
		if len(c.Bonds) > 0 {
			f.Bond = c.Bonds[bondOrder[n%len(bondOrder)]]
		}
		out = append(out, f)
	}
	// A bond names another figure, so it can only be resolved once the whole cast
	// exists. It never points at its own figure.
	for i := range out {
		if out[i].Bond == "" || len(out) < 2 {
			continue
		}
		j := (i + 1 + rng.IntN(len(out)-1)) % len(out)
		out[i].BondOther = out[j].Symbol
	}
	// The synthesis clause comes last: it reads the values the figure ended up
	// with, so it can never describe a value that was not drawn.
	for i := range out {
		out[i].Synthesis = syntheses(c.Synthesis, out[i], 2)
	}
	return out
}

// figureValues is the label to printed value map a synthesis rule matches
// against. Traits and scales share the namespace, and CheckCast refuses a
// duplicate label, so one map is enough.
func figureValues(f Figure) map[string]string {
	values := map[string]string{}
	for _, t := range f.Traits {
		values[t.Label] = t.Value
	}
	for _, s := range f.Scales {
		values[s.Label] = s.Value
	}
	return values
}

// syntheses returns the clauses of the first rules whose conditions all hold, up
// to limit. File order, not map order, decides which ones win, so the pack can put
// the contradiction rules first and the plain consequences after them.
func syntheses(rules []Synthesis, f Figure, limit int) []string {
	if limit <= 0 {
		return nil
	}
	values := figureValues(f)
	var out []string
	for _, rule := range rules {
		if len(rule.When) == 0 {
			continue
		}
		matched := true
		for label, want := range rule.When {
			if values[label] != want {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, rule.Say)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}

// CheckCast reports the shape errors of the cast section.
func CheckCast(db *DB) []Problem {
	if db.Cast == nil {
		return nil
	}
	c := db.Cast
	var problems []Problem
	known := map[string]bool{}
	for _, s := range db.CharacterSymbols {
		known[s.Symbol] = true
	}
	if len(c.Traits) == 0 && len(c.Scales) == 0 {
		problems = append(problems, Problem{"cast", "no trait list and no scale, so every figure would be only its archetype"})
	}
	// labels is what a synthesis rule may name, and its values are what it may
	// match. The namespace is shared between traits and scales on purpose, so a
	// duplicate would make the rule ambiguous.
	labels := map[string][]string{}
	seenLabel := map[string]bool{}
	labelProblem := func(where, label string) {
		if strings.TrimSpace(label) == "" {
			problems = append(problems, Problem{where, "no label"})
			return
		}
		if seenLabel[label] {
			problems = append(problems, Problem{where, "duplicate label"})
		}
		seenLabel[label] = true
	}
	for _, t := range c.Traits {
		where := fmt.Sprintf("cast trait %q", t.Label)
		labelProblem(where, t.Label)
		if len(t.Values) < 2 {
			problems = append(problems, Problem{where, "fewer than two values, so the column always says the same"})
		}
		for _, v := range t.Values {
			if strings.TrimSpace(v) == "" {
				problems = append(problems, Problem{where, "an empty value"})
			}
		}
		labels[t.Label] = t.Values
	}
	for _, s := range c.Scales {
		where := fmt.Sprintf("cast scale %q", s.Label)
		labelProblem(where, s.Label)
		if strings.TrimSpace(s.Low) == "" || strings.TrimSpace(s.High) == "" {
			problems = append(problems, Problem{where, "a scale needs both poles"})
		}
		if s.Low == s.High && s.Low != "" {
			problems = append(problems, Problem{where, "both poles are the same word"})
		}
		if len(c.Magnitudes) != 3 {
			// Three strengths is what DiversePerspectives uses (mildly, moderately,
			// extremely), and the printed value is magnitude plus pole.
			problems = append(problems, Problem{where,
				fmt.Sprintf("%d magnitudes, a scale needs exactly three", len(c.Magnitudes))})
		}
		for _, m := range c.Magnitudes {
			if strings.TrimSpace(m) == "" {
				problems = append(problems, Problem{"cast magnitudes", "an empty magnitude"})
			}
		}
		labels[s.Label] = s.Values(c.Magnitudes)
	}
	for _, rule := range c.Synthesis {
		where := "cast synthesis"
		if len(rule.When) == 0 {
			problems = append(problems, Problem{where, "a rule without a condition would always fire"})
			continue
		}
		if strings.TrimSpace(rule.Say) == "" {
			problems = append(problems, Problem{where, "a rule without a clause"})
		}
		for label, want := range rule.When {
			values, ok := labels[label]
			if !ok {
				problems = append(problems, Problem{where,
					fmt.Sprintf("the condition names %q, which no trait or scale defines", label)})
				continue
			}
			found := false
			for _, v := range values {
				if v == want {
					found = true
					break
				}
			}
			if !found {
				problems = append(problems, Problem{where,
					fmt.Sprintf("%q can never be %q", label, want)})
			}
		}
	}
	for _, list := range []struct {
		name   string
		values []string
	}{{"positions", c.Positions}, {"bonds", c.Bonds}} {
		if len(list.values) == 0 {
			continue
		}
		if len(list.values) < 2 {
			problems = append(problems, Problem{"cast " + list.name,
				"fewer than two values, so every figure shares the same line"})
		}
		for _, v := range list.values {
			if strings.TrimSpace(v) == "" {
				problems = append(problems, Problem{"cast " + list.name, "an empty value"})
			}
		}
	}
	seenSymbol := map[string]bool{}
	for _, a := range c.Archetypes {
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
