package plotto

import (
	"fmt"
	"sort"
	"strings"
)

// This file speaks bookcraft's flowchart format, section 5.16 of
// bookcraft's spec/werkzeugkasten.txt (schemas/flowchart.json). A deck is a
// staged graph already: cards are nodes, links are edges. Exporting it means the
// pack does not need a second format and bookcraft needs no new code, its own
// `check flowchart` validates the result.
//
// The format has no slot for a deck's genre, its threads or its heat. Those stay
// in the pack and in the plot file; the chart carries structure, a price on each
// edge and a node title a reader can recognize.

// Chart is a plot or a campaign as a graph, section 5.16.
type Chart struct {
	WorkKind   string      `json:"work_kind"`
	Nodes      []ChartNode `json:"nodes"`
	Edges      []ChartEdge `json:"edges"`
	EntryNodes []string    `json:"entry_nodes"`
	ExitNodes  []string    `json:"exit_nodes"`

	// Dropped counts links whose target the corpus does not have. It is not part
	// of 5.16, so it never reaches the file; the command reports it on stderr.
	Dropped int `json:"-"`
}

// ChartNode is one card of the deck. Kind is one of the six the format allows.
type ChartNode struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Title    string   `json:"title"`
	Goal     string   `json:"goal,omitempty"`
	Conflict string   `json:"conflict,omitempty"`
	Outcomes []string `json:"outcomes,omitempty"`
}

// ChartEdge is one link of the pack. The condition is left empty on purpose: a
// deck does not gate its links, so every edge is unconditional (5.16, Nachtrag
// 41). Consequence is what the next card takes, which is the price of the step.
type ChartEdge struct {
	From          string `json:"from"`
	To            string `json:"to"`
	Condition     string `json:"condition,omitempty"`
	Consequence   string `json:"consequence,omitempty"`
	Reversible    bool   `json:"reversible,omitempty"`
	Unconditional bool   `json:"unconditional"`
}

// ChartKinds are the node kinds 5.16 allows. A deck cannot invent a seventh.
const (
	KindScene     = "scene"
	KindEncounter = "encounter"
	KindDecision  = "decision"
	KindReveal    = "reveal"
	KindDowntime  = "downtime"
	KindHub       = "hub"
)

// BuildChart turns a deck into a chart. 5.16 wants entry and exit nodes, and a
// graph whose every node is reachable from an entry. Two rules give that without
// guessing: an entry is a card of the first stage or a card nothing points at,
// an exit is a card with no way forward or a card an ending is filed under.
func BuildChart(db *DB) (*Chart, error) {
	if len(db.Conflicts) == 0 {
		return nil, fmt.Errorf("the corpus has no cards to chart")
	}
	out := &Chart{WorkKind: "plot", EntryNodes: []string{}, ExitNodes: []string{}}
	// Stage order comes from the file, not from db.Groups(): that one is sorted
	// alphabetically, and taking its first entry made "Auflösung" the entry stage
	// of the mystery deck - 44 unreachable nodes in bookcraft's own checker.
	stages := chartStages(db)
	if len(stages) == 0 {
		return nil, fmt.Errorf("the corpus has no stages to chart")
	}
	first := stages[0]
	known := make(map[string]bool, len(db.Conflicts))
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		known[c.ID] = true
		out.Nodes = append(out.Nodes, ChartNode{
			ID:       c.ID,
			Kind:     nodeKind(c),
			Title:    chartTitle(c),
			Goal:     firstText(c),
			Conflict: c.Cost,
		})
	}

	seen := make(map[string]bool)
	outgoing := make(map[string]int, len(db.Conflicts))
	incoming := make(map[string]int, len(db.Conflicts))
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		for _, target := range chartTargets(c) {
			// The same link can be filed under two permutations; count it once,
			// also when it is the broken one.
			key := c.ID + ">" + target
			if seen[key] {
				continue
			}
			seen[key] = true
			if !known[target] {
				// The Plotto export has exactly one broken reference (214 -> 3633,
				// 1928's typo). Repairing the corpus is forbidden, so the edge is
				// dropped and counted; the caller reports the drop instead of
				// silently shipping an edge into nothing.
				out.Dropped++
				continue
			}
			price := ""
			if t, ok := db.Conflict(target); ok {
				price = t.Cost
			}
			out.Edges = append(out.Edges, ChartEdge{
				From:          c.ID,
				To:            target,
				Consequence:   price,
				Unconditional: true,
			})
			outgoing[c.ID]++
			incoming[target]++
		}
	}

	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		if c.Group == first || incoming[c.ID] == 0 {
			out.EntryNodes = append(out.EntryNodes, c.ID)
		}
		// An exit is a card with no way forward, and also a card an ending is
		// filed under: the plot can stop there even when the deck lets it go on.
		if outgoing[c.ID] == 0 || len(db.ClimaxesFor(c.ID)) > 0 {
			out.ExitNodes = append(out.ExitNodes, c.ID)
		}
	}
	if len(out.ExitNodes) == 0 {
		return nil, fmt.Errorf("no card can end the plot: the deck files no ending and has no card without a way forward, so the chart would have no exit")
	}
	return out, nil
}

// FillChart replaces the pack's {{TOKENS}} in every node with the values of one
// scene, so a chart can become a prompt. bookcraft refuses a prompt that still
// holds a placeholder, and the chart must play in the same scene as the plot it
// was drawn with.
func FillChart(chart *Chart, res *Resolver) {
	if res == nil {
		return
	}
	for i := range chart.Nodes {
		chart.Nodes[i].Title = res.Text(chart.Nodes[i].Title)
		chart.Nodes[i].Goal = res.Text(chart.Nodes[i].Goal)
		chart.Nodes[i].Conflict = res.Text(chart.Nodes[i].Conflict)
	}
}

// ChartUnreachable names the cards no entry can reach. A pack must return none;
// the Plotto export has three (843, 1020, 1125) that only link among themselves.
// It is a finding about the corpus, so it is reported and never repaired here.
func ChartUnreachable(chart *Chart) []string {
	adj := make(map[string][]string, len(chart.Nodes))
	for _, e := range chart.Edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	reached := map[string]bool{}
	queue := append([]string(nil), chart.EntryNodes...)
	for _, id := range queue {
		reached[id] = true
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range adj[cur] {
			if !reached[next] {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	var out []string
	for _, n := range chart.Nodes {
		if !reached[n.ID] {
			out = append(out, n.ID)
		}
	}
	sort.Strings(out)
	return out
}

// chartStages is the deck's stage ladder in file order, which is the order the
// cards are written in and therefore the order the plot walks them.
func chartStages(db *DB) []string {
	var out []string
	seen := map[string]bool{}
	for i := range db.Conflicts {
		g := db.Conflicts[i].Group
		if g == "" || seen[g] {
			continue
		}
		seen[g] = true
		out = append(out, g)
	}
	return out
}

// nodeKind is derived from the card, never authored, so a pack cannot drift away
// from the six kinds:
//
//   - reveal: the card closes a thread, so it is where something becomes known;
//   - hub: the card has more than one carry-on, so it is a junction inside a
//     stage;
//   - decision: it leads into more than one stage, so the walk chooses there;
//   - scene otherwise.
func nodeKind(c *Conflict) string {
	if len(c.Pays) > 0 {
		return KindReveal
	}
	if len(c.CarryOns) > 1 {
		return KindHub
	}
	groups := map[string]bool{}
	for _, p := range c.Permutations {
		for _, l := range p.LeadUps {
			if t := l.TargetConflict; t != "" {
				groups[t] = true
			}
		}
	}
	if len(groups) > 1 {
		return KindDecision
	}
	return KindScene
}

// chartTitle is what a reader sees in a node list: the situation, and the first
// wording only when the deck has no situation of its own.
func chartTitle(c *Conflict) string {
	if s := strings.TrimSpace(c.Situation); s != "" {
		return s
	}
	if t := firstText(c); t != "" {
		return t
	}
	return c.ID
}

func firstText(c *Conflict) string {
	for _, p := range c.Permutations {
		if s := strings.TrimSpace(p.Text); s != "" {
			return s
		}
	}
	return ""
}

// chartTargets collects every follow-up of a card across its permutations. The
// pack files its links per permutation; the chart does not care which wording
// was drawn, so the union is the card's edge set.
func chartTargets(c *Conflict) []string {
	var out []string
	var add func(Link)
	add = func(l Link) {
		if l.TargetConflict != "" {
			out = append(out, l.TargetConflict)
		}
		for _, s := range l.Sequence {
			add(s)
		}
	}
	for _, p := range c.Permutations {
		for _, l := range p.LeadUps {
			add(l)
		}
		for _, l := range p.CarryOns {
			add(l)
		}
	}
	for _, t := range c.LeadUps {
		if t != "" {
			out = append(out, t)
		}
	}
	for _, t := range c.CarryOns {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// PathOf is the chain as the one line bookcraft's `plan session --path` reads:
// card ids in order, separated by semicolons (the separator a recipe uses, because
// a node id may contain a comma).
func PathOf(ch Chain) string {
	ids := make([]string, 0, len(ch.Steps))
	for _, s := range ch.Steps {
		ids = append(ids, s.ConflictID)
	}
	return strings.Join(ids, ";")
}

// ChartPath checks that a path walks real edges, so a plot handed to bookcraft
// cannot name a jump the deck does not have.
func ChartPath(chart *Chart, path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("the path is empty")
	}
	edges := map[string]bool{}
	for _, e := range chart.Edges {
		edges[e.From+">"+e.To] = true
	}
	ids := strings.Split(path, ";")
	for i, id := range ids {
		if i == 0 {
			continue
		}
		if !edges[ids[i-1]+">"+id] {
			return fmt.Errorf("step %d goes from %s to %s, but the deck has no such link", i+1, ids[i-1], id)
		}
	}
	return nil
}
