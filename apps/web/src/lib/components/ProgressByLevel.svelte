<script lang="ts">
	// Progress-by-sound-group list rendered as a 4-segment QUALITATIVE band bar,
	// NEVER a percentage (Architecture decision #1: docs/scoring.md:44,
	// CLAUDE.md:75 ban fake-precise scores). дизайн-вектор.md's illustrative
	// "74%" numbers are bucketed into a ProgressBand upstream and never reach
	// this component. Each row fills the segments up to its current band and
	// colors them by the band → color mapping from design-system.md#progressbylevel.
	import type { ProgressBand, SoundGroupProgress } from '$lib/types';

	let { rows }: { rows: SoundGroupProgress[] } = $props();

	// Ordered weakest → strongest; index drives how many of the 4 segments fill.
	const bandOrder: ProgressBand[] = ['starting', 'inconsistent', 'developing', 'confident'];

	const bandColor: Record<ProgressBand, string> = {
		starting: 'var(--color-text-muted)',
		inconsistent: 'var(--color-score-warn)',
		developing: 'var(--color-accent)',
		confident: 'var(--color-score-good)'
	};

	const bandLabel: Record<ProgressBand, string> = {
		starting: 'начало',
		inconsistent: 'нестабильно',
		developing: 'развивается',
		confident: 'уверенно'
	};

	const trendGlyph: Record<NonNullable<SoundGroupProgress['trend']>, string> = {
		up: '↑',
		down: '↓',
		flat: '→'
	};
</script>

<section class="progress">
	<h2 class="title">Прогресс по звукам</h2>
	<ul class="rows">
		{#each rows as row (row.soundGroup)}
			<li class="row">
				<span class="group">{row.soundGroup}</span>
				<div
					class="bar"
					role="img"
					aria-label={`${row.soundGroup}: ${bandLabel[row.band]}`}
					style={`--band-color: ${bandColor[row.band]};`}
				>
					{#each bandOrder as band, i (band)}
						<span class="segment" class:filled={i <= bandOrder.indexOf(row.band)}></span>
					{/each}
				</div>
				<span class="band-label">
					{bandLabel[row.band]}
					{#if row.trend}<span class="trend">{trendGlyph[row.trend]}</span>{/if}
				</span>
			</li>
		{/each}
	</ul>
</section>

<style>
	.progress {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		padding: var(--space-5);
		border-radius: var(--radius-card);
		background: var(--color-bg-surface);
		box-shadow: var(--shadow-card);
	}

	.title {
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.rows {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.row {
		display: grid;
		grid-template-columns: 6rem 1fr auto;
		align-items: center;
		gap: var(--space-4);
	}

	.group {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-sm);
		color: var(--color-text-primary);
	}

	.bar {
		display: flex;
		gap: var(--space-1);
	}

	.segment {
		flex: 1;
		height: 8px;
		border-radius: var(--radius-sm);
		background: var(--color-bg-sunken);
		transition: background var(--duration-base) var(--easing-standard);
	}

	.segment.filled {
		background: var(--band-color);
	}

	.band-label {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
		white-space: nowrap;
	}

	.trend {
		color: var(--color-text-muted);
	}
</style>
