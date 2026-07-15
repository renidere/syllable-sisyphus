<script lang="ts">
	// The primary record affordance — a big circular button with idle / recording
	// / processing states.
	//
	// Presentational only this iteration: it reflects `state` and emits `onToggle`,
	// but performs no capture. Real getUserMedia / MediaRecorder wiring lands when
	// apps/web/src/lib/audio/recorder.ts:1-8 (currently a stub) is implemented.
	let {
		state,
		onToggle,
		label
	}: {
		state: 'idle' | 'recording' | 'processing';
		onToggle: () => void;
		label?: string;
	} = $props();

	const defaultLabels: Record<typeof state, string> = {
		idle: 'Записать',
		recording: 'Остановить',
		processing: 'Обработка…'
	};

	const resolvedLabel = $derived(label ?? defaultLabels[state]);
</script>

<div class="record">
	<button
		class="btn"
		class:recording={state === 'recording'}
		class:processing={state === 'processing'}
		onclick={onToggle}
		disabled={state === 'processing'}
		aria-label={resolvedLabel}
		aria-pressed={state === 'recording'}
	>
		<span class="glyph"></span>
	</button>
	<span class="label">{resolvedLabel}</span>
</div>

<style>
	.record {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-3);
	}

	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 96px;
		height: 96px;
		border-radius: var(--radius-pill);
		border: none;
		background: var(--color-accent);
		color: var(--color-text-on-accent);
		cursor: pointer;
		transition:
			background var(--duration-base) var(--easing-standard),
			transform var(--duration-fast) var(--easing-standard);
	}

	.btn:hover {
		background: var(--color-accent-strong);
	}

	.btn:active {
		transform: scale(0.97);
	}

	.btn:disabled {
		cursor: default;
		opacity: 0.7;
	}

	.glyph {
		width: 28px;
		height: 28px;
		border-radius: var(--radius-pill);
		background: var(--color-text-on-accent);
		transition:
			border-radius var(--duration-base) var(--easing-standard),
			width var(--duration-base) var(--easing-standard),
			height var(--duration-base) var(--easing-standard);
	}

	/* Recording: red dot morphs to a rounded square + a slow calm pulse. */
	.btn.recording {
		background: var(--color-audio-record);
		animation: pulse var(--duration-slow) var(--easing-standard) infinite alternate;
	}

	.btn.recording .glyph {
		width: 24px;
		height: 24px;
		border-radius: var(--radius-sm);
	}

	.btn.processing .glyph {
		border-radius: var(--radius-pill);
		animation: spin 900ms linear infinite;
		border: 3px solid var(--color-text-on-accent);
		border-top-color: transparent;
		background: transparent;
		box-sizing: border-box;
	}

	.label {
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
	}

	@keyframes pulse {
		from {
			box-shadow: 0 0 0 0 var(--color-error-soft);
		}
		to {
			box-shadow: 0 0 0 12px transparent;
		}
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	/* Respect users who prefer reduced motion: no pulse / spin, states still
	   read from color + glyph shape. */
	@media (prefers-reduced-motion: reduce) {
		.btn.recording,
		.btn.processing .glyph {
			animation: none;
		}
	}
</style>
