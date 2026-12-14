import { defineConfig, devices } from '@playwright/test'

const origin = 'http://127.0.0.1:4173'

export default defineConfig({
  testDir: './e2e',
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
  // The stubbed suite is four tests; the live one signs in, discovers threads and can
  // spend real model calls, so it needs the room its own specs allow for.
  globalTimeout: (process.env.TRIBUTARY_E2E_LIVE === '1' ? 40 : 5) * 60 * 1000,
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
