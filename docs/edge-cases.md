# Edge cases

The landmines. Read before changing analysis, scoring, or storage.

## 1. ASR can be right on bad diction (and wrong on good)

Whisper-class ASR is robust — it often recognizes the intended word even when the
diction is poor, and occasionally mis-hears clean speech. **Never make ASR the sole
judge of pronunciation.** Use it as a sanity check (right text? word missing?) and
combine it with alignment + acoustic features. Surface uncertainty as
`сомнительно` / `не удалось оценить`, not a confident verdict.

## 2. Forced alignment drifts

Forced alignment assumes the audio matches the expected text and is clean. On noisy,
clipped, or very short clips the phone boundaries drift, so a "weak final consonant"
may be an alignment artifact, not the speaker. Treat timings as **hints**, require a
minimum audio quality before trusting them, and prefer conservative verdicts when the
alignment confidence is low.

## 3. A bad mic poisons scoring

Low volume, clipping, background noise, or being far from the mic all look like bad
diction to the pipeline. The recording-quality gate ([scoring.md](./scoring.md),
stage 2 of the [pipeline](./audio-pipeline.md)) MUST run first: an unusable recording
degrades to `не удалось оценить`, never to a low diction score. Punishing the user
for hardware destroys trust in the feedback.

## 4. Voice data is sensitive

Recordings are personal. Keep the design local-first: audio stays under
`data/recordings/` (git-ignored), nothing is sent to the cloud by default, the user
can delete all recordings and export their progress. If cloud ASR/LLM is ever added,
it must be explicit opt-in, per-recording.

## 5. Don't over-promise precision

The product's honesty is the point: "in these 3 words the ending faded" beats a
magic "diction 82%". A fake precise percentage implies a certainty the pipeline does
not have. Enforced by the Coach prompt ([llm-agents.md](./llm-agents.md)) — keep it
that way in the UI too.

## 6. Auth is present but minimal

There is real authentication now (register/login/refresh/logout/me, bcrypt + JWT),
but it is deliberately lean and not yet safe to expose to a hostile network:

- **Registration is open** — anyone reachable can create an account. No email
  verification, no rate-limiting, no invitation gate yet.
- **The default `JWT_SECRET` is insecure** (`dev-insecure-change-me`) so a fresh clone
  boots with no `.env`. `cmd/server` refuses to start with it, but **any real
  deployment must override `JWT_SECRET`**.
- **One refresh token per user.** Logging in on device B silently invalidates device
  A's refresh token; multi-device sessions are a tracked follow-up (an `auth_sessions`
  collection).
- **Per-user data isolation is enforced for `attempts`, not yet elsewhere.**
  `attempts` reads/writes filter Mongo on `{_id, user_id}` together, so another user's
  attempt returns the **same `404` as missing** (never a `403`, no existence leak);
  `progress` is likewise owner-scoped. The remaining collections have no owner-scoped
  queries yet, and MongoDB has no foreign keys to backstop them — every future read of
  user-owned data must filter by owner in the repository the same way.

All of these are tracked in [tech-debt.md](./tech-debt.md).

## 7. Devserver-only routes must not ship

`/api/test/*` (e.g. `enqueue-sample`) exist only when
`Options{EnableTestRoutes: true}`, which only `cmd/devserver` passes. Never register
them in `cmd/server` / `cmd/worker`, and never rely on them from the web app.
