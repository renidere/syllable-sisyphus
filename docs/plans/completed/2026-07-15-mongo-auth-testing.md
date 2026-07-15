# syllable-sisyphus: MongoDB migration + user registration + testing foundation

## Overview

Swap the datastore from Postgres to MongoDB (repos are stubs today, so this is
cheap), then build a lean user registration feature (bcrypt + JWT access/refresh)
on top of it, then add the two-layer testing foundation (Go unit + integration via
testcontainers, Playwright E2E at the API level) that should have existed before
auth landed. No UI `/register` form — that is explicitly deferred.

## Post-review amendments (v2)

This plan was revised after a senior review. The load-bearing decisions added in v2
(all folded into the sections below — this list is the traceable summary):

1. **Startup/dependency policy.** `app.New()` connects lazily and does **not** Ping;
   liveness stays in `Deps.Ping()` (health only). No `log.Fatalf` inside
   `internal/auth`. `cmd/server` is fatal on a dead dependency; `cmd/devserver`
   boots anyway — `/api/health` reports `degraded` and `/api/auth/*` return **503**
   until Mongo is reachable. See Decisions → "Startup & dependency policy".
2. **Auth scope / session policy.** **One active refresh token per user** (the
   `users.refresh_token_hash` field). A new login/refresh overwrites the previous
   one; multi-device sessions are a documented follow-up (would need a separate
   `auth_sessions` collection). See Decisions + Risks.
3. **Email/password validation.** Email is normalized (`strings.ToLower` +
   `strings.TrimSpace`) everywhere (register, login, unique index); password is
   **never trimmed** and validated by **byte** length 8..72. See Decisions.
4. **Response JSON tags.** All response structs carry explicit snake_case
   `json:"..."` tags. See Decisions.
5. **Test strategy.** `go test ./...` / `make test` = **fast unit tests, no Docker**.
   Integration tests are behind a `//go:build integration` tag, run via
   `make test-integration` (testcontainers, needs Docker). CI runs both.
6. **Task order + docs.** Integration tests land **before** the HTTP handlers (so the
   storage foundation is proven first). The docs sweep also fixes
   `.claude/skills/local-dev/scripts/local-dev.sh` (not just its `SKILL.md`).
   E2E requires only `E2E_API_URL` today (`E2E_FRONTEND_URL` becomes required when UI
   specs appear).

## Post-review amendments (v3)

Second senior review. **These deltas OVERRIDE the task/Decisions text below wherever
they conflict.** Added: a formal architecture-decision checkpoint (Task 0) and a set
of correctness/robustness fixes.

**New decisions (v3):**
- **MongoDB is a confirmed product decision, not just "cheap now"** (recorded in
  Task 0). Rationale: the team standardizes on MongoDB (the user's working stack); a
  single datastore operated fluently beats a "better-on-paper" second engine; the
  document model fits an evolving user profile ("add fields gradually" without
  migrations). Accepted risks, explicit: no foreign keys → app-level referential
  integrity; per-user data scoping done in code; manual index management. Timed now,
  before any concrete repo/feature logic makes it expensive.
- **ID conventions (fix before writing repos):** `users._id` / `sessions._id` /
  `attempts._id` / `sound_progress._id` = `ObjectID` (hex string in JSON);
  cross-refs `sessions.user_id`, `attempts.session_id`, `sound_progress.user_id` =
  `ObjectID`; but `attempts.exercise_id` and `exercises._id` = **content id string**
  (e.g. `"rl_001"`), NOT `ObjectID`. Documented in `data-model.md` (Task 8).
- **Infra errors are a domain sentinel, not driver types in the HTTP layer.** Add
  `auth.ErrUnavailable`. The Mongo repository maps connection/timeout/server-selection
  failures to `ErrUnavailable`; the service passes it through; handlers do only
  `errors.Is(err, auth.ErrUnavailable) → 503`. The HTTP layer never imports mongo
  error helpers.
- **Validation lives in the domain, not the handler.** `internal/auth` exposes
  `ValidateEmail`, `ValidatePasswordBytes` (8..72 bytes, no trim), optional
  `ValidateDisplayName`; `Service.Register`/`Login` call them and return
  `auth.ErrInvalidEmail`/`auth.ErrInvalidPassword`. Handlers parse JSON and map those
  sentinels → 400. A CLI/test/internal caller cannot bypass the rules.
- **Fast-fail Mongo:** the client uses `SetServerSelectionTimeout(5*time.Second)`
  (constant for now) so `/api/health` and `/api/auth/*` return `degraded`/503 quickly
  instead of hanging — important for dev UX and CI.
- **`cmd/server` is genuinely fatal on a dead dependency:** it calls `deps.Ping(ctx)`
  at startup (Mongo + Redis) plus `auth.EnsureIndexes`, and exits non-zero on any
  failure. It ALSO refuses to boot if `JWT_SECRET == "dev-insecure-change-me"` (the
  dev default is allowed only in `cmd/devserver`). `cmd/devserver` logs warnings and
  serves `degraded`/503 as before.
- **Refresh contract, precisely:** `POST /api/auth/refresh` requires the client's
  previous (possibly expired) `access_token` plus its `refresh_token`.
  `ParseAccessTokenUnverifiedExpiry` **verifies the HS256 signature and rejects any
  other signing method** — it ignores ONLY the `exp` claim. A token with a
  bad/absent signature or a non-HS256 `alg` is rejected (401), never trusted.
  Documented in `api.md` + the `jwt.go` doc comment.

**Per-task deltas:**
- **Task 0 (new, runs first):** write the architecture decision record
  (`docs/adr/0001-mongodb.md`) capturing the rationale + accepted risks above, and
  link it from `CLAUDE.md`'s "Read these first". No code. Gate: the ADR exists and
  the link resolves.
- **Task 1:** in `app.New`, build client options with
  `SetServerSelectionTimeout(5*time.Second)`. In `cmd/server`, add `deps.Ping(ctx)`
  at startup → fatal on error (so "server fatal on dead dependency" is literally
  true; devserver stays lenient).
- **Task 3:** `NewMongoRepository(coll *mongo.Collection) *MongoRepository` is
  **pure** (no error return, no DB op). `EnsureIndexes(ctx, db) error` owns the
  unique-email index. The repo's read/write methods map driver
  connection/timeout/server-selection errors to `auth.ErrUnavailable` (add the
  sentinel here).
- **Task 4:** `NewTestDatabase` must NOT use a raw `t.Name()` (subtests contain `/`,
  spaces). Sanitize it (replace non-alphanumerics with `_`) or use an
  `atomic.Int64` counter; always `t.Cleanup(func() { _ = db.Drop(ctx) })`.
- **Task 5:** use `deps.Cfg.JWTSecret` / `deps.Cfg.JWTAccessTTL` /
  `deps.Cfg.JWTRefreshTTL` (not `cfg.*`). Move validation into the service (above);
  handlers map `ErrInvalidEmail`/`ErrInvalidPassword` → 400, `ErrEmailTaken` → 409,
  `ErrInvalidCredentials`/`ErrInvalidToken`/`ErrTokenExpired` → 401, `ErrUnavailable`
  → 503, via `errors.Is` only. Add `internal/auth/service_test.go` (fake repo, no
  Docker): register/login/refresh/logout/me happy paths, duplicate → `ErrEmailTaken`,
  invalid password → `ErrInvalidPassword`, refresh rotation, expired/rotated refresh
  → 401-class, a fake returning `ErrUnavailable`. Handler tests then assert only
  transport mapping. `cmd/server` adds the `JWT_SECRET != dev-default` guard.
- **Task 7:** do NOT `pkill -f devserver` by bare word (it can kill another project's
  process). The script starts its servers in its own process group / records their
  PIDs to a temp file, and a `trap ... EXIT` kills **only those**; reuse-detection
  stays via health probes. Kill only what this script launched.

## Context

Branch: `main`. Iteration-1 skeleton, Postgres-based, no auth
([CLAUDE.md](../../CLAUDE.md), [docs/edge-cases.md](../edge-cases.md) #6 "Auth is
absent"). Today only `/api/health` touches the DB
(`apps/api/internal/api/handlers_health.go:12`), and the repository layer is
interfaces only (`apps/api/internal/storage/repos.go:12-24`,
`docs/tech-debt.md:11`), so the storage swap has almost no blast radius.

Key files as they exist now:
- `apps/api/go.mod:9` — `github.com/jackc/pgx/v5` (to remove).
- `apps/api/pkg/config/config.go:12` — `DatabaseURL` (to remove), rest of the
  `Config` struct stays.
- `apps/api/internal/app/app.go:10,17-42` — `Deps{DB *pgxpool.Pool, Redis
  *redis.Client}`, `New(ctx)` opens both, `Ping(ctx)` checks both
  (`app.go:56-64`). NOTE: `New` currently calls `pgxpool.New` (no dial) — it does
  NOT Ping; v2 keeps that non-pinging contract for Mongo.
- `apps/api/internal/api/router.go:26-43` — `NewRouter(d *app.Deps, opts
  Options) http.Handler`; mounts `/api/health` (`router.go:37`) and, for
  devserver, `/api/test/*` (`test_routes.go:17-44`). CORS wiring at
  `router.go:30-35` is untouched by this plan.
- `apps/api/internal/storage/db.go:14-25` — `Migrate(ctx, *pgxpool.Pool)` embeds
  `migrations/0001_init.sql`.
- `apps/api/internal/storage/migrations/0001_init.sql:4-53` — the five tables
  (`users, exercises, sessions, attempts, sound_progress`), mirrored in
  [docs/data-model.md](../data-model.md).
- `apps/api/cmd/devserver/main.go:20-33` and `apps/api/cmd/server/main.go:19-34`
  — both call `app.New(ctx)` then `storage.Migrate(ctx, deps.DB)` then
  `api.NewRouter(deps, opts)`. `apps/api/cmd/worker/main.go` only calls
  `app.New(ctx)` (no Migrate call) and **must not gain a Mongo requirement**.
- `docker-compose.yml:6-21` — the `postgres` service (to replace with `mongo:8`);
  `dragonfly` (`docker-compose.yml:24-37`) and the opt-in `ollama` profile
  (`:40-49`) are untouched.
- `Makefile:7-8,53-58` — `up`/`down` help text says "postgres + dragonfly"; the
  `test` target is `cd apps/api && go test ./...`.
- `.env.example:7-8` — `DATABASE_URL`.
- `.claude/skills/local-dev/scripts/local-dev.sh` — help text still says
  "postgres + dragonfly" (fixed in Task 8).
- `apps/web/src/lib/api.ts`, `apps/web/vite.config.ts:9-11` — unaffected; no
  frontend auth UI lands in this plan.

Reference project `studio` (`/home/koseposha/www/startup/studio`) has the exact
patterns to port, adapted down to a lean skeleton (no orgs/roles/invitations,
which studio has and we deliberately do not want):
- `backend/pkg/auth/password.go` — bcrypt hash/verify.
- `backend/pkg/auth/jwt.go` — HS256 access token via `golang-jwt/jwt/v5`
  (`Claims`, `AccessTokenParams`, `GenerateAccessToken`, `ParseAccessToken`,
  `ParseAccessTokenUnverifiedExpiry`), and `GenerateRefreshToken` (32 random
  bytes, hex).
- `backend/pkg/auth/token.go` — `HashToken`/`VerifyToken` (SHA-256 + constant-time
  compare) used to store only a hash of the opaque refresh token, never the
  plaintext.
- `backend/internal/auth/model.go` — the Mongo `User` document (`bson.ObjectID`
  id, `json:"-"` on secrets).
- `backend/internal/auth/mongo_repository.go` — `users` collection, unique email
  index (v2 moves index creation OUT of the constructor into `EnsureIndexes`),
  `CreateUser`/`GetUserByEmail`/`GetUserByID`/`DeleteUser` (`:54-122`),
  `UpdateRefreshToken`/`RotateRefreshToken`/`ClearRefreshToken` (`:179-249`),
  `ErrDuplicateEmail`/`ErrUserNotFound`/`ErrRefreshTokenRotated`.
- `backend/internal/auth/repository.go` — the `Repository` interface.
- `backend/internal/auth/service.go` — register/login/refresh/logout/me flow:
  `login` (`:244-266`), `refresh` (`:268-290`, helpers `:486-514`), `logout`
  (`:292-305`), `me` (`:307-320`), `createUser` (`:324-341`),
  `generateAndStoreTokens`/`rotateTokens` (`:529-568`), `emailLocalPart`
  (`:585-595`). Note: studio's HTTP layer is its own `pkg/service`
  (fiber-based `Bind`/`Response`/`Routes()`) — **we do not port that
  framework**; syllable-sisyphus uses plain chi + thin handlers
  (`CLAUDE.md:66-68`), so the service methods here return plain Go
  structs/errors and a new `internal/api/handlers_auth.go` does the
  HTTP/JSON plumbing, matching the existing `handleHealth` shape
  (`handlers_health.go:12-23`).
- `backend/pkg/bootstrap/bootstrap.go:23-33` — `mongo.Connect` +
  `client.Database(dbName)` pattern for `internal/app/app.go` (v2: skip the
  eager `client.Ping` studio does — see Startup policy).
- `backend/pkg/testutil/containers.go:39-82` — `StartMongo`/`StopSharedMongo`,
  a `sync.Once`-shared `mongo:8.0.16` testcontainer per test binary.
- `backend/go.mod:10,21-22` — dependency versions to match:
  `github.com/golang-jwt/jwt/v5 v5.3.1`, `go.mongodb.org/mongo-driver/v2 v2.5.0`,
  `golang.org/x/crypto v0.49.0`, `github.com/testcontainers/testcontainers-go
  v0.42.0` + `.../modules/mongodb v0.42.0`.
- `frontend/playwright.config.ts:9-29,51-56` — throws if `E2E_*` env is unset
  (never skip); v2 requires only `E2E_API_URL`, keeps a single `chromium`
  project (dropping `chromium-registration-disabled`/`chromium-prod`).
- `frontend/e2e/helpers/auth.ts:5-7` — `uniqueEmail()`; the rest drives a real
  `/register` **UI** page + `localStorage`, absent here — our helpers stay
  API-level (Playwright `request` fixture on `/api/auth/*`, no `page.goto`).
- `frontend/e2e/helpers/api.ts:1-3` — `API_BASE` from `E2E_API_URL`.
- `frontend/package.json:18,43` — `"test:e2e": "playwright test"`,
  `"@playwright/test": "1.60.0"`.
- `.claude/skills/run-e2e/scripts/run_e2e.sh:69-82` (stale-devserver kill by the
  **bare word** `devserver`), `:60-67` (`wait_for`), `:104-134` (bring-up → run).
  We port the shape **minus** the provider-emulator bring-up (syllable's LLM
  emulator is in-process, `LLM_EMULATOR=true` — nothing external to route to)
  and, for now, **minus Vite** (the API-level suite doesn't need the frontend).

Docs to keep in sync: [architecture.md](../architecture.md),
[data-model.md](../data-model.md), [tech-debt.md](../tech-debt.md),
[edge-cases.md](../edge-cases.md), [techstack.md](../techstack.md),
[api.md](../api.md).

## Decisions (agreed)

- **MongoDB only.** Postgres removed entirely — no polyglot. Driver:
  `go.mongodb.org/mongo-driver/v2` (`v2.5.0`).
- **Collections** mirror the current tables 1:1: `users`, `exercises`,
  `sessions`, `attempts`, `sound_progress`. Only `users` gets real code now;
  the rest are documented collection-name constants in `internal/storage`.
  Unique index on the **normalized** `users.email`.
- **Startup & dependency policy** (v2):
  - `app.New(ctx)` calls `mongo.Connect(...)` (lazy — no network I/O) and does
    **not** Ping. Liveness is checked only in `Deps.Ping(ctx)` (`d.Mongo.Ping`
    then `d.Redis.Ping`), which backs `/api/health`.
  - `internal/auth` contains **no `log.Fatalf`/`Must*`** — `NewMongoRepository(coll)`
    is a **pure** constructor (no error return, no DB op); `auth.EnsureIndexes(ctx,
    db) error` creates the unique-email index; the repo's read/write methods map
    driver connection/timeout failures to `auth.ErrUnavailable`. The exit/log policy
    lives only in `cmd/*`.
  - Index creation is best-effort in `cmd/devserver` (log a warning, keep
    serving) and **fatal** in `cmd/server` (prod must have a healthy DB) — the
    same warn-vs-fatal split the current `Migrate` call already uses.
  - When Mongo is unreachable, `/api/health` returns `degraded` and every
    `/api/auth/*` handler returns **503** (infrastructure error), never 500.
    Domain errors keep their codes (409/401/400).
  - `cmd/worker` keeps calling `app.New` but **never triggers a DB op**, so it
    imposes no Mongo requirement (guaranteed by the lazy, non-pinging `New`).
- **Auth scope / session policy** (v2): **one active refresh token per user**,
  stored as `users.refresh_token_hash`. A new login/refresh overwrites it — no
  multi-device sessions yet. Multi-device is a documented follow-up (a separate
  `auth_sessions` collection), recorded in `tech-debt.md`. No orgs, roles,
  invitations, or `REGISTRATION_ENABLED` gate (registration is open).
- **Email/password rules** (v2): a single `NormalizeEmail(s) = strings.ToLower(
  strings.TrimSpace(s))` is applied in register, login, and before every repo
  lookup/insert, so `User@Email.com` and `user@email.com` are the same account
  (the unique index is on the normalized value). Password is **never trimmed**
  and validated by **byte** length `8..72` (bcrypt's limit) at the handler
  before hashing.
- **User doc = lean skeleton** (no `platform_role`/`avatar`/`timezone`/`bio`/org):
  ```go
  type User struct {
      ID               bson.ObjectID `bson:"_id,omitempty" json:"id"`
      Email            string        `bson:"email" json:"email"`                        // normalized
      PasswordHash     string        `bson:"password_hash" json:"-"`
      DisplayName      string        `bson:"display_name" json:"display_name"`
      RefreshTokenHash string        `bson:"refresh_token_hash,omitempty" json:"-"`     // one active token
      RefreshTokenExp  time.Time     `bson:"refresh_token_exp,omitempty" json:"-"`
      CreatedAt        time.Time     `bson:"created_at" json:"created_at"`
      UpdatedAt        time.Time     `bson:"updated_at" json:"updated_at"`
  }
  ```
  JWT `Claims` = `jwt.RegisteredClaims` (subject = user id) + `Email` only.
- **Response structs carry explicit JSON tags** (v2):
  ```go
  type UserResponse struct {
      ID          string    `json:"id"`
      Email       string    `json:"email"`
      DisplayName string    `json:"display_name"`
      CreatedAt   time.Time `json:"created_at"`
  }
  type AuthResult struct {
      User         UserResponse `json:"user"`
      AccessToken  string       `json:"access_token"`
      RefreshToken string       `json:"refresh_token"`
  }
  ```
- **Endpoints** under `/api/auth` (plain chi + thin handlers):
  - `POST /register` → `201 {user, access_token, refresh_token}`; duplicate email
    → `409`; bad input (missing email/password, password not 8..72 bytes) → `400`.
  - `POST /login` → `200 {user, access_token, refresh_token}`; bad credentials →
    `401` (never leak which of email/password failed).
  - `POST /refresh` (body `{access_token, refresh_token}`) → `200` rotated pair;
    invalid/expired/already-rotated → `401`.
  - `POST /logout` (body optional `{access_token}`) → always `200
    {"message":"logged out"}`; best-effort clears the stored refresh hash.
  - `GET /me` (header `Authorization: Bearer <access_token>`) → `200` user;
    missing/invalid/expired → `401`.
  - Any handler → `503` when the underlying Mongo op fails to connect.
- **Config**: `MONGO_URI` (`mongodb://localhost:27017`), `MONGO_DB` (`syllable`),
  `JWT_SECRET` (**non-empty dev default** `dev-insecure-change-me` so a fresh
  clone boots with no `.env` — flagged unsafe-for-real-deploys in
  `edge-cases.md`/`tech-debt.md`), `JWT_ACCESS_TTL` (`15m`), `JWT_REFRESH_TTL`
  (`168h`). `REDIS_URL`/`RECORDINGS_DIR`/`ANALYSIS_DIR`/`LLM_*`/`CORS_ORIGINS`
  untouched.
- **Test strategy** (v2): fast unit tests are the default (`go test ./...` /
  `make test`, **no Docker**). Integration tests (testcontainers Mongo) sit
  behind `//go:build integration` and run via `make test-integration`
  (`go test -tags integration ./...`, **needs Docker**). CI runs both.
- **E2E** (v2): first spec is **API-level** (Playwright `request` fixture on
  `/api/auth/*`). `playwright.config.ts` requires only `E2E_API_URL` (throws if
  missing); `E2E_FRONTEND_URL` is optional now and becomes required when a UI
  page spec is added. Single `chromium` project. Isolation via `uniqueEmail()`
  per test, no shared cleanup.

## Risks / notes

- **Blast radius of the storage swap is app wiring + docs, not domain logic** —
  `internal/storage/repos.go`'s interfaces import only `context`/`models`
  (no `pgx` leak), so they need zero changes.
- **Single active refresh token** means logging in on device B silently
  invalidates device A's refresh token. Accepted for the skeleton; multi-device
  is a tracked follow-up (`auth_sessions` collection).
- **Docker required for the integration + E2E layers** (Task 4, Task 6/7). If
  Docker is unavailable, stop and report — never skip a gate or fake green.
- **`JWT_SECRET` dev default is intentionally insecure** so a fresh clone boots;
  must be overridden in any real deployment (tracked in `tech-debt.md`).
- **Mongo has no foreign keys.** `sessions.user_id`, `attempts.session_id`,
  `attempts.exercise_id`, `sound_progress.user_id` lose the Postgres `REFERENCES`
  guarantee — app-level integrity is the future repos' responsibility (tracked).
- **Refresh rotation is optimistic-locking** (`RotateRefreshToken` matches the
  old hash + non-expired): a concurrent double-refresh has one winner, one
  `401`. Intended.
- **No frontend auth UI here** — `apps/web` gains only devDeps + `e2e/`.

## Development approach

Datastore first (nothing lands on Mongo until the app boots against it) →
auth primitives → user model/repo → **integration-test that repo (Docker) before
anything sits on it** → auth service + handlers → API E2E → CI/skill → docs. Each
task's gate is green before the next starts.

---

### Task 0: Architecture decision record — MongoDB over Postgres

**Files:**
- Add: `docs/adr/0001-mongodb.md`
- Modify: `CLAUDE.md` ("Read these first" list)

- [x] `docs/adr/0001-mongodb.md`: a short ADR (Context / Decision / Consequences)
      recording **why MongoDB, not Postgres** for this product — the team
      standardizes on MongoDB (the user's working stack), a single fluently-operated
      datastore beats a second engine, and the document model fits an evolving user
      profile ("add fields gradually" without migrations). **Accepted risks**
      (explicit): no foreign keys → app-level referential integrity; per-user data
      scoping enforced in code; manual index management. **Timing**: done now,
      before concrete repos/feature logic make it expensive. Note the conservative
      alternative considered and rejected (keep Postgres + add auth on top).
- [x] `CLAUDE.md`: add a one-line pointer to `docs/adr/0001-mongodb.md` in the "Read
      these first" list.
- [x] **gate:** `docs/adr/0001-mongodb.md` exists and the `CLAUDE.md` link resolves
      (`grep -q '0001-mongodb' CLAUDE.md`). No code in this task.

### Task 1: Datastore swap Postgres → MongoDB — infra + storage layer

**Files:**
- Modify: `docker-compose.yml`, `Makefile`, `.env.example`
- Modify: `apps/api/go.mod` (+ `go.sum`), `apps/api/pkg/config/config.go`, `apps/api/internal/app/app.go`
- Add: `apps/api/internal/storage/mongo.go`
- Delete: `apps/api/internal/storage/db.go`, `apps/api/internal/storage/migrations/0001_init.sql` (+ the empty `migrations/` dir)
- Modify: `apps/api/cmd/devserver/main.go`, `apps/api/cmd/server/main.go`

- [x] `docker-compose.yml`: replace the `postgres` service (`:6-21`) with `mongo:8`
      (`docker.io/library/mongo:8`, `27017:27017`, volume `mongo_data:/data/db`,
      healthcheck `["CMD","mongosh","--quiet","--eval","db.adminCommand('ping')"]`).
      Update the top comment and `volumes:` (`postgres_data` → `mongo_data`). Leave
      `dragonfly` + `ollama` profile untouched.
- [x] `Makefile:7-8`: `up`/`down` help text "postgres + dragonfly" → "mongo + dragonfly".
- [x] `.env.example`: drop `DATABASE_URL`; add a `# MongoDB` section with
      `MONGO_URI=mongodb://localhost:27017` and `MONGO_DB=syllable`. (JWT vars land in Task 5.)
- [x] `apps/api/go.mod`: remove `github.com/jackc/pgx/v5` (+ indirect pgpassfile/
      pgservicefile/puddle); add `go.mongodb.org/mongo-driver/v2 v2.5.0`; `go mod tidy`.
- [x] `config.go`: replace `DatabaseURL` (`:12`) with `MongoURI`
      (`env:"MONGO_URI" envDefault:"mongodb://localhost:27017"`) + `MongoDB`
      (`env:"MONGO_DB" envDefault:"syllable"`). Rest of `Config` unchanged.
- [x] `internal/app/app.go`: `Deps{Cfg, Mongo *mongo.Client, DB *mongo.Database,
      Redis *redis.Client}`. `New(ctx)`: `mongo.Connect(options.Client().ApplyURI(
      cfg.MongoURI))` (**no Ping** — keep the current non-pinging startup contract),
      `db := client.Database(cfg.MongoDB)`. `Close()`: `client.Disconnect` (short
      timeout) + close Redis. `Ping(ctx)`: `d.Mongo.Ping(ctx, nil)` then
      `d.Redis.Ping`, same wrapped-error shape so `handlers_health.go` is untouched.
- [x] `internal/storage/mongo.go` (replaces `db.go`): drop the embedded SQL +
      `Migrate`; add collection-name constants (`CollectionUsers`… =
      `"users"`/`"exercises"`/`"sessions"`/`"attempts"`/`"sound_progress"`) and a
      no-op `EnsureIndexes(ctx, *mongo.Database) error` hook (the users email index
      is owned by `internal/auth.EnsureIndexes`, added in Task 3/5). Keep `repos.go`
      unchanged.
- [x] `cmd/devserver/main.go` / `cmd/server/main.go`: replace
      `storage.Migrate(ctx, deps.DB)` with `storage.EnsureIndexes(ctx, deps.DB)`;
      keep devserver "warn & continue" vs server "fatal". `cmd/worker/main.go`
      unchanged.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green, AND
      (documented) `make up && (cd apps/api && go run ./cmd/devserver &) && sleep 2
      && curl -sf localhost:3000/api/health` → `{"status":"ok"}` against Mongo.

### Task 2: Auth primitives — bcrypt + JWT/opaque tokens

**Files:**
- Add: `apps/api/pkg/auth/{password.go,jwt.go,token.go,password_test.go,jwt_test.go,token_test.go}`
- Modify: `apps/api/go.mod` (add `golang.org/x/crypto v0.49.0`, `github.com/golang-jwt/jwt/v5 v5.3.1`)

- [x] `password.go`: `HashPassword`/`VerifyPassword` verbatim from
      `studio/backend/pkg/auth/password.go:9-22` (bcrypt DefaultCost).
- [x] `jwt.go`: from `studio/backend/pkg/auth/jwt.go`, trimmed — `Claims{
      jwt.RegisteredClaims; Email string}`, `AccessTokenParams{UserID, Email}`,
      `GenerateAccessToken`, `ParseAccessToken`, `ParseAccessTokenUnverifiedExpiry`,
      `GenerateRefreshToken` (32 rand bytes hex). Drop org/role claims.
- [x] `token.go`: `HashToken`/`VerifyToken` verbatim from
      `studio/backend/pkg/auth/token.go` (SHA-256 hex + `subtle.ConstantTimeCompare`).
- [x] Unit tests: password round-trip + wrong-password reject; access-token
      round-trip + tampered-secret reject + unverified-expiry accepts an expired
      token; refresh token = 64 hex chars, non-deterministic; `HashToken`/
      `VerifyToken` round-trip.
- [x] **gate:** `cd apps/api && go test ./pkg/auth/...` green.

### Task 3: User model + Mongo user repository (no fatal, index via EnsureIndexes)

**Files:**
- Add: `apps/api/internal/auth/{model.go,repository.go,mongo_repository.go,normalize.go}`

- [x] `model.go`: the lean `User` doc (see Decisions) mirroring
      `studio/backend/internal/auth/model.go:20-33`, stripped to the agreed fields.
- [x] `normalize.go`: `func NormalizeEmail(s string) string { return
      strings.ToLower(strings.TrimSpace(s)) }`.
- [x] `repository.go`: the `Repository` interface — `CreateUser`, `GetUserByEmail`,
      `GetUserByID`, `DeleteUser`, `UpdateRefreshToken`, `RotateRefreshToken`,
      `ClearRefreshToken` (mirrors `studio/.../repository.go:16-26` minus profile methods).
- [x] `mongo_repository.go`: port from `studio/backend/internal/auth/mongo_repository.go`
      with two v2 changes: (a) **no** `MustNewMongoRepository` and **no** index
      creation in the constructor — `NewMongoRepository(coll *mongo.Collection)
      *MongoRepository` (or `(db)` → `db.Collection("users")`) is pure; add a
      package-level `EnsureIndexes(ctx, db *mongo.Database) error` that creates the
      unique `email` index (`:33-39`). (b) `CreateUser` and `GetUserByEmail`
      **normalize the email** (`NormalizeEmail`) before insert/lookup, so the stored
      value and the index key are always normalized. Keep `CreateUser` setting
      `created_at`/`updated_at`, mapping `mongo.IsDuplicateKeyError` →
      `ErrDuplicateEmail`; keep `GetUserByID`/`DeleteUser`/`UpdateRefreshToken`/
      `RotateRefreshToken`/`ClearRefreshToken` (`:179-249`) and sentinels
      `ErrDuplicateEmail`/`ErrUserNotFound`/`ErrRefreshTokenRotated` (drop the
      `applyDefaults()` calls — nothing to default).
- [x] **gate:** `cd apps/api && go build ./...` green.

### Task 4: Go integration tests for the user repository (testcontainers, build-tagged)

**Files:**
- Add: `apps/api/internal/testutil/mongo.go`
- Add: `apps/api/internal/auth/mongo_repository_integration_test.go` (`//go:build integration`)
- Modify: `apps/api/go.mod` (add `testcontainers-go v0.42.0` + `modules/mongodb v0.42.0`)
- Modify: `Makefile` (add `test-integration`)

- [x] `internal/testutil/mongo.go`: port `StartMongo`/`StopSharedMongo` from
      `studio/backend/pkg/testutil/containers.go:31-82` — a `sync.Once`-shared
      `mongo:8.0.16` testcontainer per binary, `containerStartTimeout = 8*time.Minute`.
      Add `NewTestDatabase(ctx, t, client) *mongo.Database` returning a fresh
      randomly-named DB per test (`fmt.Sprintf("syllable_test_%d", <passed-in seed>)`
      — take the seed as an arg or use `t.Name()`; do NOT rely on wall-clock if the
      harness forbids it). Gate this file behind `//go:build integration`.
- [x] `mongo_repository_integration_test.go` (`//go:build integration`): via
      `testutil.StartMongo` + fresh DB per test + a `TestMain` calling
      `StopSharedMongo()` after `m.Run()`, run `auth.EnsureIndexes` then assert:
      `CreateUser`→`GetUserByEmail` round-trips (id + timestamps set); a duplicate
      email (including a case/space variant, proving normalization) →
      `ErrDuplicateEmail`; missing user → `ErrUserNotFound`; `UpdateRefreshToken`
      then `RotateRefreshToken` with the right old hash succeeds, with a stale hash
      → `ErrRefreshTokenRotated`.
- [x] `Makefile`: add `test-integration: cd apps/api && go test -tags integration ./...`
      (leave `test` as the fast, untagged suite). CI runs both.
- [x] **gate:** `cd apps/api && go test -tags integration ./internal/auth/...` green
      (**requires Docker**; if unavailable, stop and report — do not skip).

### Task 5: Auth service + HTTP handlers + JWT config

**Files:**
- Add: `apps/api/internal/auth/service.go`
- Add: `apps/api/internal/api/{handlers_auth.go,handlers_auth_test.go}`
- Modify: `apps/api/internal/api/router.go`, `apps/api/pkg/config/config.go`
- Modify: `apps/api/cmd/devserver/main.go`, `apps/api/cmd/server/main.go`
- Modify: `.env.example`
- Add: `apps/api/pkg/config/config_test.go`

- [x] `config.go`: add `JWTSecret` (`env:"JWT_SECRET" envDefault:"dev-insecure-change-me"`),
      `JWTAccessTTL` (`env:"JWT_ACCESS_TTL" envDefault:"15m"`), `JWTRefreshTTL`
      (`env:"JWT_REFRESH_TTL" envDefault:"168h"`). `.env.example`: add a `# JWT`
      section with the three vars + a comment that the default `JWT_SECRET` is
      local-dev-only and must be overridden in real deployments.
- [x] `config_test.go`: `TestLoadDefaults` unsets the env and asserts the Mongo/JWT/
      Redis/CORS defaults — proves a fresh clone with no `.env` boots sanely.
- [x] `service.go`: `Service{repo, jwtSecret, accessTTL, refreshTTL}` +
      `NewService(...)`, the `UserResponse`/`AuthResult` structs (with JSON tags per
      Decisions), and `Register`/`Login`/`Refresh`/`Logout`/`Me`. Adapt
      `studio/backend/internal/auth/service.go` minus org/membership/invitation:
      normalize email in `Register`/`Login`; hash password then `CreateUser`
      (`ErrDuplicateEmail` → exported `ErrEmailTaken`); login `GetUserByEmail`+
      `VerifyPassword`, both failures → `ErrInvalidCredentials`; refresh via
      `ParseAccessTokenUnverifiedExpiry` + stored-hash check + `RotateRefreshToken`
      (`ErrInvalidToken`/`ErrTokenExpired`); logout best-effort `ClearRefreshToken`
      (never errors the request); `me` via strict `ParseAccessToken` + `GetUserByID`;
      `generateAndStoreTokens`/`rotateTokens` using `pkg/auth` + `HashToken`; default
      `DisplayName` from the email local part when not supplied (`emailLocalPart`,
      `:585-595`).
- [x] `handlers_auth.go`: thin chi handlers `handleRegister/handleLogin/handleRefresh/
      handleLogout/handleMe`, reusing `writeJSON` (`handlers_health.go:25-29`). Map
      errors to status: domain sentinels → 409/401/400; **missing/failed Mongo
      connection → 503** (a small `isUnavailable(err)` check on the driver's
      connection/timeout errors, not a blanket 500). `handleRegister` validates
      email present + password byte-length 8..72 (no trim) → 400. `handleMe` parses
      `Authorization: Bearer <token>` (local helper adapted from
      `studio/backend/pkg/auth/middleware.go:14-24`).
- [x] `router.go`: `NewRouter(d *app.Deps, authSvc *auth.Service, opts Options)`;
      mount the five `/api/auth/*` routes next to `/api/health`.
- [x] `cmd/devserver/main.go` / `cmd/server/main.go`: after
      `storage.EnsureIndexes`, call `auth.EnsureIndexes(ctx, deps.DB)` under the
      **same warn(devserver)/fatal(server)** policy; construct
      `repo := auth.NewMongoRepository(deps.DB.Collection(storage.CollectionUsers))`
      and `authSvc := auth.NewService(repo, deps.Cfg.JWTSecret, deps.Cfg.JWTAccessTTL,
      deps.Cfg.JWTRefreshTTL)`; pass `authSvc` into `NewRouter`. (Construction never
      touches the DB, so devserver still boots when Mongo is down; `/api/auth/*`
      then return 503.)
- [x] `handlers_auth_test.go`: table-driven against an in-memory fake `Repository`
      (no Docker): register → 201 with both tokens; duplicate → 409; short/empty
      password → 400; login bad password → 401; `me` without header → 401; a fake
      returning a connection error → 503.
- [x] Curl smoke (documented): `POST /api/auth/register {email,password}` → 201 with
      `user`/`access_token`/`refresh_token`.
- [x] **gate:** `cd apps/api && go build ./... && go test ./...` green (fast suite),
      and the curl smoke returns 201.

### Task 6: Playwright E2E harness — API-level register spec

**Files:**
- Modify: `apps/web/package.json`
- Add: `apps/web/playwright.config.ts`, `apps/web/e2e/helpers/{api.ts,auth.ts}`, `apps/web/e2e/auth/register.spec.ts`

- [x] `package.json`: devDep `"@playwright/test": "1.60.0"`, script
      `"test:e2e": "playwright test"`.
- [x] `playwright.config.ts`: port from `studio/frontend/playwright.config.ts` but
      **require only `E2E_API_URL`** (throw if missing); `E2E_FRONTEND_URL` optional
      → set `use.baseURL` only when present. Single `chromium` project (drop the
      registration-disabled/prod projects).
- [x] `e2e/helpers/api.ts`: `API_BASE` from `E2E_API_URL` (verbatim from studio).
- [x] `e2e/helpers/auth.ts`: API-level — `TEST_PASSWORD`, `uniqueEmail()` (from
      `studio/.../auth.ts:5-7`), and `registerViaApi(request, opts)` POSTing
      `/api/auth/register` via Playwright's `request` fixture (no `page.goto`, no
      `localStorage`).
- [x] `e2e/auth/register.spec.ts`: register fresh email → 201 (+ `user.email`,
      non-empty tokens); same email again → 409; login → 200 with tokens; `me` with
      `Authorization: Bearer <access>` → 200 matching email.
- [x] **gate:** with Mongo (`make up`) + devserver running, from `apps/web`:
      `E2E_API_URL=http://localhost:3000 npx playwright test` green. `npm run build`
      stays green.

### Task 7: run-e2e skill + CI

**Files:**
- Add: `.claude/skills/run-e2e/{SKILL.md,scripts/run_e2e.sh}`, `.github/workflows/e2e.yml`

- [x] `scripts/run_e2e.sh`: port the shape of
      `studio/.claude/skills/run-e2e/scripts/run_e2e.sh` — flag parsing, the
      `compose()` wrapper, `http_ok`/`wait_for`, and the **stale-devserver kill by
      the bare word `devserver`** (`:69-82`). **Drop** the provider-emulator bring-up
      **and Vite** (the API-level suite needs neither; note where Vite is re-added
      when UI specs land). Bring up `mongo`+`dragonfly` (`docker compose up -d`),
      run `go run ./cmd/devserver` (from `apps/api`), then `E2E_API_URL=... npx
      playwright test --project=chromium --reporter=line` (from `apps/web`).
- [x] `SKILL.md`: mirror `.claude/skills/local-dev/SKILL.md`'s frontmatter; explain
      when to use `run-e2e` (whole stack + browser) vs `local-dev` (everyday loop).
- [x] `.github/workflows/e2e.yml`: one job — checkout, Go 1.25 + Node 20, `docker
      compose up -d` (mongo+dragonfly), wait for Mongo health, run
      `make test-integration` (Go integration layer) AND the devserver + API-level
      Playwright suite, upload the HTML report on failure. Single stack, no matrix.
- [x] **gate:** `run_e2e.sh` brings the stack up and the suite passes locally
      (requires Docker; if unavailable, `shellcheck`/arg-parse check only and report
      the gate blocked — not green).

### Task 8 (final): Docs sweep + archival

**Files:**
- Modify: `docs/{tech-debt.md,data-model.md,architecture.md,api.md,edge-cases.md,techstack.md}`, `CLAUDE.md`, `README.md`
- Modify: `.claude/skills/local-dev/SKILL.md` **and** `.claude/skills/local-dev/scripts/local-dev.sh`
- Add: `docs/testing.md`
- Move: this plan → `docs/plans/completed/2026-07-15-mongo-auth-testing.md`

- [x] `tech-debt.md`: rewrite the "Postgres, not SQLite" decision row to
      "standardized on MongoDB; Postgres removed" + why. Move the "Auth/multi-user"
      row to reflect registration/login/refresh/logout/me now exist, leaving genuine
      follow-ups: password reset, email verification, auth rate-limiting,
      **multi-device sessions (`auth_sessions`) — currently one refresh token per
      user**, and per-user data scoping. Add rows for the insecure `JWT_SECRET`
      default and Mongo's lack of FK integrity.
- [x] `data-model.md`: "Postgres schema" → "MongoDB collections"; five collections
      as BSON docs (users = the lean skeleton; ids are `ObjectID`; no
      `REFERENCES`/UUID-PK language); note normalized-email unique index.
- [x] `architecture.md`: swap every Postgres mention for Mongo; add the `/api/auth`
      call-flow trace (register → normalize+hash+store → issue tokens; refresh →
      rotate) in the existing trace style.
- [x] `api.md`: move `/api/auth/*` from "Planned" to "Live today" with the Task-5
      contracts (incl. 400/401/409/503); update the "No auth yet" line.
- [x] `edge-cases.md`: rewrite #6 "Auth is absent" → "Auth is present but minimal"
      (open registration; insecure JWT default; one refresh token per user; per-user
      data isolation still unenforced).
- [x] `techstack.md`: `pgx`/`Postgres 17` → `mongo-driver/v2`/`MongoDB 8`; add
      `golang-jwt/jwt/v5`, `golang.org/x/crypto`, `testcontainers-go` (+ mongodb
      module), `@playwright/test`; document `make test` (fast) vs
      `make test-integration` (Docker); update `make up`/`make dev` wording.
- [x] `CLAUDE.md`: "Local run" → `make up` starts "mongo + dragonfly", `/api/health`
      "pings Mongo + Redis"; drop "no auth yet" (keep "no cloud dependency"); add a
      one-line note that `make test-integration`/E2E need Docker.
- [x] `README.md`: Stack Storage row Postgres → MongoDB; Quick start `make up`
      comment "mongo + dragonfly".
- [x] `.claude/skills/local-dev/SKILL.md` **and** `scripts/local-dev.sh`: replace the
      "postgres + dragonfly" wording (both the SKILL description/table and the
      script's `help`/`up` text) with "mongo + dragonfly".
- [x] `docs/testing.md` (new): the two-layer strategy — fast Go unit tests
      (`make test`, no Docker) vs `//go:build integration` testcontainers tests
      (`make test-integration`, Docker); Playwright E2E (`apps/web/e2e`, API-level
      today, needs `make up` + devserver, run via `.claude/skills/run-e2e`); when to
      add which; the CI wiring (`.github/workflows/e2e.yml`).
- [x] Move this plan to `docs/plans/completed/2026-07-15-mongo-auth-testing.md`.
- [x] **gate:** all internal doc links resolve; `cd apps/api && go build ./... &&
      go test ./...` green; the completed file exists and this plan is no longer active.

## Verification

From a clean checkout:

```sh
cp .env.example .env
make up                                   # mongo + dragonfly
cd apps/api && go build ./... && go test ./...          # fast unit suite (no Docker)
go test -tags integration ./...                         # testcontainers Mongo (Docker)
go run ./cmd/devserver &                                # :3000
curl -sf localhost:3000/api/health                      # {"status":"ok"}
curl -s -X POST localhost:3000/api/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"verify@example.com","password":"Password123!"}'   # 201 + user + tokens
curl -s -X POST localhost:3000/api/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"VERIFY@example.com","password":"Password123!"}'   # 409 (normalized dup)
```

Then the API-level E2E (no Vite needed):

```sh
cd apps/web && E2E_API_URL=http://localhost:3000 npx playwright test --project=chromium
```

Or via the skill: `.claude/skills/run-e2e/scripts/run_e2e.sh`. See
[techstack.md](../techstack.md) for the command reference and
[testing.md](../testing.md) (added in Task 8) for the two-layer strategy.
