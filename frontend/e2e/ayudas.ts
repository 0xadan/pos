// Ayudas de Playwright (make test-e2e). El backend lo levanta el webServer de
// playwright.config.ts con e2e/servidor.sh: binario con -tags e2e, datos en
// una carpeta temporal, 127.0.0.1:7171 y `pos-server e2e-semilla` con
// POS_E2E_PIN = PIN_E2E. Las specs comparten ese backend: reemparejar
// invalida la cookie de los otros contextos, por eso el config tiene que
// correr con workers: 1 (sin fullyParallel). T-PC1-08 (a).
//
// Textos y roles que asumen las specs (plan T-PC1-08 a, "Frontend"):
//   Emparejar.svelte: campo con etiqueta "PIN" (type=password, inputmode=numeric)
//                     y botón "Emparejar"; el error muestra el mensaje del backend.
//   Inicio.svelte:    "La caja llega en la próxima versión".
//   IndicadorConexion: "Conectado" / "Sin conexión con el sistema. Reintentando…".
import { expect, type Page } from '@playwright/test'

export const PIN_E2E = process.env.POS_E2E_PIN ?? '7391'
export const ORIGEN = 'http://127.0.0.1:7171'

export const TXT_CONECTADO = 'Conectado'
export const TXT_SIN_CONEXION = 'Sin conexión con el sistema. Reintentando…'
export const TXT_INICIO = 'La caja llega en la próxima versión'

export async function emparejar(page: Page, pin = PIN_E2E): Promise<void> {
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Emparejar' }).click()
}

/** Abre la interfaz sin sesión, empareja y espera el Inicio conectado. */
export async function abrirEmparejada(page: Page): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page)
  await expect(page.getByText(TXT_INICIO)).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
}
