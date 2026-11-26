package plotto

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
)

// A clue is one trace laid openly on the table. It says what was found, not who
// did it: a clue that names the guilty party would end the case before the
// players have told it. Loose Brindlewood Bay thinking: the clues belong to
// nobody in advance, they gain meaning when the table builds its theory.
type Clue struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Weight is "hard" for a trace that cannot be explained away and "soft" for
	// one that supports more than one reading.
	Weight   string   `json:"weight"`
	PointsTo []string `json:"pointsTo"`
	// Stage is the part of the plot the clue usually turns up in. It is a hint
	// for the table, not a rule the generator enforces.
	Stage string `json:"stage"`
}

// Value is what the clue adds to a theory: a hard trace counts two, a soft one
// counts one.
func (c Clue) Value() int {
	if c.Weight == "hard" {
		return 2
	}
	return 1
}

// A suspect is one person the table may accuse, with the statements that person
// makes. Every statement is public; the table decides which of them a clue
// contradicts.
type Suspect struct {
	Symbol     string   `json:"symbol"`
	Name       string   `json:"name"`
	Statements []string `json:"statements"`
}

// Suspect returns the suspect for a symbol.
func (db *DB) Suspect(symbol string) (Suspect, bool) {
	for _, s := range db.Suspects {
		if s.Symbol == symbol {
			return s, true
		}
	}
	return Suspect{}, false
}

// DrawClues picks n clues for one case. Every suspect that has clues gets at
// least one, as long as n is large enough for it: a case in which one suspect is
// never touched is not a case but a guess.
func DrawClues(db *DB, rng *rand.Rand, n int) []Clue {
	if n <= 0 || len(db.Clues) == 0 {
		return nil
	}
	pool := append([]Clue(nil), db.Clues...)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	if n > len(pool) {
		n = len(pool)
	}
	chosen := pool[:n]
	rest := pool[n:]

	covered := map[string]bool{}
	for _, c := range chosen {
		for _, s := range c.PointsTo {
			covered[s] = true
		}
	}
	for _, symbol := range db.ClueSuspects() {
		if covered[symbol] || len(rest) == 0 {
			continue
		}
		// Find a replacement inside the pool, so coverage does not depend on luck.
		swapIn := -1
		for i, c := range rest {
			if contains(c.PointsTo, symbol) {
				swapIn = i
				break
			}
		}
		if swapIn < 0 {
			continue
		}
		// Drop a clue of a suspect that is still covered by another one.
		count := map[string]int{}
		for _, c := range chosen {
			for _, s := range c.PointsTo {
				count[s]++
			}
		}
		out := -1
		for i, c := range chosen {
			for _, s := range c.PointsTo {
				if count[s] > 1 {
					out = i
					break
				}
			}
			if out >= 0 {
				break
			}
		}
		if out < 0 {
			continue
		}
		chosen[out] = rest[swapIn]
		rest = append(rest[:swapIn], rest[swapIn+1:]...)
		covered[symbol] = true
	}
	return chosen
}

// ClueSuspects lists the suspect symbols in the order they appear.
func (db *DB) ClueSuspects() []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range db.Suspects {
		if !seen[s.Symbol] {
			seen[s.Symbol] = true
			out = append(out, s.Symbol)
		}
	}
	return out
}

// TheoryValue is the number a theory has to beat: hard clues count two, soft
// ones one.
func TheoryValue(clues []Clue) int {
	sum := 0
	for _, c := range clues {
		sum += c.Value()
	}
	return sum
}

// CheckClues reports the shape errors of the clue and suspect section.
func CheckClues(db *DB) []Problem {
	if len(db.Clues) == 0 && len(db.Suspects) == 0 {
		return nil
	}
	var problems []Problem
	seenID := map[string]bool{}
	seenSymbol := map[string]bool{}
	pointed := map[string]int{}
	for _, s := range db.Suspects {
		where := fmt.Sprintf("suspect %q", s.Symbol)
		if strings.TrimSpace(s.Symbol) == "" {
			problems = append(problems, Problem{where, "no symbol"})
			continue
		}
		if seenSymbol[s.Symbol] {
			problems = append(problems, Problem{where, "duplicate symbol"})
		}
		seenSymbol[s.Symbol] = true
		if len(s.Statements) < 2 {
			problems = append(problems, Problem{where,
				"fewer than two statements, so nothing can be contradicted"})
		}
		for _, st := range s.Statements {
			if strings.TrimSpace(st) == "" {
				problems = append(problems, Problem{where, "an empty statement"})
			}
		}
	}
	for _, c := range db.Clues {
		where := fmt.Sprintf("clue %q", c.ID)
		if strings.TrimSpace(c.ID) == "" {
			problems = append(problems, Problem{where, "no id"})
		}
		if seenID[c.ID] {
			problems = append(problems, Problem{where, "duplicate id"})
		}
		seenID[c.ID] = true
		if strings.TrimSpace(c.Text) == "" {
			problems = append(problems, Problem{where, "no text"})
		}
		switch c.Weight {
		case "hard", "soft":
		case "":
			problems = append(problems, Problem{where, "no weight (hard or soft)"})
		default:
			problems = append(problems, Problem{where, fmt.Sprintf("weight %q is neither hard nor soft", c.Weight)})
		}
		if len(c.PointsTo) == 0 {
			problems = append(problems, Problem{where, "points at no suspect"})
		}
		for _, s := range c.PointsTo {
			if _, ok := db.Suspect(s); !ok {
				problems = append(problems, Problem{where,
					fmt.Sprintf("points at %q, which is not a suspect", s)})
				continue
			}
			pointed[s]++
		}
	}
	for _, s := range db.Suspects {
		if pointed[s.Symbol] < 2 {
			problems = append(problems, Problem{fmt.Sprintf("suspect %q", s.Symbol),
				fmt.Sprintf("only %d clue(s) point there, so a case would barely touch it", pointed[s.Symbol])})
		}
	}
	sort.SliceStable(problems, func(i, j int) bool { return problems[i].Where < problems[j].Where })
	return problems
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
