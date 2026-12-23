// Playwright (make test-e2e): backend real con -tags e2e en 127.0.0.1:7171
// (o POS_E2E_PUERTO cuando e2e/paralelo.sh reparte las specs en partes),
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

// POS_E2E_PUERTO: lo fija e2e/paralelo.sh, un puerto por parte (por defecto 7171).
const ORIGEN = `http://127.0.0.1:${process.env.POS_E2E_PUERTO ?? 7171}`

// Tope de cada corrida (cada parte de e2e/paralelo.sh es una corrida aparte): si una
// prueba se cuelga, Playwright corta todo y la corrida falla en vez de tener tomado
// el candado e2e de todos los carriles (el 2026-12-17 una parte quedó 8 h colgada).
// POS_E2E_TOPE_MIN lo cambia; 0 = sin tope.
const TOPE_MIN = Number(process.env.POS_E2E_TOPE_MIN ?? 30)

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  globalTimeout: TOPE_MIN * 60_000,
  reporter: [['list']],
  use: {
    baseURL: ORIGEN,
    trace: 'retain-on-failure',
    // Tamaño «Normal» (lib/densidad.ts): son las medidas del lienzo, las que comparan las specs de diseño. El
    // «Compacto» que viene por defecto en un equipo nuevo lo prueba e2e/densidad.spec.ts.
    storageState: { cookies: [], origins: [{ origin: ORIGEN, localStorage: [{ name: 'pos.densidad', value: 'normal' }] }] },
  },
  // 1366 × 768: la pantalla del dibujo, donde la letra base es 16 px (app.css). En 1280 × 720 baja a 15.
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1366, height: 768 } } }],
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
