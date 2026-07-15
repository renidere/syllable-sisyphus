//go:build integration

package attempts_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"syllable/api/internal/attempts"
	"syllable/api/internal/models"
	"syllable/api/internal/storage"
	"syllable/api/internal/testutil"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testutil.StopSharedMongo()
	os.Exit(code)
}

// newRepo spins up (or reuses) the shared Mongo container, opens a client, and
// returns a repository backed by a fresh per-test database with indexes ensured.
func newRepo(ctx context.Context, t *testing.T) *attempts.MongoRepository {
	t.Helper()

	mc := testutil.StartMongo(ctx, t)

	client, err := mongo.Connect(options.Client().ApplyURI(mc.URI))
	if err != nil {
		t.Fatalf("connect mongo: %v", err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })

	db := testutil.NewTestDatabase(ctx, t, client)
	if err := attempts.EnsureIndexes(ctx, db); err != nil {
		t.Fatalf("ensure indexes: %v", err)
	}

	return attempts.NewMongoRepository(db.Collection(storage.CollectionAttempts))
}

func TestCreateAndGetForUserRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	userID := bson.NewObjectID()
	created := time.Now().UTC().Truncate(time.Millisecond)
	a := &models.Attempt{
		UserID:        userID,
		ExerciseID:    "rl_001",
		RecordingPath: "/data/recordings/x.webm",
		Rating:        "",
		CreatedAt:     created,
	}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if a.ID.IsZero() {
		t.Fatal("expected Create to populate the attempt ID")
	}

	got, err := repo.GetForUser(ctx, a.ID.Hex(), userID.Hex())
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got.ID != a.ID {
		t.Fatalf("id mismatch: got %s want %s", got.ID.Hex(), a.ID.Hex())
	}
	if got.UserID != userID {
		t.Fatalf("user_id mismatch: got %s want %s", got.UserID.Hex(), userID.Hex())
	}
	if got.ExerciseID != "rl_001" {
		t.Fatalf("exercise_id mismatch: got %q", got.ExerciseID)
	}
	if got.RecordingPath != "/data/recordings/x.webm" {
		t.Fatalf("recording_path mismatch: got %q", got.RecordingPath)
	}
	if got.Rating != "" {
		t.Fatalf("expected empty rating, got %q", got.Rating)
	}
	if got.CreatedAt.IsZero() || !got.CreatedAt.Equal(created) {
		t.Fatalf("created_at mismatch: got %v want %v", got.CreatedAt, created)
	}
}

func TestListByUserAndDayScopedToUserAndRange(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	userA := bson.NewObjectID()
	userB := bson.NewObjectID()

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	yesterday := today.Add(-24 * time.Hour)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)

	// User A: one attempt today (should be returned) and one yesterday (out of range).
	todayAttempt := &models.Attempt{UserID: userA, ExerciseID: "rl_001", CreatedAt: today}
	if err := repo.Create(ctx, todayAttempt); err != nil {
		t.Fatalf("Create today attempt: %v", err)
	}
	if err := repo.Create(ctx, &models.Attempt{UserID: userA, ExerciseID: "rl_002", CreatedAt: yesterday}); err != nil {
		t.Fatalf("Create yesterday attempt: %v", err)
	}
	// User B: an attempt today that must never leak into user A's list.
	if err := repo.Create(ctx, &models.Attempt{UserID: userB, ExerciseID: "rl_001", CreatedAt: today}); err != nil {
		t.Fatalf("Create other user's attempt: %v", err)
	}

	got, err := repo.ListByUserAndDay(ctx, userA.Hex(), start, end)
	if err != nil {
		t.Fatalf("ListByUserAndDay: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected exactly 1 attempt in range for user A, got %d", len(got))
	}
	if got[0].ID != todayAttempt.ID {
		t.Fatalf("returned attempt id mismatch: got %s want %s", got[0].ID.Hex(), todayAttempt.ID.Hex())
	}
	if got[0].UserID != userA {
		t.Fatalf("returned an attempt owned by another user: %s", got[0].UserID.Hex())
	}
}

func TestSetRatingReturnsUpdatedDoc(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	userID := bson.NewObjectID()
	a := &models.Attempt{UserID: userID, ExerciseID: "rl_001", CreatedAt: time.Now().UTC()}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := repo.SetRating(ctx, a.ID.Hex(), userID.Hex(), "clear")
	if err != nil {
		t.Fatalf("SetRating: %v", err)
	}
	if updated.Rating != "clear" {
		t.Fatalf("returned doc has stale rating: got %q want %q", updated.Rating, "clear")
	}

	// The new rating must be persisted, not just returned.
	got, err := repo.GetForUser(ctx, a.ID.Hex(), userID.Hex())
	if err != nil {
		t.Fatalf("GetForUser after SetRating: %v", err)
	}
	if got.Rating != "clear" {
		t.Fatalf("rating not persisted: got %q want %q", got.Rating, "clear")
	}
}

func TestOwnerIsolation(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	userA := bson.NewObjectID()
	userB := bson.NewObjectID()

	a := &models.Attempt{UserID: userA, ExerciseID: "rl_001", Rating: "clear", CreatedAt: time.Now().UTC()}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// User B reading user A's attempt id must be a 404-equivalent, not success.
	if _, err := repo.GetForUser(ctx, a.ID.Hex(), userB.Hex()); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("GetForUser for non-owner: expected ErrNotFound, got %v", err)
	}

	// User B rating user A's attempt id must be a 404-equivalent, not success.
	if _, err := repo.SetRating(ctx, a.ID.Hex(), userB.Hex(), "weak"); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("SetRating for non-owner: expected ErrNotFound, got %v", err)
	}

	// And the non-owned write must not have mutated the owner's document.
	got, err := repo.GetForUser(ctx, a.ID.Hex(), userA.Hex())
	if err != nil {
		t.Fatalf("GetForUser as owner: %v", err)
	}
	if got.Rating != "clear" {
		t.Fatalf("non-owner SetRating leaked a mutation: rating is now %q", got.Rating)
	}
}
