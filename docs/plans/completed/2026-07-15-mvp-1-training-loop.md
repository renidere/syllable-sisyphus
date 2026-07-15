# MVP-1 — first working training loop

## Overview

Ship the first genuinely end-to-end vertical slice: a logged-in user opens an
exercise, records their voice, uploads the attempt, self-rates it
(засчитано/сомнительно/повторить), and sees real daily progress on the
dashboard. Backend gains auth-gated attempts/progress/exercises APIs; frontend
gains real auth pages, a working recorder, and a wired exercise → dashboard
loop. No DSP/ASR, no sessions/curriculum, no LLM coach — those stay stubs.

## Normalization notes (v2)

Two senior reviews were folded **directly into the task bodies below** (no
separate override block — the tasks are the single source of truth). The
load-bearing decisions, for traceability:

1. Runtime-data paths are **repo-root-relative** (`../../data/...`) — writing to
   `apps/api/data/recordings` is a privacy bug (not matched by the root
   `.gitignore`).
2. Progress endpoint is **`GET /api/progress?day=YYYY-MM-DD`** (client sends its
   local date; absent → server date; `DayRange` is UTC, documented).
3. **No public attempts-list endpoint** — only an internal `ListByUserAndDay`
   feeding progress.
4. Attempt reads/writes are **owner-scoped**: `GetForUser(id, userID)` and
   `SetRating(id, userID, ...)` filter Mongo on `{_id, user_id}` (a mismatch is
   the same 404 as missing — no existence leak). `SetRating` returns the updated
   attempt via `FindOneAndUpdate(..., ReturnDocument: After)`.
5. **`recording_path` is never serialized** to the client (`json:"-"` + a DTO
   mapper).
6. Frontend **no circular import**: `api.ts` is pure HTTP + an injectable
   `configureAuth(...)`; the auth store calls it. Transparent refresh skips only
   `login/register/refresh/logout` — **`/api/auth/me` DOES refresh**.
7. **`analysis_status` is dropped from MVP** — attempts are created without it;
   enqueue stays a best-effort smoke seam; status is neither shown nor tested
   (real status arrives with the worker-result loop, documented as future work).
8. Exact route mounting (`r.Group` + full paths), upload hardening, loader
   fatal-in-prod, `AttemptScore`/`RecordButton` prop realities, and the edge
   cases (empty corpus, network errors, timezone, localStorage XSS) are baked
   into the relevant tasks.

## Context

Branch: `main`. Today `apps/api` has a working auth stack
(`internal/auth/{service.go,model.go,mongo_repository.go}`, `pkg/auth/jwt.go`)
exposed at `/api/auth/*` (`apps/api/internal/api/router.go:45-49`), a
thin-handler chi router built via `api.Bootstrap` (`router.go:60-64`), a
Redis-Streams enqueue seam (`internal/analysis/{queue.go,envelope.go}`), and
declared-but-unimplemented repository interfaces
(`internal/storage/repos.go:13-25`). `internal/audio` is an empty package doc
(`internal/audio/doc.go`). The exercise corpus is committed JSON under
`data/exercises/{sounds,poems,games}/*.json` but nothing loads it. `apps/web`
has a finished design-system wired to **static mocks** on `/dashboard`,
`/exercise`, `/result` (`apps/web/src/lib/mock/{dashboard,exercise,result}.ts`);
`lib/audio/recorder.ts` is a stub; `lib/api.ts` only has `getHealth`. There is
no `/login` or `/register` page. Playwright E2E today is API-level only
(`apps/web/e2e/auth/register.spec.ts`, `apps/web/playwright.config.ts`).
Component prop realities to respect (do NOT change these components):
`AttemptScore.svelte` takes `{ results, tempo, volume }` (all three);
`RecordButton.svelte` takes `{ state, onToggle, label? }` (**no `disabled`
prop**); `WaveformPanel.svelte` takes `{ amplitudes, variant }`.

Ground truth: [../architecture.md](../architecture.md),
[../data-model.md](../data-model.md), [../api.md](../api.md),
[../exercise-format.md](../exercise-format.md), [../scoring.md](../scoring.md),
[../edge-cases.md](../edge-cases.md), [../testing.md](../testing.md),
[../design-system.md](../design-system.md), [../agent-brief.md](../agent-brief.md).

## Decisions (agreed)

- **Auth UI is in scope**: `/login` + `/register` pages, token storage +
  transparent refresh, a `requireAuth()` route guard, real user on the
  dashboard. Attempts are scoped to the authenticated user end to end.
- **Recorder is rich**: `getUserMedia` + `MediaRecorder` (webm/opus,
  feature-detected fallback) plus a live `AnalyserNode` amplitude stream driving
  the existing `WaveformPanel` `live` variant.
- **Progress is real but coarse**: verdict **counts** only (never a percentage);
  the dashboard buckets a clear-ratio into one `ProgressBand` client-side and
  discards the ratio before render.
- **Exercises are served from JSON files** (`data/exercises/sounds/*.json`),
  read-only, not seeded into Mongo. Poems/games files are a different shape and
  out of scope for the loader this iteration.
- **Rating is manual**: `clear`/`weak`/`repeat` (засчитано/сомнительно/повторить)
  via `PATCH /api/attempts/{id}/rating`. `weak` is the canonical API value for
  "сомнительно" (aligns with `scoring.md`). Workers stay stubs; attempt creation
  best-effort enqueues a stub `analysis.Job` but nothing blocks on it and no
  `analysis_status` is stored.
- Frontend `AttemptState` mapping: `clear→clear`, `weak→weak`, `repeat→missing`
  (per `types.ts:7-11`).
- **Sessions out of scope**; attempts keyed by `user_id` + `exercise_id`.
- **No new dependencies** (Go or npm). `RouterDeps` (Task 2) replaces
  `NewRouter`'s positional args.
- **Out of scope (defer)**: real DSP/ASR/alignment, mini-game gameplay beyond
  the dot track, sessions/curriculum, live LLM coach (CoachFeedback copy is a
  tiny static client-side message), seeding exercises into Mongo, a
  `/result`-route rewire (stays the static mock; the exercise screen shows its
  own inline completion summary), per-sound-group progress, an `analysis_status`
  field, a public attempts-list endpoint.

## Risks / notes

- **Runtime-data paths must be repo-root-relative.** Entry points run
  `go run ./cmd/...` from `apps/api`, so the config defaults are
  `../../data/{recordings,analysis,exercises}` (they resolve to repo-root
  `data/`). Writing to `apps/api/data/recordings` is a PRIVACY BUG — the root
  `.gitignore` `data/recordings/*` pattern does not match that nested path.
  Package test binaries run with the package dir as cwd, so the loader unit test
  resolves the corpus via `runtime.Caller(0)`, not the relative default.
- **Recording E2E can't drive a real mic.** Keep attempt-creation E2E API-level
  with a small synthetic multipart blob (> `MinUploadBytes`); browser E2E is
  login → dashboard only.
- **`MediaRecorder` mime support varies.** Feature-detect over
  `webm;opus`/`webm`/`ogg;opus`/`ogg`; throw a typed error if none match
  (Safari/mp4 unhandled — documented gap).
- **Owner scoping is newly enforced.** A read/rate for another user's attempt
  returns the same **404** as missing (filter on `{_id, user_id}` together —
  never a separate ownership check, never 403).
- **Timezone.** `day=YYYY-MM-DD` + UTC `DayRange` won't exactly match local
  midnight; the client sends its local calendar date to keep "Сегодня" right for
  the user. Accepted for MVP, documented.
- **Audio files accumulate** under `RecordingsDir` with no cleanup — future work.
- **Tokens in `localStorage`** are an XSS exposure — a known tradeoff, recorded
  in tech-debt.
- **Progress never renders a precise `%`** — verify by grep: no `%`/`toFixed`/
  `Math.round(...*100)` reaching a template.

## Development approach

Backend first (Tasks 1–5), then frontend infra → pages → recorder → exercise
flow → dashboard (Tasks 6–10), then E2E + docs (Task 11). Every task's gate is
green before the next. Gates: Go → `cd apps/api && go build ./... && go test
./...`; integration → `go test -tags integration ./...` (Docker; Mongo on host
`:27018`); web → `cd apps/web && npm run check && npm run build`; E2E → the
`run-e2e` skill.

---

### Task 1: Auth middleware + request context — `apps/api/internal/api`

**Files:**
- Add: `apps/api/internal/api/middleware_auth.go`, `apps/api/internal/api/middleware_auth_test.go`

- [x] `RequireAuth(secret string) func(http.Handler) http.Handler`: read the
      token via the existing `bearerToken(r)` (`handlers_auth.go:132-140`),
      parse with `pkgauth.ParseAccessToken` (strict — reject expired), store
      `claims.Subject` in the request context under an unexported context-key
      type. On missing/invalid/expired → `401` via `writeJSON`/`errorBody`,
      mirroring `handleMe`.
- [x] `userIDFromContext(ctx) (string, bool)` helper (unexported key type) so
      other packages never touch the key.
- [x] Do NOT edit `router.go` here (nothing to protect yet).
- [x] Unit test: a dummy 200 route wrapped in `RequireAuth("test-secret")` →
      `200` with a token minted by `pkgauth.GenerateAccessToken`, `401` with no
      header / malformed token / token signed by a different secret.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green

### Task 2: Exercises API + runtime paths + loader wiring — `internal/exercises`

**Files:**
- Add: `apps/api/internal/exercises/loader.go`, `apps/api/internal/exercises/loader_test.go`, `apps/api/internal/api/handlers_exercises.go`
- Modify: `apps/api/internal/models/models.go`, `apps/api/internal/api/router.go`, `apps/api/internal/api/handlers_auth_test.go`, `apps/api/pkg/config/config.go`, `apps/api/cmd/devserver/main.go`, `apps/api/cmd/server/main.go`, `.env.example`

- [x] `config.go`: **change the runtime-data defaults to repo-root-relative** —
      `RecordingsDir` → `../../data/recordings`, `AnalysisDir` →
      `../../data/analysis`, and add `ExercisesDir string
      env:"EXERCISES_DIR" envDefault:"../../data/exercises"`. Update
      `.env.example` for all three (the workers already read `./data/*` from the
      repo root via `dev-all.sh`; the API resolves the same dirs from
      `apps/api` via `../../`).
- [x] `models.go`: extend `Exercise` (`models.go:10-17`) with
      `Targets []ExerciseTarget json:"targets,omitempty"` and
      `SuccessCriteria *SuccessCriteria json:"success_criteria,omitempty"`; add
      `ExerciseTarget{Token, Sound, Position string}` and
      `SuccessCriteria{MinClear, Total int}` (mirrors
      [exercise-format.md](../exercise-format.md)).
- [x] `internal/exercises/loader.go`: `Loader` (ordered slice + id map);
      `NewLoader(dir string) (*Loader, error)` globs
      `filepath.Join(dir,"sounds","*.json")` (sorted), decodes
      `{ sound_group, exercises: []Exercise }`, flattens. A **missing dir** is
      non-fatal (log + empty loader); a **malformed JSON file** IS an error; a
      duplicate id across files IS an error. `List()`, `Get(id)` (sentinel
      `exercises.ErrNotFound`).
- [x] `handlers_exercises.go`: thin `handleListExercises(l)` → `200 []Exercise`;
      `handleGetExercise(l)` → `chi.URLParam(r,"id")` → `200` or `404
      {"error":"exercise not found"}`.
- [x] `router.go`: introduce `RouterDeps{Auth *auth.Service; Exercises
      *exercises.Loader; Attempts *attempts.Service}` and
      `NewRouter(d *app.Deps, rd RouterDeps, opts Options) http.Handler` (was
      `NewRouter(d, authSvc, opts)`); mount `GET /api/exercises` +
      `GET /api/exercises/{id}` **public**. Change `Bootstrap` to
      `Bootstrap(d *app.Deps, exercisesLoader *exercises.Loader, opts Options)`
      — it builds the auth + attempts services from `d` and assembles
      `RouterDeps` with the **passed-in** loader (loader construction, with its
      fatal-in-prod policy, is owned by `cmd/*`, next bullet).
- [x] `cmd/devserver/main.go` / `cmd/server/main.go`: build the loader via
      `exercises.NewLoader(deps.Cfg.ExercisesDir)` with the **warn/fatal
      asymmetry** used for `EnsureIndexes` — devserver logs a warning and
      proceeds (empty loader), **server is FATAL** on a loader error (a
      malformed corpus must not silently serve empty in prod). Pass the loader
      into `api.Bootstrap(deps, loader, opts)`.
- [x] `handlers_auth_test.go`: update `newTestRouter` to
      `NewRouter(deps, RouterDeps{Auth: svc}, Options{})` (Exercises/Attempts
      nil — safe, that test never hits those routes).
- [x] `loader_test.go`: resolve the real corpus via `runtime.Caller(0)` +
      `filepath.Join(dir, "..","..","..","..","data","exercises")`
      (cwd-independent). Assert `List()` has `rl_001`/`rl_002` with
      `success_criteria.total == 6`, that `blok_noch_001`/`six_of_six` are
      absent (poems/games scope cut enforced), and `Get("nope")` →
      `exercises.ErrNotFound`.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green

### Task 3: Attempts backend — `internal/attempts`, `internal/audio`

**Files:**
- Add: `apps/api/internal/audio/upload.go`, `apps/api/internal/audio/upload_test.go`, `apps/api/internal/attempts/{service.go,mongo_repository.go,day.go}`, `apps/api/internal/api/handlers_attempts.go`
- Modify: `apps/api/internal/models/models.go`, `apps/api/internal/storage/repos.go`, `apps/api/internal/api/router.go`, `apps/api/cmd/devserver/main.go`, `apps/api/cmd/server/main.go`

- [x] `models.go`: rework `Attempt` to a Mongo doc: `ID bson.ObjectID
      bson:"_id,omitempty"`, `UserID bson.ObjectID bson:"user_id"`, `ExerciseID
      string bson:"exercise_id"`, `RecordingPath string bson:"recording_path"
      json:"-"` (**never serialized**), `Rating string bson:"rating"
      json:"rating"` (`"clear"|"weak"|"repeat"|""`), `CreatedAt time.Time
      bson:"created_at"`. No `analysis_status`, no `session_id` this slice.
- [x] `internal/audio/upload.go`: `MaxUploadBytes = 15<<20`, `MinUploadBytes =
      256`; sentinels
      `ErrMissingFile/ErrFileTooLarge/ErrFileTooSmall/ErrUnsupportedContentType`;
      content-type→ext allow-list (`audio/webm[;codecs=opus]`→`webm`,
      `audio/ogg[;codecs=opus]`→`ogg`); `Validate(header *multipart.FileHeader)
      (ext string, err error)`; `Save(dir, name, ext string, r io.Reader)
      (path string, err error)` — `os.MkdirAll(dir, 0o700)`, open with
      `O_CREATE|O_EXCL|O_WRONLY`, perm `0o600`, and on a copy/write error
      **remove the partial file** before returning.
- [x] `storage/repos.go`: replace the `AttemptRepo` body with `Create(ctx, *Attempt) error`,
      `GetForUser(ctx, id, userID string) (*models.Attempt, error)`,
      `ListByUserAndDay(ctx, userID string, start, end time.Time)
      ([]models.Attempt, error)`, `SetRating(ctx, id, userID, rating string)
      (*models.Attempt, error)`. **No unscoped `Get`.**
- [x] `internal/attempts/mongo_repository.go`: implement the interface;
      `GetForUser`/`SetRating` filter `{_id, user_id}` (mismatch → the shared
      not-found sentinel); `SetRating` uses `FindOneAndUpdate(..., $set:{rating},
      ReturnDocument: After)` and returns the updated doc; reuse
      `auth/mongo_repository.go`'s `asUnavailable`/`ErrUnavailable` shape; add
      `EnsureIndexes(ctx, db)` creating `{user_id:1, created_at:1}` (non-unique).
- [x] `internal/attempts/day.go`: `DayRange(day string) (start, end time.Time,
      err error)` parsing `"2006-01-02"` as **UTC** midnight..+24h; empty →
      today UTC; sentinel `ErrInvalidDay`.
- [x] `internal/attempts/service.go`: `Service{repo, exercises *exercises.Loader,
      queue *analysis.Queue, recordingsDir string}` + `NewService`; sentinels
      `ErrInvalidRating`, `ErrNotFound`; `ValidateRating` (`clear`/`weak`/`repeat`
      only). `Create(ctx, userID, exerciseID string, r io.Reader, header) (*Attempt, error)`:
      resolve the exercise via the loader (`exercises.ErrNotFound` passes
      through → 404), `audio.Validate`+`audio.Save`, build the attempt
      (`bson.NewObjectID()`, `CreatedAt: now UTC`, `Rating:""`), `repo.Create`;
      **on `repo.Create` failure remove the saved file** (no orphan); then a
      **best-effort** enqueue `analysis.Job{AttemptID: id.Hex(), ExerciseID,
      AudioPath: path, ExpectedText: ex.TargetText, TargetSounds:
      ex.TargetSounds, Stage:"preprocess"}` guarded by `if s.queue != nil`,
      failure only `slog.Warn`s (no status stored). `SetRating(ctx, userID,
      attemptID, rating) (*Attempt, error)`; `ListByDay(ctx, userID, day)
      ([]Attempt, error)` via `DayRange` (internal — feeds progress only).
- [x] `handlers_attempts.go`: a `toAttemptResponse(*models.Attempt)` DTO mapper
      (`{id, exercise_id, rating, created_at}` — **no `recording_path`, no
      `user_id`**). `handleCreateAttempt`: `r.Body = http.MaxBytesReader(w,
      r.Body, MaxUploadBytes+buffer)`, `r.ParseMultipartForm(2<<20)` with
      `defer r.MultipartForm.RemoveAll()`, read `exercise_id` + the `audio`
      file, `userID` from context, `svc.Create` → `201` DTO.
      `handleRateAttempt`: decode `{rating}`, `svc.SetRating` → `200` DTO.
      Shared `writeAttemptError` (errors.Is only): `ErrInvalidRating`/
      `ErrInvalidDay`/`audio.Err*` → `400`, `attempts.ErrNotFound`/
      `exercises.ErrNotFound` → `404`, `attempts.ErrUnavailable` → `503`,
      default `500`. **No list handler.**
- [x] `router.go`: mount protected routes with **exact full paths** via a group,
      not a subroute:
      ```go
      r.Group(func(pr chi.Router) {
          pr.Use(RequireAuth(d.Cfg.JWTSecret))
          pr.Post("/api/attempts", handleCreateAttempt(rd.Attempts))
          pr.Patch("/api/attempts/{id}/rating", handleRateAttempt(rd.Attempts))
      })
      ```
      Wire `Bootstrap` to build `attempts.NewMongoRepository(...)` +
      `attempts.NewService(..., analysis.NewQueue(d.Redis), d.Cfg.RecordingsDir)`
      into `RouterDeps.Attempts`.
- [x] `cmd/{devserver,server}/main.go`: add `attempts.EnsureIndexes(ctx,
      deps.DB)` next to `auth.EnsureIndexes` (devserver warn, server fatal).
- [x] `upload_test.go`: `Validate` accepts each allow-listed type; rejects
      unknown type, too-large, empty.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green

### Task 4: Progress endpoint — `internal/attempts`

**Files:**
- Add: `apps/api/internal/attempts/{progress.go,progress_test.go}`, `apps/api/internal/api/handlers_progress.go`
- Modify: `apps/api/internal/api/router.go`

- [x] `progress.go`: `Counts{Day string; Clear, Weak, Repeat, Unrated, Total
      int}`; `ProgressForDay(ctx, userID, day string) (Counts, error)` → calls
      `ListByDay`, tallies by `Rating` (`""`→`Unrated`), `Total = len`. **No
      ratio, no percentage.**
- [x] `handlers_progress.go`: thin `handleProgress(svc)` → reads `day :=
      r.URL.Query().Get("day")` (empty = today), `userID` from context,
      `svc.ProgressForDay` → `200 Counts` (snake_case: `day, clear, weak,
      repeat, unrated, total`). `ErrInvalidDay` → 400 via `writeAttemptError`.
- [x] `router.go`: inside the same protected `r.Group` from Task 3, add
      `pr.Get("/api/progress", handleProgress(rd.Attempts))` (query param
      `?day=`, **not** a `/today` path).
- [x] `progress_test.go`: feed a fixed `[]models.Attempt{Rating:...}` via a stub
      repo; assert the tally for a clear/weak/repeat/unrated mix, and that an
      empty day yields `Counts{Total:0}`.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green

### Task 5: Go tests — integration + remaining coverage

**Files:**
- Add: `apps/api/internal/attempts/mongo_repository_integration_test.go`

- [x] `//go:build integration`, mirroring
      `internal/auth/mongo_repository_integration_test.go` (`TestMain` →
      `testutil.StopSharedMongo()`; `StartMongo`+`NewTestDatabase`+
      `attempts.EnsureIndexes`). Cover: `Create`+`GetForUser` round-trip;
      `ListByUserAndDay` returns only that user's attempts inside the range
      (seed two days, assert only today); `SetRating` returns the updated doc
      with the new rating; **owner isolation** — `GetForUser`/`SetRating` for
      user B on user A's attempt id → `attempts.ErrNotFound`.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` **and**
      `cd apps/api && go test -tags integration ./...` green (Docker; Mongo on
      `:27018`).

### Task 6: Frontend API client + auth store — `apps/web/src/lib`

**Files:**
- Modify: `apps/web/src/lib/api.ts`, `apps/web/src/lib/types.ts`
- Add: `apps/web/src/lib/stores/auth.svelte.ts`, `apps/web/src/lib/guards.ts`

- [x] `types.ts`: add `UserResponse{id,email,displayName,createdAt}`,
      `AttemptRating = 'clear'|'weak'|'repeat'`,
      `AttemptResponse{id, exerciseId, rating: AttemptRating|'', createdAt}`
      (**no `recordingPath`**), `ProgressCounts{day,clear,weak,repeat,unrated,total}`,
      `SuccessCriteria{minClear:number; total:number}`, and add
      `successCriteria?: SuccessCriteria` to the existing `Exercise` type.
- [x] `api.ts` — **no import of the auth store** (avoids a cycle): keep
      `getHealth`; add a module-level injectable provider set by
      `export function configureAuth(p: { getAccessToken(): string|null;
      refresh(): Promise<boolean>; onCleared(): void }): void`. A private
      `authorizedFetch(path, init)` attaches `Authorization: Bearer` from
      `getAccessToken()`; on `401` — **skipped only for
      `/api/auth/login|register|refresh|logout`** (NOT `/api/auth/me`) — it
      awaits a single shared in-flight `refresh()` (module-level
      `refreshInFlight`), retries once, and on refresh failure calls
      `onCleared()` and lets the 401 propagate.
- [x] `api.ts` typed functions: `registerUser`, `login`, `refresh`, `logout`,
      `getMe`; `listExercises`, `getExercise` (public; map `target_text`→
      `targetText`, `target_sounds`→`targetSounds`, `success_criteria`→
      `successCriteria`); `createAttempt({exerciseId, blob, filename})` (multipart
      `FormData`, **no manual `Content-Type`**) → `AttemptResponse`;
      `setAttemptRating(id, rating)` → `AttemptResponse`; `getProgress(day: string)`
      → `ProgressCounts`. **No `listAttempts`.**
- [x] `stores/auth.svelte.ts`: `authState = $state<{user, accessToken,
      refreshToken, initialized}>`; tokens in `localStorage`; on module init
      call `configureAuth({ getAccessToken: () => authState.accessToken,
      refresh: doRefresh, onCleared: clearAuth })`. `initAuth()` is
      **idempotent with an in-flight guard** (`let initInFlight: Promise<void> |
      null`) so layout + guards don't double-`getMe`; it hydrates `user` via
      `getMe` (which now transparently refreshes an expired token). `login`,
      `register`, `logout` update `authState` + `localStorage` together.
- [x] `guards.ts`: `ensureAuthed(): Promise<boolean>` awaits `initAuth()` then
      returns whether `authState.user` is set.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 7: Login + Register pages — `apps/web/src/routes`

**Files:**
- Add: `apps/web/src/routes/login/+page.svelte`, `apps/web/src/routes/register/+page.svelte`
- Modify: `apps/web/src/routes/+layout.svelte`, `apps/web/src/routes/dashboard/+page.svelte`

- [x] `login/+page.svelte`: email+password (Russian: "Войти"/"Email"/"Пароль"),
      calls the store `login`, success → `goto('/dashboard')`, `401` → "Неверный
      email или пароль." Link to `/register`.
- [x] `register/+page.svelte`: email+password+optional display name, store
      `register`, success → `/dashboard`, `409` → "Такой email уже
      зарегистрирован.", `400` → surface the message. Link to `/login`.
- [x] `+layout.svelte`: call `initAuth()` once; when `authState.user` show the
      display name + "Выйти" + protected links, else show "Войти"/"Регистрация"
      and hide protected links. Keep "Здоровье"/"Токены" always visible.
- [x] `dashboard/+page.svelte`: `ensureAuthed()` guard in `onMount` (→ `/login`);
      greeting from `authState.user!.displayName` (rest of the mock stays until
      Task 10).
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 8: Recorder — `apps/web/src/lib/audio/recorder.ts`

**Files:**
- Modify: `apps/web/src/lib/audio/recorder.ts`

- [x] `createRecorder(): Promise<RecorderHandle>` — one `getUserMedia({audio:true})`
      per session; wrap `NotAllowedError`/`NotFoundError` into a typed
      `RecorderPermissionError`. Feature-detect the mime over
      `['audio/webm;codecs=opus','audio/webm','audio/ogg;codecs=opus','audio/ogg']`
      → `RecorderUnsupportedError` if none.
- [x] `RecorderHandle`: `start()` (fresh `MediaRecorder` per take against the
      shared stream), `stop(): Promise<Blob>` (`onstop` → `new Blob(chunks,
      {type: mime})`), `onAmplitude(cb): () => void`, `teardown()` (stop rAF,
      disconnect `AnalyserNode`, close `AudioContext`, stop all tracks).
- [x] Live amplitude: one `AudioContext` + `createMediaStreamSource` →
      `AnalyserNode` (`fftSize=256`, **not** connected to `destination`); rAF
      loop reads `getByteTimeDomainData`, emits a normalized 0..1 RMS, runs only
      while recording.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 9: Exercise flow — `apps/web/src/routes/exercise/+page.svelte`

**Files:**
- Modify: `apps/web/src/routes/exercise/+page.svelte`
- Delete: `apps/web/src/lib/mock/exercise.ts`

- [x] `onMount`: `ensureAuthed()` guard; `listExercises()`. **Empty corpus →
      render an empty state** ("Упражнения не найдены.") and do NOT create the
      recorder. Otherwise pick the first exercise; `total =
      exercise.successCriteria?.total ?? 6`.
- [x] Create the recorder in `try/catch`. On
      `RecorderPermissionError`/`RecorderUnsupportedError` render an inline
      Russian error ("Нет доступа к микрофону — разреши доступ и обнови
      страницу.") and **do NOT render `RecordButton`** (it has no `disabled`
      prop — omit it entirely rather than passing an unsupported prop).
      `onDestroy` → `recorder.teardown()`.
- [x] Feed `recorder.onAmplitude` into `let liveAmplitudes =
      $state<number[]>(Array(40).fill(0))` (shift-push per tick) and render
      `<WaveformPanel amplitudes={liveAmplitudes} variant="live" />`.
- [x] Real flow (replace the mock cycle at `exercise/+page.svelte:34-84`):
      `idle → recorder.start() → recording`; second click → `recorder.stop()` →
      `Blob` → `processing` → `createAttempt(...)`. **On a network/upload error,
      surface a retryable message and do NOT fill a dot** (state returns to
      `idle`). On success, show three inline rating buttons
      (засчитано/сомнительно/повторить, styled with
      `--color-attempt-clear/weak/missing`; no new component). A rating click
      → `setAttemptRating(id, rating)` (on error: retryable, dot unfilled) →
      map `clear→'clear'`, `weak→'weak'`, `repeat→'missing'` into the
      `MiniGameStage` slot and advance.
- [x] On completion render `AttemptScore` with **all three props it requires** —
      `results={results}`, `tempo="normal"`, `volume="unrated"` (tempo/volume
      aren't measured this slice; pass these fixed values), plus `CoachFeedback`
      with a tiny client-side qualitative message (no LLM, no ratio) and a
      "Следующее упражнение" button advancing through the fetched list.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 10: Dashboard real data — `apps/web/src/routes/dashboard/+page.svelte`

**Files:**
- Modify: `apps/web/src/routes/dashboard/+page.svelte`
- Delete: `apps/web/src/lib/mock/dashboard.ts`

- [x] Remove the `dashboardMock` import.
- [x] `onMount`: `getProgress(localDay())` where `localDay()` formats **the
      client's local date** as `YYYY-MM-DD`; build one `SoundGroupProgress` row
      `{ soundGroup:'Сегодня', band: bandFromCounts(counts) }` — `bandFromCounts`
      is a local pure fn (`rated=clear+weak+repeat`; `0→'starting'`; else bucket
      `clear/rated` `>=0.8 confident / >=0.6 developing / >=0.4 inconsistent /
      else starting`) — the ratio is computed then **discarded**, never bound to
      a template.
- [x] Pass `soundGroups: []` and `problemWords: []` to `DailyPlan` (both render
      empty gracefully) plus local static Russian copy for
      `focusLabel`/`minutesPlanned`/`goalText`. **No attempts-list rendering**
      (there is no list endpoint). `onStartSession`/`onStartGroup` →
      `goto('/exercise')`.
- [ ] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 11 (final): E2E + docs + plan archival

**Files:**
- Add: `apps/web/e2e/attempts/attempts.spec.ts`, `apps/web/e2e/ui/dashboard.spec.ts`
- Modify: `.claude/skills/run-e2e/scripts/run_e2e.sh`, `.claude/skills/run-e2e/SKILL.md`, `docs/api.md`, `docs/data-model.md`, `docs/architecture.md`, `docs/testing.md`, `docs/edge-cases.md`, `docs/tech-debt.md`, `CLAUDE.md`
- Move: this plan → `docs/plans/completed/2026-07-15-mvp-1-training-loop.md`

- [x] `attempts.spec.ts` (API-level): `registerViaApi` → `POST /api/attempts`
      multipart `{exercise_id:'rl_001', audio:{name, mimeType:'audio/webm',
      buffer: Buffer.alloc(512)}}` (**> `MinUploadBytes`**) → `201` (body has NO
      `recording_path`) → `PATCH /api/attempts/{id}/rating {rating:'clear'}` →
      `200` → `GET /api/progress?day=<today>` → `200 {clear:1,total:1}`. Owner
      isolation: a second user's `GET /api/progress?day=<today>` → `total:0`,
      and their `PATCH` on user 1's attempt id → `404`.
- [x] `dashboard.spec.ts` (UI, needs `E2E_FRONTEND_URL`): `registerViaApi` for
      creds, `page.goto('/login')`, fill+submit, expect `/dashboard` + the
      display name visible.
- [x] `run_e2e.sh`: optionally start Vite (`npm run dev`, own process group +
      the existing `trap cleanup`) and export
      `E2E_FRONTEND_URL=http://localhost:5173` before the Playwright run
      (the follow-up the script's own comment already flags); update `SKILL.md`.
- [x] `docs/api.md`: move `GET /api/exercises[/{id}]`, `POST /api/attempts`,
      `PATCH /api/attempts/{id}/rating`, `GET /api/progress?day=` into "Live
      today" with status codes; note attempt responses omit `recording_path`;
      note per-user scoping on attempts. (No attempts-list endpoint.)
- [x] `docs/data-model.md`: `attempts` gains `user_id`+`rating`, `recording_path`
      is server-only (never returned); `analysis_status` is not written this
      slice; `exercises` collection stays unpopulated (served from JSON).
- [x] `docs/architecture.md`: rewrite the attempt-upload trace to the real path
      (`RequireAuth` → `audio.Validate/Save` → `attempts.Create` → best-effort
      `EnqueueAnalysis` → `PATCH rating` → `GET /api/progress` aggregation).
- [x] `docs/testing.md`: mention the attempts integration test + the two E2E specs.
- [x] `docs/edge-cases.md` #6: attempts are now owner-scoped (404 not 403); other
      collections still aren't.
- [x] `docs/tech-debt.md`: add rows — tokens in `localStorage` (XSS tradeoff),
      `analysis_status`/worker-result loop deferred, recording files have no
      cleanup, timezone (UTC `DayRange` vs local date).
- [x] `CLAUDE.md`: update the "Status" line — MVP-1 training loop shipped,
      `lib/audio/recorder.ts` no longer a stub.
- [x] Move the plan to `docs/plans/completed/`.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` **and**
      `go test -tags integration ./...` **and** `cd apps/web && npm run check &&
      npm run build` all green; the `run-e2e` skill (or
      `E2E_API_URL=http://localhost:3000 E2E_FRONTEND_URL=http://localhost:5173
      npx playwright test`) green; doc links resolve; the completed file exists.

## Verification

`make up`, then `make dev`. Open `http://localhost:5173/register`, create an
account, land on `/dashboard` (your name + an all-zero "Сегодня" row). Go to
`/exercise`, grant mic permission once, record a rep (watch the live waveform),
stop, rate "засчитано", watch the dot fill; reload `/dashboard` and see the
count reflected. Complete the reps for the inline `AttemptScore` summary.
Confirm a new `.webm` under the repo-root `data/recordings/` and that it is
git-ignored. Run every task's gate; see [../techstack.md](../techstack.md) for
commands.
