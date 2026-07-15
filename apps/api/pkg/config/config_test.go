package config

import (
	"os"
	"testing"
	"time"
)

// TestLoadDefaults proves a fresh clone with no .env boots with sane defaults for
// the Mongo, JWT, Redis, and CORS settings.
func TestLoadDefaults(t *testing.T) {
	// Unset every key Load reads so only envDefaults apply. Restore afterwards so
	// this test does not leak into others.
	for _, k := range []string{
		"SERVER_PORT", "CORS_ORIGINS",
		"MONGO_URI", "MONGO_DB", "REDIS_URL",
		"JWT_SECRET", "JWT_ACCESS_TTL", "JWT_REFRESH_TTL",
	} {
		if old, ok := os.LookupEnv(k); ok {
			t.Cleanup(func() { _ = os.Setenv(k, old) })
			_ = os.Unsetenv(k)
		}
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	checks := []struct {
		name string
		got  any
		want any
	}{
		{"MongoURI", cfg.MongoURI, "mongodb://localhost:27018"},
		{"MongoDB", cfg.MongoDB, "syllable"},
		{"RedisURL", cfg.RedisURL, "redis://localhost:6379"},
		{"CORSOrigins", cfg.CORSOrigins, "http://localhost:5173"},
		{"JWTSecret", cfg.JWTSecret, "dev-insecure-change-me"},
		{"JWTAccessTTL", cfg.JWTAccessTTL, 15 * time.Minute},
		{"JWTRefreshTTL", cfg.JWTRefreshTTL, 168 * time.Hour},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}
