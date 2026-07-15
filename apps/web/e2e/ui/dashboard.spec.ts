import { test, expect } from '@playwright/test'
import { registerViaApi, TEST_PASSWORD } from '../helpers/auth'

// UI-level spec: it drives a real browser page, so it needs E2E_FRONTEND_URL set
// (used as playwright.config.ts's baseURL). Creds are minted via the API helper —
// only the login → dashboard hop is exercised through the browser (a real mic
// can't be driven in E2E; see docs/edge-cases.md). Skips cleanly when no frontend
// URL is configured so the API-only suite still runs.
test.describe('dashboard (UI)', () => {
  test.skip(
    !process.env.E2E_FRONTEND_URL,
    'E2E_FRONTEND_URL not set — UI specs need the SvelteKit frontend running',
  )

  test('login lands on the dashboard with the display name', async ({
    request,
    page,
  }) => {
    const displayName = `E2E User ${Date.now()}`
    const user = await registerViaApi(request, { displayName })

    await page.goto('/login')
    // Wait for SvelteKit to finish hydrating before submitting: a click that
    // lands pre-hydration triggers a NATIVE form GET (→ /login?) instead of the
    // JS handler, so guard against that race.
    await page.waitForLoadState('networkidle')
    await page.getByLabel('Email').fill(user.email)
    await page.getByLabel('Пароль').fill(TEST_PASSWORD)
    await page.getByRole('button', { name: 'Войти' }).click()

    await expect(page).toHaveURL(/\/dashboard/, { timeout: 15_000 })
    // The name renders in both the nav and the dashboard greeting; assert the
    // greeting heading specifically to avoid a strict-mode multi-match.
    await expect(
      page.getByRole('heading', { name: new RegExp(displayName) }),
    ).toBeVisible()
  })
})
