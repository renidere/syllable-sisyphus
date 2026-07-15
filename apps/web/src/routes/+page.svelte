<script lang="ts">
	import { onMount } from 'svelte';
	import { getHealth } from '$lib/api';

	let status = $state('checking…');

	onMount(async () => {
		try {
			status = (await getHealth()).status;
		} catch {
			status = 'unreachable';
		}
	});
</script>

<main>
	<h1>syllable-sisyphus</h1>
	<p>Adaptive diction trainer — iteration&nbsp;1 skeleton.</p>
	<p>API health: <strong>{status}</strong></p>
</main>

<style>
	main {
		max-width: 40rem;
		margin: 4rem auto;
		padding: 0 1rem;
		font-family: system-ui, sans-serif;
	}
</style>
