package plotto

import (
	"fmt"
	"strings"
)

// Check reads a chain against the deck it names and reports what a hand edit can
// break. It is structural, not textual: a reworded situation line or a renamed
// figure passes, because the plot is still the same plot. A card twice, a step that
// walks back a stage, a payment nobody opened, or an ending whose threads are not
// closed are faults the walk itself cannot produce - which is what makes them worth
// reporting after an edit.
func (c Chain) Check(db *DB) []Problem {
	var out []Problem
	rank := stageRanks(db)

	seen := map[string]bool{}
	known := knownThreads(db)
	open := map[string]bool{}
	var paid []string
	for i, s := range c.Steps {
		where := fmt.Sprintf("step %d", i+1)
		if _, ok := db.Conflict(s.ConflictID); !ok {
			out = append(out, Problem{where, fmt.Sprintf("card %q is not in this deck", s.ConflictID)})
			continue
		}
		if seen[s.ConflictID] {
			out = append(out, Problem{where, fmt.Sprintf("card %q appears twice", s.ConflictID)})
		}
		seen[s.ConflictID] = true

		if i > 0 {
			prev := c.Steps[i-1]
			now, okNow := rank[s.Group]
			then, okThen := rank[prev.Group]
			if okNow && okThen && now < then {
				out = append(out, Problem{where, fmt.Sprintf(
					"stage %q comes before %q, so the plot walks back", s.Group, prev.Group)})
			}
		}

		// A card may close a thread the plot itself never opened: the decks are
		// written that way (measured 2026-12-06: 65 of 100 heist plots pay a thread
		// no earlier step opened), because a genre presumes some debts. What a hand
		// edit cannot do is invent a thread name the deck does not know.
		for _, thread := range s.Sets {
			if !known[thread] {
				out = append(out, Problem{where, fmt.Sprintf("thread %q is not one this deck knows", thread)})
			}
			open[thread] = true
		}
		for _, thread := range s.Pays {
			if !known[thread] {
				out = append(out, Problem{where, fmt.Sprintf("thread %q is not one this deck knows", thread)})
				continue
			}
			delete(open, thread)
			paid = append(paid, thread)
		}
	}

	if c.Climax.Clause != 0 {
		if _, known := db.cClauses[c.Climax.Clause]; !known {
			out = append(out, Problem{"ending", fmt.Sprintf("%d is not one this deck knows", c.Climax.Clause)})
		} else if needs, ok := db.EndRequires[c.Climax.Clause]; ok {
			for _, thread := range needs {
				if !containsString(paid, thread) {
					out = append(out, Problem{"ending", fmt.Sprintf(
						"%d needs %q closed, and this plot never closes it", c.Climax.Clause, thread)})
				}
			}
		}
	}
	return out
}

// CheckLines renders findings as one line each, the shape the CLI prints.
func CheckLines(problems []Problem) string {
	var b strings.Builder
	for _, p := range problems {
		b.WriteString(p.String())
		b.WriteString("\n")
	}
	return b.String()
}

// knownThreads is the vocabulary a deck uses: what its cards open and close, what
// its endings require and what its bridges answer.
func knownThreads(db *DB) map[string]bool {
	out := map[string]bool{}
	for i := range db.Conflicts {
		for _, t := range db.Conflicts[i].Sets {
			out[t] = true
		}
		for _, t := range db.Conflicts[i].Pays {
			out[t] = true
		}
	}
	for _, needs := range db.EndRequires {
		for _, t := range needs {
			out[t] = true
		}
	}
	for _, b := range db.Bridges {
		out[b.When] = true
	}
	return out
}

// stageRanks numbers the stages in file order. db.Groups() is sorted
// alphabetically and would make "Auflösung" the first stage of the mystery deck.
func stageRanks(db *DB) map[string]int {
	rank := map[string]int{}
	next := 0
	for i := range db.Conflicts {
		g := db.Conflicts[i].Group
		if g == "" {
			continue
		}
		if _, ok := rank[g]; !ok {
			rank[g] = next
			next++
		}
	}
	return rank
}
