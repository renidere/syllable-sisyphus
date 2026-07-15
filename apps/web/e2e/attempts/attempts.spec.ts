import { test, expect } from '@playwright/test'
import { API_BASE } from '../helpers/api'
import { registerViaApi } from '../helpers/auth'

// API-level attempts + progress flow. Mirrors auth/register.spec.ts: each test
// registers fresh users via `request` and carries the returned access_token as a
// Bearer header (no browser page, no localStorage). Covers the full training-loop
// contract — create attempt → rate → read progress — plus owner isolation.
//
// UTC date so it lines up with the server's UTC DayRange and the attempt's UTC
// created_at (see docs/edge-cases.md #timezone).
function todayUTC(): string {
  return new Date().toISOString().slice(0, 10)
}

test.describe('attempts + progress (API-level)', () => {
  test('create → rate → progress reflects the attempt', async ({ request }) => {
    const user = await registerViaApi(request)
    const auth = { Authorization: `Bearer ${user.accessToken}` }

    // POST /api/attempts multipart. The blob MUST exceed MinUploadBytes (256).
    const createRes = await request.post(`${API_BASE}/api/attempts`, {
      headers: auth,
      multipart: {
        exercise_id: 'rl_001',
        audio: {
          name: 'attempt.webm',
          mimeType: 'audio/webm',
          buffer: Buffer.alloc(512),
        },
      },
    })
    expect(createRes.status(), await createRes.text()).toBe(201)
    const attempt = await createRes.json()
    expect(attempt.id).toBeTruthy()
    expect(attempt.exercise_id).toBe('rl_001')
    // The recording path is server-only and must never be serialized.
    expect(attempt.recording_path).toBeUndefined()

    // PATCH the rating → 200 with the updated verdict.
    const rateRes = await request.patch(
      `${API_BASE}/api/attempts/${attempt.id}/rating`,
      { headers: auth, data: { rating: 'clear' } },
    )
    expect(rateRes.status(), await rateRes.text()).toBe(200)
    const rated = await rateRes.json()
    expect(rated.rating).toBe('clear')
    expect(rated.recording_path).toBeUndefined()

    // GET /api/progress?day= tallies the day's verdicts for this user.
    const progressRes = await request.get(
      `${API_BASE}/api/progress?day=${todayUTC()}`,
      { headers: auth },
    )
    expect(progressRes.status(), await progressRes.text()).toBe(200)
    const progress = await progressRes.json()
    expect(progress.clear).toBe(1)
    expect(progress.total).toBe(1)
  })

  test('attempts are owner-scoped: another user sees none and cannot rate', async ({
    request,
  }) => {
    const owner = await registerViaApi(request)
    const ownerAuth = { Authorization: `Bearer ${owner.accessToken}` }

    const createRes = await request.post(`${API_BASE}/api/attempts`, {
      headers: ownerAuth,
      multipart: {
        exercise_id: 'rl_001',
        audio: {
          name: 'attempt.webm',
          mimeType: 'audio/webm',
          buffer: Buffer.alloc(512),
        },
      },
    })
    expect(createRes.status(), await createRes.text()).toBe(201)
    const attempt = await createRes.json()

    // A second, unrelated user.
    const other = await registerViaApi(request)
    const otherAuth = { Authorization: `Bearer ${other.accessToken}` }

    // Their progress for today is empty — attempts are per-user.
    const otherProgressRes = await request.get(
      `${API_BASE}/api/progress?day=${todayUTC()}`,
      { headers: otherAuth },
    )
    expect(otherProgressRes.status(), await otherProgressRes.text()).toBe(200)
    const otherProgress = await otherProgressRes.json()
    expect(otherProgress.total).toBe(0)

    // Rating someone else's attempt is a 404, not a 403 — no existence leak.
    const crossRateRes = await request.patch(
      `${API_BASE}/api/attempts/${attempt.id}/rating`,
      { headers: otherAuth, data: { rating: 'clear' } },
    )
    expect(crossRateRes.status(), await crossRateRes.text()).toBe(404)
  })
})
