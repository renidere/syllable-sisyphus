package auth

import (
	"context"
	"time"
)

// Repository defines the data-access interface for user documents.
type Repository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	DeleteUser(ctx context.Context, id string) error
	UpdateRefreshToken(ctx context.Context, userID string, hash string, exp time.Time) error
	RotateRefreshToken(ctx context.Context, userID string, oldHash, newHash string, exp time.Time) error
	ClearRefreshToken(ctx context.Context, userID string) error
}
