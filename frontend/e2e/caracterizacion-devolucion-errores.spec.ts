// T-DIS-01 Tanda 0 (caracterización, F5): los mensajes de error de confirmarDevolucion() en
// ModalConsultarVentas.svelte en 1c8e6bc, con la venta de 2 ítems ($4.000 y $6.000) cobrada con
// 2 transferencias de cuentas distintas del CUIT facturable (cada una con su factura). Cada caso:
// mensaje exacto, un tono de error, ningún POST a /api/ventas/<id>/devoluciones, el modal sigue
// abierto y el foco queda donde dice (Motivo y PIN lo toman; los demás dejan el del clic).
// Orden del código: cantidades > medios > motivo > PIN. El bloqueo por factura en trámite no es
// alcanzable por clic (el botón queda deshabilitado; lo cubre nota-credito.spec.ts).
// RF-38 CP-11 RN-21 F5 @PC-3 HU-17 T-DIS-01.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  esperarFacturasConCae,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
  tonosError,
} from './ayudas'
import {
  OSC_POR_SONIDO,
  bajaCuenta,
  cajaLista,
  capturarPosts,
  con,
  crearCuenta,
  pausaHumana,
  postsA,
  tecla,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const EAN_YERBA = '7798003099017'
const EAN_ACEITE = '7798003099024'
const YERBA = 'Yerba carac devolución 4000'
const ACEITE = 'Aceite carac devolución 6000'

let ventaId = 0
let facturaYerba = 0
const cuentas: number[] = []

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    await limpiarTicketSiExiste(page)
    await prepararCuitFacturable(page)
    const a = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac devolución A ${Date.now()}`, transferencia: true }, PIN_E2E)
    const b = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac devolución B ${Date.now()}`, transferencia: true }, PIN_E2E)
    cuentas.push(a, b)
    await asegurarProducto(page, { nombre: YERBA, precioCentavos: 400_000, codigos: [{ codigo: EAN_YERBA }] })
    await asegurarProducto(page, { nombre: ACEITE, precioCentavos: 600_000, codigos: [{ codigo: EAN_ACEITE }] })
    for (const ean of [EAN_YERBA, EAN_ACEITE]) {
      const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
      expect(e.status(), await e.text()).toBe(200)
    }
    const c = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({
        pagos: [
          { medio: 'TRANSFERENCIA', monto_centavos: 400_000, cuenta_cobro_id: a },
          { medio: 'TRANSFERENCIA', monto_centavos: 600_000, cuenta_cobro_id: b },
        ],
        imprimir: false,
      }),
    )
    expect(c.status(), await c.text()).toBe(200)
    ventaId = ((await c.json()) as { venta: { id: number } }).venta.id
    await esperarFacturasConCae(page, ventaId, 2)
    const r = await page.request.get(`/api/fiscal/comprobantes?venta_id=${ventaId}`)
    const facs = (await r.json()) as Array<{ id: number; tipo_cbte: number; monto_centavos: number }>
    facturaYerba = facs.find((f) => f.tipo_cbte === 11 && f.monto_centavos === 400_000)!.id
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    for (const id of cuentas) await bajaCuenta(page, id, PIN_E2E)
  } finally {
    await page.close()
  }
})

/** Caja lista y detalle de la venta sembrada abierto en Consultar ventas (Alt+T). */
async function abrirDetalle(page: Page): Promise<Locator> {
  await cajaLista(page)
  await tecla(page, 'Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modal).toBeVisible()
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${ventaId}"]`).click()
  await expect(modal.getByTestId('panel-devolucion')).toBeVisible()
  await expect(modal.getByTestId('nc-eleccion-TRANSFERENCIA')).toBeVisible()
  return modal
}

const cantidad = (modal: Locator, nombre: string) =>
  modal.getByTestId('devolucion-item').filter({ hasText: nombre }).getByTestId('devolucion-item-cantidad')

/** Confirma la devolución y verifica mensaje, sonido, ningún POST, el modal abierto y el foco. */
async function afirmarFalla(page: Page, modal: Locator, mensaje: string, foco: Locator | null): Promise<void> {
  const posts = capturarPosts(page)
  const antes = await tonosError(page)
  await pausaHumana(page)
  const boton = modal.getByTestId('btn-confirmar-devolucion')
  await boton.click()
  await expect(modal.getByRole('alert').first()).toHaveText(mensaje)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(modal).toBeVisible()
  expect(postsA(posts, `/api/ventas/${ventaId}/devoluciones`)).toEqual([])
  if (foco !== null) await expect(foco).toBeFocused()
  else await expect(boton).toBeFocused()
}

test('devolución errores: sin cantidades', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await afirmarFalla(page, modal, 'Ingresá al menos una cantidad a devolver o marcá devolución total.', null)
})

test('devolución errores: cantidad mayor a lo disponible', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await cantidad(modal, YERBA).fill('2')
  await afirmarFalla(page, modal, `La cantidad a devolver de "${YERBA}" supera lo disponible.`, null)
})

test('devolución errores: cantidad no numérica gana a motivo y PIN vacíos', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await cantidad(modal, YERBA).fill('abc')
  await afirmarFalla(page, modal, `Cantidad inválida para "${YERBA}".`, null)
})

test('devolución errores: cantidades vacías con motivo y PIN cargados siguen avisando las cantidades', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await modal.getByLabel('Motivo').fill('Orden de errores')
  await modal.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await afirmarFalla(page, modal, 'Ingresá al menos una cantidad a devolver o marcá devolución total.', null)
})

test('devolución errores: medio sin monto (con motivo vacío avisa primero el medio)', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await cantidad(modal, YERBA).fill('1')
  await afirmarFalla(page, modal, 'Indicá cuánto devolver por cada medio de pago.', null)
})

test('devolución errores: monto de medio inválido', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await cantidad(modal, YERBA).fill('1')
  await modal.locator('#tramo-TRANSFERENCIA').fill('abc')
  await afirmarFalla(page, modal, 'Monto inválido para Transferencia.', null)
})

test('devolución errores: factura sin elegir', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await cantidad(modal, YERBA).fill('1')
  await modal.locator('#tramo-TRANSFERENCIA').fill('4000')
  await afirmarFalla(page, modal, 'Elegí la factura de Transferencia que anula la devolución.', null)
})

async function conFacturaElegida(modal: Locator): Promise<void> {
  await cantidad(modal, YERBA).fill('1')
  await modal.locator('#tramo-TRANSFERENCIA').fill('4000')
  await modal.getByTestId(`nc-factura-TRANSFERENCIA-${facturaYerba}`).click()
}

test('devolución errores: sin motivo enfoca Motivo (y gana al PIN vacío)', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await conFacturaElegida(modal)
  await afirmarFalla(page, modal, 'Ingresá un motivo de hasta 500 caracteres para registrar la devolución.', modal.getByLabel('Motivo'))
})

test('devolución errores: sin PIN enfoca PIN del Dueño', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await conFacturaElegida(modal)
  await modal.getByLabel('Motivo').fill('Sin PIN')
  await afirmarFalla(page, modal, 'Ingresá el PIN del Dueño para registrar la devolución.', modal.getByLabel('PIN del Dueño'))
})

// El campo Motivo corta a 500 caracteres (maxlength): el aviso de «hasta 500» de confirmarDevolucion no se
// alcanza por pantalla; con 501 caracteres tipeados queda un motivo de 500 y el que falta es el PIN.
test('devolución errores: el motivo se corta en 500 caracteres y sigue el PIN', async ({ page }) => {
  const modal = await abrirDetalle(page)
  await conFacturaElegida(modal)
  await modal.getByLabel('Motivo').fill('x'.repeat(501))
  await expect(modal.getByLabel('Motivo')).toHaveValue('x'.repeat(500))
  await afirmarFalla(page, modal, 'Ingresá el PIN del Dueño para registrar la devolución.', modal.getByLabel('PIN del Dueño'))
})
