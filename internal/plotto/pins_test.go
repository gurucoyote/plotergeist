package plotto

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// Ein Pin legt die Karte auf den Schritt. Der Fall, der immer gehen muss: die
// Karte, die der Lauf ohne Pin selbst gezogen hätte, wird festgenagelt - sie ist
// per Konstruktion erreichbar.
func TestAPinPlacesTheCard(t *testing.T) {
	for _, name := range []string{"heist", "romance", "mystery", "adventure"} {
		t.Run(name, func(t *testing.T) {
			db := loadPackFile(t, "../../packs/"+name+".json")
			group := db.Conflicts[0].Group
			const step = 3
			for seed := uint64(1); seed <= 50; seed++ {
				frei, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 7).Chain(group)
				if err != nil {
					t.Fatal(err)
				}
				if len(frei.Steps) < step {
					continue
				}
				want := frei.Steps[step-1].ConflictID
				gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 7)
				if err := gen.SetPins([]Pin{{Step: step, Card: want}}); err != nil {
					t.Fatal(err)
				}
				chain, err := gen.Chain(group)
				if err != nil {
					t.Fatalf("seed %d: pinning %q on step %d was refused: %v", seed, want, step, err)
				}
				if got := chain.Steps[step-1].ConflictID; got != want {
					t.Fatalf("seed %d: step %d carries %q, pinned was %q", seed, step, got, want)
				}
				if problems := chain.Check(db); len(problems) > 0 {
					t.Fatalf("seed %d: a pinned plot fails the check:\n%s", seed, CheckLines(problems))
				}
			}
		})
	}
}

// Drei Pins, die nicht gehen, und drei Sätze, die den Grund nennen.
func TestAnImpossiblePinIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	group := "Der Auftrag"
	frei, err := NewGenerator(db, rand.New(rand.NewPCG(8, 8)), 7).Chain(group)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unknown card", func(t *testing.T) {
		gen := NewGenerator(db, rand.New(rand.NewPCG(8, 8)), 7)
		err := gen.SetPins([]Pin{{Step: 3, Card: "gibtsnicht"}})
		if err == nil || !strings.Contains(err.Error(), "is not in this deck") {
			t.Fatalf("an unknown card was accepted: %v", err)
		}
	})

	t.Run("already taken", func(t *testing.T) {
		want := frei.Steps[0].ConflictID
		gen := NewGenerator(db, rand.New(rand.NewPCG(8, 8)), 7)
		if err := gen.SetPins([]Pin{{Step: 3, Card: want}}); err != nil {
			t.Fatal(err)
		}
		_, err := gen.Chain(group)
		if err == nil || !strings.Contains(err.Error(), "already in this plot") {
			t.Fatalf("a taken card was accepted: %v", err)
		}
	})

	t.Run("finale too early", func(t *testing.T) {
		// Eine Karte aus der letzten Stufe.
		last := db.Conflicts[len(db.Conflicts)-1]
		gen := NewGenerator(db, rand.New(rand.NewPCG(8, 8)), 7)
		if err := gen.SetPins([]Pin{{Step: 2, Card: last.ID}}); err != nil {
			t.Fatal(err)
		}
		_, err := gen.Chain(group)
		if err == nil || !strings.Contains(err.Error(), "finale") {
			t.Fatalf("a finale on step 2 was accepted: %v", err)
		}
	})
}

// Ein Pin darf das Fadenbuch nicht brechen: was die Karte öffnet und zahlt, steht
// danach im Plot, und die Prüfung findet nichts.
func TestAPinDoesNotBreakTheLedger(t *testing.T) {
	db := loadPackFile(t, "../../packs/mystery.json")
	group := db.Conflicts[0].Group
	gepruefte := 0
	for seed := uint64(1); seed <= 30; seed++ {
		frei, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 8).Chain(group)
		if err != nil {
			t.Fatal(err)
		}
		if len(frei.Steps) < 4 {
			continue
		}
		want := frei.Steps[3].ConflictID
		gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 8)
		if err := gen.SetPins([]Pin{{Step: 4, Card: want}}); err != nil {
			t.Fatal(err)
		}
		chain, err := gen.Chain(group)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if problems := chain.Check(db); len(problems) > 0 {
			t.Fatalf("seed %d: pinned plot fails the check:\n%s", seed, CheckLines(problems))
		}
		gepruefte++
	}
	if gepruefte < 20 {
		t.Fatalf("only %d plots were comparable", gepruefte)
	}
}

// Ein Pin unter dem Stand der Datei kann nicht mehr wirken und wird gesagt, statt
// stillschweigend nichts zu tun.
func TestAPinBelowTheResumedStepIsRefused(t *testing.T) {
	db := loadPackFile(t, "../../packs/heist.json")
	group := "Der Auftrag"
	// Ein offener Kopf, sonst verweigert schon das Ende die Fortsetzung und der
	// Pin wird gar nicht erst geprüft.
	var head Chain
	var seed uint64
	for seed = 1; seed <= 100; seed++ {
		c, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 6).Chain(group)
		if err != nil {
			t.Fatal(err)
		}
		if !c.Climax.Earned {
			head = c
			break
		}
	}
	if len(head.Steps) == 0 {
		t.Fatal("no open head among 100 seeds")
	}
	gen := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 6)
	if err := gen.SetPins([]Pin{{Step: 2, Card: head.Steps[0].ConflictID}}); err != nil {
		t.Fatal(err)
	}
	if _, err := gen.Resume(head, 3); err == nil || !strings.Contains(err.Error(), "can no longer act") {
		t.Fatalf("a pin below the resumed step was accepted: %v", err)
	}
}
