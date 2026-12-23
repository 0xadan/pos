// T-PC5-08 tanda 1: capturas 1366×768 de los estados dibujados en ../pos-rediseno/almacen/project/Conciliacion*.dc.html
// (RF-89, HU-12 @PC-5, CP-68). La conciliación se mockea con page.route para tener los datos del dibujo; el mes inválido
// llega al backend real. Las capturas quedan en ../pos-rediseno/T-PC5-08/app/<Nombre>.png (o POS_CAPTURAS_DIR) para el
// comparador. Esta spec no escribe nada: se vigila que no salga ningún POST, PUT ni DELETE.
// Pendiente de las tandas 2 y 3: la fila resaltada en Cobros recibidos y Alt+T con la venta.
import { existsSync, mkdirSync, readFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const REDISENO = resolve(process.cwd(), '../../pos-rediseno')
const DIR = process.env.POS_CAPTURAS_DIR ?? (existsSync(REDISENO) ? join(REDISENO, 'T-PC5-08', 'app') : join(tmpdir(), 'conciliacion-capturas'))
mkdirSync(DIR, { recursive: true })

const ACLARACION = 'Mide lo facturado desde este sistema en los últimos 12 meses, no los ingresos brutos que usa ARCA.'
const A = '20123456789'
const B = '27234567894'
const C = '23345678901'
const D = '30456789012'

const tope = (pb: number | null, facturado: number, nivel = 'normal') => ({
  tope_anual_centavos: pb === null ? null : 1_020_000_000, facturado_12_meses_centavos: facturado, en_tramite_centavos: 0, nivel: pb === null ? 'sin_tope' : nivel, porcentaje_pb: pb,
})
const cuit = (c: string, nombre: string, fact: number, nc: number, porC: number, cobrado: number, t: object | null) => ({
  cuit: c, razon_social: nombre, facturas_centavos: fact + nc, notas_credito_centavos: nc, facturado_centavos: fact, facturado_por_c_centavos: porC,
  cobrado_digital_centavos: cobrado, facturas_cantidad: 10, notas_credito_cantidad: nc > 0 ? 2 : 0, tope: t,
})
const CUIT_A = cuit(A, 'Almacén La Esquina', 128_430_000, 2_600_000, 4_850_000, 134_180_000, tope(6300, 642_000_000))
const CUIT_B = cuit(B, 'Verdulería La Esquina', 74_260_000, 0, 0, 75_560_000, tope(3000, 310_500_000))

const inc = (tipo: string, c: string, fecha: string, monto: number, venta: number | null, extra: object = {}) => ({
  tipo, cuit: c, fecha, detalle: tipo, monto_centavos: monto, monto_comprobante_centavos: null, acciones: ['revisar'], pantalla: 'contingencia',
  ...(venta === null ? {} : { venta_id: 1000 + venta, venta_numero: venta }), ...extra,
})
const COBRO = inc('cobro_sin_factura', A, '2026-11-03', 500_000, null, { acciones: ['facturar', 'marcar_no_es_venta'], pantalla: 'cobros_recibidos', cobro_recibido_id: 17 })
const RECHAZADO = inc('rechazado', B, '2026-11-07', 800_000, 391, { pantalla: 'contingencia', comprobante_id: 70 })
const VENCIDO = inc('pendiente_vencido', B, '2026-11-10', 2_320_000, 405, { pantalla: 'contingencia', comprobante_id: 71 })
const DEV = inc('devolucion_sin_nc', B, '2026-11-14', 450_000, 362, { pantalla: 'devoluciones', devolucion_id: 9 })
const OTRO = inc('monto_distinto', A, '2026-11-15', 1_000_000, 388, { pantalla: 'comprobantes', monto_comprobante_centavos: 900_000, comprobante_id: 72 })
const SIN = inc('sin_comprobante', A, '2026-11-18', 1_320_000, 412, { acciones: ['facturar'], pantalla: 'comprobantes' })
const DESC = inc('descartado', A, '2026-11-21', 610_000, 398, { acciones: ['facturar'], pantalla: 'contingencia' })
const NC_VENCIDA = inc('pendiente_vencido', A, '2026-11-24', 280_000, 370, { nota_credito: true })
const NC_RECHAZADA = inc('rechazado', A, '2026-11-27', 450_000, 377, { nota_credito: true })
const DOBLE = inc('doble_comprobante', A, '2026-11-12', 740_000, 379, { pantalla: 'comprobantes', comprobantes: [80, 81] })
const OTRO_CUIT = inc('cuit_distinto', B, '2026-11-13', 390_000, 416, { pantalla: 'comprobantes' })

const NC_LISTA = [
  { comprobante_id: 90, cuit: A, fecha_comprobante: '2026-11-09', numero: '0003-00000012', factura_asociada: '0003-00000431', monto_centavos: 450_000 },
  { comprobante_id: 91, cuit: A, fecha_comprobante: '2026-11-22', numero: '0003-00000013', factura_asociada: '0003-00000502', monto_centavos: 2_150_000 },
]
const dev = (id: number, num: number, fecha: string, c: string, monto: number, dig: number, fact: boolean, nc: number, est: string | null) => ({
  id, venta_id: 1000 + num, venta_numero: num, cuit: c, fecha_hora: fecha, monto_centavos: monto, digital_devuelto_centavos: dig, pago_facturado: fact, notas_credito: nc, nota_credito_estado: est,
})
const DEVOLUCIONES = [
  dev(1, 355, '2026-11-09T13:42:00Z', A, 450_000, 450_000, true, 1, 'con_cae'),
  dev(2, 362, '2026-11-14T14:20:00Z', B, 450_000, 450_000, true, 0, null),
  dev(3, 401, '2026-11-19T20:05:00Z', '', 185_000, 0, false, 0, null),
  dev(4, 370, '2026-11-24T19:48:00Z', A, 280_000, 280_000, true, 1, 'trabada'),
  dev(5, 349, '2026-11-26T12:15:00Z', A, 2_150_000, 2_150_000, true, 1, 'con_cae'),
]
const CUENTAS = [
  { cuenta_id: 1, cuit: A, nombre: 'Mercado Pago Almacén', ultima_consulta_en: '2026-12-16T13:41:00Z', estado_consulta: 'OK' },
  { cuenta_id: 2, cuit: B, nombre: 'Mercado Pago Verdulería', ultima_consulta_en: '2026-12-16T00:03:00Z', estado_consulta: 'SIN_CONEXION' },
  { cuenta_id: 3, cuit: A, nombre: 'Mercado Pago Reparto', ultima_consulta_en: '2026-12-02T11:15:00Z', estado_consulta: 'TOKEN_RECHAZADO' },
  { cuenta_id: 4, cuit: B, nombre: 'Mercado Pago Feria', ultima_consulta_en: '', estado_consulta: '' },
]
const OTRO_MES = [{ cuit: A, pago_id: 5, monto_centavos: 1_300_000, comprobante_id: 95, fecha_comprobante: '2026-12-01' }]

const base = (mes: string, extra: object = {}) => ({
  mes, cuit: '', aclaracion_tope: ACLARACION, cuits: [CUIT_A, CUIT_B], inconsistencias: [], facturado_en_otro_mes: [], notas_credito: [], devoluciones: [], ultima_consulta_cuentas: [], ...extra,
})
const TODOS = base('2026-11', {
  inconsistencias: [COBRO, RECHAZADO, VENCIDO, DEV, OTRO, SIN, DESC, DOBLE, OTRO_CUIT],
  facturado_en_otro_mes: OTRO_MES, notas_credito: NC_LISTA, devoluciones: DEVOLUCIONES, ultima_consulta_cuentas: CUENTAS,
})
const SOLO_A = base('2026-11', {
  cuit: A, cuits: [CUIT_A],
  inconsistencias: [COBRO, OTRO, SIN, DESC, NC_VENCIDA, NC_RECHAZADA], notas_credito: NC_LISTA, devoluciones: DEVOLUCIONES.filter((d) => d.cuit === A), facturado_en_otro_mes: OTRO_MES, ultima_consulta_cuentas: CUENTAS,
})

type Cuerpo = object | 500
type Responder = (cuit: string | null, mes: string) => Cuerpo

/** Parcha la conciliación; todo lo que no sea GET de gestión queda registrado para vigilar escrituras. */
async function preparar(page: Page, responder: Responder): Promise<string[]> {
  const escrituras: string[] = []
  page.on('request', (r) => {
    if (['POST', 'PUT', 'DELETE', 'PATCH'].includes(r.method()) && r.url().includes('/api/fiscal/')) escrituras.push(`${r.method()} ${r.url()}`)
  })
  await page.route('**/api/fiscal/conciliacion?*', (r) => {
    const u = new URL(r.request().url())
    const c = responder(u.searchParams.get('cuit'), u.searchParams.get('mes') ?? '')
    return c === 500
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Falló."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(c) })
  })
  await abrirEmparejada(page)
  return escrituras
}

async function irA(page: Page, hash: string): Promise<void> {
  await page.goto(`/#/conciliacion${hash}`)
  await expect(page.getByRole('heading', { name: 'Conciliación del mes' })).toBeVisible()
}

async function foto(page: Page, nombre: string): Promise<void> {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${nombre}.png`) })
}

const tarjeta = (page: Page, c: string) => page.locator(`[data-testid="tarjeta-cuit"][data-cuit="${c}"]`)
const filas = (page: Page) => page.getByTestId('fila-inconsistencia')

test('Conciliacion: dos CUIT y 9 para revisar', async ({ page }) => {
  const escrituras = await preparar(page, (c) => (c === null ? TODOS : SOLO_A))
  await irA(page, '/2026-11')
  await expect(page.getByTestId('pestana-revisar')).toHaveText('Para revisar · 9')
  await expect(page.getByTestId('pestana-otro-mes')).toHaveText('Facturado en otro mes · 1')
  await expect(page.getByTestId('pestana-nc')).toHaveText('Facturas anuladas · 2')
  await expect(page.getByTestId('pestana-devoluciones')).toHaveText('Devoluciones · 5')
  await expect(page.getByTestId('pestana-cuentas')).toHaveText('Última consulta')
  await expect(page.getByTestId('conciliacion-mes')).toHaveValue('2026-11')
  await expect(tarjeta(page, A).getByTestId('cuit-insignia')).toHaveText('! 5 para revisar')
  await expect(tarjeta(page, B).getByTestId('cuit-insignia')).toHaveText('! 4 para revisar')
  await expect(tarjeta(page, A).getByTestId('cuit-facturado')).toHaveText('$1.284.300')
  await expect(tarjeta(page, A).getByTestId('cuit-nc')).toHaveText('Anuladas −$26.000')
  await expect(tarjeta(page, B).getByTestId('cuit-nc')).toHaveCount(0)
  await expect(tarjeta(page, A).getByTestId('cuit-facturado-c')).toHaveText('$48.500')
  await expect(tarjeta(page, A).getByTestId('cuit-cobrado')).toHaveText('$1.341.800')
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('63 %')
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('$6.420.000 de $10.200.000')
  await expect(page.getByTestId('conciliacion-aclaracion')).toHaveText(`Tope anual. ${ACLARACION}`)
  await expect(page.getByText('Facturado (factura C)').first()).toBeVisible()
  await expect(page.getByText('Pedidas con C')).toHaveCount(0)
  await expect(filas(page).filter({ hasText: 'Factura por otro monto' })).toContainText('Venta 0388 · factura por $9.000')
  await foto(page, 'Conciliacion')
  expect(escrituras).toEqual([])
})

test('ConciliacionCuit: el chip pide &cuit=, se va la columna CUIT y están las dos filas de NC', async ({ page }) => {
  const pedidos: string[] = []
  await preparar(page, (c, mes) => {
    pedidos.push(`${mes}|${c}`)
    return c === null ? TODOS : SOLO_A
  })
  await irA(page, '/2026-11')
  await expect(filas(page)).toHaveCount(9)
  await page.getByTestId('conciliacion-cuits-' + A).click()
  await expect(page).toHaveURL(new RegExp(`#/conciliacion/2026-11/${A}$`))
  await expect(filas(page)).toHaveCount(6)
  expect(pedidos).toContain(`2026-11|${A}`)
  await expect(page.getByRole('columnheader', { name: 'Quién factura' })).toHaveCount(0)
  await expect(filas(page).filter({ hasText: 'Nota de Crédito en trámite hace más de 24 h' })).toContainText('Venta 0370')
  await expect(filas(page).filter({ hasText: 'Nota de Crédito rechazada por ARCA' })).toContainText('Venta 0377')
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(1)
  await foto(page, 'ConciliacionCuit')
  await page.getByTestId('conciliacion-cuits-todos').click()
  await expect(filas(page)).toHaveCount(9)
  await expect(page.getByRole('columnheader', { name: 'Quién factura' })).toHaveCount(1)
})

test('ConciliacionNuevasFilas y ConciliacionNuevasFilasTodos: doble factura y factura de otro CUIT', async ({ page }) => {
  const otroCuitA = { ...OTRO_CUIT, cuit: A, fecha: '2026-11-25' }
  const dev6 = dev(6, 349, '2026-11-27T12:15:00Z', B, 150_000, 150_000, true, 1, 'con_cae')
  await preparar(page, (c) =>
    c === null
      ? base('2026-11', {
          inconsistencias: [COBRO, RECHAZADO, DOBLE, OTRO_CUIT, DEV, OTRO, SIN, DESC, NC_RECHAZADA],
          facturado_en_otro_mes: OTRO_MES, notas_credito: NC_LISTA, devoluciones: [...DEVOLUCIONES, dev6],
        })
      : base('2026-11', {
          cuit: A, cuits: [CUIT_A], inconsistencias: [COBRO, DOBLE, OTRO, SIN, otroCuitA, NC_RECHAZADA],
          facturado_en_otro_mes: OTRO_MES, notas_credito: NC_LISTA, devoluciones: [...DEVOLUCIONES.filter((d) => d.cuit === A), dev6],
        }),
  )
  await irA(page, '/2026-11')
  await expect(filas(page).filter({ hasText: 'Pago con dos facturas' }).getByTestId('accion-revisar')).toContainText('Revisar')
  await expect(filas(page).filter({ hasText: 'Factura de otro CUIT' }).getByTestId('accion-revisar')).toBeVisible()
  await foto(page, 'ConciliacionNuevasFilasTodos')
  await page.getByTestId('conciliacion-cuits-' + A).click()
  await expect(filas(page)).toHaveCount(6)
  await foto(page, 'ConciliacionNuevasFilas')
})

test('ConciliacionBien y ConciliacionVacia: nada para revisar', async ({ page }) => {
  let conMovimientos = true
  await preparar(page, (_c, mes) =>
    mes === '2026-10'
      ? base('2026-10', {
          cuits: [cuit(A, 'Almacén La Esquina', 119_640_000, 820_000, 3_100_000, 116_540_000, tope(5800, 591_600_000)), cuit(B, 'Verdulería La Esquina', 68_890_000, 0, 0, 68_890_000, tope(2700, 275_400_000))],
          ...(conMovimientos ? { notas_credito: [NC_LISTA[0]], devoluciones: DEVOLUCIONES.slice(0, 2) } : {}),
        })
      : base(mes, { cuits: [cuit(A, 'Almacén La Esquina', 0, 0, 0, 0, tope(0, 0)), cuit(B, 'Verdulería La Esquina', 0, 0, 0, 0, tope(0, 0))] }),
  )
  await irA(page, '/2026-10')
  await expect(page.getByTestId('revisar-vacio')).toContainText('Nada para revisar.')
  await expect(page.getByTestId('pestana-revisar')).toHaveText('Para revisar')
  await expect(page.getByTestId('pestana-nc')).toHaveText('Facturas anuladas · 1')
  await expect(page.getByTestId('pestana-devoluciones')).toHaveText('Devoluciones · 2')
  await expect(tarjeta(page, A).getByTestId('cuit-insignia')).toHaveText('✓ Todo bien')
  await expect(tarjeta(page, A).getByTestId('cuit-nc')).toHaveText('Anuladas −$8.200')
  await foto(page, 'ConciliacionBien')
  conMovimientos = false
  await page.reload()
  await expect(page.getByTestId('pestana-nc')).toHaveText('Facturas anuladas')
  await page.getByTestId('pestana-otro-mes').click()
  await expect(page.getByTestId('otro-mes-vacio')).toContainText('Nada facturado en otro mes.')
  await foto(page, 'ConciliacionOtroMesVacio')
  await page.getByTestId('pestana-nc').click()
  await expect(page.getByTestId('nc-vacio')).toContainText('No hubo Notas de Crédito en el mes.')
  await foto(page, 'ConciliacionNCVacia')
  await page.getByTestId('pestana-devoluciones').click()
  await expect(page.getByTestId('devoluciones-vacio')).toContainText('No hubo devoluciones en el mes.')
  await foto(page, 'ConciliacionDevolucionesVacia')
  await page.getByTestId('pestana-cuentas').click()
  await expect(page.getByTestId('cuentas-vacio')).toContainText('Ninguna cuenta mira los cobros recibidos.')
  await foto(page, 'ConciliacionCuentasVacia')
  await page.getByTestId('conciliacion-mes').selectOption('2026-07')
  await expect(page.getByTestId('tarjeta-cuit').first().getByTestId('cuit-facturado')).toHaveText('$0')
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('0 %')
  await page.getByTestId('pestana-revisar').click()
  await expect(page.getByTestId('revisar-vacio')).toBeVisible()
  await foto(page, 'ConciliacionVacia')
})

test('ConciliacionTope y ConciliacionSinTope: 96 %, 84 % y sin tope', async ({ page }) => {
  const c3 = cuit(C, 'Fiambrería La Esquina', 21_570_000, 0, 0, 21_570_000, tope(null, 0))
  const a96 = { ...CUIT_A, tope: tope(9600, 979_200_000, 'roja') }
  const b84 = { ...CUIT_B, tope: tope(8400, 856_800_000, 'amarilla') }
  await preparar(page, () => base('2026-11', { cuits: [a96, b84, c3], inconsistencias: [COBRO, RECHAZADO, VENCIDO, DEV, OTRO] }))
  await irA(page, '/2026-11')
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('! 96 %')
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('$9.792.000 de $10.200.000')
  await expect(tarjeta(page, B).getByTestId('cuit-tope')).toContainText('! 84 %')
  await expect(tarjeta(page, C).getByTestId('cuit-tope')).toContainText('— Sin tope')
  await expect(tarjeta(page, C).getByTestId('cuit-tope')).toContainText('Falta cargar el tope')
  await expect(tarjeta(page, C).getByTestId('cuit-insignia')).toHaveText('✓ Todo bien')
  const barra = tarjeta(page, A).getByRole('img', { name: /del tope anual/ })
  expect((await barra.boundingBox())?.height).toBe(12)
  await foto(page, 'ConciliacionTope')
  // CUIT inactivo con movimientos: sin tope en la respuesta.
  await page.route('**/api/fiscal/conciliacion?*', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(base('2026-11', { cuits: [CUIT_A, { ...CUIT_B, tope: tope(null, 0) }, { ...c3, tope: null }], inconsistencias: [COBRO, RECHAZADO, VENCIDO, DEV, OTRO] })) }),
  )
  await page.reload()
  await expect(tarjeta(page, B).getByTestId('cuit-tope')).toContainText('Falta cargar el tope')
  await expect(tarjeta(page, C).getByTestId('cuit-tope')).toContainText('—')
  await foto(page, 'ConciliacionSinTope')
})

test('ConciliacionOtroMes, ConciliacionNC, ConciliacionDevoluciones y ConciliacionCuentas', async ({ page }) => {
  await preparar(page, () => TODOS)
  await irA(page, '/2026-11')
  await page.getByTestId('pestana-otro-mes').click()
  await expect(page.getByTestId('fila-otro-mes')).toHaveCount(1)
  await expect(page.getByTestId('fila-otro-mes')).toContainText('20-12345678-9')
  await expect(page.getByTestId('fila-otro-mes')).toContainText('$13.000')
  await expect(page.getByTestId('fila-otro-mes')).toContainText('01/12')
  await foto(page, 'ConciliacionOtroMes')

  await page.getByTestId('pestana-nc').click()
  await expect(page.getByTestId('fila-nc')).toHaveCount(2)
  await expect(page.getByTestId('fila-nc').first()).toContainText('− $4.500')
  await expect(page.getByTestId('fila-nc').first()).toContainText('0003-00000012')
  await expect(page.getByTestId('fila-nc').first()).toContainText('0003-00000431')
  await foto(page, 'ConciliacionNC')

  await page.getByTestId('pestana-devoluciones').click()
  const d = page.getByTestId('fila-devolucion')
  await expect(d).toHaveCount(5)
  await expect(d.nth(0).getByTestId('dev-estado')).toHaveText('✓ Con Nota de Crédito')
  await expect(d.nth(0)).toContainText('09/11 10:42')
  await expect(d.nth(0)).toContainText('0355')
  await expect(d.nth(1).getByTestId('dev-estado')).toHaveText('! Sin Nota de Crédito')
  await expect(d.nth(2).getByTestId('dev-estado')).toHaveText('Sin factura')
  await expect(d.nth(2)).toContainText('—')
  await expect(d.nth(3).getByTestId('dev-estado')).toHaveText('! Nota de Crédito trabada')
  await foto(page, 'ConciliacionDevoluciones')

  await page.getByTestId('pestana-cuentas').click()
  const c = page.getByTestId('fila-cuenta')
  await expect(c).toHaveCount(4)
  await expect(c.nth(0).getByTestId('cuenta-estado')).toHaveText('✓ Al día')
  await expect(c.nth(0)).toContainText('16/12 10:41')
  await expect(c.nth(1).getByTestId('cuenta-estado')).toHaveText('! Sin internet')
  await expect(c.nth(2).getByTestId('cuenta-estado')).toHaveText('✕ Hay que reconectarla')
  await expect(c.nth(3).getByTestId('cuenta-estado')).toHaveText('Todavía no consultó')
  await foto(page, 'ConciliacionCuentas')
})

test('ConciliacionNCEnTramite: la NC de menos de 24 h', async ({ page }) => {
  const devs = [
    dev(1, 455, '2026-12-03T13:42:00Z', A, 450_000, 450_000, true, 1, 'con_cae'),
    dev(2, 471, '2026-12-09T20:05:00Z', '', 185_000, 0, false, 0, null),
    dev(3, 480, '2026-12-12T19:48:00Z', A, 280_000, 280_000, true, 1, 'trabada'),
    dev(4, 502, '2026-12-17T12:15:00Z', B, 2_150_000, 2_150_000, true, 1, 'en_tramite'),
  ]
  await preparar(page, (_c, mes) => base(mes, { devoluciones: devs, inconsistencias: [NC_VENCIDA] }))
  await irA(page, '/2026-12')
  await page.getByTestId('pestana-devoluciones').click()
  await expect(page.getByTestId('fila-devolucion').nth(3).getByTestId('dev-estado')).toHaveText('… Nota de Crédito en trámite')
  await foto(page, 'ConciliacionNCEnTramite')
})

test('ConciliacionError: con 500 se ve el aviso y Reintentar muestra las tarjetas', async ({ page }) => {
  let fallar = true
  await preparar(page, () => (fallar ? 500 : TODOS))
  await irA(page, '/2026-11')
  await expect(page.getByTestId('conciliacion-error')).toContainText('No se pudo cargar la conciliación.')
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(0)
  await expect(page.getByTestId('boton-paquete')).toBeDisabled()
  await foto(page, 'ConciliacionError')
  fallar = false
  await page.getByTestId('conciliacion-reintentar').click()
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(2)
  await expect(page.getByTestId('conciliacion-error')).toHaveCount(0)
})

test('ConciliacionMesInvalido: el 400 real del backend', async ({ page }) => {
  await abrirEmparejada(page)
  await irA(page, '/2026-13')
  await expect(page.getByTestId('conciliacion-aviso')).toContainText('Elegí un mes con la forma AAAA-MM (por ejemplo 2026-11).')
  await expect(page.getByTestId('conciliacion-mes')).toHaveAttribute('aria-invalid', 'true')
  await expect(page.getByTestId('conciliacion-mes')).toContainText('Elegí un mes')
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(0)
  await expect(page.getByTestId('boton-paquete')).toBeDisabled()
  await foto(page, 'ConciliacionMesInvalido')
})

test('ConciliacionDescargando, ConciliacionDescargado y ConciliacionErrorDescarga: el paquete', async ({ page }) => {
  await preparar(page, () => TODOS)
  let modo: 'demora' | 'ok' | 500 = 'demora'
  await page.route('**/api/fiscal/exportacion/paquete?*', async (r) => {
    if (modo === 500) return r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Falló."}}' })
    if (modo === 'demora') await new Promise((ok) => setTimeout(ok, 1500))
    return r.fulfill({ status: 200, contentType: 'application/zip', headers: { 'Content-Disposition': 'attachment; filename="paquete-contador-2026-11.zip"' }, body: 'PK' })
  })
  await irA(page, '/2026-11')
  await expect(page.getByTestId('boton-paquete')).toHaveText('Descargar paquete del mes')
  const bajada = page.waitForEvent('download')
  await page.getByTestId('boton-paquete').click()
  await expect(page.getByTestId('boton-paquete')).toHaveText('Descargando…')
  await expect(page.getByTestId('boton-paquete')).toBeDisabled()
  await foto(page, 'ConciliacionDescargando')
  const d = await bajada
  expect(d.suggestedFilename()).toBe('paquete-contador-2026-11.zip')
  await expect(page.getByTestId('boton-paquete')).toHaveText('✓ Descargado')
  await foto(page, 'ConciliacionDescargado')

  await page.reload()
  modo = 500
  await expect(page.getByTestId('boton-paquete')).toBeEnabled()
  await page.getByTestId('boton-paquete').click()
  await expect(page.getByTestId('conciliacion-aviso')).toContainText('No se pudo descargar el paquete.')
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(2)
  await foto(page, 'ConciliacionErrorDescarga')
})

test('CP-68: exactamente 5 filas, cada una con su acción, y la pantalla no escribe nada', async ({ page }) => {
  const cp68 = JSON.parse(readFileSync(join(process.cwd(), 'src/lib/fixtures/conciliacionCP68.json'), 'utf8')) as object
  const escrituras = await preparar(page, () => cp68)
  await irA(page, '/2026-11')
  await expect(filas(page)).toHaveCount(5)
  await expect(filas(page).locator('[data-testid^="accion-"]')).toHaveCount(6) // el cobro trae dos
  for (const f of await filas(page).all()) await expect(f.locator('[data-testid^="accion-"]').first()).toBeVisible()
  await expect(filas(page).filter({ hasText: 'Pago facturado' })).toHaveCount(0)
  await page.getByTestId('pestana-devoluciones').click()
  await page.getByTestId('pestana-cuentas').click()
  await expect(page.getByTestId('cuit-csv').first()).toBeVisible()
  expect(escrituras).toEqual([])
})

test('HU-12: el cobro de $5.000 y el de $8.000, y «Facturar ›» solo navega', async ({ page }) => {
  const cuitB = cuit(B, 'Verdulería La Esquina', 1_300_000, 0, 0, 2_600_000, tope(300, 3_000_000))
  const pedidos: string[] = []
  const escrituras = await preparar(page, () =>
    base('2026-11', {
      cuits: [cuitB],
      inconsistencias: [
        inc('rechazado', B, '2026-11-05', 800_000, 391, { pantalla: 'contingencia' }),
        inc('cobro_sin_factura', B, '2026-11-08', 500_000, null, { acciones: ['facturar', 'marcar_no_es_venta'], pantalla: 'cobros_recibidos', cobro_recibido_id: 23 }),
      ],
    }),
  )
  page.on('request', (r) => pedidos.push(`${r.method()} ${new URL(r.url()).pathname}`))
  await irA(page, '/2026-11')
  await expect(filas(page)).toHaveCount(2)
  await expect(filas(page).filter({ hasText: '$8.000' }).getByTestId('accion-revisar')).toBeVisible()
  const cobro = filas(page).filter({ hasText: '$5.000' })
  await expect(cobro.getByTestId('accion-facturar')).toBeVisible()
  await expect(cobro.getByTestId('accion-marcar_no_es_venta')).toHaveText(/No es venta/)
  await expect(tarjeta(page, B).getByTestId('cuit-facturado')).toHaveText('$13.000')
  await expect(tarjeta(page, B).getByTestId('cuit-cobrado')).toHaveText('$26.000')
  await cobro.getByTestId('accion-facturar').click()
  await expect(page).toHaveURL(/#\/cobros-recibidos\/23$/)
  expect(escrituras).toEqual([])
  expect(pedidos.filter((p) => p.startsWith('POST') || p.startsWith('PUT') || p.startsWith('DELETE'))).toEqual([])
  // La pantalla no pide nada fuera de /api/fiscal/conciliacion y de los GET del marco.
  expect(pedidos.filter((p) => p.includes('/api/') && !p.startsWith('GET'))).toEqual([])
})

test('Plegado: con 4 CUIT las tarjetas se pliegan, una se despliega y con un CUIT elegido no', async ({ page }) => {
  const cuits = [CUIT_A, CUIT_B, cuit(C, 'Fiambrería La Esquina', 21_570_000, 0, 0, 21_570_000, tope(8400, 856_800_000, 'amarilla')), cuit(D, 'Reparto La Esquina', 9_640_000, 0, 0, 9_640_000, tope(null, 0))]
  await preparar(page, (c) => (c === null ? base('2026-11', { cuits, inconsistencias: [COBRO, RECHAZADO, VENCIDO, DEV, OTRO, SIN, DESC, DOBLE, OTRO_CUIT] }) : base('2026-11', { cuit: A, cuits: [CUIT_A], inconsistencias: [COBRO] })))
  await irA(page, '/2026-11')
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(4)
  await expect(page.getByTestId('tarjeta-cuit').first()).toHaveAttribute('data-plegada', 'plegada')
  await expect(page.getByTestId('cuit-csv')).toHaveCount(0)
  await foto(page, 'ConciliacionPlegada')
  await tarjeta(page, A).getByTestId('tarjeta-cuit-plegar').click()
  await expect(tarjeta(page, A)).toHaveAttribute('data-plegada', 'abierta')
  await expect(tarjeta(page, A).getByTestId('cuit-csv')).toBeVisible()
  await expect(tarjeta(page, A).getByTestId('cuit-tope')).toContainText('$6.420.000 de $10.200.000')
  await expect(tarjeta(page, B).getByTestId('cuit-csv')).toHaveCount(0)
  await foto(page, 'ConciliacionPlegadaAbierta')
  await page.getByTestId('conciliacion-cuits-' + A).click()
  await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(1)
  await expect(page.getByTestId('tarjeta-cuit')).not.toHaveAttribute('data-plegada', /.+/)
  await expect(page.getByTestId('cuit-csv')).toBeVisible()
})
