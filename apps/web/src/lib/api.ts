// Pure HTTP API client. In dev the base is empty and Vite proxies /api to the Go
// server (see vite.config.ts); in other environments set VITE_API_URL.
//
// This module MUST NOT import the auth store — that would create a cycle
// (store -> api -> store). Instead the store injects its token accessor and a
// refresh callback via configureAuth(); authorizedFetch() transparently
// refreshes an expired access token and retries once.
import type {
	AttemptRating,
	AttemptResponse,
	Exercise,
	ProgressCounts,
	UserResponse
} from './types';

const BASE = import.meta.env.VITE_API_URL ?? '';

export interface Health {
	status: string;
	error?: string;
}

export async function getHealth(): Promise<Health> {
	// 503 (degraded) still carries a JSON body — surface it rather than throwing.
	const res = await fetch(`${BASE}/api/health`);
	if (!res.ok && res.status !== 503) {
		throw new Error(`health request failed: ${res.status}`);
	}
	return res.json();
}

// --- injectable auth provider (set by the auth store, avoids a cycle) --------

interface AuthProvider {
	getAccessToken(): string | null;
	refresh(): Promise<boolean>;
	onCleared(): void;
}

let authProvider: AuthProvider | null = null;

export function configureAuth(p: AuthProvider): void {
	authProvider = p;
}

// A single shared in-flight refresh so concurrent 401s trigger only one refresh.
let refreshInFlight: Promise<boolean> | null = null;

// Endpoints that must never trigger a transparent refresh. Note: /api/auth/me
// is deliberately NOT here — it DOES refresh an expired token.
const NO_REFRESH = ['/api/auth/login', '/api/auth/register', '/api/auth/refresh', '/api/auth/logout'];

function skipRefresh(path: string): boolean {
	return NO_REFRESH.some((p) => path === p || path.startsWith(p + '?'));
}

/** authorizedFetch attaches the bearer token and, on a 401 for a
 *  refresh-eligible path, awaits a single shared refresh() and retries once. */
async function authorizedFetch(path: string, init: RequestInit = {}): Promise<Response> {
	const doFetch = (): Promise<Response> => {
		const token = authProvider?.getAccessToken() ?? null;
		const headers = new Headers(init.headers);
		if (token) headers.set('Authorization', `Bearer ${token}`);
		return fetch(`${BASE}${path}`, { ...init, headers });
	};

	let res = await doFetch();
	if (res.status !== 401 || skipRefresh(path) || !authProvider) {
		return res;
	}

	if (!refreshInFlight) {
		refreshInFlight = authProvider.refresh().finally(() => {
			refreshInFlight = null;
		});
	}
	const refreshed = await refreshInFlight;
	if (!refreshed) {
		authProvider.onCleared();
		return res; // let the original 401 propagate
	}
	res = await doFetch();
	return res;
}

// --- error helpers -----------------------------------------------------------

export interface ApiError extends Error {
	status: number;
	body?: unknown;
}

async function fail(res: Response): Promise<never> {
	let body: unknown;
	try {
		body = await res.json();
	} catch {
		body = undefined;
	}
	const msg =
		body && typeof body === 'object' && 'error' in body
			? String((body as { error: unknown }).error)
			: `request failed: ${res.status}`;
	const err = new Error(msg) as ApiError;
	err.status = res.status;
	err.body = body;
	throw err;
}

// --- snake_case -> camelCase mappers -----------------------------------------

interface RawUser {
	id: string;
	email: string;
	display_name: string;
	created_at: string;
}

interface RawAuthResult {
	user: RawUser;
	access_token: string;
	refresh_token: string;
}

export interface AuthResult {
	user: UserResponse;
	accessToken: string;
	refreshToken: string;
}

function mapUser(u: RawUser): UserResponse {
	return { id: u.id, email: u.email, displayName: u.display_name, createdAt: u.created_at };
}

function mapAuthResult(r: RawAuthResult): AuthResult {
	return { user: mapUser(r.user), accessToken: r.access_token, refreshToken: r.refresh_token };
}

interface RawExercise {
	id: string;
	type: string;
	title: string;
	level: number;
	target_text: string;
	target_sounds: string[];
	targets?: Exercise['targets'];
	success_criteria?: { min_clear: number; total: number };
}

function mapExercise(e: RawExercise): Exercise {
	return {
		id: e.id,
		type: e.type,
		title: e.title,
		level: e.level,
		targetText: e.target_text,
		targetSounds: e.target_sounds ?? [],
		targets: e.targets,
		successCriteria: e.success_criteria
			? { minClear: e.success_criteria.min_clear, total: e.success_criteria.total }
			: undefined
	};
}

interface RawAttempt {
	id: string;
	exercise_id: string;
	rating: AttemptRating | '';
	created_at: string;
}

function mapAttempt(a: RawAttempt): AttemptResponse {
	return { id: a.id, exerciseId: a.exercise_id, rating: a.rating, createdAt: a.created_at };
}

// --- auth --------------------------------------------------------------------

export async function registerUser(
	email: string,
	password: string,
	displayName?: string
): Promise<AuthResult> {
	const res = await authorizedFetch('/api/auth/register', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ email, password, display_name: displayName ?? '' })
	});
	if (!res.ok) return fail(res);
	return mapAuthResult(await res.json());
}

export async function login(email: string, password: string): Promise<AuthResult> {
	const res = await authorizedFetch('/api/auth/login', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ email, password })
	});
	if (!res.ok) return fail(res);
	return mapAuthResult(await res.json());
}

export async function refresh(accessToken: string, refreshToken: string): Promise<AuthResult> {
	const res = await authorizedFetch('/api/auth/refresh', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ access_token: accessToken, refresh_token: refreshToken })
	});
	if (!res.ok) return fail(res);
	return mapAuthResult(await res.json());
}

export async function logout(accessToken: string): Promise<void> {
	const res = await authorizedFetch('/api/auth/logout', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ access_token: accessToken })
	});
	if (!res.ok) return fail(res);
}

export async function getMe(): Promise<UserResponse> {
	const res = await authorizedFetch('/api/auth/me');
	if (!res.ok) return fail(res);
	return mapUser(await res.json());
}

// --- exercises (public) ------------------------------------------------------

export async function listExercises(): Promise<Exercise[]> {
	const res = await fetch(`${BASE}/api/exercises`);
	if (!res.ok) return fail(res);
	const raw = (await res.json()) as RawExercise[] | null;
	return (raw ?? []).map(mapExercise);
}

export async function getExercise(id: string): Promise<Exercise> {
	const res = await fetch(`${BASE}/api/exercises/${encodeURIComponent(id)}`);
	if (!res.ok) return fail(res);
	return mapExercise(await res.json());
}

// --- attempts + progress (protected) -----------------------------------------

export async function createAttempt(params: {
	exerciseId: string;
	blob: Blob;
	filename: string;
}): Promise<AttemptResponse> {
	const form = new FormData();
	form.append('exercise_id', params.exerciseId);
	form.append('audio', params.blob, params.filename);
	// NO manual Content-Type — the browser sets the multipart boundary.
	const res = await authorizedFetch('/api/attempts', { method: 'POST', body: form });
	if (!res.ok) return fail(res);
	return mapAttempt(await res.json());
}

export async function setAttemptRating(
	id: string,
	rating: AttemptRating
): Promise<AttemptResponse> {
	const res = await authorizedFetch(`/api/attempts/${encodeURIComponent(id)}/rating`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ rating })
	});
	if (!res.ok) return fail(res);
	return mapAttempt(await res.json());
}

export async function getProgress(day: string): Promise<ProgressCounts> {
	const res = await authorizedFetch(`/api/progress?day=${encodeURIComponent(day)}`);
	if (!res.ok) return fail(res);
	return res.json();
}
