# Data model

MongoDB collections in the `syllable` database (`MONGO_DB`). Collection names are the
constants in `apps/api/internal/storage/mongo.go`. `users` (`internal/auth`) and
`attempts` (`internal/attempts`) have concrete repos today; the rest are documented
shapes their features will fill in. `exercises` is served from the JSON corpus, not
Mongo — the collection stays **unpopulated** this slice. Audio bytes are **not** in
the DB — they live under `RECORDINGS_DIR`; documents reference them by path.

## ID conventions

- `users._id`, `sessions._id`, `attempts._id`, `sound_progress._id` are `ObjectID`
  (a 24-char hex string in JSON).
- Cross-references `sessions.user_id`, `attempts.session_id`, `sound_progress.user_id`
  are `ObjectID` values pointing at those `_id`s.
- **Content ids are strings, not `ObjectID`:** `exercises._id` and
  `attempts.exercise_id` are the content id from the JSON corpus (e.g. `"rl_001"`,
  see [exercise-format.md](./exercise-format.md)).

MongoDB has **no foreign keys**: the cross-references above are plain fields, and
referential integrity plus per-user scoping are enforced in the repository layer, not
by the database (see [adr/0001-mongodb.md](./adr/0001-mongodb.md),
[tech-debt.md](./tech-debt.md)).

## Collections

`users` (the shipped lean skeleton — `internal/auth/model.go`):

```
{
  _id:                ObjectID,
  email:              string,      // normalized (lower-cased, trimmed); unique index
  password_hash:      string,      // bcrypt; never serialized to JSON
  display_name:       string,
  refresh_token_hash: string,      // one active refresh token per user; SHA-256 hash
  refresh_token_exp:  Date,
  created_at:         Date,
  updated_at:         Date
}
```

`exercises` (served from the `data/exercises/sounds/*.json` corpus, **not** seeded
into Mongo — the collection is unpopulated; content id, not `ObjectID`):

```
{
  _id:           string,           // content id, e.g. "rl_001"
  type:          string,
  title:         string,
  target_text:   string,
  target_sounds: [string],
  level:         int,
  metadata:      object
}
```

`sessions`:

```
{
  _id:          ObjectID,
  user_id:      ObjectID,          // → users._id
  plan_day:     int,
  started_at:   Date,
  finished_at:  Date,
  total_score:  number,
  summary:      object
}
```

`attempts` (a concrete owner-scoped repo today — `internal/attempts`):

```
{
  _id:             ObjectID,
  user_id:         ObjectID,       // → users._id; every read/write filters {_id, user_id}
  exercise_id:     string,         // → exercises._id (content id, e.g. "rl_001")
  recording_path:  string,         // server-only — `json:"-"`, NEVER returned to the client
  rating:          string,         // "" | "clear" | "weak" | "repeat" (manual verdict)
  created_at:      Date
}
```

The shipped attempt is deliberately lean: **`session_id` is dropped** (no sessions
this slice; attempts key on `user_id` + `exercise_id`) and **`analysis_status` /
`analysis` are not written** — attempt creation best-effort enqueues a stub analysis
job but stores no status; the cached-result fields return with the worker-result loop
([tech-debt.md](./tech-debt.md)). The client DTO is `{id, exercise_id, rating,
created_at}` only — `recording_path` and `user_id` never leave the server.

`sound_progress` (one document per user × sound_group × day):

```
{
  _id:            ObjectID,
  user_id:        ObjectID,        // → users._id
  sound_group:    string,
  day:            Date,
  level:          int,
  score:          number,
  attempts:       int,
  clear_count:    int,
  weak_count:     int,
  missing_count:  int
}
```

## Relationships

```
users 1─* attempts *─1 exercises      (attempts key on user_id; no session this slice)
users 1─* sessions                    (planned)
users 1─* sound_progress   (one document per user × sound_group × day)
```

These are references, not enforced constraints — see the ID-conventions note above.

## Indexes

- `users.email` — **unique**, on the normalized value, created by
  `internal/auth.EnsureIndexes` (invoked from `cmd/*`). There is no migration
  runner; indexes are created imperatively.
- `attempts.{user_id, created_at}` — **non-unique**, created by
  `internal/attempts.EnsureIndexes`; backs the owner-scoped day query behind
  `GET /api/progress`.

## Notes

- `attempts.analysis` caches the `models.AnalysisResult` the workers write to
  `data/analysis/<id>.json`, so a completed attempt is self-contained in one document.
- `sound_progress` is the source for progress charts and the `CurriculumAgent`
  ([llm-agents.md](./llm-agents.md)); it records the trained-vs-untrained transfer
  signal over time ([scoring.md](./scoring.md)).
- `users` and `attempts` have concrete owner-scoped repos; `sessions` and
  `sound_progress` remain repository **interfaces** (`internal/storage/repos.go`) whose
  concrete Mongo queries land with the features that need them.
