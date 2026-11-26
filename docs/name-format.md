# Name files

A name file is one naming style: a header that says in prose how the names sound,
and the parts they are built from. The generator only joins parts, so every name is
made of material an author wrote - nothing is invented by a model.

    {
      "format": "plotgen-names/1",
      "name": "Nordisch klingend",
      "mode": "full",
      "style": "Lange Vornamen mit hartem Klang ... Gut für Küsten, Berge und alles,
                was nach Norden zeigt.",
      "given":  {"prefix": ["Sig", "Hal"], "stem": ["vald", "grim"]},
      "family": {"prefix": ["Berg", "Holm"], "ending": ["sen", "vik"]}
    }

## The header

`style` is the part that makes a file readable before anything is drawn. It says
which sound the style aims at (nordic, short and punchy, given names only) and
where it fits. `-list` prints it together with what the file can build:

    $ ./plotergeist name -names packs/names/nordisch.json -list
    Nordisch klingend (packs/names/nordisch.json, mode full)
    style: Lange Vornamen mit hartem Klang ...
    combinations: 1920 full, 40 given, 48 family

## Modes

- `full`: a given name and a family name.
- `given`: a first name only, for settings where a family name says nothing (a
  village where everyone uses first names, or a figure whose origin stays open).

## Parts

Each name is built from `prefix`, `stem` and `ending`, in that order; a list that
is empty is skipped. `fixed` holds whole names and, when it is filled, replaces the
other lists: that is how a style can be a list of finished short names instead of
components.

## Rules the loader enforces

- The format has to start with `plotgen-names/`.
- `style` may not be empty: a file whose sound nobody described is a bag of
  syllables.
- `mode` is `full` or `given`.
- Every name needs something to build from, and no part may be empty.
- A part may not appear as both prefix and ending. That builds "Bergberg" and
  "Vikvik" - a data fault, not a matter of taste.

## Drawing

    $ ./plotergeist name -names packs/names/nordisch.json -n 6 -seed 5
    1. Asborg Steinvik
    2. Birstein Lundsen
    ...

- `-n` names, distinct while the file has combinations left, then repeats are
  allowed rather than erroring: a table with two Idas is not a crash.
- `-seed` makes the list repeatable, like every other draw in this tool.
- `plot -cast -names PATH` uses the same file to name the figures:

      ./plotergeist plot -data packs/heist.json -group "Der Auftrag" -steps 3 -seed 8 \
          -cast -names packs/names/nordisch.json

## The five shipped styles

| file | mode | built from | combinations |
|---|---|---|---|
| `nordisch.json` | full | given = prefix + stem, family = landscape word + sen/vik | 1920 |
| `kurz.json` | full | both finished lists | 80 |
| `vornamen.json` | given | finished list, one word | 16 |
| `kleinstadt.json` | full | given finished, family = craft or place word + er | 260 |
| `grossstadt.json` | full | both finished lists, mixed origins | 192 |

`grossstadt` deliberately uses no components: city names come from many languages
and a syllable machine would produce something that sounds like none of them. The
style header says so, so a reader is not left wondering why this one file is a list.

## What is not in the format yet

- No phonotactics beyond the doubled-part check. Whether "Ketgrim" sounds good is a
  question for the author of the file, not for the loader.
- No titles, nicknames or place-based surnames.
- No rule that keeps the figures of one cast from sounding like siblings.
