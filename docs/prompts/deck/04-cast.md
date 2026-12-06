# 04 - the cast

## Input

The cards from `02-cards.md` (which symbols appear) and the character symbols of the
deck (`symbols`: A, B, C, D and what each stands for).

## What to answer

For every symbol an archetype, four trait columns with six values each, four bipolar
scales, sixteen synthesis rules, eight positions and eight bonds.

## Output

    {"symbols": [{"symbol": "A", "description": "die planende Figur"}],
     "cast": {
       "archetypes": {"A": ["die Planerin", "der Zauderer"]},
       "traits": {
         "Haltung": ["behält das Heft", "lässt sich treiben"],
         "Schwäche": ["kann nicht absagen", "rechnet zu früh"],
         "Zug": ["nimmt Abkürzungen", "geht geradeaus"],
         "Vorgeschichte": ["kam aus dem Handwerk", "kam aus dem Gefängnis"]},
       "scales": [{"name": "Offenheit", "low": "verschlossen", "high": "offen",
                   "steps": ["leicht", "mäßig", "sehr"]}],
       "synthesis": [{"when": {"scale": "Offenheit", "at": "sehr", "trait": "Zug"},
                      "say": "sagt zu viel, sobald es eng wird"}],
       "positions": ["die erste Person", "die Person, die dazwischengeht"],
       "bonds": ["kennt die erste Person von früher", "schuldet ihr noch einen Gefallen"]}
     }

- Four trait columns, six values each, and every value a predicate
  ("behält das Heft"), never a full sentence.
- Four scales with three steps. A value that is both a prefix and an ending of the
  same name style is refused elsewhere; here it is about not building
  "verschlossenschaften".
- Synthesis rules combine one scale value with one trait column into one clause. Aim
  for at least 16, so nearly every figure carries one (the shipped decks reach 93 to
  96 per cent).

## Three rules

1. Traits describe behaviour, not biography. "rechnet zu früh" is usable; "hat Jura
   studiert" is a dossier, not a trait.
2. No gendered word in a gender-free deck. In a gendered deck, one archetype list per
   symbol, no mixing.
3. Positions and bonds are relative to the first person of the plot, so they read as
   relations in the printed cast, not as labels.

## Refusal

If the genre has no figures worth dressing - a deck about a place or an object - leave
`cast` out entirely. A deck without a cast is legal; `-cast` says so and prints
nothing. A half-filled cast is the one thing `validate` refuses.
