<script lang="ts">
	import '$lib/styles/global.css';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { authState, initAuth, logout } from '$lib/stores/auth.svelte';

	let { children } = $props();

	// Hydrate the auth state once at the top level so every route sees the user.
	onMount(() => {
		void initAuth();
	});

	async function handleLogout() {
		await logout();
		await goto('/login');
	}
</script>

<nav>
	<a href="/">Здоровье</a>
	{#if authState.user}
		<a href="/dashboard">План</a>
		<a href="/exercise">Упражнение</a>
		<a href="/result">Результат</a>
	{:else}
		<a href="/login">Войти</a>
		<a href="/register">Регистрация</a>
	{/if}
	<a href="/design-tokens">Токены</a>

	{#if authState.user}
		<span class="spacer"></span>
		<span class="user">{authState.user.displayName}</span>
		<button class="logout" type="button" onclick={handleLogout}>Выйти</button>
	{/if}
</nav>

{@render children()}

<style>
	nav {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
		align-items: center;
		max-width: var(--container-max-width);
		margin: 0 auto;
		padding: var(--space-4) var(--space-4);
	}

	nav a {
		color: var(--color-text-secondary);
		text-decoration: none;
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-medium);
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-control);
		transition: color var(--duration-fast) var(--easing-standard),
			background var(--duration-fast) var(--easing-standard);
	}

	nav a:hover {
		color: var(--color-text-primary);
		background: var(--color-bg-sunken);
	}

	.spacer {
		flex: 1 1 auto;
	}

	.user {
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-medium);
		color: var(--color-text-primary);
	}

	.logout {
		border: 1px solid var(--color-border-subtle);
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-text-secondary);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-medium);
		padding: var(--space-1) var(--space-3);
		cursor: pointer;
		transition: color var(--duration-fast) var(--easing-standard),
			border-color var(--duration-fast) var(--easing-standard);
	}

	.logout:hover {
		color: var(--color-text-primary);
		border-color: var(--color-border-strong);
	}
</style>
