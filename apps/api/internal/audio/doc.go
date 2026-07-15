// Package audio holds server-side audio concerns that stay in Go: recording
// metadata, upload validation, and file paths under RECORDINGS_DIR. Heavy DSP /
// ASR / alignment is NOT here — it runs in the Python workers (see
// docs/audio-pipeline.md). Iteration 1 ships no logic.
package audio
