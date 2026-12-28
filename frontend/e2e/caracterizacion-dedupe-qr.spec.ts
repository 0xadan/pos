// T-DIS-01 Tanda 0 (caracterización, F4): los tres $effect de dedupe de CajaPC.svelte en 1c8e6bc
// (marcaCobro, candidatasVistas/cobroVisto y avisos). Cada cambio de estado del intento se atiende
// una sola vez, venga de la API o de /ws; las candidatas de transferencia suenan una vez; tras
// recargar las ya guardadas no suenan (RF-77); un Aprobado con resto reabre el cobro (RF-06).
// Mercado Pago es el falso (POS_MP=falso, tokens TEST-*); los mensajes de /ws se inyectan con
// routeWebSocket como cobro-qr.spec.ts. audio.error()/ok() suenan 2 notas (OSC_POR_SONIDO).
// RF-08 RF-06 RF-77 RN-03 CP-05 F4 @PC-2 T-DIS-01.
import { expect, test, type Page } from '@playwright/test'
import {
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  contarTonosOk,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
  tonosOk,
  esperarConectada, TITULO_COBRO, } from './ayudas'
import { elegirCuenta } from './ayudas'
import { OSC_POR_SONIDO, con } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT = '20123456786'
const EAN = '7798001099001'
const MOTIVO = 'El cobro se canceló.'

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function asegurarCuit(page: Page): Promise<void> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
}

async function crearCuenta(page: Page, medio: 'QR' | 'TRANSFERENCIA', token: string): Promise<number> {
  await asegurarCuit(page)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Carac dedupe ${medio} ${Date.now()}`,
      alias: medio === 'TRANSFERENCIA' ? `carac.${Date.now()}.mp` : null, cvu: null, terminal_id: null,
      admite_transferencia: medio === 'TRANSFERENCIA', admite_qr: medio === 'QR', admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  if (medio === 'QR') {
    const caja = await page.request.put(`/api/cuentas-cobro/${id}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
    expect(caja.status(), await caja.text()).toBe(200)
  }
  return id
}

let enviar: (m: string) => void = () => {}

async function preparar(page: Page, medio: 'QR' | 'TRANSFERENCIA', token: string): Promise<number> {
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    enviar = (m) => ws.send(m)
  })
  await contarTonosError(page)
  await contarTonosOk(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true })
  const id = await crearCuenta(page, medio, token)
  await asegurarProducto(page, { nombre: 'Aceite carac dedupe', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  return id
}

async function limpiar(page: Page, id: number): Promise<void> {
  await page.unroute('**/api/caja/ticket/cobro-qr')
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await limpiarTicketSiExiste(page)
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  await guardarFlags(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
}

const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

/** Escanea, abre el cobro y pide el cobro en espera; devuelve el JSON del cobro creado. */
async function pedir(page: Page, medio: 'QR' | 'TRANSFERENCIA', id: number): Promise<Record<string, unknown>> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  await page.getByTestId('boton-cobrar').click()
  const creado = page.waitForResponse((x) => x.request().method() === 'POST' && /\/cobro-(qr|transferencia)$/.test(x.url()))
  if (medio === 'QR') {
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(dialogo(page).getByTestId('cobro-qr'), id)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('esperando-qr')).toBeVisible()
  } else {
    await dialogo(page).getByTestId('medio-transferencia').click()
    await elegirCuenta(dialogo(page).getByTestId('cobro-transferencia'), id)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('esperando-transferencia')).toBeVisible()
  }
  return ((await (await creado).json()) as { cobro: Record<string, unknown> }).cobro
}

const frame = (datos: object) => JSON.stringify({ tipo: 'cobro_qr', datos })

// Aviso guardado que sirve de centinela: llega por /ws después de los mensajes que se prueban, y como
// los mensajes se procesan en orden, cuando se ve ya se atendieron todos los anteriores.
async function centinela(page: Page, ventaId: number): Promise<void> {
  const aviso = { intento_id: 9001, venta_id: ventaId, numero_ticket: 1, cuenta_cobro_id: 1, monto_centavos: 100, mensaje: 'Centinela dedupe' }
  enviar(JSON.stringify({ tipo: 'cobro_qr_sin_venta', datos: aviso }))
  await expect(page.getByTestId('aviso-qr-sin-venta')).toContainText('Centinela dedupe')
}

// F4 (1): el mismo `Cancelado` tres veces → un solo mensaje «No se cobró» y un solo tono de error.
test('dedupe QR: un Cancelado repetido por /ws avisa y suena una sola vez', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'QR', 'TEST-qr-vence-dedupe1')
  try {
    const cobro = await pedir(page, 'QR', id)
    const cancelado = frame({ ...cobro, estado: 'Cancelado', mensaje: MOTIVO })
    const antes = await tonosError(page)
    enviar(cancelado)
    enviar(cancelado)
    enviar(cancelado)
    await expect(page.getByTestId('aviso-qr-no-cobrado')).toContainText(`No se cobró: ${MOTIVO}`)
    await centinela(page, Number(cobro.venta_id))
    await expect(page.getByTestId('aviso-qr-no-cobrado')).toHaveCount(1)
    await expect(page.getByTestId('esperando-qr')).toHaveCount(0)
    // 1 sonido de «No se cobró» + 1 del aviso centinela, cada uno de 2 notas.
    expect(await tonosError(page)).toBe(antes + 2 * OSC_POR_SONIDO)
  } finally {
    await limpiar(page, id)
  }
})

// F4 (2): el mismo `Aprobado` dos veces → un solo aviso de cobrada, un solo tono ok y una sola recarga del ticket.
test('dedupe QR: un Aprobado repetido avisa una vez y recarga el ticket una vez', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'QR', 'TEST-qr-vence-dedupe2')
  try {
    const cobro = await pedir(page, 'QR', id)
    const aprobado = frame({ ...cobro, estado: 'Aprobado', parcial: false })
    let recargas = 0
    page.on('request', (r) => {
      if (r.method() === 'GET' && new URL(r.url()).pathname === '/api/caja/ticket') recargas++
    })
    const okAntes = await tonosOk(page)
    // El Aprobado es simulado por /ws y el backend no cobró nada: la recarga del ticket devolvería la venta con
    // su ítem. La tarjeta de la última venta (T-DIS-02, tanda 3) vive en el ticket vacío, así que la recarga
    // se responde con el ticket ya cerrado, como haría el backend.
    await page.route('**/api/caja/ticket', (ruta) => {
      if (ruta.request().method() !== 'GET') return ruta.fallback()
      return ruta.fulfill({ json: { venta: null } })
    })
    enviar(aprobado)
    enviar(aprobado)
    await expect(page.getByTestId('aviso-ultima-venta')).toBeVisible()
    await centinela(page, Number(cobro.venta_id))
    await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(1)
    await expect(page.getByTestId('esperando-qr')).toHaveCount(0)
    expect(await tonosOk(page)).toBe(okAntes + OSC_POR_SONIDO)
    expect(recargas).toBe(1)
  } finally {
    await page.unroute('**/api/caja/ticket')
    await limpiar(page, id)
  }
})

const candidata = (id: number, monto: number) => ({ id, monto_centavos: monto, creado: '2026-12-10T15:00:00Z', e2e_fin: `E2E${id}` })

// F4 (3) y (4): la candidata nueva suena una vez; el mismo conjunto no suena; una tercera suena otra vez; tras
// recargar, las ya guardadas no suenan (RF-77).
test('dedupe transferencia: cada candidata nueva suena una vez y tras recargar no suenan las guardadas', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TRANSFERENCIA', 'TEST-transf-nada-dedupe3')
  try {
    const cobro = await pedir(page, 'TRANSFERENCIA', id)
    const tarjetas = page.getByTestId('esperando-transferencia').getByTestId('transf-tarjeta')
    const ok0 = await tonosOk(page)

    // Al llegar el aviso la pantalla vuelve a pedir el cobro (el aviso no trae el nombre de quien pagó,
    // ADR 0113): el backend de pruebas no tiene estas candidatas, así que la consulta responde lo simulado.
    let simulado: object = cobro
    const avisar = (c: object) => {
      simulado = c
      enviar(frame(c))
    }
    await page.route('**/api/caja/ticket/cobro-qr', (r) =>
      r.request().method() === 'GET'
        ? r.fulfill({ json: { cobro: simulado, pagos_sin_cobrar: [], pagos_sin_venta: [], ultimo_fallido: null } })
        : r.fallback(),
    )
    avisar({ ...cobro, candidatas: [candidata(501, 1_300_000)] })
    await expect(tarjetas).toHaveCount(1)
    await expect.poll(() => tonosOk(page)).toBe(ok0 + OSC_POR_SONIDO)

    // El mismo conjunto reenviado y, enseguida, una tercera candidata: solo esta última suma un sonido.
    avisar({ ...cobro, candidatas: [candidata(501, 1_300_000)] })
    avisar({ ...cobro, candidatas: [candidata(501, 1_300_000), candidata(502, 1_300_000)] })
    await expect(tarjetas).toHaveCount(2)
    await centinela(page, Number(cobro.venta_id))
    expect(await tonosOk(page)).toBe(ok0 + 2 * OSC_POR_SONIDO)

    // Recarga con las dos candidatas ya guardadas: se muestran y no suenan.
    const guardado = { ...cobro, candidatas: [candidata(501, 1_300_000), candidata(502, 1_300_000)] }
    await page.route('**/api/caja/ticket/cobro-qr', (r) =>
      r.fulfill({ json: { cobro: guardado, pagos_sin_cobrar: [], pagos_sin_venta: [], ultimo_fallido: null } }),
    )
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await expect(tarjetas).toHaveCount(2)
    expect(await tonosOk(page)).toBe(0)
  } finally {
    await page.unroute('**/api/caja/ticket/cobro-qr')
    await limpiar(page, id)
  }
})

// F4 (5): un Aprobado con resto (pago parcial, RF-06) reabre el cobro por el restante y no cierra la venta.
test('dedupe QR: un Aprobado con resto reabre el cobro y no cierra la venta', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'QR', 'TEST-qr-vence-dedupe5')
  try {
    const cobro = await pedir(page, 'QR', id)
    const okAntes = await tonosOk(page)
    enviar(frame({ ...cobro, estado: 'Aprobado', parcial: true, restante_centavos: 800_000 }))
    await expect(dialogo(page)).toBeVisible()
    await expect(page.getByTestId('esperando-qr')).toHaveCount(0)
    await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(0)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    expect(await tonosOk(page)).toBe(okAntes)
    await page.keyboard.press('Escape')
    await expect(dialogo(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})
