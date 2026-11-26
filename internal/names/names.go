// Package names builds person names from components. A name file is a style: a
// header that says how the names sound, and the parts they are built from. The
// generator only joins parts, so every name is made of material an author wrote.
package names

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"unicode"
)

// Pack is one naming style.
type Pack struct {
	Format string `json:"format"`
	Name   string `json:"name"`
	// Style is the header: it says in prose what kind of names this file makes, so
	// a reader at the table knows what to expect before drawing any.
	Style string `json:"style"`
	// Mode is "full" for a given name plus a family name, "given" for a first
	// name only.
	Mode   string `json:"mode"`
	Given  Parts  `json:"given"`
	Family Parts  `json:"family"`
}

// Parts are the components a name is built from. A list may be empty and is then
// skipped; there has to be at least one part to draw from.
type Parts struct {
	// Fixed holds whole names. If it is filled, the other lists of this name are
	// not used.
	Fixed  []string `json:"fixed"`
	Prefix []string `json:"prefix"`
	Stem   []string `json:"stem"`
	Ending []string `json:"ending"`
}

// Load reads a name file and checks its shape.
func Load(path string) (*Pack, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var p Pack
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if !strings.HasPrefix(p.Format, "plotgen-names/") {
		return nil, fmt.Errorf("%s: not a name file (format %q)", path, p.Format)
	}
	if problems := p.Check(); len(problems) > 0 {
		return nil, fmt.Errorf("%s: %s", path, strings.Join(problems, "; "))
	}
	return &p, nil
}

// Check reports the shape errors of a name file.
func (p *Pack) Check() []string {
	var problems []string
	if strings.TrimSpace(p.Name) == "" {
		problems = append(problems, "no name")
	}
	if strings.TrimSpace(p.Style) == "" {
		problems = append(problems, "no style header, so nobody knows what the names should sound like")
	}
	switch p.Mode {
	case "full", "given":
	case "":
		problems = append(problems, `no mode ("full" or "given")`)
	default:
		problems = append(problems, fmt.Sprintf("mode %q is neither full nor given", p.Mode))
	}
	problems = append(problems, partsProblem("given", p.Given)...)
	if p.Mode != "given" {
		problems = append(problems, partsProblem("family", p.Family)...)
	}
	return problems
}

func partsProblem(what string, parts Parts) []string {
	var problems []string
	if len(parts.Fixed) == 0 && len(parts.Stem) == 0 && len(parts.Prefix) == 0 {
		problems = append(problems, fmt.Sprintf("%s has nothing to build from", what))
	}
	// A prefix that is also an ending builds "Bergberg" and "Vikvik". That is a
	// data fault, not a matter of taste, so it is refused at load time.
	for _, p := range parts.Prefix {
		for _, e := range parts.Ending {
			if strings.EqualFold(p, e) {
				problems = append(problems, fmt.Sprintf("%s builds %q twice (%q is prefix and ending)", what, p+e, p))
			}
		}
	}
	for _, list := range []struct {
		name   string
		values []string
	}{{"fixed", parts.Fixed}, {"prefix", parts.Prefix}, {"stem", parts.Stem}, {"ending", parts.Ending}} {
		for _, v := range list.values {
			if strings.TrimSpace(v) == "" {
				problems = append(problems, fmt.Sprintf("%s.%s holds an empty part", what, list.name))
				break
			}
		}
	}
	return problems
}

// Draw builds one name.
func (p *Pack) Draw(rng *rand.Rand) string {
	return join(p.parts(rng))
}

// parts draws the pieces separately, so DrawMany can avoid repeating a given name
// while there are unused ones left.
func (p *Pack) parts(rng *rand.Rand) (given, family string) {
	given = build(p.Given, rng)
	if p.Mode == "given" || (len(p.Family.Fixed) == 0 && len(p.Family.Stem) == 0 && len(p.Family.Prefix) == 0) {
		return given, ""
	}
	return given, build(p.Family, rng)
}

func join(given, family string) string {
	if family == "" {
		return upperFirst(given)
	}
	return upperFirst(given) + " " + upperFirst(family)
}

// DrawMany builds n distinct names. A small file can run out of combinations, so
// the attempts are capped and the last draws may repeat; that is visible in the
// output rather than an error, because a table with two Idas is not a crash.
func (p *Pack) DrawMany(rng *rand.Rand, n int) []string {
	out := make([]string, 0, n)
	seen := map[string]bool{}
	usedGiven := map[string]bool{}
	usedFamily := map[string]bool{}
	// A given name repeats only when its list is exhausted: four Idas in eight
	// names reads like a fault, even though every full name is distinct.
	budget := n*8 + 16
	for len(out) < n {
		given, family := p.parts(rng)
		name := join(given, family)
		full := len(usedGiven) >= count(p.Given)
		fullFamily := len(usedFamily) >= count(p.Family)
		if seen[name] || (!full && usedGiven[given]) || (!fullFamily && usedFamily[family]) {
			if budget--; budget <= 0 {
				out = append(out, name)
			}
			continue
		}
		seen[name] = true
		usedGiven[given] = true
		usedFamily[family] = true
		out = append(out, name)
	}
	return out
}

func build(p Parts, rng *rand.Rand) string {
	if len(p.Fixed) > 0 {
		return p.Fixed[rng.IntN(len(p.Fixed))]
	}
	var b strings.Builder
	for _, list := range [][]string{p.Prefix, p.Stem, p.Ending} {
		if len(list) == 0 {
			continue
		}
		b.WriteString(list[rng.IntN(len(list))])
	}
	return b.String()
}

func upperFirst(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// Combinations is how many names the pack can build, for the validate report.
func (p *Pack) Combinations() map[string]int {
	out := map[string]int{"given": count(p.Given), "family": count(p.Family)}
	if p.Mode == "given" {
		out["full"] = out["given"]
	} else {
		out["full"] = out["given"] * out["family"]
	}
	return out
}

func count(p Parts) int {
	if len(p.Fixed) > 0 {
		return len(p.Fixed)
	}
	n := 1
	any := false
	for _, list := range [][]string{p.Prefix, p.Stem, p.Ending} {
		if len(list) > 0 {
			n *= len(list)
			any = true
		}
	}
	if !any {
		return 0
	}
	return n
}
