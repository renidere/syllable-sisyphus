package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/topology"
)

// ErrDuplicateEmail is returned when creating a user with an email that already exists.
var ErrDuplicateEmail = errors.New("email already exists")

// ErrUserNotFound is returned when a user lookup yields no results.
var ErrUserNotFound = errors.New("user not found")

// ErrRefreshTokenRotated is returned when a concurrent refresh has already rotated the token.
var ErrRefreshTokenRotated = errors.New("refresh token already rotated")

// ErrUnavailable is returned when the underlying datastore cannot be reached
// (connection, timeout, or server-selection failure). Callers translate this
// into a 503 at the HTTP layer without importing any driver error helpers.
var ErrUnavailable = errors.New("datastore unavailable")

// MongoRepository implements Repository using MongoDB.
type MongoRepository struct {
	coll *mongo.Collection
}

// NewMongoRepository is a pure constructor: it performs no I/O and never fails.
// Index creation is owned by EnsureIndexes.
func NewMongoRepository(coll *mongo.Collection) *MongoRepository {
	return &MongoRepository{coll: coll}
}

// EnsureIndexes creates the unique index on the normalized users.email field.
// It is called at boot (fatal in cmd/server, best-effort in cmd/devserver).
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	_, err := db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("auth: failed to create email index: %w", err)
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

func (r *MongoRepository) CreateUser(ctx context.Context, user *User) error {
	user.Email = NormalizeEmail(user.Email)
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now

	result, err := r.coll.InsertOne(ctx, user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrDuplicateEmail
		}
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("auth: insert user: %w", err)
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		user.ID = oid
	}

	return nil
}

func (r *MongoRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.coll.FindOne(ctx, bson.M{"email": NormalizeEmail(email)}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound
		}
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("auth: find user by email: %w", err)
	}
	return &user, nil
}

func (r *MongoRepository) GetUserByID(ctx context.Context, id string) (*User, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	var user User
	err = r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound
		}
		if asUnavailable(err) {
			return nil, ErrUnavailable
		}
		return nil, fmt.Errorf("auth: find user by id: %w", err)
	}
	return &user, nil
}

func (r *MongoRepository) DeleteUser(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ErrUserNotFound
	}

	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("auth: delete user: %w", err)
	}
	if result.DeletedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *MongoRepository) UpdateRefreshToken(ctx context.Context, userID string, hash string, exp time.Time) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return ErrUserNotFound
	}

	result, err := r.coll.UpdateByID(ctx, oid, bson.M{
		"$set": bson.M{
			"refresh_token_hash": hash,
			"refresh_token_exp":  exp.UTC(),
			"updated_at":         time.Now().UTC(),
		},
	})
	if err != nil {
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("auth: update refresh token: %w", err)
	}
	if result.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *MongoRepository) RotateRefreshToken(ctx context.Context, userID string, oldHash, newHash string, exp time.Time) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return ErrUserNotFound
	}

	result, err := r.coll.UpdateOne(ctx, bson.M{
		"_id":                oid,
		"refresh_token_hash": oldHash,
		"refresh_token_exp":  bson.M{"$gt": time.Now().UTC()},
	}, bson.M{
		"$set": bson.M{
			"refresh_token_hash": newHash,
			"refresh_token_exp":  exp.UTC(),
			"updated_at":         time.Now().UTC(),
		},
	})
	if err != nil {
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("auth: rotate refresh token: %w", err)
	}
	if result.MatchedCount == 0 {
		return ErrRefreshTokenRotated
	}
	return nil
}

func (r *MongoRepository) ClearRefreshToken(ctx context.Context, userID string) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return ErrUserNotFound
	}

	result, err := r.coll.UpdateByID(ctx, oid, bson.M{
		"$set": bson.M{
			"updated_at": time.Now().UTC(),
		},
		"$unset": bson.M{
			"refresh_token_hash": "",
			"refresh_token_exp":  "",
		},
	})
	if err != nil {
		if asUnavailable(err) {
			return ErrUnavailable
		}
		return fmt.Errorf("auth: clear refresh token: %w", err)
	}
	if result.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}
