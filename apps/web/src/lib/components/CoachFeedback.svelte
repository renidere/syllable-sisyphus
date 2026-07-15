<script lang="ts">
	// The "Подсказка" / "Следующее упражнение" text panel from the (future) Coach
	// agent (docs/llm-agents.md). Static copy for now; an optional nextExercise
	// preview shows the title + target-text chain of the recommended follow-up.
	let {
		heading,
		body,
		nextExercise
	}: {
		heading: string;
		body: string;
		nextExercise?: { title: string; targetText: string };
	} = $props();
</script>

<section class="feedback">
	<h3 class="heading">{heading}</h3>
	<p class="body">{body}</p>

	{#if nextExercise}
		<div class="next">
			<span class="next-label">Следующее упражнение</span>
			<span class="next-title">{nextExercise.title}</span>
			<span class="next-target">{nextExercise.targetText}</span>
		</div>
	{/if}
</section>

<style>
	.feedback {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-5);
		border-radius: var(--radius-card);
		border: 1px solid var(--color-border-subtle);
		background: var(--color-accent-soft);
	}

	.heading {
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	.body {
		color: var(--color-text-secondary);
		line-height: var(--line-height-loose);
	}

	.next {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin-top: var(--space-2);
		padding: var(--space-4);
		border-radius: var(--radius-control);
		background: var(--color-bg-surface);
	}

	.next-label {
		font-size: var(--font-size-sm);
		color: var(--color-text-muted);
	}

	.next-title {
		font-weight: var(--font-weight-medium);
		color: var(--color-text-primary);
	}

	.next-target {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
		letter-spacing: var(--letter-spacing-wide);
		color: var(--color-text-secondary);
	}
</style>
