# A deck from a sub-genre

The seven lenses of `subgenre-match.md` were written to judge a finished text. A
deck needs other nouns: stages, cards, costs, threads, heat, endings, figures. This
page maps one onto the other, cell by cell, and names what neither side has.

Read it as a contract for the prompt chain in `plotergeist-60g.3`: every cell that
says "not answered" or "partly" is work a prompt has to do, and the prompt is named.

## The four layers

| layer | what it is | pack fields |
| --- | --- | --- |
| L1 shape | the stages and the cards inside them | `group`, `subgroup`, `id`, `leadUps`, `carryOns` |
| L2 endings | the ways a plot may finish | `endings[].number`, `.text`, `.requires` |
| L3 state | what a card takes and carries | `cost`, `heat`, `sets`, `pays`, `bridges`, `situation` |
| L4 cast | who acts, and how two figures differ | `cast.archetypes`, `traits`, `synthesis`, `positions`, `bonds` |

## The table

`answered` means the lens supplies the content directly. `partly` means it supplies
a direction and the deck still has to be written. `not answered` means the lens is
silent; the prompt in the last column has to invent it.

| lens | L1 shape | L2 endings | L3 state | L4 cast |
| --- | --- | --- | --- | --- |
| 1 text profile (value change, object of desire, tropes, mood, pace) | partly: obligatory scenes name the stages, not the cards | partly: the value charge at the end points at one or two endings of the twelve | partly: mood and pace give the heat range (1-2 quiet, 4-5 loud) | partly: POV and the object of desire suggest the archetype, no trait columns |
| 2 story grid (obligatory scenes, break points, content genre) | answered: the obligatory scenes are the stage groups, in order | partly: content genre narrows which endings are plausible | partly: break points read as `cost` on the cards that carry them | not answered: the grid has no character sheet - P4 |
| 3 reader expectation (beat positions in percent, compression) | answered: beat positions give the number of stages and their order | partly: a climax at 90-100 % is a slot, not one of the named endings | not answered: beats say nothing about threads - P3 | not answered: - P4 |
| 4 character arc (want, need, wound, turn, mirror) | partly: the wound is good for one or two cards, not for a graph | partly: how the arc resolves names the ending it asks for | partly: wound and secret become threads, their names are deck business | answered: want/need/wound/turn give archetype, trait columns and synthesis rules |
| 5 scenes and tension (goal, obstacle, outcome, mode, tension) | answered: one scene becomes one card, with its cost and its heat | partly: outcome per scene, never the ending catalogue | partly: obstacle and outcome give `cost` and `heat`, thread names stay open | not answered: - P4 |
| 6 comp titles (shelf, category path, market size) | not answered: a shelf says nothing about a card's text - P2 | partly: the shelf says which endings readers expect | not answered: - P3 | partly: the shelf names which archetypes appear, not their traits |
| 7 symbolism (symbols shown or told, rules, cultural detail) | partly: a symbol becomes a placeholder (`{{DING}}`) or a line of wording | not answered: - P2 | not answered: a symbol can carry a thread, but the lens does not name it - P3 | partly: symbolic attributes could be trait values, not columns |

## What no lens covers

These are invented per deck, by the prompt named, and never taken from a lens. They
are the reason a deck cannot be generated from a genre name alone.

1. Thread vocabulary, five or six names that fit this genre's vocabulary and can be
   opened and closed by cards (`sets`, `pays`). P3.
2. Heat grading 1 to 5: which moments are quiet, which are loud, and that the plot
   rises rather than wanders. P3.
3. The cost sentence of every card, in the deck's own words, as a predicate - one
   grammatical role per value, no declension games. P3.
4. The bridge line of every thread: the sentence printed above the card while the
   thread is still open. P3.
5. Twelve endings with their `requires`, and each one reachable from the cards that
   can pay its threads. P2.
6. The link graph: every card reachable from the first stage, every non-finale card
   with a way forward, no dead end before the ending. P2.
7. Placeholders and their grammatical role (`{{ORT}}`, `{{ANLASS}}`, `{{DING}}`,
   `{{ZIEL}}` and whatever this genre adds), plus one background pair that fills
   them. P2 and P4.
8. Cast trait columns per genre, four of them with six values each, plus the
   synthesis rules that combine a scale value with a trait into a sentence. P4.
9. Positions and bonds: how many figures the deck can dress and which relations
   exist between them. P4.

## The contract a sub-genre must supply

A deck exists when a sub-genre description can be turned into these, in this order.
Each line is a prompt output, and each has a check that fails loudly.

| # | the contract asks for | prompt | check |
| --- | --- | --- | --- |
| 1 | value change start to end, object of desire, mood, pace, tropes | P1 | the profile names all five |
| 2 | stage list in order, with the number of cards per stage | P2 | every stage has at least four cards |
| 3 | the cards: id, stage, one situation line, at least one permutation text | P2 | `plotergeist validate` reports no fault |
| 4 | the link graph between cards | P2 | reachability and no dead end before a finale |
| 5 | twelve endings with `requires` | P2 | every ending reachable in 300 seeded runs |
| 6 | thread vocabulary, and for every card `sets`/`pays` | P3 | 5 or 6 threads, every thread opened and paid |
| 7 | `cost` and `heat` on every card, bridges for every thread | P3 | a plot earns its ending in at least 90 % of runs |
| 8 | placeholders with one grammatical role each | P2 | a filled chart holds no `{{...}}` |
| 9 | four trait columns, archetypes, synthesis rules, positions, bonds | P4 | synthesis coverage above 85 % |

## What this page does not decide

Whether the prompt chain runs in one call or four, and whether a human edits the
result. That is `plotergeist-60g.3` and `plotergeist-60g.5`: the pilot measures the hours
before anything is claimed about speed.
