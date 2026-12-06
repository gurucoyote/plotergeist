package plotto

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// A corpus is loaded as three pieces: the items with their variants and links,
// the clause tables, and the character symbols. Both loaders below produce these
// three, and DB.build turns them into the same lookup tables - so the generator
// never learns which book a corpus came from.
type payload struct {
	Meta       Meta
	Language   string
	Genre      string
	Conflicts  []Conflict
	Masterplot Masterplot
	Symbols    []CharacterSymbol
	Cast       *Cast
	Clues      []Clue
	Suspects   []Suspect
	Bridges    []Bridge
	EndRequire map[int][]string
}

// loader reads one file format. Adding a format means adding a loader, not
// touching the generator.
type loader struct {
	format  string
	matches func(raw []byte) bool
	decode  func(raw []byte) (payload, error)
	// caps is the promise of the format, not of one file: the Plotto export has no
	// cost layer in any of its 1462 conflicts, and no deck is missing one.
	caps Capabilities
}

var loaders = []loader{
	{
		format: "plotto-json", matches: isPlottoExport, decode: decodePlotto,
		// Plotto's output is a long web of moments: no price, no threads, no
		// heat, no figures. A c-clause names the outcome of the last conflict, not
		// the end of the plot, so a Plotto plot may always be continued.
		caps: Capabilities{Stages: true, EndingFinal: false},
	},
	{
		format: "plotgen-cards/1", matches: isCards, decode: decodeCards,
		caps: Capabilities{Cost: true, Threads: true, Cast: true, Heat: true,
			Stages: true, EndingFinal: true, Placeholders: true},
	},
}

// Load reads a corpus file and applies the first loader that recognises it.
func Load(path string) (*DB, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return load(raw, path)
}

func load(raw []byte, path string) (*DB, error) {
	for _, l := range loaders {
		if !l.matches(raw) {
			continue
		}
		p, err := l.decode(raw)
		if err != nil {
			return nil, fmt.Errorf("parse %s as %s: %w", path, l.format, err)
		}
		if len(p.Conflicts) == 0 {
			return nil, fmt.Errorf("%s holds no items", path)
		}
		if p.Meta.Source == "" {
			p.Meta.Source = l.format
		}
		lang := p.Language
		if lang == "" && l.format == "plotto-json" {
			lang = "en"
		}
		caps := l.caps
		if caps.Cast && p.Cast == nil {
			// A deck without figures is legal; the format can draw them, this file
			// does not carry them.
			caps.Cast = false
		}
		db := &DB{
			Format:           l.format,
			Caps:             caps,
			Meta:             p.Meta,
			Language:         lang,
			Genre:            p.Genre,
			Masterplot:       p.Masterplot,
			CharacterSymbols: p.Symbols,
			Conflicts:        p.Conflicts,
			Cast:             p.Cast,
			Clues:            p.Clues,
			Suspects:         p.Suspects,
			Bridges:          p.Bridges,
			EndRequires:      p.EndRequire,
		}
		db.build()
		return db, nil
	}
	return nil, fmt.Errorf("%s: unknown corpus format", path)
}

func isPlottoExport(raw []byte) bool {
	var probe struct {
		Conflicts json.RawMessage `json:"conflicts"`
		Meta      json.RawMessage `json:"meta"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return len(probe.Conflicts) > 0 && len(probe.Meta) > 0
}

func decodePlotto(raw []byte) (payload, error) {
	var d export
	if err := json.Unmarshal(raw, &d); err != nil {
		return payload{}, err
	}
	return payload{Meta: d.Meta, Conflicts: d.Conflicts, Masterplot: d.Masterplot, Symbols: d.CharacterSymbols}, nil
}

// export is the shape of miguelur83/plotto-builder's plotto.json.
type export struct {
	Meta             Meta              `json:"meta"`
	Masterplot       Masterplot        `json:"masterplot"`
	CharacterSymbols []CharacterSymbol `json:"characterSymbols"`
	Conflicts        []Conflict        `json:"conflicts"`
}

func isCards(raw []byte) bool {
	return bytes.Contains(raw, []byte(`"format"`)) && bytes.Contains(raw, []byte(`plotgen-cards/`))
}

// Card is one item of the general format: a situation with variants and links to
// the cards that may follow. Nothing in it is Plotto-specific, so a genre pack is
// only data.
type Card struct {
	ID         string     `json:"id"`
	Group      string     `json:"group"`
	Subgroup   string     `json:"subgroup"`
	Tags       []string   `json:"tags"`
	Cost       string     `json:"cost"`
	Sets       []string   `json:"sets"`
	Pays       []string   `json:"pays"`
	Heat       int        `json:"heat"`
	Situation  string     `json:"situation"`
	Characters []string   `json:"characters"`
	Variants   []Variant  `json:"variants"`
	LeadUps    []CardLink `json:"leadUps"`
	CarryOns   []CardLink `json:"carryOns"`
}

// Variant is one wording of a card.
type Variant struct {
	Letter string `json:"letter"`
	Text   string `json:"text"`
}

// CardLink is a plain target ("h2") or an object with a character transform.
type CardLink struct {
	To        string `json:"to"`
	Transform string `json:"transform"`
}

// UnmarshalJSON accepts both the short string form and the object form.
func (c *CardLink) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		c.To = s
		return nil
	}
	type plain CardLink
	var p plain
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	*c = CardLink(p)
	return nil
}

// EndCard is one way a pack can end, with the cards that lead into it.
type EndCard struct {
	Number int      `json:"number"`
	Text   string   `json:"text"`
	Cards  []string `json:"cards"`
	// Requires names the threads that have to be closed before this ending is
	// earned. An ending without requirements falls back on the card rule.
	Requires []string `json:"requires"`
}

// Pack is the file shape of the general format.
type Pack struct {
	Format   string            `json:"format"`
	Name     string            `json:"name"`
	Language string            `json:"language"`
	Genre    string            `json:"genre"`
	Symbols  []CharacterSymbol `json:"symbols"`
	Cards    []Card            `json:"cards"`
	Endings  []EndCard         `json:"endings"`
	Bridges  []Bridge          `json:"bridges"`
	Cast     *Cast             `json:"cast"`
	Clues    []Clue            `json:"clues"`
	Suspects []Suspect         `json:"suspects"`
}

func decodeCards(raw []byte) (payload, error) {
	var p Pack
	if err := json.Unmarshal(raw, &p); err != nil {
		return payload{}, err
	}
	out := payload{Symbols: p.Symbols, Language: p.Language, Genre: p.Genre, Cast: p.Cast,
		Clues: p.Clues, Suspects: p.Suspects,
		Meta: Meta{Source: p.Format, Counts: map[string]int{}}}
	index := map[string][]string{}
	out.Bridges = p.Bridges
	out.EndRequire = map[int][]string{}
	for _, e := range p.Endings {
		out.Masterplot.CClauses = append(out.Masterplot.CClauses, Clause{Number: e.Number, Text: e.Text})
		if len(e.Requires) > 0 {
			out.EndRequire[e.Number] = e.Requires
		}
		for _, id := range e.Cards {
			index[strconv.Itoa(e.Number)] = append(index[strconv.Itoa(e.Number)], id)
		}
	}
	if out.Masterplot.CClauseIndex == nil {
		out.Masterplot.CClauseIndex = map[string][]string{}
	}
	out.Masterplot.CClauseIndex = index
	for _, c := range p.Cards {
		conflict := Conflict{
			ID:         c.ID,
			Group:      c.Group,
			BClause:    0,
			Characters: c.Characters,
			Situation:  c.Situation,
			Tags:       c.Tags,
			Cost:       c.Cost,
			Sets:       c.Sets,
			Pays:       c.Pays,
			Heat:       c.Heat,
		}
		if c.Subgroup != "" {
			sub := c.Subgroup
			conflict.Subgroup = &sub
		}
		for _, v := range c.Variants {
			per := Permutation{Letter: v.Letter, Text: v.Text}
			per.LeadUps = cardLinks(c.LeadUps)
			per.CarryOns = cardLinks(c.CarryOns)
			conflict.Permutations = append(conflict.Permutations, per)
		}
		if len(conflict.Permutations) == 0 {
			// A card without wording still has to be walkable; give it one
			// empty variant so the generator can pick it.
			conflict.Permutations = []Permutation{{}}
		}
		out.Conflicts = append(out.Conflicts, conflict)
	}
	return out, nil
}

func cardLinks(in []CardLink) []Link {
	out := make([]Link, 0, len(in))
	for _, l := range in {
		link := Link{Raw: l.To, Kind: "ref", TargetConflict: l.To}
		if l.Transform != "" {
			t := l.Transform
			link.Transform = &t
		}
		out = append(out, link)
	}
	return out
}
