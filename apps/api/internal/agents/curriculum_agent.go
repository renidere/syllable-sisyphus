package agents

import "syllable/api/internal/llm"

// Curriculum decides what to train next from accumulated progress (which sounds
// lag, when to raise difficulty, when to run a control recording). It will be a
// rules+LLM hybrid — see docs/llm-agents.md. Iteration 1 is a typed stub.
type Curriculum struct {
	client llm.Client
}

// NewCurriculum builds a Curriculum over the given LLM client.
func NewCurriculum(client llm.Client) *Curriculum { return &Curriculum{client: client} }
