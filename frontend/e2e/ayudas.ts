// Ayudas de Playwright (make test-e2e). El backend lo levanta el webServer de
// playwright.config.ts con e2e/servidor.sh: binario con -tags e2e, datos en
// una carpeta temporal, 127.0.0.1:7171 y `pos-server e2e-semilla` con
// POS_E2E_PIN = PIN_E2E. Las specs comparten ese backend: reemparejar
// invalida la cookie de los otros contextos, por eso el config tiene que
// correr con workers: 1 (sin fullyParallel). T-PC1-08 (a).
//
// Desde T-PC1-09 (decisión 11): el inicio es la vista de caja
// (views/CajaPC.svelte, git mv de Inicio.svelte) con el título «Caja», con o
// sin turno abierto. Solo caja-apertura.spec.ts abre turno (corre primero por
// orden alfabético y en modo serial); las demás specs ven la caja con o sin
// turno según el orden, por eso esperan el título y no un texto de estado.
//
// Textos y roles que asumen las specs (plan T-PC1-08 a, "Frontend"):
//   Emparejar.svelte: campo con etiqueta "PIN" (type=password, inputmode=numeric)
//                     y botón "Emparejar"; el error muestra el mensaje del backend.
//   CajaPC.svelte:    título (heading) "Caja" (T-PC1-09).
//   IndicadorConexion: "Conectado" / "Sin conexión con el sistema. Reintentando…".
import { expect, type Locator, type Page } from '@playwright/test'

export const PIN_E2E = process.env.POS_E2E_PIN ?? '7391'
export const ORIGEN = 'http://127.0.0.1:7171'

export const TXT_CONECTADO = 'Conectado'
export const TXT_SIN_CONEXION = 'Sin conexión con el sistema. Reintentando…'

/** Título de la vista de caja (con o sin turno abierto). T-PC1-09. */
export function tituloCaja(page: Page): Locator {
  return page.getByRole('heading', { name: 'Caja', exact: true })
}

export async function emparejar(page: Page, pin = PIN_E2E): Promise<void> {
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Emparejar' }).click()
}

/** Abre la interfaz sin sesión, empareja y espera la caja conectada. */
export async function abrirEmparejada(page: Page): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
}
