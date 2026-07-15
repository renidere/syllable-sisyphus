package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"syllable/api/internal/analysis"
	"syllable/api/internal/app"
)

// mountTestRoutes registers devserver-only helpers under /api/test/*. These MUST
// NOT be reachable in production binaries — cmd/server / cmd/worker never pass
// Options{EnableTestRoutes: true}.
func mountTestRoutes(r chi.Router, d *app.Deps) {
	q := analysis.NewQueue(d.Redis)

	// enqueue-sample pushes one synthetic job onto jobs:audio so the
	// API→queue→Python-worker round-trip can be exercised without a real upload.
	r.Post("/api/test/enqueue-sample", func(w http.ResponseWriter, req *http.Request) {
		attemptID := fmt.Sprintf("sample-%d", time.Now().UnixNano())
		job := analysis.Job{
			AttemptID:    attemptID,
			ExerciseID:   "rl_001",
			AudioPath:    "data/recordings/sample.webm",
			ExpectedText: "ра ла ра ла ра ла",
			Stage:        "preprocess",
			TargetSounds: []string{"р", "л"},
		}
		id, err := q.EnqueueAnalysis(req.Context(), job)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"enqueued":   true,
			"stream":     analysis.StreamAudio,
			"stream_id":  id,
			"attempt_id": attemptID,
		})
	})
}
