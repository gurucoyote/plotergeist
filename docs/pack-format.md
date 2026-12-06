# The pack format

A corpus is a JSON file. Two formats are recognised today:

- `plotto-json` - the export of Cook's Plotto from miguelur83/plotto-builder.
- `plotgen-cards/1` - the general shape described here, meant for corpora we
  write ourselves.

The loader picks the format by content, so `-data file.json` works for both.

    plotergeist validate -data testdata/heist-pack.json
    plotergeist plot -data testdata/heist-pack.json -group Setup -steps 4 -seed 1

## Shape

    {
      "format": "plotgen-cards/1",
      "name": "Test Heist Pack",
      "symbols": [
        {"symbol": "A", "description": "the planner"},
        {"symbol": "B", "description": "the safecracker"}
      ],
      "cards": [
        {
          "id": "h1",
          "group": "Setup",
          "subgroup": "Briefing",
          "tags": ["heist"],
          "situation": "A job is offered and the terms are wrong",
          "characters": ["A", "C"],
          "variants": [
            {"letter": "a", "text": "C offers A a job that pays too well."},
            {"letter": "b", "text": "C offers a job and A asks what the catch is."}
          ],
          "leadUps": [{"to": "h2", "transform": "ch A to A-2"}],
          "carryOns": ["h3"]
        }
      ],
      "endings": [
        {"number": 1, "text": "The score holds and the crew walks", "cards": ["h6"]}
      ]
    }

- `cards` are the items. A plot is a chain through them.
- `group` is what `-group` selects; every card needs one, or it can never be drawn.
- `variants` are the wordings. `letter` may be left out; a link that names
  letters (`targetPermutations` in Plotto) then falls back to any variant.
- `leadUps` and `carryOns` are links. The short form is a bare id; the object form
  adds a `transform` such as `ch A to A-2` (rename) or `tr A & B` (swap).
- `endings` are the ways a chain can end, each with the cards that lead into it.
  A card without an entry ends in any ending, and the output says so.
- `situation` is the line printed above the wording - the general case, in
  Plotto the numbered b-clause.

## Language

Every pack names its language:

    "language": "de"

`de` or `en`, nothing else. The Plotto export counts as English without the field.
The field is not decoration: with a corpus that is not English, `plot` refuses
`-neutral` and `-clean` instead of running an English-only instrument over German
text. `-neutral` would do nothing (measured: identical output) and `-clean` would
delete anything bracketed that starts with a digit, a year for instance. `validate`
reports a missing or unknown language.

## Rules for a pack

- Every id appears once.
- Every link points at an existing card. `validate` reports the ones that do not.
- Every card has a `situation` and at least one variant with text.
- Endings count from 1 upwards; the corpus index needs numbers, not names.

`validate` checks exactly these and exits non-zero when one fails. The shipped
Plotto export reports one problem by design: conflict 214 links to 3633, which
does not exist. That is a typo of 1928, kept as it stands.

## Backgrounds: the setting as its own layer

A deck that should work in any setting writes placeholders instead of places:

    "situation": "A ist {{ANLASS}} {{ORT}}."

A background file fills them:

    {
      "format": "plotgen-background/1",
      "name": "Kleinstadt",
      "tokens": {
        "ORT": ["am Bahnhof mit dem einen Bahnsteig", "auf dem Marktplatz am Samstag"],
        "ANLASS": ["beim Dorffest", "beim Neujahrsempfang der Gemeinde"]
      }
    }

    ./plotergeist validate -data packs/romance.json -background packs/backgrounds/romance-kleinstadt.json
    ./plotergeist plot -data packs/romance.json -background packs/backgrounds/romance-kleinstadt.json \
        -group Begegnung -steps 8 -seed 11

How the layer behaves:

- A background is a row of scenes. Value i of every token belongs to scene i, so
  all token lists of a file have the same length; the loader refuses a file where
  they do not. One scene is drawn per plot, which is what keeps place, target and
  prop of a story together.
- Both the deck and the background may declare a `genre`. A deck and a setting of
  different genres are refused, with the genre named in the message: heist and
  adventure ask for the same four placeholders, so without this line the setting of
  one would quietly pass on the deck of the other. `-cross` accepts a foreign
  setting on purpose (a heist in the wilderness is a decision, not an accident).
  A file without a genre is not blocked, so older corpora keep working.
- The file name says which deck a background is written for: `heist-*`, `romance-*`.
  A background may offer tokens its deck does not ask for (a heist background has
  no `PFLICHT`), and `validate` only reports that as a note. What it does not
  accept is the other direction: a deck whose placeholders a background cannot
  fill, or a background on a deck that asks for nothing at all.
- One value per placeholder per plot: the place stays the same place from the first
  card to the ending, it does not jump between beats.
- The background draws from its own source, so the same seed gives the same beats in
  every setting. Only place, occasion, prop and obligation change.
- Each token has exactly one grammatical role and the background supplies the case.
  German declension is not done by the layer:
  - `ORT` is a "where" phrase including its preposition: "am Bahnhof", "auf dem Marktplatz".
  - `ANLASS` is a "wann/wobei" phrase: "beim Dorffest", "an einem ersten Arbeitstag".
  - `DING` is an accusative object: "einen Schlüssel ohne Anhänger".
  - `PFLICHT` is a nominative noun phrase: "ein Haus, das verkauft werden soll".
  - `ZIEL` is an accusative object: "den Tresor hinter der Stahltür".
  - `FUND` is an accusative object: "einen Handschuh, der zu keiner Person passt".
  A deck must not put its own preposition in front of a token, or the cases clash.
- The core vocabulary, shared by every deck: `ORT`, `ANLASS`, `DING`. Deck-own
  tokens come on top: `PFLICHT` for romance, `ZIEL` for heist, `FUND` for mystery.
- A value may carry a relative clause ("einen Handschuh, der zu keiner Person
  passt"). When such a value is followed by more words, the resolver closes the
  clause with the missing comma: "eine Kündigung, die in der Schublade liegt, ist
  nicht das" . That is one rule instead of a rule per card, and it is why values
  with clauses are allowed anywhere in a sentence now. It does not fix a clause that
  ends mid-main-clause in a way German would not close; the author still has to
  place the token where a comma belongs.
- A value at the start of a sentence is capitalised automatically.
- A placeholder no background defines stays visible as {{X}}, and `validate` reports
  it. Nothing is silently blanked.

## The cast layer

A deck can turn its letters into people. The idea comes from DiversePerspectives:
several independent lists, one value from each, and the combination is a figure
nobody wrote down. That system gets its depth from two things, breadth and an
essay that reconciles the values into a life story. plotergeist has no model, so the
essay is replaced by rules the pack carries.

    "cast": {
      "archetypes": [
        {"symbol": "A", "values": ["die Person, die zuerst fragt und zuletzt entscheidet"]}
      ],
      "traits": [
        {"label": "Schwäche", "values": ["will immer das letzte Wort"]}
      ],
      "magnitudes": ["leicht", "mäßig", "sehr"],
      "scales": [
        {"label": "Nähe", "low": "verschlossen", "high": "offen"}
      ],
      "synthesis": [
        {"when": {"Schwäche": "will immer das letzte Wort", "Nähe": "sehr offen"},
         "say": "redet viel, und jedes Wort ist eine Verteidigung"}
      ],
      "positions": ["braucht das Geld für etwas, das niemand wissen darf"],
      "bonds": ["kennt {other} von einem Job, der schiefging"]
    }

The parts:

- `archetypes` say what a figure does in this story, not what it is like. A
  temperament in the archetype would fight the scales.
- `traits` are the concrete anchors: a bearing, a weakness, a tell, a history.
- `scales` are bipolar pairs drawn with a magnitude, like DiversePerspectives'
  "I am moderately generous". Both poles are predicate adjectives. The printed
  value is magnitude plus pole, so one scale has six points for five figures.
- `synthesis` is the stand-in for the essay. `when` names labels and the exact
  printed values; `say` is the clause that then follows the figure's name. Rules
  are matched in file order, so a pack puts its contradictions first. A figure
  carries at most two clauses: one contradiction and one consequence is as much
  as a dossier can hold.
- `positions` say what the figure wants from this plot, `bonds` say which other
  figure it knows. `{other}` is filled with the other figure's short name.

Grammar rule, and it is a rule, not a style note: every value is a predicate.
A trait, a position, a bond and a synthesis clause are third-person verb phrases
without a subject ("redet leise, wenn es wichtig wird"); a scale value is a
predicate adjective without an article ("sehr offen"). The printer puts the
figure's name as the heading and prints fragments under it. That way no verb has
to agree with a gender that the deck may not even have, and no noun has to be
declined. A value that starts with a noun phrase or with "er" or "sie" breaks
this, in German and in English alike.

What we took from DiversePerspectives and what we left:

- Taken: independent lists, one value from each, scales with a magnitude, and the
  idea that a figure is a dossier rather than a role.
- Left: the essay. It is written by a model there; here the pack writes the few
  bridges that matter, and they are finite and reviewable.
- Changed: a column is drawn without repetition across the figures. With five
  figures and five weaknesses, two of them sharing one reads like a copying error.

Rules the loader and `validate` enforce:

- Every symbol of the deck needs an archetype list, and every archetype list needs
  a symbol the deck knows. A figure without an archetype is the letter this layer
  is meant to replace.
- Every trait list needs a label, at least two values and no empty ones.
- A label is shared between traits and scales, so a duplicate label is refused: a
  synthesis rule naming it would be ambiguous.
- A scale needs two different poles and exactly three magnitudes.
- A synthesis condition must name a label the cast defines and a value the draw can
  actually print. A rule that can never fire looks right in the file and would
  never be noticed.
- `positions` and `bonds` are optional, but when present they need at least two
  values and no empty ones.
- The cast is part of the pack file. `-cast` prints it:

      ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -steps 4 -seed 8 -cast

- A deck without a cast refuses `-cast` instead of printing nothing.

## The clue layer

A deck may carry a case on top of its cards: clues that are laid open on the table
and the people one may accuse. The idea is loose Brindlewood Bay: the clues belong
to nobody in advance and gain meaning only when the table tells its theory, so
nothing in the file says who did it.

    "suspects": [
      {"symbol": "C", "name": "die Person, die als erste am Fund war",
       "statements": ["C war zur Tatzeit {{ORT}}, und C sagt das selbst, bevor jemand fragt.",
                      "C kennt das Haus besser als jede andere Person hier."]}
    ],
    "clues": [
      {"id": "clue1", "text": "C beschreibt die Stelle {{ORT}} genauer als jemand, der nur einmal dort war.",
       "weight": "hard", "pointsTo": ["C"], "stage": "Der Fund"}
    ]

Rules the loader and `validate` enforce:

- `weight` is `hard` or `soft`. A hard trace cannot be explained away and counts
  two for a theory, a soft one supports several readings and counts one.
- `pointsTo` has to name declared suspects. A clue that points nowhere is a dead
  card; a clue that points at an undeclared symbol is a typo that would surface as
  a missing suspect at the table.
- Every suspect needs at least two statements and at least two clues pointing
  there. Otherwise the person can hardly be accused, let alone contradicted.
- No clue may name the guilty party ("war es", "ist schuldig"). A test walks the
  deck for those phrases.
- Clue texts and statements may use the deck's placeholders; a background has to
  fill them like the cards.

Drawing:

    ./plotergeist plot -data packs/mystery.json -background packs/backgrounds/mystery-kleinstadt.json \
        -group "Der Fund" -steps 9 -seed 5 -clues 6

- The clue draw has its own source, so the same seed gives the same case, and a
  different number of clues does not shift the plot.
- `-clues N` takes N distinct clues, and swaps until every suspect is touched at
  least once, as long as N allows it.
- The output ends with the arithmetic the table needs: hard clues times two plus
  soft clues, and that sum is the number to roll 2d10 against or below. Rolling at
  the table, not in the tool, is on purpose: the theory is told by the players.
- A deck without a clue layer refuses `-clues` instead of drawing nothing.

## The state layer

A card is a scene; a plot is what the scenes do to each other. The state layer is
what a card leaves behind and what a later card can pick up, and it is the part
that keeps a plot from reading like seven unrelated moments.

    "bridges": [
      {"when": "gesehen", "say": "Seit jemand die Crew gesehen hat, arbeitet sie ohne Telefon."}
    ],
    "cards": [
      {"id": "komp1", "cost": "der Nachbar kennt jetzt ein Gesicht", "heat": 3,
       "sets": ["gesehen"], "pays": [], ...}
    ],
    "endings": [
      {"number": 1, "requires": ["gesehen"], ...}
    ]

The parts:

- `cost` is what the step takes, one clause, third person, no subject. It is
  printed under the card text as "preis: ...". All four decks carry one on every
  card.
- `sets` opens a thread, `pays` closes one. A thread is a name the deck makes up
  ("gesehen", "schuld", "geld", "verrat", "beweis", "blut"), and a plot carries
  the open ones from card to card. A payment closes the thread and counts as paid
  even when the plot never opened it: a finale card that says "the proof is gone"
  resolves the question whether or not a card said the proof existed. That was not
  true before 2026-12-06 - such payments vanished - and it is why the decks read
  "requires": the finale cards pay what their own endings demand.
- A card that files an ending pays the threads that ending requires. The four decks
  keep that invariant, and `TestEveryEndingCardPaysWhatItRequires` holds it.
- `heat` says how loud the step is, 1 quiet to 5 loud. The walk avoids a candidate
  that drops the tension by more than one while another candidate exists, so a
  plot climbs instead of wandering.
- `bridges` are the lines for an open thread. The bridge of the newest open thread
  is printed above the next card as "inzwischen: ...". A thread speaks once per
  plot; a line repeated at every following step reads like a stutter.
- `requires` on an ending names the threads that have to be closed. An ending is
  given only when its threads are paid; when none is, the plot says "ending: none
  earned" and the open threads instead of drawing one at random.

What the walk does with it:

- A follow-up that closes an open thread is preferred, so a plot steers into
  answering its own questions instead of only visiting the next stage.
- A carry-on may win against a lead-up. That is what keeps the jumps in a pack
  alive: the heist deck has 78 carry-on links, and the old walk never took one.
  Each deck carries its own thread vocabulary (heist: gesehen, schuld, geld,
  verrat, beweis, blut; romance: naehe, zweifel, dritte, altes, schweigen;
  mystery: verdacht, widerspruch, spur, zeuge, geheimnis, druck; adventure:
  gefahr, verlust, schuld, gegner, geheimnis, zeit).
- A jump may skip at most two stages, may not land on a card that goes nowhere,
  and may not reach the last stage before the plot has body.
- `-steps 0` (the default) runs until the corpus ends, so a plot is never cut
  before its ending by accident. `-steps N` still cuts and says so.

Checked by `validate` (`CheckThreads`):

- a thread opened by a card and closed by none,
- a card that closes a thread no card opens,
- a bridge for a thread no card opens, or a bridge without text,
- a heat outside 1..5,
- an ending requirement naming a thread no card opens, or an ending with
  requirements and no text.

A deck without the layer (no threads, no bridges, no heat) reports none of this
and plots as before.

## How a plot is printed

- The setting block comes first and prints the scene row once (place, occasion,
  prop, obligation). Every card of the plot uses the same row, which is why the same
  prop comes back in a later card.
- A bridge line sits above the card it answers, then the card, then its price.
- The ending line says "(earned)" when the deck has thread requirements, and
  "none earned" with the open threads when no ending was reachable.
- The situation line is printed only when it says more than the wording. A pack's
  situation is often a paraphrase of its own card, and printing both reads like a
  stutter; word overlap above seventy percent suppresses it.
- With `-cast -names PATH` the letters on the cards are replaced by the given names
  ("Rosi legt die Hand auf Christas Arm"). The cast list below keeps the full names.
  A symbol the roster does not know stays a letter, and the words "Es" and "Am" are
  left alone - they look like the symbol E or A with a genitive s.

## What is not in the format yet

- Rules that decide which card may follow which beyond the state layer. The links
  decide, weighted by whether a card closes an open thread; forbidden
  transitions, per-genre constraints and turn libraries are still a later layer.
  bookcraft's project profiles are the model to look at when it is built.
- Note for that later layer: colliope's `.kb` files are deprecated and must not be
  used as a model. colliope moved to SQLite with FTS5 and JSONL schemas.
- `tags` are still carried and unused; threads (`sets`/`pays`) are what the walk
  reads now.
- No clue is tied to a card, only to a stage, and nothing checks that the drawn
  clues fit the beats actually drawn. The table connects them.

## Building one

    ./plotergeist new -genre adventure -stages 9 -cards 7 -out packs/mydeck.json

`new` writes the ids and the link graph; what is missing is text and the state layer.
`docs/prompts/deck/` holds the four prompts that fill it in - ladder, cards, endings,
cast - with a JSON schema per layer next to them, and `docs/design/
deck-from-subgenre.md` says which question each layer answers. `packs/courtroom.json`
was built this way and is the reference.

Then judge it twice: `validate` says whether it is legal, `report` says what it is.
