<script lang="ts">
	// One problem word + optional short hint (e.g. "фонарь: слабая финальная рь").
	// A left accent bar is colored by the per-repeat verdict; defaults to 'weak'.
	import type { AttemptState } from '$lib/types';

	let {
		word,
		hint,
		state = 'weak'
	}: { word: string; hint?: string; state?: AttemptState } = $props();
</script>

<div class="chip" style="--accent: var(--color-attempt-{state});">
	<span class="word">{word}</span>
	{#if hint}
		<span class="hint">{hint}</span>
	{/if}
</div>

<style>
	.chip {
		display: inline-flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-2) var(--space-3);
		padding-left: var(--space-4);
		border-radius: var(--radius-control);
		border: 1px solid var(--color-border-subtle);
		border-left: 4px solid var(--accent);
		background: var(--color-bg-surface);
	}

	.word {
		font-weight: var(--font-weight-medium);
		color: var(--color-text-primary);
	}

	.hint {
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
	}
</style>
