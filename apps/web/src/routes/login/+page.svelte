<script lang="ts">
	// Login screen: email + password, delegates to the auth store, then routes to
	// the dashboard. A 401 is surfaced as an invalid-credentials message.
	import { goto } from '$app/navigation';
	import { login } from '$lib/stores/auth.svelte';
	import type { ApiError } from '$lib/api';

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let submitting = $state(false);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) return;
		error = '';
		submitting = true;
		try {
			await login(email, password);
			await goto('/dashboard');
		} catch (err) {
			const status = (err as ApiError).status;
			error =
				status === 401
					? 'Неверный email или пароль.'
					: 'Не удалось войти. Попробуй ещё раз.';
		} finally {
			submitting = false;
		}
	}
</script>

<main>
	<section class="card">
		<h1>Войти</h1>
		<form onsubmit={handleSubmit}>
			<label class="field">
				<span>Email</span>
				<input type="email" bind:value={email} autocomplete="email" required />
			</label>
			<label class="field">
				<span>Пароль</span>
				<input
					type="password"
					bind:value={password}
					autocomplete="current-password"
					required
				/>
			</label>

			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}

			<button class="submit" type="submit" disabled={submitting}>Войти</button>
		</form>

		<p class="alt">
			Нет аккаунта? <a href="/register">Регистрация</a>
		</p>
	</section>
</main>

<style>
	main {
		max-width: 26rem;
		margin: 0 auto;
		padding: var(--space-8) var(--space-4);
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		padding: var(--space-6);
		border-radius: var(--radius-card);
		background: var(--color-bg-surface);
		box-shadow: var(--shadow-card);
	}

	h1 {
		font-size: var(--font-size-xl);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text-primary);
	}

	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.field {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.field span {
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
	}

	input {
		padding: var(--space-3);
		border: 1px solid var(--color-border-subtle);
		border-radius: var(--radius-control);
		background: var(--color-bg-primary);
		color: var(--color-text-primary);
		font-size: var(--font-size-md);
	}

	input:focus {
		outline: none;
		border-color: var(--color-accent);
	}

	.error {
		font-size: var(--font-size-sm);
		color: var(--color-error);
	}

	.submit {
		align-self: flex-start;
		padding: var(--space-3) var(--space-6);
		border: none;
		border-radius: var(--radius-control);
		background: var(--color-accent);
		color: var(--color-text-on-accent);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-medium);
		cursor: pointer;
		transition: background var(--duration-base) var(--easing-standard);
	}

	.submit:hover {
		background: var(--color-accent-strong);
	}

	.submit:disabled {
		opacity: 0.6;
		cursor: default;
	}

	.alt {
		font-size: var(--font-size-sm);
		color: var(--color-text-secondary);
	}

	.alt a {
		color: var(--color-accent);
		font-weight: var(--font-weight-medium);
	}
</style>
