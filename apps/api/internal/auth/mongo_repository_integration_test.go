//go:build integration

package auth_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"syllable/api/internal/auth"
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
func newRepo(ctx context.Context, t *testing.T) *auth.MongoRepository {
	t.Helper()

	mc := testutil.StartMongo(ctx, t)

	client, err := mongo.Connect(options.Client().ApplyURI(mc.URI))
	if err != nil {
		t.Fatalf("connect mongo: %v", err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })

	db := testutil.NewTestDatabase(ctx, t, client)
	if err := auth.EnsureIndexes(ctx, db); err != nil {
		t.Fatalf("ensure indexes: %v", err)
	}

	return auth.NewMongoRepository(db.Collection(storage.CollectionUsers))
}

func TestCreateAndGetUserRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	u := &auth.User{
		Email:        "Round.Trip@Example.com",
		PasswordHash: "hash",
		DisplayName:  "Round Trip",
	}
	if err := repo.CreateUser(ctx, u); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if u.ID.IsZero() {
		t.Fatal("expected CreateUser to populate the user ID")
	}
	if u.CreatedAt.IsZero() || u.UpdatedAt.IsZero() {
		t.Fatal("expected CreateUser to set created_at and updated_at")
	}

	got, err := repo.GetUserByEmail(ctx, "round.trip@example.com")
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if got.ID != u.ID {
		t.Fatalf("id mismatch: got %s want %s", got.ID.Hex(), u.ID.Hex())
	}
	if got.Email != "round.trip@example.com" {
		t.Fatalf("email not normalized: got %q", got.Email)
	}
	if got.DisplayName != "Round Trip" {
		t.Fatalf("display name mismatch: got %q", got.DisplayName)
	}
}

func TestCreateUserDuplicateNormalized(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	if err := repo.CreateUser(ctx, &auth.User{Email: "user@ex.com", PasswordHash: "h"}); err != nil {
		t.Fatalf("first CreateUser: %v", err)
	}

	// A case/space variant must collide on the normalized unique index.
	err := repo.CreateUser(ctx, &auth.User{Email: "  User@Ex.com ", PasswordHash: "h"})
	if !errors.Is(err, auth.ErrDuplicateEmail) {
		t.Fatalf("expected ErrDuplicateEmail for a case/space variant, got %v", err)
	}
}

func TestGetUserByEmailNotFound(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	_, err := repo.GetUserByEmail(ctx, "missing@example.com")
	if !errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestRotateRefreshToken(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(ctx, t)

	u := &auth.User{Email: "rotate@example.com", PasswordHash: "h"}
	if err := repo.CreateUser(ctx, u); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	id := u.ID.Hex()
	exp := time.Now().Add(time.Hour)

	if err := repo.UpdateRefreshToken(ctx, id, "hash1", exp); err != nil {
		t.Fatalf("UpdateRefreshToken: %v", err)
	}

	// Correct old hash rotates successfully.
	if err := repo.RotateRefreshToken(ctx, id, "hash1", "hash2", exp); err != nil {
		t.Fatalf("RotateRefreshToken with correct old hash: %v", err)
	}

	// A stale/wrong old hash must be rejected.
	err := repo.RotateRefreshToken(ctx, id, "hash1", "hash3", exp)
	if !errors.Is(err, auth.ErrRefreshTokenRotated) {
		t.Fatalf("expected ErrRefreshTokenRotated for a stale old hash, got %v", err)
	}
}
