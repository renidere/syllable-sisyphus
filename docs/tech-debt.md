# Tech debt

Living register of known shortcuts and deferred work. Grouped by closeability.
`Closeable now?` = can be finished with no external blocker (no new heavy dependency,
no product decision, no large rewrite). Updated 2026-07-15 (iteration 1).

## Closeable now (no external blocker)

| Item | Area | Status | Notes |
|---|---|---|---|
| Concrete Mongo repos (`storage/repos.go` still has interfaces) | api | ready | `users` (`internal/auth`) and `attempts` (`internal/attempts`) have concrete repos; `sessions`/`sound_progress` flows still need theirs. Add with the first feature that reads/writes. |
| Per-worker `requirements.txt` beyond `redis` | workers | ready | Shared file only today; split as ffmpeg/whisper/MFA land. |

## Blocked (external dependency / decision)

| Item | Area | Blocker | Notes |
|---|---|---|---|
| Choose the ASR runtime (faster-whisper vs whisper.cpp vs Vosk) | workers | benchmark on target hardware | Affects GPU/VRAM budget; decide before the ASR stage. |
| Russian MFA dictionary coverage for exercise words | workers | dictionary curation | Some corpus words need manual pronunciations added. |
| Local LLM model choice (`LLM_MODEL`) | api | eval | Qwen-class default assumed; run a coach-quality eval before committing. |

## Deferred (scope / size)

| Item | Area | Why deferred | Notes |
|---|---|---|---|
| Auth hardening / multi-user | api | in progress | Register/login/refresh/logout/me exist (bcrypt + JWT). Genuine follow-ups: password reset, email verification, auth rate-limiting, multi-device sessions (a separate `auth_sessions` collection — today it is **one refresh token per user**), and per-user data scoping on the collections beyond `attempts` (which is scoped). |
| Tokens in `localStorage` | web | XSS tradeoff | Access + refresh tokens live in `localStorage` (`stores/auth.svelte.ts`) so a full-page reload keeps the session. Any injected script can read them — a known exposure; a httpOnly-cookie / in-memory refresh scheme is the follow-up. |
| Worker-result loop (`analysis_status` + cached result) | api/workers | iteration >=2 | Attempt creation best-effort enqueues a stub `analysis.Job` but stores **no** `analysis_status` and surfaces no scores. Re-add the `analysis_status`/`analysis` fields + a `GET /api/attempts/{id}/analysis` read once the workers return real results. |
| Recording files never cleaned up | api | not needed yet | Attempts write `data/recordings/<id>.<ext>` and never delete them (not even on attempt deletion, which doesn't exist yet). Add a retention/cleanup policy — ties into the "delete all recordings" privacy promise ([edge-cases.md](./edge-cases.md) #4). |
| Progress timezone: UTC `DayRange` vs local date | api/web | accepted for MVP | `GET /api/progress?day=` buckets on a **UTC** midnight..+24h range; the client sends its **local** calendar date so "Сегодня" reads right, but the two won't line up exactly near local midnight. Revisit if per-user timezones matter. |
| Real audio DSP/VAD/ASR/alignment/scoring | workers | iteration >=2 | Workers are no-op stubs proving the seam. |
| Live Ollama call (`ollama.go` returns NotConfigured) | api | iteration >=3 | Wire `/chat/completions` + status→sentinel mapping + repair-retry. |
| WebSocket `/ws/live` | api/web | iteration >=2 | Live loudness/tempo hints; only the HTTP path exists. |
| Object storage (MinIO/S3) instead of local FS | infra | not needed yet | Local `data/` is enough while single-machine + privacy-first. |
| Index/schema management for Mongo | api | small | Indexes are created imperatively via `EnsureIndexes` (unique normalized `users.email` today); no migration runner. Formalize when index count grows. |
| Queue DLQ / retry policy / pending-entry reclaim | api/workers | reliability follow-up | `XREADGROUP` + `XACK` only; dead/stuck messages aren't reclaimed yet. |
| Insecure default `JWT_SECRET` | api | local-first default | Ships as `dev-insecure-change-me` so a fresh clone boots with no `.env`. `cmd/server` refuses to start with the default; **any real deployment must override `JWT_SECRET`**. |
| App-level referential integrity (no FKs) | api | MongoDB has no foreign keys | `sessions.user_id`, `attempts.session_id`, `attempts.exercise_id`, `sound_progress.user_id` lose the Postgres `REFERENCES` guarantee. The future repos own integrity + per-user scoping in code. See [adr/0001-mongodb.md](./adr/0001-mongodb.md). |

## Decisions on record

| Decision | Rationale |
|---|---|
| **MongoDB, Postgres removed** | Standardized on MongoDB — the team's fluently-operated datastore; one engine run with confidence beats a second, better-on-paper store, and the document model fits an evolving user profile (add fields without migrations). Decided while repos were still stubs so the swap stayed cheap. Full rationale + accepted risks in [adr/0001-mongodb.md](./adr/0001-mongodb.md). |
| **Redis Streams, not asynq** | asynq is Go-only; Streams keep the Python workers first-class over one documented envelope. |
| **LLM emulator by default** | Deterministic, offline dev/tests; no model required to build or run the skeleton. |
