// T-PC2-05 tanda 3: transferencia automática (cobro con la API de pagos de MP), operada con mouse
// y con teclado. RF-08 RF-77 RN-03 RN-15 CP-06 CP-21 @PC-2. Backend con POS_MP=falso, por prefijo
// del token: TEST- simula una transferencia del monto pedido a los 10 s; TEST-transf-doble- simula
// dos (CP-06); TEST-transf-nada- no simula ninguna.
//
// Contrato de pantalla (nuevo):
//   - Cobro → medio-transferencia → panel cobro-transferencia, «Cuenta de cobro». Con cuenta integrada
//     (flag + cuenta MP con token que admite transferencia, sin exigir caja): botón
//     «Esperar transferencia (Enter)» y «Ya pagó: cargar a mano».
//   - Espera: data-testid="esperando-transferencia" con transf-monto, transf-cuenta (alias, sin candidatas), transf-ventana
//     (hora de fin «hasta HH:MM», Buenos Aires), transf-mensaje y botones «Cancelar el cobro», «Ya pagó: cargar a mano»
//     (siempre) y «Revisar ahora» (T-DIS-05, como el lienzo; transf-monto va en la franja).
//   - Cada candidata: data-testid="transf-tarjeta" con transf-tarjeta-monto, transf-tarjeta-hora (HH:MM:SS),
//     transf-tarjeta-coelsa (6 caracteres), transf-tarjeta-operacion (role=radio) y «Confirmar esta transferencia». Nunca
//     muestra al pagador. Con dos o más, el cajero elige con el mouse (botón) o con ↑/↓ + Enter
//     (aria-current="true" en la elegida; con 2+ sin elegida, Enter no hace nada; con 1 queda preseleccionada).
//   - Pasada la ventana: transf-mensaje dice «No apareció. Podés revisar ahora…» y sigue abierta.
//   - Tras Pasar a Manual: panel cobro-transferencia con aviso-transferencia-manual y «Confirmar (Enter)».
//   - Confirmar cierra el cobro (aviso-ultima-venta) sin pulso de cajón.
import { expect, test, type Page, type Locator } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tonosError,
  esperarConectada, TITULO_COBRO, } from './ayudas'
import { cuentaElegida, elegirCuenta } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20123456786'
const EAN = '7798001023053'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const todos = { ...flags.valores, ...valores } // el PUT reemplaza el archivo entero
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: todos, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function crearCuentaTransferencia(page: Page, token: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const sufijo = `${token.replace('TEST-', '')}-${Date.now()}`
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Transf e2e ${sufijo}`, alias: `almacen.${Date.now()}.mp`, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  return id // sin caja: la transferencia no la necesita
}

async function preparar(page: Page, token: string): Promise<number> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true })
  const id = await crearCuentaTransferencia(page, token)
  await asegurarProducto(page, { nombre: 'Aceite Bidón Transf', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  return id
}

async function limpiar(page: Page, id: number): Promise<void> {
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await limpiarTicketSiExiste(page)
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  await guardarFlags(page, { mp_integracion_enabled: false })
}

const espera = (page: Page) => page.getByTestId('esperando-transferencia')
const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const tarjetas = (page: Page) => espera(page).getByTestId('transf-tarjeta')
/** Lámina K-Espera-transferencia: se elige la fila y se confirma con el botón del pie. */
async function confirmar(page: Page, tarjeta: Locator): Promise<void> {
  await tarjeta.click()
  await espera(page).getByRole('button', { name: 'Confirmar esta transferencia' }).click()
}

async function pedirTransferencia(page: Page, id: number): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-transferencia').click()
  await elegirCuenta(dialogo(page).getByTestId('cobro-transferencia'), id)
  await page.getByTestId('boton-confirmar-cobro').click()
  await expect(espera(page)).toBeVisible()
}

// CP-06 RF-08 RN-15: una coincidencia, se confirma con un toque, sin cajón; el lector se ignora.
test('transferenciaAutomatica_CP06: una tarjeta a los 10 s y Confirmar cierra sin cajón', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-una')
  try {
    const cajonAntes = leerImpresoraFalsa().length
    await pedirTransferencia(page, id)
    await expect(espera(page).getByTestId('transf-monto')).toHaveText('$13.000')
    await expect(espera(page).getByTestId('transf-ventana')).toContainText(/hasta las \d{2}:\d{2}/)
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toBeVisible()
    await expect(tarjetas(page)).toHaveCount(0)

    // RN-15: el lector se ignora con sonido de error.
    const antes = await tonosError(page)
    await page.waitForTimeout(120)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')

    await expect(tarjetas(page)).toHaveCount(1, { timeout: 30_000 })
    const t = tarjetas(page).first()
    await expect(t.getByTestId('transf-tarjeta-monto')).toHaveText('$13.000')
    await expect(t.getByTestId('transf-tarjeta-hora')).toHaveText(/^\d{2}:\d{2}$/)
    await expect(t.getByTestId('transf-tarjeta-coelsa')).toHaveText(/^\S{6}$/)
    await expect(t.getByTestId('transf-tarjeta-operacion')).toHaveText(/^\d+$/)
    await expect(t).not.toContainText(/payer|pagador/i) // RN-03: solo si MP lo informa; nunca llega

    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobro-transferencia/confirmar')
    await confirmar(page, t)
    expect((await resp).status()).toBe(200)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
    await expect(espera(page)).toHaveCount(0)
    await expect(dialogo(page)).toHaveCount(0)
    expect(leerImpresoraFalsa().length).toBe(cajonAntes)
  } finally {
    await limpiar(page, id)
  }
})

// RF-08 RF-80 (ADR 0113): la candidata muestra el nombre corto y «Ya facturada». El aviso de /ws no trae el nombre: la
// pantalla pide el cobro al servidor (se le agregan acá los datos a la respuesta real).
test('transferenciaAutomatica_nombreYFacturada: la candidata dice de quién es y que ya está facturada', async ({ page }) => {
  test.setTimeout(90_000)
  await page.route(/\/api\/caja\/ticket\/cobro-qr$/, async (r) => {
    if (r.request().method() !== 'GET') return r.continue()
    const res = await r.fetch()
    const json = (await res.json()) as { cobro: { candidatas?: Array<Record<string, unknown>> } | null }
    for (const c of json.cobro?.candidatas ?? []) Object.assign(c, { nombre_pagador: 'Juan P.', facturada: true })
    await r.fulfill({ response: res, json })
  })
  const id = await preparar(page, 'TEST-transf-una-nombre')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(1, { timeout: 30_000 })
    await expect(tarjetas(page).first().getByTestId('transf-tarjeta-nombre')).toHaveText('Juan P.')
    await expect(tarjetas(page).first().getByTestId('transf-ya-facturada')).toHaveText('Ya facturada')
  } finally {
    await limpiar(page, id)
  }
})

// CP-06 RN-03: con una sola candidata queda preseleccionada, no cierra sola y Enter confirma.
test('transferenciaAutomatica_CP06: una tarjeta preseleccionada, no cierra sola y Enter confirma', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-una-enter')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(1, { timeout: 30_000 })
    await expect(tarjetas(page).first()).toHaveAttribute('aria-checked', 'true')
    await page.waitForTimeout(1_500)
    await expect(espera(page)).toBeVisible() // nunca cierra sola
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobro-transferencia/confirmar')
    await page.keyboard.press('Enter')
    expect((await resp).status()).toBe(200)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
    await expect(espera(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// CP-06: dos coincidencias, no cierra sola; se elige con el mouse.
test('transferenciaAutomatica_CP06: dos tarjetas, no cierra sola y se elige con el mouse', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-doble-mouse')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(2, { timeout: 30_000 })
    await page.waitForTimeout(1_500)
    await expect(espera(page)).toBeVisible() // CP-06: nunca elige sola
    const segunda = tarjetas(page).nth(1)
    const operacion = await segunda.getByTestId('transf-tarjeta-operacion').innerText()
    const resp = page.waitForRequest((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobro-transferencia/confirmar')
    await confirmar(page, segunda)
    expect((await resp).postDataJSON()).toEqual({ pago_id: Number(operacion) })
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
    await expect(espera(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// CP-06: ↑/↓ + Enter como acelerador; sin elegir, Enter no confirma.
test('transferenciaAutomatica_CP06: dos tarjetas elegidas con ↑/↓ y Enter', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-doble-teclado')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(2, { timeout: 30_000 })
    await page.keyboard.press('Enter')
    await page.waitForTimeout(500)
    await expect(espera(page)).toBeVisible() // sin tarjeta elegida, Enter no hace nada

    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('ArrowDown')
    await expect(tarjetas(page).nth(1)).toHaveAttribute('aria-checked', 'true')
    await expect(tarjetas(page).nth(0)).not.toHaveAttribute('aria-checked', 'true')
    await page.keyboard.press('ArrowUp')
    await expect(tarjetas(page).nth(0)).toHaveAttribute('aria-checked', 'true')
    await page.keyboard.press('ArrowDown')
    const operacion = await tarjetas(page).nth(1).getByTestId('transf-tarjeta-operacion').innerText()
    const resp = page.waitForRequest((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobro-transferencia/confirmar')
    await page.keyboard.press('Enter')
    expect((await resp).postDataJSON()).toEqual({ pago_id: Number(operacion) })
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
    await expect(espera(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// CP-21 (F4 #3): Pasar a Manual con una candidata visible avisa que ya llegó una transferencia.
test('transferenciaAutomatica_CP21: Pasar a Manual con candidata avisa en el Manual', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-una-manual')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(1, { timeout: 30_000 })
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click()
    await expect(espera(page)).toHaveCount(0)
    const panel = dialogo(page).getByTestId('cobro-transferencia')
    await expect(panel.getByTestId('aviso-transferencia-manual')).toBeVisible()
    await expect(panel.getByTestId('aviso-transferencia-candidata')).toContainText('Ya llegó una transferencia por este monto')
  } finally {
    await limpiar(page, id)
  }
})

// RF-77: la recarga reabre la espera con las candidatas guardadas y se confirma.
test('transferenciaAutomatica_RF77: recargar (F5) conserva las candidatas y se confirma', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-transf-recarga')
  try {
    await pedirTransferencia(page, id)
    await expect(tarjetas(page)).toHaveCount(1, { timeout: 30_000 })
    const operacion = await tarjetas(page).first().getByTestId('transf-tarjeta-operacion').innerText()
    await page.reload()
    await expect(espera(page)).toBeVisible()
    await expect(tarjetas(page)).toHaveCount(1)
    await expect(tarjetas(page).first().getByTestId('transf-tarjeta-operacion')).toHaveText(operacion)
    await confirmar(page, tarjetas(page).first())
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
  } finally {
    await limpiar(page, id)
  }
})

// RN-03 RF-77: pasada la ventana (1 min: servidor.sh del e2e fija la ventana 0/1) sigue abierta; Revisar ahora no cierra
// nada, Cancelar sigue y Pasar a Manual reabre Transferencia Manual con la misma cuenta. Va último.
test('transferenciaAutomatica_RN03: pasada la ventana sigue abierta y Pasar a Manual reabre el Manual', async ({ page }) => {
  test.setTimeout(150_000)
  const id = await preparar(page, 'TEST-transf-nada-1')
  try {
    await pedirTransferencia(page, id)
    await expect(espera(page).getByRole('button', { name: 'Revisar ahora' })).toBeVisible()
    await expect(espera(page).getByRole('button', { name: 'Cancelar el cobro', exact: true })).toBeVisible()
    await expect(tarjetas(page)).toHaveCount(0)

    await expect(espera(page).getByTestId('transf-mensaje')).toContainText('No apareció. Podés revisar ahora', { timeout: 100_000 })
    // El aviso lo dice una sola vez: sin «Esperando $X» ni «Buscamos hasta».
    await expect(espera(page).getByTestId('estado-espera-titulo')).toHaveText('No apareció')
    await expect(espera(page).getByTestId('transf-mensaje')).toHaveClass(/sr-only/)
    await expect(espera(page).getByTestId('espera-pie')).toHaveCount(0)
    await expect(espera(page).getByTestId('transf-ventana')).toHaveCount(0)
    await expect(espera(page)).toBeVisible() // el intento sigue esperando (RN-03)
    await expect(tarjetas(page)).toHaveCount(0)
    await espera(page).getByRole('button', { name: 'Revisar ahora' }).click()
    await expect(espera(page)).toBeVisible()
    await expect(espera(page).getByRole('button', { name: 'Cancelar el cobro', exact: true })).toBeVisible()

    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click()
    await expect(espera(page)).toHaveCount(0)
    const panel = dialogo(page).getByTestId('cobro-transferencia')
    await expect(panel.getByTestId('aviso-transferencia-manual')).toBeVisible()
    await expect(panel.getByTestId('aviso-transferencia-candidata')).toHaveCount(0) // sin candidatas, sin aviso
    await expect.poll(() => cuentaElegida(panel)).toBe(String(id))
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    expect((await resp).status()).toBe(200)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
  } finally {
    await limpiar(page, id)
  }
})

// RF-08 RN-03 (auditoría 2026-12-26, U-063 y N-13; decisión D10 a): en la espera de una transferencia el primer Esc
// avisa y el segundo cancela. Si el cliente ya transfirió y se cancela, esa plata entra sin venta: una tecla suelta no
// alcanza. El botón «Cancelar el cobro» sigue cancelando directo.
test('transferenciaAutomatica_U063: el primer Esc avisa y el segundo cancela la búsqueda', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-transf-nada-u063')
  try {
    await pedirTransferencia(page, id)
    const cancelaciones: string[] = []
    page.on('request', (r) => {
      if (r.method() === 'POST' && r.url().endsWith('/cobro-qr/cancelar')) cancelaciones.push(r.url())
    })
    await page.waitForTimeout(400)
    await page.keyboard.press('Escape')
    await expect(espera(page).getByRole('alert')).toContainText('Apretá Esc otra vez para cancelar la búsqueda.')
    await expect(espera(page)).toBeVisible()
    expect(cancelaciones).toEqual([])

    await page.waitForTimeout(400)
    await page.keyboard.press('Escape')
    await expect(espera(page)).toHaveCount(0)
    expect(cancelaciones).toHaveLength(1)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  } finally {
    await limpiar(page, id)
  }
})

// RF-08 RF-20 RF-21 (I10, ADR 0102): la transferencia de una deuda llega con la ventana cerrada. La caja avisa, el Cierre Z
// la lista y desde los dos se abre el cobro en ese cliente, aunque haya otro deudor o un ticket sin cliente.
test('transferenciaCuenta_I10: aviso en la caja, Cierre Z y confirmar', async ({ page }) => {
  test.setTimeout(120_000)
  const id = await preparar(page, 'TEST-transf-una')
  const nombre = `Rosa Cuenta ${Date.now()}`
  const alta = async (n: string, saldo: number): Promise<number> => {
    const r = await page.request.post('/api/clientes', con({ nombre: n, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: saldo }))
    return ((await r.json()) as { cliente: { id: number } }).cliente.id
  }
  try {
    await alta(`Otro ${nombre}`, 900_000)
    const cliente = await alta(nombre, 120_000)
    const e = await page.request.post(`/api/clientes/${cliente}/transferencia`, con({ clave_solicitud: `i10-${Date.now()}`, monto_centavos: 120_000, cuenta_cobro_id: id }))
    expect(e.status(), await e.text()).toBe(201)

    const aviso = page.getByTestId('aviso-cuenta-transferencia').filter({ hasText: nombre })
    await expect(aviso).toContainText(`Llegó una transferencia para la cuenta de ${nombre}: confirmala.`, { timeout: 30_000 })
    await expect(aviso).toContainText('$1.200')
    if (process.env.POS_CAPTURAS) await page.screenshot({ path: `${process.env.POS_CAPTURAS}/i10-caja.png` })
    const v = page.getByTestId('ventana-cobro-cc')
    await aviso.getByTestId('aviso-cuenta-abrir').click()
    await expect(v).toContainText(`Cobrar a ${nombre}`)
    await expect(v.getByTestId('cc-espera-confirmar')).toBeEnabled()
    await page.keyboard.press('Escape')
    await expect(v).toHaveCount(0)

    await page.keyboard.press('z')
    await page.getByRole('dialog').getByLabel('Monedas', { exact: true }).fill('0')
    await page.getByRole('dialog').getByTestId('conteo-confirmar').click()
    const linea = page.getByTestId('cierre-aviso-cuenta').filter({ hasText: nombre })
    await expect(linea).toContainText('confirmala')
    if (process.env.POS_CAPTURAS) await page.screenshot({ path: `${process.env.POS_CAPTURAS}/i10-z.png` })
    await linea.getByRole('button', { name: 'Ir al cobro' }).click()
    await expect(v).toContainText(`Cobrar a ${nombre}`)
    await v.getByTestId('cc-espera-confirmar').click()
    await expect(v).toContainText('Cobro registrado')
    await page.keyboard.press('Escape')
    await expect(v).toHaveCount(0)
    await expect(aviso).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// RF-21 (I10, ADR 0102): el cobro abierto desde el aviso sirve aunque el cliente haya quedado con saldo a favor, y el
// aviso se relee al cobrar un ticket, que pudo usar esa misma transferencia. La lista y el saldo se simulan.
test('transferenciaCuenta_I10: cliente con saldo a favor y aviso que se va al cobrar un ticket', async ({ page }) => {
  let esperas: object[] = []
  await page.route('**/api/clientes/transferencias', (r) => r.fulfill({ json: { esperas } }))
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Aceite Bidón Transf', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  const nombre = `Rosa A Favor ${Date.now()}`
  const alta = await page.request.post('/api/clientes', con({ nombre, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: 0 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await page.route(`**/api/clientes/${id}`, async (r) => {
    const res = await r.fetch()
    const json = (await res.json()) as { cliente: object }
    await r.fulfill({ response: res, json: { ...json, cliente: { ...json.cliente, saldo_centavos: -300_000 } } })
  })
  esperas = [{ espera_id: 9001, cliente_id: id, cliente_nombre: nombre, monto_centavos: 120_000, llego: true }]
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()

  const aviso = page.getByTestId('aviso-cuenta-transferencia').filter({ hasText: nombre })
  await aviso.getByTestId('aviso-cuenta-abrir').click()
  const v = page.getByTestId('ventana-cobro-cc')
  await expect(v).toContainText(`Cobrar a ${nombre}`)
  await expect(v.locator('#cc-monto')).toHaveValue('0')
  await expect(v.getByTestId('cc-cliente-debe')).toHaveText('-$3.000')
  await expect(v.getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(v).toHaveCount(0)

  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  await expect(aviso).toBeVisible()
  esperas = []
  const r = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-efectivo').click()
  await page.getByTestId('boton-confirmar-cobro').click()
  expect((await r).status()).toBe(200)
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
  await expect(aviso).toHaveCount(0)
})
