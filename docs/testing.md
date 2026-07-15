# Testing

Two Go test layers plus a Playwright E2E suite. The split is deliberate: the fast
layer is the default you run constantly (no Docker), and the slower layers prove the
things a fake cannot — real Mongo behavior and the cross-service HTTP contract.

## Layer 1 — fast Go unit tests (no Docker)

```sh
make test            # cd apps/api && go test ./...
```

The untagged suite. It never touches Docker or the network and covers:

- **primitives** (`pkg/auth`) — bcrypt hash/verify, HS256 JWT round-trips,
  opaque-token hashing;
- **the auth service** (`internal/auth`) against an in-memory fake `Repository` —
  register/login/refresh/logout/me flows, rotation, and the domain sentinels
  (`ErrEmailTaken`, `ErrInvalidCredentials`, `ErrInvalidPassword`, …);
- **handler transport mapping** (`internal/api`) — that each sentinel maps to the
  right HTTP status (400/401/409/503) and nothing leaks a bare 500.

This is what CI and your inner loop run on every change.

## Layer 2 — Go integration tests (testcontainers, Docker)

```sh
make test-integration    # cd apps/api && go test -tags integration ./...
```

Guarded by `//go:build integration`, so `make test` never compiles them. Each test
gets a **fresh, uniquely-named Mongo database** from a `sync.Once`-shared
`testcontainers` Mongo (`internal/testutil/mongo.go`) and drops it on cleanup. This
layer exercises the real Mongo repositories — for `internal/auth` the unique
normalized-email index, duplicate-key mapping, and refresh-token rotation; for
`internal/attempts` the `Create`/`GetForUser` round-trip, the `ListByUserAndDay` range
filter, `SetRating` returning the updated doc, and **owner isolation** (user B's
read/rate of user A's attempt → `ErrNotFound`) — behavior a fake can only
approximate. **Needs Docker**; if Docker is unavailable, stop and report rather than
skip.

## Layer 3 — Playwright E2E (whole stack)

Lives in [`apps/web/e2e`](../apps/web/e2e), in two flavors, each test isolated by a
`uniqueEmail()`:

- **API-level** specs drive `/api/*` through Playwright's `request` fixture (no browser
  page). `e2e/auth/register.spec.ts` covers register → duplicate → login → me;
  `e2e/attempts/attempts.spec.ts` covers the training-loop contract — create attempt
  (a >256B synthetic blob) → assert no `recording_path` → rate → `GET /api/progress`
  reflects it — plus owner isolation (a second user sees `total:0` and gets `404`
  rating the first user's attempt). These need `E2E_API_URL`.
- **UI** specs drive a real browser page and need `E2E_FRONTEND_URL` (the running
  SvelteKit frontend). `e2e/ui/dashboard.spec.ts` registers via the API, then
  logs in through the page and asserts the `/dashboard` landing + the display name;
  it skips itself when no frontend URL is set. A real mic can't be driven in E2E, so
  attempt creation stays API-level.

Both need the real stack up — `make up` (Mongo + Dragonfly) plus the Go devserver and,
for the UI specs, Vite.

Run it via the [`run-e2e`](../.claude/skills/run-e2e/SKILL.md) skill, which brings up
infra, the devserver, and Vite, waits for both, and runs the whole suite. Manually:

```sh
make up
(cd apps/api && go run ./cmd/devserver &)
(cd apps/web && npm run dev &)
cd apps/web && E2E_API_URL=http://localhost:3000 \
  E2E_FRONTEND_URL=http://localhost:5173 npx playwright test --project=chromium
```

Omit `E2E_FRONTEND_URL` to run only the API-level specs (the UI specs skip themselves).

## When to add which

- **Anything DB-shaped** (a new collection, index, query, or write path) → a Layer-2
  Go integration test against real Mongo. Don't prove storage behavior with a fake.
- **Cross-service HTTP contracts** (a new endpoint's request/response shape and
  status codes as a client sees them) → a Layer-3 E2E spec.
- **Everything else** (pure logic, validation, transport mapping) → a Layer-1 unit
  test with a fake — keep the default suite fast.

## CI

[`.github/workflows/e2e.yml`](../.github/workflows/e2e.yml) runs both server-side
layers in one job: it starts Mongo + Dragonfly, runs `make test-integration`
(Layer 2), then boots the devserver and runs the API-level Playwright suite
(Layer 3), uploading the HTML report on failure.

See [techstack.md](./techstack.md) for the full command reference and
[api.md](./api.md) for the endpoint contracts these tests assert.
