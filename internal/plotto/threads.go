package plotto

import (
	"fmt"
	"sort"
	"strings"
)

// CheckThreads reports the shape faults of the state layer: the threads a card
// opens and closes, its heat, the bridges the pack offers and the threads an
// ending needs closed.
//
// A corpus that does not use the layer has no threads, no bridges and no heat, so
// this check reports nothing for it. That is what keeps the Plotto export and the
// older packs loading.
func CheckThreads(db *DB) []Problem {
	var problems []Problem
	if len(db.Bridges) == 0 && len(db.EndRequires) == 0 && !anyThread(db) {
		return nil
	}
	sets := map[string]int{}
	pays := map[string]int{}
	for _, c := range db.Conflicts {
		where := fmt.Sprintf("item %q", c.ID)
		if c.Heat < 0 || c.Heat > 5 {
			problems = append(problems, Problem{where,
				fmt.Sprintf("heat %d is outside 1..5", c.Heat)})
		}
		if c.Cost != "" && strings.TrimSpace(c.Cost) == "" {
			problems = append(problems, Problem{where, "a cost that is only whitespace"})
		}
		for _, t := range c.Sets {
			if strings.TrimSpace(t) == "" {
				problems = append(problems, Problem{where, "an empty thread name in sets"})
				continue
			}
			sets[t]++
		}
		for _, t := range c.Pays {
			if strings.TrimSpace(t) == "" {
				problems = append(problems, Problem{where, "an empty thread name in pays"})
				continue
			}
			pays[t]++
		}
	}
	// A thread that is opened and never closed hangs over every plot that takes
	// the card, and no ending can ever be earned on it.
	for _, t := range sortedKeys(sets) {
		if pays[t] == 0 {
			problems = append(problems, Problem{"threads",
				fmt.Sprintf("%q is opened by %d item(s) and closed by none, so it can never be paid", t, sets[t])})
		}
	}
	// A card that closes a thread nobody opens is bookkeeping that never fires.
	for _, t := range sortedKeys(pays) {
		if sets[t] == 0 {
			problems = append(problems, Problem{"threads",
				fmt.Sprintf("%q is closed by %d item(s) and opened by none", t, pays[t])})
		}
	}
	for _, b := range db.Bridges {
		if strings.TrimSpace(b.When) == "" {
			problems = append(problems, Problem{"bridges", "a bridge without a thread"})
			continue
		}
		if sets[b.When] == 0 {
			problems = append(problems, Problem{"bridges",
				fmt.Sprintf("bridges %q, which no card opens", b.When)})
		}
		if strings.TrimSpace(b.Say) == "" {
			problems = append(problems, Problem{"bridges",
				fmt.Sprintf("the bridge for %q has no text", b.When)})
		}
	}
	numbers := make([]int, 0, len(db.EndRequires))
	for n := range db.EndRequires {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	for _, n := range numbers {
		if db.CClause(n) == "" {
			problems = append(problems, Problem{"endings",
				fmt.Sprintf("ending %d has requirements but no text", n)})
		}
		for _, t := range db.EndRequires[n] {
			if sets[t] == 0 {
				problems = append(problems, Problem{"endings",
					fmt.Sprintf("ending %d requires %q, which no card opens", n, t)})
			}
		}
	}
	return problems
}

func anyThread(db *DB) bool {
	for _, c := range db.Conflicts {
		if len(c.Sets) > 0 || len(c.Pays) > 0 {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
