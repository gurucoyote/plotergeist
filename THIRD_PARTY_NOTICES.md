# Third-party material

## The text: Plotto, W. W. Cook, 1928

Public domain.

- United States: works published in 1928 entered the public domain on 1 January
  2024 (95 years after publication). The U.S. Copyright Office documents this in
  "Lifecycle of Copyright: 1928 Works in the Public Domain".
- European Union: the author, William Wallace Cook (1867-1933), died in 1933, so
  the 70-year term after his death ended in 2003.

Nothing in this repository claims rights in the text.

## data/plotto.json

Taken from miguelur83/plotto-builder, file `public/plotto.json`.
That repository is licensed MIT. The JSON is a machine-readable digest of the
public-domain text; the parser is the repository author's work.

    MIT License

    Copyright (c) 2026 Miguel Urdinola

    Permission is hereby granted, free of charge, to any person obtaining a copy
    of this software and associated documentation files (the "Software"), to deal
    in the Software without restriction, including without limitation the rights
    to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
    copies of the Software, and to permit persons to whom the Software is
    furnished to do so, subject to the following conditions:

    The above copyright notice and this permission notice shall be included in all
    copies or substantial portions of the Software.

    THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
    IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
    FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
    AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
    LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
    OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
    SOFTWARE.

## Upstream chain, and what to avoid

    archive.org scan (PD)
      -> garykac/plotto  plotto.txt, "Cleanup by Gary Kacmarcik in 2016", no licence declared
        -> miguelur83/plotto-builder  plotto.json, MIT
          -> this project

- garykac/plotto declares no licence. His file is a transcription of a
  public-domain book with added FORMAT markers. We do not redistribute that file;
  the JSON above is used under MIT.
- eykd/plottoxml and akaalias/plotto-for-obsidian declare no usable licence
  ("NOASSERTION" and none). Not used.

## If a stricter footing is wanted

The corpus can be rebuilt from the scan or from any other transcription of the
public-domain text: `internal/plotto` reads a documented JSON shape, so a second
exporter needs no change to the loader. The counts in the tests (1462 conflicts,
1852 permutations, 62 b-clauses) are what such an export has to reproduce.
