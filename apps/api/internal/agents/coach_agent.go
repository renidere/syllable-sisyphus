package agents

import (
	"context"
	"encoding/json"
	"fmt"

	"syllable/api/internal/llm"
	"syllable/api/internal/models"
)

// Coach turns a structured AnalysisResult into short human feedback via the LLM.
// It NEVER sees raw audio — only the report. Iteration 1 wires the call shape; the
// feedback formatting and repair-retry mature later.
type Coach struct {
	client llm.Client
}

// NewCoach builds a Coach over the given LLM client (emulator or chain).
func NewCoach(client llm.Client) *Coach { return &Coach{client: client} }

// Feedback marshals the report to JSON and asks the LLM to explain it under the
// server-built guardrail prompt.
func (c *Coach) Feedback(ctx context.Context, report models.AnalysisResult) (string, error) {
	payload, err := json.Marshal(report)
	if err != nil {
		return "", fmt.Errorf("marshal report: %w", err)
	}
	res, err := c.client.Complete(ctx, llm.Request{
		System: BuildCoachSystemPrompt(),
		User:   string(payload),
	})
	if err != nil {
		return "", err
	}
	return res.Text, nil
}
