# The deck prompts

Four documents, one per layer. The tool never reads them: they are instructions for
whoever (or whatever) writes a deck, and every answer they ask for is a shape
`plotergeist validate` can judge.

Order matters. Each prompt reads the previous answer:

    profile (a sub-genre description, written by a person)
      -> 01-ladder.md    stages: names, purpose, how many cards
      -> 02-cards.md     the cards inside the skeleton's wiring
      -> 03-endings.md   twelve endings and the threads they require
      -> 04-cast.md      archetypes, trait columns, synthesis rules, positions, bonds

Start from `plotergeist new -genre X -stages N -cards M -out packs/x.json`: the
skeleton already holds the ids and the link graph, so layer 2 replaces text and the
state layer instead of inventing wiring. That is the difference between a deck that
validates and a pile of prose.

Schemas: `schemas/ladder.json`, `schemas/cards.json`, `schemas/endings.json`,
`schemas/cast.json` in this folder. They are the machine-readable form of what each
prompt asks for, kept next to the prose so the two cannot drift.

Grounding: `docs/design/deck-from-subgenre.md` says which cell of the seven lenses
each layer answers and which it does not. A prompt that asks a lens for something it
does not have is a prompt that invents.

Three rules that hold in all four prompts:

1. A value is a predicate, never a sentence with its own subject: "kostet den
   Nachbarn ein Gesicht", not "Der Nachbar sieht etwas".
2. A deck declares its language; a deck meant to be gender-free carries no gendered
   word, and `TestRomanceCastCarriesNoGender` is the model for that test.
3. Fewer, honest cards beat invented ones. If a stage cannot say what a card costs,
   the card does not exist.
