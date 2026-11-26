package names

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func shipped(t *testing.T) map[string]*Pack {
	t.Helper()
	files, err := filepath.Glob("../../packs/names/*.json")
	if err != nil || len(files) < 3 {
		t.Fatalf("expected the shipped styles, found %v (%v)", files, err)
	}
	out := map[string]*Pack{}
	for _, file := range files {
		pack, err := Load(file)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(file), err)
		}
		out[filepath.Base(file)] = pack
	}
	return out
}

func TestEveryStyleCarriesItsHeader(t *testing.T) {
	for name, pack := range shipped(t) {
		if len(pack.Style) < 80 {
			t.Errorf("%s: the style header is too short to explain anything: %q", name, pack.Style)
		}
		if c := pack.Combinations(); c["full"] < 16 {
			t.Errorf("%s: only %d names in the file", name, c["full"])
		}
	}
}

func TestATableGetsDistinctNames(t *testing.T) {
	for name, pack := range shipped(t) {
		for seed := uint64(0); seed < 20; seed++ {
			list := pack.DrawMany(rand.New(rand.NewPCG(seed, seed)), 12)
			if len(list) != 12 {
				t.Fatalf("%s: %d names instead of 12", name, len(list))
			}
			seen := map[string]bool{}
			for _, n := range list {
				if n == "" {
					t.Fatalf("%s: an empty name", name)
				}
				if seen[n] {
					t.Fatalf("%s seed %d: %q twice", name, seed, n)
				}
				seen[n] = true
				first, _ := utf8First(n)
				if !unicode.IsUpper(first) {
					t.Errorf("%s: %q does not start with a capital", name, n)
				}
				if strings.Count(n, "  ") > 0 || strings.HasPrefix(n, " ") || strings.HasSuffix(n, " ") {
					t.Errorf("%s: %q has stray spaces", name, n)
				}
			}
		}
	}
}

func utf8First(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}

// A list of eight names with four times "Ingrid" reads like a fault, even when
// every full name is distinct.
func TestAGivenNameRepeatsOnlyWhenItsListIsSpent(t *testing.T) {
	pack := shipped(t)["kleinstadt.json"]
	if pack == nil {
		t.Fatal("kleinstadt.json is missing")
	}
	for seed := uint64(0); seed < 20; seed++ {
		seen := map[string]bool{}
		for _, n := range pack.DrawMany(rand.New(rand.NewPCG(seed, seed)), 10) {
			given, _, ok := strings.Cut(n, " ")
			if !ok {
				t.Fatalf("%q has no family name", n)
			}
			if seen[given] {
				t.Fatalf("seed %d: %q came twice while its list was not spent", seed, given)
			}
			seen[given] = true
		}
	}
}

// Two figures sharing a surname read like a family, not like a cast.
func TestAFamilyNameRepeatsOnlyWhenItsListIsSpent(t *testing.T) {
	pack := shipped(t)["kleinstadt.json"]
	for seed := uint64(0); seed < 20; seed++ {
		seen := map[string]bool{}
		for _, n := range pack.DrawMany(rand.New(rand.NewPCG(seed, seed)), 10) {
			_, family, ok := strings.Cut(n, " ")
			if !ok {
				t.Fatalf("%q has no family name", n)
			}
			if seen[family] {
				t.Fatalf("seed %d: %q came twice while its list was not spent", seed, family)
			}
			seen[family] = true
		}
	}
}

func TestAGivenOnlyStyleHasOneWord(t *testing.T) {
	pack := shipped(t)["vornamen.json"]
	if pack == nil {
		t.Fatal("vornamen.json is missing")
	}
	if pack.Mode != "given" {
		t.Fatalf("mode %q, want given", pack.Mode)
	}
	for _, n := range pack.DrawMany(rand.New(rand.NewPCG(1, 1)), 10) {
		if strings.Contains(n, " ") {
			t.Errorf("%q has a family name, but the style says given names only", n)
		}
	}
}

func TestNamesAreRepeatable(t *testing.T) {
	pack := shipped(t)["nordisch.json"]
	draw := func() string {
		return strings.Join(pack.DrawMany(rand.New(rand.NewPCG(4, 4)), 6), "|")
	}
	if draw() != draw() {
		t.Fatal("the same seed drew two different lists")
	}
}

func TestCheckCatchesShapeErrors(t *testing.T) {
	cases := []struct {
		name  string
		pack  Pack
		wants string
	}{
		{"no style", Pack{Name: "x", Mode: "given", Given: Parts{Fixed: []string{"a"}}}, "no style header"},
		{"bad mode", Pack{Name: "x", Style: "s", Mode: "irgendwas", Given: Parts{Fixed: []string{"a"}}}, "neither full nor given"},
		{"nothing to build", Pack{Name: "x", Style: "s", Mode: "given"}, "nothing to build from"},
		{"empty part", Pack{Name: "x", Style: "s", Mode: "given", Given: Parts{Fixed: []string{"a", ""}}}, "empty part"},
		{"doubled part", Pack{Name: "x", Style: "s", Mode: "given",
			Given: Parts{Prefix: []string{"vik"}, Ending: []string{"vik"}}}, "twice"},
	}
	for _, c := range cases {
		joined := strings.Join(c.pack.Check(), "\n")
		if !strings.Contains(joined, c.wants) {
			t.Errorf("%s: missing %q in:\n%s", c.name, c.wants, joined)
		}
	}
}

func TestLoadRefusesAForeignFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	os.WriteFile(path, []byte(`{"format":"plotgen-cards/1","cards":[]}`), 0o644)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "not a name file") {
		t.Fatalf("unexpected answer: %v", err)
	}
}
