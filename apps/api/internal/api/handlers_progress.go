package api

import (
	"net/http"

	"syllable/api/internal/attempts"
)

// handleProgress returns the authenticated user's per-day verdict counts. The day
// comes from the ?day=YYYY-MM-DD query param; an empty value means today (UTC).
// Thin: the tally lives in attempts.Service.
func handleProgress(svc *attempts.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := userIDFromContext(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, errorBody("missing access token"))
			return
		}

		day := r.URL.Query().Get("day")
		counts, err := svc.ProgressForDay(r.Context(), userID, day)
		if err != nil {
			writeAttemptError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, counts)
	}
}
