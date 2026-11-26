package plotto

import (
	"math/rand/v2"
	"testing"
)

const heistPack = "../../packs/heist.json"

func loadHeist(t *testing.T) *DB {
	t.Helper()
	db, err := Load(heistPack)
	if err != nil {
		t.Fatalf("load heist pack: %v", err)
	}
	return db
}

func TestHeistPackIsClean(t *testing.T) {
	db := loadHeist(t)
	if problems := Validate(db); len(problems) != 0 {
		t.Fatalf("heist pack has problems: %v", problems)
	}
	if len(db.Conflicts) < 50 {
		t.Errorf("only %d cards, the pack is meant to carry a session", len(db.Conflicts))
	}
}

func TestHeistPackIsOneGraph(t *testing.T) {
	db := loadHeist(t)
	reachable := map[string]bool{}
	queue := []string{}
	for _, c := range db.InGroup("Der Auftrag") {
		reachable[c.ID] = true
		queue = append(queue, c.ID)
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		c, ok := db.Conflict(id)
		if !ok {
			continue
		}
		for _, p := range c.Permutations {
			for _, l := range append(append([]Link{}, p.LeadUps...), p.CarryOns...) {
				if !reachable[l.TargetConflict] {
					reachable[l.TargetConflict] = true
					queue = append(queue, l.TargetConflict)
				}
			}
		}
	}
	for _, c := range db.Conflicts {
		if !reachable[c.ID] {
			t.Errorf("card %q cannot be reached from Der Auftrag", c.ID)
		}
	}
}

func TestHeistChainsArriveAtTheFinale(t *testing.T) {
	db := loadHeist(t)
	short := 0
	for seed := uint64(0); seed < 300; seed++ {
		chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 8).Chain("Der Auftrag")
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		last := chain.Steps[len(chain.Steps)-1]
		if last.Group != "Finale" {
			short++
			if short < 5 {
				t.Logf("seed %d ended in %q after %d steps", seed, last.Group, len(chain.Steps))
			}
		}
		if len(chain.Steps) < 5 {
			t.Errorf("seed %d: a chain of %d steps is too short for a heist", seed, len(chain.Steps))
		}
		if chain.Climax.Text == "" {
			t.Errorf("seed %d: no ending", seed)
		}
	}
	if short > 30 {
		t.Errorf("%d of 300 chains never reached the finale", short)
	} else {
		t.Logf("%d of 300 chains ended before the finale", short)
	}
}

func TestHeistEndingsSpread(t *testing.T) {
	db := loadHeist(t)
	used := map[string]bool{}
	for seed := uint64(0); seed < 300; seed++ {
		chain, err := NewGenerator(db, rand.New(rand.NewPCG(seed, seed)), 8).Chain("Der Auftrag")
		if err != nil {
			t.Fatal(err)
		}
		used[chain.Climax.Text] = true
	}
	if len(used) < 8 {
		t.Errorf("only %d of %d endings showed up", len(used), len(db.CClauseNumbers()))
	}
}
