# ADR 0001: MongoDB over Postgres

Status: accepted (2026-07-15)

## Context

The iteration-1 skeleton was wired for Postgres, but the storage layer is still
interfaces only (`internal/storage/repos.go`) and only `/api/health` touches the
DB — no SQL, no concrete repos, no feature logic sits on it yet. Before building
user registration (bcrypt + JWT) and any real read/write flows, we have to commit
to a datastore. Once concrete repos and feature code exist, swapping engines gets
expensive, so the decision is made now, while the blast radius is app wiring plus
docs only.

The team standardizes on MongoDB: it is the datastore the author operates fluently
day to day. A single engine run with confidence beats a "better-on-paper" second
engine that adds operational surface no one here runs as smoothly.

## Decision

Use **MongoDB** (`go.mongodb.org/mongo-driver/v2`) as the sole datastore. Remove
Postgres entirely — no polyglot persistence. The five current tables become five
collections (`users`, `exercises`, `sessions`, `attempts`, `sound_progress`).

Reasons:

- **One fluently-operated datastore.** The team's working stack is MongoDB; a
  single store operated well beats a second engine that is only better in theory.
- **Document model fits an evolving user profile.** The profile grows field by
  field (display name today, preferences/progress metadata later). A document
  store lets us add fields gradually with no schema migration ceremony.
- **Timing.** Repos are stubs and only `/api/health` reads the DB, so the swap is
  cheap now and would not be later.

## Consequences

Accepted risks, made explicit so future work owns them:

- **No foreign keys.** Cross-collection references (`sessions.user_id`,
  `attempts.session_id`, `sound_progress.user_id`) lose Postgres `REFERENCES`
  guarantees. Referential integrity becomes the application's responsibility.
- **Per-user data scoping enforced in code.** Without row-level constraints, every
  query that reads user-owned data must filter by owner in the repository layer;
  there is no database backstop.
- **Manual index management.** Indexes (starting with the unique, normalized
  `users.email`) are created explicitly via `EnsureIndexes` rather than declared
  in a migration.

These are tracked in [tech-debt.md](../tech-debt.md).

## Alternatives considered

- **Keep Postgres and add auth on top (conservative option).** Rejected: it keeps
  an engine the team does not operate day to day, spends the cheap-swap window on
  the wrong store, and buys relational guarantees this skeleton does not yet need.
  The referential-integrity and scoping work MongoDB defers to the app is small at
  this scale and worth the operational simplicity of one familiar datastore.
