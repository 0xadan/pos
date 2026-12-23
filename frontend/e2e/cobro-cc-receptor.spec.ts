// RN-09 RN-11 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12): receptor en el cobro de cuenta (Alt+W) con medio digital en modo Manual.
// Tope por defecto de config/features.json: $10.000.000 (1.000.000.000 centavos), «igual o superior».
//
// Contrato de pantalla que asume la spec (ModalCobroCC.svelte, mismo bloque que ModalCobro):
//   - Medio digital + monto cuyo facturable alcanza el tope: aparece data-testid="bloque-receptor" (obligatorio) con
//     segmentado «Tipo de documento» (DNI / CUIT / CUIL), «Número de documento» y «¿Cómo factura él?» (Consumidor final por defecto); el botón «Cobrar $X» queda
//     deshabilitado hasta que el documento valide; sin tocar nada más el cobro sale.
//   - Bajo el tope, o en efectivo, el bloque no existe (count 0) y el cobro sale como hoy (CP-47: 99/0/5).
//   - Precarga: si cliente.doc_nro valida como DNI, CUIT o CUIL, el campo viene lleno; si no, vacío.
//   - Respaldo offline: si el backend responde 400 falta_receptor el modal abre el bloque obligatorio y reenvía.
import { DatabaseSync } from 'node:sqlite'
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste, LABEL_PAGA_AHORA, NOMBRE_COBRAR_CC, elegirClienteCC, elegirCuentaCC, elegirMedioCC,} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const TOPE = 1_000_000_000

interface Comprobante {
  venta_id: number | null
  pago_id: number | null
  monto_centavos: number
  doc_tipo: number
  doc_nro: string
  condicion_iva_receptor: number
}

function comprobantes(): Comprobante[] {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  const base = new DatabaseSync(join(tmp, 'pos-e2e-datos', 'pos.db'), { readOnly: true })
  try {
    return base
      .prepare(
        `SELECT venta_id, pago_id, monto_centavos, doc_tipo, doc_nro, condicion_iva_receptor
         FROM comprobante_fiscal WHERE tipo_cbte = 11 AND pago_id IS NOT NULL AND venta_id IS NULL ORDER BY id`,
      )
      .all() as unknown as Comprobante[]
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
      cuit: CUIT, tipo: 'MANUAL', nombre: `Receptor CC ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

/** Cliente con un cargo en fiado del monto dado (centavos) y su cuenta de cobro. */
async function clienteConDeuda(page: Page, totalCentavos: number, docNro?: string): Promise<{ id: number; cuenta: number }> {
  const cuenta = await prepararFiscal(page)
  const alta = await page.request.post(
    '/api/clientes',
    con({ nombre: `Juan Receptor ${Date.now()}`, limite_centavos: 2_000_000_000, ...(docNro ? { doc_nro: docNro } : {}) }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const cliente = ((await alta.json()) as { cliente: { id: number } }).cliente
  const codigo = `77980${String(totalCentavos / 100).padStart(8, '0')}`
  await asegurarProducto(page, { nombre: `Fiado receptor ${totalCentavos}`, precioCentavos: totalCentavos, codigos: [{ codigo }] })
  await escanearConLector(page, codigo)
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: cliente.id }))).status()).toBe(200)
  const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: totalCentavos }], imprimir: false }))
  expect(f.status(), await f.text()).toBe(200)
  return { id: cliente.id, cuenta }
}

async function abrirCobroQR(page: Page, cli: { id: number; cuenta: number }, monto: string) {
  await page.keyboard.press('Alt+w')
  const dialogo = page.getByTestId('ventana-cobro-cc')
  await expect(dialogo).toBeVisible()
  await elegirClienteCC(dialogo, cli.id)
  await elegirMedioCC(dialogo, 'QR')
  await elegirCuentaCC(dialogo, cli.cuenta)
  await dialogo.getByLabel(LABEL_PAGA_AHORA).fill(monto)
  return dialogo
}

test.beforeEach(async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// RN-09 CP-08: facturable igual al tope ($10.000.000) por QR Manual: pide documento (obligatorio) y el comprobante lo lleva.
test('cobro-cc-receptor: QR sobre el tope pide DNI y la factura sale con el receptor', async ({ page }) => {
  test.setTimeout(90_000)
  const cli = await clienteConDeuda(page, TOPE)
  const antes = comprobantes().length
  const dialogo = await abrirCobroQR(page, cli, '10000000')
  const bloque = dialogo.getByTestId('bloque-receptor')
  await expect(bloque).toBeVisible()
  const cobrar = dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC })
  await expect(cobrar).toBeDisabled()
  // Por defecto, documento DNI y condición Consumidor Final.
  await expect(bloque.getByRole('radio', { name: 'DNI' })).toHaveAttribute('aria-checked', 'true')
  await expect(bloque.getByTestId('receptor-condicion')).toContainText(/consumidor final/i)

  await bloque.getByRole('radio', { name: 'DNI' }).click()
  await bloque.getByLabel('Número de documento').fill('123')
  await expect(cobrar).toBeDisabled()
  await expect(bloque.getByRole('alert')).toBeVisible()

  await bloque.getByLabel('Número de documento').fill('30123456')
  await expect(cobrar).toBeEnabled()
  await cobrar.click()
  await expect(dialogo.getByTestId('cobro-cc-panel')).toBeVisible()

  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({
    venta_id: null, monto_centavos: TOPE, doc_tipo: 96, doc_nro: '30123456', condicion_iva_receptor: 5,
  })
})

// CP-47 CP-08: un centavo menos que el tope y el efectivo no piden nada; la factura sigue a 99/0/5.
test('cobro-cc-receptor: bajo el tope no pide receptor y factura como consumidor final (CP-47)', async ({ page }) => {
  test.setTimeout(90_000)
  const cli = await clienteConDeuda(page, 500_000)
  const antes = comprobantes().length
  const dialogo = await abrirCobroQR(page, cli, '5000')
  await expect(dialogo.getByTestId('bloque-receptor')).toHaveCount(0)
  await elegirMedioCC(dialogo, 'EFECTIVO')
  await expect(dialogo.getByTestId('bloque-receptor')).toHaveCount(0)
  await elegirMedioCC(dialogo, 'QR')
  await elegirCuentaCC(dialogo, cli.cuenta)
  await dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC }).click()
  await expect(dialogo.getByTestId('cobro-cc-panel')).toBeVisible()
  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({ monto_centavos: 500_000, doc_tipo: 99, doc_nro: '0', condicion_iva_receptor: 5 })
})

// ADR 0041 #17: si cliente.doc_nro valida como DNI viene precargado; el cajero lo ve y confirma.
test('cobro-cc-receptor: el DNI del cliente viene precargado', async ({ page }) => {
  test.setTimeout(90_000)
  const cli = await clienteConDeuda(page, TOPE, '30999888')
  const dialogo = await abrirCobroQR(page, cli, '10000000')
  const bloque = dialogo.getByTestId('bloque-receptor')
  await expect(bloque.getByLabel('Número de documento')).toHaveValue('30999888')
  await expect(dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC })).toBeEnabled()
})

// Respaldo offline: si la consulta de aptitud falla, el modal cobra igual; el backend responde falta_receptor, el modal
// abre el bloque obligatorio y reenvía con el documento. Nada queda escrito por el intento rechazado.
test('cobro-cc-receptor: sin aptitud, falta_receptor abre el bloque y se reenvía', async ({ page }) => {
  test.setTimeout(90_000)
  const cli = await clienteConDeuda(page, TOPE)
  await page.route('**/api/clientes/*/aptitud-cobro-cc*', (route) => route.abort())
  const antes = comprobantes().length
  const dialogo = await abrirCobroQR(page, cli, '10000000')
  await expect(dialogo.getByTestId('bloque-receptor')).toHaveCount(0)
  await dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC }).click()
  const bloque = dialogo.getByTestId('bloque-receptor')
  await expect(bloque).toBeVisible()
  await expect(dialogo.getByTestId('cobro-cc-panel')).toHaveCount(0)
  expect(comprobantes().length).toBe(antes)

  await bloque.getByRole('radio', { name: 'DNI' }).click()
  await bloque.getByLabel('Número de documento').fill('30123456')
  await dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC }).click()
  await expect(dialogo.getByTestId('cobro-cc-panel')).toBeVisible()
  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({ doc_tipo: 96, doc_nro: '30123456' })
})
