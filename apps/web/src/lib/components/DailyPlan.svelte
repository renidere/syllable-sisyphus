<script lang="ts">
	// The full Dashboard content, composing (top → bottom, per
	// дизайн-вектор.md:237-258): SessionCard hero → list of SoundGroupCard
	// (data.soundGroups) → ProgressByLevel (data.progress) → a row of
	// ProblemWordChip (data.problemWords).
	import type { DashboardData } from '$lib/types';
	import SessionCard from './SessionCard.svelte';
	import SoundGroupCard from './SoundGroupCard.svelte';
	import ProgressByLevel from './ProgressByLevel.svelte';
	import ProblemWordChip from './ProblemWordChip.svelte';

	let {
		data,
		onStartSession,
		onStartGroup
	}: {
		data: DashboardData;
		onStartSession: () => void;
		onStartGroup: (soundGroup: string) => void;
	} = $props();
</script>

<div class="plan">
	<SessionCard
		greeting={data.greeting}
		focusLabel={data.focusLabel}
		minutesPlanned={data.minutesPlanned}
		goalText={data.goalText}
		ctaLabel="Начать занятие"
		onStart={onStartSession}
	/>

	<section class="groups">
		{#each data.soundGroups as plan (plan.soundGroup)}
			<SoundGroupCard {plan} onStart={() => onStartGroup(plan.soundGroup)} />
		{/each}
	</section>

	<ProgressByLevel rows={data.progress} />

	{#if data.problemWords.length > 0}
		<section class="problems">
			<h2 class="problems-title">Последние проблемные слова</h2>
			<div class="chips">
				{#each data.problemWords as word (word.word)}
					<ProblemWordChip word={word.word} hint={word.hint} state={word.state} />
				{/each}
			</div>
		</section>
	{/if}
</div>

<style>
	.plan {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
	}

	.groups {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: var(--space-4);
	}

	.problems {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.problems-title {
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
