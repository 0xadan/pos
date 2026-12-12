// T-PC3-06: factura impresa y entrega desde Alt+T. RF-55 RN-13 RN-04 11.1 ADR 0028 CP-23 @PC-3.
// Backend con POS_ARCA=falso, POS_MP=falso y POS_IMPRESORA=falso (servidor.sh): ni ARCA ni la impresora reales.
//
// Contrato de pantalla (ModalConsultarVentas + ComprobantesVenta.svelte):
//   - En el detalle de una venta con comprobantes: [data-testid="comprobantes-venta"], una fila
//     [data-testid="comprobante-{id}"] con [data-testid="estado-{id}"] ("Autorizada") y [data-testid="entrega-{id}"]
//     ("Entregada: Impresa|Abierta en WhatsApp|No la quiso|—").
//   - Botones: btn-imprimir-factura-{id} "Imprimir factura", btn-whatsapp-factura-{id} (enlace "Enviar por WhatsApp" o,
//     sin teléfono válido, botón deshabilitado "Sin teléfono"), btn-no-la-quiere-{id} "No la quiere".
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
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
} from './ayudas'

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

// RF-55 RN-13 RN-04 11.1: la venta por transferencia imprime ticket + Factura C (con QR) y deja la entrega IMPRESO;
// desde Alt+T se reimprime la factura, se ofrece WhatsApp (sin teléfono, deshabilitado; con teléfono, enlace wa.me que
// registra DIGITAL) y "No la quiere" registra RECHAZADO. Todo con botones (ADR 0028).
test('factura: ticket + Factura C impresos y entrega desde Alt+T (imprimir, WhatsApp y no la quiere)', async ({ page, context }) => {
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

  // ARCA falso da el CAE; la impresora recibe el ticket y la factura (un solo trabajo) y la entrega queda IMPRESO.
  await expect.poll(() => ultimoComprobante()?.cae ?? null, { timeout: 20_000 }).not.toBeNull()
  const fila = ultimoComprobante()!
  expect(fila.id).toBeGreaterThan(antes)
  await expect
    .poll(() => conLatin1(leerImpresoraFalsa().subarray(desdeBytes), 'FACTURA C'), { timeout: 20_000 })
    .toBe(true)
  const impreso = leerImpresoraFalsa().subarray(desdeBytes)
  expect(conLatin1(impreso, 'Documento no v')).toBe(true) // el ticket de siempre sale primero
  expect(impreso.indexOf(Buffer.from('Documento no v', 'latin1'))).toBeLessThan(impreso.indexOf(Buffer.from('FACTURA C', 'latin1')))
  expect(impreso.includes(Buffer.from([0x1b, 0x70]))).toBe(false) // transferencia: sin pulso del cajón
  expect(impreso.includes(Buffer.from([0x1d, 0x28, 0x6b]))).toBe(true) // QR nativo GS ( k
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 20_000 }).toBe('IMPRESO')

  // Alt+T → la venta → detalle con la factura.
  await page.waitForTimeout(300)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await modal.getByLabel('Buscar Nº de ticket').fill(String(fila.numero_ticket))
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await modal.getByTestId('venta-fila').first().click()
  const lista = modal.getByTestId('comprobantes-venta')
  await expect(lista).toBeVisible()
  const id = fila.id
  await expect(modal.getByTestId(`estado-${id}`)).toHaveText('Autorizada')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('Impresa')

  // Imprimir factura: reimprime solo la factura (sin ticket) y no cambia IMPRESO.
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
  expect(ultimoComprobante()?.entrega).toBe('IMPRESO')

  // WhatsApp sin teléfono: deshabilitado, "Sin teléfono". Tipeado el número, es un enlace wa.me.
  const wa = modal.getByTestId(`btn-whatsapp-factura-${id}`)
  await expect(wa).toBeDisabled()
  await expect(wa).toHaveText('Sin teléfono')
  await modal.getByLabel('Teléfono').fill('11 5555-1234')
  await expect(wa).toBeEnabled()
  await expect(wa).toHaveText('Enviar por WhatsApp')
  const href = (await wa.getAttribute('href')) ?? ''
  expect(href.startsWith('https://wa.me/5491155551234?text=')).toBe(true)
  expect(decodeURIComponent(href)).toContain('https://www.afip.gob.ar/fe/qr/?p=') // el enlace del QR de ARCA

  // Nunca sale a la red real: wa.me se atiende acá. El clic abre la pestaña y registra DIGITAL.
  await context.route('https://wa.me/**', (route) => route.fulfill({ status: 200, contentType: 'text/html', body: 'ok' }))
  const [pestania] = await Promise.all([context.waitForEvent('page'), wa.click()])
  await pestania.close()
  await expect.poll(() => ultimoComprobante()?.entrega ?? null, { timeout: 10_000 }).toBe('DIGITAL')
  await expect(modal.getByTestId(`entrega-${id}`)).toContainText('Abierta en WhatsApp')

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
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }], imprimir: false }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  await page.waitForTimeout(300)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await modal.getByTestId('venta-fila').first().click()
  await expect(modal.getByTestId('venta-detalle')).toBeVisible()
  await expect(modal.locator('[data-testid^="btn-imprimir-factura-"]')).toHaveCount(0)
})

// Revisión ronda 1 (caja 1): si falla la carga de facturas, aviso claro con Reintentar (no sección vacía).
test('factura: si falla la carga de facturas avisa y deja reintentar', async ({ page }) => {
  await asegurarProducto(page, { nombre: 'Aceite Factura Impresa', precioCentavos: 495_000, codigos: [{ codigo: EAN }] })
  await escanearConLector(page, EAN)
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }], imprimir: false }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  await page.waitForTimeout(300)
  await page.route('**/api/fiscal/comprobantes?venta_id=*', (r) => r.abort())
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await modal.getByTestId('venta-fila').first().click()
  await expect(modal.getByTestId('error-facturas')).toContainText('No pudimos traer las facturas')
  await expect(modal.getByTestId('sin-comprobantes')).toHaveCount(0)
  await page.unroute('**/api/fiscal/comprobantes?venta_id=*')
  await modal.getByTestId('btn-reintentar-facturas').click()
  await expect(modal.getByTestId('error-facturas')).toHaveCount(0)
})
