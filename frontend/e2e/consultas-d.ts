// Ayudantes de las specs de Consultar ventas y Devolución como el lienzo (T-DIS-04 carril D). Archivo del carril:
// al integrar, se pueden mudar a e2e/ayudas.ts (que los carriles solo leen).
import { expect, type Locator, type Page } from '@playwright/test'
import { PIN_E2E, TITULO_VENTAS, LABEL_PIN } from './ayudas'

/** El modal Consultar ventas. */
export function modalVentas(page: Page): Locator {
  return page.getByRole('dialog', { name: TITULO_VENTAS })
}

/** La ventana de devolución («Devolver productos de la venta 86», «¿Anular la venta 86?», «Devolver · venta 86 fiada»). */
export function ventanaDevolucion(page: Page): Locator {
  return page.getByRole('dialog', { name: /^(Devolver|¿Anular)/ })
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

/** Abre la devolución o la anulación desde «Deshacer esta venta…» de la venta elegida. */
export async function abrirDevolucion(page: Page, boton: 'devolver' | 'anular' = 'devolver'): Promise<Locator> {
  const m = modalVentas(page)
  await m.getByTestId('btn-deshacer-venta').click()
  await page.getByTestId(`deshacer-${boton}`).check()
  await page.getByTestId('btn-seguir-deshacer').click()
  const d = ventanaDevolucion(page)
  await expect(d).toBeVisible()
  return d
}

/** + en la línea del producto, `veces` veces. */
export async function sumarDevolucion(dev: Locator, nombre: string, veces = 1): Promise<void> {
  const fila = dev.getByTestId('devolucion-item').filter({ hasText: nombre })
  for (let i = 0; i < veces; i++) await fila.getByRole('button', { name: 'Más', exact: true }).click()
}

/** Elige un motivo («Otro» escribe `texto`). Al anular y al devolver un fiado el motivo es un campo para escribir. */
export async function elegirMotivo(dev: Locator, motivo: 'Vencido o en mal estado' | 'Se equivocó' | 'Otro' = 'Se equivocó', texto = ''): Promise<void> {
  if ((await dev.getByRole('radio').count()) === 0) {
    await dev.getByLabel('Motivo', { exact: true }).fill(motivo === 'Otro' ? texto : motivo)
    return
  }
  await dev.getByRole('radio', { name: motivo, exact: true }).click()
  if (motivo === 'Otro') await dev.getByLabel('Otro motivo').fill(texto)
}

/**
 * El PIN en la misma ventana y «Devolver $X» o «Anular la venta». Con el PIN correcto vuelve a Consultar ventas.
 * `pin: null` = la pantalla ya sabe que el Dueño está verificado (ADR 0133): comprueba que no lo pide y confirma.
 */
export async function confirmarDevolucion(page: Page, dev: Locator, pin: string | null = PIN_E2E): Promise<void> {
  if (pin === null) await expect(dev.getByLabel(LABEL_PIN)).toHaveCount(0)
  else await dev.getByLabel(LABEL_PIN).fill(pin)
  await dev.getByTestId('btn-confirmar-devolucion').click()
}
