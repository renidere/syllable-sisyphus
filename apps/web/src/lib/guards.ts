// Route guard helpers. ensureAuthed() drives the idempotent initAuth() and
// reports whether a hydrated user is present, so a page's onMount can redirect
// to /login on false.
import { authState, initAuth } from './stores/auth.svelte';

export async function ensureAuthed(): Promise<boolean> {
	await initAuth();
	return authState.user !== null;
}
