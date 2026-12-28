// T-PC2-03 tanda 3: cobro con QR integrado, operado con mouse (ADR 0028).
// RF-08 RN-03 RN-15 RF-31 RF-77 CU-01 CP-05 CP-36 @PC-2. Backend con POS_MP=falso:
// TEST-qr-vence- nunca paga, TEST-qr-caido- no responde, otro TEST- paga a los 10 s.
//
// Contrato de pantalla:
//   - Caja: botón data-testid="boton-cobrar".
//   - Cobro → medio-qr → panel cobro-qr, «Cuenta de cobro». Con cuenta integrada:
//     «Cobrar con QR (Enter)» y «Ya pagó: cargar a mano».
//   - Espera: data-testid="esperando-qr" con qr-monto, qr-cuenta-regresiva (m:ss),
//     qr-mensaje y botones «Cancelar el cobro», «Revisar ahora», «Ya pagó: cargar a mano»,
//     «Cobrar de nuevo con QR», «Volver al ticket» y los medios (T-CERO-03: elegir uno vuelve al cobro).
//   - Tras Manual: panel cobro-qr con aviso-qr-manual y «Confirmar (Enter)».
//   - Caja: aviso-qr-pagado (D6) y aviso-qr-sin-venta con «Entendido» (D1) y
//     aviso-qr-no-cobrado. Los avisos suenan y quedan por encima de los modales.
//   - Configuración → Cuentas de cobro → «Opciones de Mercado Pago»: checkbox «Integración con Mercado Pago» y campo
//     «Vencimiento del QR (segundos)».
// El caso sin conexión va último: su intento queda Timeout y ocupa la cuenta falsa.
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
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
  esperarConectada,
  irAGestion, irASeccionConfiguracion, TITULO_COBRO, } from './ayudas'
import { elegirCuenta } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT = '20123456786'
const EAN = '7798001023052'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  // El PUT reemplaza el archivo entero.
  const todos = { ...flags.valores, ...valores }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: todos, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function crearCuentaConCaja(page: Page, token: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `QR e2e ${token.replace('TEST-', '')} ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const caja = await page.request.put(
    `/api/cuentas-cobro/${id}/mp/caja`,
    con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }),
  )
  expect(caja.status(), await caja.text()).toBe(200)
  return id
}

async function preparar(page: Page, token: string): Promise<number> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true })
  const id = await crearCuentaConCaja(page, token)
  await asegurarProducto(page, { nombre: 'Aceite Bidón QR', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  return id
}

async function limpiar(page: Page, id: number): Promise<void> {
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await limpiarTicketSiExiste(page)
  // Con un cobro sin resolver la cuenta no se desconecta ni se da de baja (B-025): un QR pasado a mano con Mercado Pago
  // caído sigue abierto hasta que una consulta contesta. Se conecta un token que contesta y nunca paga, y se espera.
  const quitar = () => page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
  if ((await quitar()).status() === 409) {
    await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-qr-vence-liberar', pin: PIN_E2E }))
    await expect.poll(async () => (await quitar()).status(), { timeout: 40_000 }).not.toBe(409)
  }
  const baja = await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  expect(baja.status(), await baja.text()).toBe(200)
  await guardarFlags(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
}

const espera = (page: Page) => page.getByTestId('esperando-qr')
const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

async function elegirQR(page: Page, id: number): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-qr').click()
  await elegirCuenta(dialogo(page).getByTestId('cobro-qr'), id)
}

async function pedirQR(page: Page, id: number): Promise<void> {
  await elegirQR(page, id)
  await page.getByTestId('boton-confirmar-cobro').click()
  await expect(espera(page)).toBeVisible()
}

// CP-05 RF-31: espera, recarga, aprobado con sonido, sin pulso de cajón.
test('cobroQR_CP05: pide el QR, recargar reabre la espera y confirma solo', async ({ page }) => {
  test.setTimeout(60_000)
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosOk: number }
    w.__tonosOk = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sine') w.__tonosOk++
      return original.apply(this, args)
    }
  })
  const id = await preparar(page, 'TEST-qr-paga')
  try {
    const cajonAntes = leerImpresoraFalsa().length
    await pedirQR(page, id)
    await expect(espera(page).getByTestId('qr-monto')).toHaveText('$13.000')
    await expect(espera(page).getByTestId('qr-cuenta-regresiva')).toHaveText(/^(10:00|9:[0-5]\d)$/)
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)
    await expect(espera(page).getByTestId('qr-mensaje')).not.toContainText('Volvemos a revisar') // 429: no aplica

    await page.reload()
    await expect(espera(page)).toBeVisible()
    await espera(page).getByRole('button', { name: 'Revisar ahora' }).click()

    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 20_000 })
    await expect(espera(page)).toHaveCount(0)
    await expect(dialogo(page)).toHaveCount(0)
    await expect.poll(() => page.evaluate(() => (window as unknown as { __tonosOk: number }).__tonosOk)).toBeGreaterThan(0)
    expect(leerImpresoraFalsa().length).toBe(cajonAntes)
  } finally {
    await limpiar(page, id)
  }
})

// RN-15, RN-03: lector y letras sin efecto; cancelar con botón y con Esc.
test('cobroQR_cancelar: el lector se ignora y se vuelve al ticket sin cobro', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-qr-vence-cancelar')
  try {
    await pedirQR(page, id)
    const antes = await tonosError(page)
    await page.waitForTimeout(120)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')
    await page.waitForTimeout(120)
    await page.keyboard.press('m')
    await expect(espera(page)).toBeVisible()
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')

    await espera(page).getByRole('button', { name: 'Cancelar el cobro' }).click()
    await expect(espera(page)).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    await expect(page.getByTestId('aviso-qr-no-cobrado')).toHaveCount(0)

    await page.getByTestId('boton-cobrar').click()
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(dialogo(page).getByTestId('cobro-qr'), id)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()
    await page.waitForTimeout(120)
    await page.keyboard.press('Escape')
    await expect(espera(page)).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    await expect(page.getByTestId('aviso-qr-no-cobrado')).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// CP-36: vence, «Generar otro QR» y paga el segundo intento.
test('cobroQR_CP36: vencido, otro QR y paga el segundo', async ({ page }) => {
  test.setTimeout(120_000)
  const id = await preparar(page, 'TEST-qr-vence-cp36')
  try {
    await guardarFlags(page, { mp_qr_vencimiento: 'PT30S' })
    // La venta puede traer intentos de pruebas anteriores: se compara con este.
    const primero = page.waitForResponse((x) => x.request().method() === 'POST' && x.url().endsWith('/cobro-qr'))
    await elegirQR(page, id)
    await dialogo(page).getByRole('checkbox', { name: 'Imprimir el ticket' }).check()
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()
    const { cobro } = (await (await primero).json()) as { cobro: { numero: number } }
    await expect(espera(page).getByRole('button', { name: 'Cobrar de nuevo con QR' })).toBeVisible({ timeout: 45_000 })
    await expect(espera(page).getByRole('button', { name: 'Volver al ticket', exact: true })).toBeVisible()

    // Mismo usuario de MP: se puede reemplazar el token para que el próximo pague.
    const r = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-qr-paga-cp36', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
    const segundo = page.waitForResponse((x) => x.request().method() === 'POST' && x.url().endsWith('/cobro-qr'))
    await espera(page).getByRole('button', { name: 'Cobrar de nuevo con QR' }).click()
    // M1: el segundo QR conserva «imprimir».
    expect((await segundo).request().postDataJSON()).toMatchObject({ imprimir: true })
    expect(await (await segundo).json()).toMatchObject({ cobro: { numero: cobro.numero + 1 } })
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 25_000 })
    await expect(espera(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// Decisión 6, HU-16 CP-39: con la integración prendida se puede cobrar a mano.
test('cobroQR_confirmarAMano: no crea orden', async ({ page }) => {
  const id = await preparar(page, 'TEST-qr-vence-mano')
  try {
    let ordenes = 0
    page.on('request', (r) => {
      if (r.method() === 'POST' && r.url().endsWith('/cobro-qr')) ordenes++
    })
    await elegirQR(page, id)
    // Decisión 4 del relevamiento completo: «Ya pagó: cargar a mano» está en el cuerpo de la ventana y el pie queda
    // con 2 botones; el principal dice «Cobrar con QR» y el monto va en su nombre.
    const enlace = dialogo(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })
    await expect(enlace).toBeVisible()
    expect((await enlace.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(30)
    const pie = dialogo(page).locator('footer')
    await expect(pie.getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)
    const verde = pie.getByTestId('boton-confirmar-cobro')
    await expect(verde).toContainText(/^\s*Cobrar/)
    await expect(verde).toHaveAccessibleName(/^Cobrar con QR \$[\d.]+/)
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await enlace.click()
    const cobro = await resp
    expect(cobro.status()).toBe(200)
    expect(cobro.request().postDataJSON()).toMatchObject({ pagos: [{ medio: 'QR', cuenta_cobro_id: id }] })
    expect(ordenes).toBe(0)
  } finally {
    await limpiar(page, id)
  }
})

// Relevamiento completo, decisión 4 (ADR 0028, RN-15): «Ya pagó: cargar a mano» se alcanza con Tab y Enter confirma a mano.
test('cobroQR_confirmarAMano_teclado: Tab hasta el enlace y Enter, sin orden', async ({ page }) => {
  const id = await preparar(page, 'TEST-qr-vence-manotab')
  try {
    let ordenes = 0
    page.on('request', (r) => {
      if (r.method() === 'POST' && r.url().endsWith('/cobro-qr')) ordenes++
    })
    await elegirQR(page, id)
    const enlace = dialogo(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await expect(dialogo(page).getByTestId('boton-confirmar-a-mano')).toHaveCount(1)
    for (let i = 0; i < 12 && !(await enlace.evaluate((e) => e === document.activeElement)); i++) await page.keyboard.press('Tab')
    await expect(enlace).toBeFocused()
    await page.keyboard.press('Enter')
    const cobro = await resp
    expect(cobro.status()).toBe(200)
    expect(cobro.request().postDataJSON()).toMatchObject({ pagos: [{ medio: 'QR', cuenta_cobro_id: id }] })
    expect(ordenes).toBe(0)
  } finally {
    await limpiar(page, id)
  }
})

// D6, D1, H1, H6: el falso no produce el pago tardío, se simulan GET y WS.
test('cobroQR_avisos: suenan, quedan sobre el cobro y «Entendido» se guarda', async ({ page }) => {
  const pagado = 'El cliente ya pagó $13.000 con QR, no le cobres de otra forma'
  const revisar = 'No pudimos confirmar un cobro de $500: revisá en Mercado Pago'
  const sinVenta = 'Entró un pago QR de $13.000 sin venta: devolvelo desde MP'
  const aviso = (intento_id: number, mensaje: string) => ({
    intento_id, venta_id: 999, numero_ticket: 4, cuenta_cobro_id: 1, monto_centavos: 1_300_000, mensaje,
  })
  let pendientes = [aviso(41, revisar)]
  const entendidos: unknown[] = []
  let enviar: ((m: string) => void) | undefined
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    enviar = (m) => ws.send(m)
  })
  await page.route('**/api/caja/ticket/cobro-qr', (r) =>
    r.fulfill({
      json: {
        cobro: null, ultimo_fallido: null, pagos_sin_venta: pendientes,
        pagos_sin_cobrar: [{ venta_id: 999, numero_ticket: 4, cuenta_cobro_id: 1, monto_centavos: 1_300_000, mensaje: pagado }],
      },
    }),
  )
  await page.route('**/api/caja/ticket/cobro-qr/entendido', (r) => {
    const { intento_id } = r.request().postDataJSON() as { intento_id: number }
    entendidos.push(intento_id)
    pendientes = pendientes.filter((p) => p.intento_id !== intento_id)
    return r.fulfill({ json: { pagos_sin_venta: pendientes } })
  })
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Aceite Bidón QR', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  try {
    const guardados = page.getByTestId('aviso-qr-sin-venta')
    await expect(page.getByTestId('aviso-qr-pagado')).toContainText(pagado)
    await expect(guardados).toContainText(revisar)
    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    await page.getByTestId('boton-cobrar').click()
    await expect(dialogo(page)).toBeVisible()

    const antes = await tonosError(page)
    pendientes = [...pendientes, aviso(42, sinVenta)]
    enviar!(JSON.stringify({ tipo: 'cobro_qr_sin_venta', datos: aviso(42, sinVenta) }))
    await expect(guardados).toHaveCount(2)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-qr-pagado')).toHaveCount(0)
    // El clic falla si el modal tapa el botón.
    await guardados.filter({ hasText: sinVenta }).getByRole('button', { name: 'Entendido' }).click({ timeout: 3_000 })
    await expect(guardados).toHaveCount(1)
    await expect(dialogo(page)).toBeVisible()
    await guardados.getByRole('button', { name: 'Entendido' }).click({ timeout: 3_000 })
    await expect(guardados).toHaveCount(0)
    expect(entendidos).toEqual([42, 41])
  } finally {
    await limpiarTicketSiExiste(page)
  }
})

// H7: el cobro se cierra sin que lo pida el cajero, por /ws o al reconectar.
for (const via of ['ws', 'reconexion'] as const) {
  test(`cobroQR_noCobrado_${via}: sonido de error y el motivo`, async ({ page }) => {
    test.setTimeout(60_000)
    const motivo = 'El cobro se canceló.'
    let enviar: ((m: string) => void) | undefined
    let cortar: (() => Promise<void>) | undefined
    await page.routeWebSocket(/\/ws$/, (ws) => {
      ws.connectToServer()
      enviar = (m) => ws.send(m)
      cortar = () => ws.close()
    })
    const id = await preparar(page, `TEST-qr-vence-${via}`)
    try {
      const creado = page.waitForResponse((x) => x.request().method() === 'POST' && x.url().endsWith('/cobro-qr'))
      await pedirQR(page, id)
      const { cobro } = (await (await creado).json()) as { cobro: object }
      const fallido = { ...cobro, estado: 'Cancelado', mensaje: motivo }
      const antes = await tonosError(page)
      if (via === 'ws') {
        enviar!(JSON.stringify({ tipo: 'cobro_qr', datos: fallido }))
      } else {
        await page.route('**/api/caja/ticket/cobro-qr', (r) =>
          r.fulfill({ json: { cobro: null, pagos_sin_cobrar: [], pagos_sin_venta: [], ultimo_fallido: fallido } }),
        )
        await cortar!()
      }
      await expect(page.getByTestId('aviso-qr-no-cobrado')).toContainText(`No se cobró: ${motivo}`, { timeout: 20_000 })
      await expect(espera(page)).toHaveCount(0)
      await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    } finally {
      await page.unroute('**/api/caja/ticket/cobro-qr')
      await limpiar(page, id)
    }
  })
}

// H2: el pago que no coincide no se muestra como falta de conexión.
test('cobroQR_noCoincide: muestra el motivo una sola vez', async ({ page }) => {
  test.setTimeout(60_000)
  const motivo = 'Entró un pago de $12.000 y el cobro es de $13.000: revisalo en Mercado Pago'
  const id = await preparar(page, 'TEST-qr-vence-coincide')
  try {
    const creado = page.waitForResponse((x) => x.request().method() === 'POST' && x.url().endsWith('/cobro-qr'))
    await pedirQR(page, id)
    const { cobro } = (await (await creado).json()) as { cobro: object }
    await page.route('**/api/caja/ticket/cobro-qr/verificar', (r) =>
      r.fulfill({ status: 409, json: { error: { codigo: 'pago_no_coincide', mensaje: motivo } } }),
    )
    await page.route('**/api/caja/ticket/cobro-qr', (r) =>
      r.fulfill({
        json: {
          cobro: { ...cobro, estado: 'Timeout', sin_conexion: true, revisar_pago: true, mensaje: motivo },
          pagos_sin_cobrar: [], pagos_sin_venta: [], ultimo_fallido: null,
        },
      }),
    )
    await espera(page).getByRole('button', { name: 'Revisar ahora' }).click()
    await expect(espera(page).getByTestId('qr-mensaje')).toHaveText(motivo)
    await expect(espera(page).getByText(motivo)).toHaveCount(1)
    await expect(espera(page)).not.toContainText('Mercado Pago no responde')
  } finally {
    await page.unroute('**/api/caja/ticket/cobro-qr')
    await limpiar(page, id)
  }
})

// Decisión 6, RN-21: los dos flags mp_* se editan con PIN.
test('cobroQR_configuracion: integración y vencimiento', async ({ page }) => {
  await abrirEmparejada(page)
  try {
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cobros-recibidos')
    const opciones = page.getByTestId('flags-cobros')
    const integracion = opciones.getByLabel('Integración con Mercado Pago')
    // Lienzo 00f4: el vencimiento es un selector de 5, 10 o 15 min («El QR de la caja dura»), ya no un campo en segundos.
    const dura = opciones.getByRole('radiogroup', { name: 'Duración del QR' })
    await expect(integracion).toBeEnabled()
    await expect(dura.getByRole('radio', { name: '10 min' })).toBeChecked()
    // Es una llave (`role="switch"`): se prende con clic.
    if ((await integracion.getAttribute('aria-checked')) !== 'true') await integracion.click()
    await dura.getByRole('radio', { name: '15 min' }).click()
    // Propuesta 0149: un solo «Guardar» por sección, arriba a la derecha.
    await page.getByTestId('cuenta-guardar').click()
    const pin = page.getByRole('dialog', { name: 'PIN del Dueño' })
    await pin.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
    await pin.getByRole('button', { name: 'Aceptar', exact: true }).click()
    await expect(pin).toHaveCount(0)
    await page.reload()
    // «Opciones y cuotas» no queda en la dirección: tras recargar se vuelve a abrir.
    await irASeccionConfiguracion(page, 'cobros-recibidos')
    await expect(integracion).toBeChecked()
    await expect(dura.getByRole('radio', { name: '15 min' })).toBeChecked()
  } finally {
    await guardarFlags(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
  }
})

// 429, RF-77, ADR 0028 (T-PC2-04): Mercado Pago pide esperar. Backend con
// POS_MP=falso: TEST-qr-limite5- responde 429 con Retry-After de 5 s en crear,
// consultar y cancelar. Los pasos de salida y de los 60 s inyectan el mensaje
// WS cobro_qr con la forma real (limitado, reintento_en) porque esperar 60 s
// de reloj no entra en una prueba de caja.
// Contrato de pantalla: dentro de esperando-qr, qr-mensaje (role=status, estilo
// aviso, nunca role=alert) dice «Mercado Pago pide esperar. Volvemos a consultar
// en N s.» con N que baja y nunca es negativo; «Ya pagó: cargar a mano» solo aparece con
// sin_conexion; al salir de la espera qr-mensaje queda vacío.
const TEXTO_ESPERA = /^Volvemos a revisar en \d+ segundos?\.$/
const MENSAJE_60S =
  'Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja.'

async function cobroActual(page: Page): Promise<Record<string, unknown>> {
  const r = await page.request.get('/api/caja/ticket/cobro-qr')
  expect(r.status(), await r.text()).toBe(200)
  const { cobro } = (await r.json()) as { cobro: Record<string, unknown> | null }
  expect(cobro).not.toBeNull()
  return cobro!
}

// El token de la cuenta pasa a uno que responde, para poder cancelar y dejar la caja libre.
async function liberarLimite(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-qr-vence-liberar', pin: PIN_E2E }))
  await expect
    .poll(async () => (await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))).status(), { timeout: 20_000 })
    .not.toBe(409)
  await limpiar(page, id)
}

test('cobroQR_429_aviso: muestra el aviso de espera (no de error) con cuenta regresiva y sin Manual', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-qr-limite5-aviso')
  try {
    await pedirQR(page, id)
    const mensaje = espera(page).getByTestId('qr-mensaje')
    await expect(mensaje).toHaveText(TEXTO_ESPERA)
    const segundos = async () => Number(/en (\d+) s/.exec((await mensaje.textContent()) ?? '')?.[1])
    expect(await segundos()).toBeLessThanOrEqual(5)
    expect(await segundos()).toBeGreaterThanOrEqual(0)
    // Es un aviso, no un error: sin alerta roja ni «no responde».
    await expect(espera(page).getByRole('alert')).toHaveCount(0)
    await expect(mensaje).not.toContainText('no responde')
    // Esperar un 429 no es un corte: sin Manual, y con los botones de siempre.
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)
    await expect(espera(page).getByRole('button', { name: 'Cancelar el cobro' })).toBeEnabled()
    await expect(espera(page).getByRole('button', { name: 'Revisar ahora' })).toHaveCount(0)
    await expect(espera(page).getByTestId('qr-cuenta-regresiva')).toHaveText(/^(10:00|9:[0-5]\d)$/)
    // Con la espera ya cumplida el número no pasa a negativo.
    await expect.poll(segundos, { timeout: 15_000 }).toBeLessThanOrEqual(1)
    await expect(mensaje).toHaveText(TEXTO_ESPERA)
  } finally {
    await liberarLimite(page, id)
  }
})

test('cobroQR_429_salida: al salir de la espera vuelve a «Que escanee el QR de la caja»', async ({ page }) => {
  test.setTimeout(60_000)
  let enviar: ((m: string) => void) | undefined
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    enviar = (m) => ws.send(m)
  })
  const id = await preparar(page, 'TEST-qr-limite5-salida')
  try {
    await pedirQR(page, id)
    await expect(espera(page).getByTestId('qr-mensaje')).toHaveText(TEXTO_ESPERA)
    const cobro = await cobroActual(page)
    enviar!(JSON.stringify({ tipo: 'cobro_qr', datos: { ...cobro, limitado: false, reintento_en: null, sin_conexion: false, mensaje: '' } }))
    await expect(espera(page).getByTestId('qr-mensaje')).toHaveText('')
    // Mientras Mercado Pago no toma el pedido dice que se está preparando (CHANGELOG, T-NUE-146).
    await expect(espera(page).getByRole('heading', { name: 'Preparando el cobro…' })).toBeVisible()
    const tomado = { ...cobro, estado: 'EsperandoPago' }
    enviar!(JSON.stringify({ tipo: 'cobro_qr', datos: { ...tomado, limitado: false, reintento_en: null, sin_conexion: false, mensaje: '' } }))
    await expect(espera(page).getByRole('heading', { name: 'Que escanee el QR de la caja' })).toBeVisible()
    await expect(espera(page).getByTestId('estado-espera-texto')).toContainText('Le aparece $13.000 en el celular.')
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)
    // El visor de PC-5 es otro: cobro_visor no mueve nada en la caja.
    enviar!(JSON.stringify({ tipo: 'cobro_visor', datos: { venta_id: cobro.venta_id, monto_centavos: 1_300_000, estado: 'Aprobado', vence_en: cobro.vence_en } }))
    // Marcador: un cobro_qr posterior con mensaje propio. Si ya se mostró, el cobro_visor
    // anterior (mismo canal, en orden) ya se procesó y no cambió nada.
    enviar!(JSON.stringify({ tipo: 'cobro_qr', datos: { ...tomado, limitado: false, reintento_en: null, sin_conexion: false, mensaje: 'marcador' } }))
    await expect(espera(page).getByTestId('qr-mensaje')).toHaveText('marcador')
    await expect(espera(page).getByRole('heading', { name: 'Que escanee el QR de la caja' })).toBeVisible()
  } finally {
    await liberarLimite(page, id)
  }
})

test('cobroQR_429_60s: a los 60 s aparece «Ya pagó: cargar a mano» como botón, con el mensaje nuevo', async ({ page }) => {
  test.setTimeout(60_000)
  let enviar: ((m: string) => void) | undefined
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    enviar = (m) => ws.send(m)
  })
  const id = await preparar(page, 'TEST-qr-limite5-60s')
  try {
    await pedirQR(page, id)
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)
    const cobro = await cobroActual(page)
    enviar!(JSON.stringify({ tipo: 'cobro_qr', datos: { ...cobro, limitado: true, sin_conexion: true, mensaje: MENSAJE_60S } }))
    const manual = espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })
    await expect(manual).toBeVisible()
    await expect(manual).toBeEnabled()
    await expect(espera(page).getByTestId('qr-mensaje')).toHaveText(MENSAJE_60S)
    // Operable con el mouse (ADR 0028): el clic pide pasar a Manual.
    const pedido = page.waitForRequest((r) => new URL(r.url()).pathname === '/api/caja/ticket/cobro-qr/manual')
    await manual.click()
    expect((await pedido).method()).toBe('POST')
  } finally {
    await liberarLimite(page, id)
  }
})

// RF-08: vence sin que Mercado Pago haya contestado nunca. Pudo haberse pagado: queda solo «revisá en Mercado Pago», sin
// «No se cobró», que invita a cobrar dos veces.
test('cobroQR_sinConfirmar: vencido sin respuesta no dice que no se cobró', async ({ page }) => {
  test.setTimeout(150_000)
  const id = await preparar(page, 'TEST-qr-caido-sinconfirmar')
  try {
    await guardarFlags(page, { mp_qr_vencimiento: 'PT30S' })
    await pedirQR(page, id)
    const aviso = page.getByTestId('aviso-qr-sin-venta')
    await expect(aviso).toContainText('No pudimos confirmar el cobro QR de $13.000: revisá en Mercado Pago.', { timeout: 100_000 })
    await expect(espera(page)).toHaveCount(0)
    // El ticket vuelve a la caja; recién ahí saldría el otro aviso.
    await expect(page.getByTestId('boton-cobrar')).toBeEnabled()
    await page.waitForTimeout(1_000)
    await expect(page.getByTestId('aviso-qr-no-cobrado')).toHaveCount(0)
    await expect(page.getByText('No se cobró')).toHaveCount(0)
    await aviso.getByRole('button', { name: 'Entendido' }).click()
    await expect(aviso).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// RF-77: Mercado Pago no responde → «Ya pagó: cargar a mano» y cobrar a mano.
test('cobroQR_manual: sin conexión se cobra a mano con el aviso', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-qr-caido-1')
  try {
    await pedirQR(page, id)
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click({ timeout: 30_000 })
    await expect(espera(page)).toHaveCount(0)
    await expect(dialogo(page).getByTestId('aviso-qr-manual')).toContainText('Mercado Pago no responde.')
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    expect((await resp).status()).toBe(200)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000')
  } finally {
    await limpiar(page, id)
  }
})

// Auditoría 2026-12-26, F-021 / U-005: «Sin conexión con el sistema.» quedaba en el cobro aunque la conexión ya
// hubiera vuelto. Al reconectar se va solo; el cobro sigue abierto, listo para pedir el QR de nuevo.
test('cobroQR_F021: el aviso de sin conexión se va del cobro cuando la conexión vuelve', async ({ page }) => {
  test.setTimeout(90_000)
  const sockets: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    sockets.push(ws)
  })
  const id = await preparar(page, 'TEST-qr-f021')
  try {
    await elegirQR(page, id)
    // El pedido del QR no llega al sistema.
    await page.route('**/api/caja/ticket/cobro-qr', (ruta) => (ruta.request().method() === 'POST' ? ruta.abort('connectionfailed') : ruta.fallback()))
    await page.getByTestId('boton-confirmar-cobro').click()
    const aviso = dialogo(page).getByText('Sin conexión con el sistema.')
    await expect(aviso).toBeVisible()
    await page.unroute('**/api/caja/ticket/cobro-qr')

    // Se corta la conexión en vivo y vuelve sola.
    await sockets.at(-1)!.close()
    await expect.poll(() => sockets.length, { timeout: 30_000 }).toBeGreaterThan(1)
    await esperarConectada(page)
    await expect(aviso).toHaveCount(0)
    await expect(dialogo(page)).toBeVisible()
    await expect(espera(page)).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})
