// Command worker is the Go-side background worker entry point. It will run the
// LLM-backed agents that react to completed audio analysis (coach explanations,
// curriculum decisions) off the queue. Iteration 1 is a stub: it connects and
// idles so the deployment shape exists. Audio analysis itself runs in the Python
// workers under workers/, not here.
package main

import (
	"context"
	"log/slog"
	"os"

	"syllable/api/internal/app"
)

func main() {
	ctx := context.Background()

	deps, err := app.New(ctx)
	if err != nil {
		slog.Error("startup", "err", err)
		os.Exit(1)
	}
	defer deps.Close()

	slog.Info("go worker: no consumers wired yet (iteration 1 stub); exiting")
}
