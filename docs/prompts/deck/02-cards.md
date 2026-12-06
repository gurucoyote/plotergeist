# 02 - the cards

## Input

The ladder from `01-ladder.md` plus the skeleton written by

    ./plotergeist new -genre X -stages N -cards M -out packs/x.json

The skeleton's `id`, `group`, `leadUps` and `carryOns` are wiring: keep them. What
you write is `situation`, `variants`, `tags`, `characters`, `heat`, `cost`, `sets`,
`pays`.

## What to answer

For every card: what happens, in one situation line and at least one wording, what it
costs, how loud it is, which thread it opens and which it closes.

## Output

A list of cards, in the skeleton's order, every card complete:

    {"cards": [
      {"id": "s1c1", "group": "Der Auftrag",
       "tags": ["heist", "anfrage"],
       "situation": "Ein Auftrag kommt über einen Mittelsmann, der nicht genannt sein will.",
       "characters": ["A", "C"],
       "variants": [
         {"text": "C lässt über einen Anwalt anfragen; A soll {{ZIEL}} holen, ohne zu erfahren, wofür."},
         {"text": "C schickt eine Nummer und einen Termin. A ruft zurück und kennt die Stimme."}],
       "heat": 1,
       "cost": "der Mittelsmann hat jetzt eine Nummer, die zu einem Namen führt",
       "sets": ["gesehen"], "pays": []}
    ]}

- `situation` is the line printed above the wording. It is the general case; the
  wording is one telling of it.
- `variants` holds two to three tellings. `letter` may be left out.
- `heat` is 1 to 5, quiet to loud, and the plot has to climb: no stage starts at 5.
- `cost` is one clause, third person, no subject.
- `sets` and `pays` use five or six thread names for the whole deck, never a new one
  per card.

## Three rules

1. A card costs something. A card that takes nothing is an event, not a scene.
2. Placeholders are grammatical roles, not decoration: `{{ORT}}` is a where-phrase
   with its preposition, `{{ANLASS}}` a when-phrase, `{{DING}}` an accusative object.
   Never put a preposition from the deck in front of a token.
3. No gendered word unless the deck is gendered on purpose; a gender-free deck must
   pass a test that walks every card.

## Refusal

If a card cannot name its cost, drop the card; a stage may end up with fewer cards
than the ladder asked for. Never invent a card to hit a number - `plotergeist validate`
judges shape, not truth, and a hollow card passes it.
