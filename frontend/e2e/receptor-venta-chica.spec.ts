// RF-10 RN-04 RN-09 CP-08 @PC-3 HU-08 (auditoría 2026-12-26, B-001/F-001/U-123; decisión D1 del Dueño; ADR 0137).
// Una venta chica (muy por debajo del tope) cobrada por transferencia, con «Identificar cliente» y su DNI:
// la factura sale a su nombre. Antes el documento se descartaba sin avisar y la factura salía a Consumidor Final.
// Backend con POS_ARCA=falso y POS_MP=falso.
import { DatabaseSync } from 'node:sqlite'
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  TITULO_COBRO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirCuenta,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'

test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const EAN = '7798002000912'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface Comprobante {
  monto_centavos: number
  doc_tipo: number
  doc_nro: string
  condicion_iva_receptor: number
}

/** Las facturas de pagos de ventas, en orden. */
function facturasDeVentas(): Comprobante[] {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  const base = new DatabaseSync(join(tmp, 'pos-e2e-datos', 'pos.db'), { readOnly: true })
  try {
    return base
      .prepare(
        `SELECT monto_centavos, doc_tipo, doc_nro, condicion_iva_receptor
         FROM comprobante_fiscal WHERE tipo_cbte = 11 AND pago_id IS NOT NULL AND venta_id IS NOT NULL ORDER BY id`,
      )
      .all() as unknown as Comprobante[]
  } finally {
    base.close()
  }
}

async function cuentaDeTransferencia(page: Page): Promise<number> {
  const g = await page.request.put(
    `/api/fiscal/cuits/${CUIT}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(g.status(), await g.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Venta chica ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

test('B-001: una venta chica con «Identificar cliente» se factura a nombre del cliente', async ({ page }) => {
  test.setTimeout(90_000)
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const cuenta = await cuentaDeTransferencia(page)
  try {
    await asegurarProducto(page, { nombre: 'Yerba e2e venta chica', precioCentavos: 5_000_000, codigos: [{ codigo: EAN }] })
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    const antes = facturasDeVentas().length

    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$50.000')
    await page.getByTestId('boton-cobrar').click()
    const dialogo = page.getByRole('dialog', { name: TITULO_COBRO })
    await dialogo.getByTestId('medio-transferencia').click()
    await elegirCuenta(dialogo.getByTestId('cobro-transferencia'), cuenta)

    // Bajo el tope el documento no se pide: lo carga el cajero porque el cliente pidió la factura a su nombre.
    await expect(dialogo.getByTestId('bloque-receptor')).toHaveCount(0)
    await dialogo.getByRole('button', { name: 'Identificar cliente' }).click()
    const bloque = dialogo.getByTestId('bloque-receptor')
    await bloque.getByRole('radio', { name: 'DNI' }).click()
    // Mal tipeado a propósito: se corrige con «Cambiar» antes de cobrar (la factura sale a ese número).
    await bloque.getByLabel('Número de documento').fill('30123465')
    await page.getByTestId('receptor-seguir').click()
    await expect(dialogo.getByText('DNI 30123465')).toBeVisible()
    // U-115: cargado el documento queda «Cliente: DNI …» y «Cambiar», sin «Identificar cliente».
    await expect(dialogo.getByRole('button', { name: 'Identificar cliente' })).toHaveCount(0)
    await dialogo.getByTestId('receptor-cambiar').click()
    await dialogo.getByTestId('bloque-receptor').getByLabel('Número de documento').fill('30123456')
    await page.getByTestId('receptor-seguir').click()
    await expect(dialogo.getByText('DNI 30123456')).toBeVisible()

    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$50.000', { timeout: 20_000 })

    await expect.poll(() => facturasDeVentas().length - antes, { timeout: 20_000 }).toBe(1)
    expect(facturasDeVentas().slice(antes)[0]).toMatchObject({
      monto_centavos: 5_000_000, doc_tipo: 96, doc_nro: '30123456', condicion_iva_receptor: 5,
    })
  } finally {
    await limpiarTicketSiExiste(page)
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
  }
})

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

/** Una cuenta del mismo CUIT que cobra con QR (Mercado Pago falso). */
async function cuentaDeQR(page: Page): Promise<number> {
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Venta chica QR ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-qr-vence-cancelar', pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const caja = await page.request.put(`/api/cuentas-cobro/${id}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
  expect(caja.status(), await caja.text()).toBe(200)
  return id
}

// Revisión fiscal de la Tanda 3: si el QR no se paga y el cobro se abre de nuevo, la pantalla muestra «Cliente
// identificado: DNI …» y no vuelve a pedir el documento. La factura tiene que salir igual a ese nombre.
test('B-001: si el QR se cancela y se cobra de otra forma, la factura sigue saliendo a nombre del cliente', async ({ page }) => {
  test.setTimeout(120_000)
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true })
  const cuenta = await cuentaDeTransferencia(page)
  const qr = await cuentaDeQR(page)
  try {
    await asegurarProducto(page, { nombre: 'Yerba e2e venta chica', precioCentavos: 5_000_000, codigos: [{ codigo: EAN }] })
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)
    const antes = facturasDeVentas().length

    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$50.000')
    await page.getByTestId('boton-cobrar').click()
    const dialogo = page.getByRole('dialog', { name: TITULO_COBRO })
    await dialogo.getByTestId('medio-qr').click()
    await elegirCuenta(dialogo.getByTestId('cobro-qr'), qr)
    await dialogo.getByRole('button', { name: 'Identificar cliente' }).click()
    const bloque = dialogo.getByTestId('bloque-receptor')
    await bloque.getByRole('radio', { name: 'DNI' }).click()
    await bloque.getByLabel('Número de documento').fill('30123456')
    await page.getByTestId('receptor-seguir').click()
    await page.getByTestId('boton-confirmar-cobro').click()

    // El cliente no paga con el QR: se cancela y el ticket vuelve a la caja.
    const espera = page.getByTestId('esperando-qr')
    await expect(espera).toBeVisible()
    await espera.getByRole('button', { name: 'Cancelar el cobro' }).click()
    await expect(espera).toHaveCount(0)

    // Se cobra por transferencia: la pantalla lo muestra identificado y no vuelve a pedir el documento.
    await page.getByTestId('boton-cobrar').click()
    await dialogo.getByTestId('medio-transferencia').click()
    await elegirCuenta(dialogo.getByTestId('cobro-transferencia'), cuenta)
    await expect(dialogo.getByText('Cliente identificado:')).toContainText('DNI 30123456')
    await expect(dialogo.getByRole('button', { name: 'Identificar cliente' })).toHaveCount(0)
    // Propuesta 0157: todavía no se cobró nada, así que el documento se puede corregir.
    await dialogo.getByTestId('receptor-cambiar').click()
    const corregido = dialogo.getByTestId('bloque-receptor').getByLabel('Número de documento')
    await expect(corregido).toHaveValue('30123456')
    await corregido.fill('30123457')
    await page.getByTestId('receptor-seguir').click()
    await expect(dialogo.getByText('DNI 30123457')).toBeVisible()
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$50.000', { timeout: 20_000 })

    await expect.poll(() => facturasDeVentas().length - antes, { timeout: 20_000 }).toBe(1)
    expect(facturasDeVentas().slice(antes)[0]).toMatchObject({
      monto_centavos: 5_000_000, doc_tipo: 96, doc_nro: '30123457', condicion_iva_receptor: 5,
    })
  } finally {
    await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
    await limpiarTicketSiExiste(page)
    await page.request.post(`/api/cuentas-cobro/${qr}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${qr}/baja`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
    await guardarFlags(page, { mp_integracion_enabled: false })
  }
})
