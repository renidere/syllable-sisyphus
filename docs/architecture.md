# Architecture

How `syllable-sisyphus` is put together. Pair with [techstack.md](./techstack.md)
(versions/commands), [audio-pipeline.md](./audio-pipeline.md) (the worker seam),
[data-model.md](./data-model.md) (schema), [api.md](./api.md) (request/response),
and [edge-cases.md](./edge-cases.md) (the landmines).

## The core rule

**The LLM never judges audio directly.** Everything downstream depends on this:

```
raw audio → DSP / VAD / ASR / forced-alignment / features → structured JSON → LLM
```

Audio is analyzed by dedicated Python workers into a `models.AnalysisResult`; only
that JSON reaches an agent. This keeps the system measurable, debuggable, and honest
(the LLM explains a report; it does not invent acoustic facts).

## Repository shape

```
apps/
  web/     SvelteKit + TS + Web Audio — recording, mini-games, live feedback, progress
             src/lib/{styles,components,mock}/ · preview routes /design-tokens /dashboard /exercise /result
  api/     Go orchestrator — HTTP/WS, sessions, attempts, queue, agents, storage
workers/   Python — the heavy audio analysis (consume the queue, write results)
  consumer.py            shared Redis Streams consume loop (run_worker)
  audio-preprocess/ asr/ aligner/ scorer/
data/
  exercises/  committed content corpus (sounds/ poems/ games/) — DATA, not code
  recordings/ raw attempt audio (git-ignored, privacy-sensitive)
  analysis/   worker JSON results (git-ignored)
docs/        this documentation set
.claude/skills/local-dev/   the dev-loop skill
docker-compose.yml · Makefile · .env.example
```

## Service map

```
apps/web  (SvelteKit + Web Audio)        data/ (local filesystem, git-ignored)
   │  HTTP /api/*  ·  WS /ws/live          ├─ recordings/  raw audio
   ▼                                       └─ analysis/    worker results
apps/api  (Go)                           data/exercises/ (committed content)
   ├─ internal/api/       HTTP + WS handlers (thin)
   ├─ internal/analysis/  enqueue jobs ─────────►  Dragonfly (Redis Streams)
   ├─ internal/agents/    Coach / Curriculum ───►  internal/llm ──► Ollama | emulator
   ├─ internal/audio/     upload metadata / validation
   ├─ internal/auth/      user model + Mongo user repository + auth service
   ├─ internal/games/     mini-game rules
   ├─ internal/storage/   Mongo collection names + EnsureIndexes hook
   └─ internal/models/    shared domain types
        │ Mongo driver                    workers/ (Python)  consume streams:
        ▼                                   jobs:audio  → audio-preprocess
   MongoDB                                  jobs:asr    → asr
   (users/exercises/sessions/               jobs:aligner→ aligner
    attempts/sound_progress)                jobs:scorer → scorer
```

## Layers (apps/api)

- **`cmd/`** — three entry points from the same code. `devserver` (all-in-one +
  `/api/test/*` routes), `server` (production HTTP, no test routes), `worker`
  (Go-side agent consumer; iteration-1 stub). `internal/app` wires shared deps
  (config, MongoDB client + database handle, Redis client) — connections are lazy
  (no Ping in `New`), so `worker` boots without requiring Mongo. `server` is fatal on
  a dead dependency; `devserver` boots anyway and serves `degraded`/503 until Mongo is
  reachable.
- **`internal/api`** — the chi router and **thin** handlers. Handlers parse the
  request and delegate; logic lives in the domain packages. Health pings both deps.
- **`internal/analysis`** — the Go side of the worker seam: the job envelope and the
  Redis Streams producer (`EnqueueAnalysis`). It will also assemble worker results.
- **`internal/agents`** + **`internal/llm`** — the LLM gateway. `llm.Client` is a
  provider-agnostic interface (Ollama / emulator / chain) with typed sentinels;
  `agents` builds the server-side prompts and calls the client with structured JSON.
- **`internal/storage`** — MongoDB collection-name constants + the `EnsureIndexes`
  hook + the repository interfaces (concrete Mongo queries land with the features that
  need them).
- **`internal/auth`** — the user model, the Mongo user repository (unique normalized
  `users.email` index via `EnsureIndexes`, infra failures mapped to
  `auth.ErrUnavailable`), and the auth service (register/login/refresh/logout/me over
  bcrypt + JWT). No `log.Fatalf`/`Must*` here — the exit policy lives in `cmd/*`.
- **`internal/games`, `internal/audio`, `internal/models`** — mini-game rules, audio
  upload/validation concerns, and shared types.

## Call-flow traces

These are the flows the app is built around. The auth flows and the attempt
upload/rating/progress training loop are live; session planning and the coach
feedback loop are still shapes to fill in.

**Auth register / refresh** (live today):

```
POST /api/auth/register { email, password, display_name? }
  → api.handleRegister
      → auth.Service.Register
          → NormalizeEmail + ValidateEmail + ValidatePasswordBytes (8..72, no trim)
          → pkgauth.HashPassword (bcrypt)
          → auth.MongoRepository.CreateUser   (unique email → ErrDuplicateEmail)
          → issue access (HS256 JWT) + opaque refresh; store the refresh HASH
  ← 201 { user, access_token, refresh_token }
     ErrEmailTaken → 409 · invalid input → 400 · Mongo unreachable → 503

POST /api/auth/refresh { access_token, refresh_token }
  → api.handleRefresh
      → auth.Service.Refresh
          → ParseAccessTokenUnverifiedExpiry (verify HS256 sig, ignore only exp)
          → GetUserByID + VerifyToken(refresh) against the stored hash
          → RotateRefreshToken (optimistic swap; a replayed old token loses → 401)
  ← 200 { user, access_token, refresh_token }
     invalid/rotated/expired → 401 · Mongo unreachable → 503
```

Errors are mapped by `errors.Is` on domain sentinels only; the HTTP layer never
imports mongo/driver types (infra failures arrive as `auth.ErrUnavailable` → 503).

**Session start** (planned):

```
POST /api/sessions
  → api.handleCreateSession
      → agents.Session plans the day (rules + Curriculum)
      → storage.SessionRepo.Create
  ← { session_id, plan: [calibration, warmup, target_sound, ...] }
```

**Attempt upload + rating + progress** (the live training loop):

```
POST /api/attempts (multipart: audio + exercise_id)   [RequireAuth]
  → api.handleCreateAttempt                (userID from the request context)
      → attempts.Service.Create
          → exercises.Loader.Get(exercise_id)     (unknown → 404)
          → audio.Validate(header)                (type/size → 400)
          → audio.Save → RECORDINGS_DIR/<id>.<ext>  (0o600; partial file removed on error)
          → attempts.MongoRepository.Create        (on failure: delete the saved file — no orphan)
          → best-effort analysis.EnqueueAnalysis(job)  ──XADD──►  jobs:audio
                (guarded by `if queue != nil`; a failure only Warn-logs, no status stored)
  ← 201 { id, exercise_id, rating: "", created_at }   (recording_path is NEVER serialized)

PATCH /api/attempts/{id}/rating { rating }             [RequireAuth]
  → api.handleRateAttempt
      → attempts.Service.SetRating(userID, id, rating)
          → repo.SetRating filters {_id, user_id} + FindOneAndUpdate(ReturnDocument: After)
            (a mismatch is the same attempts.ErrNotFound as missing → 404, never 403)
  ← 200 { id, exercise_id, rating, created_at }

GET /api/progress?day=YYYY-MM-DD                       [RequireAuth]
  → api.handleProgress
      → attempts.Service.ProgressForDay(userID, day)
          → attempts.DayRange(day) → UTC midnight..+24h  (empty day → today UTC)
          → repo.ListByUserAndDay → tally by rating
  ← 200 { day, clear, weak, repeat, unrated, total }    (verdict COUNTS, never a %)

jobs:audio  ──XREADGROUP──►  workers/audio-preprocess   (stubs today; no status loop)
  → normalize + VAD + metrics → jobs:asr → jobs:aligner → jobs:scorer
  → write data/analysis/<attempt_id>.json  (a models.AnalysisResult)
```

The analysis enqueue is a best-effort smoke seam — attempt creation never blocks on it
and stores no `analysis_status`; surfacing worker results is the deferred worker-result
loop ([tech-debt.md](./tech-debt.md)).

**Result + coach feedback** (planned):

```
GET /api/attempts/{id}/analysis
  → api.handleGetAnalysis
      → storage.AttemptRepo (analysis JSON, once workers finish)
      → agents.Coach.Feedback(report)  → internal/llm (JSON in, text out)
  ← { status, scores, feedback }
```

Devserver-only helper that exercises the seam today:
`POST /api/test/enqueue-sample` → pushes one synthetic job → a worker writes
`data/analysis/<id>.json`. Registered only when `Options{EnableTestRoutes: true}`.
