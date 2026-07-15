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

/** Success threshold for an exercise (docs/exercise-format.md). */
export interface SuccessCriteria {
	minClear: number;
	total: number;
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
	successCriteria?: SuccessCriteria;
}

/** Public user representation returned by the auth endpoints
 *  (mirrors auth.UserResponse — snake_case mapped to camelCase). */
export interface UserResponse {
	id: string;
	email: string;
	displayName: string;
	createdAt: string;
}

/** Manual self-rating value accepted by PATCH /api/attempts/{id}/rating. */
export type AttemptRating = 'clear' | 'weak' | 'repeat';

/** Attempt DTO returned by POST /api/attempts and PATCH .../rating.
 *  `recording_path` is never serialized by the server, so it is absent here. */
export interface AttemptResponse {
	id: string;
	exerciseId: string;
	rating: AttemptRating | '';
	createdAt: string;
}

/** Daily verdict tally from GET /api/progress?day=YYYY-MM-DD — counts only,
 *  never a percentage. */
export interface ProgressCounts {
	day: string;
	clear: number;
	weak: number;
	repeat: number;
	unrated: number;
	total: number;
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
