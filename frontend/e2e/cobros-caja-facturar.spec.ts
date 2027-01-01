// RF-08 RF-80 RF-81 RN-21 RN-23 RN-15 (ADR 0111, ADR 0113): de punta a punta contra el backend falso, sin simular
// respuestas. «Facturar» desde la columna de cobros de la caja, el aviso con dos tickets del mismo total y el abierto, y
// la lista `pago_anotado` de una venta cobrada por transferencia a mano. POS_MP=falso: «-recibidos-<n>» trae $3.500.
import { expect, test, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, duenoSinVerificar, escanearConLector, esperarConectada, limpiarTicketSiExiste } from './ayudas'
import { crearCuentaMedios, limpiarMedios } from './ayudas-medios'
import {
  actualizarCobros,
  apartarPagosAnotadosAjenos,
  borrarCuentaMP,
  crearCuentaMPConCobros,
  elegirRubroAlmacen,
  facturarCobroPorApi,
} from './ayudas-conciliacion'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const EAN_A = '7798001023060'
const EAN_B = '7798001023084'
const EAN_C = '7798001023091'

async function descartarEspera(page: Page): Promise<void> {
  const { tickets } = (await (await page.request.get('/api/caja/espera')).json()) as { tickets: Array<{ id: number }> }
  for (const t of tickets) await page.request.post(`/api/ventas/${t.id}/descartar`, con({ motivo: 'otro' }))
}

async function preparar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await descartarEspera(page)
}

test('cajaFacturar: «Facturar» desde la columna de cobros pide el PIN y sale la Factura C', async ({ page }) => {
  test.setTimeout(120_000)
  await preparar(page)
  const uid = Date.now()
  const id = await crearCuentaMPConCobros(page, `MP Columna ${uid}`, `TEST-usuario-${uid}-recibidos-11`)
  try {
    await elegirRubroAlmacen(page, id)
    await actualizarCobros(page)
    // El PIN ya se puso al preparar la cuenta (ADR 0133): para ver que «Facturar» lo pide, el Dueño sale.
    await duenoSinVerificar(page)
    await page.reload()
    await esperarConectada(page)
    await page.getByTestId('boton-cobros-recibidos').click()
    const columna = page.getByTestId('ventana-cobros-recibidos')
    const cobro = columna.getByTestId('cobro-recibido-item').filter({ hasText: `MP Columna ${uid}` }).filter({ hasText: '$3.500' })
    await cobro.getByTestId('boton-facturar-cobro').click()
    const modal = page.getByTestId('modal-facturar-cobro')
    await modal.getByTestId('ventana-pin-campo').fill(PIN_E2E)
    const respuesta = page.waitForResponse((r) => /\/api\/cobros-recibidos\/\d+\/facturar$/.test(r.url()))
    await page.getByTestId('modal-facturar-cobro-confirmar').click()
    // Sin pagos anotados parecidos sale directo; si otra spec dejó alguno, se confirma la lista.
    if ((await respuesta).status() === 409) {
      // El PIN de recién fue bueno: «Facturar igual» no lo vuelve a pedir (ADR 0133, auditoría N-20).
      const lista = page.getByTestId('modal-pago-anotado')
      await expect(lista).toBeVisible()
      await expect(lista.getByTestId('ventana-pin-campo')).toHaveCount(0)
      await page.getByTestId('modal-pago-anotado-confirmar').click()
    }
    await expect(modal).toHaveCount(0)
    await expect
      .poll(
        async () => {
          const r = (await (await page.request.get('/api/cobros-recibidos')).json()) as {
            cobros: Array<{ cuenta_cobro_id: number; monto_centavos: number; comprobante?: { estado: string } }>
          }
          return r.cobros.find((c) => c.cuenta_cobro_id === id && c.monto_centavos === 350_000)?.comprobante?.estado
        },
        { timeout: 25_000 },
      )
      .toBe('FacturadaCAE')
  } finally {
    await borrarCuentaMP(page, id)
  }
})

// U-141: mientras se leen las dudas de un cobro no hay ventana a la vista; otro «Facturar» no puede mezclarlas.
test('cajaDudasDeUnCobro: mientras se leen, no se puede tocar «Facturar» en otro', async ({ page }) => {
  test.setTimeout(90_000)
  await preparar(page)
  const uid = Date.now()
  const id = await crearCuentaMPConCobros(page, `MP Dudas ${uid}`, `TEST-usuario-${uid}-recibidos-15`)
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, async (r) => {
    const respuesta = await r.fetch()
    const cuerpo = (await respuesta.json()) as { cobros: Array<Record<string, unknown>> }
    for (const c of cuerpo.cobros) if (c.cuenta_cobro_id === id) c.estado = 'ARevisar'
    await r.fulfill({ response: respuesta, json: cuerpo })
  })
  let soltar = (): void => {}
  const espera = new Promise<void>((r) => (soltar = r))
  await page.route(/\/api\/cobros-recibidos\/\d+\/dudas$/, async (r) => {
    await espera
    await r.fulfill({ json: { motivos: [{ motivo: 'restaurado', mensaje: 'x' }], candidatos: [] } })
  })
  try {
    await elegirRubroAlmacen(page, id)
    await actualizarCobros(page)
    await page.reload()
    await esperarConectada(page)
    await page.getByTestId('boton-cobros-recibidos').click()
    const facturar = page.getByTestId('ventana-cobros-recibidos').getByTestId('cobro-recibido-item').filter({ hasText: `MP Dudas ${uid}` }).getByTestId('boton-facturar-cobro')
    await expect(facturar.nth(1)).toBeEnabled()
    await facturar.first().click()
    await expect(facturar.nth(1)).toBeDisabled()
    soltar()
    await expect(page.getByTestId('modal-pago-anotado')).toContainText('Puede haberse facturado antes de recuperar la copia.')
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(facturar.nth(1)).toBeEnabled()
  } finally {
    soltar()
    await borrarCuentaMP(page, id)
  }
})

test('cajaTicketsMismoTotal: dos en espera y el abierto por $3.500, con los dos para retomar', async ({ page }) => {
  test.setTimeout(180_000)
  await preparar(page)
  await asegurarProducto(page, { nombre: 'Dulce en espera e2e', precioCentavos: 350_000, codigos: [{ codigo: EAN_A }] })
  await asegurarProducto(page, { nombre: 'Miel en espera e2e', precioCentavos: 350_000, codigos: [{ codigo: EAN_B }] })
  await page.reload()
  await esperarConectada(page)
  for (const ean of [EAN_A, EAN_B]) {
    await escanearConLector(page, ean)
    await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
    await page.keyboard.press('F3')
    await expect(page.getByTestId('ticket-total')).not.toHaveText('$3.500')
  }
  await escanearConLector(page, EAN_A)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
  // El cobro falso está fechado un minuto antes de la consulta: los tickets tienen que ser anteriores.
  await page.waitForTimeout(65_000)
  const uid = Date.now()
  const id = await crearCuentaMPConCobros(page, `MP Iguales ${uid}`, `TEST-usuario-${uid}-recibidos-12`)
  try {
    await actualizarCobros(page)
    const aviso = page.getByTestId('aviso-ticket-transferencia').filter({ hasText: '$3.500' }).first()
    await expect(aviso).toBeVisible({ timeout: 20_000 })
    const retomar = aviso.getByTestId('aviso-ticket-retomar')
    await expect(retomar).toHaveCount(2)
    await expect(retomar.first()).toContainText(/Dejar este en espera y cobrar el de las \d{2}:\d{2} · \$3\.500/)
    await expect(page.locator('#campo-codigo')).toBeFocused()

    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText('Coincide con un ticket sin cobrar')
    await expect(fila.getByTestId('ticket-esperando')).toHaveCount(3)

    // ADR 0114: «Facturar» avisa el motivo con sus tickets; «No facturar» no pide nada.
    await elegirRubroAlmacen(page, id)
    await duenoSinVerificar(page)
    await page.reload()
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    await fila.getByTestId('boton-facturar-cobro').click()
    // U-141: está «A revisar», así que la duda va en la primera ventana, sin poner el PIN.
    const revisar = page.getByTestId('modal-pago-anotado')
    await expect(revisar).toBeVisible()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    await expect(revisar.getByTestId('aviso-antes-de-facturar').filter({ hasText: 'Hay un ticket sin cobrar por ese monto.' })).toContainText(/Ticket [\d.]+ de hoy \d{2}:\d{2} · \$3\.500/)
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/f-facturar-motivos.png` })
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(revisar).toHaveCount(0)
    await expect(fila.getByTestId('cobro-factura-estado')).toHaveCount(0)
  } finally {
    await borrarCuentaMP(page, id)
    await page.goto('/#/')
    await limpiarTicketSiExiste(page)
    await descartarEspera(page)
  }
})

test('cajaPagoAnotado: venta cobrada por transferencia a mano y después «Facturar» el cobro', async ({ page }) => {
  test.setTimeout(120_000)
  await preparar(page)
  // $1.200 (el envío del falso) y no $3.500: el pago anotado queda en la base y frenaría los cobros de otras specs.
  await asegurarProducto(page, { nombre: 'Fiambre anotado e2e', precioCentavos: 120_000, codigos: [{ codigo: EAN_C }] })
  const uid = Date.now()
  // La venta va por una cuenta sin token (se anota a mano) y el cobro entra en otra: con una sola, el sistema los une.
  const aMano = await crearCuentaMedios(page, { nombre: `Transf a mano ${uid}`, medio: 'TRANSFERENCIA' })
  let id = 0
  try {
    const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN_C, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
    expect(e.status(), await e.text()).toBe(200)
    const c = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: 120_000, cuenta_cobro_id: aMano }], imprimir: false }),
    )
    expect(c.status(), await c.text()).toBe(200)
    const numero = ((await c.json()) as { venta: { numero_ticket: number } }).venta.numero_ticket
    id = await crearCuentaMPConCobros(page, `MP Anotado real ${uid}`, `TEST-usuario-${uid}-recibidos-13`)
    await elegirRubroAlmacen(page, id)
    await actualizarCobros(page)

    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$1.200' })
    await fila.getByTestId('boton-facturar-cobro').click()
    await page.getByTestId('modal-facturar-cobro').getByTestId('ventana-pin-campo').fill(PIN_E2E)
    await page.getByTestId('modal-facturar-cobro-confirmar').click()
    const lista = page.getByTestId('modal-pago-anotado')
    await expect(lista).toContainText('Puede ser un pago que ya anotaste')
    // Auditoría N-20 (ADR 0133): el PIN de recién fue bueno aunque el pedido volvió con dudas; «Facturar igual» no lo
    // vuelve a pedir.
    await expect(lista.getByTestId('ventana-pin-campo')).toHaveCount(0)
    // Con un solo pago va en el aviso; la lista aparece si hay más de uno.
    const venta = new RegExp(`[Vv]enta ${String(numero).replace(/\B(?=(\d{3})+(?!\d))/g, '\\.')}\\b`)
    await expect(lista.getByTestId('aviso-antes-de-facturar').or(lista.getByTestId('pagos-posibles')).filter({ hasText: venta })).toHaveCount(1)
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(lista).toHaveCount(0)
    await expect(fila.getByTestId('boton-facturar-cobro')).toBeFocused()
    await expect(fila.getByTestId('cobro-factura-estado')).toHaveCount(0)
  } finally {
    if (id !== 0) await borrarCuentaMP(page, id)
    await limpiarMedios(page, [aMano])
  }
})

// RF-81 RN-23.3 (ADR 0114, propuesta 0120): se factura un cobro y después se anota a mano un QR por el mismo monto. La
// factura de la venta espera la elección; al elegir ese cobro queda una sola factura.
test('cajaElegirCobro: QR a mano de un cobro ya facturado, una sola factura', async ({ page }) => {
  test.setTimeout(120_000)
  await preparar(page)
  await asegurarProducto(page, { nombre: 'Fiambre anotado e2e', precioCentavos: 120_000, codigos: [{ codigo: EAN_C }] })
  apartarPagosAnotadosAjenos()
  const uid = Date.now()
  const cuenta = `MP Facturada ${uid}`
  const id = await crearCuentaMPConCobros(page, cuenta, `TEST-usuario-${uid}-recibidos-14`)
  // Con el CUIT facturable (tiene punto de venta): si no esperara la elección, la venta saldría facturada.
  const alta = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre: `QR a mano ${uid}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const aMano = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    await elegirRubroAlmacen(page, id)
    await actualizarCobros(page)
    type Cobro = { id: number; cuenta_cobro_id: number; monto_centavos: number; comprobante?: { id: number; estado: string } }
    const cobroDe = async () => {
      const r = (await (await page.request.get('/api/cobros-recibidos')).json()) as { cobros: Cobro[] }
      return r.cobros.find((c) => c.cuenta_cobro_id === id && c.monto_centavos === 120_000)!
    }
    await facturarCobroPorApi(page, (await cobroDe()).id)
    await expect.poll(async () => (await cobroDe()).comprobante?.estado, { timeout: 25_000 }).toBe('FacturadaCAE')

    const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN_C, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
    expect(e.status(), await e.text()).toBe(200)
    const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'QR', monto_centavos: 120_000, cuenta_cobro_id: aMano }], imprimir: false }))
    expect(c.status(), await c.text()).toBe(200)
    const venta = ((await c.json()) as { venta: { id: number; numero_ticket: number } }).venta

    await page.goto('/#/facturacion-pendiente')
    const tarjeta = page.locator('[data-testid^="a-elegir-"]').filter({ hasText: `Ticket ${venta.numero_ticket}:` })
    await expect(tarjeta).toContainText('Esta plata puede ser un cobro que ya se facturó.')
    const opcion = tarjeta.locator('label').filter({ hasText: `de la cuenta ${cuenta}` })
    await expect(opcion).toContainText('Ya facturada')
    await expect(opcion).toContainText('$1.200')
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/f-elegir-cobro.png` })
    await opcion.getByRole('radio').check()
    // B-024 (ADR 0084 enmendado): elegir pide el PIN del Dueño en la misma tarjeta.
    await tarjeta.getByLabel('PIN del Dueño').fill(PIN_E2E)
    await tarjeta.getByRole('button', { name: 'Confirmar' }).click()
    await expect(tarjeta).toHaveCount(0)
    await expect
      .poll(async () => {
        const r = (await (await page.request.get('/api/cobros-recibidos')).json()) as { cobros: Array<Cobro & { pago_id: number | null }> }
        return r.cobros.find((x) => x.cuenta_cobro_id === id && x.monto_centavos === 120_000)?.pago_id ?? null
      })
      .not.toBeNull()
    // Una sola factura: la venta muestra la del cobro y no suma otra.
    await page.waitForTimeout(3_000)
    const f = await page.request.get(`/api/fiscal/comprobantes?venta_id=${venta.id}`)
    expect(f.status()).toBe(200)
    const deLaVenta = (await f.json()) as Array<{ id: number; tipo_cbte: number; del_cobro_recibido?: boolean }>
    // Marcada, para que «Después de cobrar» diga «Ya estaba facturada» (I28).
    expect(deLaVenta.map((x) => [x.id, x.tipo_cbte, x.del_cobro_recibido])).toEqual([[(await cobroDe()).comprobante!.id, 11, true]])
  } finally {
    await borrarCuentaMP(page, id)
    await limpiarMedios(page, [aMano])
  }
})
