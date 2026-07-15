package attempts

import (
	"context"
	"testing"
	"time"

	"syllable/api/internal/models"
)

// stubAttemptRepo is an in-memory storage.AttemptRepo for progress unit tests.
// Only ListByUserAndDay carries real behaviour — it returns the seeded attempts;
// the other methods are no-ops the progress path never exercises.
type stubAttemptRepo struct {
	attempts []models.Attempt
}

func (s *stubAttemptRepo) Create(ctx context.Context, a *models.Attempt) error { return nil }

func (s *stubAttemptRepo) GetForUser(ctx context.Context, id, userID string) (*models.Attempt, error) {
	return nil, ErrNotFound
}

func (s *stubAttemptRepo) ListByUserAndDay(ctx context.Context, userID string, start, end time.Time) ([]models.Attempt, error) {
	return s.attempts, nil
}

func (s *stubAttemptRepo) SetRating(ctx context.Context, id, userID, rating string) (*models.Attempt, error) {
	return nil, ErrNotFound
}

func TestProgressForDayTallies(t *testing.T) {
	repo := &stubAttemptRepo{attempts: []models.Attempt{
		{Rating: "clear"},
		{Rating: "clear"},
		{Rating: "weak"},
		{Rating: "repeat"},
		{Rating: ""},
	}}
	svc := NewService(repo, nil, nil, "")

	got, err := svc.ProgressForDay(context.Background(), "user-1", "2026-07-15")
	if err != nil {
		t.Fatalf("ProgressForDay: %v", err)
	}
	want := Counts{Day: "2026-07-15", Clear: 2, Weak: 1, Repeat: 1, Unrated: 1, Total: 5}
	if got != want {
		t.Fatalf("counts = %+v, want %+v", got, want)
	}
}

func TestProgressForDayEmpty(t *testing.T) {
	svc := NewService(&stubAttemptRepo{}, nil, nil, "")

	got, err := svc.ProgressForDay(context.Background(), "user-1", "2026-07-15")
	if err != nil {
		t.Fatalf("ProgressForDay: %v", err)
	}
	if got.Total != 0 {
		t.Fatalf("Total = %d, want 0", got.Total)
	}
	if got.Clear != 0 || got.Weak != 0 || got.Repeat != 0 || got.Unrated != 0 {
		t.Fatalf("expected all-zero counts, got %+v", got)
	}
}
