import { defineConfig, devices } from '@playwright/test'

const origin = 'http://127.0.0.1:4173'

export default defineConfig({
  testDir: './e2e',
  // These drive the real Compose stack: a real sign-in, and in one case a real
  // research job. The CI suite runs on an isolated origin with no API behind it,
  // so they only fail there, and for the wrong reason. The list is explicit rather
  // than a glob, because the isolated suite still runs playback.spec.ts.
  //
  // The exclusion is conditional because Playwright applies testIgnore to an
  // explicitly-named file too, which would make `yarn test:e2e-live` find no
  // tests. TRIBUTARY_E2E_LIVE=1 is what that script sets.
  testIgnore:
    process.env.TRIBUTARY_E2E_LIVE === '1'
      ? []
      : [
          '**/research-clarity.spec.ts',
          '**/error-toast.spec.ts',
          '**/follow-up-hint.spec.ts',
          // Costs real model calls and several minutes: a two-work research run,
          // the synthesis suite, and the plan preview, which all create real jobs.
          '**/two-sources.spec.ts',
          '**/synthesis-runs.spec.ts',
          '**/plan-preview.spec.ts',
          '**/plan-diagram.spec.ts',
          '**/report-visible.spec.ts',
          '**/plan-diagram-7.spec.ts',
          '**/panel-suggestions.spec.ts',
          '**/plan-headings.spec.ts',
        ],
  fullyParallel: false,
  workers: process.env.CI ? 1 : undefined,
  globalTimeout: 5 * 60 * 1000,
  reporter: 'line',
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  use: {
    baseURL: origin,
  },
  webServer: {
    command: 'yarn dev --host 127.0.0.1 --port 4173',
    url: origin,
    reuseExistingServer: false,
    timeout: 120000,
  },
})
