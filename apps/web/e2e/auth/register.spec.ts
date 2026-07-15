import { test, expect } from '@playwright/test'
import { API_BASE } from '../helpers/api'
import { TEST_PASSWORD, uniqueEmail, registerViaApi } from '../helpers/auth'

// API-level auth flow: register → duplicate → login → me. Uses Playwright's
// `request` fixture against /api/auth/* (no browser page needed). Each run uses
// a fresh uniqueEmail() so tests are isolated without shared cleanup.
test.describe('auth register flow (API-level)', () => {
  test('register → duplicate → login → me', async ({ request }) => {
    const email = uniqueEmail()

    // Fresh registration → 201 with user + non-empty token pair.
    const registerRes = await request.post(`${API_BASE}/api/auth/register`, {
      data: { email, password: TEST_PASSWORD },
    })
    expect(registerRes.status(), await registerRes.text()).toBe(201)
    const registerBody = await registerRes.json()
    expect(registerBody.user.email).toBe(email)
    expect(registerBody.access_token).toBeTruthy()
    expect(registerBody.refresh_token).toBeTruthy()

    // Same email again → 409 conflict.
    const dupRes = await request.post(`${API_BASE}/api/auth/register`, {
      data: { email, password: TEST_PASSWORD },
    })
    expect(dupRes.status(), await dupRes.text()).toBe(409)

    // Login with the same credentials → 200 with a fresh token pair.
    const loginRes = await request.post(`${API_BASE}/api/auth/login`, {
      data: { email, password: TEST_PASSWORD },
    })
    expect(loginRes.status(), await loginRes.text()).toBe(200)
    const loginBody = await loginRes.json()
    expect(loginBody.user.email).toBe(email)
    expect(loginBody.access_token).toBeTruthy()
    expect(loginBody.refresh_token).toBeTruthy()

    // GET /me with Authorization: Bearer <access_token> → 200 matching email.
    const meRes = await request.get(`${API_BASE}/api/auth/me`, {
      headers: { Authorization: `Bearer ${loginBody.access_token}` },
    })
    expect(meRes.status(), await meRes.text()).toBe(200)
    const meBody = await meRes.json()
    expect(meBody.email).toBe(email)
  })

  test('registerViaApi helper yields a usable access token', async ({ request }) => {
    const user = await registerViaApi(request)
    const meRes = await request.get(`${API_BASE}/api/auth/me`, {
      headers: { Authorization: `Bearer ${user.accessToken}` },
    })
    expect(meRes.status(), await meRes.text()).toBe(200)
    const meBody = await meRes.json()
    expect(meBody.email).toBe(user.email)
  })
})
