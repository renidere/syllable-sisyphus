# Design system

The visual language and component inventory for `apps/web`, grounded in
[notes/design-references.md](./notes/design-references.md) (the design brief), the scoring
philosophy in [scoring.md](./scoring.md), and the exercise/attempt shapes in
[exercise-format.md](./exercise-format.md) /
[`apps/api/internal/models/models.go`](../apps/api/internal/models/models.go).

This is the source of truth for tokens and component contracts. The
implementation is tracked in `docs/plans/` (see
`docs/plans/completed/2026-07-15-design-system.md` once shipped).

## Principles (from notes/design-references.md)

- **Calm, not gamey** — Headspace/Brilliant tone: lots of air, soft cards,
  large touch targets, no arcade brightness (notes/design-references.md:121, 209-231).
- **Errors are point-wise, not dominant** — `--color-error` marks a single
  problem sound or word, never a screen's dominant color
  (notes/design-references.md:205).
- **No fake precision** — the app never shows a computed percentage as if it
  were a hard fact. This is a hard rule (`CLAUDE.md:75`,
  [scoring.md](./scoring.md) lines 5-16 and 44) and it **overrides** the
  illustrative `74%` / `68%` numbers drawn in notes/design-references.md's dashboard
  ASCII (notes/design-references.md:249-253). See "Architecture decisions" below.

## Architecture decisions

1. **Progress is shown as 4 qualitative bands, never a percentage.**
   notes/design-references.md's dashboard mock shows `Р/Л 74%` etc., but
   `docs/scoring.md:44` is explicit: internal metrics "drive the verdicts and
   progress charts, but are **not shown as raw percentages**", and
   `CLAUDE.md:75` bans fake-precise scores outright. `ProgressByLevel`
   therefore renders a 4-segment qualitative bar
   (`starting → inconsistent → developing → confident`), never a number. The
   brief's percentages are treated as *illustrative* input data that a real
   backend would first bucket into a band before it ever reaches the UI.

2. **Two distinct verdict types, not one.** `docs/scoring.md:9-16` defines
   four **per-repeat** coarse verdicts (засчитано/сомнительно/повторить/не
   удалось оценить). `models.AnalysisResult.Decision`
   (`apps/api/internal/models/models.go:49`) is a **separate**, coarser
   **whole-attempt** outcome (`pass|repeat|fail|unrated`) that aggregates
   several per-repeat verdicts (e.g. a `six_repeats` run) per the
   `success_criteria`/`next` routing in
   [exercise-format.md](./exercise-format.md#exercise). Kept as two distinct
   TS types (`AttemptState` vs `AttemptDecision`, see below) so a single dot's
   color is never confused with the exercise's overall pass/repeat/fail
   result.

3. **Plain CSS custom properties + scoped Svelte styles — no CSS framework.**
   No Tailwind/UnoCSS/PostCSS/CSS-in-JS. Rationale: (a) `CLAUDE.md` says keep
   the stack thin, this is a skeleton iteration — a framework is a heavy dep
   for a ~12-component library; (b) Svelte already scopes and dead-code-strips
   component CSS at compile time, so a utility framework buys nothing here;
   (c) a single `tokens.css` `:root` block is the most inspectable, "honest"
   implementation of a calm design system — every value traces to one file.

4. **Dark theme: deferred.** The brief and every reference (Headspace,
   Brilliant) is calm/light-first; a short daily diction-practice session has
   none of Headspace's night/sleep use case that would justify a second theme
   now. Forward-compatible by construction: every component only ever
   consumes `var(--token)`, never a raw hex, so a `[data-theme='dark']`
   override block can redefine `:root` later without touching component code.

5. **`RecordButton` and `WaveformPanel` are presentational-only in this
   iteration.** `apps/web/src/lib/audio/recorder.ts:1-8` is still a stub
   (getUserMedia/MediaRecorder/AnalyserNode wiring is explicitly "next
   iteration"). Both components take mock/derived data (`state` prop,
   `amplitudes: number[]`) and emit callback props; wiring them to real Web
   Audio is a follow-up plan, not in scope here.

## Design tokens

Paste as `apps/web/src/lib/styles/tokens.css`.

`color-mix()` is Baseline/widely-available (Chrome 111+, Firefox 113+, Safari
16.4+, 2023+) — fine for this local-first, evergreen-browser app
(`docs/techstack.md`). If a target browser ever lacks support, replace the
`color-mix()` soft variants with pre-computed hex fallbacks; the token names
stay the same.

```css
:root {
	/* ============================================================
	   COLOR — base palette (notes/design-references.md:196-203)
	   ============================================================ */
	--color-bg-primary: #f8f5f0;
	--color-bg-surface: #ffffff;
	--color-bg-sunken: #f0ece4; /* wells, inputs, code/target-text blocks */

	--color-accent: #7b9ea8;
	--color-accent-strong: #5f8892; /* hover/active/pressed on accent */
	--color-accent-soft: color-mix(in srgb, var(--color-accent) 16%, white);

	--color-success: #8cab7e;
	--color-success-soft: color-mix(in srgb, var(--color-success) 16%, white);

	--color-warning: #d4a373;
	--color-warning-soft: color-mix(in srgb, var(--color-warning) 16%, white);

	/* Used point-wise only (a single sound/word/icon) — never a dominant
	   background or a whole-screen state. See "Principles" above. */
	--color-error: #c2847a;
	--color-error-soft: color-mix(in srgb, var(--color-error) 16%, white);

	/* ---- Text ---- */
	--color-text-primary: #2f2b26;
	--color-text-secondary: #5c564d;
	--color-text-muted: #8c857a;
	--color-text-on-accent: #ffffff;

	/* ---- Borders ---- */
	--color-border-subtle: #e7e1d7;
	--color-border-strong: #d3cabb;

	/* ============================================================
	   COLOR — semantic aliases (notes/design-references.md:335-361)
	   ============================================================ */

	/* Per-repeat / per-target verdict (docs/scoring.md:9-16). Drives
	   SoundBadge, MiniGameStage dots, AttemptScore, ProblemWordChip. */
	--color-attempt-clear: var(--color-success);
	--color-attempt-clear-soft: var(--color-success-soft);
	--color-attempt-weak: var(--color-warning);
	--color-attempt-weak-soft: var(--color-warning-soft);
	--color-attempt-missing: var(--color-error);
	--color-attempt-missing-soft: var(--color-error-soft);
	--color-attempt-unknown: var(--color-text-muted);
	--color-attempt-unknown-soft: color-mix(in srgb, var(--color-text-muted) 16%, white);

	/* Aggregate / chart context (e.g. a ProgressByLevel band fill) — same
	   triad, different intent than --color-attempt-*. */
	--color-score-good: var(--color-success);
	--color-score-warn: var(--color-warning);
	--color-score-bad: var(--color-error);

	/* ---- Audio ---- */
	--color-audio-wave: var(--color-accent);
	--color-audio-wave-muted: var(--color-accent-soft);
	--color-audio-record: var(--color-error); /* recording dot; still point-wise */

	/* ============================================================
	   RADII
	   ============================================================ */
	--radius-sm: 6px;
	--radius-md: 12px;
	--radius-lg: 20px;
	--radius-card: var(--radius-lg);
	--radius-control: var(--radius-md);
	--radius-pill: 999px;

	/* ============================================================
	   SPACING — 4px base scale
	   ============================================================ */
	--space-1: 4px;
	--space-2: 8px;
	--space-3: 12px;
	--space-4: 16px;
	--space-5: 24px;
	--space-6: 32px;
	--space-7: 48px;
	--space-8: 64px;

	/* ============================================================
	   TYPOGRAPHY
	   ============================================================ */
	--font-family-base:
		system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
	/* target_text syllable/word chains ("ра — ла — ра — ла") read better
	   monospaced with wide tracking, e.g. ExerciseCard, MiniGameStage. */
	--font-family-mono: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;

	--font-size-xs: 0.75rem; /* 12px */
	--font-size-sm: 0.875rem; /* 14px */
	--font-size-base: 1rem; /* 16px */
	--font-size-md: 1.125rem; /* 18px */
	--font-size-lg: 1.5rem; /* 24px */
	--font-size-xl: 2rem; /* 32px */
	--font-size-2xl: 2.5rem; /* 40px — hero counts, e.g. AttemptScore "4 / 6" */

	--font-weight-regular: 400;
	--font-weight-medium: 500;
	--font-weight-semibold: 600;

	--line-height-tight: 1.2;
	--line-height-base: 1.5;
	--line-height-loose: 1.7;

	--letter-spacing-wide: 0.04em; /* syllable chains */

	/* ============================================================
	   MOTION
	   ============================================================ */
	--duration-fast: 120ms;
	--duration-base: 180ms;
	--duration-slow: 240ms;
	--easing-standard: cubic-bezier(0.4, 0, 0.2, 1);

	/* ============================================================
	   ELEVATION
	   ============================================================ */
	--shadow-card: 0 1px 2px rgba(47, 43, 38, 0.04), 0 4px 12px rgba(47, 43, 38, 0.06);
	--shadow-raised: 0 2px 4px rgba(47, 43, 38, 0.06), 0 8px 24px rgba(47, 43, 38, 0.08);

	/* ============================================================
	   LAYOUT / MISC
	   ============================================================ */
	--container-max-width: 40rem; /* matches apps/web/src/routes/+page.svelte:24 */
	--focus-ring: 0 0 0 3px var(--color-accent-soft);
}

/* Dark theme: deferred — see "Architecture decisions" #4. When needed, add:
   [data-theme='dark'] { --color-bg-primary: ...; ... }             */
```

### Global base styles

Paste as `apps/web/src/lib/styles/global.css` (imports `tokens.css`):

```css
@import './tokens.css';

*,
*::before,
*::after {
	box-sizing: border-box;
}

body {
	margin: 0;
	background: var(--color-bg-primary);
	color: var(--color-text-primary);
	font-family: var(--font-family-base);
	font-size: var(--font-size-base);
	line-height: var(--line-height-base);
	-webkit-font-smoothing: antialiased;
}

:focus-visible {
	outline: none;
	box-shadow: var(--focus-ring);
}

h1,
h2,
h3,
p {
	margin: 0;
}
```

## Component inventory

All components are **Svelte 5 runes components** (`$props()` / `$state()`),
live under `apps/web/src/lib/components/`, and consume tokens only via
`var(--token)`. Shared TS types live in `apps/web/src/lib/types.ts`:

```ts
// apps/web/src/lib/types.ts
// Mirrors apps/api/internal/models/models.go and docs/exercise-format.md;
// kept minimal — only what the mocked UI needs today.

/** Per-repeat / per-target coarse verdict (docs/scoring.md:9-16). Maps 1:1
 *  to the --color-attempt-* tokens. */
export type AttemptState = 'clear' | 'weak' | 'missing' | 'unknown';
// clear   = засчитано
// weak    = сомнительно
// missing = повторить (eaten/merged)
// unknown = не удалось оценить

/** Whole-attempt outcome — mirrors AnalysisResult.Decision
 *  (apps/api/internal/models/models.go:49). See "Architecture decisions" #2. */
export type AttemptDecision = 'pass' | 'repeat' | 'fail' | 'unrated';

/** Qualitative long-run progress band — NEVER a percentage.
 *  See "Architecture decisions" #1. */
export type ProgressBand = 'starting' | 'inconsistent' | 'developing' | 'confident';

export type Tempo = 'slow' | 'normal' | 'fast';
export type Volume = 'quiet' | 'normal' | 'loud' | 'unrated';

/** docs/exercise-format.md:21-24 */
export interface ExerciseTarget {
	token: string;
	sound: string;
	position: 'initial' | 'middle' | 'final';
}

/** Mirrors models.Exercise (apps/api/internal/models/models.go:10-17). */
export interface Exercise {
	id: string;
	type: string; // 'six_repeats' | 'word_tail' | 'contrast_pair' | 'poem_line' | ...
	title: string;
	level: number;
	targetText: string;
	targetSounds: string[];
	targets?: ExerciseTarget[];
}

/** Surfaced from AnalysisResult.Issues (models.go:47-48,
 *  exercise-format.md:74-77). `severity` is an internal float and MUST be
 *  reduced to an AttemptState before reaching the UI — never rendered as a
 *  number. */
export interface ProblemWord {
	word: string;
	hint?: string;
	state: AttemptState;
}

export interface SoundGroupProgress {
	soundGroup: string; // e.g. "р/л"
	band: ProgressBand;
	trend?: 'up' | 'down' | 'flat';
}

export interface SoundGroupPlan {
	soundGroup: string;
	goalText: string;
	clearCount: number;
	total: number;
}

export interface DashboardData {
	greeting: string;
	focusLabel: string;
	minutesPlanned: number;
	goalText: string;
	soundGroups: SoundGroupPlan[];
	progress: SoundGroupProgress[];
	problemWords: ProblemWord[];
}
```

---

### SoundBadge

- **Purpose:** small pill/circle labelling one target sound (`р`, `л`, `щ`, `скл`), optionally colored by its verdict.
- **Props:** `{ sound: string; state?: AttemptState; size?: 'sm' | 'md' }`
- **Screens:** Exercise (via ExerciseCard), Dashboard (via SoundGroupCard)
- **File:** `apps/web/src/lib/components/SoundBadge.svelte`
- **Runes:** yes. **Web Audio:** no.

### ProblemWordChip

- **Purpose:** one problem word + optional short hint, e.g. `фонарь: слабая финальная рь` (notes/design-references.md:76-79).
- **Props:** `{ word: string; hint?: string; state?: AttemptState }` (default `state = 'weak'`); backed by `ProblemWord`.
- **Screens:** Dashboard ("Последние проблемные слова"), Result ("Что повторить")
- **File:** `apps/web/src/lib/components/ProblemWordChip.svelte`
- **Runes:** yes. **Web Audio:** no.

### RecordButton

- **Purpose:** the primary record affordance; big circular button with idle/recording/processing states.
- **Props:** `{ state: 'idle' | 'recording' | 'processing'; onToggle: () => void; label?: string }`
- **Screens:** Exercise
- **File:** `apps/web/src/lib/components/RecordButton.svelte`
- **Runes:** yes. **Web Audio: FLAGGED** — presentational only this iteration; real `getUserMedia`/`MediaRecorder` wiring lands when `apps/web/src/lib/audio/recorder.ts` (currently a stub, lines 1-8) is implemented.

### WaveformPanel

- **Purpose:** visualizes recorded/live amplitude as bars.
- **Props:** `{ amplitudes: number[]; variant?: 'static' | 'live' }` (this iteration ships `static` only, fed by mock data)
- **Screens:** Exercise
- **File:** `apps/web/src/lib/components/WaveformPanel.svelte`
- **Runes:** yes. **Web Audio: FLAGGED** — `live` variant needs an `AnalyserNode` fed from `recorder.ts`; deferred (see RecordButton).

### ExerciseCard

- **Purpose:** header for the current exercise — title, level/type, target sounds, large target-text line.
- **Props:** `{ exercise: Exercise; stepLabel?: string }` (`stepLabel` e.g. `"Упражнение 2 из 6"`, notes/design-references.md:266)
- **Screens:** Exercise
- **File:** `apps/web/src/lib/components/ExerciseCard.svelte`
- **Runes:** yes. **Web Audio:** no. Uses `SoundBadge`.

### MiniGameStage

- **Purpose:** the "6 из 6" live dot track (notes/design-references.md:101-106), mirrors `data/exercises/games/six_of_six.json:9-13` (`rules.total = 6`).
- **Props:** `{ total?: number; results: (AttemptState | 'pending')[]; activeIndex?: number }` (`'pending'` = not-yet-attempted slot, rendered hollow — distinct from `'unknown'`, which is a real "could not evaluate" verdict)
- **Screens:** Exercise
- **File:** `apps/web/src/lib/components/MiniGameStage.svelte`
- **Runes:** yes. **Web Audio:** no (consumes derived state, not audio).

### AttemptScore

- **Purpose:** post-attempt summary — clear-count (`"Засчитано: 4 / 6"`), tempo, volume. **Never** a numeric percentage (`CLAUDE.md:75`, `docs/scoring.md:44`).
- **Props:** `{ results: AttemptState[]; tempo: Tempo; volume: Volume }` — `clearCount`/`total` are derived from `results.length` / count of `'clear'`, not passed as raw numbers from a metric.
- **Screens:** Result
- **File:** `apps/web/src/lib/components/AttemptScore.svelte`
- **Runes:** yes. **Web Audio:** no.

### CoachFeedback

- **Purpose:** the "Подсказка" / "Следующее упражнение" text panel from the (future) Coach agent (`docs/llm-agents.md`); static copy for now.
- **Props:** `{ heading: string; body: string; nextExercise?: { title: string; targetText: string } }`
- **Screens:** Exercise ("Подсказка"), Result ("Следующее упражнение")
- **File:** `apps/web/src/lib/components/CoachFeedback.svelte`
- **Runes:** yes. **Web Audio:** no.

### SessionCard

- **Purpose:** Dashboard hero card — greeting, today's focus, minutes, main goal, CTA (notes/design-references.md:239-247).
- **Props:** `{ greeting: string; focusLabel: string; minutesPlanned: number; goalText: string; ctaLabel: string; onStart: () => void }`
- **Screens:** Dashboard
- **File:** `apps/web/src/lib/components/SessionCard.svelte`
- **Runes:** yes. **Web Audio:** no.

### SoundGroupCard

- **Purpose:** per-sound-group card with mini progress + CTA (ELSA reference, notes/design-references.md:28-39).
- **Props:** `{ plan: SoundGroupPlan; onStart: () => void }`
- **Screens:** Dashboard
- **File:** `apps/web/src/lib/components/SoundGroupCard.svelte`
- **Runes:** yes. **Web Audio:** no. Uses `SoundBadge`.

### ProgressByLevel

- **Purpose:** progress-by-sound-group list rendered as 4-segment qualitative bands, **not** percentages (Architecture decision #1).
- **Props:** `{ rows: SoundGroupProgress[] }`. Band → color mapping: `starting → --color-text-muted`, `inconsistent → --color-score-warn`, `developing → --color-accent`, `confident → --color-score-good`.
- **Screens:** Dashboard
- **File:** `apps/web/src/lib/components/ProgressByLevel.svelte`
- **Runes:** yes. **Web Audio:** no.

### DailyPlan

- **Purpose:** composes `SessionCard` + a list of `SoundGroupCard` + `ProgressByLevel` + a row of `ProblemWordChip` into the full Dashboard content, per notes/design-references.md:237-258.
- **Props:** `{ data: DashboardData; onStartSession: () => void; onStartGroup: (soundGroup: string) => void }`
- **Screens:** Dashboard
- **File:** `apps/web/src/lib/components/DailyPlan.svelte`
- **Runes:** yes. **Web Audio:** no. Composes `SessionCard`, `SoundGroupCard`, `ProgressByLevel`, `ProblemWordChip`.
