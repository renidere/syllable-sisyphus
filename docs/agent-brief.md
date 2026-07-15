# Executor brief

A fast onboarding memo for an **executor agent** picking up a plan in this repo.
Read this + the plan + the docs it names, then start. Do not read the whole repo.

## Your job

Execute a plan from [`plans/`](./plans/) **one task at a time**, in order. A task is
`### Task N` with `- [ ]` checkboxes and an explicit **gate** (a literal command).
You tick `- [x]` only when that task's gate is green — never because it "looks done".

**Recent plans** (all shipped, under [`plans/completed/`](./plans/completed/)): the web
frontend design system (tokens + 12 components + 3 mocked screens); the MongoDB
migration + user registration + testing foundation. New work starts from
[`plans/_template.md`](./plans/_template.md).

## Read first (≈5 min, in this order)

1. The plan file — the task list and gates you will execute.
2. [design-system.md](./design-system.md) — the finished tokens + component
   contracts the plan implements (props, files, states). The plan does not repeat it.
3. [scoring.md](./scoring.md) — the coarse-verdict rule (the #1 constraint below).
4. [../CLAUDE.md](../CLAUDE.md) — repo conventions + the "one rule".

Everything else in [`.`](.) is reference — open it only when a task points you there.

## Hard rules you cannot break

1. **Never render a numeric score/percentage** in the UI (no `73%`). Use the coarse
   verdicts (`засчитано / сомнительно / повторить / не удалось оценить`) and
   qualitative bands. This overrides any `74%`-style number drawn in
   `notes/design-references.md`. (`CLAUDE.md`, `scoring.md`)
2. **Components use only `var(--token)`** — never a raw hex except in
   `apps/web/src/lib/styles/tokens.css`. (`design-system.md`)
3. **No new npm/Go/Python dependencies.** Build with the existing stack.
4. **Svelte 5 runes** (`$props()` / `$state()`), one component per file.
5. **UI copy is Russian; code, comments, and docs are English.**
6. **Do not touch** the existing `/` health route or `src/lib/audio/recorder.ts`
   (still a stub — `RecordButton`/`WaveformPanel` stay presentational).

## The loop

```
pick the first unchecked Task
  → create/modify exactly the files it lists
  → run its gate:  cd apps/web && npm run check && npm run build
  → gate green? tick its - [x] boxes ; gate red? fix, do not tick
  → next Task
```

The **final task** updates docs and moves the plan to
[`plans/completed/`](./plans/completed/). Keep the build green at every step.

## Where things go (design-system plan)

```
apps/web/src/lib/styles/    tokens.css, global.css
apps/web/src/lib/types.ts   shared TS types (mirror models.go / exercise-format.md)
apps/web/src/lib/components/ the 12 components
apps/web/src/lib/mock/      per-screen fixtures (Russian copy from notes/design-references.md)
apps/web/src/routes/        +layout.svelte + design-tokens/ dashboard/ exercise/ result/
```

## Gotchas

- **Two verdict types, don't merge them:** per-repeat `AttemptState`
  (clear/weak/missing/unknown) vs whole-attempt `AttemptDecision`
  (pass/repeat/fail/unrated, mirrors `models.go`). (`design-system.md` #2)
- `MiniGameStage` slot `'pending'` (not attempted) ≠ `'unknown'` (evaluated, unclear).
- No lint/test runner is wired for `apps/web` — the gate is `check` + `build` only.

## If you get blocked

Stop and report. Do **not** guess on an ambiguous design decision, invent a new
token, add a dependency, or skip a gate. A blocked task stays `in_progress`.

## Done when

All tasks ticked; `/design-tokens`, `/dashboard`, `/exercise`, `/result` build and
match the `notes/design-references.md` ASCII layouts; no percentage anywhere in the DOM; the
plan is in `plans/completed/`.
