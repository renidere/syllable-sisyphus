<script lang="ts">
	// Per-sound-group card with the group's letters as SoundBadges, a goal line,
	// a coarse "N из total" clear-count, and a CTA (ELSA reference,
	// дизайн-вектор.md:28-39). The count is a plain tally of cleared repeats,
	// never a percentage.
	import type { SoundGroupPlan } from '$lib/types';
	import SoundBadge from './SoundBadge.svelte';

	let { plan, onStart }: { plan: SoundGroupPlan; onStart: () => void } = $props();

	// Split "р/л" into individual letters for the badge row.
	const letters = $derived(plan.soundGroup.split('/').map((s) => s.trim()));
</script>

<article class="card">
	<div class="sounds">
		{#each letters as letter (letter)}
			<SoundBadge sound={letter} size="sm" />
		{/each}
	</div>

	<p class="goal">{plan.goalText}</p>

	<div class="footer">
		<span class="count">{plan.clearCount} из {plan.total}</span>
		<button class="cta" onclick={onStart}>Тренировать</button>
	</div>
</article>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-5);
		border-radius: var(--radius-card);
		border: 1px solid var(--color-border-subtle);
		background: var(--color-bg-surface);
	}

	.sounds {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.goal {
		color: var(--color-text-secondary);
		line-height: var(--line-height-base);
	}

	.footer {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
	}

	.count {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.cta {
		padding: var(--space-2) var(--space-4);
		border: 1px solid var(--color-accent);
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-accent-strong);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-medium);
		cursor: pointer;
		transition:
			background var(--duration-base) var(--easing-standard),
			color var(--duration-base) var(--easing-standard);
	}

	.cta:hover {
		background: var(--color-accent);
		color: var(--color-text-on-accent);
	}
</style>
