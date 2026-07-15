package api

import (
	"encoding/json"
	"net/http"

	"syllable/api/internal/app"
)

// handleHealth reports liveness and pings MongoDB + Redis. Returns 503 if either
// dependency is unreachable so `make up` problems surface immediately.
func handleHealth(d *app.Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{"status": "ok"}
		code := http.StatusOK
		if err := d.Ping(r.Context()); err != nil {
			body["status"] = "degraded"
			body["error"] = err.Error()
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, body)
	}
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
