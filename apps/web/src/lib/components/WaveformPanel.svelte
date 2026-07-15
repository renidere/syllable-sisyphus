<script lang="ts">
	// CSS-only amplitude bar visualization.
	//
	// Presentational only: this iteration renders the `static` variant from mock
	// `amplitudes`. The `live` variant needs an AnalyserNode fed from
	// apps/web/src/lib/audio/recorder.ts (a stub this iteration) — deferred.
	let {
		amplitudes,
		variant = 'static'
	}: { amplitudes: number[]; variant?: 'static' | 'live' } = $props();

	// Amplitudes are expected normalized to 0..1; clamp defensively so mock data
	// can never blow the panel height out.
	function barHeight(amp: number): number {
		const clamped = Math.max(0, Math.min(1, amp));
		return Math.max(6, Math.round(clamped * 100));
	}
</script>

<div class="waveform" class:live={variant === 'live'}>
	{#each amplitudes as amp, i (i)}
		<span class="bar" style="height: {barHeight(amp)}%"></span>
	{/each}
</div>

<style>
	.waveform {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 3px;
		height: 96px;
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-control);
		background: var(--color-bg-sunken);
		/* subtle center baseline in the muted audio token */
		background-image: linear-gradient(
			var(--color-audio-wave-muted),
			var(--color-audio-wave-muted)
		);
		background-size: 100% 2px;
		background-position: center;
		background-repeat: no-repeat;
		overflow: hidden;
	}

	.bar {
		flex: 1 1 0;
		max-width: 8px;
		min-height: 6px;
		border-radius: var(--radius-pill);
		background: var(--color-audio-wave);
	}

	/* The `live` variant will be driven by an AnalyserNode later; for now it only
	   differs by using the muted wave color to signal its placeholder status. */
	.live .bar {
		background: var(--color-audio-wave-muted);
	}
</style>
