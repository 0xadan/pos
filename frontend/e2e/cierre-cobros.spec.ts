// RF-20 RF-81 RN-23 RN-02 (ADR 0114, T-NUE-104): las facturas de cobros de Mercado Pago salen con el Cierre Z. La vista
// previa dice cuáles, cuáles quedan para revisar y por qué; el resumen del cierre dice cuántas se pidieron. Backend real
// con POS_MP=falso y POS_ARCA=falso: el token «-recibidos-<n>» trae $3.500 (transferencia), $1.200 (envío) y $800 (QR,
// «otro ingreso»: queda para revisar). Solo el «devuelto» y la falla de la vista previa se simulan.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, ORIGEN, PIN_E2E, TITULO_CIERRE_Z, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, cerrarTurnoZ, duenoSinVerificar, escanearConLector, esperarConectada, esperarFacturasConCae, limpiarTicketSiExiste, terminarZ } from './ayudas'
import { actualizarCobros, apartarPagosAnotadosAjenos, borrarCuentaMP, crearCuentaMPConCobros } from './ayudas-conciliacion'
import { crearClienteFiado } from './ayudas-fiado'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
let secuencia = Date.now()

async function cuentaAutomatica(page: Page, nombre: string, uid: number): Promise<number> {
  apartarPagosAnotadosAjenos()
  const id = await crearCuentaMPConCobros(page, nombre, `TEST-usuario-${uid}-inicial`)
  const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
  const r = await page.request.put(
    `/api/cuentas-cobro/${id}/facturacion`,
    con({ activo: true, rubro_id: rubros.find((x) => x.nombre === 'Almacén')!.id, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(200)
  // Primera consulta sin cobros: las siguientes miran solo lo reciente, o sea después de activar (RN-23.2).
  await actualizarCobros(page)
  // El falso fecha el envío unos instantes antes de la consulta: tiene que quedar después de la activación (RN-23.2).
  await page.waitForTimeout(2_000)
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-recibidos-1`, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  await actualizarCobros(page)
  return id
}

async function abrirResumenZ(page: Page): Promise<Locator> {
  await page.goto('/#/')
  await esperarConectada(page)
  // Mientras la caja lee el turno, `z` se descarta a propósito: se espera a que el turno esté en pantalla.
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('z')
  await page.getByRole('dialog').getByLabel('Monedas', { exact: true }).fill('0') // sin contar nada, el botón va apagado
  await page.getByRole('dialog').getByTestId('conteo-confirmar').click()
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z.getByTestId('resumen-cierre')).toBeVisible()
  return z
}

test('cierreCobros_vistaPrevia: se facturan, quedan para revisar, cierre con resumen y devuelto', async ({ page }) => {
  test.setTimeout(150_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const uid = ++secuencia
  const nombre = `MP Cierre ${uid}`
  const id = await cuentaAutomatica(page, nombre, uid)
  try {
    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    await expect(page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' }).getByTestId('cobro-al-cierre')).toHaveText('Se factura con el cierre de caja')

    let z = await abrirResumenZ(page)
    const bloque = z.getByTestId('cierre-facturas-cobros')
    await expect(bloque.getByRole('heading', { name: 'Facturas de cobros de Mercado Pago' })).toBeVisible()
    await expect(bloque.getByTestId('cierre-cobros-se-facturan')).toContainText(/Se van a facturar \d+ cobros/)
    await expect(bloque.getByTestId('cierre-cobros-se-facturan')).toContainText(`${nombre} · 2 cobros`)
    await expect(bloque.getByTestId('cierre-cobros-se-facturan')).toContainText('$4.700')
    await expect(bloque.getByTestId('cierre-cobros-a-revisar')).toContainText(/Quedan para revisar \d+/)
    await expect(bloque).not.toContainText('Laura')
    await expect(bloque).not.toContainText('Juan P.')
    await z.getByLabel('Nota del cierre (opcional)').fill('Miré los cobros')
    await bloque.getByRole('link', { name: 'Ver en Cobros recibidos' }).click()
    await expect(page).toHaveURL(/#\/cobros-recibidos$/)
    await expect(page.getByRole('dialog')).toHaveCount(0)

    const vista = page.waitForResponse((r) => r.url().endsWith('/api/cobros-recibidos/cierre-z'))
    z = await abrirResumenZ(page)
    const { ids } = ((await (await vista).json()) as { se_facturan: { ids: number[] } }).se_facturan
    expect(ids.length).toBeGreaterThanOrEqual(2)
    await expect(z.getByTestId('cierre-facturas-cobros')).toBeVisible()
    // Auditoría M4: salir a mirar los cobros no tira lo escrito en el Z.
    await expect(z.getByLabel('Nota del cierre (opcional)')).toHaveValue('Miré los cobros')
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/f-cierre-z.png` })
    const cierre = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/api/caja/turno/cierre-z'))
    await cerrarTurnoZ(z)
    // ADR 0114: se piden solo las facturas que la vista previa mostró.
    expect((await cierre).postDataJSON()).toMatchObject({ cobros_vistos: ids })
    await expect(z.getByTestId('cierre-cerrado-facturas')).toContainText(/Se pidieron \d+ facturas por \$[\d.]+\./)
    await terminarZ(z)

    await expect(async () => {
      await page.goto('/#/cobros-recibidos')
      await page.reload()
      await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
      await expect(page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' }).getByTestId('cobro-factura-estado')).toHaveText(
        /Factura C \d{4}-\d{8}/,
        { timeout: 1_500 },
      )
    }).toPass({ timeout: 25_000 })

    // Motivo «devuelto» (ADR 0114): el adaptador falso no devuelve plata; se parcha la lista real.
    await page.route(/\/api\/cobros-recibidos(\?.*)?$/, async (r) => {
      const resp = await r.fetch()
      const cuerpo = (await resp.json()) as { cobros: Array<Record<string, unknown>> }
      for (const c of cuerpo.cobros) {
        if (c.cuenta_cobro_id === id && c.monto_centavos === 80_000) Object.assign(c, { estado: 'ARevisar', motivo_a_revisar: 'devuelto', monto_devuelto_centavos: 30_000 })
      }
      await r.fulfill({ response: resp, json: cuerpo })
    })
    await page.reload()
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    await expect(page.getByTestId('fila-cobro-recibido').filter({ hasText: '$800' }).getByTestId('cobro-motivo-revisar')).toHaveText('Tiene plata devuelta: $300')
  } finally {
    await borrarCuentaMP(page, id)
  }
})

// HU-08 @PC-3 RN-23.3 (f) CP-82 (propuesta 0124): el fiado de $3.500 ya tiene su «C» y la transferencia de $3.500 no se
// anotó. Todo con el backend real: cierre, Cobros, «Facturar» y el pago anotado después.
test('cierreCobros_CP82: un cobro que puede ser un fiado ya facturado queda para revisar con el nombre', async ({ page }) => {
  test.setTimeout(150_000)
  await page.setViewportSize({ width: 1366, height: 768 })
  const captura = async (n: string) => {
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/${n}.png` })
  }
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const uid = ++secuencia
  const nombre = `MP Fiado ${uid}`
  const id = await cuentaAutomatica(page, nombre, uid)
  const cliente = `Marta Gómez ${String(uid).slice(-4)}`
  const deudora = await crearClienteFiado(page, cliente, 5_000_000, 0)
  const motivo = `Puede ser el pago de un fiado ya facturado de ${cliente}`
  try {
    const codigo = '7798000350012'
    await asegurarProducto(page, { nombre: 'Fiado facturado', precioCentavos: 350_000, codigos: [{ codigo }] })
    await page.goto('/#/')
    await esperarConectada(page)
    await escanearConLector(page, codigo)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: deudora }))).status()).toBe(200)
    expect((await page.request.put('/api/caja/ticket/factura', con({ facturar: true }))).status()).toBe(200)
    const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: 350_000 }], cuit_factura: CUIT_FACTURABLE, imprimir: false }))
    expect(f.status(), await f.text()).toBe(200)
    await esperarFacturasConCae(page, ((await f.json()) as { venta: { id: number } }).venta.id, 1)
    await page.reload()

    // Antes de cerrar: a revisar, con quién debe.
    const z = await abrirResumenZ(page)
    const aRevisar = z.getByTestId('cierre-cobros-a-revisar')
    await expect(aRevisar).toContainText(`${motivo} · 1 cobro`)
    await expect(z.getByTestId('cierre-cobros-se-facturan')).toContainText(`${nombre} · 1 cobro`)
    await aRevisar.getByText(motivo).scrollIntoViewIfNeeded()
    await captura('0124-cierre')
    await cerrarTurnoZ(z)
    await terminarZ(z)

    // Cobros: el mismo motivo y, al tocar «Facturar», el aviso.
    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText(motivo)
    await captura('0124-cobros')
    // El PIN ya se puso al preparar la cuenta (ADR 0133): para ver que «Facturar» lo pide, el Dueño sale.
    await duenoSinVerificar(page)
    await page.reload()
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    await fila.getByTestId('boton-facturar-cobro').click()
    // Está «A revisar»: la duda sale directo, antes de confirmar nada (U-141), y el PIN se pide en esa ventana.
    const aviso = page.getByTestId('modal-pago-anotado')
    await expect(aviso.getByTestId('aviso-antes-de-facturar')).toHaveCount(1)
    await expect(aviso.getByTestId('ventana-pin-campo')).toBeVisible()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    await expect(aviso).toContainText(`${cliente} debe $3.500 de un fiado que ya tiene factura.`)
    await expect(aviso).toContainText('Si es ese pago, anotalo en su cuenta: facturando acá queda con dos facturas.')
    await expect(aviso).toContainText('Facturar igual')
    await captura('0124-facturar')
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(aviso).toHaveCount(0)

    // La columna de la caja, donde el Cajero anota los pagos.
    await page.goto('/#/')
    await esperarConectada(page)
    await asegurarTurnoAbierto(page)
    await page.getByTestId('boton-cobros-recibidos').click()
    const enCaja = page.getByTestId('ventana-cobros-recibidos').getByTestId('cobro-recibido-item').filter({ hasText: nombre }).filter({ hasText: '$3.500' })
    await expect(enCaja.getByTestId('cobro-motivo-revisar')).toHaveText(motivo)
    await enCaja.scrollIntoViewIfNeeded()
    await captura('0124-caja')

    // Se anota en la cuenta: ya no debe nada y no sale otra factura. Como se anotó después, se elige cuál es (ADR 0084).
    const pago = await page.request.post(`/api/clientes/${deudora}/pagos`, con({ medio: 'TRANSFERENCIA', monto_centavos: 350_000, cuenta_cobro_id: id, clave_solicitud: crypto.randomUUID() }))
    expect(pago.status(), await pago.text()).toBeLessThan(300)
    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText('Puede ser un pago que ya anotaste')
    await expect(fila.getByTestId('cobro-factura-estado')).toHaveCount(0)

    // La ficha de la cuenta lo recuerda siempre.
    await page.goto('/#/configuracion/cuentas-de-cobro')
    const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    const nota = region.getByTestId('nota-fiado-facturado')
    await expect(nota).toHaveText('Si un cliente te paga un fiado ya facturado, anotalo en su cuenta antes del cierre.')
    await nota.scrollIntoViewIfNeeded()
    await captura('0124-ficha')
  } finally {
    // El pago de $3.500 anotado frenaría los cobros iguales de otras specs.
    apartarPagosAnotadosAjenos()
    await borrarCuentaMP(page, id)
  }
})

test('cierreCobros_fallo: sin la vista previa se avisa y el turno se cierra igual', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.route('**/api/cobros-recibidos/cierre-z', (r) => r.abort())
  const z = await abrirResumenZ(page)
  await expect(z.getByTestId('cierre-cobros-fallo')).toContainText('Podés cerrar igual.')
  await expect(z.getByTestId('cierre-facturas-cobros')).toHaveCount(0)
  const cierre = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/api/caja/turno/cierre-z'))
  await cerrarTurnoZ(z)
  expect((await cierre).postDataJSON()).not.toHaveProperty('cobros_vistos')
  await terminarZ(z)
})
