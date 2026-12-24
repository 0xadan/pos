// RF-08 RF-80 RF-81 RN-21 RN-23 RN-15 (ADR 0111, ADR 0113): de punta a punta contra el backend falso, sin simular
// respuestas. «Facturar» desde la columna de cobros de la caja, el aviso con dos tickets del mismo total y el abierto, y
// la lista `pago_anotado` de una venta cobrada por transferencia a mano. POS_MP=falso: «-recibidos-<n>» trae $3.500.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, escanearConLector, esperarConectada, limpiarTicketSiExiste } from './ayudas'
import { crearCuentaMedios, limpiarMedios } from './ayudas-medios'
import { actualizarCobros, borrarCuentaMP, crearCuentaMPConCobros, elegirRubroAlmacen } from './ayudas-conciliacion'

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
      const lista = page.getByTestId('modal-pago-anotado')
      await lista.getByTestId('ventana-pin-campo').fill(PIN_E2E)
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
    await expect(retomar.first()).toContainText(/Dejar este en espera y retomar el de las \d{2}:\d{2} · \$3\.500/)
    await expect(page.locator('#campo-codigo')).toBeFocused()

    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText('Coincide con un ticket sin cobrar')
    await expect(fila.getByTestId('ticket-esperando')).toHaveCount(3)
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
