# 04 - the cast

## Input

The cards from `02-cards.md` (which symbols appear) and the character symbols of the
deck (`symbols`: A, B, C, D and what each stands for).

## What to answer

For every symbol an archetype list; four trait columns with six values each; the three
magnitudes; four bipolar scales; sixteen synthesis rules; eight positions; eight bonds.

## Output

Exactly this shape - it is the shape `packs/heist.json` carries, and the loader
refuses anything else:

    {"symbols": [{"symbol": "A", "description": "die planende Person"}],

     "cast": {
       "archetypes": [
         {"symbol": "A", "values": ["der Kopf, der rechnet, bevor jemand fragt",
                                     "die Person, die den Plan behaelt"]}],
       "traits": [
         {"label": "Haltung", "values": ["haelt Absprachen fuer heilig", "... sechs Werte"]},
         {"label": "Schwaeche", "values": ["...", "..."]},
         {"label": "Zug", "values": ["...", "..."]},
         {"label": "Vorgeschichte", "values": ["...", "..."]}],
       "magnitudes": ["leicht", "maessig", "sehr"],
       "scales": [
         {"label": "Naehe", "low": "verschlossen", "high": "offen"},
         {"label": "Mut", "low": "vorsichtig", "high": "waghalsig"},
         {"label": "Ordnung", "low": "chaotisch", "high": "ordentlich"},
         {"label": "Haerte", "low": "weich", "high": "hart"}],
       "synthesis": [
         {"when": {"Schwaeche": "will immer das letzte Wort", "Naehe": "sehr offen"},
          "say": "redet viel, und jedes Wort ist eine Verteidigung"}],
       "positions": ["braucht das Geld fuer etwas, das niemand wissen darf"],
       "bonds": ["kennt {other} von einem Job, der schiefging"]}}

- `archetypes` is a list of objects, one per symbol, not a map. This is where a prompt
  written from memory goes wrong: the loader refuses a map at parse time.
- `traits` is a list of four labelled columns, six values each, and every value a
  predicate ("behaelt das Heft"), never a full sentence.
- `magnitudes` is the bridge between a scale and a synthesis rule: the three words a
  scale is read in. It is one list for the whole cast.
- `when` in a synthesis rule names a trait column and its value in full, or a scale
  read as "<magnitude> <low or high>" ("sehr offen", "leicht vorsichtig"). Aim for at
  least sixteen rules, so nearly every figure carries one (the shipped decks reach 93
  to 96 per cent).
- `bonds` are relative to another figure and say `{other}` where that figure is
  printed.

## Three rules

1. Traits describe behaviour, not biography. "rechnet zu frueh" is usable; "hat Jura
   studiert" is a dossier, not a trait.
2. No gendered word in a gender-free deck. In a gendered deck, one archetype list per
   symbol, no mixing.
3. Positions and bonds are relative to the first person of the plot, so they read as
   relations in the printed cast, not as labels.

## Refusal

If the genre has no figures worth dressing - a deck about a place or an object - leave
`cast` out entirely. A deck without a cast is legal; `-cast` says so and prints
nothing. A half-filled cast is the one thing `validate` refuses.
