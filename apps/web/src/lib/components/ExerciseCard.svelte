<script lang="ts">
	// Header for the current exercise — title, level/type line, target sounds as
	// SoundBadges, and a large target-text line (syllable/word chain) rendered
	// monospaced with wide tracking so the chain reads clearly.
	import type { Exercise } from '$lib/types';
	import SoundBadge from './SoundBadge.svelte';

	let { exercise, stepLabel }: { exercise: Exercise; stepLabel?: string } = $props();
</script>

<article class="card">
	<header class="head">
		<div class="titles">
			<h2 class="title">{exercise.title}</h2>
			<p class="meta">Уровень {exercise.level} · {exercise.type}</p>
		</div>
		{#if stepLabel}
			<span class="step">{stepLabel}</span>
		{/if}
	</header>

	{#if exercise.targetSounds.length > 0}
		<div class="sounds">
			{#each exercise.targetSounds as sound (sound)}
				<SoundBadge {sound} size="sm" />
			{/each}
		</div>
	{/if}

	<p class="target">{exercise.targetText}</p>
</article>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		padding: var(--space-5);
		border-radius: var(--radius-card);
		background: var(--color-bg-surface);
		box-shadow: var(--shadow-card);
	}

	.head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-3);
	}

	.titles {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.title {
		font-size: var(--font-size-lg);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.meta {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.step {
		flex-shrink: 0;
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius-pill);
		background: var(--color-bg-sunken);
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
		white-space: nowrap;
	}

	.sounds {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.target {
		padding: var(--space-5);
		border-radius: var(--radius-control);
		background: var(--color-bg-sunken);
		color: var(--color-text-primary);
		font-family: var(--font-family-mono);
		font-size: var(--font-size-xl);
		letter-spacing: var(--letter-spacing-wide);
		line-height: var(--line-height-loose);
		text-align: center;
	}
</style>
