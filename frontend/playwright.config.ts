// Playwright (make test-e2e): backend real con -tags e2e en 127.0.0.1:7171,
// datos temporales y adaptadores falsos (e2e/servidor.sh). Las specs
// comparten el backend y reemparejar invalida las otras cookies: un solo
// worker, sin paralelismo. T-PC1-08 (a).
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { defineConfig, devices } from '@playwright/test'

// Carpeta temporal del backend e2e (T-PC1-17): la crea el proceso principal y
// la heredan servidor.sh y los workers, para que las specs lean
// <POS_E2E_TMP>/pos-e2e-datos/impresora-falsa.bin. servidor.sh la borra al terminar.
process.env.POS_E2E_TMP ??= mkdtempSync(join(tmpdir(), 'pos-e2e.'))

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
