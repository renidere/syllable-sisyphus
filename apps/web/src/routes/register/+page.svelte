<script lang="ts">
	// Register screen: email + password + optional display name, delegates to the
	// auth store, then routes to the dashboard. 409 → duplicate email; 400 → the
	// server-supplied validation message.
	import { goto } from '$app/navigation';
	import { register } from '$lib/stores/auth.svelte';
	import type { ApiError } from '$lib/api';

	let email = $state('');
	let password = $state('');
	let displayName = $state('');
	let error = $state('');
	let submitting = $state(false);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) return;
		error = '';
		submitting = true;
		try {
			await register(email, password, displayName || undefined);
			await goto('/dashboard');
		} catch (err) {
			const apiErr = err as ApiError;
			if (apiErr.status === 409) {
				error = 'Такой email уже зарегистрирован.';
			} else if (apiErr.status === 400) {
				error = apiErr.message || 'Проверь введённые данные.';
			} else {
				error = 'Не удалось зарегистрироваться. Попробуй ещё раз.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<main>
	<section class="card">
		<h1>Регистрация</h1>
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
					autocomplete="new-password"
					required
				/>
			</label>
			<label class="field">
				<span>Имя <em>(необязательно)</em></span>
				<input type="text" bind:value={displayName} autocomplete="name" />
			</label>

			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}

			<button class="submit" type="submit" disabled={submitting}>Зарегистрироваться</button>
		</form>

		<p class="alt">
			Уже есть аккаунт? <a href="/login">Войти</a>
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

	.field em {
		font-style: normal;
		color: var(--color-text-muted);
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
