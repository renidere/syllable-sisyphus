# API

The HTTP + WebSocket contract exposed by `apps/api`. Handlers are thin
([architecture.md](./architecture.md)); the base path is `/api`. CORS allow-list is
`CORS_ORIGINS`. Auth is present but minimal — open registration, one refresh token per
user. **Attempts and progress are owner-scoped** (a read/write of another user's
attempt is the same 404 as missing); the other collections are not yet scoped
([edge-cases.md](./edge-cases.md) #6).

## Live today

| Method | Path                        | Notes                                          |
| ------ | --------------------------- | ---------------------------------------------- |
| GET    | `/api/health`               | `{"status":"ok"}`; 503 `degraded` if a dep is down |
| POST   | `/api/auth/register`        | `201 {user, access_token, refresh_token}`; 400 bad input, 409 duplicate email, 503 DB down |
| POST   | `/api/auth/login`           | `200 {user, access_token, refresh_token}`; 401 bad credentials, 503 DB down |
| POST   | `/api/auth/refresh`         | `200 {user, access_token, refresh_token}`; 401 invalid/expired/rotated, 503 DB down |
| POST   | `/api/auth/logout`          | always `200 {"message":"logged out"}` (best-effort clears the stored refresh hash) |
| GET    | `/api/auth/me`              | `Authorization: Bearer <access>` → `200` user; 401 missing/invalid/expired, 503 DB down |
| GET    | `/api/exercises`            | **public** — `200 [Exercise]` from the JSON corpus (served from files, not Mongo) |
| GET    | `/api/exercises/{id}`       | **public** — `200 Exercise`; 404 unknown id |
| POST   | `/api/attempts`             | **auth** — multipart `exercise_id` + `audio` → `201 {id, exercise_id, rating, created_at}`; 400 bad/missing/oversize file, 404 unknown exercise, 401 no token, 503 DB down |
| PATCH  | `/api/attempts/{id}/rating` | **auth, owner-scoped** — `{rating}` → `200` attempt DTO; 400 bad rating, 404 not owned/missing, 401 no token |
| GET    | `/api/progress?day=`        | **auth** — `200 {day, clear, weak, repeat, unrated, total}` for that user's `day` (UTC); 400 bad `day` |
| POST   | `/api/test/enqueue-sample`  | **devserver only** — pushes a sample analysis job |

### Attempts + progress contract

The attempt DTO deliberately **omits** `recording_path` (server-only, never leaves the
machine) and the owner `user_id`. All three attempt/progress endpoints require
`Authorization: Bearer <access>`; attempts are **owner-scoped** — a rate or read of an
attempt owned by another user returns the same `404` as a missing one (no existence
leak, never a `403`). There is **no public attempts-list endpoint** — progress is the
only aggregate read.

```
POST  /api/attempts        multipart: exercise_id, audio   (webm/ogg, 256B..15MiB)
  201 { id, exercise_id, rating: "", created_at }   (recording_path is NOT serialized)
  400 missing/too-small/too-large/unsupported audio · 404 unknown exercise_id
  A best-effort analysis job is enqueued; nothing blocks on it, no status is stored.

PATCH /api/attempts/{id}/rating   { rating: "clear" | "weak" | "repeat" }
  200 { id, exercise_id, rating, created_at }
  400 invalid rating · 404 not the caller's attempt (or missing)

GET   /api/progress?day=YYYY-MM-DD    (empty day → server's UTC today)
  200 { day, clear, weak, repeat, unrated, total }   (verdict COUNTS, never a %)
  400 malformed day
  DayRange is UTC; the client sends its LOCAL calendar date so "Сегодня" stays right
  near local midnight (accepted mismatch, see edge-cases.md).
```

`rating` is `"clear" | "weak" | "repeat"` (засчитано / сомнительно / повторить). A
fresh attempt has `rating: ""` until rated.

### Auth contract

All bodies are JSON. When Mongo is unreachable, every `/api/auth/*` endpoint returns
**503** (an infrastructure error), never 500. Domain errors keep their codes.

```
POST /api/auth/register  { email, password, display_name? }
  201 { user, access_token, refresh_token }
  400 invalid email or password (password must be 8..72 bytes, never trimmed)
  409 email already registered (email is normalized: lower-cased + trimmed, so
      VERIFY@x.com and verify@x.com are the same account)

POST /api/auth/login     { email, password }
  200 { user, access_token, refresh_token }
  401 invalid credentials (never leaks whether email or password was wrong)

POST /api/auth/refresh   { access_token, refresh_token }
  200 { user, access_token, refresh_token }   (a rotated pair)
  401 invalid/expired/already-rotated
  The (possibly EXPIRED) access_token identifies the user; its HS256 signature IS
  verified (a bad/absent signature or non-HS256 alg is rejected), only the `exp`
  claim is ignored. The refresh_token is checked against the stored hash and rotated;
  a replayed old refresh token loses the optimistic swap and gets 401.

POST /api/auth/logout    { access_token? }   (body optional)
  200 { "message": "logged out" }             (always; clears the refresh hash if any)

GET  /api/auth/me        header: Authorization: Bearer <access_token>
  200 user                                    (strict parse — expired token → 401)
  401 missing/invalid/expired access token
```

Tokens: access = HS256 JWT (`JWT_ACCESS_TTL`, default 15m); refresh = opaque 32-byte
hex string (`JWT_REFRESH_TTL`, default 168h), stored only as a SHA-256 hash — **one
active refresh token per user** (a new login/refresh overwrites the previous one).

## Planned (later iterations)

Sessions:

```
POST /api/sessions            → { session_id, plan: [ {type, exercise_id}, ... ] }
GET  /api/sessions/{id}/next  → the next exercise in the plan
```

Attempt analysis (the worker-result loop — attempts exist today, but analysis
status/scores are not yet surfaced):

```
GET  /api/attempts/{id}/analysis
                              → { status, scores, feedback }   (feedback via CoachAgent)
```

Live feedback (WebSocket):

```
/ws/live   client → { type:"audio_metrics", rms, peak, speech }
           server → { type:"hint", message }        (loudness/tempo nudges)
```

## Conventions

- JSON bodies; responses are `application/json`.
- Errors return a JSON body with an `error` field and an appropriate status
  (422 validation, 503 dependency down, 502 upstream/provider).
- `analysis_status` transitions `queued → running → done | failed`
  ([data-model.md](./data-model.md)).
- Scores follow the coarse-verdict rule — never a fake precise percentage
  ([scoring.md](./scoring.md)).
