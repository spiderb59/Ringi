import { defineConfig, devices } from '@playwright/test'

const qaBaseURL = process.env.QA_BASE_URL || 'http://localhost:8090'
if (qaBaseURL.includes(':8080')) {
  throw new Error(
    `Playwright E2E must target the isolated QA stack (:8090), never Dev (:8080). Got QA_BASE_URL=${qaBaseURL}`,
  )
}

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  // Retries are a safety net, not a hiding place: 2 in CI, 0 locally (reported by flaky-quarantine-reporter).
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 2 : undefined,
  reporter: [['list'], ['./e2e/reporters/flaky-quarantine-reporter.ts']],
  use: {
    baseURL: qaBaseURL,
    trace: 'retain-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
})
