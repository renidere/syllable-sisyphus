package llm

import (
	"context"
	"errors"
	"testing"
)

func TestEmulatorReturnsCannedText(t *testing.T) {
	e := NewEmulator()
	res, err := e.Complete(context.Background(), Request{System: "sys", User: `{"decision":"repeat"}`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text == "" {
		t.Fatal("expected canned text, got empty")
	}
	if res.Provider != "emulator" {
		t.Fatalf("provider = %q, want emulator", res.Provider)
	}
}

func TestEmulatorMarkersAndValidation(t *testing.T) {
	e := NewEmulator()
	cases := []struct {
		name string
		user string
		want error
	}{
		{"empty", "", ErrInvalidInput},
		{"fail", "report __emu_fail__", ErrTransient},
		{"blocked", "report __emu_blocked__", ErrContentBlocked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := e.Complete(context.Background(), Request{User: tc.user}); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestChainFallsBackToEmulator(t *testing.T) {
	// Ollama stub always returns ErrProviderNotConfigured -> chain falls through.
	chain := NewChain(NewOllama("", ""), NewEmulator())
	res, err := chain.Complete(context.Background(), Request{User: "report"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Provider != "emulator" {
		t.Fatalf("provider = %q, want emulator (fallback)", res.Provider)
	}
}
