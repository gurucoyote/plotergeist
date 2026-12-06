# plotergeist

Draws plots from a conflict corpus: from Plotto, the plot catalogue W. W. Cook
published in 1928, or from a deck written for a genre.

Plotto does not invent stories. It lists 1462 conflicts, each with one or more
wordings and with links to the conflicts that can follow. A plot is a chain
through that catalogue: the tool draws a start, follows the links and stops when
the chain ends or the step limit is reached. Nothing is written by a model, the
text is always the corpus.

## Usage

    go build -o plotergeist .

    ./plotergeist stats
    ./plotergeist groups
    ./plotergeist show 214
    ./plotergeist plot -group "Love and Courtship" -steps 4 -seed 42 -clean -neutral

### A plot as a file

    ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -seed 8 -steps 7 -out plot.json

`-out` writes the plot in `plotgen-plot/1` and then prints from that file, so a
field that the file does not carry is missing in the output of the same run. The
file holds the header (deck name, a sha256 fingerprint of the deck, genre,
language, group, seed, step limit) and the chain with every step.

    ./plotergeist plot -data packs/adventure.json -from plot.json -add 3 -out plot.json

`-from` continues a saved plot with its ledger instead of starting over; a plot
that already earned its ending is refused, and the continuation equals the
uninterrupted run (measured, 100 seeds per deck).

    ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -seed 8 -pin 3:komp5

`-pin STEP:CARDID` fixes a card to a step, repeatable. The pin narrows the choice;
it does not suspend the guards, so a pin that the walk would never take is refused
with a sentence: the card is not in the deck, it is already in the plot, it belongs
to the finale too early, it is not reachable from the step before, or, when
continuing, the step is already in the file. A plot read
against another deck is refused by name - see docs/design/plot-file.md for the
field table.

Any corpus works the same way: `-data file.json`. Two formats are recognised, the
Plotto export and our own pack format - see docs/pack-format.md. `plotergeist
validate -data file.json` checks a corpus before you build on it.

    ./plotergeist validate
    ./plotergeist plot -data testdata/heist-pack.json -group Setup -steps 4 -seed 1

Every corpus states its language: `"language": "de"` or `"en"` in a pack, and the
Plotto export reads as English. The tool is otherwise language-neutral, but its two
English-only instruments refuse to run on another language: `-neutral` (the pronoun
and verb lists are English) and `-clean` (it strips Plotto's annotations and would
take a bracketed year with them).

`plot` flags:

- `-group NAME` starting group: "Love and Courtship", "Married Life" or "Enterprise".
- `-steps N` conflicts per plot, default 4.
- `-seed N` fixes the draw; the same seed and group give the same plot.
- `-clean` drops Plotto's annotations such as `(130 ch A to A-2)`.
- `-neutral` rewrites the 1928 wording into they/them.

Example output:

    plot in "Love and Courtship", 3 step(s), seed 42

    [1] conflict 168 (start) - Love and Courtship
        subgroup: Love's Misadventures
        situation: Becoming involved in a hopeless love affair, and seeking to make
                   the best of a disheartening situation
        A, and their friend, A-2, traveling together, meet with a tragic accident
        in which A-2 is killed. Before they die, A-2 requests A to carry the news
        of their death to their sweetheart, B. A proceeds with their mission
        characters: A, A-2, A-3, B

## Neutral wording

The corpus is gendered: 4278 occurrences of he, she, his, her, wife, husband,
son, daughter and the like. `-neutral` rewrites them to they/them, fixes the verb
that follows (`they give`, not `they gives`) and swaps roles for neutral words
(spouse, child, parent, sibling). `stats` reports the number left over, which is
zero.

The cost: with "they" the text no longer says which character is meant. In a
conflict with A and B both are "they". The raw wording stays available without
the flag.

## The heist pack

`packs/heist.json` is a corpus of our own: 54 cards in seven stages (Der Auftrag,
Die Crew, Der Plan, Komplikation, Verrat, Die Zange, Finale), 108 wordings and
twelve endings. Its text is written for this project, not taken from any book, so
the pack is BSD 3-Clause like the code.

The places are not in the deck either: nineteen of the cards carry `{{ORT}}`,
`{{ANLASS}}`, `{{ZIEL}}` and `{{DING}}`, and a background decides whether the job
happens in a modern city or in a small town.

    ./plotergeist validate -data packs/heist.json
    ./plotergeist plot -data packs/heist.json -background packs/backgrounds/heist-kleinstadt.json \
        -group "Der Auftrag" -seed 7

A plot starts at the offer and runs until the deck's links end, usually seven to
ten cards: crew, plan, complication, betrayal, the squeeze, the finale. Every card
says what it costs ("preis: ..."), and the cards that close a thread open a line
above the next one ("inzwischen: Seit jemand die Crew gesehen hat, arbeitet sie
ohne Telefon."). The ending is earned: it needs its thread closed, and when no
ending qualifies the tool says so instead of drawing one.

Six threads carry the plot (gesehen, schuld, geld, verrat, beweis, blut). The
tests pin that every card is reachable from the first stage, that 300 seeds reach a
finale, that jumps between stages are actually taken, that fewer than five percent
of plots earn no ending, and that at least eight of the twelve endings show up.

### Names

Names are built from parts, and the file that holds the parts carries a header
saying what the names should sound like:

    $ ./plotergeist name -names packs/names/nordisch.json -n 6 -seed 5
    1. Asborg Steinvik
    2. Birstein Lundsen
    3. Asveig Lundvik
    ...
    style: Lange Vornamen mit hartem Klang ...

Five styles ship: `nordisch` (components, 1920 names), `kurz` (finished short
names), `vornamen` (first names only), `kleinstadt` (village given names, family
names built from a craft word plus -er) and `grossstadt` (both lists finished,
because city names come from many languages). `-list` prints a style's header and its
combinations. The format, including why a part may not be both prefix and ending,
is in docs/name-format.md.

With `-cast -names PATH` the figures of a plot get their names, and the names go
into the cards, so nobody has to replace A and B by hand:

    $ ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -steps 3 -seed 8 \
        -cast -names packs/names/nordisch.json
    setting: packs/backgrounds/heist-kleinstadt.json, scene 3
      ORT: im Vereinsheim hinter der Turnhalle
      DING: einen Schlüssel zum Bootshaus

    [1] be6 start - Begegnung: Die Berührung
        Rosi legt die Hand auf Christas Arm, um etwas zu zeigen, und lässt die Hand dort.

    cast (5 figures):
      Ulfrik Lundvik (die planende Person): die Person, die zuerst fragt
        Ist mäßig verschlossen.
        Hält Absprachen für heilig.
        ...

### Figures

Every deck carries a cast: an archetype per letter, trait columns (bearing,
weakness, tell, history), bipolar scales drawn with a strength, and the lines that
bind a figure to the plot. One value per list per figure, drawn without repetition
inside a list, so five figures are five people:

    $ ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -steps 4 -seed 8 -cast
    cast (5 figures):
      Rosi (die planende Person): die Person, die zuerst fragt und zuletzt entscheidet
        Ist mäßig verschlossen.
        Ist leicht waghalsig.
        Ist sehr chaotisch.
        Ist mäßig hart.
        Hält Absprachen für heilig.
        Verliert die Nerven, wenn es still wird.
        Zählt beim Warten die Fliesen.
        Hat einmal jemanden gedeckt und es nie bereut.
        Hat einmal eine Absprache gehalten, als es alles kostete.
        Braucht das Geld für etwas, das niemand wissen darf.
        Kennt Manfred von einem Job, der schiefging.

The layer comes from DiversePerspectives: independent lists, one value each, and
the combination is a stranger than any single list. That system gets depth from a
long essay a model writes about the values; plotergeist has no model, so the pack
carries the bridges itself ("synthesis"). They explain how a figure lives with a
contradiction, and they only appear when the values actually meet. The rules are in
docs/pack-format.md.

### Which setting fits which deck

Four decks, eight settings, and every setting belongs to one genre. `plotergeist
validate -background X` says why a pair does not fit:

    $ ./plotergeist validate -data packs/heist.json -background packs/backgrounds/adventure-wildnis.json
    this setting is written for "adventure", the deck is "heist" (pass -cross to use it anyway)

The reason this check exists: heist and adventure use the very same four
placeholders, so the token test alone cannot tell the two worlds apart. A test
walks the whole matrix and pins that a setting fits exactly the decks of its own
genre.

## The adventure pack

`packs/adventure.json` follows the skeleton of the 1931 Action-Adventure volume:
nine stages, and a middle stage that carries five parallel decks. Our wording is
our own - the volume is OCR of a 1931 printing and supplies the shape, not a
sentence.

    67 cards: Der Aufbruch (7), Das Abenteuer (7), Hindernisse (8), Die bunte Tat (8),
    Weitere Verwicklung (7), Der Widerstand (7), Gefahr (8), Der wagende Versuch (7),
    Der Höhepunkt (8). 134 wordings, twelve endings.

45 of the cards carry `{{ORT}}`, `{{ANLASS}}`, `{{DING}}` and `{{ZIEL}}`, and two
settings ship with it:

    ./plotergeist plot -data packs/adventure.json -background packs/backgrounds/adventure-wildnis.json \
        -group "Der Aufbruch" -steps 9 -seed 21

The nine stages are the volume's ladder, read from its own captions: the
protagonist, the adventure, obstacles, the colorful action, a further
complication, the effort to block the protagonist, jeopardy, the daring effort,
the thrilling climax.

## The mystery pack

`packs/mystery.json` is a German mystery deck: 53 cards in seven stages (Der Fund,
Die Tat, Die Zeugen, Spuren, Verdacht, Der Haken, Auflösung), 106 wordings and
twelve endings. It is written for this project, so it is BSD 3-Clause like the
code.

Twenty-eight of its cards carry `{{ORT}}`, `{{ANLASS}}`, `{{DING}}` and `{{FUND}}`,
and two settings ship with it (`mystery-grossstadt`, `mystery-kleinstadt`):

    ./plotergeist plot -data packs/mystery.json -background packs/backgrounds/mystery-kleinstadt.json \
        -group "Der Fund" -steps 9 -seed 5

Nine steps is the full length: discovery, the first theory, witnesses, traces,
suspicion, the detail that does not fit, and a resolution. The tests pin reachability,
that every seed arrives at a resolution card, and that the settings never change the
beats.

### Clues and suspects

The mystery deck carries a clue layer: 21 clues and three suspects, laid open on
the table. Nothing in the file says who did it - the table tells the theory at the
end and rolls for it, loose Brindlewood Bay.

    ./plotergeist plot -data packs/mystery.json -background packs/backgrounds/mystery-kleinstadt.json \
        -group "Der Fund" -steps 7 -seed 12 -clues 6

    clues (6 of 21, laid open):
      [hard 2] clue19 -> E: E hat beim Neujahrsempfang der Gemeinde einen Anruf gemacht, ...
      [soft 1] clue12 -> D: D hat gelogen, aber über etwas, das nichts mit dem Fall zu tun hat.
      ...

    the theory: 3 hard x2 + 3 soft x1 = 9. Roll 2d10 and stay at or below 9

Hard clues count two, soft ones one, and every clue draw touches each suspect at
least once. The roll happens at the table by design; the tool only does the
arithmetic. The rules for writing clues are in docs/pack-format.md.

## The romance pack and the background layer

`packs/romance.json` is a modern romance deck of 52 cards and twelve endings. It
names its figures only as A, B, C and D and uses no gendered word at all, so no
card can prescribe who does what; a test enforces that over every card and ending.

Its setting is not in the deck. The cards leave placeholders open (`{{ORT}}`,
`{{ANLASS}}`, `{{DING}}`, `{{PFLICHT}}`) and a background file fills them:

    ./plotergeist plot -data packs/romance.json \
        -background packs/backgrounds/romance-kleinstadt.json \
        -group Begegnung -steps 8 -seed 11

Two romance backgrounds ship with it (`romance-grossstadt`, `romance-kleinstadt`),
and two for the heist deck (`heist-grossstadt`, `heist-kleinstadt`). The same seed
gives the same beats in every setting of a deck: what changes is where it happens
and what gets in the way. The rules for writing a background, including why it never
declines a word and why all its token lists are equally long, are in
docs/pack-format.md.

## Handing a plot to bookcraft

A deck is a staged graph already, so it can be written in the flowchart format of
bookcraft (`spec/werkzeugkasten.txt` 5.16, `schemas/flowchart.json`). This is the
one bridge between the two projects: bookcraft reads the graph and the path,
plotergeist stays the tool that draws them.

    ./plotergeist chart -data packs/heist.json -out /tmp/heist-chart.json
    ./plotergeist chart -data packs/heist.json -background packs/backgrounds/heist-kleinstadt.json \
        -seed 8 -out /tmp/heist-chart-filled.json
    ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -seed 8 -path-only

The first writes 54 nodes and 126 edges; the cards are the nodes, the pack's links
are the edges (unconditional, with the target's cost as the consequence), the first
stage and every card nothing points at are the entries, every card without a way
forward or filed under an ending is an exit. Node kinds are derived: a card that
pays a thread is a reveal, one with two carry-ons a hub, one that leaves its stage
several ways a decision, the rest a scene.

The second form fills the pack's `{{TOKENS}}` from one scene, because a prompt with
an open placeholder is refused by bookcraft (`plan session --dry-run` fails with
"die Ausgabe enthaelt noch offene {{...}}-Klammern"). Without a background the chart
keeps the tokens and is a structure only.

The third prints the chain as `job5;crew5;plan5;...`, which is the line
bookcraft's `plan session --path` takes. Both come from the same chain, so the
printed plot and the path cannot disagree.

The four decks export clean: `bookcraft check flowchart` reports 0 findings on all
of them (measured 2026-12-06). The Plotto export does not, and that is its own
text: one link points at conflict 3633, which the corpus does not have, and three
conflicts (843, 1020, 1125) are only linked among themselves. `chart` drops the
broken link, keeps the three cards and says both on stderr.

## Starting a new deck

    ./plotergeist new -genre adventure -stages 9 -cards 7 -out packs/mydeck.json
    ./plotergeist validate -data packs/mydeck.json
    ./plotergeist report -data packs/mydeck.json

`new` writes a deck that is already valid: ids `s1c1` to `sNcM`, two lead-ups per
card into the next stage, a carry-on inside the stage, the finale without links, and
twelve endings filed under the finale cards. The wiring is the one thing a person
should not draw by hand, so the tool draws it and the text gets filled in.

Filling in the text is a job for `docs/prompts/deck/`: four prompts - ladder, cards,
endings, cast - each with its exact answer shape and a matching JSON schema. The
order matters, each prompt reads the answer of the one before, and the answer goes
straight into `validate`, which is how the prompts get judged. `docs/design/
deck-from-subgenre.md` says which question each layer answers and which it does not.

Three structural rules hold for every deck, and each one is a test:

- every card reachable from the first stage, and every non-finale card with a way on,
  or a chain dies before its ending (`TestPacksAreOneGraph`);
- a payment closes a thread even when the plot never opened it, and a card that files
  an ending pays the threads that ending requires, or the finale earns nothing
  (`TestEveryEndingCardPaysWhatItRequires`);
- a thread needs an opener before a card can pay it; a thread that no ending requires
  is colour, and `report` says so instead of calling it a fault.

A deck without cast and threads is legal and plots (`TestADeckWithoutCastAndThreads
StillPlots`), and a file whose name starts with `_` is a template, not a deck: the
tests that walk every deck skip it.

`report` says what a deck is, not whether it is legal: the ladder with card counts
and dead ends, each thread with who opens and pays it and which endings require it,
each ending with how many cards can earn it, the heat range, missing costs, the
placeholders in use, and a verdict that lists only what would make plots dull. It
invents no thresholds - a deck with four stages reports four. A thread that no
ending requires is a note, not a fault.

The skeleton is valid from the first line: stage groups, ids, lead-ups (including
the skip that makes a jump possible), a carry-on inside each stage so no card is a
dead end, a finale without links, and twelve endings filed under the finale cards.
Every line of text is a placeholder, so the author replaces text and never wiring.
`packs/_template.json` is the same thing, committed and tested.

A deck without a cast and without threads is a legal deck: it plots, it just has no
figures to dress and no threads to carry. `validate` refuses a half-filled layer,
not a missing one.

## Data

`data/plotto.json` - 1462 conflicts, 1852 permutations, 62 b-clauses, 54 character
symbols. Taken from miguelur83/plotto-builder (`public/plotto.json`), which parses
garykac/plotto's `plotto.txt`. The underlying text is public domain (Cook, 1928).

## Licence

- The code of this repository: BSD 3-Clause, Copyright (c) 2026 Guru Coyote.
  See LICENSE.
- The text (Cook, 1928) is public domain: 1928 works entered the U.S. public
  domain on 1 January 2024, and the author died in 1933.
- `data/plotto.json` comes from miguelur83/plotto-builder and is MIT licensed.
  The full notice sits in THIRD_PARTY_NOTICES.md and has to stay with the data.
- garykac/plotto, the transcription upstream of the JSON, declares no licence. It
  is not redistributed here.

## Limits

- Character transforms are loaded but not applied. Plotto rewrites the characters
  when it follows a link (`ch A to A-2`); applying them would change a whole chain
  and is not implemented.
- The corpus is a product of 1928 and carries its prejudices, including dated and
  racist descriptions of people. `-neutral` changes the gendering, nothing else.
- One reference is broken in the source: conflict 214 points at 3633, the corpus
  ends at 1462.

## Keeping a plot

A plot becomes a file with `-out`, and from then on the file is the plot:

    ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -seed 42 -steps 3 \
        -cast -names packs/names/kurz.json -background packs/backgrounds/heist-grossstadt.json \
        -out plot.json
    ./plotergeist plot -data packs/heist.json -from plot.json -add 0 -cast   # print as stored
    ./plotergeist plot -data packs/heist.json -from plot.json -add 3 -cast   # continue

Safe to edit by hand: any figure value (trait, archetype, position, bond), the printed
names, the cost wording, the situation and wording of a card. Editing a figure cannot
move the plot - the cast draws from its own random source, and the file stores both
parts, so `-from` prints exactly what is in the file.

Not safe: card ids, thread names in `sets`/`pays`, and the `lead_ups`/`carry_ons`
links. Those are the plot's skeleton; a changed id makes the card unknown, and a
payment nobody opened is refused before anything is printed (`Chain.Check`).

Three rules the file keeps:

- The fingerprint is of the deck file. Edit the deck and old plots are refused rather
  than silently replayed against different cards.
- `-add N` continues with the same seed and the same ledger, so the continuation equals
  the uninterrupted run (measured over 100 seeds per deck). `-add 0` prints the plot as
  stored.
- A plot that earned its ending is refused for continuation; it is finished. A pin
  (`-pin STEP:CARD`) can put a card on a step, and an impossible pin is refused with
  its own sentence, never skipped.

`examples/heist-plot.json` is a working example: three steps, a figure edited by hand,
open enough to be continued. `TestTheExamplePlotStillLoads` loads it on every test run,
so it cannot rot.

## Two engines, one output

A plot is the same shape whatever corpus drew it: steps with a situation, a wording, the
characters, under a group heading, ending in a climax. The difference between the two
engines is which layers exist at all, and the tool says so instead of printing nothing:

| layer | the German decks | the Plotto export |
| --- | --- | --- |
| price per card | yes | no |
| threads (`sets`/`pays`, bridges) | yes | no |
| heat 1 to 5 | yes | no |
| figures | yes | not in the corpus, supplied by `-cast-file` |
| placeholders | yes, filled from a background | no |
| ending finishes the plot | yes | no: a c-clause ends the last conflict, the web goes on |
| length | 6 to 11 steps | 6 to 168, 74 on average |

Each format declares that table in `load.go` (`Capabilities`). The printer names a
missing layer once - "this corpus has no price, no threads, no heat: the text of each
step is the whole scene" - `report` prints a `layers:` line and judges only what the
format promises, and resuming is refused only where the ending is final.

Plotto is therefore another engine, not a legacy corpus. It is English, it is long, and
its scenes are moments rather than priced cards. What it lacks in state it has in
breadth: 1462 conflicts, 61 of 62 situations in use, and the `A-2` transformations that
no deck has.

Figures for a corpus that carries none:

    ./plotergeist plot -data data/plotto.json -steps 6 -cast -names packs/names/english.json

`data/plotto-cast.json` is our own English cast, attached in memory - the third-party
corpus file is never edited. A symbol with a suffix keeps its figure: `A-2` prints as
`Ida-2`, because Plotto's suffix means the same person transformed, not a new one.
