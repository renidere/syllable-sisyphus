package llm

import (
	"context"
	"errors"

	"syllable/api/pkg/config"
)

// Chain tries clients in order, falling through on retryable / not-configured /
// account / timeout errors and stopping immediately on terminal ones (invalid
// input, content blocked). Mirrors the studio promptenhancer chain.
type Chain struct {
	clients []Client
}

// NewChain builds a fallback chain from the given clients, tried left to right.
func NewChain(clients ...Client) *Chain { return &Chain{clients: clients} }

func (c *Chain) ID() string { return "chain" }

func (c *Chain) Complete(ctx context.Context, req Request) (Result, error) {
	var last error
	for _, cl := range c.clients {
		res, err := cl.Complete(ctx, req)
		if err == nil {
			return res, nil
		}
		last = err
		if isTerminal(err) {
			return Result{}, err
		}
	}
	if last == nil {
		last = ErrEmptyResponse
	}
	return Result{}, last
}

func isTerminal(err error) bool {
	return errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrContentBlocked)
}

// New builds the default Client from config: the deterministic emulator when
// LLM_EMULATOR is set (dev/tests), otherwise the Ollama client with the emulator
// as a last-resort fallback so the app degrades instead of failing.
func New(cfg config.Config) Client {
	if cfg.LLMEmulator {
		return NewEmulator()
	}
	return NewChain(NewOllama(cfg.LLMBaseURL, cfg.LLMModel), NewEmulator())
}
