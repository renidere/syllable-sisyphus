// Package storage owns MongoDB access: the collection-name constants and the
// repository interfaces the domain layer depends on. In iteration 1 the repos are
// interface stubs — concrete implementations land with the features that need them.
package storage

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Collection names for the app's MongoDB documents (see docs/data-model.md).
const (
	CollectionUsers         = "users"
	CollectionExercises     = "exercises"
	CollectionSessions      = "sessions"
	CollectionAttempts      = "attempts"
	CollectionSoundProgress = "sound_progress"
)

// EnsureIndexes is the storage-layer index hook, run on boot. It is a no-op today:
// the users email index is owned by internal/auth.EnsureIndexes (added with auth).
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	return nil
}
