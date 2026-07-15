<script lang="ts">
	// The "6 из 6" live dot track (mirrors data/exercises/games/six_of_six.json,
	// rules.total = 6). Each slot is either a per-repeat AttemptState verdict or
	// 'pending' (not yet attempted). NOTE: 'pending' (hollow slot) is distinct
	// from the 'unknown' verdict, which is a real "could not evaluate" outcome.
	import type { AttemptState } from '$lib/types';

	let {
		total = 6,
		results,
		activeIndex
	}: {
		total?: number;
		results: (AttemptState | 'pending')[];
		activeIndex?: number;
	} = $props();

	// Normalise the track to exactly `total` slots, padding with 'pending'.
	const slots = $derived(
		Array.from({ length: total }, (_, i) => results[i] ?? 'pending') as (AttemptState | 'pending')[]
	);
</script>

<div class="track" role="list" aria-label="Прогресс попыток">
	{#each slots as slot, i (i)}
		<span
			class="dot"
			class:pending={slot === 'pending'}
			class:active={i === activeIndex}
			role="listitem"
			style={slot === 'pending' ? '' : `--dot-color: var(--color-attempt-${slot});`}
		></span>
	{/each}
</div>

<style>
	.track {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	.dot {
		width: 1.25rem;
		height: 1.25rem;
		border-radius: var(--radius-pill);
		background: var(--dot-color, var(--color-text-muted));
		transition:
			background var(--duration-base) var(--easing-standard),
			transform var(--duration-fast) var(--easing-standard);
	}

	/* Not-yet-attempted slot: hollow ring, distinct from any real verdict. */
	.dot.pending {
		background: transparent;
		border: 2px solid var(--color-border-strong);
	}

	.dot.active {
		transform: scale(1.15);
		box-shadow: var(--focus-ring);
	}
</style>
