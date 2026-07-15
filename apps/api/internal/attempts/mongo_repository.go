package attempts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/topology"

	"syllable/api/internal/models"
)

// ErrUnavailable is returned when the underlying datastore cannot be reached
// (connection, timeout, or server-selection failure). Callers translate this into
// a 503 without importing any driver error helpers.
var ErrUnavailable = errors.New("datastore unavailable")

// MongoRepository implements storage.AttemptRepo using MongoDB.
type MongoRepository struct {
	coll *mongo.Collection
}

// NewMongoRepository is a pure constructor: it performs no I/O and never fails.
// Index creation is owned by EnsureIndexes.
func NewMongoRepository(coll *mongo.Collection) *MongoRepository {
	return &MongoRepository{coll: coll}
}

// EnsureIndexes creates the non-unique {user_id, created_at} index that backs the
// per-user, per-day progress query. Called at boot (fatal in cmd/server,
// best-effort in cmd/devserver).
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	_, err := db.Collection("attempts").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: 1}},
	})
	if err != nil {
		return fmt.Errorf("attempts: failed to create user_id/created_at index: %w", err)
	}
	return nil
}

// asUnavailable reports whether err is a driver connection/timeout/server-selection
// failure, i.e. the datastore is unreachable rather than the request being invalid.
func asUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if mongo.IsTimeout(err) || mongo.IsNetworkError(err) {
		return true
	}
	var sse topology.ServerSelectionError
	return errors.As(err, &sse)
}

func (r *MongoRepository) Create(ctx context.Context, a *models.Attempt) error {
	result, err := r.coll.InsertOne(ctx, a)
	if err != nil {
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("attempts: insert attempt: %w", err)
	}
	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		a.ID = oid
	}
	return nil
}

func (r *MongoRepository) GetForUser(ctx context.Context, id, userID string) (*models.Attempt, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrNotFound
	}
	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}

	var attempt models.Attempt
	err = r.coll.FindOne(ctx, bson.M{"_id": oid, "user_id": uid}).Decode(&attempt)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("attempts: find attempt: %w", err)
	}
	return &attempt, nil
}

func (r *MongoRepository) ListByUserAndDay(ctx context.Context, userID string, start, end time.Time) ([]models.Attempt, error) {
	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		// An invalid user id can own no attempts; return an empty slice, not an error.
		return []models.Attempt{}, nil
	}

	cur, err := r.coll.Find(ctx, bson.M{
		"user_id":    uid,
		"created_at": bson.M{"$gte": start, "$lt": end},
	})
	if err != nil {
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("attempts: list attempts: %w", err)
	}
	var out []models.Attempt
	if err := cur.All(ctx, &out); err != nil {
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("attempts: decode attempts: %w", err)
	}
	return out, nil
}

func (r *MongoRepository) SetRating(ctx context.Context, id, userID, rating string) (*models.Attempt, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrNotFound
	}
	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated models.Attempt
	err = r.coll.FindOneAndUpdate(ctx,
		bson.M{"_id": oid, "user_id": uid},
		bson.M{"$set": bson.M{"rating": rating}},
		opts,
	).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("attempts: set rating: %w", err)
	}
	return &updated, nil
}
