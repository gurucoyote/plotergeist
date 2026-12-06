# 01 - the ladder

## Input

A sub-genre description: name, reader promise, three to five obligatory scenes in the
words of the reader, one sentence about the ending the shelf expects. Optional: two
comparison titles. Nothing else - no invented market numbers.

## What to answer

The stages, in order, with what each stage must accomplish and how many cards it
gets. This is the layer the seven lenses answer best: obligatory scenes become
stages, beat positions become their order and their weight.

## Output

Exactly this object, nothing around it:

    {
      "stages": [
        {"name": "Der Auftrag", "purpose": "was diese Stufe leisten muss, ein Satz",
         "cards": 6, "obligatory_scene": "welche Pflichtszene hier sitzt"}
      ],
      "finale": {"name": "Finale", "purpose": "..."},
      "language": "de",
      "genre": "heist",
      "card_floor": 4
    }

- `stages` lists the working stages only; the finale is separate and always last.
- `cards` is a target, not a promise: layer 2 may write fewer.
- `name` becomes `group` in the pack. It is what `-group` selects, so it must be
  unique and readable aloud.
- `purpose` answers one question: what does a plot lose if this stage is missing?
- `card_floor` is the smallest number of cards a stage may have (the shipped decks
  use 6 to 7).
- `genre` is one of `heist`, `romance`, `mystery`, `adventure` - the four the
  background guard knows. A sub-genre name ("courtroom drama") is not a genre: say
  which of the four carries it, or the loader refuses the deck.

## Three rules

1. One stage, one accomplishment. "Setup and first setback" is two stages.
2. The names come from the sub-genre's own vocabulary, not from this document. A
   romance deck calls a stage "Nähe", a heist deck "Die Crew".
3. No stage after the finale and no finale before the last working stage: the walk
   climbs, it never comes back.

## Refusal

If the description names fewer than four obligatory scenes, do not invent stages to
fill the ladder. Answer with `{"stages": [], "question": "..."}` and name what is
missing - four stages are the floor for a plot that has a middle.
