// T-NUE-154 y T-NUE-155. RN-03 RN-12 RN-15 RF-08 RF-77: una transferencia no confirma dos ventas, ni una venta y una deuda (RF-21). Con otro cobro del mismo importe en
// la misma cuenta se pregunta «¿Es la misma transferencia?» (láminas K-Transferencia-repetida y 04e). MP falso.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import {
  LABEL_PAGA_AHORA, ORIGEN, PIN_E2E, PUERTO_E2E, TESTID_COBRAR_CC, TITULO_COBRO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros, contarTonosError, elegirClienteCC, elegirCuenta, elegirCuentaCC,
  escanearConLector, esperarConectada, limpiarTicketSiExiste, tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20123456786'
const EAN = '7798001023960'
const PRODUCTO = 'Aceite Bidón Repetida'
const PRECIO = 1_310_000
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const COBRAR = '/api/caja/ticket/cobrar'
const CONFIRMAR = '/api/caja/ticket/cobro-transferencia/confirmar'

async function post(page: Page, ruta: string, data: object, estado = 200): Promise<Record<string, unknown>> {
  const r = await page.request.post(ruta, con(data))
  expect(r.status(), `${ruta}: ${await r.text()}`).toBe(estado)
  return (await r.json()) as Record<string, unknown>
}

async function integracion(page: Page, prendida: boolean): Promise<void> {
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, mp_integracion_enabled: prendida }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

/** Cuenta nueva (con Mercado Pago falso si hay token) y una primera venta ya cobrada a mano en ella. */
async function preparar(page: Page, token: string | null): Promise<{ cuenta: number; ticket: number }> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await integracion(page, token !== null)
  const { cuits } = (await (await page.request.get('/api/cuits?incluir_bajas=1')).json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  const alta = await post(page, '/api/cuentas-cobro', {
    cuit: CUIT, tipo: 'MANUAL', nombre: `Repetida ${Date.now()}`, alias: `repetida.${Date.now()}.mp`, cvu: null, terminal_id: null,
    admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
  }, 201)
  const cuenta = (alta.cuenta as { id: number }).id
  if (token !== null) await post(page, `/api/cuentas-cobro/${cuenta}/mp`, { token: `${token}-${Date.now()}`, pin: PIN_E2E })
  await asegurarProducto(page, { nombre: PRODUCTO, precioCentavos: PRECIO, codigos: [{ codigo: EAN }] })
  await post(page, '/api/caja/ticket/escanear', { codigo: EAN, origen: 'lector', multiplicador: 1 })
  const r = await post(page, COBRAR, { pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: PRECIO, cuenta_cobro_id: cuenta }], pin: PIN_E2E })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  return { cuenta, ticket: (r.venta as { numero_ticket: number }).numero_ticket }
}

async function limpiar(page: Page, cuenta: number): Promise<void> {
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await limpiarTicketSiExiste(page)
  await page.request.post(`/api/cuentas-cobro/${cuenta}/mp/quitar`, con({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
  await integracion(page, false)
}

const pregunta = (page: Page) => page.getByRole('dialog', { name: '¿Es la misma transferencia?' })
const cobro = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const foto = async (page: Page, nombre: string) => {
  if (process.env.POS_CAPTURAS) await page.screenshot({ path: `${process.env.POS_CAPTURAS}/${nombre}.png` })
}
const pedidos = (page: Page, ruta: string): unknown[] => {
  const vistos: unknown[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === ruta) vistos.push(r.postDataJSON())
  })
  return vistos
}

async function abrirTransferencia(page: Page, cuenta: number): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.100')
  await page.getByTestId('boton-cobrar').click()
  await cobro(page).getByTestId('medio-transferencia').click()
  await elegirCuenta(cobro(page).getByTestId('cobro-transferencia'), cuenta)
}

test('a mano: pregunta, ni Enter ni el lector eligen, Esc vuelve y «Es otra» cobra', async ({ page }) => {
  const { cuenta, ticket } = await preparar(page, null)
  try {
    const mandados = pedidos(page, COBRAR)
    await abrirTransferencia(page, cuenta)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(pregunta(page)).toContainText('Ya hay un cobro por transferencia de $13.100 en esta cuenta:')
    await expect(pregunta(page).getByTestId('transferencia-parecida')).toHaveText(new RegExp(`Venta ${ticket}.*Cargado a mano.*hoy \\d{2}:\\d{2}`))
    await foto(page, 'repetida-a-mano')

    await page.waitForTimeout(150)
    await page.keyboard.press('Enter')
    const tonos = await tonosError(page)
    await page.waitForTimeout(150)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
    await expect(pregunta(page)).toBeVisible()
    expect(mandados).toHaveLength(1)

    await page.waitForTimeout(150)
    await page.keyboard.press('Escape')
    await expect(pregunta(page)).toHaveCount(0)
    await expect(cobro(page)).toBeVisible() // el cobro sigue abierto, sin cobrar
    expect(mandados).toHaveLength(1)

    await page.getByTestId('boton-confirmar-cobro').click()
    await pregunta(page).getByRole('button', { name: 'Es otra: cobrar' }).click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.100')
    expect(mandados).toHaveLength(3)
    expect((mandados[2] as { transferencias_vistas: string[] }).transferencias_vistas).toHaveLength(1)
  } finally {
    await limpiar(page, cuenta)
  }
})

test('esperando: «Es la misma» deja la espera y con Tab y Enter se dice que es otra', async ({ page }) => {
  test.setTimeout(90_000)
  const { cuenta } = await preparar(page, 'TEST-transf-una')
  try {
    const mandados = pedidos(page, CONFIRMAR)
    await abrirTransferencia(page, cuenta)
    await page.getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-transferencia')
    await expect(espera.getByTestId('transf-tarjeta')).toHaveCount(1, { timeout: 30_000 })
    await espera.getByRole('button', { name: 'Confirmar esta transferencia' }).click()
    await expect(pregunta(page)).toBeVisible()
    await foto(page, 'repetida-espera')
    await page.waitForTimeout(150)
    await page.keyboard.press('Enter') // en la espera, Enter confirma: con la pregunta encima no
    await page.waitForTimeout(300)
    expect(mandados).toHaveLength(1)
    await pregunta(page).getByRole('button', { name: 'Es la misma: volver' }).click()
    await expect(pregunta(page)).toHaveCount(0)
    await expect(espera).toBeVisible()
    await expect(espera.getByRole('alert')).toHaveCount(0)

    // Esc cierra solo la pregunta: no cuenta como el primer Esc de la espera.
    await espera.getByRole('button', { name: 'Confirmar esta transferencia' }).click()
    await expect(pregunta(page)).toBeVisible()
    await page.waitForTimeout(150)
    await page.keyboard.press('Escape')
    await expect(pregunta(page)).toHaveCount(0)
    await expect(espera).toBeVisible()
    await expect(espera.getByRole('alert')).toHaveCount(0)
    expect(mandados).toHaveLength(2)

    await espera.getByRole('button', { name: 'Confirmar esta transferencia' }).click()
    await expect(pregunta(page)).toBeVisible()
    await page.waitForTimeout(150)
    const otra = pregunta(page).getByRole('button', { name: 'Es otra: cobrar' })
    for (let i = 0; i < 4 && !(await otra.evaluate((b) => b === document.activeElement)); i++) await page.keyboard.press('Tab', { delay: 60 })
    await expect(otra).toBeFocused()
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.100')
    await expect(espera).toHaveCount(0)
    expect(mandados).toHaveLength(4)
  } finally {
    await limpiar(page, cuenta)
  }
})

async function celularDeCajero(page: Page, browser: Browser): Promise<{ t: Page; context: BrowserContext }> {
  await bajarCajeros(page)
  const azar = () => Math.floor(Math.random() * 1_000_000)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[azar() % 10]).join('')
  await post(page, '/api/usuarios', { nombre: cajero, pin_cajero: '4321', pin: PIN_E2E }, 201)
  const context = await browser.newContext({ baseURL: `http://127.0.0.1:${PUERTO_E2E + 100}`, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, serviceWorkers: 'block' })
  const t = await context.newPage()
  const { enlace } = await post(page, '/api/dispositivos/codigo', { pin: PIN_E2E }, 201)
  await t.goto(enlace as string)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${azar()}`)
  await t.getByRole('button', { name: 'Vincular', exact: true }).click()
  await t.getByRole('button', { name: 'Seguir sin instalar' }).click()
  await t.getByRole('radio', { name: new RegExp(`^${cajero}\\b`) }).click()
  await t.getByLabel(/^PIN de /).fill('4321')
  await t.keyboard.press('Enter')
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toBeVisible()
  return { t, context }
}

/** Un cliente que debe el precio de la venta dos veces. */
async function deudor(page: Page): Promise<{ id: number; nombre: string }> {
  const nombre = `Deudor Repetida ${Date.now()}`
  const r = await post(page, '/api/clientes', { nombre, telefono: null, doc_nro: null, limite_centavos: 5_000_000, saldo_inicial_centavos: 2 * PRECIO }, 201)
  return { id: (r.cliente as { id: number }).id, nombre }
}

async function cobrosDe(page: Page, id: number): Promise<number> {
  const { movimientos } = (await (await page.request.get(`/api/clientes/${id}/movimientos`)).json()) as { movimientos: Array<{ tipo: string }> }
  return movimientos.filter((m) => m.tipo === 'PAGO').length
}

const ventanaCC = (page: Page) => page.getByTestId('ventana-cobro-cc')

test('deuda en la caja, a mano: ni Enter ni el lector eligen, Esc vuelve al cobro y «Es otra» cobra', async ({ page }) => {
  const { cuenta, ticket } = await preparar(page, null)
  try {
    const { id } = await deudor(page)
    const mandados = pedidos(page, `/api/clientes/${id}/pagos`)
    await page.keyboard.press('Alt+w')
    const v = ventanaCC(page)
    await elegirClienteCC(v, id)
    await v.getByLabel(LABEL_PAGA_AHORA).fill('13100')
    await v.getByTestId('cc-medio-TRANSFERENCIA').click()
    await elegirCuentaCC(v, cuenta)
    await v.getByTestId(TESTID_COBRAR_CC).click()
    await expect(pregunta(page)).toContainText('Ya hay un cobro por transferencia de $13.100 en esta cuenta:')
    await expect(pregunta(page).getByTestId('transferencia-parecida')).toHaveText(new RegExp(`Venta ${ticket}.*Cargado a mano`))
    await foto(page, 'repetida-deuda')

    await page.waitForTimeout(150)
    await page.keyboard.press('Enter')
    await page.waitForTimeout(150)
    await escanearConLector(page, EAN)
    await page.waitForTimeout(150)
    await expect(pregunta(page)).toBeVisible()
    expect(mandados).toHaveLength(1)

    await page.keyboard.press('Escape')
    await expect(pregunta(page)).toHaveCount(0)
    await expect(v.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('13.100') // el cobro sigue abierto, sin cobrar
    await expect(v.getByRole('alert')).toHaveCount(0)
    expect(await cobrosDe(page, id)).toBe(0)

    await v.getByTestId(TESTID_COBRAR_CC).click()
    await pregunta(page).getByRole('button', { name: 'Es otra: cobrar' }).click()
    await expect(v.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    expect(mandados).toHaveLength(3)
    expect((mandados[2] as { transferencias_vistas: string[] }).transferencias_vistas).toHaveLength(1)
    expect(await cobrosDe(page, id)).toBe(1)
  } finally {
    await limpiar(page, cuenta)
  }
})

test('deuda en la ficha, esperando: Enter no elige, Esc deja la espera y «Es otra» cobra', async ({ page }) => {
  test.setTimeout(90_000)
  const { cuenta } = await preparar(page, 'TEST-transf-una')
  try {
    const { id } = await deudor(page)
    const mandados: unknown[] = []
    page.on('request', (r) => {
      if (r.method() === 'POST' && /\/transferencia\/\d+\/confirmar$/.test(r.url())) mandados.push(r.postDataJSON())
    })
    await page.goto(`/#/clientes/${id}`)
    await page.getByTestId('cobrar-cuenta').click()
    const v = ventanaCC(page)
    await v.getByTestId('cc-medio-TRANSFERENCIA').click()
    await elegirCuentaCC(v, cuenta)
    await v.getByLabel(LABEL_PAGA_AHORA).fill('13100')
    await v.getByRole('button', { name: 'Esperar transferencia' }).click()
    const confirmar = v.getByTestId('cc-espera-confirmar')
    await expect(confirmar).toBeEnabled({ timeout: 30_000 })
    // Esc con la confirmación en viaje no cierra el cobro: la pregunta quedaría sin su ventana.
    let soltar!: () => void
    const viaje = new Promise<void>((r) => (soltar = r))
    await page.route(/\/transferencia\/\d+\/confirmar$/, async (r) => {
      await viaje
      await r.continue()
    }, { times: 1 })
    await confirmar.click()
    await expect.poll(() => mandados.length).toBe(1)
    await page.keyboard.press('Escape')
    soltar()
    await expect(pregunta(page)).toBeVisible()
    await expect(v).toBeVisible()
    await foto(page, 'repetida-deuda-ficha')
    // Una lectura con el foco en «Es otra» tampoco elige (RN-15).
    await pregunta(page).getByRole('button', { name: 'Es otra: cobrar' }).focus()
    await escanearConLector(page, EAN)
    await page.waitForTimeout(300)
    await expect(pregunta(page)).toBeVisible()
    expect(mandados).toHaveLength(1)
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.waitForTimeout(150)
    await page.keyboard.press('Enter')
    await page.waitForTimeout(300)
    expect(mandados).toHaveLength(1)
    await page.keyboard.press('Escape')
    await expect(pregunta(page)).toHaveCount(0)
    await expect(confirmar).toBeEnabled()
    expect(await cobrosDe(page, id)).toBe(0)

    await confirmar.click()
    await pregunta(page).getByRole('button', { name: 'Es otra: cobrar' }).click()
    await expect(v.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    expect(mandados).toHaveLength(3)
    expect(await cobrosDe(page, id)).toBe(1)
  } finally {
    await limpiar(page, cuenta)
  }
})

test('deuda en el celular: Atrás no cobra y «Es otra» cobra con el mismo PIN', async ({ page, browser }) => {
  test.setTimeout(90_000)
  const { cuenta, ticket } = await preparar(page, null)
  const { t, context } = await celularDeCajero(page, browser)
  try {
    const { id } = await deudor(page)
    const mandados = pedidos(t, `/api/clientes/${id}/pagos`)
    await t.evaluate((i) => (location.hash = `#/mas/clientes/${i}/cobrar`), id)
    await t.locator('input[name="paga-deuda"]').fill('13100')
    await t.getByRole('button', { name: 'Transferencia' }).click()
    const nombre = ((await (await page.request.get('/api/cuentas-cobro')).json()) as { cuentas: Array<{ id: number; nombre: string }> }).cuentas.find((c) => c.id === cuenta)!.nombre
    const otras = t.locator('h2:has-text("Cuenta que cobra") + .panel button')
    if ((await otras.count()) > 0) {
      await otras.click()
      await t.getByRole('radio', { name: nombre }).click()
    }
    await expect(t.getByRole('main').getByText(nombre)).toBeVisible()
    const cargar = async () => {
      await t.locator('.pie-fijo-app').getByRole('button').last().click()
      await t.getByLabel('PIN del Dueño').fill(PIN_E2E)
      await t.getByRole('dialog', { name: 'Cargar a mano' }).getByRole('button', { name: 'Cargar a mano' }).click()
    }
    const dialogo = t.getByRole('alertdialog', { name: '¿Es la misma transferencia?' })
    await cargar()
    await expect(dialogo).toContainText(`Venta ${ticket}`)
    await foto(t, 'repetida-deuda-celular')
    await t.goBack()
    await expect(dialogo).toHaveCount(0)
    await expect(t.getByRole('dialog', { name: 'Cargar a mano' })).toHaveCount(0)
    expect(mandados).toHaveLength(1)
    expect(await cobrosDe(page, id)).toBe(0)

    await cargar()
    await dialogo.getByRole('button', { name: 'Es otra: cobrar' }).click()
    await expect(t.getByRole('heading', { name: 'Cobro hecho' })).toBeVisible()
    expect(mandados).toHaveLength(3)
    expect(await cobrosDe(page, id)).toBe(1)
  } finally {
    await context.close()
    const { dispositivos } = (await (await page.request.get('/api/dispositivos')).json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
    await bajarCajeros(page).catch(() => undefined)
    await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
    await limpiar(page, cuenta)
  }
})

test('celular: Atrás no cobra y «Es otra» cobra con el mismo PIN', async ({ page, browser }) => {
  test.setTimeout(90_000)
  const { cuenta, ticket } = await preparar(page, null)
  const { t, context } = await celularDeCajero(page, browser)
  let venta = 0
  try {
    const mandados = pedidos(t, COBRAR)
    await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Más', exact: true }).click()
    await t.getByRole('main').getByText('Vender', { exact: true }).click()
    await t.getByRole('button', { name: 'Buscar', exact: true }).click()
    await t.getByPlaceholder('Nombre o código').fill(PRODUCTO)
    const sumado = t.waitForResponse((r) => r.url().includes('/api/caja/ticket/') && r.request().method() === 'POST')
    await t.getByRole('button', { name: `Sumar ${PRODUCTO} al ticket` }).click()
    venta = ((await (await sumado).json()) as { venta: { id: number } }).venta.id
    await t.getByRole('button', { name: 'Cobrar', exact: true }).click()
    await t.getByRole('button', { name: 'Transferencia' }).click()
    // Con cuentas que dejaron otras pruebas hay que elegir la de esta.
    const nombre = ((await (await page.request.get('/api/cuentas-cobro')).json()) as { cuentas: Array<{ id: number; nombre: string }> }).cuentas.find((c) => c.id === cuenta)!.nombre
    const otras = t.locator('h2:has-text("Cuenta que cobra") + .panel button')
    if ((await otras.count()) > 0) {
      await otras.click()
      await t.getByRole('radio', { name: nombre }).click()
    }
    await expect(t.getByRole('main').getByText(nombre)).toBeVisible()
    const cargar = async () => {
      await t.locator('.pie-fijo-app').getByRole('button').last().click()
      await t.getByLabel('PIN del Dueño').fill(PIN_E2E)
      await t.getByRole('dialog', { name: 'Cargar a mano' }).getByRole('button', { name: 'Cargar a mano' }).click()
    }
    const dialogo = t.getByRole('alertdialog', { name: '¿Es la misma transferencia?' })
    await cargar()
    await expect(dialogo).toContainText(`Venta ${ticket}`)
    await expect(dialogo).toContainText('cargado a mano')
    await foto(t, 'repetida-celular')
    await t.goBack()
    await expect(dialogo).toHaveCount(0)
    await expect(t.getByRole('dialog', { name: 'Cargar a mano' })).toHaveCount(0)
    expect(mandados).toHaveLength(1)

    await cargar()
    await dialogo.getByRole('button', { name: 'Es otra: cobrar' }).click()
    await expect(t.getByRole('heading', { name: 'Venta hecha' })).toBeVisible()
    expect(mandados).toHaveLength(3)
  } finally {
    if (venta > 0) await page.request.post(`/api/caja/tickets-celular/${venta}/cancelar`, con({ motivo: 'limpieza e2e', cancelar_cobro: true })).catch(() => undefined)
    await context.close()
    const { dispositivos } = (await (await page.request.get('/api/dispositivos')).json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
    await bajarCajeros(page).catch(() => undefined)
    await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
    await limpiar(page, cuenta)
  }
})
