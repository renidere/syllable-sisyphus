# LLM agents

The advisory layer. It sits **after** the audio pipeline and consumes only
structured JSON — never audio. Code: `apps/api/internal/agents` (the advisors) +
`apps/api/internal/llm` (the gateway).

## The roster

Most "agents" are plain algorithms; only the last two are LLM-backed.

| Agent               | Kind      | Input → Output                                            |
| ------------------- | --------- | -------------------------------------------------------- |
| `AudioQualityAgent` | algorithm | metrics → usable? warnings (the recording-quality gate)  |
| `ASRAgent`          | algorithm | audio → transcript, word matches vs expected             |
| `AlignmentAgent`    | algorithm | text + audio → word/phone timecodes                      |
| `PhonemeScoreAgent` | heuristic | alignment + features → per-sound verdicts + issues       |
| `EndingAgent`       | heuristic | catches eaten word-final consonants                      |
| `ProsodyAgent`      | algorithm | tempo, pauses, phrase length                             |
| `SessionAgent`      | rules     | plans a day's exercise sequence                          |
| **`CoachAgent`**    | **LLM**   | AnalysisResult (JSON) → short human feedback             |
| **`CurriculumAgent`** | **LLM+rules** | progress → what to train next                      |

Iteration 1 ships `CoachAgent` / `CurriculumAgent` as typed stubs plus the full LLM
gateway; the algorithmic agents live in the Python workers as they get built.

## The LLM gateway (`internal/llm`)

Mirrors the studio backend's `promptenhancer`. Provider-agnostic, so agents don't
care whether a real model or the emulator answered.

```go
type Client interface {
    ID() string
    Complete(ctx context.Context, req Request) (Result, error)
}
```

- **Typed sentinels** classify every failure: `ErrTransient`, `ErrTimeout`,
  `ErrProviderAccount`, `ErrProviderNotConfigured` (all fall through in a chain) vs
  `ErrInvalidInput`, `ErrContentBlocked` (terminal). See `internal/llm/client.go`.
- **`Emulator`** (`emulator.go`) — deterministic, offline; returns canned coach text.
  Marker strings drive test failure paths (`__emu_fail__`, `__emu_blocked__`). This is
  the default (`LLM_EMULATOR=true`), so dev/tests need no model.
- **`Ollama`** (`ollama.go`) — thin OpenAI-compatible client (`{base}/chat/completions`).
  Iteration-1 stub: returns `ErrProviderNotConfigured` until wired.
- **`Chain`** (`chain.go`) — fallback: tries clients left to right, stops on terminal
  errors. `llm.New(cfg)` returns the emulator when `LLM_EMULATOR=true`, else Ollama
  with the emulator as a safety net.

## Prompt guardrail (server-side)

System prompts are built in `agents/prompts.go`, never taken from the client, so the
policy can't be weakened. `BuildCoachSystemPrompt` enforces:

- Base every statement strictly on the report; invent nothing.
- Lead with what went well, then the single most important fix.
- Name the specific word + sound and give one small drill.
- 2–4 short sentences; **no numeric scores** ([scoring.md](./scoring.md)).

`CoachAgent.Feedback(report)` marshals the `AnalysisResult` to JSON as the user
message and calls the client under this system prompt. A repair-retry on malformed
output (as in studio) is planned for when real generation is wired.
