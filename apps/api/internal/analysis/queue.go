// Package analysis is the Go side of the audio-analysis seam: it enqueues jobs
// onto Redis Streams for the Python workers (docs/audio-pipeline.md) and will
// assemble their partial results into a single models.AnalysisResult. Iteration 1
// ships the enqueue path + the envelope contract only.
package analysis

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Queue publishes analysis jobs to Redis Streams.
type Queue struct {
	rdb *redis.Client
}

// NewQueue wraps a Redis client as the analysis producer.
func NewQueue(rdb *redis.Client) *Queue {
	return &Queue{rdb: rdb}
}

// EnqueueAnalysis publishes a job to the audio stream (XADD). The payload is a
// single JSON "data" field so workers decode one value. Returns the stream entry ID.
func (q *Queue) EnqueueAnalysis(ctx context.Context, job Job) (string, error) {
	payload, err := json.Marshal(job)
	if err != nil {
		return "", fmt.Errorf("marshal job: %w", err)
	}
	id, err := q.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: StreamAudio,
		Values: map[string]any{"data": payload},
	}).Result()
	if err != nil {
		return "", fmt.Errorf("xadd %s: %w", StreamAudio, err)
	}
	return id, nil
}
