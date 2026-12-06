package plotto

import (
	"strings"
	"testing"
)

// A deck that only sets a thread never closes it, so no ending can be earned on
// it. The check has to say so before a plot shows the hole.
func TestThreadCheckCatchesOpenAndUnknownThreads(t *testing.T) {
	db := &DB{
		Masterplot: Masterplot{
			CClauses: []Clause{{Number: 1, Text: "es endet gut"}},
		},
		Conflicts: []Conflict{
			{ID: "a", Heat: 3, Sets: []string{"gesehen"}, Cost: "  "},
			{ID: "b", Heat: 9, Pays: []string{"gesehen", "nimmer"}},
		},
		Bridges:     []Bridge{{When: "nimmer", Say: "x"}, {When: "gesehen"}, {Say: "y"}},
		EndRequires: map[int][]string{1: {"gesehen", "nimmer"}, 7: {"gesehen"}},
	}
	var b strings.Builder
	for _, p := range CheckThreads(db) {
		b.WriteString(p.String() + "\n")
	}
	got := b.String()
	for _, want := range []string{
		"heat 9 is outside 1..5",
		"a cost that is only whitespace",
		`"nimmer" is closed by 1 item(s) and opened by none`,
		`bridges "nimmer", which no card opens`,
		`the bridge for "gesehen" has no text`,
		"a bridge without a thread",
		`ending 1 requires "nimmer", which no card opens`,
		"ending 7 has requirements but no text",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing finding %q in:\n%s", want, got)
		}
	}
	// "gesehen" is both opened and closed, so it must not be reported.
	if strings.Contains(got, `"gesehen" is opened by`) {
		t.Errorf("a thread that is paid was reported as open:\n%s", got)
	}
}

// A deck without the state layer must not grow findings out of nothing.
func TestThreadCheckSilentOnADeckWithoutThreads(t *testing.T) {
	db := decksOfPacks(t)["romance"]
	if got := CheckThreads(db); len(got) != 0 {
		for _, p := range got {
			t.Errorf("unexpected finding: %s", p.String())
		}
	}
}
