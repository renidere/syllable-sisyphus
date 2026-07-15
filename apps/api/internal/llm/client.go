// Package llm is the synchronous LLM gateway for the Coach/Curriculum agents. It
// mirrors the studio backend's promptenhancer: a provider-agnostic Client with
// typed sentinel errors (retryable vs terminal vs not-configured), a fallback
// chain, a live Ollama client, and a deterministic emulator so agent code and
// tests never need a running model. The LLM only ever receives a structured
// report — never raw audio. See docs/llm-agents.md.
package llm

import (
	"context"
	"errors"
)

// Sentinel errors let callers (and the chain) classify a failure uniformly.
var (
	// ErrTransient is retryable (5xx, 429, network). The chain falls through.
	ErrTransient = errors.New("llm: transient error")
	// ErrInvalidInput is a terminal 4xx that will not succeed on retry.
	ErrInvalidInput = errors.New("llm: invalid input")
	// ErrProviderNotConfigured means the base URL / model is missing. Falls through.
	ErrProviderNotConfigured = errors.New("llm: provider not configured")
	// ErrTimeout is a request/context deadline exceeded. Falls through.
	ErrTimeout = errors.New("llm: timeout")
	// ErrProviderAccount is a billing/quota/auth failure. Falls through.
	ErrProviderAccount = errors.New("llm: provider account error")
	// ErrContentBlocked is provider-side moderation. Terminal.
	ErrContentBlocked = errors.New("llm: content blocked")
	// ErrEmptyResponse means the provider returned no usable text.
	ErrEmptyResponse = errors.New("llm: empty response")
)

// Request is a provider-agnostic completion call. System carries the server-built
// guardrail prompt; User carries the structured report (as JSON) or draft text.
type Request struct {
	System      string
	User        string
	Model       string // overrides the client default when non-empty
	Temperature float64
	MaxTokens   int
}

// Result is a provider-agnostic completion response.
type Result struct {
	Text         string
	Provider     string
	Model        string
	InputTokens  int
	OutputTokens int
}

// Client is one synchronous LLM transport (a provider) or a chain of them.
type Client interface {
	// ID identifies the provider ("ollama", "emulator", "chain").
	ID() string
	// Complete performs one synchronous completion, returning a sentinel-wrapped
	// error on failure so callers can classify retryable vs terminal.
	Complete(ctx context.Context, req Request) (Result, error)
}
