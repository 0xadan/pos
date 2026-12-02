// Playwright (make test-e2e): backend real con -tags e2e en 127.0.0.1:7171,
// datos temporales y adaptadores falsos (e2e/servidor.sh). Las specs
// comparten el backend y reemparejar invalida las otras cookies: un solo
// worker, sin paralelismo. T-PC1-08 (a).
import { defineConfig, devices } from '@playwright/test'

const ORIGEN = 'http://127.0.0.1:7171'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: ORIGEN,
    trace: 'retain-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: 'bash e2e/servidor.sh',
    url: `${ORIGEN}/salud`,
    reuseExistingServer: false,
    timeout: 180_000,
    stdout: 'pipe',
    stderr: 'pipe',
    gracefulShutdown: { signal: 'SIGTERM', timeout: 10_000 },
  },
})
