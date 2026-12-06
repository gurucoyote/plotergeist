package plotto

import (
	"path/filepath"
	"strings"
	"testing"
)

// decksOfPacks returns every deck in packs/ with the genre it declares.
func decksOfPacks(t *testing.T) map[string]*DB {
	t.Helper()
	files, err := filepath.Glob("../../packs/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no packs found: %v", err)
	}
	out := map[string]*DB{}
	for _, file := range files {
		// A file starting with "_" is a template, not a deck: it carries the shape
		// with placeholder text and no layers, and the deck-wide tests below are
		// written for the four decks we ship.
		if strings.HasPrefix(filepath.Base(file), "_") {
			continue
		}
		db := loadPackFile(t, file)
		if db.Genre == "" {
			t.Fatalf("%s declares no genre", filepath.Base(file))
		}
		out[db.Genre] = db
	}
	return out
}

func backgroundsOfPacks(t *testing.T) map[string]*Background {
	t.Helper()
	files, err := filepath.Glob("../../packs/backgrounds/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no backgrounds found: %v", err)
	}
	out := map[string]*Background{}
	for _, file := range files {
		bg, err := LoadBackground(file)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(file), err)
		}
		if bg.Genre == "" {
			t.Fatalf("%s declares no genre", filepath.Base(file))
		}
		out[filepath.Base(file)] = bg
	}
	return out
}

// Two decks can ask for the same placeholders and still want different worlds:
// heist and adventure both use ORT, ANLASS, DING and ZIEL. Without the genre the
// setting of one would quietly pass on the deck of the other.
func TestAGenreBindsASettingToItsDeck(t *testing.T) {
	decks := decksOfPacks(t)
	bgs := backgroundsOfPacks(t)
	heist := decks["heist"]
	bg := bgs["adventure-wildnis.json"]

	err := CheckBackground(heist, bg)
	if err == nil {
		t.Fatal("an adventure setting was accepted by the heist deck without a word")
	}
	if !strings.Contains(err.Error(), "written for") {
		t.Fatalf("the refusal does not name the genre: %v", err)
	}
	if err := CheckBackgroundAllowing(heist, bg, true); err != nil {
		t.Fatalf("with -cross the setting has to pass: %v", err)
	}
}

// The matrix, pinned: a setting fits exactly the decks of its own genre, and
// nothing else. If a deck ever grows a placeholder that another genre happens to
// offer, this test is where the surprise shows up.
func TestTheBackgroundMatrixOnlyFitsInsideAGenre(t *testing.T) {
	decks := decksOfPacks(t)
	bgs := backgroundsOfPacks(t)
	for bgName, bg := range bgs {
		for genre, db := range decks {
			want := genre == bg.Genre
			err := CheckBackground(db, bg)
			got := err == nil
			if got != want {
				t.Errorf("%s on deck %q: fits=%v, want %v (%v)", bgName, genre, got, want, err)
			}
			if !want && err != nil && !strings.Contains(err.Error(), "written for") {
				// A cross-genre pair may also fail for a missing placeholder. That is
				// fine, but the genre has to be named when the tokens would fit.
				if _, missing := ValidateBackground(db, bg); len(missing) == 0 {
					t.Errorf("%s on deck %q: refused without naming the genre: %v", bgName, genre, err)
				}
			}
		}
	}
}

// A deck and a background without a genre stay usable: the guard is for files
// that declare one, so older corpora do not break.
func TestAGenrelessCorpusIsNotBlocked(t *testing.T) {
	db := loadPackFile(t, "../../testdata/heist-pack.json")
	if db.Genre != "" {
		t.Fatalf("the test pack declares a genre: %q", db.Genre)
	}
	bg, err := LoadBackground("../../packs/backgrounds/heist-kleinstadt.json")
	if err != nil {
		t.Fatal(err)
	}
	// The test pack asks for no placeholder, so the refusal has to be about that
	// and not about the genre.
	err = CheckBackground(db, bg)
	if err == nil || !strings.Contains(err.Error(), "no placeholder") {
		t.Fatalf("unexpected answer: %v", err)
	}
}
