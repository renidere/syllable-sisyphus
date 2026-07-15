import { defineConfig, devices } from '@playwright/test'

// Playwright never starts the backend for you. Start the API devserver before
// running `npm run test:e2e` (see README and CLAUDE.md for the dev flow) and
// point Playwright at it via env:
//   - E2E_API_URL:      where the backend listens (REQUIRED). Specs hit the
//                       backend directly via the `request` fixture.
//   - E2E_FRONTEND_URL: where the SPA is served (OPTIONAL today; becomes
//                       required once UI page specs land). When set it is used
//                       as `use.baseURL` for `page.goto`.
const apiURL = process.env.E2E_API_URL
const frontendURL = process.env.E2E_FRONTEND_URL

if (!apiURL) {
  throw new Error(
    'E2E_API_URL must be set. Start the backend devserver, then run `E2E_API_URL=http://localhost:3000 npm run test:e2e`.',
  )
}

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  timeout: process.env.CI ? 60_000 : 30_000,
  expect: { timeout: process.env.CI ? 12_000 : 5_000 },
  use: {
    // baseURL only matters for page.goto (UI specs); the API-level suite uses
    // absolute URLs via API_BASE, so it is set only when a frontend is present.
    ...(frontendURL ? { baseURL: frontendURL } : {}),
    trace: 'on-first-retry',
    locale: 'en-US',
    actionTimeout: process.env.CI ? 15_000 : 0,
    navigationTimeout: process.env.CI ? 30_000 : 0,
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
})
