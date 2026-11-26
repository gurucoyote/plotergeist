package plotto

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// ErrUnknownGroup is returned when a group name is not in the corpus.
var ErrUnknownGroup = errors.New("unknown group")

// Step is one conflict of a generated plot, taken with one of its permutations.
type Step struct {
	ConflictID  string
	Group       string
	Subgroup    string
	BClause     int
	BClauseText string
	Permutation string
	Text        string
	Via         string // "start", "lead-up" or "carry-on"
	Characters  []string
	Transform   string // Plotto's character operation to reach this step
}

// Chain is a plot: a starting conflict and the conflicts it leads into.
type Chain struct {
	Steps    []Step
	Terminal bool // true when the last step has no follow-up in the corpus
}

// Generator draws plots from the corpus with a seeded source, so the same seed
// always yields the same plot.
type Generator struct {
	db       *DB
	rnd      *rand.Rand
	maxSteps int
}

// NewGenerator returns a generator for at most maxSteps conflicts per plot.
func NewGenerator(db *DB, rnd *rand.Rand, maxSteps int) *Generator {
	if maxSteps < 1 {
		maxSteps = 1
	}
	return &Generator{db: db, rnd: rnd, maxSteps: maxSteps}
}

// Chain starts in group and follows the corpus links until the chain ends or
// maxSteps is reached. Every conflict appears at most once, so a chain cannot
// loop.
func (g *Generator) Chain(group string) (Chain, error) {
	pool := g.db.InGroup(group)
	if len(pool) == 0 {
		return Chain{}, fmt.Errorf("%w: %q", ErrUnknownGroup, group)
	}
	current := pool[g.rnd.IntN(len(pool))]
	perm := pickPermutation(g.rnd, current, nil)
	via := "start"

	seen := map[string]bool{current.ID: true}
	var chain Chain
	pendingTransform := ""
	for {
		step := g.step(current, perm, via)
		step.Transform = pendingTransform
		chain.Steps = append(chain.Steps, step)
		if len(chain.Steps) >= g.maxSteps {
			return chain, nil
		}
		next, nextPerm, nextVia, transform, ok := g.follow(current, perm, seen)
		if !ok {
			chain.Terminal = true
			return chain, nil
		}
		seen[next.ID] = true
		current, perm, via = next, nextPerm, nextVia
		pendingTransform = transform
	}
}

func (g *Generator) step(c *Conflict, p Permutation, via string) Step {
	s := Step{
		ConflictID:  c.ID,
		Group:       c.Group,
		BClause:     c.BClause,
		BClauseText: g.db.BClause(c.BClause),
		Permutation: p.Letter,
		Text:        p.Text,
		Via:         via,
		Characters:  c.Characters,
	}
	if c.Subgroup != nil {
		s.Subgroup = *c.Subgroup
	}
	return s
}

// follow picks an unused target from the lead-ups, or a carry-on when no lead-up
// is available. The returned string names which kind was taken.
func (g *Generator) follow(c *Conflict, p Permutation, seen map[string]bool) (*Conflict, Permutation, string, string, bool) {
	kinds := []struct {
		name  string
		links []Link
	}{
		{"lead-up", p.LeadUps},
		{"carry-on", p.CarryOns},
	}
	for _, kind := range kinds {
		var candidates []Link
		for _, l := range kind.links {
			if seen[l.TargetConflict] {
				continue
			}
			if _, ok := g.db.Conflict(l.TargetConflict); !ok {
				continue
			}
			candidates = append(candidates, l)
		}
		if len(candidates) == 0 {
			continue
		}
		link := candidates[g.rnd.IntN(len(candidates))]
		next, _ := g.db.Conflict(link.TargetConflict)
		transform := ""
		if link.Transform != nil {
			transform = *link.Transform
		}
		return next, pickPermutation(g.rnd, next, link.TargetPermutations), kind.name, transform, true
	}
	return nil, Permutation{}, "", "", false
}

// pickPermutation returns one permutation of c, restricted to the given letters
// when a link names them. Without letters any permutation is allowed.
func pickPermutation(rnd *rand.Rand, c *Conflict, letters []string) Permutation {
	pool := c.Permutations
	if len(letters) > 0 {
		filtered := make([]Permutation, 0, len(letters))
		for _, p := range pool {
			for _, l := range letters {
				if p.Letter == l {
					filtered = append(filtered, p)
					break
				}
			}
		}
		if len(filtered) > 0 {
			pool = filtered
		}
	}
	if len(pool) == 0 {
		return Permutation{}
	}
	return pool[rnd.IntN(len(pool))]
}
