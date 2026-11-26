package plotto

import (
	"regexp"
	"strings"
)

// Transform is one character operation that Plotto applies when it follows a
// link: "ch A to A-2" renames A into A-2, "tr A & B" swaps A and B, "add A-3"
// brings a new character in. Applying them keeps the cast of a chain stable.
type Transform struct {
	Kind string // "rename" or "swap"
	A    string
	B    string
}

var (
	reRename     = regexp.MustCompile(`^ch\s+"?([A-Za-z0-9 -]+?)"?\s+to\s+"?([A-Za-z0-9 -]+?)"?$`)
	reSymbol     = regexp.MustCompile(`\b[A-Z]{1,3}(?:-[A-Z0-9]{1,3})?\b`)
	reBareRename = regexp.MustCompile(`^([A-Za-z0-9-]+)\s+to\s+([A-Za-z0-9-]+)$`)
)

// ParseTransform reads one transform string such as "ch A to A-2 & A-3 to A" or
// "tr A & B-3". Entries that only mark a variant ("-1", ", with the clause in
// parentheses") carry no character operation and are skipped.
func ParseTransform(raw string) []Transform {
	var out []Transform
	parts := strings.Split(raw, "&")
	for i := 0; i < len(parts); i++ {
		part := strings.TrimSpace(parts[i])
		switch {
		// "ch A to A-2 & A-3 to A": the continuation drops the "ch".
		case !strings.HasPrefix(part, "ch ") && reBareRename.MatchString(part):
			if m := reBareRename.FindStringSubmatch(part); m != nil {
				out = append(out, Transform{Kind: "rename", A: m[1], B: m[2]})
			}
		case strings.HasPrefix(part, "ch "):
			if m := reRename.FindStringSubmatch(part); m != nil {
				out = append(out, Transform{Kind: "rename", A: m[1], B: m[2]})
			}
		case strings.HasPrefix(part, "tr "):
			a := strings.TrimSpace(strings.TrimPrefix(part, "tr "))
			b := ""
			// "tr A & B-3": the second symbol is its own segment.
			if i+1 < len(parts) {
				next := strings.TrimSpace(parts[i+1])
				if isSymbolToken(next) {
					b = next
					i++
				}
			}
			if isSymbolToken(a) {
				out = append(out, Transform{Kind: "swap", A: a, B: b})
			}
		}
	}
	return out
}

func isSymbolToken(s string) bool {
	if s == "" || len(s) > 6 {
		return false
	}
	for _, r := range s {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// Mapping resolves the transforms into one symbol -> symbol table. A swap of two
// characters that appear in the same transform string stays a swap, not a chain.
func Mapping(ops []Transform) map[string]string {
	m := map[string]string{}
	for _, op := range ops {
		switch op.Kind {
		case "rename":
			m[op.A] = op.B
		case "swap":
			m[op.A] = op.B
			if op.B != "" {
				m[op.B] = op.A
			}
		}
	}
	return m
}

// ApplyTransform rewrites the character symbols of text according to ops. The
// mapping is computed once, so "ch A to B & B to A" cannot chain.
func ApplyTransform(text string, ops []Transform) string {
	m := Mapping(ops)
	if len(m) == 0 {
		return text
	}
	return reSymbol.ReplaceAllStringFunc(text, func(sym string) string {
		if to, ok := m[sym]; ok && to != "" {
			return to
		}
		return sym
	})
}

// ApplyToCharacters rewrites a character list the same way.
func ApplyToCharacters(chars []string, ops []Transform) []string {
	m := Mapping(ops)
	if len(m) == 0 {
		return chars
	}
	out := make([]string, len(chars))
	for i, c := range chars {
		if to, ok := m[c]; ok && to != "" {
			out[i] = to
			continue
		}
		out[i] = c
	}
	return out
}
