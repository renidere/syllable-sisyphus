// Package config loads process configuration from the environment. Every key has
// a default that works against the local docker-compose stack, so a fresh clone
// runs with no .env. Mirrors the studio backend's env-struct approach.
package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	ServerPort  string `env:"SERVER_PORT" envDefault:"3000"`
	CORSOrigins string `env:"CORS_ORIGINS" envDefault:"http://localhost:5173"`

	MongoURI string `env:"MONGO_URI" envDefault:"mongodb://localhost:27018"`
	MongoDB  string `env:"MONGO_DB" envDefault:"syllable"`
	RedisURL string `env:"REDIS_URL" envDefault:"redis://localhost:6379"`

	// JWTSecret signs access tokens. The default is intentionally insecure so a
	// fresh clone boots without a .env; cmd/server refuses to start with it.
	JWTSecret     string        `env:"JWT_SECRET" envDefault:"dev-insecure-change-me"`
	JWTAccessTTL  time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
	JWTRefreshTTL time.Duration `env:"JWT_REFRESH_TTL" envDefault:"168h"`

	// Runtime-data dirs are repo-root-relative: entry points run `go run ./cmd/...`
	// from apps/api, so ../../ resolves to the repo root data/ that the root
	// .gitignore covers. Writing to apps/api/data/recordings would be a privacy bug.
	RecordingsDir string `env:"RECORDINGS_DIR" envDefault:"../../data/recordings"`
	AnalysisDir   string `env:"ANALYSIS_DIR" envDefault:"../../data/analysis"`
	ExercisesDir  string `env:"EXERCISES_DIR" envDefault:"../../data/exercises"`

	// LLMEmulator uses the in-process deterministic emulator instead of a live
	// model — the default so nothing external is required for dev/tests.
	LLMEmulator bool   `env:"LLM_EMULATOR" envDefault:"true"`
	LLMBaseURL  string `env:"LLM_BASE_URL" envDefault:"http://localhost:11434/v1"`
	LLMModel    string `env:"LLM_MODEL" envDefault:"qwen2.5:7b-instruct"`
}

// Load reads the config from the environment, applying defaults.
func Load() (Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return Config{}, err
	}
	return c, nil
}
