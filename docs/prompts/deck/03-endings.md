# 03 - the endings

## Input

The cards from `02-cards.md`. What matters here: the thread names the deck uses, and
which cards pay them.

## What to answer

Twelve endings, each with the thread it requires and the finale cards that can pay it.

## Output

    {"endings": [
      {"number": 1,
       "text": "Der Zugriff gelingt, und niemand aus der Crew muss dafür zahlen.",
       "cards": ["fin1", "fin3", "fin5"],
       "requires": ["gesehen"]}
    ]}

- `number` counts from 1; the corpus index needs numbers, not names.
- `text` is one sentence in the deck's language, the shape of the ending, not a
  summary of the plot.
- `cards` are finale cards only.
- `requires` names threads from the deck's own vocabulary, usually one, at most two.

## Three rules

1. Every card listed under an ending pays that ending's `requires`. This is the rule
   the walk depends on: without it a plot reaches the finale and earns nothing
   (`TestEveryEndingCardPaysWhatItRequires` holds it in all four decks).
2. Twelve endings cover twelve different shapes of the same genre: a clean win, a win
   that costs, a loss that teaches, a betrayal that lands. Twelve paraphrases of one
   ending are one ending.
3. No ending requires a thread that no finale card pays, and none requires a thread
   that no working card can open - a requirement nobody can meet is a plot without
   an ending.

## Refusal

If the deck has no threads yet, answer with three to six endings marked
`"requires": []` and say so: a deck without a state layer is legal, and invented
requirements are worse than none.
