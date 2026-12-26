// T-NUE-124 (propuesta 0131, ADR 0128): cobrar una deuda con el QR de la caja. RF-08, RF-21, RN-03, RN-15, RN-21, CP-90, CP-91,
// HU-07 @PC-3. Láminas 0131-1, -2, -5 y -6. Backend con POS_MP=falso: TEST-qr-vence- nunca paga, TEST-qr-caido- no responde, otro
// TEST- paga a los 10 s.
//
// Contrato de pantalla, en ventana-cobro-cc: medio QR con una cuenta conectada → cc-qr-info, «Cobrar con QR» y cc-a-mano;
// espera cc-cobro-integrado (cc-integrado-monto, cc-integrado-vence) con cc-integrado-cancelar; terminado, cc-integrado-cierre con
// cc-integrado-otro-medio y cc-integrado-de-nuevo. En la caja, aviso-pago-tardio.
import { expect, test, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE, ORIGEN, PIN_E2E, RUTA_GESTION, TESTID_COBRAR_CC, abrirEmparejada, asegurarTurnoAbierto, contarTonosError, contarTonosOk, dialogoCobroCC,
  elegirClienteCC, elegirCuentaCC, elegirMedioCC, escanearConLector, esperarConectada, ingresarPin, leerImpresoraFalsa, limpiarTicketSiExiste, prepararCuitFacturable,
  tonosError, tonosOk, ventanaPin,
} from './ayudas'
import { crearClienteFiado } from './ayudas-fiado'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const captura = (page: Page, nombre: string) => page.screenshot({ path: `test-results/T-NUE-124/${nombre}.png`, animations: 'disabled' })
const integrado = (page: Page) => dialogoCobroCC(page).getByTestId('cc-cobro-integrado')

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function cuentaConQR(page: Page, token: string): Promise<number> {
  await prepararCuitFacturable(page)
  const r = await page.request.post('/api/cuentas-cobro', con({ cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre: `Mercado Pago ${Date.now()}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))).status()).toBe(200)
  expect((await page.request.put(`/api/cuentas-cobro/${id}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))).status()).toBe(200)
  return id
}

interface Armado { cuenta: number; cliente: number; nombre: string }

async function preparar(page: Page, token: string, vencimiento = 'PT10M'): Promise<Armado> {
  await contarTonosError(page)
  await contarTonosOk(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true, mp_qr_vencimiento: vencimiento })
  const cuenta = await cuentaConQR(page, token)
  const nombre = `Marta ${Date.now().toString(36)}`
  return { cuenta, cliente: await crearClienteFiado(page, nombre, 0, 2_000_000), nombre }
}

async function limpiar(page: Page, a: Armado): Promise<void> {
  const { cobro } = (await (await page.request.get(`/api/clientes/${a.cliente}/cobro-integrado`)).json()) as { cobro: { id: number } | null }
  if (cobro) await page.request.post(`/api/clientes/${a.cliente}/cobro-integrado/${cobro.id}/cancelar`, con({}))
  await page.request.post(`/api/cuentas-cobro/${a.cuenta}/mp/quitar`, con({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${a.cuenta}/baja`, con({ pin: PIN_E2E }))
  await guardarFlags(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
}

async function saldo(page: Page, id: number): Promise<number> {
  return ((await (await page.request.get(`/api/clientes/${id}`)).json()) as { cliente: { saldo_centavos: number } }).cliente.saldo_centavos
}

/** Abre el cobro del cliente (caja o ficha) y deja elegido el QR con esa cuenta y $8.000. */
async function elegirQR(page: Page, a: Armado, donde: 'caja' | 'ficha'): Promise<void> {
  const d = dialogoCobroCC(page)
  if (donde === 'ficha') {
    await page.goto(`/${RUTA_GESTION.cliente(a.cliente)}`)
    await page.getByTestId('cobrar-cuenta').click()
  } else {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)
    await page.keyboard.press('Alt+w')
    await elegirClienteCC(d, a.cliente)
  }
  await expect(d.locator('#cc-monto')).toHaveValue('20.000')
  await elegirMedioCC(d, 'QR')
  await elegirCuentaCC(d, a.cuenta)
  await d.locator('#cc-monto').fill('8000')
}

test('cobroCuentaQR_CP90: se registra solo, sobrevive a una recarga, y el lector se ignora', async ({ page }) => {
  test.setTimeout(90_000)
  const a = await preparar(page, 'TEST-qr-paga')
  try {
    const cajonAntes = leerImpresoraFalsa().length
    await elegirQR(page, a, 'caja')
    const d = dialogoCobroCC(page)
    await d.getByTestId('cc-imprimir').uncheck()
    await expect(d.getByTestId('cc-qr-info')).toContainText('El cliente escanea el QR impreso de la caja.')
    await expect(d.getByTestId(TESTID_COBRAR_CC)).toHaveText(/Cobrar con QR/)
    await page.keyboard.press('Enter')
    await expect(integrado(page)).toContainText(`Esperando el pago de ${a.nombre}`)
    await expect(integrado(page).getByTestId('cc-integrado-monto')).toHaveText('$8.000')
    await expect(integrado(page)).toContainText('Debe $20.000; al entrar el pago va a deber $12.000.')

    // RN-15: la lectura no entra en ningún lado y Enter no hace nada.
    const errores = await tonosError(page)
    await page.waitForTimeout(150)
    await escanearConLector(page, '7790895000997')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errores)
    await expect(integrado(page)).toBeVisible()

    await page.reload()
    await expect(integrado(page)).toContainText(`Esperando el pago de ${a.nombre}`)
    await expect(d).toContainText(`${a.nombre} pagó $8.000`, { timeout: 25_000 })
    await expect(d).toContainText('Ahora debe $12.000')
    expect(await tonosOk(page)).toBeGreaterThan(0)
    await captura(page, 'registrado')
    await d.getByTestId('cobro-cc-cerrar').click()
    await expect(d).toHaveCount(0)
    expect(await saldo(page, a.cliente)).toBe(1_200_000)
    expect(leerImpresoraFalsa().length).toBe(cajonAntes)
    // La plata cuenta una sola vez: un solo movimiento de pago en la cuenta.
    const { movimientos } = (await (await page.request.get(`/api/clientes/${a.cliente}/movimientos`)).json()) as { movimientos: Array<{ tipo: string; monto_centavos: number }> }
    expect(movimientos.filter((m) => Math.abs(m.monto_centavos) === 800_000)).toHaveLength(1)
  } finally {
    await limpiar(page, a)
  }
})

test('cobroCuentaQR_CP90: en la ficha, cancelar con Esc vuelve al cobro; vencido se cobra de nuevo con otra clave', async ({ page }) => {
  test.setTimeout(120_000)
  const a = await preparar(page, 'TEST-qr-vence-cuenta', 'PT30S')
  const claves: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().endsWith('/cobro-integrado')) claves.push((r.postDataJSON() as { clave_solicitud: string }).clave_solicitud)
  })
  try {
    await elegirQR(page, a, 'ficha')
    const d = dialogoCobroCC(page)
    await expect(d.getByTestId('cc-factura')).toBeVisible()
    await captura(page, '0131-1')
    await d.getByTestId(TESTID_COBRAR_CC).click()
    await expect(integrado(page)).toBeVisible()
    await captura(page, '0131-2')
    await page.keyboard.press('Escape')
    await expect(d.getByTestId('cc-integrado-cancelado')).toContainText('El cobro se canceló. No se cobró nada.')
    await expect(d.locator('#cc-monto')).toBeFocused()
    await expect(d.locator('#cc-monto')).toHaveValue('8.000')

    await page.keyboard.press('Enter')
    await expect(integrado(page)).toBeVisible()
    const cierre = d.getByTestId('cc-integrado-cierre')
    await expect(cierre).toContainText('El QR venció. No se cobró nada.', { timeout: 50_000 })
    await expect(cierre).toContainText(`${a.nombre} sigue debiendo $20.000.`)
    await captura(page, '0131-5')
    await d.getByTestId('cc-integrado-de-nuevo').click()
    await expect(integrado(page).getByTestId('cc-integrado-vence')).toBeVisible()
    expect(new Set(claves).size).toBe(3)
    await d.getByTestId('cc-integrado-cancelar').click()
    await expect(d.getByTestId('cc-integrado-cancelado')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
    expect(await saldo(page, a.cliente)).toBe(2_000_000)
  } finally {
    await limpiar(page, a)
  }
})

test('cobroCuentaQR_CP91: sin respuesta se pasa a mano y se anota una vez', async ({ page }) => {
  test.setTimeout(150_000)
  const a = await preparar(page, 'TEST-qr-caido-cuenta', 'PT30S')
  try {
    await elegirQR(page, a, 'caja')
    const d = dialogoCobroCC(page)
    await d.getByTestId(TESTID_COBRAR_CC).click()
    await expect(integrado(page).getByRole('button', { name: 'Revisar ahora' })).toBeVisible()
    const aMano = integrado(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })
    await expect(aMano).toBeVisible({ timeout: 30_000 })
    await captura(page, 'sin-respuesta')
    await aMano.click()
    await expect(d.getByTestId('aviso-qr-manual')).toContainText('anotalo a mano en esta cuenta')
    await expect(d.getByTestId('cc-a-mano')).toHaveCount(0)
    await captura(page, 'a-mano')
    await d.getByTestId(TESTID_COBRAR_CC).click()
    await expect(d).toContainText('Ahora debe $12.000')
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
    expect(await saldo(page, a.cliente)).toBe(1_200_000)
    // Pasado a mano no vuelve a abrirse solo.
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await page.waitForTimeout(1_000)
    await expect(d).toHaveCount(0)
    // Vencido y sin respuesta, queda el aviso para revisarlo; «Entendido» lo saca y no vuelve al recargar.
    const sinConfirmar = page.getByRole('alert').filter({ hasText: 'No pudimos confirmar el cobro QR de $8.000' })
    await expect(sinConfirmar).toContainText(a.nombre, { timeout: 90_000 })
    await sinConfirmar.getByRole('button', { name: 'Entendido' }).click()
    await expect(sinConfirmar).toHaveCount(0)
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await page.waitForTimeout(1_000)
    await expect(sinConfirmar).toHaveCount(0)
    expect(await saldo(page, a.cliente)).toBe(1_200_000)
  } finally {
    await limpiar(page, a)
  }
})

// RF-77: terminado sin cobrar y ya sin QR integrado, «Cobrar de nuevo» nunca anota un cobro que nadie pagó. Se simulan las
// respuestas para no esperar el vencimiento.
test('cobroCuentaQR_CP90: vencido y sin internet, o con el QR apagado, cobrar de nuevo no anota nada', async ({ page }) => {
  test.setTimeout(90_000)
  const a = await preparar(page, 'TEST-qr-vence-nada')
  let anotados = 0
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().endsWith(`/api/clientes/${a.cliente}/pagos`)) anotados++
  })
  let apagado = false
  const ruta = `**/api/clientes/${a.cliente}/cobro-integrado`
  await page.route(ruta, (r) => {
    if (r.request().method() !== 'POST') return r.fulfill({ json: { cobro: null } })
    if (apagado) return r.fulfill({ status: 409, json: { error: { codigo: 'no_disponible', mensaje: 'El cobro con QR está apagado.' } } })
    return r.fulfill({ status: 201, json: { cobro: {
      id: 1, cliente_id: a.cliente, cliente_nombre: a.nombre, saldo_centavos: 2_000_000, medio: 'QR', estado: 'Vencido', cuenta_cobro_id: a.cuenta,
      monto_centavos: 800_000, imprimir: false, vence_en: new Date().toISOString(), mensaje: 'El QR venció. No se cobró nada.', sin_conexion: false,
      limitado: false, reintento_en: null, revisar_pago: false, pasado_manual: false, tardio: '', pago_id: null, resultado: null,
    } } })
  })
  const enLinea = (si: boolean) => page.evaluate((v) => {
    window.dispatchEvent(new Event(v ? 'online' : 'offline'))
  }, si)
  try {
    await elegirQR(page, a, 'ficha')
    const d = dialogoCobroCC(page)
    const deNuevo = d.getByTestId('cc-integrado-de-nuevo')
    await d.getByTestId(TESTID_COBRAR_CC).click()
    await expect(deNuevo).toBeVisible()
    await enLinea(false)
    // El corte puede llegar justo antes del toque: se toca igual si todavía está.
    if (await deNuevo.count() > 0) await deNuevo.click()
    await page.waitForTimeout(500)
    expect(anotados).toBe(0)
    await expect(deNuevo).toHaveCount(0)
    await expect(d.getByTestId('cc-integrado-otro-medio')).toBeVisible()
    await enLinea(true)
    apagado = true
    await deNuevo.click()
    // Vuelve al formulario con el motivo: anotarlo a mano es otra decisión.
    await expect(d).toContainText('El cobro con QR está apagado.')
    await expect(deNuevo).toHaveCount(0)
    await expect(d.locator('#cc-monto')).toHaveValue('8.000')
    expect(anotados).toBe(0)
    expect(await saldo(page, a.cliente)).toBe(2_000_000)
  } finally {
    await page.unroute(ruta)
    await limpiar(page, a)
  }
})

// El falso no paga tarde: se simulan la lista y la respuesta (el servidor lo prueba cobro_integrado_test.go).
test('cobroCuentaQR_CP91: el pago tardío queda fijo y con PIN se anota en la cuenta', async ({ page }) => {
  const tardio = {
    id: 41, cliente_id: 9, cliente_nombre: 'Marta Giménez', saldo_centavos: 1_840_000, medio: 'QR', estado: 'Aprobado', cuenta_cobro_id: 1, monto_centavos: 1_000_000,
    imprimir: false, creado_en: '', vence_en: '', mensaje: 'Entró un pago QR de $10.000 de Marta Giménez sin anotar.', sin_conexion: false, limitado: false,
    reintento_en: null, revisar_pago: false, pasado_manual: true, tardio: 'PENDIENTE', monto_pagado_centavos: 1_000_000, anotados_a: [{ pago_id: 77, cliente_nombre: 'Gómez' }], pago_id: null, resultado: null,
  }
  let cobros = [tardio]
  const pines: unknown[] = []
  const unidos: unknown[] = []
  await page.route('**/api/clientes/cobros-integrados', (r) => r.fulfill({ json: { cobros } }))
  await page.route('**/api/clientes/9/cobro-integrado/41/anotar', (r) => {
    const { pin } = r.request().postDataJSON() as { pin?: string }
    pines.push(pin)
    if (!pin) return r.fulfill({ status: 409, json: { error: { codigo: 'pin_requerido', mensaje: 'Ingresá el PIN del Dueño para resolver este pago.' } } })
    cobros = []
    return r.fulfill({ json: { cobro: { ...tardio, tardio: 'ANOTADO' } } })
  })
  await page.route('**/api/clientes/9/cobro-integrado/41/unir', (r) => {
    unidos.push(r.request().postDataJSON())
    cobros = []
    return r.fulfill({ json: { cobro: { ...tardio, tardio: 'ANOTADO', anotados_a: [] } } })
  })
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  const aviso = page.getByTestId('aviso-pago-tardio')
  await expect(aviso).toContainText('Entró un pago QR de $10.000 de Marta Giménez sin anotar.')
  await expect(aviso).toContainText('Ya hay un cobro igual anotado a mano a Gómez')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(0)
  await expect(aviso.getByRole('button', { name: 'Cerrar aviso' })).toHaveCount(0)
  await captura(page, '0131-6')
  await page.keyboard.press('Escape')
  await expect(aviso).toBeVisible()
  await aviso.getByTestId('aviso-tardio-anotar').click()
  await ingresarPin(page)
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(aviso).toHaveCount(0)
  await expect(page.getByTestId('aviso-caja-info')).toHaveAttribute('data-tono', 'listo')
  await captura(page, 'cobro-anotado')
  expect(pines.filter(Boolean)).toEqual([PIN_E2E])

  // Propuesta 0139: si es la plata que ya se le anotó a Gómez, se une a ese cobro y no se anota de nuevo.
  cobros = [tardio]
  await page.reload()
  for (const b of ['Es el cobro de Gómez', 'Anotarlo en su cuenta', 'Lo devolví en Mercado Pago']) {
    await expect(aviso.getByRole('button', { name: b })).toBeInViewport({ ratio: 1 })
  }
  await aviso.getByRole('button', { name: 'Es el cobro de Gómez' }).click()
  await expect(aviso).toHaveCount(0)
  expect(unidos).toEqual([{ pago_id: 77 }])
  await expect(page.getByTestId('aviso-caja-info')).toContainText('Listo: es el cobro de Gómez.')
  await captura(page, 'unido-a-otro')
  await page.waitForTimeout(100)
  await expect(page.getByLabel('Código', { exact: true })).toBeFocused()
})
