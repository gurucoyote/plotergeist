package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func resolverFor(bg *Background) *Resolver {
	return NewResolver(bg, rand.New(rand.NewPCG(1, 1)))
}

// A value may carry a clause ("ein Vereinsheim, das seit Jahren leer steht"). If
// the deck goes on with words after it, the clause has to be closed, or the German
// reads as if the relative clause swallowed the rest of the sentence.
func TestAValueWithAClauseClosesIt(t *testing.T) {
	bg := &Background{
		Format: "plotgen-background/1",
		Name:   "test",
		Tokens: map[string][]string{
			"ORT": {"im Vereinsheim, das seit Jahren leer steht"},
		},
	}
	cases := []struct{ text, want string }{
		{"A steht {{ORT}} und wartet.", "A steht im Vereinsheim, das seit Jahren leer steht, und wartet."},
		{"A steht {{ORT}}.", "A steht im Vereinsheim, das seit Jahren leer steht."},
		{"A steht {{ORT}}, dann geht B.", "A steht im Vereinsheim, das seit Jahren leer steht, dann geht B."},
	}
	for _, c := range cases {
		got := resolverFor(bg).Text(c.text)
		if got != c.want {
			t.Errorf("%q\n got: %q\nwant: %q", c.text, got, c.want)
		}
	}
}

func TestAValueWithoutAClauseGetsNoComma(t *testing.T) {
	bg := &Background{
		Format: "plotgen-background/1",
		Name:   "test",
		Tokens: map[string][]string{"ORT": {"im Vereinsheim"}},
	}
	got := resolverFor(bg).Text("A steht {{ORT}} und wartet.")
	if got != "A steht im Vereinsheim und wartet." {
		t.Errorf("unexpected: %q", got)
	}
	if strings.Contains(got, ",,") {
		t.Errorf("double comma: %q", got)
	}
}
