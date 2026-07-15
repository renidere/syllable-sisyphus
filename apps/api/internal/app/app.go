// Package app wires the shared runtime dependencies (config, MongoDB client, Redis
// client) used by every entry point in cmd/*. Connections are lazy — New only
// prepares the clients and does not Ping; liveness is checked via Ping. Handlers
// and workers receive *Deps.
package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"syllable/api/pkg/config"
)

// Deps holds process-wide dependencies shared across HTTP handlers and workers.
type Deps struct {
	Cfg   config.Config
	Mongo *mongo.Client
	DB    *mongo.Database
	Redis *redis.Client
}

// New loads config and prepares the MongoDB client + Redis client. The caller
// owns Close. Connections are lazy: New does no network I/O (no Ping) — liveness
// is verified separately in Ping. A short server-selection timeout keeps health
// and auth failing fast instead of hanging when Mongo is unreachable.
func New(ctx context.Context) (*Deps, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	client, err := mongo.Connect(options.Client().
		ApplyURI(cfg.MongoURI).
		SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	return &Deps{
		Cfg:   cfg,
		Mongo: client,
		DB:    client.Database(cfg.MongoDB),
		Redis: redis.NewClient(opt),
	}, nil
}

// Close disconnects the MongoDB client and closes the Redis client.
func (d *Deps) Close() {
	if d.Mongo != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = d.Mongo.Disconnect(ctx)
	}
	if d.Redis != nil {
		_ = d.Redis.Close()
	}
}

// Ping verifies MongoDB and Redis are reachable. Used by the health check.
func (d *Deps) Ping(ctx context.Context) error {
	if d.Mongo == nil || d.Redis == nil {
		return errors.New("app: dependencies not initialized")
	}
	if err := d.Mongo.Ping(ctx, nil); err != nil {
		return fmt.Errorf("mongo: %w", err)
	}
	if err := d.Redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	return nil
}
