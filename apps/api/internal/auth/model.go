package auth

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// User represents a user document in the "users" collection. The email is stored
// normalized (see NormalizeEmail) and the secret fields are never serialized to JSON.
type User struct {
	ID               bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email            string        `bson:"email" json:"email"` // normalized
	PasswordHash     string        `bson:"password_hash" json:"-"`
	DisplayName      string        `bson:"display_name" json:"display_name"`
	RefreshTokenHash string        `bson:"refresh_token_hash,omitempty" json:"-"` // one active token
	RefreshTokenExp  time.Time     `bson:"refresh_token_exp,omitempty" json:"-"`
	CreatedAt        time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time     `bson:"updated_at" json:"updated_at"`
}
