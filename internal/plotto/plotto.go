package plotto

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// DB is the parsed Plotto corpus: every conflict with its permutations and the
// links that chain conflicts into a plot.
// Capabilities says what a corpus format promises. A plot is always the same shape;
// what differs between engines is which layers exist at all. Everything that prints
// or judges a plot reads this instead of asking whether a field happens to be empty.
type Capabilities struct {
	Cost         bool // cards name a price
	Threads      bool // sets/pays, bridges and earned endings
	Cast         bool // figures can be drawn
	Heat         bool // a loudness from 1 to 5
	Stages       bool // groups are stages, in order
	EndingFinal  bool // an earned ending finishes the plot instead of marking a stop
	Placeholders bool // {{TOKEN}} values that a background fills
}

type DB struct {
	Meta             Meta              `json:"meta"`
	Language         string            `json:"-"`
	Genre            string            `json:"-"`
	Masterplot       Masterplot        `json:"masterplot"`
	CharacterSymbols []CharacterSymbol `json:"characterSymbols"`
	Conflicts        []Conflict        `json:"conflicts"`
	// Clues and Suspects belong to the mystery layer. A deck without them is
	// simply a deck, so both stay optional.
	// Cast is the figure layer: archetypes per letter and the trait columns that
	// make two figures of the same archetype different people.
	Cast     *Cast     `json:"cast"`
	Clues    []Clue    `json:"clues"`
	Suspects []Suspect `json:"suspects"`

	// Bridges are the pack's answers to an open thread: the line printed above the
	// card that follows while the thread is still open. A corpus without threads
	// simply has none.
	Bridges []Bridge `json:"-"`
	// EndRequires maps an ending number to the threads it needs closed. An ending
	// without requirements keeps the old rule: it is filed under finale cards.
	EndRequires map[int][]string `json:"-"`

	// Format is the loader that read the file, and Caps is what that format
	// promises. A reader must not treat an absent layer as a fault of the corpus.
	Format string       `json:"-"`
	Caps   Capabilities `json:"-"`

	byID        map[string]*Conflict
	byGroup     map[string][]*Conflict
	bClauses    map[int]string
	cClauses    map[int]string
	climaxIndex map[string][]int
}

type Meta struct {
	Source      string         `json:"source"`
	SourceNote  string         `json:"sourceNote"`
	GeneratedAt string         `json:"generatedAt"`
	Counts      map[string]int `json:"counts"`
}

type Clause struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type Masterplot struct {
	AClauses     []Clause            `json:"aClauses"`
	BClauses     []Clause            `json:"bClauses"`
	CClauses     []Clause            `json:"cClauses"`
	BClauseIndex map[string]BIndex   `json:"bClauseIndex"`
	CClauseIndex map[string][]string `json:"cClauseIndex"`
}

// BIndex lists the conflicts that sit under one b-clause.
type BIndex struct {
	Conflicts []string `json:"conflicts"`
	Note      *string  `json:"note"`
}

type CharacterSymbol struct {
	Symbol      string  `json:"symbol"`
	Description string  `json:"description"`
	Gender      string  `json:"gender"`
	RelationOf  *string `json:"relationOf"`
}

// Link points from one permutation to a follow-up conflict. Kind is "ref" for a
// single conflict and "sequence" for a run of them. Transform and Phase describe
// how Plotto rewrites the characters and which of the two variants of the text
// is meant; both are carried but not applied.
type Link struct {
	Raw                string   `json:"raw"`
	Kind               string   `json:"kind"`
	TargetConflict     string   `json:"targetConflict"`
	TargetPermutations []string `json:"targetPermutations"`
	Phase              *string  `json:"phase"`
	Transform          *string  `json:"transform"`
	// Sequence holds the refs of a link of kind "sequence": one entry such as
	// "318; 236; 267" names three conflicts in a row. Such a link carries no
	// targetConflict of its own.
	Sequence []Link `json:"sequence"`
}

type Permutation struct {
	Letter   string `json:"letter"`
	Text     string `json:"text"`
	LeadUps  []Link `json:"leadUps"`
	CarryOns []Link `json:"carryOns"`
}

type Conflict struct {
	ID           string        `json:"id"`
	Group        string        `json:"group"`
	Subgroup     *string       `json:"subgroup"`
	BClause      int           `json:"bClause"`
	Characters   []string      `json:"characters"`
	Permutations []Permutation `json:"permutations"`
	LeadUps      []string      `json:"leadUps"`
	CarryOns     []string      `json:"carryOns"`

	// Situation is the general situation of the item, the line the generator
	// prints above the wording. Plotto keeps it in numbered b-clauses (and
	// BClause names which); a pack writes its own text.
	Situation string   `json:"-"`
	Tags      []string `json:"-"`

	// Cost is what this step takes from someone, one clause. Sets opens a thread,
	// Pays closes one, Heat says how loud the step is (1 quiet .. 5 loud). A
	// corpus that does not use the state layer leaves all four empty.
	Cost string   `json:"-"`
	Sets []string `json:"-"`
	Pays []string `json:"-"`
	Heat int      `json:"-"`
}

// Bridge is a pack's line for an open thread. It is printed above the next card,
// so a step can answer what an earlier step left behind.
type Bridge struct {
	When string `json:"when"`
	Say  string `json:"say"`
}

func (db *DB) build() {
	db.byID = make(map[string]*Conflict, len(db.Conflicts))
	db.byGroup = make(map[string][]*Conflict)
	db.bClauses = make(map[int]string, len(db.Masterplot.BClauses))
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		db.byID[c.ID] = c
		db.byGroup[c.Group] = append(db.byGroup[c.Group], c)
	}
	for _, b := range db.Masterplot.BClauses {
		db.bClauses[b.Number] = b.Text
	}
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		if c.Situation == "" {
			c.Situation = db.bClauses[c.BClause]
		}
	}
	db.cClauses = make(map[int]string, len(db.Masterplot.CClauses))
	for _, c := range db.Masterplot.CClauses {
		db.cClauses[c.Number] = c.Text
	}
	// The corpus files the climax the other way round: every c-clause lists the
	// conflicts that can end in it. Reverse it, so a chain can ask "where can
	// this conflict end?".
	db.climaxIndex = make(map[string][]int)
	for number, conflicts := range db.Masterplot.CClauseIndex {
		n, err := strconv.Atoi(number)
		if err != nil {
			continue
		}
		for _, id := range conflicts {
			db.climaxIndex[id] = append(db.climaxIndex[id], n)
		}
	}
	for id := range db.climaxIndex {
		sort.Ints(db.climaxIndex[id])
	}
	// A link of kind "sequence" names several conflicts in one entry. Expand it
	// into plain refs so that walking the corpus needs one case only.
	for i := range db.Conflicts {
		for j := range db.Conflicts[i].Permutations {
			p := &db.Conflicts[i].Permutations[j]
			p.LeadUps = expandSequences(p.LeadUps)
			p.CarryOns = expandSequences(p.CarryOns)
		}
	}
}

func expandSequences(links []Link) []Link {
	out := make([]Link, 0, len(links))
	for _, l := range links {
		if len(l.Sequence) > 0 {
			out = append(out, expandSequences(l.Sequence)...)
			continue
		}
		if l.Kind == "alt" && l.TargetConflict == "" {
			out = append(out, alternatives(l.Raw)...)
			continue
		}
		// The export holds 51 empty placeholders: raw "", targetConflict null.
		// They name nothing and would read as a broken reference.
		if l.Raw == "" && l.TargetConflict == "" {
			continue
		}
		out = append(out, l)
	}
	return out
}

// alternatives turns a link of kind "alt" into its single refs. The raw text
// reads "1177 or 1178 or 1185"; a segment may carry a character transform
// ("197 ch B to B-3"), so only the leading number is the target.
func alternatives(raw string) []Link {
	var out []Link
	for _, segment := range strings.Split(raw, " or ") {
		fields := strings.Fields(segment)
		if len(fields) == 0 {
			continue
		}
		number := strings.TrimRight(fields[0], ",;")
		if _, err := strconv.Atoi(number); err != nil {
			continue
		}
		out = append(out, Link{Raw: segment, Kind: "ref", TargetConflict: number})
	}
	return out
}

// Conflict returns the conflict with the given id.
func (db *DB) Conflict(id string) (*Conflict, bool) {
	c, ok := db.byID[id]
	return c, ok
}

// IsPack reports whether the corpus is our own card format rather than the
// Plotto export. The two speak differently: a pack has cards and endings, Plotto
// has conflicts and climaxes.
func (db *DB) IsPack() bool {
	return strings.HasPrefix(db.Meta.Source, "plotgen-cards")
}

// Groups returns the three plot groups with their conflict counts, sorted by name.
func (db *DB) Groups() []string {
	names := make([]string, 0, len(db.byGroup))
	for name := range db.byGroup {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// InGroup returns every conflict of one group.
func (db *DB) InGroup(group string) []*Conflict {
	return db.byGroup[group]
}

// BClause returns the text of a masterplot b-clause, the general situation a
// conflict belongs to.
func (db *DB) BClause(n int) string {
	return db.bClauses[n]
}

// CClause returns the text of a masterplot c-clause, one of the fifteen ways a
// plot can end.
func (db *DB) CClause(n int) string {
	return db.cClauses[n]
}

// ClimaxesFor returns the c-clauses the corpus files under one conflict. A
// conflict without an entry can end in any climax.
func (db *DB) ClimaxesFor(id string) []int {
	return db.climaxIndex[id]
}

// CClauseNumbers returns every c-clause number in the corpus, sorted.
func (db *DB) CClauseNumbers() []int {
	numbers := make([]int, 0, len(db.cClauses))
	for n := range db.cClauses {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	return numbers
}

// Subgroups returns the subgroup names of a group, sorted.
func (db *DB) Subgroups(group string) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range db.byGroup[group] {
		if c.Subgroup != nil && !seen[*c.Subgroup] {
			seen[*c.Subgroup] = true
			out = append(out, *c.Subgroup)
		}
	}
	sort.Strings(out)
	return out
}

// Symbol returns the character symbol entry for a letter such as "A" or "A-3".
func (db *DB) Symbol(name string) (CharacterSymbol, bool) {
	i := slices.IndexFunc(db.CharacterSymbols, func(s CharacterSymbol) bool {
		return s.Symbol == name
	})
	if i < 0 {
		return CharacterSymbol{}, false
	}
	return db.CharacterSymbols[i], true
}

// Variants splits a permutation text into the male and the female wording. In
// the source a single asterisk separates them; "**" marks the end of the last one.
func Variants(text string) []string {
	parts := strings.Split(text, " * ")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(strings.TrimRight(p, "*"))
	}
	return parts
}

var reAnnotation = regexp.MustCompile(`\s*\(\s*\d[^)]*\)`)

// Clean removes Plotto's parenthetical annotations, the "(130 ch A to A-2)" hints
// that name alternatives and character transforms. The wording stays untouched.
func Clean(text string) string {
	out := reAnnotation.ReplaceAllString(text, "")
	out = strings.Join(strings.Fields(out), " ")
	out = strings.ReplaceAll(out, " .", ".")
	out = strings.ReplaceAll(out, " ,", ",")
	return strings.TrimSpace(out)
}
