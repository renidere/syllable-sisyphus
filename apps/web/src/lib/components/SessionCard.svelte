<script lang="ts">
	// Dashboard hero card — greeting, today's focus, planned minutes, the main
	// goal, and a primary CTA to start the session (дизайн-вектор.md:239-247).
	let {
		greeting,
		focusLabel,
		minutesPlanned,
		goalText,
		ctaLabel,
		onStart
	}: {
		greeting: string;
		focusLabel: string;
		minutesPlanned: number;
		goalText: string;
		ctaLabel: string;
		onStart: () => void;
	} = $props();
</script>

<section class="card">
	<header class="head">
		<h1 class="greeting">{greeting}</h1>
		<p class="focus">Сегодня: <strong>{focusLabel}</strong></p>
		<p class="minutes">{minutesPlanned} минут практики</p>
	</header>

	<div class="goal">
		<span class="goal-label">Главная цель</span>
		<p class="goal-text">{goalText}</p>
	</div>

	<button class="cta" onclick={onStart}>{ctaLabel}</button>
</section>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		padding: var(--space-6);
		border-radius: var(--radius-card);
		background: var(--color-bg-surface);
		box-shadow: var(--shadow-card);
	}

	.head {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.greeting {
		font-size: var(--font-size-xl);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.focus {
		font-size: var(--font-size-md);
		color: var(--color-text-secondary);
	}

	.focus strong {
		color: var(--color-text-primary);
		font-weight: var(--font-weight-medium);
	}

	.minutes {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.goal {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-4);
		border-radius: var(--radius-control);
		background: var(--color-bg-sunken);
	}

	.goal-label {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.goal-text {
		font-size: var(--font-size-md);
		color: var(--color-text-primary);
	}

	.cta {
		align-self: flex-start;
		padding: var(--space-3) var(--space-6);
		border: none;
		border-radius: var(--radius-control);
		background: var(--color-accent);
		color: var(--color-text-on-accent);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-medium);
		cursor: pointer;
		transition:
			background var(--duration-base) var(--easing-standard),
			transform var(--duration-fast) var(--easing-standard);
	}

	.cta:hover {
		background: var(--color-accent-strong);
	}

	.cta:active {
		transform: scale(0.98);
	}
</style>
