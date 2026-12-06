package plotto

import (
	"encoding/json"
	"fmt"
)

// SkeletonOptions say what the generated deck should look like. Everything else
// is wiring that a hand-built deck gets wrong: reachability, jumps and the fact
// that no card may be a dead end.
type SkeletonOptions struct {
	Name     string
	Genre    string
	Language string
	Stages   int
	Cards    int
}

// Skeleton is a deck that is valid from the first line: placeholder text only,
// but every structural rule already holds. The author replaces text, never wiring.
//
// The shape:
//   - Stages-1 working stages and one finale, groups and ids numbered;
//   - card i of a stage leads into card i and i+1 of the next stage, so jumps exist;
//   - a carry-on inside the stage keeps a card that leads nowhere from being a
//     dead end (lead-ups already cover every non-finale card, the carry-on is the
//     in-stage detour a plot may take);
//   - the finale has no links at all;
//   - twelve endings filed evenly under the finale cards, none with requirements,
//     because a deck without threads has none to require.
func Skeleton(o SkeletonOptions) ([]byte, error) {
	if o.Stages < 2 {
		return nil, fmt.Errorf("a deck needs at least two stages, one of them a finale; %d is not enough", o.Stages)
	}
	if o.Cards < 2 {
		return nil, fmt.Errorf("a stage needs at least two cards; %d is not enough", o.Cards)
	}
	if o.Genre == "" {
		return nil, fmt.Errorf("a deck declares its genre, otherwise no background fits it")
	}
	if o.Language == "" {
		o.Language = "de"
	}
	if o.Name == "" {
		o.Name = fmt.Sprintf("%s deck skeleton", o.Genre)
	}

	stageName := func(i int) string {
		if i == o.Stages-1 {
			return "Finale"
		}
		return fmt.Sprintf("Stufe %d", i+1)
	}
	cardID := func(stage, n int) string {
		return fmt.Sprintf("s%dc%d", stage+1, n+1)
	}

	type link struct {
		To string `json:"to"`
	}
	type variant struct {
		Text string `json:"text"`
	}
	type card struct {
		ID         string    `json:"id"`
		Group      string    `json:"group"`
		Tags       []string  `json:"tags"`
		Situation  string    `json:"situation"`
		Characters []string  `json:"characters"`
		Variants   []variant `json:"variants"`
		LeadUps    []link    `json:"leadUps,omitempty"`
		CarryOns   []link    `json:"carryOns,omitempty"`
	}
	type ending struct {
		Number int      `json:"number"`
		Text   string   `json:"text"`
		Cards  []string `json:"cards"`
	}
	type pack struct {
		Format   string `json:"format"`
		Name     string `json:"name"`
		Language string `json:"language"`
		Genre    string `json:"genre"`
		Symbols  []struct {
			Symbol      string `json:"symbol"`
			Description string `json:"description"`
		} `json:"symbols"`
		Cards   []card   `json:"cards"`
		Endings []ending `json:"endings"`
	}

	p := pack{
		Format:   "plotgen-cards/1",
		Name:     o.Name,
		Language: o.Language,
		Genre:    o.Genre,
	}
	p.Symbols = append(p.Symbols,
		struct {
			Symbol      string `json:"symbol"`
			Description string `json:"description"`
		}{"A", "the figure the plot follows"},
		struct {
			Symbol      string `json:"symbol"`
			Description string `json:"description"`
		}{"B", "the figure who stands in the way"},
	)

	for s := 0; s < o.Stages; s++ {
		for n := 0; n < o.Cards; n++ {
			c := card{
				ID:         cardID(s, n),
				Group:      stageName(s),
				Tags:       []string{o.Genre, fmt.Sprintf("stufe%d", s+1)},
				Situation:  fmt.Sprintf("Platzhalter: was auf dieser Karte geschieht (Stufe %d, Karte %d).", s+1, n+1),
				Characters: []string{"A", "B"},
				Variants: []variant{
					{Text: fmt.Sprintf("Platzhalter: die erste Formulierung der Karte %s.", cardID(s, n))},
					{Text: fmt.Sprintf("Platzhalter: eine zweite Formulierung derselben Karte %s.", cardID(s, n))},
				},
			}
			if s < o.Stages-1 {
				// Two lead-ups, one of them a skip: a plot needs a choice to have a jump.
				c.LeadUps = []link{{To: cardID(s+1, n)}}
				if n+1 < o.Cards {
					c.LeadUps = append(c.LeadUps, link{To: cardID(s+1, n+1)})
					c.CarryOns = []link{{To: cardID(s, n+1)}}
				} else {
					c.CarryOns = []link{{To: cardID(s+1, 0)}}
				}
			}
			p.Cards = append(p.Cards, c)
		}
	}

	finale := make([]string, 0, o.Cards)
	for n := 0; n < o.Cards; n++ {
		finale = append(finale, cardID(o.Stages-1, n))
	}
	for i := 0; i < 12; i++ {
		p.Endings = append(p.Endings, ending{
			Number: i + 1,
			Text:   fmt.Sprintf("Platzhalter: das Ende Nummer %d.", i+1),
			Cards:  []string{finale[i%len(finale)]},
		})
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
