// Capturas de pantalla para el rediseño en Claude Design (ADR 0028). No es una
// prueba: recorre todas las pantallas y modales con datos de ejemplo y guarda
// PNG en POS_CAPTURAS_DIR (por defecto ../pos-rediseno/capturas, fuera del
// repo). Backend e2e con adaptadores falsos (e2e/servidor.sh): nunca ARCA,
// Mercado Pago ni la impresora reales. Uso: make capturas-diseno.
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { defineConfig } from '@playwright/test'

process.env.POS_E2E_TMP ??= mkdtempSync(join(tmpdir(), 'pos-e2e.'))
process.env.POS_E2E_PUERTO ??= '7191'
const ORIGEN = `http://127.0.0.1:${process.env.POS_E2E_PUERTO}`

export default defineConfig({
  testDir: '.',
  testMatch: 'capturas.spec.ts', // comparar.test.ts es de Vitest
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 120_000,
  // Mismo tope que make test-e2e (playwright.config.ts): una captura colgada no traba el candado e2e.
  globalTimeout: Number(process.env.POS_E2E_TOPE_MIN ?? 30) * 60_000,
  reporter: [['list']],
  // Un botón que cambió de nombre falla enseguida, en vez de esperar los 2 min de la prueba.
  use: { actionTimeout: 10_000, baseURL: ORIGEN, locale: 'es-AR', timezoneId: 'America/Argentina/Buenos_Aires' },
  projects: [
    { name: '1366x768', use: { viewport: { width: 1366, height: 768 } } },
    { name: '1920x1080', use: { viewport: { width: 1920, height: 1080 } } },
  ],
  webServer: {
    command: 'bash e2e/servidor.sh',
    cwd: '..',
    url: `${ORIGEN}/salud`,
    reuseExistingServer: false,
    timeout: 180_000,
    stdout: 'pipe',
    stderr: 'pipe',
    gracefulShutdown: { signal: 'SIGTERM', timeout: 10_000 },
  },
})
