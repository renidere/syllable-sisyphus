package llm

import (
	"context"
	"strings"
)

// Emulator is a deterministic, offline Client. It returns canned coach-style text
// so agent code and tests run with no model. Marker strings in the user prompt
// drive failure paths for tests (mirrors studio's providersemu/llm.go).
type Emulator struct{}

// NewEmulator returns the offline emulator client.
func NewEmulator() *Emulator { return &Emulator{} }

func (e *Emulator) ID() string { return "emulator" }

func (e *Emulator) Complete(_ context.Context, req Request) (Result, error) {
	switch {
	case strings.TrimSpace(req.User) == "":
		return Result{}, ErrInvalidInput
	case strings.Contains(req.User, "__emu_fail__"):
		return Result{}, ErrTransient
	case strings.Contains(req.User, "__emu_blocked__"):
		return Result{}, ErrContentBlocked
	}
	return Result{Text: cannedCoachFeedback, Provider: e.ID(), Model: "emulator"}, nil
}

// cannedCoachFeedback is a plausible, report-grounded coach message. It never
// claims a precise percentage — matching the scoring philosophy in docs/scoring.md.
const cannedCoachFeedback = "Your vowels and overall tempo were the strongest part of this attempt. " +
	"The main thing to fix is the final consonant — it faded before the word ended. " +
	"Repeat the word slowly three times, holding the last sound a touch longer, then try the line again."
