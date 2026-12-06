package plotto

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// A background is the setting a deck does not carry itself: the places, occasions,
// props and obligations that get filled into the placeholders a pack leaves open.
// One deck, many settings - that is the point of the layer.
type Background struct {
	Format string `json:"format"`
	Name   string `json:"name"`
	// Genre binds a setting to the deck it was written for. Two decks can ask for
	// the same placeholders and still want different worlds: a heist in a city and
	// a heist in the wilderness both use ORT, ANLASS, DING and ZIEL, yet a
	// background written for one of them reads wrong in the other.
	Genre  string              `json:"genre"`
	Tokens map[string][]string `json:"tokens"`
}

// tokenPattern matches a placeholder such as {{ORT}} inside card text.
var tokenPattern = regexp.MustCompile(`\{\{([A-Z0-9_]+)\}\}`)

// LoadBackground reads a background file and checks its shape.
func LoadBackground(path string) (*Background, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var bg Background
	if err := json.Unmarshal(raw, &bg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if !strings.HasPrefix(bg.Format, "plotgen-background/") {
		return nil, fmt.Errorf("%s: not a background (format %q)", path, bg.Format)
	}
	if len(bg.Tokens) == 0 {
		return nil, fmt.Errorf("%s holds no tokens", path)
	}
	// A background is a row of scenes: value i of every token belongs to scene i.
	// Equal lengths are what keeps place, target and prop of one plot consistent,
	// so they are a condition of loading, not a warning.
	scenes := -1
	for name, values := range bg.Tokens {
		if name != strings.ToUpper(name) {
			return nil, fmt.Errorf("%s: token %q is not upper case", path, name)
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("%s: token %q has no values", path, name)
		}
		if scenes == -1 {
			scenes = len(values)
		} else if len(values) != scenes {
			return nil, fmt.Errorf("%s: token %q has %d values, the others have %d", path, name, len(values), scenes)
		}
		for _, v := range values {
			if strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("%s: token %q has an empty value", path, name)
			}
		}
	}
	return &bg, nil
}

// Tokens lists the token names of a background, sorted.
func (b *Background) TokensSorted() []string {
	out := make([]string, 0, len(b.Tokens))
	for name := range b.Tokens {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Resolver fills placeholders. It draws one value per token and keeps it for the
// whole plot, so the place stays the same place from the first beat to the ending.
type Resolver struct {
	bg     *Background
	rnd    *rand.Rand
	values map[string]string
	scene  int // -1 until the first placeholder decides which scene this plot uses
}

// NewResolver returns a resolver that draws from the background with rnd.
func NewResolver(bg *Background, rnd *rand.Rand) *Resolver {
	return &Resolver{bg: bg, rnd: rnd, values: map[string]string{}, scene: -1}
}

// Text replaces every placeholder in s. A token the background does not define is
// left standing, so the reader sees the gap instead of a silent blank. A value that
// stands at the start of a sentence is capitalised, because a background cannot
// know where the deck puts it.
func (r *Resolver) Text(s string) string {
	if r == nil {
		return s
	}
	matches := tokenPattern.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		name := s[m[2]:m[3]]
		v, known := r.values[name]
		if !known {
			values := r.bg.Tokens[name]
			if len(values) == 0 {
				b.WriteString(s[m[0]:m[1]])
				last = m[1]
				continue
			}
			// The first placeholder picks the scene; every other token of this
			// plot takes its value from the same scene, so the place, the target
			// and the prop belong together.
			if r.scene < 0 {
				r.scene = r.rnd.IntN(len(values))
			}
			v = values[r.scene%len(values)]
			r.values[name] = v
		}
		if startsSentence(s, m[0]) {
			v = upperFirst(v)
		}
		b.WriteString(v)
		// A value that carries a comma carries a clause, and a clause has to be
		// closed before the sentence goes on: "eine Kündigung, die in der Schublade
		// liegt, ist nicht das". Without this the deck would have to know which of
		// its values have clauses - one value per token, one rule instead.
		if strings.Contains(v, ",") && continuesClause(s, m[1]) {
			b.WriteString(",")
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// Values returns the value each token took in this plot, in the order the deck
// asked for them. The output prints them once, so a reader sees why "Bootshaus"
// comes back in a later card.
func (r *Resolver) Values(db *DB) []struct{ Token, Value string } {
	if r == nil || r.bg == nil {
		return nil
	}
	var out []struct{ Token, Value string }
	for _, tok := range UsedTokens(db) {
		if v, ok := r.values[tok]; ok {
			out = append(out, struct{ Token, Value string }{tok, v})
		}
	}
	return out
}

// Scene is the index of the scene row this plot draws from, one based for people.
func (r *Resolver) Scene() int {
	if r == nil || r.scene < 0 {
		return 0
	}
	return r.scene + 1
}

// startsSentence reports whether position i begins a sentence: the text start, or
// after a full stop, a colon, a question or an exclamation mark.
func startsSentence(s string, i int) bool {
	j := i - 1
	for j >= 0 && (s[j] == ' ' || s[j] == '"' || s[j] == '\'' || s[j] == '-') {
		j--
	}
	if j < 0 {
		return true
	}
	switch s[j] {
	case '.', ':', '?', '!':
		return true
	}
	return false
}

// continuesClause reports whether the text after a placeholder goes on with words
// rather than punctuation.
func continuesClause(s string, i int) bool {
	for ; i < len(s); i++ {
		switch s[i] {
		case ' ':
			continue
		case '.', ',', ';', ':', '!', '?', ')', ']', '"', '\'':
			return false
		}
		return true
	}
	return false
}

func upperFirst(v string) string {
	runes := []rune(v)
	if len(runes) == 0 {
		return v
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// UsedTokens returns the placeholders a corpus uses, sorted and distinct.
func UsedTokens(db *DB) []string {
	seen := map[string]bool{}
	for _, c := range db.Conflicts {
		collectTokens(c.Situation, seen)
		for _, p := range c.Permutations {
			collectTokens(p.Text, seen)
		}
	}
	for _, n := range db.CClauseNumbers() {
		collectTokens(db.CClause(n), seen)
	}
	// The clue layer may use the same placeholders, so a background has to fill
	// them as well - otherwise a clue shows {{ORT}} at the table.
	for _, c := range db.Clues {
		collectTokens(c.Text, seen)
	}
	for _, s := range db.Suspects {
		for _, st := range s.Statements {
			collectTokens(st, seen)
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func collectTokens(s string, into map[string]bool) {
	for _, m := range tokenPattern.FindAllStringSubmatch(s, -1) {
		into[m[1]] = true
	}
}

// CheckBackground says whether a background has anything to do for a corpus and
// whether it can fill every placeholder. A corpus that asks for nothing makes the
// background a silent no-op, which is an error, not a success.
func CheckBackground(db *DB, bg *Background) error {
	return CheckBackgroundAllowing(db, bg, false)
}

// CheckBackgroundAllowing is CheckBackground with the genre guard switchable. The
// guard is a warning with teeth: using a setting of another genre is not always
// nonsense (a heist can happen in the wilds), but it has to be a decision, not an
// accident.
func CheckBackgroundAllowing(db *DB, bg *Background, allowForeign bool) error {
	if !allowForeign && db.Genre != "" && bg.Genre != "" && db.Genre != bg.Genre {
		return fmt.Errorf("this setting is written for %q, the deck is %q (pass -cross to use it anyway)",
			bg.Genre, db.Genre)
	}
	used := UsedTokens(db)
	if len(used) == 0 {
		return fmt.Errorf("this corpus asks for no placeholder, so a background would change nothing")
	}
	missing, _ := ValidateBackground(db, bg)
	if len(missing) > 0 {
		return fmt.Errorf("background cannot fill: %s", strings.Join(missing, ", "))
	}
	return nil
}

// ValidateBackground reports the placeholders a corpus uses that the background
// cannot fill, plus the tokens the background offers that no card asks for.
func ValidateBackground(db *DB, bg *Background) (missing, unused []string) {
	used := UsedTokens(db)
	usedSet := map[string]bool{}
	for _, name := range used {
		usedSet[name] = true
		if len(bg.Tokens[name]) == 0 {
			missing = append(missing, name)
		}
	}
	for name := range bg.Tokens {
		if !usedSet[name] {
			unused = append(unused, name)
		}
	}
	sort.Strings(unused)
	return missing, unused
}

// Snapshot returns the scene a plot plays in and the value each token took, so a
// plot file can carry the setting instead of pointing at a background file that may
// have changed since.
func (r *Resolver) Snapshot() (int, map[string]string) {
	if r == nil {
		return -1, nil
	}
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	// Scene is stored the way it is printed (1-based), so the file and the output
	// cannot disagree about which scene a plot plays in.
	return r.Scene(), out
}

// NewStoredResolver replays a snapshot: same scene, same values, and no drawing.
// The background is optional - the values are the setting, so a resumed plot needs
// no background file at all.
func NewStoredResolver(bg *Background, scene int, values map[string]string) *Resolver {
	// scene is 1-based, as printed; the resolver counts from 0.
	dup := make(map[string]string, len(values))
	for k, v := range values {
		dup[k] = v
	}
	return &Resolver{bg: bg, values: dup, scene: scene - 1}
}
