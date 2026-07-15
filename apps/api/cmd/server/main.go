// Command server is the production HTTP entry point. Same routes as devserver but
// WITHOUT the devserver-only test routes.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"syllable/api/internal/api"
	"syllable/api/internal/app"
	"syllable/api/internal/attempts"
	"syllable/api/internal/auth"
	"syllable/api/internal/exercises"
	"syllable/api/internal/storage"
)

func main() {
	ctx := context.Background()

	deps, err := app.New(ctx)
	if err != nil {
		slog.Error("startup", "err", err)
		os.Exit(1)
	}
	defer deps.Close()

	// Production must never run with the insecure local-dev JWT secret.
	if deps.Cfg.JWTSecret == "dev-insecure-change-me" {
		slog.Error("refusing to boot with the insecure default JWT_SECRET; set JWT_SECRET")
		os.Exit(1)
	}

	// Production must not boot against a dead dependency: fail fast on Mongo/Redis.
	if err := deps.Ping(ctx); err != nil {
		slog.Error("ping dependencies", "err", err)
		os.Exit(1)
	}

	if err := storage.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Error("ensure indexes", "err", err)
		os.Exit(1)
	}
	if err := auth.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Error("ensure auth indexes", "err", err)
		os.Exit(1)
	}
	if err := attempts.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Error("ensure attempts indexes", "err", err)
		os.Exit(1)
	}

	// Production must not silently serve an empty corpus: a malformed corpus is fatal.
	loader, err := exercises.NewLoader(deps.Cfg.ExercisesDir)
	if err != nil {
		slog.Error("load exercises", "err", err)
		os.Exit(1)
	}

	handler := api.Bootstrap(deps, loader, api.Options{EnableTestRoutes: false})
	addr := ":" + deps.Cfg.ServerPort
	slog.Info("server listening", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		slog.Error("http server", "err", err)
		os.Exit(1)
	}
}
