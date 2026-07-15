// Package models holds the shared domain types (exercise, attempt, session,
// analysis result). They mirror the JSON contracts documented in
// docs/exercise-format.md and docs/data-model.md. No behaviour lives here.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Exercise is a single training unit. Exercises are DATA, not code — the corpus
// lives under data/exercises/*.json and is loaded into the exercises table.
type Exercise struct {
	ID              string           `json:"id"`
	Type            string           `json:"type"`
	Title           string           `json:"title"`
	TargetText      string           `json:"target_text"`
	TargetSounds    []string         `json:"target_sounds"`
	Level           int              `json:"level"`
	Targets         []ExerciseTarget `json:"targets,omitempty"`
	SuccessCriteria *SuccessCriteria `json:"success_criteria,omitempty"`
}

// ExerciseTarget is one token the exercise drills, with its focus sound and
// position (mirrors docs/exercise-format.md).
type ExerciseTarget struct {
	Token    string `json:"token"`
	Sound    string `json:"sound"`
	Position string `json:"position"`
}

// SuccessCriteria is the manual-rating pass bar for an exercise: at least
// MinClear clear verdicts out of Total attempts.
type SuccessCriteria struct {
	MinClear int `json:"min_clear"`
	Total    int `json:"total"`
}

// Session is one training sitting for a user.
type Session struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	PlanDay    int        `json:"plan_day"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	TotalScore *int       `json:"total_score,omitempty"`
}

// Attempt is one recorded try at an exercise, persisted as a MongoDB document and
// scoped to the authenticated user. RecordingPath is a server-only filesystem path
// and is NEVER serialized to the client (json:"-"); handlers map to a DTO. Rating
// is the manual self-verdict ("clear"|"weak"|"repeat"), empty until the user rates.
type Attempt struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        bson.ObjectID `bson:"user_id" json:"-"`
	ExerciseID    string        `bson:"exercise_id" json:"exercise_id"`
	RecordingPath string        `bson:"recording_path" json:"-"`
	Rating        string        `bson:"rating" json:"rating"`
	CreatedAt     time.Time     `bson:"created_at" json:"created_at"`
}

// AnalysisResult is the structured report the audio workers produce and the ONLY
// thing the LLM coach ever sees — never raw audio. Shape mirrors
// docs/exercise-format.md; fields fill in as the pipeline grows.
type AnalysisResult struct {
	AttemptID    string         `json:"attempt_id"`
	ValidAudio   bool           `json:"valid_audio"`
	Transcript   string         `json:"transcript,omitempty"`
	TargetScores map[string]any `json:"target_scores,omitempty"`
	Issues       []any          `json:"issues,omitempty"`
	Decision     string         `json:"decision,omitempty"` // pass | repeat | fail | unrated
}
