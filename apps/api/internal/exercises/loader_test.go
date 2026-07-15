package exercises

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"
)

// corpusDir resolves the real repo-root data/exercises dir independent of the
// test's cwd (package test binaries run with the package dir as cwd).
func corpusDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	return filepath.Join(dir, "..", "..", "..", "..", "data", "exercises")
}

func TestNewLoaderReadsSoundsCorpus(t *testing.T) {
	l, err := NewLoader(corpusDir(t))
	if err != nil {
		t.Fatalf("NewLoader: %v", err)
	}

	byID := map[string]bool{}
	for _, ex := range l.List() {
		byID[ex.ID] = true
	}
	for _, id := range []string{"rl_001", "rl_002"} {
		if !byID[id] {
			t.Errorf("expected exercise %q in corpus", id)
		}
	}

	// Poems/games are a different shape and must stay out of the loader.
	for _, id := range []string{"blok_noch_001", "six_of_six"} {
		if byID[id] {
			t.Errorf("exercise %q must NOT be loaded (poems/games are out of scope)", id)
		}
	}

	ex, err := l.Get("rl_001")
	if err != nil {
		t.Fatalf("Get(rl_001): %v", err)
	}
	if ex.SuccessCriteria == nil || ex.SuccessCriteria.Total != 6 {
		t.Errorf("rl_001 success_criteria.total = %v, want 6", ex.SuccessCriteria)
	}

	if _, err := l.Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(nope) err = %v, want ErrNotFound", err)
	}
}
