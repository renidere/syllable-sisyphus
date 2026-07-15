# syllable-sisyphus

An adaptive **diction trainer** — a local-first web app that helps you stop
"eating" the Russian sounds `р/л`, `т/д`, `с/з`, `ш/ж/ч/щ` (especially word-final
consonants and clusters) and carry clean articulation into everyday speech.

The core architectural rule: **the LLM never judges audio directly.**

```
raw audio → DSP / VAD / ASR / forced-alignment / features → structured JSON → LLM
```

Audio is analyzed by dedicated signal/ASR/alignment workers; the LLM (coach /
curriculum) only receives a structured report and turns it into feedback, the next
exercise, and mini-game decisions.

> **Status: iteration 1 — skeleton + documentation.** The full service topology is
> scaffolded and runs locally, but there is no feature logic yet. See
> [docs/plans/](./docs/plans/) for what lands next.

## Stack

| Tier      | Tech                                         |
| --------- | -------------------------------------------- |
| Web       | SvelteKit + TypeScript + Web Audio           |
| API       | Go (orchestrator: sessions, attempts, agents)|
| Workers   | Python (ffmpeg / VAD / ASR / MFA / scoring)  |
| Queue     | Redis Streams (Dragonfly) — Go↔Python seam   |
| Storage   | MongoDB + local filesystem (`data/`)         |
| LLM       | Local Ollama, with an in-process emulator    |

## Quick start

```sh
cp .env.example .env
make up      # mongo + dragonfly
make dev     # API :3000 + web :5173 + Python workers
curl localhost:3000/api/health
```

## Where things live

Start with **[CLAUDE.md](./CLAUDE.md)** — it routes to the `docs/` set (the source
of truth): [architecture](./docs/architecture.md),
[audio pipeline](./docs/audio-pipeline.md), [scoring](./docs/scoring.md),
[exercise format](./docs/exercise-format.md), [LLM agents](./docs/llm-agents.md),
[data model](./docs/data-model.md), [API](./docs/api.md),
[tech debt](./docs/tech-debt.md), [edge cases](./docs/edge-cases.md),
[techstack & commands](./docs/techstack.md).
