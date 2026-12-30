// T-NUE-127 (propuesta 0125, ADR 0124): volver a facturar un pago digital cuya factura se anuló entera. RF-38, RF-89,
// RN-04, RN-16, RN-21, HU-08 @PC-3, CP-83. Backend con POS_ARCA, POS_MP y POS_IMPRESORA en falso: nada real.
// `POS_CAPTURAS=<carpeta>` guarda capturas.
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, PIN_E2E, abrirEmparejada, abrirVentasConTecla, asegurarProducto, asegurarTurnoAbierto, duenoSinVerificar, esperarConectada, esperarFacturasConCae, limpiarTicketSiExiste, prepararCuitFacturable } from './ayudas'
import { mesActualBA } from './ayudas-conciliacion'
import { bajaCuenta, con, crearCuenta } from './caracterizacion-ayudas'
import { buscarVenta, modalVentas } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const EAN = '7798001127016'
const cuentas: Array<{ id: number; nombre: string }> = []

interface Cbte {
  id: number
  tipo_cbte: number
  estado: string
  monto_centavos: number
  pago_id: number | null
  cuit: string
}

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (dir) await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

const comprobantes = async (page: Page, venta: number): Promise<Cbte[]> => (await (await page.request.get(`/api/fiscal/comprobantes?venta_id=${venta}`)).json()) as Cbte[]

/** Una venta de $20.000 pagada con esos importes, uno por cuenta, con sus facturas autorizadas. */
async function vender(page: Page, importes: number[]): Promise<number> {
  const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
  expect(e.status(), await e.text()).toBe(200)
  const c = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: importes.map((m, i) => ({ medio: 'TRANSFERENCIA', monto_centavos: m, cuenta_cobro_id: cuentas[i].id })), imprimir: false }),
  )
  expect(c.status(), await c.text()).toBe(200)
  const venta = ((await c.json()) as { venta: { id: number } }).venta.id
  await esperarFacturasConCae(page, venta, importes.length)
  return venta
}

async function esperarAnulada(page: Page, venta: number, factura: number): Promise<void> {
  await expect.poll(async () => (await comprobantes(page, venta)).find((c) => c.id === factura)?.estado, { timeout: 20_000 }).toBe('AnuladaConNC')
}

async function anularPorApi(page: Page, venta: number, factura: number): Promise<void> {
  const r = await page.request.post(`/api/ventas/${venta}/comprobantes/${factura}/nota-credito`, con({ motivo: 'Cliente equivocado', pin: PIN_E2E, clave_solicitud: crypto.randomUUID() }))
  expect(r.status(), await r.text()).toBe(200)
  await esperarAnulada(page, venta, factura)
}

async function abrirVenta(page: Page, venta: number): Promise<Locator> {
  const modal = await abrirVentasConTecla(page)
  await buscarVenta(page, '')
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${venta}"]`).click()
  await expect(modal.getByTestId('comprobantes-venta')).toBeVisible()
  return modal
}

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  if (cuentas.length > 0) return
  await prepararCuitFacturable(page)
  await asegurarProducto(page, { nombre: 'Queso de nuevo', precioCentavos: 2_000_000, codigos: [{ codigo: EAN }] })
  for (const letra of ['A', 'B']) {
    const nombre = `De nuevo ${letra} ${Date.now()}`
    cuentas.push({ id: await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre, transferencia: true }, PIN_E2E), nombre })
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    for (const c of cuentas) await bajaCuenta(page, c.id, PIN_E2E)
  } finally {
    await page.close()
  }
})

test('HU-08: anular la factura de una transferencia y hacerla de nuevo con el cliente corregido', async ({ page }) => {
  const venta = await vender(page, [2_000_000])
  const [factura] = await comprobantes(page, venta)
  const modal = await abrirVenta(page, venta)
  await expect(modal.getByTestId('btn-facturar-de-nuevo')).toHaveCount(0)

  // La nota de crédito avisa que después se puede hacer de nuevo; por una parte, no.
  await modal.getByTestId('btn-deshacer-venta').click()
  await page.getByTestId('deshacer-corregir').click()
  await page.getByTestId('btn-seguir-deshacer').click()
  const nc = page.getByTestId('ventana-nota-credito-venta')
  const aviso = nc.getByTestId('nc-aviso-refacturar')
  await expect(aviso).toContainText('Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde esta venta.')
  await captura(page, '1-nota-de-credito-entera')
  await nc.getByTestId('nc-cuanto').getByText('Una parte').click()
  await expect(aviso).toContainText('Lo que anules no se va a poder volver a facturar desde el sistema.')
  await captura(page, '2-nota-de-credito-parte')
  await nc.getByTestId('nc-cuanto').getByText('Todo lo que queda').click()
  await nc.getByLabel('Motivo').fill('Lleva el CUIT del cliente')
  await nc.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(nc).toHaveCount(0)
  await esperarAnulada(page, venta, factura.id)

  // Sin rehacer: la conciliación del mes la muestra y lleva a la venta. El PIN de la nota de crédito dejó al Dueño
  // verificado (ADR 0133): sale y se recarga, para ver que «Facturar de nuevo» lo pide.
  await duenoSinVerificar(page)
  await page.goto(`/#/conciliacion/${mesActualBA()}`)
  await page.reload()
  const fila = page.locator('[data-testid="fila-inconsistencia"][data-tipo="anulada_sin_rehacer"]').filter({ hasText: '$20.000' }).first()
  await expect(fila).toContainText('Factura anulada y sin rehacer')
  await expect(fila).toContainText('Falta hacerla de nuevo')
  await captura(page, '3-conciliacion')
  await fila.getByRole('button', { name: 'Ir a la venta' }).click()

  const m = modalVentas(page)
  await expect(m.getByTestId('btn-facturar-de-nuevo')).toBeVisible()
  await captura(page, '4-ventas')
  await m.getByTestId('btn-facturar-de-nuevo').click()
  const v = page.getByTestId('ventana-factura-de-nuevo')
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  await expect(v.getByTestId('de-nuevo-que')).toContainText(`Transferencia · ${cuentas[0].nombre} · $20.000`)
  await expect(v.getByTestId('de-nuevo-que')).toContainText('Sale con el CUIT de la cuenta que cobró. No mueve plata.')
  await expect(v.getByTestId('de-nuevo-cuit')).toHaveCount(0)
  await captura(page, '5-igual-que-la-anulada')
  await v.getByTestId('de-nuevo-quien-OTRO').check()
  await v.getByTestId('de-nuevo-doc-tipo').selectOption({ label: 'CUIT' })
  await v.getByLabel('Número de documento').fill('20-30000001-1')
  await v.getByLabel('PIN del Dueño').fill('0000')
  await page.keyboard.press('Enter')
  await expect(v.getByRole('alert')).toBeVisible()
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  await v.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await captura(page, '6-otro-cliente')
  await page.keyboard.press('Enter')
  await expect(m.getByRole('status').filter({ hasText: 'Factura pedida por $20.000.' })).toBeVisible()
  await expect(m.getByTestId('btn-facturar-de-nuevo')).toHaveCount(0)
  await esperarFacturasConCae(page, venta, 2)
  const nueva = (await comprobantes(page, venta)).filter((c) => c.tipo_cbte === 11 && c.id !== factura.id)
  expect(nueva).toHaveLength(1)
  expect(nueva[0]).toMatchObject({ monto_centavos: 2_000_000, pago_id: factura.pago_id, cuit: CUIT_FACTURABLE })
  // Repetir el pedido no hace otra.
  const otra = await page.request.post(`/api/ventas/${venta}/factura-de-nuevo`, con({ pin: PIN_E2E, pago_id: factura.pago_id }))
  expect(((await otra.json()) as { repetida: boolean }).repetida).toBe(true)

  // Anulada otra vez, se puede pasar a Consumidor final.
  await anularPorApi(page, venta, nueva[0].id)
  await page.keyboard.press('Escape')
  await expect(m).toHaveCount(0)
  await abrirVenta(page, venta)
  await m.getByTestId('btn-facturar-de-nuevo').click()
  await expect(v.getByText(/^CUIT .*Consumidor final$/)).toBeVisible()
  await v.getByTestId('de-nuevo-quien-FINAL').check()
  // Con el PIN bueno de recién, no se vuelve a pedir (ADR 0133).
  await expect(v.getByLabel('PIN del Dueño')).toHaveCount(0)
  await captura(page, '6b-consumidor-final')
  // SIM-20261228 M4: sin el recuadro del PIN, el motivo de la falla también se ve.
  const ruta = `**/api/ventas/${venta}/factura-de-nuevo`
  await page.route(ruta, (r) => r.fulfill({ status: 400, json: { error: { codigo: 'datos_invalidos', mensaje: 'Revisá los datos del cliente: condición IVA inválida.' } } }))
  await v.getByTestId('factura-de-nuevo-confirmar').click()
  await expect(v.getByRole('alert')).toHaveText('Revisá los datos del cliente: condición IVA inválida.')
  await page.unroute(ruta)
  await v.getByTestId('factura-de-nuevo-confirmar').click()
  await expect(m.getByRole('status').filter({ hasText: 'Factura pedida por $20.000.' })).toBeVisible()
  await esperarFacturasConCae(page, venta, 3)
})

test('CP-83: pago mixto, se ofrece solo lo anulado y se hace de a una', async ({ page }) => {
  const venta = await vender(page, [800_000, 1_200_000])
  const [a, b] = await comprobantes(page, venta)
  await anularPorApi(page, venta, a.id)
  const modal = await abrirVenta(page, venta)
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  const v = page.getByTestId('ventana-factura-de-nuevo')
  await expect(v.getByTestId('de-nuevo-que')).toContainText(`${cuentas[0].nombre} · $8.000`)
  await expect(v.getByTestId('de-nuevo-factura')).toHaveCount(0)
  await v.getByRole('button', { name: 'Volver', exact: true }).click()

  await anularPorApi(page, venta, b.id)
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  const cual = v.getByTestId('de-nuevo-factura')
  await expect(cual.getByRole('radio')).toHaveCount(2)
  await cual.getByText(`${cuentas[1].nombre} · $12.000`).click()
  await expect(v.getByTestId('de-nuevo-que')).toContainText('por $12.000')
  await captura(page, '7-elegir-cual')
  await v.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await v.getByTestId('factura-de-nuevo-confirmar').click()
  await expect(modal.getByRole('status').filter({ hasText: 'Factura pedida por $12.000.' })).toBeVisible()
  // Queda la otra. El Dueño sale y se recarga: lo que sigue necesita la ventana con el PIN (ADR 0133).
  await duenoSinVerificar(page)
  await page.reload()
  await esperarConectada(page)
  await abrirVenta(page, venta)
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  await expect(v.getByTestId('de-nuevo-que')).toContainText(`${cuentas[0].nombre} · $8.000`)

  // Con la nota todavía sin autorizar la ventana lo explica; Enter prueba de nuevo.
  await v.getByRole('button', { name: 'Volver', exact: true }).click()
  let enTramite = true
  await page.route(`**/api/ventas/${venta}/factura-de-nuevo`, (r) =>
    enTramite ? r.fulfill({ status: 409, json: { error: { codigo: 'nc_pendiente', mensaje: 'La nota de crédito todavía no está autorizada. Probá de nuevo en un rato.' } } }) : r.fallback(),
  )
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  await expect(v.getByTestId('de-nuevo-no-se-puede')).toContainText('La nota de crédito todavía no está autorizada. Probá de nuevo en un rato.')
  await expect(v.getByLabel('PIN del Dueño')).toHaveCount(0)
  await captura(page, '8-nota-en-tramite')
  enTramite = false
  await page.keyboard.press('Enter')
  await expect(v.getByTestId('de-nuevo-que')).toContainText('$8.000')
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  // El tope de RN-09: pide el documento, sin borrar el PIN.
  await page.route(`**/api/ventas/${venta}/factura-de-nuevo`, (r) =>
    r.request().method() === 'POST' ? r.fulfill({ status: 409, json: { error: { codigo: 'receptor_requerido', mensaje: 'Hay que poner el documento del cliente.' } } }) : r.fallback(),
  )
  await v.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(v.getByLabel('Número de documento')).toBeFocused()
  await expect(v.getByRole('alert')).toContainText('Hay que poner el documento del cliente.')
  await expect(v.getByLabel('PIN del Dueño')).toHaveValue(PIN_E2E)
  await captura(page, '9-falta-el-documento')
  await page.keyboard.press('Escape')
  await expect(v).toHaveCount(0)
  await expect(modal).toBeVisible()
})

test('RF-38: con la nota de crédito rechazada, el aviso lleva a Facturas y no ofrece reintentar', async ({ page }) => {
  // Otro reparto que el de la primera prueba: el mismo importe en la misma cuenta pregunta si es la misma transferencia (T-NUE-154).
  const venta = await vender(page, [1_500_000, 500_000])
  const [factura] = await comprobantes(page, venta)
  await anularPorApi(page, venta, factura.id)
  const modal = await abrirVenta(page, venta)
  await page.route(`**/api/ventas/${venta}/factura-de-nuevo`, (r) =>
    r.fulfill({ status: 409, json: { error: { codigo: 'comprobante_rechazado', mensaje: 'ARCA rechazó la nota de crédito: resolvela primero en Facturas pendientes.' } } }),
  )
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  const v = page.getByTestId('ventana-factura-de-nuevo')
  await expect(v.getByTestId('de-nuevo-no-se-puede')).toContainText('ARCA rechazó la nota de crédito: resolvela primero en Facturas pendientes.')
  await expect(v.getByTestId('factura-de-nuevo-confirmar')).toHaveCount(0)
  await captura(page, '10-nota-rechazada')
  await v.getByRole('link', { name: 'Ir a Facturas' }).click()
  await expect(page).toHaveURL(/#\/facturacion-pendiente/)
  await expect(v).toHaveCount(0)
})
