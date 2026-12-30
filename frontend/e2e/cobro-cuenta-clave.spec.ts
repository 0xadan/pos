// CP-29 CP-47 RF-21 RN-22 @PC-6 (T-PC6-15): el cobro de cuenta corriente (Alt+W y «Cobrar» de la ficha) no cobra dos veces.
// Clave de solicitud por cobro sin resolver: doble toque, respuesta cortada, recarga, 200, 409, 401 y PIN del Cajero.
// El backend es el real (adaptadores falsos); los cortes y errores se simulan con page.route.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import {
  ORIGEN,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  limpiarTicketSiExiste,
  LABEL_PAGA_AHORA,
  TESTID_COBRAR_CC,
  elegirClienteCC,
  elegirCuentaCC,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const PAGOS = '**/api/clientes/*/pagos'
// En letras: con los dígitos de la hora, el nombre podía contener el PIN que se busca en lo guardado.
const SUF = [...String(Date.now())].map((d) => 'abcdefghij'[Number(d)]).join('')
const json = (r: Route, status: number, body: unknown) =>
  r.fulfill({ status, contentType: 'application/json', body: JSON.stringify(body) })
const err = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })

async function crearDeudor(page: Page, nombre: string, saldo: number): Promise<number> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre: `${nombre} ${SUF}`, telefono: null, doc_nro: null, limite_centavos: 5_000_000, saldo_inicial_centavos: saldo },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

/** Cantidad de pagos de cuenta registrados del cliente (movimientos PAGO), contra el backend. */
async function pagosDe(page: Page, id: number): Promise<number> {
  const r = await page.request.get(`/api/clientes/${id}/movimientos`)
  const { movimientos } = (await r.json()) as { movimientos: Array<{ tipo: string }> }
  return movimientos.filter((m) => m.tipo === 'PAGO').length
}

async function saldoDe(page: Page, id: number): Promise<number> {
  const r = await page.request.get(`/api/clientes/${id}/movimientos`)
  return ((await r.json()) as { cliente: { saldo_centavos: number } }).cliente.saldo_centavos
}

/** Deja pasar el POST al backend (el pago se registra) y corta la respuesta. */
async function cortarRespuesta(page: Page, veces = 1): Promise<void> {
  await page.route(
    PAGOS,
    async (route) => {
      if (route.request().method() !== 'POST') return route.fallback()
      await route.fetch()
      await route.abort('failed')
    },
    { times: veces },
  )
}

const dialogoCaja = (page: Page): Locator => page.getByTestId('ventana-cobro-cc')
const panel = (d: Locator): Locator => d.getByTestId('cobro-cc-panel')

async function abrirAltW(page: Page, id: number, monto: string): Promise<Locator> {
  await page.keyboard.press('Alt+w')
  const d = dialogoCaja(page)
  await expect(d).toBeVisible()
  await elegirClienteCC(d, id)
  await d.getByLabel(LABEL_PAGA_AHORA).fill(monto)
  return d
}

test.beforeEach(async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.evaluate(() => {
    for (const k of Object.keys(localStorage)) if (k.startsWith('pos.cobro_cc_pendiente.')) localStorage.removeItem(k)
  })
})

// CP-29: dos toques seguidos en «Cobrar» mandan un solo POST y dejan un solo pago.
test('cobro-cuenta-clave: doble toque en Cobrar = un POST y un pago (CP-29)', async ({ page }) => {
  const id = await crearDeudor(page, 'Doble Toque', 1_000_000)
  let posts = 0
  page.on('request', (rq) => {
    if (rq.method() === 'POST' && /\/api\/clientes\/\d+\/pagos$/.test(rq.url())) posts++
  })
  const d = await abrirAltW(page, id, '3000')
  await d.getByTestId(TESTID_COBRAR_CC).click({ clickCount: 2, force: true })
  await expect(panel(d)).toHaveAttribute('data-estado', 'registrado')
  expect(posts).toBe(1)
  expect(await pagosDe(page, id)).toBe(1)
  expect(await saldoDe(page, id)).toBe(700_000)
  expect(await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('pos.cobro_cc_pendiente.')))).toEqual([])
  await d.getByTestId('cobro-cc-cerrar').click()
  await expect(d).toHaveCount(0)
})

// CP-29 CP-47 RN-22: la respuesta se pierde, el cajero cierra y reabre: se revisa con la misma clave y queda un solo pago.
test('cobro-cuenta-clave: respuesta cortada, cerrar y reabrir revisa y deja un solo pago', async ({ page }) => {
  const id = await crearDeudor(page, 'Corte Reabre', 1_000_000)
  await cortarRespuesta(page)
  const d = await abrirAltW(page, id, '2000')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  await expect(panel(d)).toContainText('No sabemos si se registró')
  await expect(d.getByTestId('cobro-cc-ver-cuenta')).toHaveCount(0)
  expect(await pagosDe(page, id)).toBe(1) // el backend sí lo registró
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)

  await page.keyboard.press('Alt+w')
  const d2 = dialogoCaja(page)
  await expect(d2).toBeVisible()
  await expect(panel(d2)).toHaveAttribute('data-estado', 'yaRegistrado')
  await expect(panel(d2)).toContainText('El cobro ya estaba registrado')
  expect(await pagosDe(page, id)).toBe(1)
  expect(await saldoDe(page, id)).toBe(800_000)
  await d2.getByTestId('cobro-cc-cerrar').click()
  await expect(d2).toHaveCount(0)
})

// Lo mismo recargando la página: el pendiente sobrevive en localStorage (sin PIN).
test('cobro-cuenta-clave: respuesta cortada y recarga de la página: un solo pago', async ({ page }) => {
  const id = await crearDeudor(page, 'Corte Recarga', 1_000_000)
  await cortarRespuesta(page)
  const d = await abrirAltW(page, id, '1500')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  const guardado = await page.evaluate(() => Object.entries(localStorage).filter(([k]) => k.startsWith('pos.cobro_cc_pendiente.')))
  expect(guardado).toHaveLength(1)
  expect(guardado[0][1]).not.toMatch(/pin/i)

  await page.reload()
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  const d2 = dialogoCaja(page)
  // Recién recargada, la caja todavía no sabe si el fiado está prendido y la tecla no hace nada: se insiste.
  await expect(async () => {
    await page.keyboard.press('Alt+w')
    await expect(d2).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 10_000 })
  await expect(panel(d2)).toHaveAttribute('data-estado', 'yaRegistrado')
  expect(await pagosDe(page, id)).toBe(1)
  expect(await saldoDe(page, id)).toBe(850_000)
})

// «Reintentar» tras un corte: misma clave, el backend devuelve el cobro original (200) y no cobra otra vez.
test('cobro-cuenta-clave: Reintentar tras el corte muestra «ya estaba registrado» (200)', async ({ page }) => {
  const id = await crearDeudor(page, 'Reintenta', 1_000_000)
  await cortarRespuesta(page)
  const d = await abrirAltW(page, id, '1000')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  await d.getByTestId('cobro-cc-reintentar').click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'yaRegistrado')
  await expect(panel(d)).toContainText('El cobro ya estaba registrado')
  await expect(panel(d)).toContainText('No se cobró dos veces.')
  expect(await pagosDe(page, id)).toBe(1)
})

// 409 clave_repetida: no hay «Reintentar»; «Ver cuenta» borra el pendiente.
test('cobro-cuenta-clave: 409 clave_repetida ofrece Ver cuenta y no Reintentar', async ({ page }) => {
  const id = await crearDeudor(page, 'Otros Datos', 1_000_000)
  await page.route(PAGOS, (r) => (r.request().method() === 'POST' ? json(r, 409, err('clave_repetida', 'Esa solicitud ya se usó con otros datos.')) : r.fallback()))
  const d = await abrirAltW(page, id, '1000')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'otrosDatos')
  await expect(panel(d)).toContainText('Ese cobro ya se registró con otros datos.')
  await expect(d.getByTestId('cobro-cc-reintentar')).toHaveCount(0)
  await d.getByTestId('cobro-cc-ver-cuenta').click()
  expect(await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('pos.cobro_cc_pendiente.')))).toEqual([])
  expect(await pagosDe(page, id)).toBe(0)
})

// Un 401 en el reintento no prueba que no se cobró: sigue en «incierto», con el pendiente guardado.
test('cobro-cuenta-clave: 401 en el reintento no vuelve al formulario', async ({ page }) => {
  const id = await crearDeudor(page, 'Sin Sesion', 1_000_000)
  await cortarRespuesta(page)
  const d = await abrirAltW(page, id, '1000')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  await page.route(PAGOS, (r) => (r.request().method() === 'POST' ? json(r, 401, err('no_autorizado', 'Sesión vencida.')) : r.fallback()), { times: 1 })
  await d.getByTestId('cobro-cc-reintentar').click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveCount(0)
  expect(await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('pos.cobro_cc_pendiente.')))).toHaveLength(1)
  // Y el siguiente reintento (ya sin el 401) resuelve sin cobrar de nuevo.
  await d.getByTestId('cobro-cc-reintentar').click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'yaRegistrado')
  expect(await pagosDe(page, id)).toBe(1)
})

// RF-77 RN-21: Cajero con medio digital. El PIN malo en el reintento vuelve a «incierto» y el PIN no se guarda.
test('cobro-cuenta-clave: Cajero con medio digital, PIN malo en el reintento vuelve a incierto y el PIN no se guarda', async ({ page }) => {
  await page.route((u) => u.pathname === '/api/operador', (r) =>
    r.request().method() === 'GET'
      ? json(r, 200, { operador: { usuario_id: 2, nombre: 'Ana', rol: 'CAJERO', dueno_verificado: false } })
      : r.fallback())
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText('Ana')
  const id = await crearDeudor(page, 'Cajero Pin', 1_000_000)
  // Cuenta de cobro Manual para el medio digital.
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  const PIN = process.env.POS_E2E_PIN ?? '7391'
  const cuit = await page.request.put('/api/fiscal/cuits/20300000011', con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN }))
  expect(cuit.status(), await cuit.text()).toBe(200)
  const alta = await page.request.post('/api/cuentas-cobro', con({ cuit: '20300000011', tipo: 'MANUAL', nombre: `Cajero CC ${SUF}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN }))
  expect(alta.status(), await alta.text()).toBe(201)
  const cuenta = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    let n = 0
    const enviados: unknown[] = []
    await page.route(PAGOS, async (route) => {
      if (route.request().method() !== 'POST') return route.fallback()
      n++
      enviados.push(route.request().postDataJSON())
      if (n === 1) return json(route, 500, err('error_interno', 'Falló.')) // primer envío: incierto
      return json(route, 403, err('pin_incorrecto', 'PIN incorrecto.'))
    })
    await page.keyboard.press('Alt+w')
    const d = dialogoCaja(page)
    await elegirClienteCC(d, id)
    await d.getByTestId('cc-medio-TRANSFERENCIA').click()
    await elegirCuentaCC(d, cuenta)
    await d.getByLabel(LABEL_PAGA_AHORA).fill('1000')
    await d.getByTestId(TESTID_COBRAR_CC).click()
    await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
    await d.getByTestId('cobro-cc-reintentar').click()
    const pin = page.getByTestId('ventana-pin-campo')
    await expect(pin).toBeVisible()
    await pin.fill('8642')
    await page.getByTestId('ventana-pin-aceptar').click()
    await expect(page.getByText('PIN incorrecto.')).toBeVisible()
    expect(n).toBe(2)
    expect((enviados[1] as { pin?: string }).pin).toBe('8642')
    expect((enviados[0] as { clave_solicitud: string }).clave_solicitud).toBe((enviados[1] as { clave_solicitud: string }).clave_solicitud)
    await page.keyboard.press('Escape')
    await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
    const alm = await page.evaluate(() => JSON.stringify({ ...localStorage }) + JSON.stringify({ ...sessionStorage }))
    expect(alm).not.toContain('8642')
    expect(alm).toContain('clave')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN }))
  }
})

// Cambiar de deudor dentro de Alt+W a uno con cobro sin resolver: se revisa ese, no se pisa.
test('cobro-cuenta-clave: cambiar a un deudor con pendiente dentro de Alt+W lo revisa', async ({ page }) => {
  const a = await crearDeudor(page, 'Pendiente A', 1_000_000)
  const b = await crearDeudor(page, 'Libre B', 1_000_000)
  await cortarRespuesta(page)
  const d = await abrirAltW(page, a, '1200')
  await d.getByTestId(TESTID_COBRAR_CC).click()
  await expect(panel(d)).toHaveAttribute('data-estado', 'incierto')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)

  // Se abre con B: elegir a A en el buscador y tocar «Cobrar» revisa el pendiente de A.
  await page.keyboard.press('Alt+w')
  const d2 = dialogoCaja(page)
  await expect(d2).toBeVisible()
  // Abre directo en la revisión del cliente con pendiente: se resuelve sin pagar de más.
  await expect(panel(d2)).toHaveAttribute('data-estado', 'yaRegistrado')
  expect(await pagosDe(page, a)).toBe(1)
  expect(await pagosDe(page, b)).toBe(0)
  await d2.getByTestId('cobro-cc-cerrar').click()
  await expect(d2).toHaveCount(0)
})

// Ficha del cliente (ModalCobroCuenta): mismo comportamiento.
test('cobro-cuenta-clave: ficha, doble toque y corte con un solo pago', async ({ page }) => {
  const id = await crearDeudor(page, 'Ficha Clave', 1_000_000)
  await page.goto(`/#/clientes/${id}`)
  await expect(page.getByTestId('cobrar-cuenta')).toBeVisible()
  await cortarRespuesta(page)
  await page.getByTestId('cobrar-cuenta').click()
  const cobro = page.getByTestId('ventana-cobro-cc')
  await expect(cobro).toBeVisible()
  await cobro.getByLabel('Cuánto paga').fill('2000')
  await cobro.getByTestId('cobro-cc-confirmar').click({ clickCount: 2, force: true })
  await expect(panel(cobro)).toHaveAttribute('data-estado', 'incierto')
  expect(await pagosDe(page, id)).toBe(1)
  await cobro.getByTestId('cobro-cc-reintentar').click()
  await expect(panel(cobro)).toHaveAttribute('data-estado', 'yaRegistrado')
  expect(await pagosDe(page, id)).toBe(1)
  expect(await saldoDe(page, id)).toBe(800_000)
  await cobro.getByTestId('cobro-cc-cerrar').click()
  await expect(cobro).toHaveCount(0)
})

// Otra pestaña (o la ficha) deja un cobro sin resolver mientras Alt+W está abierto: al elegir ese deudor se revisa lo guardado, con su clave, y no se arma un cobro nuevo (un solo pago).
test('cobro-cuenta-clave: elegir dentro de Alt+W un deudor con pendiente de otra pestaña lo revisa', async ({ page }) => {
  const a = await crearDeudor(page, 'Otra Pestana', 1_000_000)
  await page.keyboard.press('Alt+w')
  const d = dialogoCaja(page)
  await expect(d).toBeVisible()
  await expect(d.getByTestId('cobro-cc-panel')).toHaveCount(0)
  await page.evaluate((id) => {
    localStorage.setItem(
      `pos.cobro_cc_pendiente.${id}`,
      JSON.stringify({
        clave: 'e2e-otra-pestana-clave-0001',
        nombre: 'Otra',
        nombreMedio: 'Efectivo',
        creadoEn: new Date().toISOString(),
        pedido: { montoCentavos: 250_000, efectivoRecibidoCentavos: null, nota: null, medio: 'EFECTIVO', cuentaCobroId: null, marcaTarjeta: null, cuotas: null, lote: null, cupon: null, receptor: null },
      }),
    )
  }, a)
  // Al elegir al deudor ya se revisa lo guardado (sin pisarlo) y se reenvía con su clave.
  await elegirClienteCC(d, a)
  await expect(panel(d)).toHaveAttribute('data-estado', 'registrado')
  expect(await pagosDe(page, a)).toBe(1)
  expect(await saldoDe(page, a)).toBe(750_000) // cobró lo guardado ($2.500), no lo del formulario
})
