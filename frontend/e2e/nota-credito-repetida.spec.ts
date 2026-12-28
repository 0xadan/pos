// RF-33 RN-21 ADR 0044 @PC-3 (auditoría 2026-12-26, B-002/F-002): si se pierde la respuesta de una Nota de Crédito
// parcial y la página se recarga, volver a pedirla no hace dos. El pedido queda guardado fuera de la memoria (sin el
// PIN) y viaja con la misma clave: el backend devuelve la primera.
// Backend con POS_ARCA, POS_MP y POS_IMPRESORA en falso: nada real.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, PIN_E2E, abrirEmparejada, abrirVentasConTecla, asegurarProducto, asegurarTurnoAbierto, esperarFacturasConCae, limpiarTicketSiExiste, prepararCuitFacturable } from './ayudas'
import { bajaCuenta, con, crearCuenta } from './caracterizacion-ayudas'
import { buscarVenta } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const EAN = '7798001151019'
let cuenta = 0

interface Cbte {
  id: number
  tipo_cbte: number
  estado: string
  monto_centavos: number
}

const comprobantes = async (page: Page, venta: number): Promise<Cbte[]> => (await (await page.request.get(`/api/fiscal/comprobantes?venta_id=${venta}`)).json()) as Cbte[]
const notas = async (page: Page, venta: number): Promise<Cbte[]> => (await comprobantes(page, venta)).filter((c) => c.tipo_cbte === 13)

async function vender(page: Page): Promise<number> {
  const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
  expect(e.status(), await e.text()).toBe(200)
  const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: 2_000_000, cuenta_cobro_id: cuenta }], imprimir: false }))
  expect(c.status(), await c.text()).toBe(200)
  const venta = ((await c.json()) as { venta: { id: number } }).venta.id
  await esperarFacturasConCae(page, venta, 1)
  return venta
}

async function abrirNotaCredito(page: Page, venta: number): Promise<Locator> {
  const modal = await abrirVentasConTecla(page)
  await buscarVenta(page, '')
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${venta}"]`).click()
  await expect(modal.getByTestId('comprobantes-venta')).toBeVisible()
  await modal.getByTestId('btn-deshacer-venta').click()
  await page.getByTestId('deshacer-corregir').click()
  await page.getByTestId('btn-seguir-deshacer').click()
  const nc = page.getByTestId('ventana-nota-credito-venta')
  await expect(nc).toBeVisible()
  return nc
}

/** Con el Dueño ya verificado el campo no está (ADR 0133). */
async function ponerPin(nc: Locator): Promise<void> {
  const pin = nc.getByLabel('PIN del Dueño')
  if ((await pin.count()) > 0) await pin.fill(PIN_E2E)
}

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  if (cuenta !== 0) return
  await prepararCuitFacturable(page)
  await asegurarProducto(page, { nombre: 'Queso nota repetida', precioCentavos: 2_000_000, codigos: [{ codigo: EAN }] })
  cuenta = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Nota repetida ${Date.now()}`, transferencia: true }, PIN_E2E)
})

test.afterAll(async ({ browser }) => {
  if (cuenta === 0) return
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await bajaCuenta(page, cuenta, PIN_E2E)
  } finally {
    await page.close()
  }
})

test('B-002: una nota de crédito parcial con la respuesta perdida no sale dos veces al recargar y reintentar', async ({ page }) => {
  const venta = await vender(page)
  let nc = await abrirNotaCredito(page, venta)
  await expect(nc.getByTestId('nc-pendiente')).toHaveCount(0)
  await nc.getByTestId('nc-cuanto').getByText('Una parte').click()
  await nc.getByLabel('Importe').fill('15000')
  await nc.getByLabel('Motivo').fill('Precio mal cargado')
  await ponerPin(nc)

  // El pedido llega al backend y la respuesta se pierde en el camino.
  let perdidas = 0
  await page.route(/\/api\/ventas\/\d+\/comprobantes\/\d+\/nota-credito$/, async (ruta) => {
    if (perdidas > 0) return ruta.fallback()
    perdidas++
    await ruta.fetch()
    await ruta.abort('failed')
  })
  await page.keyboard.press('Enter')
  await expect(nc.getByTestId('nc-pendiente')).toContainText('No se supo si la nota de crédito anterior salió.')
  await expect.poll(async () => (await notas(page, venta)).length).toBe(1)
  expect(perdidas).toBe(1)

  // Se recarga la página: lo que estaba en memoria se pierde. La nota de $15.000 sí salió y a la factura de $20.000 le
  // quedan $5.000: repetir el mismo pedido no se frena por «lo que queda» (revisión de pagos, H3).
  await page.reload()
  nc = await abrirNotaCredito(page, venta)
  await expect(nc.getByTestId('nc-pendiente')).toContainText('Era por $15.000 · «Precio mal cargado»')
  await expect(nc.getByLabel('Importe')).toHaveValue('15.000')
  await expect(nc.getByLabel('Motivo')).toHaveValue('Precio mal cargado')
  await ponerPin(nc)
  await page.keyboard.press('Enter')
  await expect(nc).toHaveCount(0)

  // Una sola nota, por $15.000, y el pendiente ya no está.
  const hechas = await notas(page, venta)
  expect(hechas.map((n) => n.monto_centavos)).toEqual([1_500_000])
  expect(await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('pos.nc_pendiente.')))).toEqual([])
})
