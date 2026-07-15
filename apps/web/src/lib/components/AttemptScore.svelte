<script lang="ts">
	// Post-attempt summary — a clear-count ("Засчитано: 4 / 6") plus tempo and
	// volume readouts.
	//
	// HARD RULE: never render a numeric/precise score or percentage here. We show
	// only the coarse clear-count (a count of 'clear' verdicts out of the total
	// repeats) and qualitative tempo/volume labels. See CLAUDE.md:75 and
	// docs/scoring.md:44 ("not shown as raw percentages"). The clear-count is
	// derived in-component from `results`, never accepted as a pre-computed number.
	import type { AttemptState, Tempo, Volume } from '$lib/types';

	let {
		results,
		tempo,
		volume
	}: { results: AttemptState[]; tempo: Tempo; volume: Volume } = $props();

	const clearCount = $derived(results.filter((r) => r === 'clear').length);
	const total = $derived(results.length);

	const tempoLabels: Record<Tempo, string> = {
		slow: 'медленно',
		normal: 'норма',
		fast: 'немного быстро'
	};

	const volumeLabels: Record<Volume, string> = {
		quiet: 'тихо',
		normal: 'норма',
		loud: 'громко',
		unrated: 'не оценено'
	};
</script>

<section class="score">
	<div class="count">
		<span class="count-label">Засчитано</span>
		<span class="count-value">{clearCount} / {total}</span>
	</div>

	<dl class="readouts">
		<div class="readout">
			<dt>Темп</dt>
			<dd>{tempoLabels[tempo]}</dd>
		</div>
		<div class="readout">
			<dt>Громкость</dt>
			<dd>{volumeLabels[volume]}</dd>
		</div>
	</dl>
</section>

<style>
	.score {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		padding: var(--space-5);
		border-radius: var(--radius-card);
		background: var(--color-bg-surface);
		box-shadow: var(--shadow-card);
	}

	.count {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		align-items: center;
	}

	.count-label {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.count-value {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-2xl);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
		letter-spacing: var(--letter-spacing-wide);
	}

	.readouts {
		display: flex;
		gap: var(--space-6);
		justify-content: center;
		margin: 0;
	}

	.readout {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		align-items: center;
	}

	.readout dt {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.readout dd {
		margin: 0;
		font-size: var(--font-size-md);
		color: var(--color-text-secondary);
	}
</style>
