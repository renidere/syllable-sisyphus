// Command devserver is the all-in-one local entry point: HTTP API + devserver-only
// test routes, sharing the docker-compose infra (mongo + dragonfly). It is NOT
// a production binary — test routes must never ship. Use cmd/server for prod.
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

	if err := storage.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Warn("ensure indexes failed (is mongo up? `make up`)", "err", err)
	}
	if err := auth.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Warn("ensure auth indexes failed (is mongo up? `make up`)", "err", err)
	}
	if err := attempts.EnsureIndexes(ctx, deps.DB); err != nil {
		slog.Warn("ensure attempts indexes failed (is mongo up? `make up`)", "err", err)
	}

	// Devserver tolerates a bad/missing corpus: warn and proceed with an empty loader.
	loader, err := exercises.NewLoader(deps.Cfg.ExercisesDir)
	if err != nil {
		slog.Warn("load exercises failed; serving empty corpus", "err", err)
		loader = &exercises.Loader{}
	}

	handler := api.Bootstrap(deps, loader, api.Options{EnableTestRoutes: true})
	addr := ":" + deps.Cfg.ServerPort
	slog.Info("devserver listening", "addr", addr, "test_routes", true)
	if err := http.ListenAndServe(addr, handler); err != nil {
		slog.Error("http server", "err", err)
		os.Exit(1)
	}
}
