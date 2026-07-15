// Auth store (Svelte 5 runes). Holds the current user + token pair, persists
// tokens in localStorage, and injects its token accessor + refresh callback into
// the pure api.ts client (configureAuth) so api.ts never imports this module.
import { browser } from '$app/environment';
import {
	configureAuth,
	getMe,
	login as apiLogin,
	logout as apiLogout,
	refresh as apiRefresh,
	registerUser as apiRegister
} from '../api';
import type { UserResponse } from '../types';

const ACCESS_KEY = 'auth.accessToken';
const REFRESH_KEY = 'auth.refreshToken';

interface AuthState {
	user: UserResponse | null;
	accessToken: string | null;
	refreshToken: string | null;
	initialized: boolean;
}

export const authState = $state<AuthState>({
	user: null,
	accessToken: browser ? localStorage.getItem(ACCESS_KEY) : null,
	refreshToken: browser ? localStorage.getItem(REFRESH_KEY) : null,
	initialized: false
});

function persistTokens(access: string | null, refresh: string | null): void {
	authState.accessToken = access;
	authState.refreshToken = refresh;
	if (!browser) return;
	if (access) localStorage.setItem(ACCESS_KEY, access);
	else localStorage.removeItem(ACCESS_KEY);
	if (refresh) localStorage.setItem(REFRESH_KEY, refresh);
	else localStorage.removeItem(REFRESH_KEY);
}

function clearAuth(): void {
	authState.user = null;
	persistTokens(null, null);
}

/** doRefresh rotates the token pair using the stored refresh token. Returns
 *  false (and clears auth) when there is nothing to refresh or it fails. */
async function doRefresh(): Promise<boolean> {
	const access = authState.accessToken;
	const refreshTok = authState.refreshToken;
	if (!access || !refreshTok) {
		clearAuth();
		return false;
	}
	try {
		const res = await apiRefresh(access, refreshTok);
		authState.user = res.user;
		persistTokens(res.accessToken, res.refreshToken);
		return true;
	} catch {
		clearAuth();
		return false;
	}
}

// Wire the pure api client to this store's token accessor + callbacks.
configureAuth({
	getAccessToken: () => authState.accessToken,
	refresh: doRefresh,
	onCleared: clearAuth
});

let initInFlight: Promise<void> | null = null;

/** initAuth is idempotent (in-flight guarded) so a layout + route guards can
 *  both call it without a double getMe. Hydrates `user` from the stored token,
 *  transparently refreshing an expired access token via api.ts. */
export function initAuth(): Promise<void> {
	if (authState.initialized) return Promise.resolve();
	if (initInFlight) return initInFlight;

	initInFlight = (async () => {
		if (authState.accessToken) {
			try {
				authState.user = await getMe();
			} catch {
				clearAuth();
			}
		}
		authState.initialized = true;
	})().finally(() => {
		initInFlight = null;
	});

	return initInFlight;
}

export async function login(email: string, password: string): Promise<void> {
	const res = await apiLogin(email, password);
	authState.user = res.user;
	persistTokens(res.accessToken, res.refreshToken);
	authState.initialized = true;
}

export async function register(
	email: string,
	password: string,
	displayName?: string
): Promise<void> {
	const res = await apiRegister(email, password, displayName);
	authState.user = res.user;
	persistTokens(res.accessToken, res.refreshToken);
	authState.initialized = true;
}

export async function logout(): Promise<void> {
	const access = authState.accessToken;
	try {
		if (access) await apiLogout(access);
	} catch {
		// Best-effort server-side revoke; always clear locally.
	}
	clearAuth();
}
