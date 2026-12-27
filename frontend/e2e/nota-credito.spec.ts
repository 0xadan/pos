// T-PC3-07: Nota de Crédito total y parcial desde Alt+T. RF-38 CP-11 RN-01 RN-04 RN-10 RN-11 RN-16 RN-21 HU-17 ADR 0028 @PC-3.
// Backend con POS_ARCA=falso, POS_MP=falso y POS_IMPRESORA=falso (servidor.sh): ni ARCA, ni Mercado Pago ni la impresora reales.
//
// Contrato de pantalla (ModalConsultarVentas + ComprobantesVenta): en el detalle de la venta, por comprobante
// [data-testid="comprobante-{id}"], estado-{id} («Facturada», «Con NC parcial», «Anulada con NC»), saldo-{id}, nc-con-cae-{id},
// nc-asociado-{id}, btn-imprimir-nc-{id}, btn-entregue-digital-{id}, btn-no-la-quiso-{id}; en la ventana de devolución
// (T-DIS-04: ModalDevolucion, − / + y PIN en la ventanita) nc-factura-{medio}-{id} (tarjetas tocables), nc-bloqueo y
// btn-confirmar-devolucion; de vuelta en Consultar ventas, resumen-nc.
// Los comprobantes se leen de la base temporal (solo lectura): <POS_E2E_TMP>/pos-e2e-datos/pos.db.
import { DatabaseSync } from 'node:sqlite'
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
} from './ayudas'
import { abrirDevolucion, buscarVenta, confirmarDevolucion, elegirMotivo, sumarDevolucion } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const PULSO = Buffer.from([0x1b, 0x70])

interface FilaComp {
  id: number
  venta_id: number
  tipo_cbte: number
  estado: string
  cae: string | null
  entrega: string | null
  monto_centavos: number
  pago_id: number | null
  cbte_asociado_id: number | null
}

function comprobantesDe(ventaId: number): FilaComp[] {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  const base = new DatabaseSync(join(tmp, 'pos-e2e-datos', 'pos.db'), { readOnly: true })
  try {
    return base
      .prepare(
        `SELECT id, venta_id, tipo_cbte, estado, cae, entrega, monto_centavos, pago_id, cbte_asociado_id
         FROM comprobante_fiscal WHERE venta_id = ? ORDER BY id`,
      )
      .all(ventaId) as unknown as FilaComp[]
  } finally {
    base.close()
  }
}

const facturas = (v: number) => comprobantesDe(v).filter((c) => c.tipo_cbte === 11)
const notas = (v: number) => comprobantesDe(v).filter((c) => c.tipo_cbte === 13)

async function prepararFiscal(page: Page): Promise<number> {
  const g = await page.request.put(
    `/api/fiscal/cuits/${CUIT}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(g.status(), await g.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `NC ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function producto(page: Page, nombre: string, ean: string, centavos: number): Promise<void> {
  await asegurarProducto(page, { nombre, precioCentavos: centavos, codigos: [{ codigo: ean }] })
}

/** Escanea por API, cobra y espera el CAE de `esperadas` facturas (ARCA falso). Devuelve el id de la venta. */
async function vender(page: Page, eans: string[], pagos: unknown[], opts: { conC?: boolean; facturas: number }): Promise<number> {
  for (const ean of eans) {
    const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
    expect(e.status(), await e.text()).toBe(200)
  }
  if (opts.conC) {
    const f = await page.request.put('/api/caja/ticket/factura', con({ facturar: true }))
    expect(f.status(), await f.text()).toBe(200)
  }
  const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos, imprimir: false, ...(opts.conC ? { cuit_factura: CUIT } : {}) }))
  expect(c.status(), await c.text()).toBe(200)
  const id = ((await c.json()) as { venta: { id: number } }).venta.id
  await expect
    .poll(() => facturas(id).filter((f) => f.cae !== null).length, { timeout: 20_000 })
    .toBe(opts.facturas)
  return id
}

async function abrirVenta(page: Page, ventaId: number): Promise<Locator> {
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await expect(modal).toBeVisible()
  await buscarVenta(page, '')
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${ventaId}"]`).click()
  await expect(modal.getByTestId('comprobantes-venta')).toBeVisible()
  return modal
}

async function cerrarModal(page: Page): Promise<void> {
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog', { name: 'Ventas' })).toHaveCount(0)
}

/** Devolución desde la ventana (T-DIS-04): + en cada producto (o «Anular venta»), motivo y PIN en la ventanita. */
async function devolver(page: Page, productos: string[] | 'todo', pin: string | null = PIN_E2E): Promise<void> {
  const dev = await abrirDevolucion(page, productos === 'todo' ? 'anular' : 'devolver')
  if (productos !== 'todo') for (const p of productos) await sumarDevolucion(dev, p)
  await elegirMotivo(dev, 'Otro', 'Devolución NC e2e')
  await confirmarDevolucion(page, dev, pin)
}

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// RF-38 CP-11: NC parcial ($3.000 de una factura de $10.000 por transferencia) y después el resto → anulada.
test('NC parcial y luego total: la factura pasa a Con NC parcial (saldo $7.000) y a Anulada con NC (saldo $0)', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await producto(page, 'Café NC 7000', '7798001070011', 700_000)
  await producto(page, 'Azúcar NC 3000', '7798001070028', 300_000)
  const venta = await vender(
    page,
    ['7798001070011', '7798001070028'],
    [{ medio: 'TRANSFERENCIA', monto_centavos: 1_000_000, cuenta_cobro_id: cuenta }],
    { facturas: 1 },
  )
  const factura = facturas(venta)[0]
  expect(factura.monto_centavos).toBe(1_000_000)

  let modal = await abrirVenta(page, venta)
  await expect(modal.getByTestId(`estado-${factura.id}`)).toHaveText('Facturada')
  await expect(modal.getByTestId(`saldo-${factura.id}`)).toHaveText('$10.000')

  await devolver(page, ['Azúcar NC 3000'])
  await expect(modal.getByTestId('resumen-nc')).toContainText('Se pidió la nota de crédito por $3.000')

  await expect.poll(() => notas(venta).filter((n) => n.cae !== null).length, { timeout: 20_000 }).toBe(1)
  const nc = notas(venta)[0]
  expect(nc).toMatchObject({ monto_centavos: 300_000, cbte_asociado_id: factura.id, estado: 'FacturadaCAE', pago_id: null })
  expect(facturas(venta)[0].estado).toBe('ConNCParcial')

  await cerrarModal(page)
  modal = await abrirVenta(page, venta)
  await expect(modal.getByTestId(`estado-${factura.id}`)).toHaveText('Con NC parcial')
  await expect(modal.getByTestId(`nc-con-cae-${factura.id}`)).toHaveText('$3.000')
  await expect(modal.getByTestId(`saldo-${factura.id}`)).toHaveText('$7.000')
  await expect(modal.getByTestId(`comprobante-${nc.id}`)).toBeVisible()
  await expect(modal.getByTestId(`nc-asociado-${nc.id}`)).toBeVisible()

  // El resto: devolución total → segunda NC por $7.000 y la factura queda anulada.
  // Con el PIN ya puesto en la primera devolución, el Dueño queda verificado y no se pide otra vez (ADR 0133).
  await devolver(page, 'todo', null)
  await expect(modal.getByTestId('resumen-nc')).toContainText('Se pidió la nota de crédito por $7.000')
  await expect.poll(() => notas(venta).filter((n) => n.cae !== null).length, { timeout: 20_000 }).toBe(2)
  expect(notas(venta).map((n) => n.monto_centavos)).toEqual([300_000, 700_000])
  expect(facturas(venta)[0].estado).toBe('AnuladaConNC')

  await cerrarModal(page)
  modal = await abrirVenta(page, venta)
  await expect(modal.getByTestId(`estado-${factura.id}`)).toHaveText('Anulada con NC')
  await expect(modal.getByTestId(`saldo-${factura.id}`)).toHaveText('$0')
})

// RF-38 CP-11 RN-04: venta con transferencia $7.000 + efectivo $3.000 con C (dos facturas); la devolución total
// pide una NC por cada comprobante, cada una por el monto exacto de su factura.
test('NC total con dos comprobantes (transferencia + efectivo con C): una NC por cada factura', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await producto(page, 'Café NC 7000', '7798001070011', 700_000)
  await producto(page, 'Azúcar NC 3000', '7798001070028', 300_000)
  const venta = await vender(
    page,
    ['7798001070011', '7798001070028'],
    [
      { medio: 'EFECTIVO', monto_centavos: 300_000, efectivo_recibido_centavos: 300_000 },
      { medio: 'TRANSFERENCIA', monto_centavos: 700_000, cuenta_cobro_id: cuenta },
    ],
    { conC: true, facturas: 2 },
  )
  const [fa, fb] = facturas(venta)
  const montos = [fa.monto_centavos, fb.monto_centavos].sort((a, b) => a - b)
  expect(montos).toEqual([300_000, 700_000])

  const modal = await abrirVenta(page, venta)
  await devolver(page, 'todo')
  await expect(modal.getByTestId('resumen-nc')).toContainText('Se pidió la nota de crédito por $10.000')

  await expect.poll(() => notas(venta).filter((n) => n.cae !== null).length, { timeout: 20_000 }).toBe(2)
  for (const f of facturas(venta)) {
    const n = notas(venta).find((x) => x.cbte_asociado_id === f.id)
    expect(n, `NC de la factura ${f.id}`).toBeDefined()
    expect(n!.monto_centavos).toBe(f.monto_centavos)
    expect(f.estado).toBe('AnuladaConNC')
  }

  await cerrarModal(page)
  const detalle = await abrirVenta(page, venta)
  for (const f of facturas(venta)) {
    await expect(detalle.getByTestId(`estado-${f.id}`)).toHaveText('Anulada con NC')
    await expect(detalle.getByTestId(`saldo-${f.id}`)).toHaveText('$0')
  }
})

// RF-38 CP-11 ADR 0028: dos pagos por transferencia ($4.000 y $6.000), cada uno con su factura. Sin elegir,
// el aviso pide elegir; tocando la tarjeta de la factura de $6.000 la NC sale contra esa y la otra queda intacta.
test('elección de factura: dos transferencias, sin elegir pide elegir y con la tarjeta la NC sale contra esa factura', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  const cuenta2 = await prepararFiscal(page) // misma cuenta repetida no se admite en un cobro: dos cuentas del mismo CUIT
  await producto(page, 'Yerba NC 4000', '7798001070035', 400_000)
  await producto(page, 'Aceite NC 6000', '7798001070042', 600_000)
  const venta = await vender(
    page,
    ['7798001070035', '7798001070042'],
    [
      { medio: 'TRANSFERENCIA', monto_centavos: 400_000, cuenta_cobro_id: cuenta },
      { medio: 'TRANSFERENCIA', monto_centavos: 600_000, cuenta_cobro_id: cuenta2 },
    ],
    { facturas: 2 },
  )
  const f4 = facturas(venta).find((f) => f.monto_centavos === 400_000)!
  const f6 = facturas(venta).find((f) => f.monto_centavos === 600_000)!
  expect(f4.pago_id).not.toBe(f6.pago_id)

  const modal = await abrirVenta(page, venta)
  const dev = await abrirDevolucion(page)
  await sumarDevolucion(dev, 'Yerba NC 4000')
  await expect(dev.getByTestId('nc-eleccion-TRANSFERENCIA')).toBeVisible()
  await elegirMotivo(dev, 'Otro', 'Devolución NC e2e')

  // Sin elegir: el aviso pide elegir, no se pide el PIN y no sale ninguna devolución ni NC.
  await dev.getByTestId('btn-confirmar-devolucion').click()
  await expect(dev.getByText('Elegí la factura de Transferencia que anula la devolución.')).toBeVisible()
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)
  expect(notas(venta)).toHaveLength(0)

  // Con mouse/táctil: una tarjeta por factura; se toca la de $6.000 y el recuadro dice contra cuál sale la NC.
  await expect(dev.getByTestId(`nc-factura-TRANSFERENCIA-${f4.id}`)).toBeVisible()
  const t6 = dev.getByTestId(`nc-factura-TRANSFERENCIA-${f6.id}`)
  await t6.click()
  await expect(t6).toHaveAttribute('aria-pressed', 'true')
  await expect(dev.getByTestId('devolucion-resumen')).toContainText(/Devolvele por Transferencia\s*\$4\.000/)
  await expect(dev.getByTestId('devolucion-resumen')).toContainText('Sale la Nota de Crédito C por $4.000 contra la factura')
  await confirmarDevolucion(page, dev, PIN_E2E)
  await expect(modal.getByTestId('resumen-nc')).toContainText('Se pidió la nota de crédito por $4.000')

  await expect.poll(() => notas(venta).filter((n) => n.cae !== null).length, { timeout: 20_000 }).toBe(1)
  expect(notas(venta)[0]).toMatchObject({ monto_centavos: 400_000, cbte_asociado_id: f6.id })
  const despues = facturas(venta)
  expect(despues.find((f) => f.id === f6.id)!.estado).toBe('ConNCParcial')
  expect(despues.find((f) => f.id === f4.id)!.estado).toBe('FacturadaCAE')

  await cerrarModal(page)
  const det = await abrirVenta(page, venta)
  await expect(det.getByTestId(`saldo-${f6.id}`)).toHaveText('$2.000')
  await expect(det.getByTestId(`saldo-${f4.id}`)).toHaveText('$4.000')
})

// RF-38 CP-11: con una factura en trámite (PendienteCAE) la devolución se bloquea con el mensaje del plan. El arnés
// no puede dejar una factura real en PendienteCAE (WSFE falso responde al instante): la lista de comprobantes de una
// venta real se intercepta cambiando solo el estado de la factura; el resto de la pantalla y el backend son los reales.
test('bloqueo: con una factura en trámite el botón Confirmar devolución queda deshabilitado y explica por qué', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await producto(page, 'Café NC 7000', '7798001070011', 700_000)
  const venta = await vender(page, ['7798001070011'], [{ medio: 'TRANSFERENCIA', monto_centavos: 700_000, cuenta_cobro_id: cuenta }], { facturas: 1 })
  await page.route('**/api/fiscal/comprobantes?venta_id=*', async (r) => {
    const resp = await r.fetch()
    const lista = (await resp.json()) as Array<Record<string, unknown>>
    await r.fulfill({
      response: resp,
      json: lista.map((c) => ({ ...c, estado: 'PendienteCAE', cae: null, cae_vto: null, saldo_centavos: null })),
    })
  })
  await abrirVenta(page, venta)
  const dev = await abrirDevolucion(page)
  await expect(dev.getByTestId('nc-bloqueo')).toHaveText(
    'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.',
  )
  await expect(dev.getByTestId('btn-confirmar-devolucion')).toBeDisabled()
  expect(notas(venta)).toHaveLength(0)
})

// RF-38 RF-55: la NC con CAE se reimprime (impresora falsa, sin cajón) y la entrega se marca con los botones.
test('NC: Imprimir la reimprime sin abrir el cajón; Entregué digital y No la quiso cambian la entrega', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await producto(page, 'Café NC 7000', '7798001070011', 700_000)
  await producto(page, 'Azúcar NC 3000', '7798001070028', 300_000)
  const venta = await vender(
    page,
    ['7798001070011', '7798001070028'],
    [{ medio: 'TRANSFERENCIA', monto_centavos: 1_000_000, cuenta_cobro_id: cuenta }],
    { facturas: 1 },
  )
  let modal = await abrirVenta(page, venta)
  await devolver(page, ['Azúcar NC 3000'])
  await expect(modal.getByTestId('resumen-nc')).toBeVisible()
  await expect.poll(() => notas(venta).filter((n) => n.cae !== null).length, { timeout: 20_000 }).toBe(1)
  const nc = notas(venta)[0]

  await cerrarModal(page)
  modal = await abrirVenta(page, venta)
  const desde = leerImpresoraFalsa().length
  const imprimir = page.waitForResponse((r) => r.url().includes(`/comprobantes/${nc.id}/imprimir`) && r.request().method() === 'POST')
  await modal.getByTestId(`btn-imprimir-nc-${nc.id}`).click()
  expect((await imprimir).status()).toBe(202) // aceptado: la impresión sale en segundo plano
  await expect
    .poll(() => leerImpresoraFalsa().subarray(desde).includes(Buffer.from('NOTA DE CR', 'latin1')), { timeout: 20_000 })
    .toBe(true)
  expect(leerImpresoraFalsa().subarray(desde).includes(PULSO)).toBe(false)

  // Imprimir marca IMPRESO solo si la entrega está vacía; los botones de entrega la sobrescriben.
  await modal.getByTestId(`btn-entregue-digital-${nc.id}`).click()
  await expect.poll(() => notas(venta)[0].entrega, { timeout: 10_000 }).toBe('DIGITAL')
  await modal.getByTestId(`btn-no-la-quiso-${nc.id}`).click()
  await expect.poll(() => notas(venta)[0].entrega, { timeout: 10_000 }).toBe('RECHAZADO')
})
