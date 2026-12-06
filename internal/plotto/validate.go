package plotto

import (
	"fmt"
	"sort"
	"strings"
)

// Problem is one finding of Validate: where it sits and what is wrong.
type Problem struct {
	Where string
	Text  string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s: %s", p.Where, p.Text)
}

// Validate checks a corpus for the invariants the generator relies on. It says
// nothing about quality - a corpus can be valid and dull - but it catches the
// shape errors that would otherwise surface as a silent fallback at the table.
func Validate(db *DB) []Problem {
	var problems []Problem
	seenProblem := map[string]bool{}
	add := func(p Problem) {
		// The same fault often sits on every variant of an item; report it once.
		if seenProblem[p.String()] {
			return
		}
		seenProblem[p.String()] = true
		problems = append(problems, p)
	}

	seen := map[string]bool{}
	for _, c := range db.Conflicts {
		where := fmt.Sprintf("item %q", c.ID)
		if seen[c.ID] {
			add(Problem{where, "duplicate id"})
		}
		seen[c.ID] = true
		if strings.TrimSpace(c.Group) == "" {
			add(Problem{where, "no group, so the item can never be drawn"})
		}
		if strings.TrimSpace(c.Situation) == "" {
			add(Problem{where, "no situation line"})
		}
		hasText := false
		for _, p := range c.Permutations {
			if strings.TrimSpace(p.Text) != "" {
				hasText = true
			}
		}
		if !hasText {
			add(Problem{where, "no wording in any variant"})
		}
		for _, p := range c.Permutations {
			for _, links := range [][]Link{p.LeadUps, p.CarryOns} {
				for _, l := range links {
					if l.TargetConflict == "" {
						add(Problem{where, fmt.Sprintf("empty link %q", l.Raw)})
						continue
					}
					if _, ok := db.Conflict(l.TargetConflict); !ok {
						add(Problem{where,
							fmt.Sprintf("link %q points at %q, which does not exist", l.Raw, l.TargetConflict)})
					}
				}
			}
		}
	}

	switch db.Language {
	case "de", "en":
	case "":
		add(Problem{"corpus", "no language filed (de or en)"})
	default:
		add(Problem{"corpus", fmt.Sprintf("language %q is neither de nor en", db.Language)})
	}

	if len(db.CClauseNumbers()) == 0 {
		add(Problem{"endings", "no ending defined, so every chain falls back"})
	}
	for _, c := range db.Conflicts {
		for _, n := range db.ClimaxesFor(c.ID) {
			if db.CClause(n) == "" {
				add(Problem{
					fmt.Sprintf("item %q", c.ID),
					fmt.Sprintf("ending %d is referenced but has no text", n),
				})
			}
		}
	}
	problems = append(problems, CheckClues(db)...)
	problems = append(problems, CheckCast(db)...)
	problems = append(problems, CheckThreads(db)...)
	return problems
}

// Summary returns a short description of a corpus for the validate report.
func (db *DB) Summary() string {
	groups := db.Groups()
	var b strings.Builder
	fmt.Fprintf(&b, "format: %s\n", db.Meta.Source)
	fmt.Fprintf(&b, "language: %s\n", db.Language)
	if db.Genre != "" {
		fmt.Fprintf(&b, "genre: %s\n", db.Genre)
	}
	fmt.Fprintf(&b, "items: %d in %d groups\n", len(db.Conflicts), len(groups))
	variants := 0
	for _, c := range db.Conflicts {
		variants += len(c.Permutations)
	}
	fmt.Fprintf(&b, "variants: %d\n", variants)
	withEnding := 0
	for _, c := range db.Conflicts {
		if len(db.ClimaxesFor(c.ID)) > 0 {
			withEnding++
		}
	}
	fmt.Fprintf(&b, "endings: %d defined, %d items filed under one\n", len(db.CClauseNumbers()), withEnding)
	sorted := append([]string(nil), groups...)
	sort.Strings(sorted)
	for _, g := range sorted {
		fmt.Fprintf(&b, "  %-22s %4d items\n", g, len(db.InGroup(g)))
	}
	return b.String()
}
