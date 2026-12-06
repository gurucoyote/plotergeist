package plotto

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// packCase says where a pack starts and where a full-length chain has to end.
type packCase struct {
	name  string
	file  string
	start string
	last  string
	steps int
	// backgrounds is the glob of the settings this deck can be played in. The
	// prefix says which deck a background belongs to.
	backgrounds string
}

var packCases = []packCase{
	{name: "heist", file: "../../packs/heist.json", start: "Der Auftrag", last: "Finale", steps: 0,
		backgrounds: "../../packs/backgrounds/heist-*.json"},
	{name: "romance", file: "../../packs/romance.json", start: "Begegnung", last: "Ende", steps: 0,
		backgrounds: "../../packs/backgrounds/romance-*.json"},
	{name: "mystery", file: "../../packs/mystery.json", start: "Der Fund", last: "Auflösung", steps: 0,
		backgrounds: "../../packs/backgrounds/mystery-*.json"},
	{name: "adventure", file: "../../packs/adventure.json", start: "Der Aufbruch", last: "Der Höhepunkt", steps: 0,
		backgrounds: "../../packs/backgrounds/adventure-*.json"},
}

func loadPackFile(t *testing.T, path string) *DB {
	t.Helper()
	db, err := Load(path)
	if err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	return db
}

func TestPacksAreClean(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			if problems := Validate(db); len(problems) != 0 {
				t.Fatalf("%d problems: %v", len(problems), problems)
			}
			if len(db.Conflicts) < 40 {
				t.Errorf("only %d cards, too few for a session", len(db.Conflicts))
			}
		})
	}
}

func TestPacksDeclareTheirLanguage(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			if db.Language != "de" {
				t.Errorf("language: got %q, want de", db.Language)
			}
		})
	}
	if db := loadReal(t); db.Language != "en" {
		t.Errorf("the Plotto export has to read as English, got %q", db.Language)
	}
}

func TestValidateReportsAMissingLanguage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "no-language.json")
	pack := `{"format":"plotgen-cards/1","cards":[
	  {"id":"x","group":"G","situation":"s","variants":[{"text":"t"}]}
	],"endings":[{"number":1,"text":"end","cards":["x"]}]}`
	if err := os.WriteFile(path, []byte(pack), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range Validate(db) {
		if strings.Contains(p.String(), "no language filed") {
			found = true
		}
	}
	if !found {
		t.Errorf("validate has to name the missing language, got %v", Validate(db))
	}
}

func TestPacksAreOneGraph(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			reachable := map[string]bool{}
			var queue []string
			for _, c := range db.InGroup(pc.start) {
				reachable[c.ID] = true
				queue = append(queue, c.ID)
			}
			for len(queue) > 0 {
				c, ok := db.Conflict(queue[0])
				queue = queue[1:]
				if !ok {
					continue
				}
				for _, p := range c.Permutations {
					for _, l := range append(append([]Link{}, p.LeadUps...), p.CarryOns...) {
						if !reachable[l.TargetConflict] {
							reachable[l.TargetConflict] = true
							queue = append(queue, l.TargetConflict)
						}
					}
				}
			}
			for _, c := range db.Conflicts {
				if !reachable[c.ID] {
					t.Errorf("card %q cannot be reached from %q", c.ID, pc.start)
				}
			}
		})
	}
}

func TestChainsArriveAtTheLastStage(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			short, unearned := 0, 0
			for seed := uint64(0); seed < 300; seed++ {
				chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), pc.steps).Chain(pc.start)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				last := chain.Steps[len(chain.Steps)-1]
				if last.Group != pc.last {
					short++
				}
				if len(chain.Steps) < 5 {
					t.Errorf("seed %d: chain of %d steps is too short", seed, len(chain.Steps))
				}
				if chain.Climax.Text == "" {
					// A deck with thread requirements can reach a plot that earns no
					// ending, and that is a finding the tool reports. It has to stay
					// rare, so it is counted instead of ignored.
					unearned++
				}
			}
			if short > 30 {
				t.Errorf("%d of 300 chains never reached %q", short, pc.last)
			}
			if unearned > 15 {
				t.Errorf("%d of 300 chains earned no ending", unearned)
			}
			t.Logf("%d of 300 chains earned no ending", unearned)
			t.Logf("%d of 300 chains ended before %q", short, pc.last)
		})
	}
}

func TestEndingsSpread(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			used := map[string]bool{}
			for seed := uint64(0); seed < 300; seed++ {
				chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), pc.steps).Chain(pc.start)
				if err != nil {
					t.Fatal(err)
				}
				used[chain.Climax.Text] = true
			}
			if len(used) < 8 {
				t.Errorf("only %d of %d endings showed up", len(used), len(db.CClauseNumbers()))
			}
		})
	}
}

// genderedWords would put a gender on a person. The romance deck names its
// figures A, B, C, D and nothing else, so no card can prescribe who does what.
var genderedWords = []string{
	"er", "sie", "ihm", "ihn", "ihr", "ihre", "ihrem", "ihnen", "ihres", "ihrer",
	"sein", "seine", "seinem", "seinen", "seiner",
	"mann", "männer", "frau", "frauen", "freund", "freundin", "kollege", "kollegin",
	"chef", "chefin", "vater", "mutter", "bruder", "schwester", "sohn", "tochter",
	"partner", "partnerin", "junge", "mädchen", "witwe", "witwer",
}

// hasWord reports whether w stands in s as its own word. Go's regexp has no
// lookbehind, so the text is split into words instead.
func hasWord(s, w string) bool {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	for _, f := range fields {
		if f == w {
			return true
		}
	}
	return false
}

func TestRomanceCarriesNoGender(t *testing.T) {
	db := loadPackFile(t, "../../packs/romance.json")
	texts := map[string]string{}
	for _, c := range db.Conflicts {
		texts["card "+c.ID+" situation"] = c.Situation
		for i, p := range c.Permutations {
			texts["card "+c.ID+" variant "+string(rune('a'+i))] = p.Text
		}
	}
	n := 0
	for _, number := range db.CClauseNumbers() {
		n++
		texts["ending "+string(rune('a'+n-1))] = db.CClause(number)
	}
	for _, w := range genderedWords {
		for where, text := range texts {
			if hasWord(text, w) {
				t.Errorf("%s uses %q: %s", where, w, text)
			}
		}
	}
}

func TestRomanceNeedsABackground(t *testing.T) {
	db := loadPackFile(t, "../../packs/romance.json")
	used := UsedTokens(db)
	if len(used) == 0 {
		t.Fatal("the romance deck leaves no placeholder open, so a background has nothing to do")
	}
	bg := &Background{Format: "plotgen-background/1", Name: "empty", Tokens: map[string][]string{}}
	missing, _ := ValidateBackground(db, bg)
	if len(missing) != len(used) {
		t.Errorf("an empty background should miss every placeholder: got %v", missing)
	}
}

func TestBackgroundsFillTheDeck(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			files, err := filepath.Glob(pc.backgrounds)
			if err != nil || len(files) < 2 {
				t.Fatalf("every deck needs at least two settings, found %v (%v)", files, err)
			}
			for _, file := range files {
				t.Run(filepath.Base(file), func(t *testing.T) {
					bg, err := LoadBackground(file)
					if err != nil {
						t.Fatalf("load: %v", err)
					}
					if err := CheckBackground(db, bg); err != nil {
						t.Fatalf("%s does not fit %s: %v", filepath.Base(file), pc.name, err)
					}
					// Every text of the deck has to come out without a placeholder left.
					res := NewResolver(bg, rand.New(rand.NewPCG(1, 2)))
					for _, c := range db.Conflicts {
						if out := res.Text(c.Situation); strings.Contains(out, "{{") {
							t.Errorf("card %s: %s", c.ID, out)
						}
						for _, p := range c.Permutations {
							if out := res.Text(p.Text); strings.Contains(out, "{{") {
								t.Errorf("card %s: %s", c.ID, out)
							}
						}
					}
					for _, number := range db.CClauseNumbers() {
						if out := res.Text(db.CClause(number)); strings.Contains(out, "{{") {
							t.Errorf("ending %d: %s", number, out)
						}
					}
				})
			}
		})
	}
}

// A deck plus a background has to give the same beats with any setting: the
// setting decides where and what, not which cards come up.
func TestAPlotKeepsItsBeatsAcrossSettings(t *testing.T) {
	for _, pc := range packCases {
		t.Run(pc.name, func(t *testing.T) {
			db := loadPackFile(t, pc.file)
			files, err := filepath.Glob(pc.backgrounds)
			if err != nil || len(files) < 2 {
				t.Fatalf("need two settings: %v %v", files, err)
			}
			beats := map[string][]string{}
			for _, file := range files {
				bg, err := LoadBackground(file)
				if err != nil {
					t.Fatal(err)
				}
				res := NewResolver(bg, rand.New(rand.NewPCG(11, 11)))
				chain, err := NewGenerator(db, rand.New(rand.NewPCG(11, 11)), pc.steps).Chain(pc.start)
				if err != nil {
					t.Fatal(err)
				}
				var ids []string
				for _, s := range chain.Steps {
					ids = append(ids, res.Text(s.ConflictID))
				}
				beats[filepath.Base(file)] = ids
			}
			var first string
			for name := range beats {
				if first == "" {
					first = name
					continue
				}
				if strings.Join(beats[name], ",") != strings.Join(beats[first], ",") {
					t.Errorf("%s and %s tell different stories: %v vs %v", first, name, beats[first], beats[name])
				}
			}
		})
	}
}

func TestBackgroundNeedsAPlaceholderInTheDeck(t *testing.T) {
	bg, err := LoadBackground("../../packs/backgrounds/romance-kleinstadt.json")
	if err != nil {
		t.Fatal(err)
	}
	romance := loadPackFile(t, "../../packs/romance.json")
	if err := CheckBackground(romance, bg); err != nil {
		t.Errorf("the romance deck has to accept the background: %v", err)
	}
	heist := loadPackFile(t, "../../packs/heist.json")
	if err := CheckBackground(heist, bg); err == nil {
		t.Error("the heist deck asks for no placeholder, so a background has to be refused")
	}
}

func TestResolverKeepsOneValuePerToken(t *testing.T) {
	bg, err := LoadBackground("../../packs/backgrounds/romance-kleinstadt.json")
	if err != nil {
		t.Fatal(err)
	}
	r := NewResolver(bg, rand.New(rand.NewPCG(9, 9)))
	first := r.Text("{{ORT}}")
	if again := r.Text("{{ORT}}"); again != first {
		t.Fatalf("the place changed inside one plot: %q then %q", first, again)
	}
	same := NewResolver(bg, rand.New(rand.NewPCG(9, 9)))
	if same.Text("{{ORT}}") != first {
		t.Error("the same seed should fill the same place")
	}
}

func TestResolverCapitalizesAtSentenceStart(t *testing.T) {
	bg, err := LoadBackground("../../packs/backgrounds/romance-grossstadt.json")
	if err != nil {
		t.Fatal(err)
	}
	r := NewResolver(bg, rand.New(rand.NewPCG(4, 4)))
	got := r.Text("{{ORT}} ist zu. {{ORT}} bleibt zu. A wartet {{ORT}}.")
	sentences := strings.Split(got, ". ")
	if len(sentences) != 3 {
		t.Fatalf("expected three sentences, got %q", got)
	}
	for _, s := range sentences[:2] {
		if !unicode.IsUpper([]rune(s)[0]) {
			t.Errorf("sentence does not start with a capital: %q", s)
		}
	}
	_, after, found := strings.Cut(sentences[2], "wartet ")
	if !found || !unicode.IsLower([]rune(after)[0]) {
		t.Errorf("in the middle of a sentence the value has to stay lower case: %q", sentences[2])
	}
}

func TestUnknownPlaceholderStaysVisible(t *testing.T) {
	bg, err := LoadBackground("../../packs/backgrounds/romance-grossstadt.json")
	if err != nil {
		t.Fatal(err)
	}
	r := NewResolver(bg, rand.New(rand.NewPCG(1, 1)))
	if got := r.Text("{{NIRGENDS}}"); got != "{{NIRGENDS}}" {
		t.Errorf("an unfillable placeholder has to stay readable, got %q", got)
	}
}
