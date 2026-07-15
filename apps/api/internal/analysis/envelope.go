package analysis

// Stream names and the consumer group form the Go↔Python seam. The full envelope
// contract is documented in docs/audio-pipeline.md — keep both in sync.
const (
	StreamAudio   = "jobs:audio"   // audio-preprocess worker
	StreamASR     = "jobs:asr"     // asr worker
	StreamAligner = "jobs:aligner" // forced-aligner worker
	StreamScorer  = "jobs:scorer"  // scorer worker
	ConsumerGroup = "workers"
)

// Job is the envelope enqueued for the audio workers. It is deliberately small
// and self-describing: a worker reads the audio at AudioPath, uses ExpectedText +
// TargetSounds to guide analysis, and writes a structured result keyed by
// AttemptID. The raw audio never travels through this envelope — only its path.
type Job struct {
	AttemptID    string   `json:"attempt_id"`
	ExerciseID   string   `json:"exercise_id"`
	AudioPath    string   `json:"audio_path"`
	ExpectedText string   `json:"expected_text"`
	Stage        string   `json:"stage"` // e.g. "preprocess" | "asr" | "align" | "score"
	TargetSounds []string `json:"target_sounds"`
}
