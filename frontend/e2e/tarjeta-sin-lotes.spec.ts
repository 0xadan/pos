// Auditoría 2026-12-26, F-017 (y B-019): la tarjeta a mano tal como viene el local, con «Controlar lotes» apagado.
// RF-53, RN-12, CP-99 (ADR 0132, propuesta 0140). El resto de la e2e corre con la llave prendida (e2e/servidor.sh):
// esta spec la apaga, cobra y la vuelve a prender, pase lo que pase (afterEach).
//
// Qué comprueba: con la llave apagada el panel de la tarjeta no muestra Lote ni Cupón, el pedido viaja sin esos dos
// datos y dos ventas iguales seguidas se cobran las dos (sin lote y cupón no hay nada que pueda repetirse).
import { expect, test, type Page } from '@playwright/test'
import { TITULO_COBRO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, elegirCuenta, elegirMedio, escanearConLector, esperarConectada, limpiarTicketSiExiste } from './ayudas'
import { pausaHumana } from './caracterizacion-ayudas'
import { crearCuentaMedios, guardarFlagsMedios, limpiarMedios } from './ayudas-medios'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 10_000 })

const SUF = Date.now().toString(36).slice(-5)
const EAN = '7798001099351'

interface PagoPedido {
  medio: string
  monto_centavos: number
  cuenta_cobro_id: number
  lote?: unknown
  cupon?: unknown
}

/** Cobra el ticket con tarjeta a mano por la pantalla y devuelve el pago que viajó en el pedido. */
async function cobrarConTarjeta(page: Page, cuenta: number): Promise<PagoPedido> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.500')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'TARJETA')
  const panel = modal.getByTestId('cobro-tarjeta')
  await expect(panel).toBeVisible()
  await elegirCuenta(panel, cuenta)

  // Los datos de siempre siguen ahí; Lote y Cupón, no.
  await expect(panel.getByLabel('Marca')).toBeVisible()
  await expect(panel.getByLabel('Cuotas', { exact: true })).toBeVisible()
  await expect(panel.getByLabel('Lote')).toHaveCount(0)
  await expect(panel.getByLabel('Cupón')).toHaveCount(0)

  await panel.getByLabel('Marca').fill('Visa')

  const pedido = page.waitForRequest((r) => r.url().endsWith('/api/caja/ticket/cobrar') && r.method() === 'POST')
  const respuesta = page.waitForResponse((r) => r.url().endsWith('/api/caja/ticket/cobrar') && r.request().method() === 'POST')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  const cuerpo = (await pedido).postDataJSON() as { pagos: PagoPedido[] }
  const r = await respuesta
  expect(r.status(), await r.text()).toBe(200)
  await expect(modal).toHaveCount(0)
  expect(cuerpo.pagos).toHaveLength(1)
  return cuerpo.pagos[0]
}

// La llave es de todo el backend, que comparten las demás specs: se vuelve a prender aunque la prueba falle o se
// pase de tiempo (en un `finally` el pedido ya no sale cuando la prueba terminó por tiempo).
let cuentas: number[] = []
test.afterEach(async ({ page }) => {
  await guardarFlagsMedios(page, { controlar_lotes: true })
  await limpiarTicketSiExiste(page)
  await limpiarMedios(page, cuentas)
  cuentas = []
})

test('tarjeta a mano sin control de lotes: sin Lote ni Cupón en el panel ni en el pedido, y dos ventas iguales se cobran', async ({ page }) => {
  test.slow()
  await abrirEmparejada(page)
  const cuenta = await crearCuentaMedios(page, { nombre: `Posnet sin lotes ${SUF}`, medio: 'TARJETA' })
  cuentas = [cuenta]
  await asegurarProducto(page, { nombre: 'Yerba sin lotes F017', precioCentavos: 250_000, codigos: [{ codigo: EAN }] })
  await guardarFlagsMedios(page, { controlar_lotes: false })
  const llaves = await page.request.get('/api/caja/features')
  expect(((await llaves.json()) as { controlar_lotes: boolean }).controlar_lotes).toBe(false)

  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  // La caja lee la llave al cargar.
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)

  for (const vuelta of [1, 2]) {
    const pago = await cobrarConTarjeta(page, cuenta)
    expect(pago, `venta ${vuelta}`).toMatchObject({ medio: 'TARJETA', monto_centavos: 250_000, cuenta_cobro_id: cuenta, marca_tarjeta: 'Visa' })
    expect(pago, `venta ${vuelta}: el pedido no lleva lote`).not.toHaveProperty('lote')
    expect(pago, `venta ${vuelta}: el pedido no lleva cupón`).not.toHaveProperty('cupon')
  }
})
