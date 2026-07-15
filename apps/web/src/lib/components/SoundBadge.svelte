<script lang="ts">
	// Small pill labelling one target sound (р, л, щ, скл), optionally colored by
	// its per-repeat verdict. Neutral border when `state` is omitted; an
	// --color-attempt-*-soft fill + --color-attempt-* text when it is set.
	import type { AttemptState } from '$lib/types';

	let {
		sound,
		state,
		size = 'md'
	}: { sound: string; state?: AttemptState; size?: 'sm' | 'md' } = $props();
</script>

<span
	class="badge"
	class:sm={size === 'sm'}
	class:colored={state !== undefined}
	style={state
		? `--badge-color: var(--color-attempt-${state}); --badge-bg: var(--color-attempt-${state}-soft);`
		: ''}
>
	{sound}
</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 2rem;
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius-pill);
		border: 1px solid var(--color-border-strong);
		background: var(--color-bg-surface);
		color: var(--color-text-primary);
		font-family: var(--font-family-mono);
		font-size: var(--font-size-base);
		font-weight: var(--font-weight-medium);
		line-height: var(--line-height-tight);
	}

	.badge.sm {
		min-width: 1.5rem;
		padding: 0 var(--space-2);
		font-size: var(--font-size-sm);
	}

	.badge.colored {
		border-color: transparent;
		background: var(--badge-bg);
		color: var(--badge-color);
	}
</style>
