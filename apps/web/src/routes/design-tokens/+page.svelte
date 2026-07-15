<script lang="ts">
	// Living style-guide preview for the design tokens defined in
	// $lib/styles/tokens.css. Pure QA surface — no product logic here.

	type Swatch = { name: string; varName: string };

	const baseColors: Swatch[] = [
		{ name: 'bg-primary', varName: '--color-bg-primary' },
		{ name: 'bg-surface', varName: '--color-bg-surface' },
		{ name: 'bg-sunken', varName: '--color-bg-sunken' },
		{ name: 'accent', varName: '--color-accent' },
		{ name: 'accent-strong', varName: '--color-accent-strong' },
		{ name: 'accent-soft', varName: '--color-accent-soft' },
		{ name: 'success', varName: '--color-success' },
		{ name: 'success-soft', varName: '--color-success-soft' },
		{ name: 'warning', varName: '--color-warning' },
		{ name: 'warning-soft', varName: '--color-warning-soft' },
		{ name: 'error', varName: '--color-error' },
		{ name: 'error-soft', varName: '--color-error-soft' },
		{ name: 'text-primary', varName: '--color-text-primary' },
		{ name: 'text-secondary', varName: '--color-text-secondary' },
		{ name: 'text-muted', varName: '--color-text-muted' },
		{ name: 'border-subtle', varName: '--color-border-subtle' },
		{ name: 'border-strong', varName: '--color-border-strong' }
	];

	const attemptColors: Swatch[] = [
		{ name: 'attempt-clear', varName: '--color-attempt-clear' },
		{ name: 'attempt-clear-soft', varName: '--color-attempt-clear-soft' },
		{ name: 'attempt-weak', varName: '--color-attempt-weak' },
		{ name: 'attempt-weak-soft', varName: '--color-attempt-weak-soft' },
		{ name: 'attempt-missing', varName: '--color-attempt-missing' },
		{ name: 'attempt-missing-soft', varName: '--color-attempt-missing-soft' },
		{ name: 'attempt-unknown', varName: '--color-attempt-unknown' },
		{ name: 'attempt-unknown-soft', varName: '--color-attempt-unknown-soft' }
	];

	const scoreColors: Swatch[] = [
		{ name: 'score-good', varName: '--color-score-good' },
		{ name: 'score-warn', varName: '--color-score-warn' },
		{ name: 'score-bad', varName: '--color-score-bad' }
	];

	const audioColors: Swatch[] = [
		{ name: 'audio-wave', varName: '--color-audio-wave' },
		{ name: 'audio-wave-muted', varName: '--color-audio-wave-muted' },
		{ name: 'audio-record', varName: '--color-audio-record' }
	];

	const radii = [
		{ name: 'sm', varName: '--radius-sm' },
		{ name: 'md', varName: '--radius-md' },
		{ name: 'lg', varName: '--radius-lg' },
		{ name: 'pill', varName: '--radius-pill' }
	];

	const spacing = [
		{ name: 'space-1', varName: '--space-1' },
		{ name: 'space-2', varName: '--space-2' },
		{ name: 'space-3', varName: '--space-3' },
		{ name: 'space-4', varName: '--space-4' },
		{ name: 'space-5', varName: '--space-5' },
		{ name: 'space-6', varName: '--space-6' },
		{ name: 'space-7', varName: '--space-7' },
		{ name: 'space-8', varName: '--space-8' }
	];

	const typeScale = [
		{ name: 'xs', varName: '--font-size-xs' },
		{ name: 'sm', varName: '--font-size-sm' },
		{ name: 'base', varName: '--font-size-base' },
		{ name: 'md', varName: '--font-size-md' },
		{ name: 'lg', varName: '--font-size-lg' },
		{ name: 'xl', varName: '--font-size-xl' },
		{ name: '2xl', varName: '--font-size-2xl' }
	];

	const motions = [
		{ name: 'fast', varName: '--duration-fast' },
		{ name: 'base', varName: '--duration-base' },
		{ name: 'slow', varName: '--duration-slow' }
	];

	let motionOn = $state(false);
</script>

<main>
	<h1>Дизайн-токены</h1>
	<p class="lead">Живой каталог токенов из <code>$lib/styles/tokens.css</code>.</p>

	<section>
		<h2>Цвета — база</h2>
		<div class="swatches">
			{#each baseColors as c (c.varName)}
				<div class="swatch">
					<div class="chip" style="background: var({c.varName})"></div>
					<span class="chip-name">{c.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Цвета — состояние попытки</h2>
		<div class="swatches">
			{#each attemptColors as c (c.varName)}
				<div class="swatch">
					<div class="chip" style="background: var({c.varName})"></div>
					<span class="chip-name">{c.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Цвета — агрегатная оценка</h2>
		<div class="swatches">
			{#each scoreColors as c (c.varName)}
				<div class="swatch">
					<div class="chip" style="background: var({c.varName})"></div>
					<span class="chip-name">{c.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Цвета — аудио</h2>
		<div class="swatches">
			{#each audioColors as c (c.varName)}
				<div class="swatch">
					<div class="chip" style="background: var({c.varName})"></div>
					<span class="chip-name">{c.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Радиусы</h2>
		<div class="radii">
			{#each radii as r (r.varName)}
				<div class="radius-item">
					<div class="radius-box" style="border-radius: var({r.varName})"></div>
					<span class="chip-name">{r.name}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Отступы</h2>
		<div class="ruler">
			{#each spacing as s (s.varName)}
				<div class="ruler-row">
					<span class="chip-name">{s.name}</span>
					<div class="ruler-bar" style="width: var({s.varName})"></div>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>Типографика</h2>
		<div class="type-scale">
			{#each typeScale as t (t.varName)}
				<div class="type-row" style="font-size: var({t.varName})">
					<span class="type-name">{t.name}</span>
					<span>Съешь ещё этих мягких булок</span>
				</div>
			{/each}
			<p class="mono">са — ша — за — жа — ча — ща</p>
		</div>
	</section>

	<section>
		<h2>Анимация</h2>
		<p class="lead">Переключи, чтобы увидеть переходы на разных длительностях.</p>
		<button class="toggle" onclick={() => (motionOn = !motionOn)}>
			{motionOn ? 'Сбросить' : 'Запустить'}
		</button>
		<div class="motion-row">
			{#each motions as m (m.varName)}
				<div class="motion-item">
					<div
						class="motion-box"
						class:on={motionOn}
						style="transition-duration: var({m.varName})"
					></div>
					<span class="chip-name">{m.name}</span>
				</div>
			{/each}
		</div>
	</section>
</main>

<style>
	main {
		max-width: var(--container-max-width);
		margin: 0 auto var(--space-8);
		padding: 0 var(--space-4);
	}

	h1 {
		font-size: var(--font-size-xl);
		margin-bottom: var(--space-2);
	}

	h2 {
		font-size: var(--font-size-lg);
		margin-bottom: var(--space-4);
	}

	.lead {
		color: var(--color-text-secondary);
		margin-bottom: var(--space-4);
	}

	section {
		margin-top: var(--space-7);
	}

	code {
		font-family: var(--font-family-mono);
		background: var(--color-bg-sunken);
		padding: 0 var(--space-1);
		border-radius: var(--radius-sm);
	}

	.swatches {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
		gap: var(--space-4);
	}

	.swatch {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.chip {
		height: 56px;
		border-radius: var(--radius-md);
		border: 1px solid var(--color-border-subtle);
	}

	.chip-name {
		font-size: var(--font-size-xs);
		color: var(--color-text-muted);
		font-family: var(--font-family-mono);
	}

	.radii {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-5);
	}

	.radius-item {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
	}

	.radius-box {
		width: 72px;
		height: 72px;
		background: var(--color-accent-soft);
		border: 1px solid var(--color-accent);
	}

	.ruler {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.ruler-row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	.ruler-row .chip-name {
		width: 72px;
	}

	.ruler-bar {
		height: 16px;
		background: var(--color-accent);
		border-radius: var(--radius-sm);
	}

	.type-scale {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.type-row {
		display: flex;
		align-items: baseline;
		gap: var(--space-4);
		line-height: var(--line-height-tight);
	}

	.type-name {
		font-size: var(--font-size-xs);
		font-family: var(--font-family-mono);
		color: var(--color-text-muted);
		width: 48px;
		flex-shrink: 0;
	}

	.mono {
		font-family: var(--font-family-mono);
		letter-spacing: var(--letter-spacing-wide);
		font-size: var(--font-size-lg);
		margin-top: var(--space-3);
	}

	.toggle {
		font: inherit;
		cursor: pointer;
		color: var(--color-text-on-accent);
		background: var(--color-accent);
		border: none;
		border-radius: var(--radius-control);
		padding: var(--space-2) var(--space-4);
		margin-bottom: var(--space-4);
		transition: background var(--duration-fast) var(--easing-standard);
	}

	.toggle:hover {
		background: var(--color-accent-strong);
	}

	.motion-row {
		display: flex;
		gap: var(--space-6);
	}

	.motion-item {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
	}

	.motion-box {
		width: 48px;
		height: 48px;
		background: var(--color-accent);
		border-radius: var(--radius-md);
		transform: translateX(0);
		transition-property: transform, background, border-radius;
		transition-timing-function: var(--easing-standard);
	}

	.motion-box.on {
		transform: translateX(96px);
		background: var(--color-success);
		border-radius: var(--radius-pill);
	}

	@media (prefers-reduced-motion: reduce) {
		.motion-box {
			transition: none;
		}
	}
</style>
