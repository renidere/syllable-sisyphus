# CLAUDE.md

Write all documentation, code, comments, and commit messages in **English**.

## Local run (read this first)

> Everything is **local-first**. There is no cloud dependency.

```sh
cp .env.example .env
make up      # mongo + dragonfly (docker compose)
make dev     # API :3000 + web :5173 + Python workers
```

`GET /api/health` must return `{"status":"ok"}` (it pings Mongo + Redis). If it
returns `degraded`, your infra is down — run `make up`. Voice recordings are
privacy-sensitive: they live under `data/recordings/` (git-ignored) and never leave
the machine. See the [`local-dev`](./.claude/skills/local-dev/SKILL.md) skill.
`make test` is the fast unit suite (no Docker); `make test-integration` and the
Playwright E2E suite ([`run-e2e`](./.claude/skills/run-e2e/SKILL.md)) need Docker.

## What this is

An adaptive **diction trainer**: a 30-day web app that helps a Russian speaker stop
"eating" the sounds `р/л`, `т/д`, `с/з`, `ш/ж/ч/щ` (especially word-final consonants
and clusters) and carry clean articulation into everyday speech.

Monorepo: **`apps/web`** (SvelteKit + Web Audio), **`apps/api`** (Go orchestrator),
**`workers/`** (Python audio analysis), glued by a **Redis Streams** job queue,
backed by **MongoDB** + the local filesystem, advised by a **local LLM** (Ollama,
with an in-process emulator).

> **Status: MVP-1 training loop shipped.** The first end-to-end vertical slice is live:
> auth pages (register/login + transparent refresh), a real Web Audio recorder
> (`lib/audio/recorder.ts` is no longer a stub), and the exercise → attempt → self-rate
> → dashboard-progress loop over owner-scoped `/api/attempts` + `/api/progress` and a
> JSON-served exercise corpus. Still stubs/non-goals: real DSP/ASR/alignment, live LLM
> calls, the worker-result loop (`analysis_status`), sessions/curriculum, mini-game
> gameplay. See [docs/api.md](./docs/api.md).

## The one rule that shapes everything

**The LLM never judges audio directly.**

```
raw audio → DSP / VAD / ASR / forced-alignment / features → structured JSON → LLM
```

Audio is analyzed by the Python workers; the LLM (Coach/Curriculum) only ever
receives a structured report and turns it into feedback and next-step decisions.

## Read these first

The `docs/` set is the source of truth — keep depth there, not in this file.

- [docs/architecture.md](./docs/architecture.md) — repo shape, service map, call-flow traces, the core rule.
- [docs/audio-pipeline.md](./docs/audio-pipeline.md) — analysis stages + the Go↔Python job-envelope contract.
- [docs/scoring.md](./docs/scoring.md) — the metric philosophy (`засчитано/сомнительно/повторить`, not fake %).
- [docs/exercise-format.md](./docs/exercise-format.md) — Exercise/Attempt/AnalysisResult/poem/game JSON schemas.
- [docs/design-system.md](./docs/design-system.md) — web design tokens + component contracts.
- [docs/llm-agents.md](./docs/llm-agents.md) — the agent roster, the `llm.Client` abstraction, the prompt guardrail.
- [docs/data-model.md](./docs/data-model.md) — the MongoDB collections.
- [docs/adr/0001-mongodb.md](./docs/adr/0001-mongodb.md) — ADR: why MongoDB, not Postgres (rationale + accepted risks).
- [docs/api.md](./docs/api.md) — the HTTP + WebSocket contract.
- [docs/tech-debt.md](./docs/tech-debt.md) — the tech-debt register (**read before changing anything**).
- [docs/edge-cases.md](./docs/edge-cases.md) — the landmines (ASR, alignment, mic, privacy).
- [docs/techstack.md](./docs/techstack.md) — versions + the full command reference.
- [docs/plans/](./docs/plans/) — one dated plan per task; template in `_template.md`.
- [docs/agent-brief.md](./docs/agent-brief.md) — **executor quick-start**: how to run a plan here (read this if you're executing one).

## Conventions you must follow

- **Thin handlers.** An HTTP handler in `apps/api/internal/api/` parses the request
  and delegates to a domain package (`analysis`, `agents`, `games`, `storage`);
  logic does not live in the handler.
- **Raw audio never goes to the LLM.** Only `models.AnalysisResult` (structured
  JSON) reaches an agent. See [docs/llm-agents.md](./docs/llm-agents.md).
- **Exercises are DATA, not code.** The corpus lives under `data/exercises/*.json`
  ([docs/exercise-format.md](./docs/exercise-format.md)); add content there, not in Go.
- **LLM access goes through `internal/llm`.** Use the `Client` interface + typed
  sentinels; build system prompts server-side in `internal/agents/prompts.go`.
- **Devserver-only routes** (`/api/test/*`) must never ship — only `cmd/devserver`
  passes `Options{EnableTestRoutes: true}`; `cmd/server`/`cmd/worker` never do.
- **Never show a fake precise score** (e.g. "73.4%"). Use the coarse verdicts in
  [docs/scoring.md](./docs/scoring.md).
- **Save plans to a file.** Write every plan from `docs/plans/_template.md` into
  `docs/plans/YYYY-MM-DD-<slug>.md` (`### Task N` + `- [ ]` + a **gate** per task) so
  `/plan-execute` can run it; move finished plans to `docs/plans/completed/`.

## Top gotchas (full list in edge-cases.md)

1. **ASR can be right on bad diction** (and wrong on good) — never make ASR the sole
   judge. [edge-cases.md](./docs/edge-cases.md)
2. **Forced alignment drifts** on noisy/short clips — treat timings as hints.
3. **Bad mic poisons scoring** — gate on recording quality before scoring diction.
4. **Voice data is sensitive** — local-only, deletable, no cloud by default.

## Project skills (`.claude/skills/`)

- **`local-dev`** — `setup`/`up`/`down`/`dev`/`build`/`test` for the monorepo.

## Workflow

- One dated plan per task under `docs/plans/`; the set is the source of truth for
  active and completed work. Fix problems you touch (lint, tests, stale docs) in the
  same change.
