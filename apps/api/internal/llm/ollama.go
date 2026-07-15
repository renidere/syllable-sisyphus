package llm

import (
	"context"
	"net/http"
	"time"
)

// Ollama is a thin OpenAI-compatible chat client (Ollama serves
// {baseURL}/chat/completions). Iteration 1 is a stub: it holds config and would
// construct the request, but Complete returns ErrProviderNotConfigured until the
// call is wired — so the chain transparently falls back to the emulator.
type Ollama struct {
	baseURL string
	model   string
	hc      *http.Client
}

// NewOllama builds the client. baseURL should include the OpenAI-compat prefix
// (e.g. http://localhost:11434/v1).
func NewOllama(baseURL, model string) *Ollama {
	return &Ollama{baseURL: baseURL, model: model, hc: &http.Client{Timeout: 30 * time.Second}}
}

func (o *Ollama) ID() string { return "ollama" }

func (o *Ollama) Complete(_ context.Context, _ Request) (Result, error) {
	// TODO(iteration >=3): POST {baseURL}/chat/completions with
	// {model, messages:[{role:"system",...},{role:"user",...}]}, map HTTP status
	// to the sentinels (5xx/429->Transient, 4xx->InvalidInput, 401/402->Account),
	// and return the first choice's content.
	if o.baseURL == "" || o.model == "" {
		return Result{}, ErrProviderNotConfigured
	}
	return Result{}, ErrProviderNotConfigured
}
