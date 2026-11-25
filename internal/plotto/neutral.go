package plotto

import (
	"regexp"
	"strings"
)

// Neutralize rewrites the gendered wording of a permutation into they/them.
//
// Plotto was written in 1928 and names every protagonist as "he" or "she", with
// roles such as wife, husband, son and daughter. The rewrite replaces pronouns,
// fixes the verb that follows a subject pronoun (they give, not they gives) and
// swaps the role nouns for neutral ones.
//
// The price: with "they" the text no longer says which of the two characters is
// meant. That is what neutral language costs here and it is the reason the raw
// text stays available.
func Neutralize(text string) string {
	words := tokenize(text)
	for i := 0; i < len(words); i++ {
		if !isWord(words[i]) {
			continue
		}
		lower := strings.ToLower(words[i])
		if to, ok := roleWords[lower]; ok {
			words[i] = keepCase(words[i], to)
			continue
		}
		switch lower {
		case "he", "she":
			words[i] = keepCase(words[i], "they")
			fixVerbAfter(words, i)
		case "him", "himself", "herself":
			to := "them"
			if lower == "himself" || lower == "herself" {
				to = "themself"
			}
			words[i] = keepCase(words[i], to)
		case "his":
			words[i] = keepCase(words[i], "their")
		case "hers":
			words[i] = keepCase(words[i], "theirs")
		case "her":
			words[i] = keepCase(words[i], herForm(words, i))
		}
	}
	return joinTokens(words)
}

// herForm decides between "their" and "them". "her" is both possessive and
// object case, so the next word decides: before an article, a preposition, an
// adverb, a verb or punctuation it is object case, otherwise possessive.
func herForm(words []string, i int) string {
	next := nextWord(words, i)
	if next == "" || objectCaseFollowers[strings.ToLower(next)] {
		return "them"
	}
	if strings.HasSuffix(next, "s") && !strings.HasSuffix(next, "ss") && !strings.HasSuffix(next, "’s") {
		return "them"
	}
	return "their"
}

// fixVerbAfter brings the verb into line with "they": the singular third person
// form loses its ending (gives -> give, tries -> try, goes -> go), and the four
// irregulars are replaced outright.
func fixVerbAfter(words []string, pronoun int) {
	i := nextWordIndex(words, pronoun)
	// Adverbs sit between the pronoun and its verb: "they secretly adores".
	for i >= 0 && isAdverb(words[i]) {
		i = nextWordIndex(words, i)
	}
	if i < 0 {
		return
	}
	verb := strings.ToLower(words[i])
	if to, ok := irregularVerbs[verb]; ok {
		words[i] = keepCase(words[i], to)
		return
	}
	if strings.HasSuffix(verb, "ies") {
		words[i] = keepCase(words[i], strings.TrimSuffix(verb, "ies")+"y")
		return
	}
	for _, ending := range []string{"ches", "shes", "sses", "xes", "zes"} {
		if strings.HasSuffix(verb, ending) {
			words[i] = keepCase(words[i], strings.TrimSuffix(verb, "es"))
			return
		}
	}
	if strings.HasSuffix(verb, "oes") {
		words[i] = keepCase(words[i], strings.TrimSuffix(verb, "es"))
		return
	}
	if strings.HasSuffix(verb, "s") && !strings.HasSuffix(verb, "ss") && !strings.HasSuffix(words[i], "’s") {
		words[i] = keepCase(words[i], strings.TrimSuffix(verb, "s"))
	}
}

func isAdverb(word string) bool {
	lower := strings.ToLower(word)
	if strings.HasSuffix(lower, "ly") {
		return true
	}
	return adverbs[lower]
}

var adverbs = map[string]bool{
	"secretly": true, "always": true, "never": true, "often": true, "usually": true,
	"really": true, "still": true, "just": true, "also": true, "only": true,
	"not": true, "soon": true, "then": true, "now": true, "already": true,
	"finally": true, "suddenly": true, "quickly": true, "slowly": true, "again": true,
}

var irregularVerbs = map[string]string{
	"is":   "are",
	"was":  "were",
	"has":  "have",
	"does": "do",
	// "-ies" usually means try -> tries, but these verbs keep their e.
	"dies": "die",
	"lies": "lie",
	"ties": "tie",
}

var objectCaseFollowers = map[string]bool{
	"a": true, "an": true, "the": true,
	"to": true, "for": true, "with": true, "in": true, "into": true, "from": true,
	"of": true, "by": true, "at": true, "on": true, "upon": true, "over": true,
	"under": true, "about": true, "toward": true, "towards": true, "as": true,
	"and": true, "or": true, "but": true, "than": true,
	"too": true, "very": true, "so": true, "quite": true, "always": true,
	"never": true, "still": true, "also": true, "not": true, "only": true,
	"just": true, "well": true, "again": true, "already": true,
}

var roleWords = map[string]string{
	"man": "person", "men": "people", "woman": "person", "women": "people",
	"boy": "child", "girl": "child", "boys": "children", "girls": "children",
	"wife": "spouse", "husband": "spouse", "wives": "spouses", "husbands": "spouses",
	"son": "child", "daughter": "child", "sons": "children", "daughters": "children",
	"mother": "parent", "father": "parent", "mothers": "parents", "fathers": "parents",
	"brother": "sibling", "sister": "sibling", "brothers": "siblings", "sisters": "siblings",
	"king": "monarch", "queen": "monarch", "prince": "royal heir", "princess": "royal heir",
	"lady": "person", "gentleman": "person", "ladies": "people", "gentlemen": "people",
	"widower": "widowed person", "widow": "widowed person",
	"bride": "partner-to-be", "groom": "partner-to-be",
	"fiance": "betrothed", "fiancee": "betrothed", "fiancé": "betrothed", "fiancée": "betrothed",
	"actress": "actor",
	"uncle":   "relative", "aunt": "relative", "nephew": "relative", "niece": "relative",
	"maid": "servant", "heiress": "heir", "bachelor": "unmarried person", "spinster": "unmarried person",
	"policeman": "police officer", "foreman": "supervisor", "coquette": "flirt", "mistress": "lover",
	"grandfather": "grandparent", "grandmother": "grandparent",
	"duke": "noble", "duchess": "noble", "baron": "noble", "baroness": "noble",
	"count": "noble", "countess": "noble", "sultan": "ruler", "sultana": "ruler",
	"sheik": "ruler", "sheikh": "ruler", "lad": "young person", "lass": "young person",
	"mr": "Mx", "mrs": "Mx", "miss": "Mx", "madam": "Mx", "sir": "Mx", "dame": "Mx",
	"nephews": "relatives", "nieces": "relatives", "uncles": "relatives", "aunts": "relatives",
	"son-in-law": "child-in-law", "daughter-in-law": "child-in-law",
	"father-in-law": "parent-in-law", "mother-in-law": "parent-in-law",
	"brother-in-law": "sibling-in-law", "sister-in-law": "sibling-in-law",
}

var reToken = regexp.MustCompile(`[A-Za-z][A-Za-z'’-]*|[^A-Za-z]+`)

func tokenize(text string) []string {
	return reToken.FindAllString(text, -1)
}

func isWord(t string) bool {
	if t == "" {
		return false
	}
	c := t[0]
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func nextWordIndex(words []string, from int) int {
	for i := from + 1; i < len(words); i++ {
		if isWord(words[i]) {
			return i
		}
		if strings.TrimSpace(words[i]) != "" {
			return -1 // punctuation ends the clause
		}
	}
	return -1
}

func nextWord(words []string, from int) string {
	i := nextWordIndex(words, from)
	if i < 0 {
		return ""
	}
	return words[i]
}

func keepCase(original, replacement string) string {
	if original == "" {
		return replacement
	}
	if original[0] >= 'A' && original[0] <= 'Z' {
		return strings.ToUpper(replacement[:1]) + replacement[1:]
	}
	return replacement
}

func joinTokens(tokens []string) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteString(t)
	}
	return b.String()
}

// GenderedWords lists the words Neutralize rewrites, for a scan over the corpus.
var GenderedWords = []string{
	"he", "him", "his", "himself", "she", "her", "hers", "herself",
	"man", "men", "woman", "women", "boy", "girl", "boys", "girls",
	"wife", "husband", "wives", "husbands", "son", "daughter", "sons", "daughters",
	"mother", "father", "mothers", "fathers", "brother", "sister", "brothers", "sisters",
	"king", "queen", "lady", "gentleman", "ladies", "gentlemen",
	"widower", "widow", "bride", "groom", "fiance", "fiancee", "fiancé", "fiancée",
	"actress", "uncle", "aunt", "nephew", "niece", "uncles", "aunts", "nephews", "nieces",
	"maid", "heiress", "bachelor", "spinster", "policeman", "foreman", "coquette",
	"mistress", "grandfather", "grandmother", "duke", "duchess", "baron", "baroness",
	"count", "countess", "sultan", "sultana", "sheik", "sheikh", "lad", "lass",
	"mr", "mrs", "miss", "madam", "sir", "dame",
	"son-in-law", "daughter-in-law", "father-in-law", "mother-in-law",
	"brother-in-law", "sister-in-law",
}

// CountGendered counts the occurrences of GenderedWords in text, word by word.
func CountGendered(text string) map[string]int {
	counts := map[string]int{}
	for _, t := range tokenize(text) {
		if !isWord(t) {
			continue
		}
		lower := strings.ToLower(t)
		for _, g := range GenderedWords {
			if lower == g {
				counts[g]++
				break
			}
		}
	}
	return counts
}
