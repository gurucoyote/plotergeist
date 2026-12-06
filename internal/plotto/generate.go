package plotto

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// ErrUnknownGroup is returned when a group name is not in the corpus.
var ErrUnknownGroup = errors.New("unknown group")

// ErrPlotClosed is returned when a plot is to be continued although it already
// reached an ending. Extending it would print a scene after the story ended.
var ErrPlotClosed = errors.New("the plot already has an ending")

// Step is one conflict of a generated plot, taken with one of its permutations.
type Step struct {
	ConflictID  string   `json:"conflict_id"`
	Group       string   `json:"group"`
	Subgroup    string   `json:"subgroup"`
	BClause     int      `json:"b_clause"`
	BClauseText string   `json:"b_clause_text"`
	Permutation string   `json:"permutation"`
	Text        string   `json:"text"`
	Via         string   `json:"via"` // "start", "lead-up" or "carry-on"
	Characters  []string `json:"characters"`
	Transform   string   `json:"transform"` // Plotto's character operation to reach this step

	// Bridge is the pack's line for a thread that is still open when this step is
	// reached. It is what makes a step answer an earlier one instead of ignoring
	// it.
	Bridge string `json:"bridge"`
	// Cost is what this step takes from someone, in the pack's own words.
	Cost string `json:"cost"`
	// Sets and Pays are the threads this step opens and closes.
	Sets []string `json:"sets"`
	Pays []string `json:"pays"`
	// Heat is how loud the step is, 1 quiet to 5 loud. Zero means the deck does
	// not grade its steps.
	Heat int `json:"heat"`
}

// Climax is the ending a plot runs into: one of the fifteen ways Plotto lets a
// story finish, or one of the endings a pack defines. Planned is true when the
// corpus files the last conflict under that ending; Earned is true when the
// ending's requirements are met by the plot. Clause zero means the plot reached no
// ending at all, which is a finding, not a plot.
type Climax struct {
	Clause  int    `json:"clause"`
	Text    string `json:"text"`
	Planned bool   `json:"planned"`
	Earned  bool   `json:"earned"`
}

// Chain is a plot: a starting conflict, the conflicts it leads into and the
// climax it ends in. Open and Paid are the threads the plot carried; Open holds
// what is still unpaid when the plot stops.
type Chain struct {
	Steps    []Step   `json:"steps"`
	Terminal bool     `json:"terminal"` // true when the last step has no follow-up in the corpus
	Climax   Climax   `json:"climax"`
	Open     []string `json:"open"`
	Paid     []string `json:"paid"`
}

// Generator draws plots from the corpus with a seeded source, so the same seed
// always yields the same plot.
type Generator struct {
	db       *DB
	rnd      *rand.Rand
	maxSteps int
	stages   map[string]int
	lastRank int
}

// NewGenerator returns a generator for at most maxSteps conflicts per plot. Zero
// means no limit beyond the corpus: the plot runs until the links end.
func NewGenerator(db *DB, rnd *rand.Rand, maxSteps int) *Generator {
	if maxSteps < 0 {
		maxSteps = 0
	}
	return &Generator{db: db, rnd: rnd, maxSteps: maxSteps, lastRank: -1}
}

// trail is the state a plot carries from one step to the next: the threads it
// opened, the ones it paid, and the loudest step so far.
type trail struct {
	open []string
	paid []string
	heat int
	// bridged remembers the threads whose bridge already printed: a line repeated
	// at every following step reads like a stutter, not like a consequence.
	bridged map[string]bool
}

func (t *trail) holds(thread string) bool {
	for _, o := range t.open {
		if o == thread {
			return true
		}
	}
	return false
}

// touch applies a step: it opens what the card opens, closes what it closes, and
// remembers the loudest step. A thread that is closed and opened again later is a
// new thread with the same name, which is how a plot gets a second betrayal.
func (t *trail) touch(c *Conflict) {
	t.apply(c.Sets, c.Pays, c.Heat)
}

// apply is touch for the three things a step carries, so a step read from a plot
// file moves the ledger the same way a step read from the deck does.
func (t *trail) apply(sets, pays []string, heat int) {
	for _, s := range sets {
		if !t.holds(s) {
			t.open = append(t.open, s)
		}
	}
	for _, p := range pays {
		for i, o := range t.open {
			if o == p {
				t.open = append(t.open[:i], t.open[i+1:]...)
				t.paid = append(t.paid, p)
				break
			}
		}
	}
	if heat > t.heat {
		t.heat = heat
	}
}

// Chain starts in group and follows the corpus links until the plot ends. Every
// conflict appears at most once, so a chain cannot loop.
//
// The walk is no longer the corpus' staircase: a follow-up that closes an open
// thread is preferred, a carry-on may win against a lead-up, and a step that drops
// the tension by more than one is avoided while another candidate exists. That is
// what makes lengths differ and what keeps the jumps in the data alive.
func (g *Generator) Chain(group string) (Chain, error) {
	pool := g.db.InGroup(group)
	if len(pool) == 0 {
		return Chain{}, fmt.Errorf("%w: %q", ErrUnknownGroup, group)
	}
	current := pool[g.rnd.IntN(len(pool))]
	perm := pickPermutation(g.rnd, current, nil)
	return g.extend(Chain{}, current, perm, "start", map[string]bool{}, trail{}, ""), nil
}

// Resume continues a plot that already exists. The cards it already took are
// taken, the ledger (open, paid, loudest step) is the one the chain reports, and
// every guard of follow applies unchanged: no card twice, no bounce back a stage,
// and an ending only when its threads are closed.
//
// The same file and the same seed give the same continuation, always. Whether the
// continuation equals the uninterrupted plot is a different question and answered
// in docs/design/plot-file.md with a measured number.
func (g *Generator) Resume(prev Chain, add int) (Chain, error) {
	if add <= 0 {
		return Chain{}, fmt.Errorf("nothing to add: %d step(s)", add)
	}
	if len(prev.Steps) == 0 {
		return Chain{}, fmt.Errorf("the plot carries no steps to continue from")
	}
	if prev.Climax.Earned {
		return Chain{}, fmt.Errorf("%w: %q", ErrPlotClosed, prev.Climax.Text)
	}
	last := prev.Steps[len(prev.Steps)-1]
	current, ok := g.db.Conflict(last.ConflictID)
	if !ok {
		return Chain{}, fmt.Errorf("the plot ends on %q, a card this deck does not have", last.ConflictID)
	}
	perm, ok := permutationByLetter(current, last.Permutation)
	if !ok {
		// A permulation letter the deck no longer carries: start that card again
		// rather than pretend, and let the printed plot show the wording it uses.
		perm = pickPermutation(g.rnd, current, nil)
	}
	seen := make(map[string]bool, len(prev.Steps))
	for _, s := range prev.Steps {
		seen[s.ConflictID] = true
	}
	t := g.TrailFor(prev)
	chain := Chain{Steps: append([]Step(nil), prev.Steps...), Terminal: prev.Terminal}
	g.maxSteps = len(prev.Steps) + add

	next, nextPerm, nextVia, transform, ok := g.follow(current, perm, &t, seen, len(chain.Steps))
	if !ok {
		chain.Terminal = true
		chain.Climax = g.climaxFor(last.ConflictID, &t)
		chain.Open = append([]string(nil), t.open...)
		chain.Paid = t.paid
		return chain, nil
	}
	seen[next.ID] = true
	return g.extend(chain, next, nextPerm, nextVia, seen, t, transform), nil
}

// TrailFor rebuilds the ledger a chain had when it stopped: the threads its steps
// opened and closed, the loudest step, and the threads whose bridge already
// printed. The ledger in the file wins over the replay, because a plot is edited
// between the halves and what the file says was paid is what the reader intends.
func (g *Generator) TrailFor(chain Chain) trail {
	t := trail{bridged: map[string]bool{}}
	for _, s := range chain.Steps {
		if s.Bridge != "" {
			for _, b := range g.db.Bridges {
				if b.Say == s.Bridge {
					t.bridged[b.When] = true
				}
			}
		}
		t.apply(s.Sets, s.Pays, s.Heat)
	}
	if len(chain.Open) > 0 || len(chain.Paid) > 0 {
		t.open = append([]string(nil), chain.Open...)
		t.paid = append([]string(nil), chain.Paid...)
	}
	return t
}

// permutationByLetter finds the wording a step recorded, so a resumed plot keeps
// the same wording for the same card.
func permutationByLetter(c *Conflict, letter string) (Permutation, bool) {
	for _, p := range c.Permutations {
		if p.Letter == letter {
			return p, true
		}
	}
	return Permutation{}, false
}

// extend is the walk itself: it takes the next card, appends it, and follows the
// links until the step limit or the corpus ends.
func (g *Generator) extend(chain Chain, current *Conflict, perm Permutation, via string, seen map[string]bool, t trail, pendingTransform string) Chain {
	seen[current.ID] = true
	for {
		step := g.step(current, perm, via)
		step.Transform = pendingTransform
		step.Bridge = g.bridgeFor(&t)
		step.Cost = current.Cost
		step.Sets = current.Sets
		step.Pays = current.Pays
		step.Heat = current.Heat
		chain.Steps = append(chain.Steps, step)
		t.touch(current)

		if g.maxSteps > 0 && len(chain.Steps) >= g.maxSteps {
			chain.Climax = g.climaxFor(chain.Steps[len(chain.Steps)-1].ConflictID, &t)
			chain.Open = append([]string(nil), t.open...)
			chain.Paid = t.paid
			return chain
		}
		next, nextPerm, nextVia, transform, ok := g.follow(current, perm, &t, seen, len(chain.Steps))
		if !ok {
			chain.Terminal = true
			chain.Climax = g.climaxFor(chain.Steps[len(chain.Steps)-1].ConflictID, &t)
			chain.Open = append([]string(nil), t.open...)
			chain.Paid = t.paid
			return chain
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
		BClauseText: c.Situation,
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

// bridgeFor returns the pack's line for the newest open thread that has one, or
// the empty string. Newest first: the most recent thing that happened is what a
// reader expects to be picked up.
func (g *Generator) bridgeFor(t *trail) string {
	if len(g.db.Bridges) == 0 || len(t.open) == 0 {
		return ""
	}
	if t.bridged == nil {
		t.bridged = map[string]bool{}
	}
	for i := len(t.open) - 1; i >= 0; i-- {
		if t.bridged[t.open[i]] {
			continue
		}
		for _, b := range g.db.Bridges {
			if b.When == t.open[i] {
				t.bridged[t.open[i]] = true
				return b.Say
			}
		}
	}
	return ""
}

// climaxFor picks the ending the plot runs into. An ending is available when the
// threads it needs are closed and, where the corpus files endings under cards,
// when the last card is one of those. Nothing is drawn from all endings as a
// fallback: a plot without a reachable ending reports clause zero instead of
// inventing one.
func (g *Generator) climaxFor(conflictID string, t *trail) Climax {
	filed := g.db.ClimaxesFor(conflictID)
	candidates := filed
	if len(candidates) == 0 {
		candidates = g.db.CClauseNumbers()
	}
	var eligible []Climax
	for _, n := range candidates {
		if needs, ok := g.db.EndRequires[n]; ok {
			met := true
			for _, thread := range needs {
				if !containsString(t.paid, thread) {
					met = false
					break
				}
			}
			if !met {
				continue
			}
		}
		eligible = append(eligible, Climax{
			Clause:  n,
			Text:    g.db.CClause(n),
			Planned: len(filed) > 0,
			Earned:  true,
		})
	}
	if len(eligible) == 0 {
		return Climax{}
	}
	return eligible[g.rnd.IntN(len(eligible))]
}

// follow picks the next step. Weights do the work a preference order used to do:
// closing an open thread counts double, and the tension may not drop by more than
// one while a better candidate exists.
func (g *Generator) follow(c *Conflict, p Permutation, t *trail, seen map[string]bool, taken int) (*Conflict, Permutation, string, string, bool) {
	type candidate struct {
		next      *Conflict
		via       string
		perm      []string
		transform string
		weight    int
	}
	var all []candidate
	kinds := []struct {
		name  string
		links []Link
	}{
		{"lead-up", p.LeadUps},
		{"carry-on", p.CarryOns},
	}
	// Links are stored per permutation, and a corpus may leave one variant empty
	// while another carries the follow-ups. Falling back to every permutation keeps
	// such a corpus walkable.
	if len(p.LeadUps) == 0 && len(p.CarryOns) == 0 {
		for _, other := range c.Permutations {
			kinds[0].links = append(kinds[0].links, other.LeadUps...)
			kinds[1].links = append(kinds[1].links, other.CarryOns...)
		}
	}
	last := g.lastStage()
	for _, kind := range kinds {
		for _, l := range kind.links {
			if seen[l.TargetConflict] {
				continue
			}
			next, ok := g.db.Conflict(l.TargetConflict)
			if !ok {
				continue
			}
			if kind.name == "carry-on" {
				// A jump is a path, not a trap: it may skip at most two stages, it may
				// not land on a card that goes nowhere, and it may not reach the last
				// stage before the plot has body.
				delta := g.stageOf(next.Group) - g.stageOf(c.Group)
				// A jump is a path, not a trampoline: two stages forward at most,
				// and never back. Measured 2026-12-06: without the lower bound one
				// romance plot in a hundred walked back from "Reibung" to "Nähe".
				if delta > 2 || delta < 0 {
					continue
				}
				// A same-stage detour is a second card of the same stage: fine once,
				// not as a way to stall a plot that already has body.
				if delta == 0 && taken > len(g.db.Groups())+2 {
					continue
				}
				if delta > 0 && g.lastStageReached(next.Group, last) && taken < 4 {
					continue
				}
				if !g.hasWayOn(next) && !g.lastStageReached(next.Group, last) {
					continue
				}
			}
			weight := 2
			if kind.name == "lead-up" {
				// The next stage is the ordinary move; a jump has to earn its place.
				weight = 3
			}
			for _, pay := range next.Pays {
				if t.holds(pay) {
					// A step that answers an open question is worth more than the next
					// stage: a plot that never closes anything ends in nothing.
					weight += 6
					break
				}
			}
			all = append(all, candidate{next: next, via: kind.name, perm: l.TargetPermutations,
				transform: transformOf(l), weight: weight})
		}
	}
	if len(all) == 0 {
		return nil, Permutation{}, "", "", false
	}
	var kept []candidate
	for _, k := range all {
		if k.next.Heat > 0 && t.heat >= 3 && k.next.Heat < t.heat-1 {
			continue
		}
		kept = append(kept, k)
	}
	if len(kept) == 0 {
		kept = all
	}
	total := 0
	for _, k := range kept {
		total += k.weight
	}
	pick := g.rnd.IntN(total)
	chosen := kept[len(kept)-1]
	for _, k := range kept {
		if pick < k.weight {
			chosen = k
			break
		}
		pick -= k.weight
	}
	return chosen.next, pickPermutation(g.rnd, chosen.next, chosen.perm), chosen.via,
		chosen.transform, true
}

// stageOf ranks the group of a card by where the group first appears in the
// corpus. Packs write their cards stage by stage, so this is the stage order
// without a field for it; a corpus whose groups are not ordered gets arbitrary
// but stable ranks, which is all the jump limits need.
func (g *Generator) stageOf(group string) int {
	if g.stages == nil {
		g.stages = map[string]int{}
		for i, c := range g.db.Conflicts {
			if _, ok := g.stages[c.Group]; !ok {
				g.stages[c.Group] = i
			}
		}
	}
	return g.stages[group]
}

// lastStage is the rank of the final group: the one that holds the cards filed
// under endings.
func (g *Generator) lastStage() int {
	if g.lastRank < 0 {
		g.lastRank = 0
		for _, c := range g.db.Conflicts {
			if len(g.db.ClimaxesFor(c.ID)) == 0 {
				continue
			}
			if r := g.stageOf(c.Group); r > g.lastRank {
				g.lastRank = r
			}
		}
	}
	return g.lastRank
}

func (g *Generator) lastStageReached(group string, last int) bool {
	return g.lastRank >= 0 && g.stageOf(group) >= last
}

// hasWayOn says whether a card has any follow-up at all, so a chain does not
// jump into a dead end while the corpus still had somewhere to go.
func (g *Generator) hasWayOn(c *Conflict) bool {
	for _, p := range c.Permutations {
		if len(p.LeadUps) > 0 || len(p.CarryOns) > 0 {
			return true
		}
	}
	return false
}

func transformOf(l Link) string {
	if l.Transform != nil {
		return *l.Transform
	}
	return ""
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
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
