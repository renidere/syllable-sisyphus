<script lang="ts">
	// Result screen (дизайн-вектор.md:287-304): a title, the AttemptScore summary
	// (clear-count + tempo + volume, never a percentage), a "Что получилось" group
	// and a "Что повторить" group of ProblemWordChip, then a CoachFeedback panel
	// with the recommended next exercise, in the brief's order.
	//
	// Pure front-end composition of a static mock — no network, no audio.
	import AttemptScore from '$lib/components/AttemptScore.svelte';
	import ProblemWordChip from '$lib/components/ProblemWordChip.svelte';
	import CoachFeedback from '$lib/components/CoachFeedback.svelte';
	import {
		resultResults,
		resultTempo,
		resultVolume,
		resultAchieved,
		resultToRepeat,
		resultFeedback
	} from '$lib/mock/result';
</script>

<main>
	<h1 class="title">Результат попытки</h1>

	<AttemptScore results={resultResults} tempo={resultTempo} volume={resultVolume} />

	<section class="group" aria-label="Что получилось">
		<h2 class="group-title">Что получилось</h2>
		<div class="chips">
			{#each resultAchieved as item (item.word)}
				<ProblemWordChip word={item.word} hint={item.hint} state={item.state} />
			{/each}
		</div>
	</section>

	<section class="group" aria-label="Что повторить">
		<h2 class="group-title">Что повторить</h2>
		<div class="chips">
			{#each resultToRepeat as item (item.word)}
				<ProblemWordChip word={item.word} hint={item.hint} state={item.state} />
			{/each}
		</div>
	</section>

	<CoachFeedback
		heading={resultFeedback.heading}
		body={resultFeedback.body}
		nextExercise={resultFeedback.nextExercise}
	/>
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

	.title {
		font-size: var(--font-size-lg);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.group {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.group-title {
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
	}
</style>
