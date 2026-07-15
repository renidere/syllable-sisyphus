// Package attempts is the domain layer for recorded exercise attempts: it
// validates and persists uploads (owner-scoped), self-ratings, and the per-day
// progress tally. HTTP handlers in internal/api stay thin and delegate here.
package attempts

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"syllable/api/internal/analysis"
	"syllable/api/internal/audio"
	"syllable/api/internal/exercises"
	"syllable/api/internal/models"
	"syllable/api/internal/storage"
)

// ErrNotFound is the shared sentinel for a missing or non-owned attempt (owner
// scoping means another user's attempt is the same not-found as a missing one).
var ErrNotFound = errors.New("attempt not found")

// ErrInvalidRating is returned when a rating is not one of clear/weak/repeat.
var ErrInvalidRating = errors.New("invalid rating")

// validRatings is the allow-list of manual self-verdicts a user may set.
var validRatings = map[string]bool{"clear": true, "weak": true, "repeat": true}

// ValidateRating reports whether rating is an accepted manual verdict.
func ValidateRating(rating string) error {
	if !validRatings[rating] {
		return ErrInvalidRating
	}
	return nil
}

// Service holds the attempt use-cases. queue may be nil (enqueue is a best-effort
// smoke seam this slice — no analysis_status is stored).
type Service struct {
	repo          storage.AttemptRepo
	exercises     *exercises.Loader
	queue         *analysis.Queue
	recordingsDir string
}

// NewService wires the attempt service. queue may be nil.
func NewService(repo storage.AttemptRepo, exercisesLoader *exercises.Loader, queue *analysis.Queue, recordingsDir string) *Service {
	return &Service{repo: repo, exercises: exercisesLoader, queue: queue, recordingsDir: recordingsDir}
}

// Create validates the exercise id and the uploaded audio, persists the recording
// to disk and the attempt to Mongo (owner-scoped), then best-effort enqueues a
// stub analysis job. On a persistence failure the saved recording is removed so no
// orphan file is left behind. exercises.ErrNotFound passes through unchanged.
func (s *Service) Create(ctx context.Context, userID, exerciseID string, r io.Reader, header *multipart.FileHeader) (*models.Attempt, error) {
	ex, err := s.exercises.Get(exerciseID)
	if err != nil {
		return nil, err // exercises.ErrNotFound → 404
	}

	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}

	ext, err := audio.Validate(header)
	if err != nil {
		return nil, err
	}

	id := bson.NewObjectID()
	path, err := audio.Save(s.recordingsDir, id.Hex(), ext, r)
	if err != nil {
		return nil, err
	}

	attempt := &models.Attempt{
		ID:            id,
		UserID:        uid,
		ExerciseID:    exerciseID,
		RecordingPath: path,
		Rating:        "",
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, attempt); err != nil {
		// Do not leave an orphan recording if the attempt could not be persisted.
		_ = os.Remove(path)
		return nil, err
	}

	// Best-effort smoke seam: never block attempt creation on the analysis queue,
	// and store no status — the worker-result loop is future work.
	if s.queue != nil {
		job := analysis.Job{
			AttemptID:    id.Hex(),
			ExerciseID:   exerciseID,
			AudioPath:    path,
			ExpectedText: ex.TargetText,
			TargetSounds: ex.TargetSounds,
			Stage:        "preprocess",
		}
		if _, err := s.queue.EnqueueAnalysis(ctx, job); err != nil {
			slog.Warn("enqueue analysis job failed (best-effort)", "attempt_id", id.Hex(), "err", err)
		}
	}

	return attempt, nil
}

// SetRating validates and applies a manual verdict to a user's own attempt,
// returning the updated attempt. A non-owned/missing attempt yields ErrNotFound.
func (s *Service) SetRating(ctx context.Context, userID, attemptID, rating string) (*models.Attempt, error) {
	if err := ValidateRating(rating); err != nil {
		return nil, err
	}
	return s.repo.SetRating(ctx, attemptID, userID, rating)
}

// ListByDay returns a user's attempts for the given UTC calendar day. It is
// internal — it feeds the progress tally and has no public list endpoint.
func (s *Service) ListByDay(ctx context.Context, userID, day string) ([]models.Attempt, error) {
	start, end, err := DayRange(day)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByUserAndDay(ctx, userID, start, end)
}
