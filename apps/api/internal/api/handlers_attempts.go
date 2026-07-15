package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"syllable/api/internal/attempts"
	"syllable/api/internal/audio"
	"syllable/api/internal/exercises"
	"syllable/api/internal/models"
)

// attemptResponse is the client-facing attempt DTO. It deliberately omits the
// server-only recording_path and the owner user_id — the client never sees either.
type attemptResponse struct {
	ID         string    `json:"id"`
	ExerciseID string    `json:"exercise_id"`
	Rating     string    `json:"rating"`
	CreatedAt  time.Time `json:"created_at"`
}

// toAttemptResponse maps the persisted attempt to the safe client DTO.
func toAttemptResponse(a *models.Attempt) attemptResponse {
	return attemptResponse{
		ID:         a.ID.Hex(),
		ExerciseID: a.ExerciseID,
		Rating:     a.Rating,
		CreatedAt:  a.CreatedAt,
	}
}

// handleCreateAttempt accepts a multipart upload (exercise_id + audio file),
// persists the recording and attempt for the authenticated user, and returns the
// attempt DTO. Thin: all validation/persistence lives in attempts.Service.
func handleCreateAttempt(svc *attempts.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := userIDFromContext(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, errorBody("missing access token"))
			return
		}

		// Cap the request body a little above the audio ceiling to leave room for
		// multipart framing while still rejecting oversized uploads early.
		r.Body = http.MaxBytesReader(w, r.Body, audio.MaxUploadBytes+(1<<20))
		if err := r.ParseMultipartForm(2 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, errorBody("invalid upload"))
			return
		}
		defer r.MultipartForm.RemoveAll()

		exerciseID := r.FormValue("exercise_id")
		file, header, err := r.FormFile("audio")
		if err != nil {
			writeAttemptError(w, audio.ErrMissingFile)
			return
		}
		defer file.Close()

		attempt, err := svc.Create(r.Context(), userID, exerciseID, file, header)
		if err != nil {
			writeAttemptError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, toAttemptResponse(attempt))
	}
}

// handleRateAttempt applies a manual verdict to the authenticated user's own
// attempt and returns the updated attempt DTO.
func handleRateAttempt(svc *attempts.Service) http.HandlerFunc {
	type ratingRequest struct {
		Rating string `json:"rating"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := userIDFromContext(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, errorBody("missing access token"))
			return
		}

		var req ratingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorBody("invalid request body"))
			return
		}
		attempt, err := svc.SetRating(r.Context(), userID, chi.URLParam(r, "id"), req.Rating)
		if err != nil {
			writeAttemptError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, toAttemptResponse(attempt))
	}
}

// writeAttemptError maps attempt/audio/exercise sentinels to status codes via
// errors.Is only — the transport layer stays free of mongo/driver types.
func writeAttemptError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, attempts.ErrInvalidRating),
		errors.Is(err, attempts.ErrInvalidDay),
		errors.Is(err, audio.ErrMissingFile),
		errors.Is(err, audio.ErrFileTooLarge),
		errors.Is(err, audio.ErrFileTooSmall),
		errors.Is(err, audio.ErrUnsupportedContentType):
		writeJSON(w, http.StatusBadRequest, errorBody(err.Error()))
	case errors.Is(err, attempts.ErrNotFound),
		errors.Is(err, exercises.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorBody(err.Error()))
	case errors.Is(err, attempts.ErrUnavailable):
		writeJSON(w, http.StatusServiceUnavailable, errorBody("service unavailable"))
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody("internal error"))
	}
}
