package plotto

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// StageLine is one row of the ladder as the deck actually is.
type StageLine struct {
	Name    string
	Cards   int
	In      int
	Out     int
	DeadEnd int
}

// ThreadLine says how a thread is used: who opens it, who closes it, which endings
// ask for it.
type ThreadLine struct {
	Name     string
	Openers  int
	Payers   int
	Required []int
}

// EndingLine says whether an ending's requirements can be met by the cards filed
// under it.
type EndingLine struct {
	Number    int
	Cards     int
	PayableBy int
}

// Report says what a deck is, as opposed to whether it is legal. Every number is
// printed next to what the deck itself declares, so a deck with four stages says
// four and not "too few": the command reports, it does not invent thresholds.
type Report struct {
	Name         string
	Format       string
	Genre        string
	Language     string
	Cards        int
	Stages       []StageLine
	Threads      []ThreadLine
	Endings      []EndingLine
	NoCost       int
	HeatQuiet    int
	HeatLoud     int
	Placeholders map[string]int
	// Faults are the things that would make plots dull; Notes are worth knowing but
	// not wrong - a thread no ending requires is colour, not a defect.
	Faults []string
	Notes  []string
	// Layers says which layers this corpus carries at all, so a reader does not
	// read an absent layer as a defect.
	Layers string
}

var placeholderRe = regexp.MustCompile(`\{\{([A-Z_]+)\}\}`)

// NewReport counts what the deck has. It reads the corpus, never the file, so the
// same code works for the Plotto export, which has no layers at all.
func NewReport(db *DB) Report {
	r := Report{
		Name:         db.Meta.Source,
		Format:       db.Format,
		Genre:        db.Genre,
		Language:     db.Language,
		Cards:        len(db.Conflicts),
		Placeholders: map[string]int{},
	}
	if r.Format == "" && db.IsPack() {
		r.Format = "plotgen-cards/1"
	}
	// Meta.Source is the file's own note; a pack that carries none gets the format
	// string, which is not a name. The caller passes the file name in that case.
	if r.Name == r.Format {
		r.Name = ""
	}

	in, out := map[string]int{}, map[string]int{}
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		for _, p := range c.Permutations {
			for _, l := range p.LeadUps {
				out[c.ID]++
				in[l.TargetConflict]++
			}
			for _, l := range p.CarryOns {
				out[c.ID]++
				in[l.TargetConflict]++
			}
			for _, text := range []string{p.Text, c.Situation} {
				for _, m := range placeholderRe.FindAllStringSubmatch(text, -1) {
					r.Placeholders[m[1]]++
				}
			}
		}
		if c.Cost == "" {
			r.NoCost++
		}
		if c.Heat > 0 {
			if r.HeatQuiet == 0 || c.Heat < r.HeatQuiet {
				r.HeatQuiet = c.Heat
			}
			if c.Heat > r.HeatLoud {
				r.HeatLoud = c.Heat
			}
		}
	}

	stages := chartStages(db)
	lastStage := ""
	if len(stages) > 0 {
		lastStage = stages[len(stages)-1]
	}
	for _, name := range stages {
		line := StageLine{Name: name}
		for i := range db.Conflicts {
			c := &db.Conflicts[i]
			if c.Group != name {
				continue
			}
			line.Cards++
			line.In += in[c.ID]
			line.Out += out[c.ID]
			if out[c.ID] == 0 && name != lastStage {
				line.DeadEnd++
			}
		}
		r.Stages = append(r.Stages, line)
	}

	threads := map[string]*ThreadLine{}
	line := func(name string) *ThreadLine {
		if t, ok := threads[name]; ok {
			return t
		}
		t := &ThreadLine{Name: name}
		threads[name] = t
		return t
	}
	for i := range db.Conflicts {
		c := &db.Conflicts[i]
		for _, t := range c.Sets {
			line(t).Openers++
		}
		for _, t := range c.Pays {
			line(t).Payers++
		}
	}
	for clause, needs := range db.EndRequires {
		for _, t := range needs {
			threadLine := line(t)
			threadLine.Required = append(threadLine.Required, clause)
		}
	}
	for _, t := range threads {
		sort.Ints(t.Required)
		r.Threads = append(r.Threads, *t)
	}
	sort.Slice(r.Threads, func(i, j int) bool { return r.Threads[i].Name < r.Threads[j].Name })

	for _, n := range db.CClauseNumbers() {
		e := EndingLine{Number: n}
		for i := range db.Conflicts {
			c := &db.Conflicts[i]
			for _, clause := range db.ClimaxesFor(c.ID) {
				if clause != n {
					continue
				}
				e.Cards++
				payable := true
				for _, thread := range db.EndRequires[n] {
					if !containsString(c.Pays, thread) {
						payable = false
						break
					}
				}
				if payable {
					e.PayableBy++
				}
			}
		}
		r.Endings = append(r.Endings, e)
	}

	for _, s := range r.Stages {
		if db.Caps.Stages && s.DeadEnd > 0 {
			r.Faults = append(r.Faults, fmt.Sprintf("stage %q has %d card(s) with no way on", s.Name, s.DeadEnd))
		}
	}
	for _, t := range r.Threads {
		if !db.Caps.Threads {
			break
		}
		if t.Openers == 0 {
			r.Faults = append(r.Faults, fmt.Sprintf("thread %q is never opened", t.Name))
		}
		if t.Payers == 0 {
			r.Faults = append(r.Faults, fmt.Sprintf("thread %q is never paid, so it stays open forever", t.Name))
		}
		if len(t.Required) == 0 {
			r.Notes = append(r.Notes, fmt.Sprintf("thread %q is required by no ending, so it carries colour only", t.Name))
		}
	}
	for _, e := range r.Endings {
		if db.Caps.Threads && e.Cards > 0 && e.PayableBy == 0 {
			r.Faults = append(r.Faults, fmt.Sprintf(
				"ending %d cannot be earned: no card filed under it pays what it requires", e.Number))
		}
	}
	// Only what the format promises can be a fault. A corpus without a price layer
	// is a different engine, not a broken one.
	if db.Caps.Cost && r.NoCost > 0 {
		r.Faults = append(r.Faults, fmt.Sprintf("%d card(s) name no cost", r.NoCost))
	}
	r.Layers = layersOf(db.Caps)
	return r
}

// Lines is what the command prints, one statement per line.
func (r Report) Lines() []string {
	out := []string{
		fmt.Sprintf("%s (%s), genre %s, language %s", r.Name, r.Format, r.Genre, r.Language),
		fmt.Sprintf("%d cards in %d stages", r.Cards, len(r.Stages)),
	}
	for _, s := range r.Stages {
		out = append(out, fmt.Sprintf("  %-24s %2d cards, %3d links in, %3d out, %d dead end(s)",
			s.Name, s.Cards, s.In, s.Out, s.DeadEnd))
	}
	for _, t := range r.Threads {
		out = append(out, fmt.Sprintf("  thread %-12s opened %2d, paid %2d, required by %v",
			t.Name, t.Openers, t.Payers, t.Required))
	}
	out = append(out, fmt.Sprintf("%d endings", len(r.Endings)))
	for _, e := range r.Endings {
		out = append(out, fmt.Sprintf("  ending %2d: %d card(s) file it, %d of them pay what it requires",
			e.Number, e.Cards, e.PayableBy))
	}
	if r.HeatLoud > 0 {
		out = append(out, fmt.Sprintf("heat %d to %d, %d card(s) without a cost", r.HeatQuiet, r.HeatLoud, r.NoCost))
	}
	if len(r.Placeholders) > 0 {
		var tokens []string
		for name, n := range r.Placeholders {
			tokens = append(tokens, fmt.Sprintf("%s x%d", name, n))
		}
		sort.Strings(tokens)
		out = append(out, "placeholders: "+strings.Join(tokens, ", "))
	}
	if r.Layers != "" {
		out = append(out, "layers: "+r.Layers)
	}
	for _, n := range r.Notes {
		out = append(out, "note: "+n)
	}
	if len(r.Faults) == 0 {
		out = append(out, "verdict: ready")
	} else {
		out = append(out, "verdict: "+strings.Join(r.Faults, "; "))
	}
	return out
}

// layersOf names what a corpus promises, so the report reads the same for both
// engines: a layer that is not there is named once, and its absence is not a fault.
func layersOf(c Capabilities) string {
	ja := func(v bool, name string) string {
		if v {
			return name
		}
		return "no " + name
	}
	return strings.Join([]string{
		ja(c.Cost, "price"), ja(c.Threads, "threads"), ja(c.Cast, "figures"),
		ja(c.Heat, "heat"), ja(c.Placeholders, "placeholders"),
	}, ", ")
}
