// T-DIS-07 tanda 2 (estilo Almacén): ticket con − cantidad +, último ítem más grande y en negrita sin color de
// fondo, tarjeta de Total, acciones y Cobrar como botón propio. Decisiones D5, D6, D7 del plan.
// RF-06, RF-27, RF-35, RF-60, RF-63, RN-08, RN-15, RN-22, ADR 0028, ADR 0076. Pruebas escritas antes del código.
//
// Contrato (CajaTicket.svelte, CajaCobrar.svelte, CajaAccionesTicket.svelte):
//   - Fila elegida de un común o pack: data-testid="item-restar" (−) y "item-sumar" (+), 48 px, y el mismo tacho
//     "quitar-item" que el resto (consistencia de la caja, 2026-12-20). El renglón elegido no cambia de alto.
//     − usa POST /api/caja/ticket/items/{id}/supr con 1 unidad (como Supr) o la resta; + usa .../sumar.
//   - Pesable, ajuste, seña y envase elegidos: data-testid="quitar-item" (tacho solo, nombre accesible «Quitar <nombre>»), sin − ni +.
//   - Total: data-testid="ticket-total" fuera del botón; «Falta cobrar» con data-testid="ticket-restante" solo con pago parcial.
//   - Cobrar: data-testid="boton-cobrar", botón propio ≥ 72 px, debajo de la barra de acciones; deshabilitado con ticket vacío.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
} from './ayudas'

const codigo = (page: Page) => page.locator('#campo-codigo')
const enCodigo = (page: Page) => page.evaluate(() => document.activeElement?.id ?? '')
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const QUESO = { nombre: 'Queso cremoso e2e', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 392, precioKgCentavos: 1_000_000 } as const

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(codigo(page)).toBeVisible()
  await codigo(page).focus()
}

async function post(page: Page, ruta: string, cuerpo: object): Promise<void> {
  const r = await page.request.post(ruta, con(cuerpo))
  expect(r.status(), await r.text()).toBeLessThan(300)
}

// D5: el último renglón queda marcado.
test('ticket: el último renglón queda marcado como último', async ({ page }) => {
  await prepararCaja(page)
  const queso = await asegurarProducto(page, QUESO)
  await escanearConLector(page, EAN_COCA)
  await post(page, '/api/caja/ticket/pesables', { producto_id: queso, gramos_milesimas: 250 })
  await page.reload()
  await codigo(page).focus()
  const filas = page.getByTestId('ticket-item')
  await expect(filas).toHaveCount(2)
  const ultima = page.locator('[data-testid="ticket-item"][data-ultimo="true"]')
  await expect(ultima).toHaveCount(1)
  await expect(ultima).toContainText('0,250 kg')
  await expect(page.getByTestId('item-destacado')).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// D5, D6: en el común elegido, «−» resta uno y, con 1, quita la fila sin confirmar (igual que Supr); «+» suma. Usan /sumar y /supr.
test('ticket Almacén: − y + del común usan /sumar y /supr; − con 1 quita la fila', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await page.reload()
  await codigo(page).focus()
  const filas = page.getByTestId('ticket-item')
  const coca = filas.first()
  await expect(coca.getByTestId('item-cantidad')).toHaveText('2')
  // C-Venta: sin elegir nada, los controles van en el último agregado.
  await expect(coca.getByTestId('item-restar')).toHaveCount(1)
  const altoAntes = (await coca.boundingBox())!.height
  await coca.click()
  await expect(coca.getByTestId('item-restar')).toBeVisible()
  await expect(coca.getByTestId('item-sumar')).toBeVisible()
  // El mismo tacho de todos los renglones, y el renglón elegido mide lo mismo que antes de elegirlo.
  await expect(coca.getByTestId('quitar-item')).toBeVisible()
  expect((await coca.boundingBox())!.height).toBe(altoAntes)
  expect(await coca.getByText('✕').count()).toBe(0)

  const sumar = page.waitForRequest((r) => r.method() === 'POST' && /\/api\/caja\/ticket\/items\/\d+\/sumar$/.test(r.url()))
  await coca.getByTestId('item-sumar').click()
  await sumar
  // En el renglón elegido la cantidad va entre − y + (lienzo Main), sin «×».
  await expect(coca.getByTestId('item-cantidad')).toHaveText('3')
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')

  await coca.getByTestId('item-restar').click()
  await coca.getByTestId('item-restar').click()
  await expect(coca.getByTestId('item-cantidad')).toHaveText('1')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(await enCodigo(page)).toBe('campo-codigo')

  const supr = page.waitForRequest((r) => r.method() === 'POST' && /\/api\/caja\/ticket\/items\/\d+\/supr$/.test(r.url()))
  await coca.getByTestId('item-restar').click()
  await supr
  await expect(filas).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
  await expect(page.getByTestId('boton-cobrar')).toBeDisabled()
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// D5: pesable, ajuste, seña y envase se quitan con «Quitar» (sin − ni +), y el foco queda en Código.
test('ticket Almacén: «Quitar» en pesable, ajuste, seña y envase', async ({ page }) => {
  await prepararCaja(page)
  const queso = await asegurarProducto(page, QUESO)
  await escanearConLector(page, EAN_COCA)
  await post(page, '/api/caja/ticket/pesables', { producto_id: queso, gramos_milesimas: 250 })
  await post(page, '/api/caja/ticket/ajustes', { tipo: 'RECARGO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 1000 })
  await post(page, '/api/caja/ticket/senas-envases', { tipo: 'SENA', monto_centavos: 150_000, cantidad: 1 })
  await post(page, '/api/caja/ticket/senas-envases', { tipo: 'ENVASE', monto_centavos: 50_000, cantidad: 1 })
  await page.reload()
  await codigo(page).focus()
  const filas = page.getByTestId('ticket-item')
  await expect(filas).toHaveCount(5)
  for (const tipo of ['ENVASE', 'SENA', 'AJUSTE', 'PESABLE']) {
    const fila = page.locator(`[data-testid="ticket-item"][data-tipo="${tipo}"]`)
    await fila.first().click()
    const quitar = fila.first().getByTestId('quitar-item')
    await expect(quitar, tipo).toBeVisible()
    await expect(quitar).toHaveAccessibleName(/^Quitar /)
    await expect(quitar).toHaveText(/^\s*\S{0,6}\s*$/) // sin la palabra «Quitar»: solo el tacho (y la tecla)
    await expect(fila.first().getByTestId('item-restar')).toHaveCount(0)
    await expect(fila.first().getByTestId('item-sumar')).toHaveCount(0)
    await quitar.click()
    await expect(fila, tipo).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')
  }
  await expect(filas).toHaveCount(1)
  await limpiarTicketSiExiste(page)
})

// ADR 0028: las acciones arriba y, debajo, el Total con Cobrar como botón propio.
test('ticket Almacén: tarjeta Total, acciones y Cobrar propio; Cobrar deshabilitado con el ticket vacío', async ({ page }) => {
  await prepararCaja(page)
  const cobrar = page.getByTestId('boton-cobrar')
  await expect(cobrar).toBeVisible()
  await expect(cobrar).toBeDisabled()
  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
  await expect(page.getByTestId('ticket-restante')).toHaveCount(0)

  await escanearConLector(page, EAN_COCA)
  await expect(cobrar).toBeEnabled()
  await expect(cobrar).toHaveAttribute('aria-label', 'Cobrar $1.500')
  await expect(cobrar.getByTestId('ticket-total')).toHaveCount(0)
  const [total, barra, caja] = await Promise.all([
    page.getByTestId('ticket-total').boundingBox(),
    page.getByTestId('barra-acciones').boundingBox(),
    cobrar.boundingBox(),
  ])
  // C-Venta: las acciones arriba y, debajo, el pie amarillo con el Total y Cobrar.
  expect(barra!.y + barra!.height).toBeLessThanOrEqual(total!.y + 1)
  expect(barra!.y + barra!.height).toBeLessThanOrEqual(caja!.y + 1)
  // RN-15: no roba el foco.
  await cobrar.click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

// D7: «Falta cobrar» chico dentro de la tarjeta del Total, no en el botón.
test('ticket Almacén: «Falta cobrar» dentro de la tarjeta del Total con pago parcial', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await page.route('**/api/caja/ticket', async (ruta) => {
    if (ruta.request().method() !== 'GET') return ruta.fallback()
    const resp = await ruta.fetch()
    const cuerpo = (await resp.json()) as Record<string, unknown>
    await ruta.fulfill({
      response: resp,
      json: { ...cuerpo, pagos_parciales: [{ medio: 'QR', cuenta_cobro_id: 1, monto_centavos: 50_000 }], restante_centavos: 100_000, cobro_abierto: false },
    })
  })
  await page.reload()
  const restante = page.getByTestId('ticket-restante')
  await expect(restante).toHaveText('$1.000')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByText('Falta cobrar')).toBeVisible()
  await expect(page.getByTestId('boton-cobrar')).toBeEnabled()
  await expect(page.getByTestId('boton-cobrar')).not.toContainText('Falta cobrar')
  await page.unroute('**/api/caja/ticket')
  await limpiarTicketSiExiste(page)
})
