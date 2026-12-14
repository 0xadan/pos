// Ayudantes de las specs de Consultar ventas y Devolución como el lienzo (T-DIS-04 carril D). Archivo del carril:
// al integrar, se pueden mudar a e2e/ayudas.ts (que los carriles solo leen).
import { expect, type Locator, type Page } from '@playwright/test'
import { BOTON_DEVOLVER_PRODUCTOS, PIN_E2E, TITULO_VENTAS, ingresarPin } from './ayudas'

/** El modal Consultar ventas. */
export function modalVentas(page: Page): Locator {
  return page.getByRole('dialog', { name: TITULO_VENTAS })
}

/** La ventana de devolución («Devolver de la venta 0086»). */
export function ventanaDevolucion(page: Page): Locator {
  return page.getByRole('dialog', { name: /^Devolver de la venta \d+/ })
}

/** Escribe en «Número o importe» y busca con Enter (por número Y por importe si es un entero). */
export async function buscarVenta(page: Page, texto: string): Promise<void> {
  const campo = modalVentas(page).getByLabel('Buscar venta')
  await campo.fill(texto)
  await campo.focus()
  await page.waitForTimeout(120)
  await page.keyboard.press('Enter')
}

/** Lista el período (campo vacío + Enter). */
export async function listarPeriodo(page: Page): Promise<void> {
  await buscarVenta(page, '')
}

/** Abre la ventana de devolución desde el panel de la venta elegida («Devolver productos» o «Anular venta»). */
export async function abrirDevolucion(page: Page, boton: 'devolver' | 'anular' = 'devolver'): Promise<Locator> {
  const m = modalVentas(page)
  if (boton === 'devolver') await m.getByRole('button', { name: BOTON_DEVOLVER_PRODUCTOS, exact: true }).click()
  else await m.getByTestId('btn-anular-venta').click()
  const d = ventanaDevolucion(page)
  await expect(d).toBeVisible()
  return d
}

/** + en la línea del producto, `veces` veces. */
export async function sumarDevolucion(dev: Locator, nombre: string, veces = 1): Promise<void> {
  const fila = dev.getByTestId('devolucion-item').filter({ hasText: nombre })
  for (let i = 0; i < veces; i++) await fila.getByRole('button', { name: 'Más', exact: true }).click()
}

/** Elige un motivo («Otro» escribe `texto`). */
export async function elegirMotivo(dev: Locator, motivo: 'Vencido o en mal estado' | 'Se equivocó' | 'Otro' = 'Se equivocó', texto = ''): Promise<void> {
  await dev.getByRole('radio', { name: motivo, exact: true }).click()
  if (motivo === 'Otro') await dev.getByLabel('Otro motivo').fill(texto)
}

/** «Devolver $X · PIN» y el PIN en la ventanita. Con el PIN correcto vuelve a Consultar ventas. */
export async function confirmarDevolucion(page: Page, dev: Locator, pin = PIN_E2E): Promise<void> {
  await dev.getByTestId('btn-confirmar-devolucion').click()
  await ingresarPin(page, pin)
}
