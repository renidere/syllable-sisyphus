package storage

import (
	"context"
	"time"

	"syllable/api/internal/models"
)

// The domain depends on these repository interfaces; concrete mongo-driver
// implementations land with the features that need them (iteration 1 ships the
// contracts only). The users repository already exists in internal/auth.

type SessionRepo interface {
	Create(ctx context.Context, s *models.Session) error
	Get(ctx context.Context, id string) (*models.Session, error)
}

// AttemptRepo persists attempts. Reads and writes are owner-scoped: GetForUser
// and SetRating filter on {_id, user_id} together so another user's attempt is the
// same not-found as a missing one (no existence leak). There is deliberately no
// unscoped Get.
type AttemptRepo interface {
	Create(ctx context.Context, a *models.Attempt) error
	GetForUser(ctx context.Context, id, userID string) (*models.Attempt, error)
	ListByUserAndDay(ctx context.Context, userID string, start, end time.Time) ([]models.Attempt, error)
	SetRating(ctx context.Context, id, userID, rating string) (*models.Attempt, error)
}

type ExerciseRepo interface {
	Get(ctx context.Context, id string) (*models.Exercise, error)
}
