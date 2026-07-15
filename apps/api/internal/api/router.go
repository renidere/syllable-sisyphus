// Package api holds the HTTP transport: the chi router and thin handlers that
// delegate to the domain packages. Handlers stay thin — logic lives in
// internal/{analysis,agents,games,storage}, never here.
package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"syllable/api/internal/analysis"
	"syllable/api/internal/app"
	"syllable/api/internal/attempts"
	"syllable/api/internal/auth"
	"syllable/api/internal/exercises"
	"syllable/api/internal/storage"
)

// Options toggles route sets that must not ship in production binaries.
type Options struct {
	// EnableTestRoutes mounts devserver-only helpers under /api/test/*.
	// cmd/server and cmd/worker MUST leave this false.
	EnableTestRoutes bool
}

// RouterDeps carries the domain services the routes delegate to. Assembled by
// Bootstrap so the wiring lives in one place.
type RouterDeps struct {
	Auth      *auth.Service
	Exercises *exercises.Loader
	Attempts  *attempts.Service
}

// NewRouter builds the HTTP handler. Business routes are always mounted; the
// devserver additionally opts into test routes.
func NewRouter(d *app.Deps, rd RouterDeps, opts Options) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	origins := splitOrigins(d.Cfg.CORSOrigins)
	// Browsers reject Access-Control-Allow-Credentials:true alongside a "*" origin,
	// so only advertise credentials when explicit origins are configured.
	allowCredentials := !(len(origins) == 1 && origins[0] == "*")
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: allowCredentials,
	}))

	r.Get("/api/health", handleHealth(d))

	r.Post("/api/auth/register", handleRegister(rd.Auth))
	r.Post("/api/auth/login", handleLogin(rd.Auth))
	r.Post("/api/auth/refresh", handleRefresh(rd.Auth))
	r.Post("/api/auth/logout", handleLogout(rd.Auth))
	r.Get("/api/auth/me", handleMe(rd.Auth))

	// Exercise corpus is read-only and public.
	r.Get("/api/exercises", handleListExercises(rd.Exercises))
	r.Get("/api/exercises/{id}", handleGetExercise(rd.Exercises))

	// Protected attempt routes: a group so each path is mounted with its exact
	// full path behind RequireAuth (no subroute prefix rewriting).
	r.Group(func(pr chi.Router) {
		pr.Use(RequireAuth(d.Cfg.JWTSecret))
		pr.Post("/api/attempts", handleCreateAttempt(rd.Attempts))
		pr.Patch("/api/attempts/{id}/rating", handleRateAttempt(rd.Attempts))
		pr.Get("/api/progress", handleProgress(rd.Attempts))
	})

	if opts.EnableTestRoutes {
		mountTestRoutes(r, d)
	}
	return r
}

// Bootstrap wires the domain services from shared deps and returns the HTTP
// handler. Both cmd/devserver and cmd/server call it so the wiring lives in one
// place and can't drift between the two entry points. The exercises loader is
// constructed by cmd/* (which own its fatal-in-prod policy) and passed in.
func Bootstrap(d *app.Deps, exercisesLoader *exercises.Loader, opts Options) http.Handler {
	repo := auth.NewMongoRepository(d.DB.Collection(storage.CollectionUsers))
	authSvc := auth.NewService(repo, d.Cfg.JWTSecret, d.Cfg.JWTAccessTTL, d.Cfg.JWTRefreshTTL)

	attemptRepo := attempts.NewMongoRepository(d.DB.Collection(storage.CollectionAttempts))
	attemptSvc := attempts.NewService(attemptRepo, exercisesLoader, analysis.NewQueue(d.Redis), d.Cfg.RecordingsDir)

	rd := RouterDeps{Auth: authSvc, Exercises: exercisesLoader, Attempts: attemptSvc}
	return NewRouter(d, rd, opts)
}

func splitOrigins(s string) []string {
	if strings.TrimSpace(s) == "" {
		return []string{"*"}
	}
	out := []string{}
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
