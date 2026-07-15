import { type APIRequestContext, expect } from '@playwright/test'
import { API_BASE } from './api'

export const TEST_PASSWORD = 'TestPass123!'

export function uniqueEmail(): string {
  return `test-${Date.now()}-${Math.random().toString(36).slice(2)}@example.com`
}

export interface RegisterOptions {
  email?: string
  password?: string
  displayName?: string
}

export interface RegisteredUser {
  email: string
  password: string
  accessToken: string
  refreshToken: string
}

// registerViaApi POSTs /api/auth/register through Playwright's `request`
// fixture (APIRequestContext) — no page.goto, no localStorage. Asserts 201 and
// returns the created user's credentials plus the issued token pair.
export async function registerViaApi(
  request: APIRequestContext,
  opts: RegisterOptions = {},
): Promise<RegisteredUser> {
  const email = opts.email ?? uniqueEmail()
  const password = opts.password ?? TEST_PASSWORD

  const res = await request.post(`${API_BASE}/api/auth/register`, {
    data: { email, password, display_name: opts.displayName },
  })
  expect(res.status(), await res.text()).toBe(201)

  const body = await res.json()
  return {
    email,
    password,
    accessToken: body.access_token,
    refreshToken: body.refresh_token,
  }
}
