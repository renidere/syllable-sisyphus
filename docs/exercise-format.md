# Exercise format

Exercises are **data, not code**. The corpus lives under `data/exercises/*.json`
(`sounds/`, `poems/`, `games/`) and is loaded into the `exercises` table
([data-model.md](./data-model.md)). Adding content means adding JSON — never Go.

The Go mirrors of these shapes are in `apps/api/internal/models/models.go`.

## Exercise

A single training unit. Example: [`data/exercises/sounds/r_l.json`](../data/exercises/sounds/r_l.json).

```json
{
  "id": "rl_001",
  "type": "six_repeats",
  "title": "Р/Л: базовое различение",
  "level": 1,
  "target_text": "ра ла ра ла ра ла",
  "target_sounds": ["р", "л"],
  "targets": [
    { "token": "ра", "sound": "р", "position": "initial" },
    { "token": "ла", "sound": "л", "position": "initial" }
  ],
  "success_criteria": { "min_clear": 5, "total": 6 },
  "next": { "success": "rl_002", "fail": "rl_001_slow" }
}
```

- `type` — `six_repeats` | `word_tail` | `contrast_pair` | `poem_line` | …
- `level` — 1 isolated sound … 5 poem line … 8 free speech.
- `targets[].position` — `initial` | `middle` | `final` (final = the "eaten ending"
  concern).
- `success_criteria` / `next` — drive the mini-game engine ([games](#games)).

## Poem

A control text with per-line targets. Example:
[`data/exercises/poems/blok_noch.json`](../data/exercises/poems/blok_noch.json).
Poems are a **control range**, not the core drill — see [scoring.md](./scoring.md).

## Game

A mini-game definition (mechanic + pass/fail rules). Example:
[`data/exercises/games/six_of_six.json`](../data/exercises/games/six_of_six.json).
The `6 из 6` mechanic (advance at 5/6) is the base loop.

## Attempt

One recorded try, created on upload. Stored in the `attempts` table.

```json
{
  "id": "attempt_123",
  "exercise_id": "rl_001",
  "recording_path": "data/recordings/attempt_123.webm",
  "duration_ms": 4200,
  "created_at": "2026-07-15T12:00:00Z",
  "analysis_status": "queued"
}
```

## AnalysisResult

The structured report the workers produce and the **only** thing the LLM Coach ever
sees ([llm-agents.md](./llm-agents.md)). Written to `data/analysis/<attempt_id>.json`.

```json
{
  "attempt_id": "attempt_123",
  "valid_audio": true,
  "transcript": "ра ла ра ла",
  "target_scores": { "р": 0.76, "л": 0.82 },
  "issues": [
    { "type": "r_l_blur", "segment": "ра ла", "severity": 0.32,
      "hint": "Сделай различие между р и л более явным." }
  ],
  "decision": "pass"
}
```

- `decision` — `pass` | `repeat` | `fail` | `unrated`, mapping to the coarse verdicts
  in [scoring.md](./scoring.md).
- `valid_audio: false` forces `decision: "unrated"` (the recording-quality gate).
