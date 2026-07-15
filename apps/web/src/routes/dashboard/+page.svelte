<script lang="ts">
	// Dashboard screen (дизайн-вектор.md:237-258): the full DailyPlan composite
	// fed by real daily progress. The greeting is personalized from the
	// authenticated user; the day's verdict counts are bucketed into a single
	// qualitative ProgressBand client-side (the ratio is discarded, never rendered
	// — no fake precise score, CLAUDE.md).
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import DailyPlan from '$lib/components/DailyPlan.svelte';
	import { getProgress } from '$lib/api';
	import type { DashboardData, ProgressBand, ProgressCounts, SoundGroupProgress } from '$lib/types';
	import { authState } from '$lib/stores/auth.svelte';
	import { ensureAuthed } from '$lib/guards';

	// Format the CLIENT'S LOCAL calendar date as YYYY-MM-DD (NOT toISOString, which
	// is UTC — that would put "Сегодня" on the wrong day near local midnight).
	function localDay(): string {
		const now = new Date();
		const y = now.getFullYear();
		const m = String(now.getMonth() + 1).padStart(2, '0');
		const d = String(now.getDate()).padStart(2, '0');
		return `${y}-${m}-${d}`;
	}

	// Pure: bucket the day's clear-ratio into a coarse band, then discard the ratio.
	function bandFromCounts(counts: ProgressCounts): ProgressBand {
		const rated = counts.clear + counts.weak + counts.repeat;
		if (rated === 0) return 'starting';
		const ratio = counts.clear / rated;
		if (ratio >= 0.8) return 'confident';
		if (ratio >= 0.6) return 'developing';
		if (ratio >= 0.4) return 'inconsistent';
		return 'starting';
	}

	let progressRow = $state<SoundGroupProgress>({ soundGroup: 'Сегодня', band: 'starting' });

	onMount(async () => {
		if (!(await ensureAuthed())) {
			await goto('/login');
			return;
		}
		const counts = await getProgress(localDay());
		progressRow = { soundGroup: 'Сегодня', band: bandFromCounts(counts) };
	});

	const data = $derived<DashboardData>({
		greeting: authState.user ? `Добрый день, ${authState.user.displayName}` : 'Добрый день',
		focusLabel: 'Ежедневная практика',
		minutesPlanned: 10,
		goalText: 'Позанимайся сегодня, чтобы поддержать серию',
		soundGroups: [],
		progress: [progressRow],
		problemWords: []
	});

	function handleStartSession() {
		void goto('/exercise');
	}

	function handleStartGroup(soundGroup: string) {
		void soundGroup;
		void goto('/exercise');
	}
</script>

<main>
	{#if authState.user}
		<DailyPlan {data} onStartSession={handleStartSession} onStartGroup={handleStartGroup} />
	{/if}
</main>

<style>
	main {
		max-width: var(--container-max-width);
		margin: 0 auto;
		padding: var(--space-6) var(--space-4) var(--space-8);
		background: var(--color-bg-primary);
	}
</style>
