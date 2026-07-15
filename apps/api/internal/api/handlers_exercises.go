package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"syllable/api/internal/exercises"
)

// handleListExercises returns the full corpus as a JSON array. Public route.
func handleListExercises(l *exercises.Loader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, l.List())
	}
}

// handleGetExercise returns one exercise by id, or 404. Public route.
func handleGetExercise(l *exercises.Loader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ex, err := l.Get(chi.URLParam(r, "id"))
		if err != nil {
			if errors.Is(err, exercises.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, errorBody("exercise not found"))
				return
			}
			writeJSON(w, http.StatusInternalServerError, errorBody("internal error"))
			return
		}
		writeJSON(w, http.StatusOK, ex)
	}
}
