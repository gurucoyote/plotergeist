# The plot file (`plotgen-plot/1`)

A plot is a file. `plot -out FILE` writes it and then prints from that file, so a
field that does not survive the disk shows up in the output of the same command.

    ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -seed 8 -steps 7 -out plot.json

The file is JSON, indented two spaces, one trailing newline, 0644. Two runs over
the same deck and seed produce the same bytes, which is what makes a plot
something one can keep next to a manuscript.

## Header

| field | from | why it is there |
| --- | --- | --- |
| `version` | constant `plotgen-plot/1` | a reader refuses anything else instead of guessing |
| `deck` | base name of `-data` | names the file a plot came from, for the error message |
| `fingerprint` | sha256 of the deck file | an edited deck is a different deck; a plot is checked against this, never re-interpreted |
| `genre` | deck | heist, romance, mystery, adventure; a background for another genre is refused |
| `language` | deck | de or en; `-clean` and `-neutral` depend on it |
| `group` | `-group` | the group the plot started in |
| `seed` | `-seed` | the seed that drew it; the same seed and deck give the same plot |
| `max_steps` | `-steps` | the limit the plot was drawn under, 0 meaning "until the corpus ends" |

## Chain

| field | from |
| --- | --- |
| `chain.steps[]` | one entry per card, in plot order |
| `chain.terminal` | true when the last card has no follow-up in the corpus |
| `chain.climax` | the ending: `clause`, `text`, `planned`, `earned` |
| `chain.open` | threads the plot opened and never paid |
| `chain.paid` | threads the plot opened and paid |

## Step

| field | from |
| --- | --- |
| `conflict_id` | the card's id in the deck, e.g. `job5` |
| `group` | the card's stage group |
| `subgroup` | the card's subgroup, empty when the deck has none |
| `b_clause` | Plotto's numbered b-clause, 0 for a pack |
| `b_clause_text` | the situation line printed above the wording |
| `permutation` | which permutation of the conflict was used |
| `text` | the wording, verbatim from the corpus |
| `via` | `start`, `lead-up` or `carry-on`: how this step was reached |
| `characters` | the character symbols the step carries |
| `transform` | Plotto's character operation, loaded but not applied |
| `bridge` | the pack's line for a thread still open here |
| `cost` | what the step takes from someone, in the pack's words |
| `sets` | threads this step opens |
| `pays` | threads this step closes |
| `heat` | how loud the step is, 1 to 5; 0 when the deck does not grade |

## Continuing a plot

    ./plotergeist plot -data packs/adventure.json -from plot.json -add 3 -out plot.json

`-from FILE` continues the plot in that file instead of drawing a new one: the
cards it took stay taken, the ledger (open threads, paid threads, loudest step) is
rebuilt from the file, bridged threads are not bridged twice, and every guard of
the walk applies unchanged. `-add N` says how many steps to add. The deck named
with `-data` must be the deck the plot was drawn from; the fingerprint check
refuses anything else.

A plot whose ending is already earned is refused: printing a scene after the story
ended is not a continuation.

### Does a resumed plot equal the uninterrupted one?

Measured 2026-12-06, 100 seeds per deck, 12 steps against 6 plus 6:

| deck | heads closed at 6 steps | continuable | equal to the uninterrupted run |
| --- | --- | --- | --- |
| heist | 36 | 64 | 64 |
| romance | 71 | 29 | 29 |
| mystery | 43 | 57 | 57 |
| adventure | 0 | 100 | 100 |

Measured again after the walk learned that a jump may not go back a stage (one
romance plot in a hundred used to): romance moved from 69/31 to 71/29, the other
three decks did not move.

So the answer to the ticket's question is not the cheap one: a continuation is
byte-identical to the uninterrupted plot, because the walk draws the same values
from the same source in the same order. The equality is kept as a second guard
(`TestResumeEqualsTheUninterruptedPlot`), next to determinism
(`TestResumeIsDeterministic`), so a change that shifts the random stream breaks a
test instead of silently reshuffling every resumed plot.

The table also records the limit of the feature: a plot often reaches an ending
before its step limit (36 to 69 of 100 heads, adventure none), and such a plot
cannot be continued. That is the guard working, not a fault - but it means the
resume path is for plots that stopped with threads still open.

## Guards

- A file with a `version` other than `plotgen-plot/1` is refused by name.
- A file with no steps is refused: a plot without a card is not a short plot.
- The fingerprint is compared against `-data` when a plot is read. Mismatch is an
  error that names both decks and both fingerprints. The plot is never applied to
  another deck, because its ids would silently mean different cards.

## What the file deliberately does not hold

- The cast, the names and the background values. Those belong to `ghr.5`: they are
  drawn from their own seed streams and a plot must survive printing without them.
- The deck's text for cards the plot did not visit.
- Any rule (weights, forbidden transitions). The format has no slot for rules yet
  and the deck carries them.
