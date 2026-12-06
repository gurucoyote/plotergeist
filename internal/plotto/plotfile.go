package plotto

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// PlotFileVersion is the format a plot is written in. A file of another version
// is refused, never guessed at: a plot carries the exact steps it was drawn
// from, and a reader that adds or drops a field would silently change the plot.
const PlotFileVersion = "plotgen-plot/1"

// PlotFile is a plot on disk: the chain plus the little that is needed to judge
// whether it still belongs to the deck it was drawn from.
//
// The fingerprint is of the deck file, not of the corpus in memory: a plot is
// edited by hand, and the one thing a reader has to know before trusting it is
// whether the cards it names are still the cards of that file.
type PlotFile struct {
	Version     string `json:"version"`
	Deck        string `json:"deck"`
	Fingerprint string `json:"fingerprint"`
	Genre       string `json:"genre"`
	Language    string `json:"language"`
	Group       string `json:"group"`
	Seed        uint64 `json:"seed"`
	MaxSteps    int    `json:"max_steps"`
	Chain       Chain  `json:"chain"`
}

// NewPlotFile puts a generated chain into the file shape. deckPath is the file
// the chain came from, and its digest is what a later reader checks against.
func NewPlotFile(db *DB, chain Chain, deckPath, group string, seed uint64, maxSteps int) (*PlotFile, error) {
	fp, err := Fingerprint(deckPath)
	if err != nil {
		return nil, err
	}
	return &PlotFile{
		Version:     PlotFileVersion,
		Deck:        filepath.Base(deckPath),
		Fingerprint: fp,
		Genre:       db.Genre,
		Language:    db.Language,
		Group:       group,
		Seed:        seed,
		MaxSteps:    maxSteps,
		Chain:       chain,
	}, nil
}

// Fingerprint is the digest of a corpus file. Same file, same value; an edit to
// any byte of the deck changes it, which is the point.
func Fingerprint(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Write stores the plot. The file is written whole or not at all: a half-written
// plot would look like a plot with fewer steps.
func (p *PlotFile) Write(path string) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// LoadPlotFile reads a plot written by Write and refuses anything it cannot
// vouch for.
func LoadPlotFile(path string) (*PlotFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p PlotFile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%s is not a plot file: %w", path, err)
	}
	if p.Version != PlotFileVersion {
		return nil, fmt.Errorf("%s carries version %q, this build writes and reads %q",
			path, p.Version, PlotFileVersion)
	}
	if len(p.Chain.Steps) == 0 {
		return nil, fmt.Errorf("%s carries no steps", path)
	}
	return &p, nil
}

// CheckDeck refuses a plot drawn from a different deck than the one on the
// command line. The message names both, because the reader has to decide
// whether the plot or the flag is wrong.
func (p *PlotFile) CheckDeck(deckPath string) error {
	fp, err := Fingerprint(deckPath)
	if err != nil {
		return err
	}
	if fp == p.Fingerprint {
		return nil
	}
	return fmt.Errorf("this plot was drawn from %s (fingerprint %s), not from %s (fingerprint %s); "+
		"reinterpret the plot against another deck is not supported", p.Deck, short(p.Fingerprint), filepath.Base(deckPath), short(fp))
}

// short keeps a fingerprint readable in a message.
func short(fp string) string {
	if len(fp) <= 12 {
		return fp
	}
	return fp[:12]
}
