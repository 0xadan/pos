// T-PC3-04 tanda 3: política de facturación por pago. RF-10 RN-01 RN-04 RN-16 RN-15 ADR 0028 CP-07 CP-47 @PC-3 HU-08.
// Backend con POS_ARCA=falso y POS_MP=falso (servidor.sh); nada sale a ARCA ni a Mercado Pago.
//
// Contrato de pantalla nuevo (CajaPC / ModalCobro / ModalCobroCC):
//   - Tecla C en Escaneo y «Más › Factura en efectivo» (lienzo 64be) alternan la marca; con la marca
//     encendida el ticket muestra data-testid="ticket-factura-marca" con el texto «Factura».
//   - Con C, parte efectivo/fiado y más de un CUIT apto, el cobro muestra data-testid="selector-cuit-factura" (no se prueba acá:
//     hay un solo CUIT con certificado y punto de venta en la semilla).
//   - ModalCobroCC (Alt+W): chips «Con» (Efectivo, Transferencia, QR, Tarjeta: cc-medio-{MEDIO}), chips de cuenta
//     (cc-cuenta-{id}) y botón «Cobrar $X» (T-DIS-05, tanda 6; pasos en e2e/ayudas-cc.ts).
// Los comprobantes se leen de la base temporal (solo lectura): <POS_E2E_TMP>/pos-e2e-datos/pos.db.
import { DatabaseSync } from 'node:sqlite'
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
  teclearHumano, TITULO_COBRO, elegirMedio, LABEL_PAGA_AHORA, NOMBRE_COBRAR_CC, elegirClienteCC, elegirCuentaCC, elegirMedioCC,
  TITULO_CLIENTE, alternarFacturaConMenu,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const EAN = '7798001023077'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface Comprobante {
  venta_id: number | null
  pago_id: number | null
  cuit: string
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
        `SELECT venta_id, pago_id, cuit, monto_centavos, doc_tipo, doc_nro, condicion_iva_receptor
         FROM comprobante_fiscal WHERE tipo_cbte = 11 ORDER BY id`,
      )
      .all() as unknown as Comprobante[]
  } finally {
    base.close()
  }
}

async function prepararFiscal(page: Page): Promise<number> {
  // El CUIT sembrado ya tiene certificado; hace falta su punto de venta y una cuenta Manual que admita transferencia y QR.
  const g = await page.request.put(
    `/api/fiscal/cuits/${CUIT}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(g.status(), await g.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Factura ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function ticketDe(page: Page, total: number): Promise<void> {
  // Un código por importe: así cada ticket suma exactamente `total` aunque otro test haya creado el producto antes.
  const codigo = `${EAN.slice(0, 8)}${String(total / 100).padStart(5, '0')}`
  await asegurarProducto(page, { nombre: `Aceite Factura ${total}`, precioCentavos: total, codigos: [{ codigo }] })
  await escanearConLector(page, codigo)
}

test.beforeEach(async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// RF-10 RN-15 ADR 0028 CP-07: C y el botón alternan la marca; el cobro mixto $7.000 efectivo + $13.000 transferencia con C
// da una factura de $13.000 (transferencia, cuenta del CUIT) y otra de $7.000 (efectivo, aparte), ambas Consumidor Final.
test('facturación: C y el botón alternan la marca y el cobro mixto con C factura transferencia y efectivo por separado', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await ticketDe(page, 2_000_000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$20.000')
  const marca = page.getByTestId('ticket-factura-marca')
  await expect(marca).toHaveCount(0)

  // Tecla C (modo Escaneo).
  await page.waitForTimeout(MS_HUMANO * 3) // pausa de persona: pegada a la lectura, la C sería parte de la ráfaga
  await page.keyboard.press('c')
  await expect(marca).toHaveText(/factura/i)
  // Menú «Más» (lienzo 64be, ADR 0028): apaga y vuelve a encender.
  await alternarFacturaConMenu(page) // lienzo 64be: «Más › Factura en efectivo»
  await expect(marca).toHaveCount(0)
  await alternarFacturaConMenu(page) // lienzo 64be: «Más › Factura en efectivo»
  await expect(marca).toHaveText(/factura/i)

  // Cobro mixto por la API (un solo CUIT apto: el CUIT de la factura va automático).
  const antes = comprobantes().length
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({
      pagos: [
        { medio: 'EFECTIVO', monto_centavos: 700_000, efectivo_recibido_centavos: 1_000_000 },
        { medio: 'TRANSFERENCIA', monto_centavos: 1_300_000, cuenta_cobro_id: cuenta },
      ],
      imprimir: false,
    }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)

  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(2)
  const nuevos = comprobantes().slice(antes)
  const transferencia = nuevos.find((c) => c.pago_id !== null)
  const efectivo = nuevos.find((c) => c.pago_id === null)
  expect(transferencia).toMatchObject({ cuit: CUIT, monto_centavos: 1_300_000, doc_tipo: 99, doc_nro: '0', condicion_iva_receptor: 5 })
  // Neto de vuelto: $7.000, no los $10.000 que entregó el cliente.
  expect(efectivo).toMatchObject({ cuit: CUIT, monto_centavos: 700_000, doc_tipo: 99, doc_nro: '0', condicion_iva_receptor: 5 })
})

// Auditoría 2026-12-26, F-003 (decisión D9): dentro del cobro, «Pedir factura» muestra la tecla C y la
// tecla la marca. Antes no hacía nada: el cajero cobraba creyendo que la había marcado y la venta salía sin factura.
test('facturación: dentro del cobro en efectivo la tecla C marca «Pedir factura» y sale la factura', async ({ page }) => {
  await prepararFiscal(page)
  await ticketDe(page, 900_000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$9.000')
  const antes = comprobantes().length
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  const casilla = modal.getByRole('checkbox', { name: 'Pedir factura' })
  await expect(casilla).not.toBeChecked()
  await expect(modal.getByTestId('cobro-factura')).toHaveAttribute('data-factura', 'no')

  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('c')
  await expect(casilla).toBeChecked()
  await expect(modal.getByTestId('cobro-factura')).not.toHaveAttribute('data-factura', 'no')
  // Otra vez la saca, y otra la vuelve a poner. A ritmo de mano: dos teclas pegadas son una ráfaga del lector (RN-15).
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('c')
  await expect(casilla).not.toBeChecked()
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('c')
  await expect(casilla).toBeChecked()

  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('j')
  await page.getByTestId('boton-confirmar-cobro').click()
  await expect(modal).toHaveCount(0)
  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({ cuit: CUIT, monto_centavos: 900_000, pago_id: null })
})

// RN-04 (propuesta 0156): en Fiado la factura se pide desde el cobro, con la misma casilla y la tecla C.
test('facturación: en Fiado la tecla C marca «Pedir factura», se anota en la cuenta y sale la factura', async ({ page }) => {
  await prepararFiscal(page)
  await ticketDe(page, 900_000)
  const alta = await page.request.post('/api/clientes', con({ nombre: `Fiado con factura ${Date.now()}`, limite_centavos: 2_000_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('ticket-total')).toHaveText('$9.000')
  const antes = comprobantes().length
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await elegirMedio(page, 'FIADO')
  const casilla = modal.getByRole('checkbox', { name: 'Pedir factura' })
  await expect(casilla).not.toBeChecked()
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('c')
  await expect(casilla).toBeChecked()
  await expect(modal.getByTestId('cobro-factura')).toHaveText(/^\s*Factura C por \$9\.000\.\s*$/)

  await page.getByTestId('boton-confirmar-cobro').click()
  await expect(modal).toHaveCount(0)
  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({ cuit: CUIT, monto_centavos: 900_000, pago_id: null })
})

// RF-10 RN-01 CP-07: sin C, el mismo cobro mixto factura solo la transferencia ($13.000) y el efectivo queda en ticket no fiscal.
test('facturación: sin C el efectivo no se factura (solo la transferencia)', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  await ticketDe(page, 2_000_000)
  await expect(page.getByTestId('ticket-factura-marca')).toHaveCount(0)
  const antes = comprobantes().length
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({
      pagos: [
        { medio: 'EFECTIVO', monto_centavos: 700_000, efectivo_recibido_centavos: 700_000 },
        { medio: 'TRANSFERENCIA', monto_centavos: 1_300_000, cuenta_cobro_id: cuenta },
      ],
      imprimir: false,
    }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  expect(comprobantes().slice(antes)[0]).toMatchObject({ cuit: CUIT, monto_centavos: 1_300_000 })
  // No aparece uno más (efectivo) con el tiempo.
  await page.waitForTimeout(MS_HUMANO * 10)
  expect(comprobantes().length - antes).toBe(1)
})

// CP-47 RF-10 RN-01 RF-77: cliente con cargos $3.000 + $5.000 en fiado; Alt+W cobra $5.000 por QR en modo Manual con la
// cuenta del CUIT: una factura de $5.000, sin venta, con el pago del abono.
test('facturación: Alt+W con QR Manual de $5.000 sobre cargos de $3.000 y $5.000 factura $5.000', async ({ page }) => {
  const cuenta = await prepararFiscal(page)
  const alta = await page.request.post('/api/clientes', con({ nombre: `Juan Factura ${Date.now()}`, limite_centavos: 5_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const cliente = ((await alta.json()) as { cliente: { id: number; nombre: string } }).cliente
  for (const total of [300_000, 500_000]) {
    await ticketDe(page, total)
    expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: cliente.id }))).status()).toBe(200)
    const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: total }], imprimir: false }))
    expect(f.status(), await f.text()).toBe(200)
  }
  const antes = comprobantes().length

  await page.keyboard.press('Alt+w')
  const dialogo = page.getByTestId('ventana-cobro-cc')
  await expect(dialogo).toBeVisible()
  await elegirClienteCC(dialogo, cliente.id)
  await elegirMedioCC(dialogo, 'QR')
  await elegirCuentaCC(dialogo, cuenta)
  await dialogo.getByLabel(LABEL_PAGA_AHORA).fill('5000')
  await dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC }).click()
  // T-PC3-12: el cobro digital muestra el resumen y se cierra con Enter.
  await expect(dialogo.getByTestId('cobro-cc-panel')).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(dialogo).toHaveCount(0)

  await expect.poll(() => comprobantes().length - antes, { timeout: 20_000 }).toBe(1)
  const c = comprobantes().slice(antes)[0]
  expect(c).toMatchObject({ venta_id: null, cuit: CUIT, monto_centavos: 500_000, doc_tipo: 99, doc_nro: '0', condicion_iva_receptor: 5 })
  expect(c.pago_id).not.toBeNull()
})

// T-PC3-04 (RN-16): con C, parte en efectivo y 2 CUIT aptos, el cobro pide el CUIT y enfoca el selector.
// Se simula la respuesta de la API con un segundo CUIT (la semilla tiene uno solo).
test('facturación: con 2 CUIT aptos el selector aparece enfocado y pide elegir antes de cobrar', async ({ page }) => {
  await prepararFiscal(page)
  await page.route('**/api/caja/ticket/factura', async (route) => {
    const resp = await route.fetch()
    const cuerpo = (await resp.json()) as Record<string, unknown>
    cuerpo.cuits = [
      { cuit: CUIT, razon_social: 'Uno SA' },
      { cuit: '20111111112', razon_social: 'Dos SA' },
    ]
    const headers = { ...resp.headers() }
    delete headers['content-length']
    await route.fulfill({ status: resp.status(), headers, json: cuerpo })
  })
  await ticketDe(page, 150_000)
  await page.waitForTimeout(MS_HUMANO * 3) // pausa de persona: pegada a la lectura, la C sería parte de la ráfaga
  await page.keyboard.press('c')
  await expect(page.getByTestId('ticket-factura-marca')).toHaveText(/factura/i)
  await page.getByRole('button', { name: /^Cobrar/ }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  const selector = page.getByTestId('selector-cuit-factura')
  await expect(selector).toBeVisible()
  await expect(selector).toBeFocused()
  // El negocio se elige en un paso de la misma ventana (lámina K-Negocio).
  await selector.getByTestId('cuit-factura-cambiar').click()
  await expect(page.getByRole('dialog').getByRole('radio')).toHaveCount(2)
})

// RN-04 CP-07 @PC-3 corrección C1 de PC-3: con un cliente asignado, marcar la factura (botón gráfico) no le saca el cliente
// a la pantalla (PUT /api/caja/ticket/factura devolvía venta.cliente = null) y el cobro con Fiado sigue funcionando.
test('facturación: C1 de PC-3 — marcar la factura con cliente asignado conserva el cliente y permite cobrar con Fiado', async ({ page }) => {
  await prepararCuitFacturable(page)
  const nombre = `Cliente C1 ${Date.now()}`
  const alta = await page.request.post('/api/clientes', con({ nombre, limite_centavos: 5_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
  await ticketDe(page, 300_000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), nombre)
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)
  const panel = page.getByText(nombre).first()
  await expect(panel).toBeVisible()

  await alternarFacturaConMenu(page) // lienzo 64be: «Más › Factura en efectivo»
  await expect(page.getByTestId('ticket-factura-marca')).toHaveText(/factura/i)
  await expect(page.getByText(nombre).first()).toBeVisible()
  await expect(page.getByTestId('cliente-ticket')).toContainText(nombre) // lienzo 00f4: iniciales + nombre, sin «Cliente:»

  await page.getByRole('button', { name: /^Cobrar/ }).click()
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await elegirMedio(page, 'FIADO')
  await expect(modal.getByTestId('cobro-fiado')).toBeVisible()
  await expect(modal.getByText(/Sin cliente asignado|Asigná un cliente/)).toHaveCount(0)
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
})
