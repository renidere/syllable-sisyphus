// Static attempt-result fixture for the /result route (дизайн-вектор.md:287-304).
// Front-end mock only — a real backend supplies this later (no network here).
import type { AttemptState, ProblemWord, Tempo, Volume } from '$lib/types';

// Per-repeat verdicts for the six_repeats attempt: the свистящие/шипящие pairs
// land clean, but «ча»/«ща» still merge — four 'clear' out of six, which
// AttemptScore renders as "Засчитано: 4 / 6" (дизайн-вектор.md:291). The count
// is derived from these verdicts, never passed as a precomputed number
// (CLAUDE.md:75, docs/scoring.md:44 — no fake-precise scores).
export const resultResults: AttemptState[] = [
	'clear',
	'clear',
	'clear',
	'clear',
	'missing',
	'missing'
];

// Tempo / volume readouts (дизайн-вектор.md:292-293): "немного быстро" / "норма".
export const resultTempo: Tempo = 'fast';
export const resultVolume: Volume = 'normal';

// "Что получилось" — syllables that came out cleanly (дизайн-вектор.md:295-296).
// Reuses ProblemWordChip; a 'clear' state paints the green accent bar.
export const resultAchieved: ProblemWord[] = [
	{ word: 'са', state: 'clear' },
	{ word: 'ша', state: 'clear' },
	{ word: 'за', state: 'clear' },
	{ word: 'жа', state: 'clear' }
];

// "Что повторить" — «ча» and «ща» merged into each other
// (дизайн-вектор.md:298-299).
export const resultToRepeat: ProblemWord[] = [
	{ word: 'ча', hint: 'смешивается с «ща»', state: 'missing' },
	{ word: 'ща', hint: 'смешивается с «ча»', state: 'missing' }
];

// Coach panel: a short takeaway plus the recommended follow-up drill
// (дизайн-вектор.md:301-302 — "ча — ща — ча — ща, медленно").
export const resultFeedback = {
	heading: 'Что дальше',
	body: 'Свистящие и глухие пары уже чистые. Сосредоточься на паре «ча — ща»: произноси медленно, чтобы звуки не сливались.',
	nextExercise: {
		title: 'Мягкие шипящие: ча — ща',
		targetText: 'ча — ща — ча — ща, медленно'
	}
};
