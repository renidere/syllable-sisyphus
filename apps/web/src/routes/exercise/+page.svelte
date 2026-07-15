<script lang="ts">
	// Exercise screen (дизайн-вектор.md:264-281): ExerciseCard + MiniGameStage +
	// WaveformPanel + RecordButton + rating buttons + CoachFeedback, in the
	// brief's order.
	//
	// The real training loop: fetch the exercise corpus, record a rep against the
	// live mic (WaveformPanel `live` variant fed by the AnalyserNode), upload the
	// take as an attempt, self-rate it (засчитано/сомнительно/повторить), fill the
	// dot track, and on completion show an inline summary.
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import ExerciseCard from '$lib/components/ExerciseCard.svelte';
	import MiniGameStage from '$lib/components/MiniGameStage.svelte';
	import WaveformPanel from '$lib/components/WaveformPanel.svelte';
	import RecordButton from '$lib/components/RecordButton.svelte';
	import AttemptScore from '$lib/components/AttemptScore.svelte';
	import CoachFeedback from '$lib/components/CoachFeedback.svelte';
	import { ensureAuthed } from '$lib/guards';
	import { createAttempt, setAttemptRating, listExercises } from '$lib/api';
	import {
		createRecorder,
		RecorderPermissionError,
		RecorderUnsupportedError,
		type RecorderHandle
	} from '$lib/audio/recorder';
	import type { AttemptRating, AttemptState, Exercise } from '$lib/types';

	// --- lifecycle / corpus state ----------------------------------------------
	let loading = $state(true);
	let emptyCorpus = $state(false);
	let micError = $state(false);

	let exercises = $state<Exercise[]>([]);
	let exerciseIndex = $state(0);
	const exercise = $derived<Exercise | undefined>(exercises[exerciseIndex]);
	const stepLabel = $derived(
		exercises.length > 0 ? `Упражнение ${exerciseIndex + 1} из ${exercises.length}` : ''
	);

	let recorder: RecorderHandle | null = null;
	let unsubscribeAmplitude: (() => void) | null = null;

	// --- per-attempt / per-repeat state ----------------------------------------
	let total = $state(6);
	let results = $state<(AttemptState | 'pending')[]>(Array(6).fill('pending'));
	let recordState = $state<'idle' | 'recording' | 'processing'>('idle');
	let awaitingRating = $state(false);
	let ratingInFlight = $state(false);
	let currentAttemptId = $state<string | null>(null);
	let errorMessage = $state<string | null>(null);

	// Live amplitude ring buffer for the WaveformPanel `live` variant.
	let liveAmplitudes = $state<number[]>(Array(40).fill(0));

	const nextIndex = $derived(results.findIndex((r) => r === 'pending'));
	const complete = $derived(nextIndex === -1);
	const clearCount = $derived(results.filter((r) => r === 'clear').length);
	const scoreResults = $derived(
		results.map((r) => (r === 'pending' ? 'unknown' : r)) as AttemptState[]
	);

	function extFromMime(mime: string): string {
		return mime.includes('ogg') ? 'ogg' : 'webm';
	}

	// Response rating -> dot-track AttemptState (repeat is rendered as "missing").
	function toAttemptState(rating: AttemptRating | ''): AttemptState {
		if (rating === 'clear') return 'clear';
		if (rating === 'weak') return 'weak';
		if (rating === 'repeat') return 'missing';
		return 'unknown';
	}

	function resetForExercise(): void {
		total = exercise?.successCriteria?.total ?? 6;
		results = Array(total).fill('pending');
		recordState = 'idle';
		awaitingRating = false;
		ratingInFlight = false;
		currentAttemptId = null;
		errorMessage = null;
	}

	// Tiny client-side qualitative coach message keyed off clear-count vs total —
	// NO LLM, NO ratio rendered.
	const coachMessage = $derived.by(() => {
		if (clearCount >= total) return 'Отлично! Все повторы засчитаны — можно двигаться дальше.';
		if (clearCount === 0)
			return 'Пока ничего не засчитано. Произноси медленнее и чётко проговаривай окончания.';
		if (clearCount * 2 >= total)
			return 'Хорошая работа. Ещё немного внимания к трудным звукам — и будет чисто.';
		return 'Есть прогресс. Сфокусируйся на чётких окончаниях и не спеши.';
	});

	onMount(async () => {
		const authed = await ensureAuthed();
		if (!authed) {
			void goto('/login');
			return;
		}

		try {
			exercises = await listExercises();
		} catch {
			exercises = [];
		}

		if (exercises.length === 0) {
			emptyCorpus = true;
			loading = false;
			return;
		}

		exerciseIndex = 0;
		resetForExercise();

		// Empty corpus never reaches here — only create the recorder when we have
		// something to record.
		try {
			recorder = await createRecorder();
			unsubscribeAmplitude = recorder.onAmplitude((level) => {
				liveAmplitudes = [...liveAmplitudes.slice(1), level];
			});
		} catch (err) {
			if (err instanceof RecorderPermissionError || err instanceof RecorderUnsupportedError) {
				micError = true;
			} else {
				throw err;
			}
		}

		loading = false;
	});

	onDestroy(() => {
		unsubscribeAmplitude?.();
		recorder?.teardown();
	});

	async function handleToggle(): Promise<void> {
		if (!recorder) return;
		errorMessage = null;

		if (recordState === 'idle') {
			if (complete || awaitingRating) return;
			try {
				recorder.start();
				recordState = 'recording';
			} catch {
				errorMessage = 'Не удалось начать запись — попробуй ещё раз.';
				recordState = 'idle';
			}
			return;
		}

		if (recordState === 'recording') {
			recordState = 'processing';
			try {
				const blob = await recorder.stop();
				const attempt = await createAttempt({
					exerciseId: exercise!.id,
					blob,
					filename: `attempt.${extFromMime(recorder.mimeType)}`
				});
				currentAttemptId = attempt.id;
				awaitingRating = true;
				recordState = 'idle';
			} catch {
				// Network/upload error: retryable, and do NOT fill a dot.
				errorMessage = 'Не удалось загрузить запись — попробуй ещё раз.';
				recordState = 'idle';
			}
		}
	}

	async function handleRate(rating: AttemptRating): Promise<void> {
		if (!currentAttemptId || ratingInFlight) return;
		errorMessage = null;
		ratingInFlight = true;
		try {
			const updated = await setAttemptRating(currentAttemptId, rating);
			const i = results.findIndex((r) => r === 'pending');
			if (i !== -1) results[i] = toAttemptState(updated.rating);
			awaitingRating = false;
			currentAttemptId = null;
		} catch {
			// Retryable: keep the rating buttons, leave the dot unfilled.
			errorMessage = 'Не удалось сохранить оценку — попробуй ещё раз.';
		} finally {
			ratingInFlight = false;
		}
	}

	function nextExercise(): void {
		exerciseIndex = (exerciseIndex + 1) % exercises.length;
		resetForExercise();
	}
</script>

<main>
	{#if loading}
		<p class="notice">Загрузка…</p>
	{:else if emptyCorpus}
		<p class="notice">Упражнения не найдены.</p>
	{:else if exercise}
		<ExerciseCard {exercise} {stepLabel} />

		<section class="stage" aria-label="Прогресс попытки">
			<p class="prompt">Произнеси медленно:</p>
			<MiniGameStage {total} {results} activeIndex={complete ? undefined : nextIndex} />
		</section>

		<WaveformPanel amplitudes={liveAmplitudes} variant="live" />

		{#if errorMessage}
			<p class="error" role="alert">{errorMessage}</p>
		{/if}

		{#if micError}
			<p class="error" role="alert">
				Нет доступа к микрофону — разреши доступ и обнови страницу.
			</p>
		{:else if complete}
			<AttemptScore results={scoreResults} tempo="normal" volume="unrated" />
			<CoachFeedback heading="Итог упражнения" body={coachMessage} />
			<div class="actions">
				<button class="next-btn" onclick={nextExercise}>Следующее упражнение</button>
			</div>
		{:else if awaitingRating}
			<div class="rating" aria-label="Оцени попытку">
				<button
					class="rate rate-clear"
					disabled={ratingInFlight}
					onclick={() => handleRate('clear')}>засчитано</button
				>
				<button
					class="rate rate-weak"
					disabled={ratingInFlight}
					onclick={() => handleRate('weak')}>сомнительно</button
				>
				<button
					class="rate rate-missing"
					disabled={ratingInFlight}
					onclick={() => handleRate('repeat')}>повторить</button
				>
			</div>
		{:else}
			<div class="record">
				<RecordButton state={recordState} onToggle={handleToggle} />
			</div>
		{/if}

		{#if !complete}
			<CoachFeedback
				heading="Подсказка"
				body="Произноси медленно и чётко проговаривай окончания слов."
			/>
		{/if}
	{/if}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		max-width: var(--container-max-width);
		margin: 0 auto;
		padding: var(--space-6) var(--space-4) var(--space-8);
		background: var(--color-bg-primary);
	}

	.notice {
		text-align: center;
		color: var(--color-text-secondary);
		padding: var(--space-8) var(--space-4);
	}

	.stage {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-4);
	}

	.prompt {
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
	}

	.record {
		display: flex;
		justify-content: center;
	}

	.error {
		text-align: center;
		color: var(--color-error, var(--color-audio-record));
	}

	.rating {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-3);
	}

	.rate {
		padding: var(--space-3) var(--space-5);
		border-radius: var(--radius-pill);
		border: 2px solid var(--rate-color);
		background: transparent;
		color: var(--color-text-primary);
		font-size: var(--font-size-md);
		cursor: pointer;
		transition:
			background var(--duration-base) var(--easing-standard),
			transform var(--duration-fast) var(--easing-standard);
	}

	.rate:hover:not(:disabled) {
		background: var(--rate-color);
		color: var(--color-text-on-accent);
	}

	.rate:active:not(:disabled) {
		transform: scale(0.97);
	}

	.rate:disabled {
		cursor: default;
		opacity: 0.6;
	}

	.rate-clear {
		--rate-color: var(--color-attempt-clear);
	}

	.rate-weak {
		--rate-color: var(--color-attempt-weak);
	}

	.rate-missing {
		--rate-color: var(--color-attempt-missing);
	}

	.actions {
		display: flex;
		justify-content: center;
	}

	.next-btn {
		padding: var(--space-3) var(--space-6);
		border-radius: var(--radius-pill);
		border: none;
		background: var(--color-accent);
		color: var(--color-text-on-accent);
		font-size: var(--font-size-md);
		cursor: pointer;
		transition: background var(--duration-base) var(--easing-standard);
	}

	.next-btn:hover {
		background: var(--color-accent-strong);
	}
</style>
