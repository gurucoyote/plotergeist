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

## Rules for a pack

- Every id appears once.
- Every link points at an existing card. `validate` reports the ones that do not.
- Every card has a `situation` and at least one variant with text.
- Endings count from 1 upwards; the corpus index needs numbers, not names.

`validate` checks exactly these and exits non-zero when one fails. The shipped
Plotto export reports one problem by design: conflict 214 links to 3633, which
does not exist. That is a typo of 1928, kept as it stands.

## What is not in the format yet

- Rules that decide which card may follow which. Today the links decide, and the
  draw is uniform over the links of a card. Weights, forbidden transitions,
  per-genre constraints and turn libraries are a later layer; bookcraft's project
  profiles are the model to look at when it is built.
- Note for that later layer: colliope's `.kb` files are deprecated and must not be
  used as a model. colliope moved to SQLite with FTS5 and JSONL schemas.
- Tags are carried but unused. They are the hook for that layer.
