# Design system: tokens, component library, mocked screens

## Overview

Build the front-end design system for `apps/web`: a complete CSS custom-property
token set, the 12-component library from notes/design-references.md, and the 3 core
screens (dashboard, exercise, result) as static SvelteKit routes wired to mock
data. Pure front-end, no backend dependency — real data lands in a later plan.

## Context

Source of truth: [../../notes/design-references.md](../../notes/design-references.md) (palette, ASCII
layouts, component names), [../design-system.md](../design-system.md) (the
finished tokens + component contracts this plan implements — **read that file
first**, it is not re-derived here), [../scoring.md](../scoring.md) (coarse
verdicts, no fake percentages), [../exercise-format.md](../exercise-format.md)
(Exercise/Attempt/AnalysisResult shapes).

Current `apps/web` state (iteration-1 skeleton):

- `apps/web/src/routes/+page.svelte:1-29` — the only route today, a bare API
  health check. Leave it as-is; new screens land at dedicated routes.
- `apps/web/src/lib/api.ts` — minimal fetch client, untouched by this plan.
- `apps/web/src/lib/audio/recorder.ts:1-8` — Web Audio recorder, still a stub
  (comment-only). `RecordButton`/`WaveformPanel` stay presentational-only
  until that lands.
- `apps/web/package.json:6-11` — scripts: `dev`, `build` (`vite build`),
  `preview`, `check` (`svelte-kit sync && svelte-check`). No lint/test runner
  configured for `apps/web` (`make lint` only runs `go vet ./...` per
  `docs/techstack.md:35`) — this plan's gates use `check`/`build` only.
- No `src/routes/+layout.svelte` exists yet — this plan adds one.
- Domain shapes to mirror: `apps/api/internal/models/models.go:10-50`
  (`Exercise`, `AnalysisResult`), `data/exercises/sounds/r_l.json`,
  `data/exercises/games/six_of_six.json:9-13`.

## Decisions (agreed)

- Plain CSS custom properties + scoped Svelte styles; no CSS framework added
  (design-system.md "Architecture decisions" #3).
- `ProgressByLevel` renders 4 qualitative bands, never a percentage — resolves
  the conflict between notes/design-references.md's illustrative `74%` ASCII and the
  hard rule in `CLAUDE.md:75` / `docs/scoring.md:44` (design-system.md #1).
- Two distinct verdict types: per-repeat `AttemptState` (4 values) vs
  whole-attempt `AttemptDecision` (mirrors `models.go:49`) (design-system.md #2).
- Dark theme deferred, not implemented this iteration (design-system.md #4).
- `RecordButton`/`WaveformPanel` are presentational stubs; no Web Audio wiring
  in this plan (design-system.md #5).
- No new npm dependencies.
- The existing root route `/` (API health check) is left untouched; new
  screens are cross-linked from a small nav added in `+layout.svelte`.

## Development approach

Tokens first (Task 1), so every later component can consume `var(--token)`
immediately and the `/design-tokens` page gives a visual QA surface from day
one. Components in dependency order — atoms with no custom-component deps
(Task 2), then exercise/result molecules built on those atoms (Task 3), then
dashboard molecules + the `DailyPlan` composite (Task 4) — so `check`/`build`
stays green incrementally. Routes last (Tasks 5-7): pure composition, need
every component to exist, one route per task so each is independently
verifiable. Docs + archival last (Task 8), per the plan template.

Resulting file tree:

```
apps/web/src/
  lib/
    styles/{tokens.css, global.css}
    types.ts
    mock/{dashboard.ts, exercise.ts, result.ts}
    components/
      SoundBadge.svelte  ProblemWordChip.svelte  RecordButton.svelte  WaveformPanel.svelte
      ExerciseCard.svelte  MiniGameStage.svelte  AttemptScore.svelte  CoachFeedback.svelte
      SessionCard.svelte  SoundGroupCard.svelte  ProgressByLevel.svelte  DailyPlan.svelte
  routes/
    +layout.svelte
    +page.svelte                 (existing, untouched)
    design-tokens/+page.svelte
    dashboard/+page.svelte
    exercise/+page.svelte
    result/+page.svelte
```

Gate command used by every task: `cd apps/web && npm run check && npm run build`
(`check` = `svelte-kit sync && svelte-check`, catches TS/prop errors;
`build` = `vite build`, catches Svelte compile errors and proves the app
still bundles cleanly — the green-build invariant from the plan template).

---

### Task 1: Design tokens + global CSS + tokens preview route — `apps/web/src/lib/styles/`, `apps/web/src/routes/`

**Files:**
- Add: `apps/web/src/lib/styles/tokens.css`
- Add: `apps/web/src/lib/styles/global.css`
- Add: `apps/web/src/lib/types.ts`
- Add: `apps/web/src/routes/+layout.svelte`
- Add: `apps/web/src/routes/design-tokens/+page.svelte`

- [x] Add `tokens.css` with the full `:root` block from `docs/design-system.md`
      ("Design tokens" section) — colors, attempt-state + score aliases, audio
      tokens, radii, spacing, typography, motion, elevation.
- [x] Add `global.css`: `@import './tokens.css'`, box-sizing reset, `body`
      base styles (background/color/font from tokens), `:focus-visible` using
      `--focus-ring`.
- [x] Add `types.ts` with `AttemptState`, `AttemptDecision`, `ProgressBand`,
      `Tempo`, `Volume`, `ExerciseTarget`, `Exercise`, `ProblemWord`,
      `SoundGroupProgress`, `SoundGroupPlan`, `DashboardData` exactly as
      specified in `docs/design-system.md` "Component inventory" preamble.
- [x] Add `routes/+layout.svelte`: Svelte 5 runes (`let { children } = $props()`),
      imports `global.css`, renders a small top nav linking `/` (Health),
      `/dashboard`, `/exercise`, `/result`, `/design-tokens`, then
      `{@render children()}`.
- [x] Add `routes/design-tokens/+page.svelte`: a living style-guide page —
      swatches for every color token (base + attempt-state + score + audio),
      a radii row, a spacing ruler, the full type scale, and a motion demo
      (a box transitioning at `--duration-fast/base/slow`).
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 2: Atom components — `apps/web/src/lib/components/`

**Files:**
- Add: `apps/web/src/lib/components/SoundBadge.svelte`
- Add: `apps/web/src/lib/components/ProblemWordChip.svelte`
- Add: `apps/web/src/lib/components/RecordButton.svelte`
- Add: `apps/web/src/lib/components/WaveformPanel.svelte`

- [x] `SoundBadge.svelte`: props `{ sound: string; state?: AttemptState; size?: 'sm' | 'md' }`
      per `docs/design-system.md#soundbadge`; neutral border when `state` is
      omitted, `--color-attempt-*-soft` background + `--color-attempt-*` text
      when set.
- [x] `ProblemWordChip.svelte`: props `{ word: string; hint?: string; state?: AttemptState }`
      (default `'weak'`); left accent bar colored by state, `--radius-control`.
- [x] `RecordButton.svelte`: props `{ state: 'idle' | 'recording' | 'processing'; onToggle: () => void; label?: string }`;
      circular button, pulsing animation on `recording` using `--duration-slow`
      (respect `prefers-reduced-motion`); comment pointing to
      `apps/web/src/lib/audio/recorder.ts:1-8` as the future wiring point.
- [x] `WaveformPanel.svelte`: props `{ amplitudes: number[]; variant?: 'static' | 'live' }`;
      CSS-only bar visualization using `--color-audio-wave`/`-muted`; comment
      flagging the `live` variant as needing an `AnalyserNode` (deferred).
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 3: Exercise/result molecules — `apps/web/src/lib/components/`

**Files:**
- Add: `apps/web/src/lib/components/ExerciseCard.svelte`
- Add: `apps/web/src/lib/components/MiniGameStage.svelte`
- Add: `apps/web/src/lib/components/AttemptScore.svelte`
- Add: `apps/web/src/lib/components/CoachFeedback.svelte`

- [x] `ExerciseCard.svelte`: props `{ exercise: Exercise; stepLabel?: string }`;
      title + level/type line, `SoundBadge` per `targetSounds[]`, large
      `targetText` line in `--font-family-mono` + `--letter-spacing-wide`.
- [x] `MiniGameStage.svelte`: props `{ total?: number; results: (AttemptState | 'pending')[]; activeIndex?: number }`,
      default `total = 6` (mirrors `data/exercises/games/six_of_six.json:9-13`);
      dot track, `'pending'` slots hollow/`--color-border-strong`.
- [x] `AttemptScore.svelte`: props `{ results: AttemptState[]; tempo: Tempo; volume: Volume }`;
      derive `clear count / results.length` in-component — never accept or
      render a raw numeric score (cite `CLAUDE.md:75`, `docs/scoring.md:44` in
      a code comment).
- [x] `CoachFeedback.svelte`: props `{ heading: string; body: string; nextExercise?: { title: string; targetText: string } }`.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 4: Dashboard molecules + DailyPlan composite — `apps/web/src/lib/components/`

**Files:**
- Add: `apps/web/src/lib/components/SessionCard.svelte`
- Add: `apps/web/src/lib/components/SoundGroupCard.svelte`
- Add: `apps/web/src/lib/components/ProgressByLevel.svelte`
- Add: `apps/web/src/lib/components/DailyPlan.svelte`

- [x] `SessionCard.svelte`: props `{ greeting: string; focusLabel: string; minutesPlanned: number; goalText: string; ctaLabel: string; onStart: () => void }`.
- [x] `SoundGroupCard.svelte`: props `{ plan: SoundGroupPlan; onStart: () => void }`;
      uses `SoundBadge` for the group's letters, `"N из total"` count text.
- [x] `ProgressByLevel.svelte`: props `{ rows: SoundGroupProgress[] }`; 4-segment
      band bar per row, band→color mapping from
      `docs/design-system.md#progressbylevel` — **no percentage text anywhere**.
- [x] `DailyPlan.svelte`: props `{ data: DashboardData; onStartSession: () => void; onStartGroup: (soundGroup: string) => void }`;
      composes `SessionCard` (hero) + a list of `SoundGroupCard` (from
      `data.soundGroups`) + `ProgressByLevel` (from `data.progress`) + a row
      of `ProblemWordChip` (from `data.problemWords`), in that vertical order
      per notes/design-references.md:237-258.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 5: Dashboard route — `apps/web/src/routes/dashboard/`, `apps/web/src/lib/mock/`

**Files:**
- Add: `apps/web/src/lib/mock/dashboard.ts`
- Add: `apps/web/src/routes/dashboard/+page.svelte`

- [x] `mock/dashboard.ts`: export a typed `DashboardData` fixture using the
      Russian copy from notes/design-references.md:239-258 ("Добрый день", `ш / ж / ч / щ`,
      18 minutes, "Не смешивать шипящие и свистящие", problem words `фонарь,
      свет, рощи, дождь, счастье`); bucket the brief's illustrative
      percentages (р/л 74%, т/д 68%, с/з 71%, ш/ж/ч/щ 59%, окончания 62%)
      into `ProgressBand`s (e.g. ≥70 → `developing`, <65 → `inconsistent`) with
      a comment noting this banding is illustrative — a real backend computes
      bands, never the raw number.
- [x] `routes/dashboard/+page.svelte`: renders `<DailyPlan data={dashboardMock} onStartSession={...} onStartGroup={...} />`
      inside `--container-max-width`, background `--color-bg-primary`.
- [x] Visual check against notes/design-references.md:237-258 layout (manual, via
      `npm run dev` — not part of the automated gate).
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 6: Exercise route — `apps/web/src/routes/exercise/`, `apps/web/src/lib/mock/`

**Files:**
- Add: `apps/web/src/lib/mock/exercise.ts`
- Add: `apps/web/src/routes/exercise/+page.svelte`

- [x] `mock/exercise.ts`: export a typed `Exercise` fixture matching
      notes/design-references.md:264-281 (`са — ша — за — жа — ча — ща`, step label
      `"Упражнение 2 из 6"`, title "Свистящие против шипящих") plus a hint
      string ("Не ускоряйся на «ча — ща». Разница должна быть слышна.") and a
      mock `amplitudes: number[]` array for `WaveformPanel`.
- [x] `routes/exercise/+page.svelte`: composes `ExerciseCard` + `MiniGameStage`
      + `WaveformPanel` + `RecordButton` + `CoachFeedback` (hint), in the
      order from notes/design-references.md:264-281.
- [x] Local interactivity: `$state` array of `(AttemptState | 'pending')[]`
      driving `MiniGameStage`; clicking `RecordButton` cycles
      `idle → recording → processing → idle` and, on completing a cycle,
      fills the next `'pending'` slot with a mock verdict — pure client-side
      simulation, no network/audio calls.
- [ ] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 7: Result route — `apps/web/src/routes/result/`, `apps/web/src/lib/mock/`

**Files:**
- Add: `apps/web/src/lib/mock/result.ts`
- Add: `apps/web/src/routes/result/+page.svelte`

- [x] `mock/result.ts`: export a typed fixture matching notes/design-references.md:287-304
      — `results: AttemptState[]` for "Засчитано: 4 / 6", `tempo: 'fast'`
      ("немного быстро"), `volume: 'normal'` ("норма"), a "что получилось"
      list (`"са", "ша", "за", "жа" — хорошо`), `ProblemWord[]` for "что
      повторить" (`ча`/`ща` смешались), and a `nextExercise` for CoachFeedback
      (`ча — ща — ча — ща, медленно`).
- [x] `routes/result/+page.svelte`: composes `AttemptScore` + two
      `ProblemWordChip` groups ("Что получилось" / "Что повторить") +
      `CoachFeedback` with `nextExercise`, per notes/design-references.md:287-304.
- [x] **gate:** `cd apps/web && npm run check && npm run build` green

### Task 8 (final): Docs + plan archival

**Files:**
- Modify: `docs/architecture.md` (repository shape / `apps/web` line, `docs/architecture.md:25`)
- Modify: `CLAUDE.md` ("Read these first" list, `CLAUDE.md:46-60`)
- Modify: this plan → move to `docs/plans/completed/`

- [x] Add a one-line pointer to `docs/design-system.md` in `CLAUDE.md`'s
      "Read these first" list, next to `docs/exercise-format.md`.
- [x] Update `docs/architecture.md`'s `apps/web/` description to mention
      `src/lib/components/`, `src/lib/styles/`, `src/lib/mock/`, and the
      `/design-tokens`, `/dashboard`, `/exercise`, `/result` preview routes.
- [x] Move this file to `docs/plans/completed/2026-07-15-design-system.md`.
- [x] **gate:** all doc links resolve (`grep -r "design-system.md" docs CLAUDE.md`
      finds the new references); `cd apps/web && npm run check && npm run build`
      green one final time; `docs/plans/completed/2026-07-15-design-system.md`
      exists.

## Verification

1. `cd apps/web && npm install && npm run dev` — visit `/design-tokens`,
   `/dashboard`, `/exercise`, `/result` and confirm they match the
   notes/design-references.md ASCII layouts and use only `var(--token)` colors (no
   inline hex in component `<style>` blocks — spot-check with
   `grep -rn '#[0-9a-fA-F]\{3,6\}' apps/web/src/lib/components`, which should
   only match `tokens.css`).
2. Click through `/exercise`'s `RecordButton` a few times and confirm
   `MiniGameStage` fills in dots and `AttemptScore`-style verdicts never show
   a numeric percentage anywhere in the DOM.
3. `cd apps/web && npm run check && npm run build` green (final proof, also
   the Task 8 gate).
4. `git status` clean except the files this plan lists; `apps/web/` still has
   no new npm dependencies (`git diff apps/web/package.json` empty).
