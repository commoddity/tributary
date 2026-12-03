import { defineConfig, devices } from '@playwright/test'

const origin = 'http://127.0.0.1:4173'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: process.env.CI ? 1 : undefined,
  globalTimeout: 3 * 60 * 1000,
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
