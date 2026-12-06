# Cast depth: from four labelled lines to a figure with a reason

Status: decided, implementation open. Tickets: see the tracker entry for the epic.

## The problem

`internal/plotto/cast.go` draws one archetype and one value from each of four
columns (Eigenschaft, Haltung, Schwäche, Zug). `main.go` prints them as labelled
lines. Four independent one-liners are not a person: nothing connects them, so
the figure reads as a table.

DiversePerspectives has the same independent lists and gets depth from two
things: breadth (seven categorical lists plus thirty bipolar scales with a
magnitude) and an LLM essay that reconciles the values into a life story
(`prompt_self_essay.txt`). plotergeist may not use model text, so the second
mechanism has to be replaced with something deterministic and pack-authored.

Adding columns alone would only make the table longer.

## The four missing mechanisms

1. Scales with magnitude. A bipolar pair (`verschlossen` to `offen`) drawn with
   one of three magnitudes (leicht, mäßig, sehr). This gives gradation and holds
   for every gender, because it is printed as a predicate ("ist sehr offen").
2. Synthesis rules in the pack: if two drawn values meet, a pack-authored clause
   explains how they go together. This is the deterministic stand-in for the
   essay, and the only place prose may come from besides the lists.
3. Contradiction by construction: scales are drawn independently, so a figure can
   be very generous and very distrustful at once. That tension is what reads as a
   person.
4. A binding to the plot: one position per figure (what it wants from this job,
   what it can lose), and one bond (which other figure it knows). Today the cast
   is drawn blind next to the chain.

## Shape in the pack

    "cast": {
      "archetypes": [{"symbol": "A", "values": ["..."]}],
      "traits":     [{"label": "Zug", "values": ["..."]}],
      "scales":     [{"label": "Nähe", "low": "verschlossen", "high": "offen"}],
      "synthesis":  [{"when": {"Schwäche": "will immer das letzte Wort",
                               "Nähe": "sehr offen"},
                      "say": "redet viel, und jedes Wort ist eine Verteidigung"}],
      "positions":  ["braucht das Geld für etwas, das niemand wissen darf"],
      "bonds":      ["kennt {other} von einem Job, der schiefging"]
    }

`scales` replaces nothing; `traits` stay for the concrete anchors. `synthesis`
matches on a label and the printed scale value ("sehr offen"). `bonds` may use
`{other}`, which is filled with the other figure's short name at print time.

## Grammar rule

A trait, a scale value and a synthesis clause are predicates in the third person
singular without a subject. The printed subject is the figure's name, so the verb
already agrees and no declension is involved. Clauses are joined only with
coordinating conjunctions (und, aber, denn, sondern); subordinating ones move the
verb to the end and break the sentence.

## Code paths

- `cast.go`: `Cast` gains `Scales`, `Synthesis`, `Positions`, `Bonds`; `Figure`
  gains the drawn scales, the synthesis clause, position and bond.
- `cast.go` `DrawCast`: scales drawn without repetition per scale, like traits.
- `cast.go` `CheckCast`: a synthesis rule must name an existing label and an
  existing printed value; a scale needs two poles; positions and bonds need at
  least two values each.
- `main.go`: print a short portrait per figure instead of the labelled lines.
- `cast_test.go`: no synthesis rule points into the void; romance stays free of
  gendered words in scales too.

## Deliberately not built

- No model text, no essay generator. The synthesis rules are ours and finite.
- No applying the values to the card texts beyond the name roster. A figure does
  not rewrite a conflict.
