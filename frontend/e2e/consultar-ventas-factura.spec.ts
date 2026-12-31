// T-PC3-06: factura impresa y entrega desde Alt+T. RF-55 RN-13 RN-04 11.1 ADR 0028 CP-23 @PC-3.
// Backend con POS_ARCA=falso, POS_MP=falso y POS_IMPRESORA=falso (servidor.sh): ni ARCA ni la impresora reales.
//
// Contrato de pantalla (ModalConsultarVentas + ComprobantesVenta.svelte):
//   - En el detalle de una venta con comprobantes: [data-testid="comprobantes-venta"], una fila
//     [data-testid="comprobante-{id}"] con [data-testid="estado-{id}"] ("Facturada") y [data-testid="entrega-{id}"]
//     ("Entregada: Impresa|Entregada en digital|No la quiso|—").
//   - Botones: btn-imprimir-factura-{id} "Imprimir", btn-whatsapp-factura-{id} «Mandar por WhatsApp» (enlace o, sin
//     teléfono válido, botón que pide el teléfono), btn-qr-factura-{id} «Mostrar el QR», btn-no-la-quiere-{id}.
//   - Campo opcional getByLabel('Teléfono') en el detalle, precargado con el del cliente de la venta.
//   - Imprimir factura: POST /api/ventas/{id}/comprobantes/{cid}/imprimir; WhatsApp: abre wa.me y registra DIGITAL;
//     No la quiere: PUT /api/fiscal/comprobantes/{cid}/entrega {entrega:'RECHAZADO'}.
// Los comprobantes se leen de la base temporal (solo lectura): <POS_E2E_TMP>/pos-e2e-datos/pos.db.
import { DatabaseSync } from 'node:sqlite'
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  filaUltimo,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
} from './ayudas'
import { buscarVenta } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const EAN = '7798001023181'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface FilaComprobante {
  id: number
  venta_id: number
  numero_ticket: number
  cae: string | null
  entrega: string | null
  estado: string
}

function ultimoComprobante(): FilaComprobante | undefined {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  const base = new DatabaseSync(join(tmp, 'pos-e2e-datos', 'pos.db'), { readOnly: true })
  try {
    return base
      .prepare(
        `SELECT c.id, c.venta_id, v.numero_ticket, c.cae, c.entrega, c.estado FROM comprobante_fiscal c
         JOIN venta v ON v.id = c.venta_id WHERE c.tipo_cbte = 11 ORDER BY c.id DESC LIMIT 1`,
      )
      .get() as unknown as FilaComprobante | undefined
  } finally {
    base.close()
  }
}

async function prepararFiscal(page: Page): Promise<number> {
  const g = await page.request.put(
    `/api/fiscal/cuits/${CUIT}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(g.status(), await g.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Factura impresa ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

const conLatin1 = (b: Buffer, s: string) => b.includes(Buffer.from(s, 'latin1'))

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// RF-55 RN-13 RN-04 11.1: la venta pagada entera por transferencia imprime un solo papel, la Factura C con los productos y el QR, y deja la entrega IMPRESO;
// desde Alt+T se reimprime la factura, se ofrece WhatsApp (sin teléfono, deshabilitado; con teléfono, enlace wa.me que
// registra DIGITAL) y "No la quiere" registra RECHAZADO. Todo con botones (ADR 0028).
test('factura: un solo papel con los productos y entrega desde Alt+T (imprimir, WhatsApp y no la quiere)', async ({ page, context }) => {
  const cuenta = await prepararFiscal(page)
  await asegurarProducto(page, { nombre: 'Aceite Factura Impresa', precioCentavos: 495_000, codigos: [{ codigo: EAN }] })
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.950')

  const antes = ultimoComprobante()?.id ?? 0
  const desdeBytes = leerImpresoraFalsa().length
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: 495_000, cuenta_cobro_id: cuenta }], imprimir: true }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)

  // ARCA falso da el CAE; la impresora recibe un solo papel y la entrega queda IMPRESO.
  // El worker crea el comprobante después del cobro: hasta entonces el último es el de antes (con su CAE).
  // Se espera el CAE de un comprobante nuevo, no el del último que haya.
  const caeNuevo = () => {
    const f = ultimoComprobante()
    return f && f.id > antes ? f.cae : null
  }
  await expect.poll(caeNuevo, { timeout: 20_000 }).not.toBeNull()
  const fila = ultimoComprobante()!
  expect(fila.id).toBeGreaterThan(antes)
  await expect
    .poll(() => conLatin1(leerImpresoraFalsa().subarray(desdeBytes), 'FACTURA C'), { timeout: 20_000 })
    .toBe(true)
  const impreso = leerImpresoraFalsa().subarray(desdeBytes)
  expect(conLatin1(impreso, 'Documento no v')).toBe(false) // la factura reemplaza al ticket
  expect(conLatin1(impreso, 'Aceite Factura Impresa')).toBe(true)
  expect(conLatin1(impreso, 'REIMPRESI')).toBe(false)
  expect(impreso.includes(Buffer.from([0x1b, 0x70]))).toBe(false) // transferencia: sin pulso del cajón
  expect(impreso.includes(Buffer.from([0x1d, 0x28, 0x6b]))).toBe(true) // QR nativo GS ( k
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 20_000 }).toBe('IMPRESO')

  // Alt+T → la venta → detalle con la factura.
  await page.waitForTimeout(300)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, String(fila.numero_ticket))
  await modal.locator(`[data-testid="venta-fila"][data-numero="${fila.numero_ticket}"]`).click()
  const lista = modal.getByTestId('comprobantes-venta')
  await expect(lista).toBeVisible()
  const id = fila.id
  await expect(modal.getByTestId(`estado-${id}`)).toHaveText('Facturada')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('Impresa')

  // Imprimir factura: ya estaba impresa, sale el mismo papel con «REIMPRESIÓN» y no cambia IMPRESO.
  const antesImp = leerImpresoraFalsa().length
  const posts: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().includes('/comprobantes/')) posts.push(new URL(r.url()).pathname)
  })
  await modal.getByTestId(`btn-imprimir-factura-${id}`).click()
  await expect.poll(() => posts).toEqual([`/api/ventas/${fila.venta_id}/comprobantes/${id}/imprimir`])
  await expect
    .poll(() => conLatin1(leerImpresoraFalsa().subarray(antesImp), 'FACTURA C'), { timeout: 20_000 })
    .toBe(true)
  expect(conLatin1(leerImpresoraFalsa().subarray(antesImp), 'Documento no v')).toBe(false)
  expect(conLatin1(leerImpresoraFalsa().subarray(antesImp), 'REIMPRESI')).toBe(true)
  expect(ultimoComprobante()?.entrega).toBe('IMPRESO')

  // WhatsApp sin teléfono: el botón pide el número. Tipeado, es un enlace wa.me.
  const wa = modal.getByTestId(`btn-whatsapp-factura-${id}`)
  await wa.click()
  await expect(modal.getByLabel('Teléfono')).toBeFocused()
  await modal.getByLabel('Teléfono').fill('11 5555-1234')
  await expect(wa).toHaveAttribute('href', /^https:\/\/wa\.me\//)
  const href = (await wa.getAttribute('href')) ?? ''
  expect(href.startsWith('https://wa.me/5491155551234?text=')).toBe(true)
  expect(decodeURIComponent(href)).toContain('https://www.arca.gob.ar/fe/qr/?p=') // el enlace del QR de ARCA

  // Nunca sale a la red real: wa.me se atiende acá. El clic abre la pestaña y registra DIGITAL.
  await context.route('https://wa.me/**', (route) => route.fulfill({ status: 200, contentType: 'text/html', body: 'ok' }))
  // En la ventana de la caja, si el navegador no se abrió: avisa y no la anota entregada (I34).
  await page.evaluate(() => Object.assign(window, { POS_VENTANA: true }))
  const [noAbierta] = await Promise.all([context.waitForEvent('page'), wa.click()])
  await noAbierta.close()
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('pos:enlace', { detail: { abierto: false } })))
  await expect(page.getByTestId('aviso-enlace')).toContainText('No se pudo abrir el enlace.')
  await page.waitForTimeout(500)
  expect(ultimoComprobante()?.entrega).toBe('IMPRESO')
  await page.getByTestId('aviso-enlace').getByRole('button', { name: 'Cerrar aviso' }).click()
  await page.evaluate(() => Object.assign(window, { POS_VENTANA: false }))
  const [pestania] = await Promise.all([context.waitForEvent('page'), wa.click()])
  await pestania.close()
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 10_000 }).toBe('DIGITAL')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('Entregada en digital')

  // "No la quiere" → RECHAZADO (el cliente no quiso la factura).
  await modal.getByTestId(`btn-no-la-quiere-${id}`).click()
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 10_000 }).toBe('RECHAZADO')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('No la quiso')

  // El botón explícito "Imprimir factura" sí sobrescribe (acción deliberada).
  await modal.getByTestId(`btn-imprimir-factura-${id}`).click()
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 20_000 }).toBe('IMPRESO')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('Impresa')
})

// RF-55 RN-13 dec. 9: una venta sin comprobantes (efectivo) no muestra botones de factura en Alt+T.
test('factura: una venta en efectivo no tiene facturas ni botones en Alt+T', async ({ page }) => {
  await asegurarProducto(page, { nombre: 'Aceite Factura Impresa', precioCentavos: 495_000, codigos: [{ codigo: EAN }] })
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }], imprimir: false }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  await page.waitForTimeout(300)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, '')
  await modal.getByTestId('venta-fila').first().click()
  await expect(modal.getByTestId('venta-detalle')).toBeVisible()
  await expect(modal.locator('[data-testid^="btn-imprimir-factura-"]')).toHaveCount(0)
})

// Revisión ronda 1 (caja 1): si falla la carga de facturas, aviso claro con Reintentar (no sección vacía).
test('factura: si falla la carga de facturas avisa y deja reintentar', async ({ page }) => {
  await asegurarProducto(page, { nombre: 'Aceite Factura Impresa', precioCentavos: 495_000, codigos: [{ codigo: EAN }] })
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }], imprimir: false }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  await page.waitForTimeout(300)
  await page.route('**/api/fiscal/comprobantes?venta_id=*', (r) => r.abort())
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, '')
  await modal.getByTestId('venta-fila').first().click()
  await expect(modal.getByTestId('error-facturas')).toContainText('No pudimos traer las facturas')
  await expect(modal.getByTestId('sin-comprobantes')).toHaveCount(0)
  await page.unroute('**/api/fiscal/comprobantes?venta_id=*')
  await modal.getByTestId('btn-reintentar-facturas').click()
  await expect(modal.getByTestId('error-facturas')).toHaveCount(0)
})

// Revisión de pruebas r2 (importante 3) y de caja r2: carreras del modal Alt+T con respuestas demoradas.
// RF-55 RN-13. Las facturas se simulan con page.route (comprobante con CAE para cada venta); lo demás es real.
const falsoComprobante = (ventaId: number) => ({
  id: 9000 + ventaId, tipo_cbte: 11, punto_venta: 3, numero: 100 + ventaId, fecha_cbte: '2026-12-05', monto_centavos: 495_000,
  estado: 'FacturadaCAE', cae: '70123456789012', cae_vto: '2026-12-15', entrega: null, cuit: CUIT,
  razon_social: 'Comercio de prueba', url_qr: 'https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9',
})

async function dosVentasEnEfectivo(page: Page): Promise<void> {
  await asegurarProducto(page, { nombre: 'Aceite Factura Impresa', precioCentavos: 495_000, codigos: [{ codigo: EAN }] })
  for (let i = 0; i < 2; i++) {
    await escanearConLector(page, EAN)
    await expect(filaUltimo(page)).toBeVisible()
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }], imprimir: false }),
    )
    expect(cobro.status(), await cobro.text()).toBe(200)
    await page.waitForTimeout(200)
  }
}

test('factura: la lista de una venta vieja que llega tarde se descarta y al cambiar de venta se limpia', async ({ page }) => {
  await dosVentasEnEfectivo(page)
  const pedidas: number[] = []
  let soltar: () => void = () => {}
  const puerta = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/fiscal/comprobantes?venta_id=*', async (r) => {
    const id = Number(new URL(r.request().url()).searchParams.get('venta_id'))
    pedidas.push(id)
    if (pedidas.length === 1) await puerta // la primera venta pedida responde última
    await r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify([falsoComprobante(id)]) })
  })
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, '')
  const filas = modal.getByTestId('venta-fila')
  await expect(filas.nth(1)).toBeVisible()
  await filas.nth(0).click() // A: la lista queda demorada
  await expect.poll(() => pedidas.length).toBe(1)
  const a = pedidas[0]
  await filas.nth(1).click() // B: responde enseguida
  await expect.poll(() => pedidas.length).toBe(2)
  const b = pedidas[1]
  expect(b).not.toBe(a)
  await expect(modal.getByTestId(`comprobante-${9000 + b}`)).toBeVisible()
  // La respuesta vieja llega ahora: no pisa a la de B.
  soltar()
  await page.waitForTimeout(500)
  await expect(modal.getByTestId(`comprobante-${9000 + a}`)).toHaveCount(0)
  await expect(modal.getByTestId(`comprobante-${9000 + b}`)).toBeVisible()

  // Cambiar de venta limpia comprobantes y teléfono: A responde enseguida, el teléfono tipeado en B no se arrastra.
  await modal.getByTestId(`btn-whatsapp-factura-${9000 + b}`).click()
  await modal.getByLabel('Teléfono').fill('11 5555-1234')
  await filas.nth(0).click()
  await expect(modal.getByTestId(`comprobante-${9000 + a}`)).toBeVisible()
  await expect(modal.getByLabel('Teléfono')).toHaveCount(0)
  await expect(modal.getByTestId(`comprobante-${9000 + b}`)).toHaveCount(0)
})

test('factura: "No la quiere" no se duplica, no cambia de venta en vuelo y Imprimir no repite el temporizador', async ({ page }) => {
  await dosVentasEnEfectivo(page)
  const listas: number[] = []
  const puts: string[] = []
  const detalles: string[] = []
  let soltar: () => void = () => {}
  const puerta = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/fiscal/comprobantes?venta_id=*', async (r) => {
    const id = Number(new URL(r.request().url()).searchParams.get('venta_id'))
    listas.push(id)
    await r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify([falsoComprobante(id)]) })
  })
  await page.route('**/api/fiscal/comprobantes/*/entrega', async (r) => {
    puts.push(r.request().url())
    await puerta
    await r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ...falsoComprobante(1), entrega: 'RECHAZADO' }) })
  })
  page.on('request', (r) => {
    if (/\/api\/ventas\/\d+$/.test(new URL(r.url()).pathname)) detalles.push(new URL(r.url()).pathname)
  })
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, '')
  const filas = modal.getByTestId('venta-fila')
  await expect(filas.nth(1)).toBeVisible()
  await filas.nth(0).click()
  await expect.poll(() => listas.length).toBe(1)
  const a = listas[0]
  const noQuiere = modal.getByTestId(`btn-no-la-quiere-${9000 + a}`)
  await expect(noQuiere).toBeEnabled()
  await noQuiere.click()
  await expect(noQuiere).toBeDisabled() // ocupado: no admite un segundo clic
  await noQuiere.click({ force: true })
  await modal.getByTestId(`btn-imprimir-factura-${9000 + a}`).click({ force: true })
  // Con la entrega en vuelo no se cambia de venta.
  const detallesAntes = detalles.length
  await filas.nth(1).click()
  await page.waitForTimeout(300)
  expect(detalles.length).toBe(detallesAntes)
  expect(puts).toHaveLength(1)
  soltar()
  await expect.poll(() => listas.length).toBe(2) // recarga de la misma venta tras la entrega
  expect(listas[1]).toBe(a)
  expect(puts).toHaveLength(1)

  // Imprimir dos veces seguidas: un solo temporizador (una sola recarga a los 1,5 s).
  await page.route('**/api/ventas/*/comprobantes/*/imprimir', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ numero_ticket: 77 }) }),
  )
  const base = listas.length
  const imprimir = modal.getByTestId(`btn-imprimir-factura-${9000 + a}`)
  await imprimir.click()
  await expect(modal.getByText('Factura del ticket Nº 77 enviada a imprimir.')).toBeVisible()
  await imprimir.click()
  await page.waitForTimeout(2500)
  expect(listas.length - base).toBe(1)

  // Cambiar de venta antes de que dispare el temporizador lo cancela: no hay recarga de A.
  await imprimir.click()
  await expect(modal.getByText('Factura del ticket Nº 77 enviada a imprimir.')).toBeVisible()
  const antesCambio = listas.length
  await filas.nth(1).click()
  await page.waitForTimeout(2500)
  expect(listas.slice(antesCambio).includes(a)).toBe(false)
})
