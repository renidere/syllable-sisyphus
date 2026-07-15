// Package exercises loads the read-only exercise corpus from JSON files on disk.
// Exercises are DATA, not code: the corpus lives under data/exercises/sounds/*.json
// (see docs/exercise-format.md). Only the sounds/ files are in scope this slice —
// poems/ and games/ use a different shape and are deliberately not loaded.
package exercises

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"syllable/api/internal/models"
)

// ErrNotFound is the sentinel returned by Get when no exercise has the given id.
var ErrNotFound = errors.New("exercise not found")

// soundFile is the on-disk shape of a data/exercises/sounds/*.json file.
type soundFile struct {
	SoundGroup string            `json:"sound_group"`
	Exercises  []models.Exercise `json:"exercises"`
}

// Loader holds the flattened corpus: an order-preserving slice plus an id index.
type Loader struct {
	ordered []models.Exercise
	byID    map[string]models.Exercise
}

// NewLoader reads every dir/sounds/*.json file (sorted for deterministic order),
// decodes and flattens their exercises. A missing directory is non-fatal (logs a
// warning and returns an empty loader). A malformed JSON file or a duplicate id
// across files is a hard error.
func NewLoader(dir string) (*Loader, error) {
	l := &Loader{byID: map[string]models.Exercise{}}

	pattern := filepath.Join(dir, "sounds", "*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob %s: %w", pattern, err)
	}
	if len(matches) == 0 {
		// Distinguish "no corpus dir" (fine, empty loader) from a real read error.
		if _, statErr := os.Stat(filepath.Join(dir, "sounds")); errors.Is(statErr, os.ErrNotExist) {
			slog.Warn("exercises corpus dir missing; serving empty loader", "dir", dir)
			return l, nil
		}
	}
	sort.Strings(matches)

	for _, path := range matches {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var sf soundFile
		if err := json.Unmarshal(raw, &sf); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		for _, ex := range sf.Exercises {
			if _, dup := l.byID[ex.ID]; dup {
				return nil, fmt.Errorf("duplicate exercise id %q (in %s)", ex.ID, path)
			}
			l.byID[ex.ID] = ex
			l.ordered = append(l.ordered, ex)
		}
	}
	return l, nil
}

// List returns the exercises in load order.
func (l *Loader) List() []models.Exercise {
	return l.ordered
}

// Get returns the exercise with the given id, or ErrNotFound.
func (l *Loader) Get(id string) (models.Exercise, error) {
	ex, ok := l.byID[id]
	if !ok {
		return models.Exercise{}, ErrNotFound
	}
	return ex, nil
}
