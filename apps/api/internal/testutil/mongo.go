//go:build integration

// Package testutil provides helpers for integration tests that need a real
// MongoDB container via testcontainers-go. It is compiled only under the
// `integration` build tag, so the default `go test ./...` stays Docker-free.
package testutil

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// containerStartTimeout bounds container create/start independently of the
// caller's test context. A busy or cold Docker host can stall create/start for
// minutes; startup gets its own generous budget while the caller context still
// bounds the actual DB operations once the container is up.
const containerStartTimeout = 8 * time.Minute

var (
	sharedMongoOnce sync.Once
	sharedMongo     *MongoContainer
	sharedMongoErr  error
)

// MongoContainer wraps a testcontainers MongoDB instance and exposes its URI.
type MongoContainer struct {
	Container *mongodb.MongoDBContainer
	URI       string
}

// StartMongo launches a shared MongoDB 8 container for the current test binary
// and returns it. The container is created once per binary via sync.Once; use a
// fresh database name per test (see NewTestDatabase) for isolation.
func StartMongo(ctx context.Context, t *testing.T) *MongoContainer {
	t.Helper()
	sharedMongoOnce.Do(func() { startMongo(ctx) })
	if sharedMongoErr != nil {
		t.Fatalf("testutil: failed to start MongoDB container: %v", sharedMongoErr)
	}
	return sharedMongo
}

// StopSharedMongo terminates the shared MongoDB container started by StartMongo,
// if any. Call it from a package's TestMain after m.Run(): the container is
// shared per test binary via sync.Once, so without this it leaks for the whole
// run.
func StopSharedMongo() {
	if sharedMongo != nil {
		_ = testcontainers.TerminateContainer(sharedMongo.Container)
		sharedMongo = nil
	}
}

func startMongo(context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), containerStartTimeout)
	defer cancel()

	container, err := mongodb.Run(ctx, "mongo:8.0.16")
	if err != nil {
		sharedMongoErr = err
		return
	}

	uri, err := container.ConnectionString(ctx)
	if err != nil {
		sharedMongoErr = fmt.Errorf("get MongoDB connection string: %w", err)
		return
	}

	sharedMongo = &MongoContainer{
		Container: container,
		URI:       uri,
	}
}

var (
	nonAlphaNumeric = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	dbCounter       atomic.Int64
)

// NewTestDatabase returns a fresh MongoDB database with a name derived from the
// test name (sanitized: non-alphanumeric runs become "_") plus a monotonic
// counter, so subtests (whose names contain "/" and spaces) never collide. The
// database is dropped on test cleanup.
func NewTestDatabase(ctx context.Context, t *testing.T, client *mongo.Client) *mongo.Database {
	t.Helper()
	safe := nonAlphaNumeric.ReplaceAllString(t.Name(), "_")
	name := fmt.Sprintf("syllable_test_%s_%d", safe, dbCounter.Add(1))
	db := client.Database(name)
	t.Cleanup(func() { _ = db.Drop(ctx) })
	return db
}
