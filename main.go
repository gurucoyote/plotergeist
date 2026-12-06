// Command plotergeist draws plots from the Plotto corpus (W. W. Cook, 1928).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"plotergeist/internal/names"
	"plotergeist/internal/plotto"
)

const defaultData = "data/plotto.json"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "stats":
		err = runStats(os.Args[2:])
	case "groups":
		err = runGroups(os.Args[2:])
	case "validate":
		err = runValidate(os.Args[2:])
	case "show":
		err = runShow(os.Args[2:])
	case "plot":
		err = runPlot(os.Args[2:])
	case "chart":
		err = runChart(os.Args[2:])
	case "name":
		err = runName(os.Args[2:])
	case "new":
		err = runNew(os.Args[2:])
	case "report":
		err = runReport(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "plotergeist:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `plotergeist - plots from the Plotto corpus

  plotergeist stats              corpus counts
  plotergeist groups             the three plot groups
  plotergeist validate           check a corpus for shape errors
  plotergeist show <id>          one conflict with all permutations
  plotergeist plot [flags]       draw a plot
  plotergeist chart [flags]      write the deck as bookcraft flowchart.json (5.16)
  plotergeist name [flags]       draw person names from a style
  plotergeist new [flags]        write a deck skeleton that is already valid
  plotergeist report [flags]     say what a deck is, before the first plot

name flags:
  -names PATH    name file (default packs/names/kurz.json)
  -n N           how many names (default 8)
  -seed N        fixed seed for repeatable names
  -list          only print the header and what the file can build

report flags:
  -data PATH     corpus file (default data/plotto.json)

new flags:
  -genre X       the deck's genre, a background must fit it
  -stages N      stages including the finale (default 6)
  -cards M       cards per stage (default 6)
  -name TEXT     the deck's name
  -language de   de or en (default de)
  -out FILE      where the skeleton goes
  -force         overwrite an existing file

plot flags:
  -group NAME    starting group (default "Love and Courtship")
  -steps N       conflicts per plot, 0 runs until the corpus ends (default 0)
  -seed N        fixed seed for a repeatable plot (default: current time)
  -clean         drop the annotations like "(130 ch A to A-2)" from the text
  -neutral       rewrite he/she and roles into they/them
  -transform     apply the character operations (ch A to A-2, tr A & B) along the chain
  -clues N       draw N clue cards from a deck that has a clue layer
  -cast          print the figures, one archetype plus traits per role
  -names PATH    name file that names the figures (needs -cast)
  -cross         accept a background written for another genre
  -pin S:CARD    put CARD on step S, repeatable (-pin 3:crew5 -pin 4:zange5)
  -from FILE     continue the plot in FILE instead of drawing a new one
  -add N         steps to add when -from is given (0 prints the plot as stored) (default 3)
  -out FILE      write the plot to FILE and print from that file
  -force         overwrite an existing plot file
  -data PATH     corpus file (default data/plotto.json)
`)
}

func load(path string) (*plotto.DB, error) {
	db, err := plotto.Load(resolveData(path))
	if err != nil {
		return nil, err
	}
	return db, nil
}

func dataFlag(fs *flag.FlagSet) *string {
	return fs.String("data", defaultData, "corpus file")
}

func runStats(args []string) error {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	data := dataFlag(fs)
	fs.Parse(args)
	db, err := load(*data)
	if err != nil {
		return err
	}
	fmt.Printf("source: %s\n", db.Meta.Source)
	fmt.Printf("conflicts: %d\n", len(db.Conflicts))
	perms := 0
	for _, c := range db.Conflicts {
		perms += len(c.Permutations)
	}
	fmt.Printf("permutations: %d\n", perms)
	fmt.Printf("b-clauses: %d\n", len(db.Masterplot.BClauses))
	fmt.Printf("character symbols: %d\n", len(db.CharacterSymbols))
	for _, g := range db.Groups() {
		fmt.Printf("group %q: %d conflicts, subgroups: %s\n",
			g, len(db.InGroup(g)), strings.Join(db.Subgroups(g), ", "))
	}

	total, rest := 0, 0
	for _, c := range db.Conflicts {
		for _, p := range c.Permutations {
			for _, variant := range plotto.Variants(p.Text) {
				for _, n := range plotto.CountGendered(variant) {
					total += n
				}
				for _, n := range plotto.CountGendered(plotto.Neutralize(variant)) {
					rest += n
				}
			}
		}
	}
	fmt.Printf("gendered words in the corpus: %d, after -neutral: %d\n", total, rest)
	return nil
}

func runValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	data := dataFlag(fs)
	background := fs.String("background", "", "also check a background against the corpus")
	cross := fs.Bool("cross", false, "use a background written for another genre")
	fs.Parse(args)
	db, err := load(*data)
	if err != nil {
		return err
	}
	fmt.Print(db.Summary())
	if used := plotto.UsedTokens(db); len(used) > 0 {
		fmt.Printf("placeholders: %s\n", strings.Join(used, ", "))
	}
	if *background != "" {
		bg, err := plotto.LoadBackground(*background)
		if err != nil {
			return err
		}
		if err := plotto.CheckBackgroundAllowing(db, bg, *cross); err != nil {
			fmt.Printf("  %s\n", err)
			return fmt.Errorf("background %s does not fit this corpus", *background)
		}
		missing, unused := plotto.ValidateBackground(db, bg)
		fmt.Printf("background %q: %d tokens\n", bg.Name, len(bg.Tokens))
		for _, name := range missing {
			fmt.Printf("  cannot fill %s\n", name)
		}
		for _, name := range unused {
			fmt.Printf("  offers %s, which no card asks for\n", name)
		}
		if len(missing) > 0 {
			return fmt.Errorf("background %s cannot fill %d placeholder(s)", *background, len(missing))
		}
	}
	problems := plotto.Validate(db)
	if len(problems) == 0 {
		fmt.Printf("no problems found\n")
		return nil
	}
	fmt.Printf("%d problem(s):\n", len(problems))
	for _, p := range problems {
		fmt.Printf("  %s\n", p)
	}
	return fmt.Errorf("%d problem(s) in %s", len(problems), *data)
}

func runGroups(args []string) error {
	fs := flag.NewFlagSet("groups", flag.ExitOnError)
	data := dataFlag(fs)
	fs.Parse(args)
	db, err := load(*data)
	if err != nil {
		return err
	}
	for _, g := range db.Groups() {
		fmt.Printf("%-20s %4d conflicts\n", g, len(db.InGroup(g)))
	}
	return nil
}

func runShow(args []string) error {
	fs := flag.NewFlagSet("show", flag.ExitOnError)
	data := dataFlag(fs)
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: plotergeist show <id>")
	}
	db, err := load(*data)
	if err != nil {
		return err
	}
	c, ok := db.Conflict(fs.Arg(0))
	if !ok {
		return fmt.Errorf("no conflict with id %q", fs.Arg(0))
	}
	fmt.Printf("conflict %s - %s", c.ID, c.Group)
	if c.Subgroup != nil {
		fmt.Printf(" / %s", *c.Subgroup)
	}
	fmt.Printf("\ncharacters: %s\n", strings.Join(c.Characters, ", "))
	fmt.Printf("b-clause %d: %s\n", c.BClause, db.BClause(c.BClause))
	for _, p := range c.Permutations {
		fmt.Printf("\n(%s) %s\n", p.Letter, p.Text)
		fmt.Printf("    lead-ups: %s\n", linkTargets(p.LeadUps))
		fmt.Printf("    carry-ons: %s\n", linkTargets(p.CarryOns))
	}
	return nil
}

func linkTargets(links []plotto.Link) string {
	if len(links) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(links))
	for _, l := range links {
		parts = append(parts, l.Raw)
	}
	return strings.Join(parts, " ")
}

// runChart writes the deck in bookcraft's flowchart format, so its own
// `check flowchart` judges the export and `plan session --path` can cut scenes
// from it. The format has no slot for genre, threads or heat; those stay in the
// pack and in the plot file.
func runChart(args []string) error {
	fs := flag.NewFlagSet("chart", flag.ExitOnError)
	data := dataFlag(fs)
	out := fs.String("out", "", "file to write; stdout without it")
	background := fs.String("background", "", "fill the pack's {{TOKENS}} so a prompt can render")
	seed := fs.Uint64("seed", 0, "seed for the background's scene")
	cross := fs.Bool("cross", false, "use a background written for another genre")
	fs.Parse(args)

	db, err := load(*data)
	if err != nil {
		return err
	}
	chart, err := plotto.BuildChart(db)
	if err != nil {
		return err
	}
	// A card text with {{ZIEL}} in it cannot be rendered into a prompt, and
	// bookcraft refuses a prompt that keeps such a placeholder. Filling it here
	// means the chart and the plot play in the same scene.
	if *background != "" {
		bg, err := plotto.LoadBackground(*background)
		if err != nil {
			return err
		}
		if err := plotto.CheckBackgroundAllowing(db, bg, *cross); err != nil {
			return fmt.Errorf("background %s: %w", *background, err)
		}
		plotto.FillChart(chart, plotto.NewResolver(bg, rand.New(rand.NewPCG(*seed, *seed^0x517cc1b727220a95))))
	}
	raw, err := json.MarshalIndent(chart, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if *out == "" {
		_, err := os.Stdout.Write(raw)
		return err
	}
	if err := os.WriteFile(*out, raw, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "chart: %d nodes, %d edges, %d entries, %d exits -> %s\n",
		len(chart.Nodes), len(chart.Edges), len(chart.EntryNodes), len(chart.ExitNodes), *out)
	if chart.Dropped > 0 {
		fmt.Fprintf(os.Stderr, "chart: %d link(s) dropped, the corpus has no such target\n", chart.Dropped)
	}
	if loose := plotto.ChartUnreachable(chart); len(loose) > 0 {
		fmt.Fprintf(os.Stderr, "chart: %d card(s) unreachable from any entry: %s\n",
			len(loose), strings.Join(loose, ", "))
	}
	return nil
}

func runName(args []string) error {
	fs := flag.NewFlagSet("name", flag.ExitOnError)
	path := fs.String("names", "packs/names/kurz.json", "name file")
	n := fs.Int("n", 8, "how many names")
	seed := fs.Uint64("seed", uint64(time.Now().UnixNano()), "random seed")
	list := fs.Bool("list", false, "only print the header and the counts")
	fs.Parse(args)
	if *n < 0 {
		return fmt.Errorf("-n cannot be negative")
	}
	pack, err := names.Load(*path)
	if err != nil {
		return err
	}
	counts := pack.Combinations()
	if *list {
		fmt.Printf("%s (%s, mode %s)\n", pack.Name, *path, pack.Mode)
		fmt.Printf("style: %s\n", pack.Style)
		fmt.Printf("combinations: %d full, %d given, %d family\n",
			counts["full"], counts["given"], counts["family"])
		return nil
	}
	rng := rand.New(rand.NewPCG(*seed, *seed^0x2545f4914f6cdd1d))
	fmt.Printf("names from %q (%d of %d combinations, seed %d)\n\n", pack.Name, *n, counts["full"], *seed)
	for i, name := range pack.DrawMany(rng, *n) {
		fmt.Printf("%2d. %s\n", i+1, name)
	}
	fmt.Printf("\nstyle: %s\n", pack.Style)
	return nil
}

func runPlot(args []string) error {
	fs := flag.NewFlagSet("plot", flag.ExitOnError)
	data := dataFlag(fs)
	group := fs.String("group", "Love and Courtship", "starting group")
	steps := fs.Int("steps", 0, "items per plot, 0 means until the corpus ends")
	seed := fs.Uint64("seed", uint64(time.Now().UnixNano()), "random seed")
	clean := fs.Bool("clean", false, "drop Plotto's parenthetical annotations")
	neutral := fs.Bool("neutral", false, "rewrite gendered wording into they/them")
	applyTransform := fs.Bool("transform", false, "apply Plotto's character operations along the chain")
	cross := fs.Bool("cross", false, "use a background written for another genre")
	background := fs.String("background", "", "background file that fills the pack's {{TOKENS}}")
	clues := fs.Int("clues", 0, "draw N clue cards (decks with a clue layer only)")
	cast := fs.Bool("cast", false, "print the figures the deck's cast draws")
	nameFile := fs.String("names", "", "name file that gives the figures their names")
	castFile := fs.String("cast-file", "", "cast file for a corpus that carries none (default: <corpus>-cast.json)")
	pathOnly := fs.Bool("path-only", false, "print only the path line, for bookcraft's plan session --path")
	out := fs.String("out", "", "write the plot to FILE (plotgen-plot/1) and print from that file")
	from := fs.String("from", "", "continue the plot in FILE instead of drawing a new one")
	add := fs.Int("add", 3, "steps to add when -from is given")
	force := fs.Bool("force", false, "overwrite an existing plot file")
	keepCast := fs.Bool("keep-cast", false, "print the figures stored in the plot file (the default for -from)")
	redrawCast := fs.Bool("redraw-cast", false, "draw the figures from the seed again, ignoring the stored ones")
	var pins pinList
	fs.Var(&pins, "pin", "put a card on a step, STEP:CARDID; repeatable")
	fs.Parse(args)

	db, err := load(*data)
	if err != nil {
		return err
	}
	// The neutral pass and Plotto's annotation cleaning are English-only
	// instruments; on a corpus in another language they would either do nothing
	// (measured on the German decks) or damage the text. Say so instead.
	if *neutral && db.Language != "en" {
		return fmt.Errorf("-neutral applies to an English corpus only; this one is %q", db.Language)
	}
	if *clues < 0 {
		return fmt.Errorf("-clues cannot be negative")
	}
	if *clues > 0 && len(db.Clues) == 0 {
		return fmt.Errorf("this corpus has no clue layer, so -clues would draw nothing")
	}
	if *clean && db.IsPack() {
		return fmt.Errorf("-clean removes Plotto's annotations; a pack has none (and a year in brackets would go with them)")
	}
	rnd := rand.New(rand.NewPCG(*seed, *seed^0x9e3779b97f4a7c15))
	var resolve func(string) string
	var res *plotto.Resolver
	if *background != "" {
		bg, err := plotto.LoadBackground(*background)
		if err != nil {
			return err
		}
		if err := plotto.CheckBackgroundAllowing(db, bg, *cross); err != nil {
			return fmt.Errorf("background %s: %w", *background, err)
		}
		// The background draws from its own source, so the same seed gives the
		// same plot whatever setting it is played in.
		bgRand := rand.New(rand.NewPCG(*seed, *seed^0x517cc1b727220a95))
		res = plotto.NewResolver(bg, bgRand)
		resolve = res.Text
	} else {
		resolve = func(s string) string { return s }
	}
	gen := plotto.NewGenerator(db, rnd, *steps)
	var chain plotto.Chain
	var resumedFrom string
	var storedCast *plotto.PlotCast
	if err := gen.SetPins(pins.pins); err != nil {
		return err
	}
	if *from != "" {
		if *add < 0 {
			return fmt.Errorf("-add cannot be negative, it is %d", *add)
		}
		pf, err := plotto.LoadPlotFile(*from)
		if err != nil {
			return err
		}
		if err := pf.CheckDeck(*data); err != nil {
			return err
		}
		// The plot names the group it started in; -group would contradict it.
		if *group != "Love and Courtship" && *group != pf.Group {
			return fmt.Errorf("this plot started in %q, not in %q", pf.Group, *group)
		}
		// An edited plot is checked before anything is drawn from it: a card twice
		// or a payment nobody opened is the sort of fault a hand edit makes, and it
		// must not reach the table as if it were a plot.
		if problems := pf.Chain.Check(db); len(problems) > 0 {
			return fmt.Errorf("%s carries %d problem(s), nothing was printed:\n%s",
				*from, len(problems), plotto.CheckLines(problems))
		}
		chain = pf.Chain
		if *add > 0 {
			chain, err = gen.Resume(pf.Chain, *add)
			if err != nil {
				return fmt.Errorf("%s: %w", *from, err)
			}
		}
		*group = pf.Group
		resumedFrom = *from
		// The plot names its seed; a new one would make the same file print
		// differently on every run, which is the opposite of what a saved plot is.
		*seed = pf.Seed
		storedCast = pf.Cast
		// A plot keeps its setting: the file carries the values, so continuing it
		// does not need the background file, and an edited background cannot move
		// a plot that was already played.
		if storedCast != nil && storedCast.Background != nil && *background == "" {
			res = plotto.NewStoredResolver(nil, storedCast.Background.Scene, storedCast.Background.Values)
			resolve = res.Text
			fmt.Printf("setting from %s: scene %d, %d token(s)\n",
				filepath.Base(*from), storedCast.Background.Scene, len(storedCast.Background.Values))
		}
	} else {
		chain, err = gen.Chain(*group)
		if err != nil {
			// Only an unknown group needs the list; a refused pin carries its own
			// sentence and the list of groups would read like noise.
			if errors.Is(err, plotto.ErrUnknownGroup) {
				return fmt.Errorf("%w (known: %s)", err, strings.Join(db.Groups(), ", "))
			}
			return err
		}
	}

	// The cast is drawn before anything is printed, so the cards can carry the
	// names instead of the letters. Nobody should have to replace A and B by hand.
	var figures []plotto.Figure
	var drawn []string
	if *keepCast && *redrawCast {
		return fmt.Errorf("-keep-cast and -redraw-cast say the opposite; choose one")
	}
	// A corpus that is not a deck can still be given figures: an English cast next to
	// the English corpus, attached in memory, with the corpus file untouched.
	if *cast && db.Cast == nil {
		pfad := *castFile
		if pfad == "" {
			sidecar := strings.TrimSuffix(*data, filepath.Ext(*data)) + "-cast.json"
			if _, statErr := os.Stat(sidecar); statErr == nil {
				pfad = sidecar
			}
		}
		if pfad != "" {
			figures, symbols, lang, err := plotto.LoadCast(pfad)
			if err != nil {
				return fmt.Errorf("cast %s: %w", pfad, err)
			}
			if lang != "" && lang != db.Language {
				fmt.Printf("cast %s is %s, the corpus is %s\n", filepath.Base(pfad), lang, db.Language)
			}
			db.AttachCast(figures, symbols)
		}
	}
	if *cast {
		switch {
		case storedCast != nil && len(storedCast.Figures) > 0 && !*redrawCast:
			// Der gespeicherte Stand ist der Plot: eine von Hand geänderte Figur
			// muss gedruckt werden, nicht überschrieben.
			figures = storedCast.Figures
			drawn = storedCast.Names
		case db.Cast == nil:
			return fmt.Errorf("this corpus carries no figures, so -cast would draw nothing")
		default:
			figures = plotto.DrawCast(db, rand.New(rand.NewPCG(*seed, *seed^0x68e31da4b0f2c1d3)))
			if *nameFile != "" {
				pack, err := names.Load(*nameFile)
				if err != nil {
					return err
				}
				drawn = pack.DrawMany(rand.New(rand.NewPCG(*seed, *seed^0x4f1bbcdc3b4c3b21)), len(figures))
			}
		}
	} else if *nameFile != "" {
		return fmt.Errorf("-names gives the figures their names, so it needs -cast")
	}
	roster := plotto.NewRoster(figures, drawn)
	say := func(s string) string { return roster.Apply(resolve(s)) }

	// Resolving up front fills the scene row, so the setting block shows what the
	// whole plot uses before the first card names it - and the file below can carry
	// the values it used.
	resolve(chain.Climax.Text)
	for _, s := range chain.Steps {
		resolve(s.Text)
	}

	// A plot on disk is what a session keeps: it is written first and then read
	// back, and everything below prints from the file. A field that does not
	// survive the file therefore shows in the output, not two commands later.
	if *out != "" {
		if _, statErr := os.Stat(*out); statErr == nil && !*force {
			return fmt.Errorf("%s exists; -force overwrites it (continuing in place is -from %s -out %s -force)",
				*out, *out, *out)
		}
		pf, err := plotto.NewPlotFile(db, chain, *data, *group, *seed, *steps)
		if err != nil {
			return err
		}
		pf.Cast = plotto.NewPlotCast(figures, drawn, res)
		if err := pf.Write(*out); err != nil {
			return err
		}
		back, err := plotto.LoadPlotFile(*out)
		if err != nil {
			return err
		}
		if err := back.CheckDeck(*data); err != nil {
			return err
		}
		chain = back.Chain
		fmt.Printf("plot written to %s, %d step(s)\n", *out, len(chain.Steps))
		if problems := chain.Check(db); len(problems) > 0 {
			return fmt.Errorf("the plot just written does not hold:\n%s", plotto.CheckLines(problems))
		}
	}

	// The path line is what bookcraft's `plan session --path` reads: card ids in
	// order, semicolons between them. It comes from the same chain that is
	// printed below, so plot and path cannot disagree.
	if *pathOnly {
		fmt.Println(plotto.PathOf(chain))
		return nil
	}
	if resumedFrom != "" {
		fmt.Printf("plot continued from %s in %q, %d step(s), seed %d\n", resumedFrom, *group, len(chain.Steps), *seed)
	} else {
		fmt.Printf("plot in %q, %d step(s), seed %d\n", *group, len(chain.Steps), *seed)
	}
	// A corpus without a price or a thread layer is a different engine, not a broken
	// plot: say it once, so an empty line is not read as an error.
	if !db.Caps.Cost || !db.Caps.Threads {
		var fehlt []string
		if !db.Caps.Cost {
			fehlt = append(fehlt, "no price")
		}
		if !db.Caps.Threads {
			fehlt = append(fehlt, "no threads")
		}
		if !db.Caps.Heat {
			fehlt = append(fehlt, "no heat")
		}
		fmt.Printf("this corpus has %s: the text of each step is the whole scene\n",
			strings.Join(fehlt, ", "))
	}

	if res != nil {
		// Printed once, so a reader sees why the same prop or place comes back in a
		// later card: the whole plot plays in one scene.
		quelle := *background
		if quelle == "" && resumedFrom != "" {
			quelle = "stored in " + filepath.Base(resumedFrom)
		}
		fmt.Printf("setting: %s, scene %d\n", quelle, res.Scene())
		for _, v := range res.Values(db) {
			fmt.Printf("  %s: %s\n", v.Token, v.Value)
		}
	}
	var ops []plotto.Transform
	item, ending := "conflict", "climax"
	if db.IsPack() {
		item, ending = "card", "ending"
	}
	for i, s := range chain.Steps {
		if *applyTransform {
			ops = append(ops, plotto.ParseTransform(s.Transform)...)
		}
		label := s.Group
		if s.Subgroup != "" {
			label += ": " + s.Subgroup
		}
		// The bridge belongs above the card it answers: it is what the previous step
		// left behind, and it prints only while that thread is still open.
		if s.Bridge != "" {
			fmt.Printf("\n    inzwischen: %s\n", say(s.Bridge))
		}
		fmt.Printf("\n[%d] %s %s - %s\n", i+1, s.ConflictID, s.Via, label)
		// The situation is the line above the wording. When it only paraphrases the
		// wording, printing both reads like a stutter, so it is skipped then.
		situation := say(s.BClauseText)
		if !saysTheSame(situation, say(s.Text)) {
			fmt.Printf("    situation: %s\n", situation)
		}
		text, characters := resolve(s.Text), s.Characters
		if *applyTransform {
			text = plotto.ApplyTransform(text, ops)
			characters = plotto.ApplyToCharacters(characters, ops)
		}
		variants := plotto.Variants(text)
		if *neutral {
			// With they/them both wordings say the same thing, so one is enough.
			variants = variants[:1]
		}
		for _, variant := range variants {
			if *clean {
				variant = plotto.Clean(variant)
			}
			if *neutral {
				variant = plotto.Neutralize(variant)
			}
			fmt.Printf("    %s\n", roster.Apply(variant))
		}
		// With names on the cards the letter list says nothing new.
		if roster.Empty() {
			fmt.Printf("    characters: %s\n", strings.Join(characters, ", "))
		}
		if s.Cost != "" {
			fmt.Printf("    preis: %s\n", say(s.Cost))
		}
		if *applyTransform && s.Transform != "" {
			fmt.Printf("    transform: %s\n", s.Transform)
		}
	}
	climax := say(chain.Climax.Text)
	if *neutral {
		climax = plotto.Neutralize(climax)
	}
	if chain.Climax.Clause == 0 {
		// No ending was reachable: the plot stopped with threads still open, and
		// drawing one anyway is what used to happen.
		fmt.Printf("\n%s: none earned", ending)
		if len(chain.Open) > 0 {
			fmt.Printf(" - still open: %s", strings.Join(chain.Open, ", "))
		}
		fmt.Println()
	} else if db.IsPack() {
		mark := ""
		if len(db.EndRequires) > 0 {
			mark = " (earned)"
		}
		fmt.Printf("\n%s %d%s: %s\n", ending, chain.Climax.Clause, mark, climax)
	} else {
		source := "c-clause"
		if !chain.Climax.Planned {
			source = "c-clause, none filed under this " + item
		}
		fmt.Printf("\n%s (%s %d): %s\n", ending, source, chain.Climax.Clause, climax)
	}
	if chain.Terminal {
		fmt.Printf("end of the chain: this %s has no follow-up in the corpus.\n", item)
	} else {
		fmt.Printf("stopped at the step limit; the corpus would carry on.\n")
	}
	if len(figures) > 0 {
		fmt.Printf("\ncast (%d figures):\n", len(figures))
		for i, f := range figures {
			name := f.Symbol
			if i < len(drawn) && drawn[i] != "" {
				name = drawn[i]
			}
			role := f.Role
			if role == "" {
				role = "figure"
			}
			fmt.Printf("\n  %s (%s): %s\n", name, role, f.Archetype)
			// The dossier prints fragments, not full sentences: the name is the
			// heading, so no clause needs a subject and no verb needs to agree
			// with a gender. That is what holds German declension together.
			for _, s := range f.Scales {
				// English prints the scale as a fragment ("very open."); German
				// prints a verb ("Ist sehr offen."), because a bare adjective there
				// reads like a missing sentence.
				if db.Language == "de" {
					fmt.Printf("    Ist %s.\n", s.Value)
				} else {
					fmt.Printf("    %s.\n", s.Value)
				}
			}
			for _, t := range f.Traits {
				fmt.Printf("    %s.\n", capitalize(t.Value))
			}
			for _, clause := range f.Synthesis {
				fmt.Printf("    %s.\n", capitalize(clause))
			}
			if f.Position != "" {
				fmt.Printf("    %s.\n", capitalize(f.Position))
			}
			if f.Bond != "" && f.BondOther != "" {
				line := strings.ReplaceAll(f.Bond, "{other}", roster.Short(f.BondOther))
				fmt.Printf("    %s.\n", capitalize(line))
			}
		}
	}
	if *clues > 0 {
		// The clues come from their own source, like the background, so the same
		// seed gives the same case.
		clueRand := rand.New(rand.NewPCG(*seed, *seed^0x2545f4914f6cdd1d))
		cluesDrawn := plotto.DrawClues(db, clueRand, *clues)
		fmt.Printf("\nclues (%d of %d, laid open):\n", len(cluesDrawn), len(db.Clues))
		hard, soft := 0, 0
		for _, c := range cluesDrawn {
			if c.Weight == "hard" {
				hard++
			} else {
				soft++
			}
			fmt.Printf("  [%s %d] %s -> %s: %s\n", c.Weight, c.Value(), c.ID,
				strings.Join(c.PointsTo, ", "), say(c.Text))
			if c.Stage != "" {
				fmt.Printf("           stage: %s\n", c.Stage)
			}
		}
		fmt.Printf("\nsuspects:\n")
		for _, s := range db.Suspects {
			fmt.Printf("  %s - %s\n", s.Symbol, s.Name)
			for _, st := range s.Statements {
				fmt.Printf("    - %s\n", say(st))
			}
		}
		fmt.Printf("\nthe theory: %d hard x2 + %d soft x1 = %d. Roll 2d10 and stay at or below %d\n",
			hard, soft, plotto.TheoryValue(cluesDrawn), plotto.TheoryValue(cluesDrawn))
	}
	return nil
}

// saysTheSame reports whether the summary only repeats the wording. Word overlap
// is a blunt measure on purpose: a summary that says something else keeps four of
// ten words different, a paraphrase keeps almost none.
func saysTheSame(summary, text string) bool {
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r)
		}) {
			if len(w) > 2 {
				out[w] = true
			}
		}
		return out
	}
	a, b := words(summary), words(text)
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	small := len(a)
	if len(b) < small {
		small = len(b)
	}
	shared := 0
	for w := range a {
		if b[w] {
			shared++
		}
	}
	return float64(shared)/float64(small) > 0.7
}

// capitalize raises the first letter of a dossier fragment, so it reads as a line
// of its own under the figure's name.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// resolveData turns a relative corpus path into one next to the binary when the
// working directory has none.
func resolveData(path string) string {
	if path == defaultData {
		if _, err := os.Stat(path); err == nil {
			return path
		}
		if exe, err := os.Executable(); err == nil {
			candidate := filepath.Join(filepath.Dir(exe), defaultData)
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	return path
}

// runNew writes a deck skeleton that already obeys the structural rules, so the
// author replaces text instead of wiring links.
func runNew(args []string) error {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	genre := fs.String("genre", "", "the deck's genre, a background must fit it")
	stages := fs.Int("stages", 6, "stages including the finale")
	cards := fs.Int("cards", 6, "cards per stage")
	name := fs.String("name", "", "the deck's name")
	lang := fs.String("language", "de", "de or en")
	out := fs.String("out", "", "where the skeleton goes")
	force := fs.Bool("force", false, "overwrite an existing file")
	fs.Parse(args)

	if *genre == "" {
		return fmt.Errorf("-genre says what the deck is for; without it no background fits")
	}
	if *out == "" {
		return fmt.Errorf("-out names the file to write")
	}
	if _, statErr := os.Stat(*out); statErr == nil && !*force {
		return fmt.Errorf("%s exists; -force overwrites it", *out)
	}
	data, err := plotto.Skeleton(plotto.SkeletonOptions{
		Name: *name, Genre: *genre, Language: *lang, Stages: *stages, Cards: *cards,
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	// A skeleton that does not validate would be a trap, so it is checked here and
	// not by the author two hours later.
	db, err := plotto.Load(*out)
	if err != nil {
		return err
	}
	if problems := plotto.Validate(db); len(problems) > 0 {
		return fmt.Errorf("the skeleton does not hold, this is a fault in plotergeist:\n%s", plotto.CheckLines(problems))
	}
	fmt.Printf("wrote %s: %d stages, %d cards, 12 endings, genre %s\n",
		*out, *stages, *stages**cards, *genre)
	return nil
}

// pinList collects -pin STEP:CARDID, which may be given more than once.
type pinList struct {
	pins []plotto.Pin
}

func (l *pinList) String() string { return "" }

func (l *pinList) Set(value string) error {
	stepText, card, ok := strings.Cut(value, ":")
	if !ok {
		return fmt.Errorf("-pin wants STEP:CARDID, %q has no colon", value)
	}
	step, err := strconv.Atoi(stepText)
	if err != nil {
		return fmt.Errorf("-pin wants a number before the colon, %q is not one", stepText)
	}
	l.pins = append(l.pins, plotto.Pin{Step: step, Card: card})
	return nil
}

// runReport says what a deck is: stages, threads, endings, text health, and a
// verdict that lists what would make plots dull. It is not a legality check -
// validate does that - and it invents no thresholds.
func runReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	data := dataFlag(fs)
	fs.Parse(args)
	db, err := load(*data)
	if err != nil {
		return err
	}
	report := plotto.NewReport(db)
	if report.Name == "" {
		report.Name = filepath.Base(*data)
	}
	for _, line := range report.Lines() {
		fmt.Println(line)
	}
	return nil
}
