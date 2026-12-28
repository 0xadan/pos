// T-PC5-06 tanda 2: Configuración › Cuentas de cobro › «Comisiones» (RN-26, RN-21, RN-15; CP-67). Backend real con
// POS_MP=falso. Cada prueba crea su cuenta MANUAL (QR y Tarjeta) con un nombre único. Dibujos: CuentasCobroComisiones,
// Comisiones, ComisionesHistorial, ComisionesVacia, ComisionesTarjeta, ComisionesError, ComisionesErrorFecha y
// ComisionesPin. Nunca se le erra el PIN real al Dueño: el PIN malo se simula con page.route.
//
// Contrato de pantalla: botón `cuenta-comisiones-<id>` («Cambiar comisiones», en la ficha de `cuenta-cobro-<id>`; al lado,
// `cuenta-comision-qr` con lo que rige); modal `comisiones` («Comisiones · <cuenta>»);
// `comisiones-vista-{vigentes|historial}`, `comisiones-vigentes`, `comisiones-historial`, `comision-fila`;
// `comisiones-distintas`, `comision-distinta`, `comisiones-informada-error`, `comision-usar-<MEDIO>-<cuotas>` (propuesta 0132);
// `comision-medio-{TRANSFERENCIA|QR|TARJETA}`, `comision-cuotas`, `comision-valor`, `comision-desde`;
// `comision-medio-error`, `#comision-{cuotas|valor|desde}-error` (el del campo), `comisiones-error`, `comisiones-carga-error`, `comisiones-guardar`.
import { expect, test, type Page, type Request, type Route } from '@playwright/test'
import { writeFileSync, mkdirSync } from 'node:fs'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  ingresarPin,
  irAGestion,
  irASeccionConfiguracion,
  LABEL_PIN,
  tonosError,
  ventanaPin,
} from './ayudas'
import { bajarCajeros } from './ayudas'
import { OSC_POR_SONIDO } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT = '20123456786'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function crearCuenta(page: Page, medios = { qr: true, tarjeta: true }): Promise<{ id: number; nombre: string }> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const cuit = cuits.find((c) => c.cuit === CUIT)
  if (!cuit) {
    const r = await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(201)
  } else if (!cuit.activo) await page.request.post(`/api/cuits/${CUIT}/reactivar`, con({ pin: PIN_E2E }))
  const nombre = `Comis e2e ${Date.now()}${Math.floor(Math.random() * 1000)}`
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit: CUIT, tipo: 'MANUAL', nombre, alias: null, cvu: null, terminal_id: null, admite_transferencia: false, admite_qr: medios.qr, admite_tarjeta: medios.tarjeta, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { cuenta: { id: number } }).cuenta.id, nombre }
}

async function darDeBaja(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
}

interface FilaApi {
  id: number
  medio: string
  cuotas: number | null
  comision_pb: number
}
async function listaApi(page: Page, id: number): Promise<{ vigentes: FilaApi[]; historial: FilaApi[] }> {
  return (await (await page.request.get(`/api/cuentas-cobro/${id}/comisiones`)).json()) as { vigentes: FilaApi[]; historial: FilaApi[] }
}
async function cargarApi(page: Page, id: number, d: object): Promise<void> {
  const r = await page.request.post(`/api/cuentas-cobro/${id}/comisiones`, con({ ...d, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
}

/** Hoy y ayer en Buenos Aires, AAAA-MM-DD. */
function dia(offsetDias: number): string {
  const f = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' })
  return f.format(new Date(Date.now() + offsetDias * 86_400_000))
}
const ddmmaaaa = (iso: string): string => iso.split('-').reverse().join('/')

async function abrirModal(page: Page, c: { id: number; nombre: string }) {
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'cuentas-de-cobro')
  await page.getByTestId(`cuenta-cobro-${c.id}`).getByRole('button').click()
  await page.getByTestId(`cuenta-comisiones-${c.id}`).click()
  const modal = page.getByRole('dialog', { name: `Comisiones · ${c.nombre}` })
  await expect(modal).toBeVisible()
  return modal
}

function cuerposPost(page: Page, id: number): Array<Record<string, unknown>> {
  const cuerpos: Array<Record<string, unknown>> = []
  page.on('request', (r: Request) => {
    if (r.method() === 'POST' && r.url().endsWith(`/api/cuentas-cobro/${id}/comisiones`)) cuerpos.push(r.postDataJSON() as Record<string, unknown>)
  })
  return cuerpos
}

async function guardarConPin(page: Page, modal: ReturnType<Page['getByRole']>, id: number): Promise<Record<string, unknown>> {
  const pedido = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith(`/api/cuentas-cobro/${id}/comisiones`))
  await modal.getByTestId('comisiones-guardar').click()
  await ingresarPin(page)
  return (await pedido).postDataJSON() as Record<string, unknown>
}

test('la ficha de la cuenta abre «Comisiones» con «Cambiar comisiones»; vacía, el botón está apagado', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    const fila = page.getByTestId(`cuenta-cobro-${c.id}`)
    await fila.getByRole('button').click()
    await page.getByTestId(`cuenta-comisiones-${c.id}`).click()
    const modal = page.getByRole('dialog', { name: `Comisiones · ${c.nombre}` })
    await expect(modal.getByText('Todavía no hay comisiones.')).toBeVisible()
    await expect(modal.getByTestId('comisiones-guardar')).toBeDisabled()
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId(`cuenta-comisiones-${c.id}`)).toBeFocused()
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('alta de QR con 0,99: manda 99 pb, pide el PIN con su motivo y se ve en Vigentes e Historial', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('0,99')
    await modal.getByTestId('comisiones-guardar').click()
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText(`Guardar 0,99 % para QR en ${c.nombre} desde hoy.`)
    const pedido = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith(`/api/cuentas-cobro/${c.id}/comisiones`))
    await ingresarPin(page)
    expect((await pedido).postDataJSON()).toEqual({ medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: null, pin: PIN_E2E })
    const fila = modal.getByTestId('comisiones-vigentes').getByTestId('comision-fila')
    await expect(fila).toHaveText(new RegExp(`QR\\s*0,99 %\\s*${ddmmaaaa(dia(0))}`))
    await expect(modal.getByTestId('comision-valor')).toHaveValue('')
    await modal.getByTestId('comisiones-vista-historial').click()
    await expect(modal.getByTestId('comisiones-historial').getByTestId('comision-fila')).toHaveText(/QR\s*0,99 %\s*\d\d\/\d\d\/\d{4}\s*\d\d\/\d\d \d\d:\d\d/)
    expect((await listaApi(page, c.id)).historial).toHaveLength(1)
  } finally {
    await darDeBaja(page, c.id)
  }
})

// RN-26 RN-21: el POST llega al backend (guarda) pero la respuesta se pierde; no se reintenta a ciegas.
async function altaIncierta(page: Page, id: number, abortarSiguienteGet: boolean): Promise<void> {
  let pendienteGet = false
  await page.route(`**/api/cuentas-cobro/${id}/comisiones`, async (route) => {
    const m = route.request().method()
    if (m === 'POST') {
      await route.fetch()
      pendienteGet = abortarSiguienteGet
      return route.abort()
    }
    if (m === 'GET' && pendienteGet) {
      pendienteGet = false
      return route.abort()
    }
    return route.fallback()
  })
}

test('alta incierta (RN-26 RN-21): el POST guarda pero se corta la respuesta; se ve «Comisión guardada.» y hay una sola fila', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    await altaIncierta(page, c.id, false)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('0,99')
    await modal.getByTestId('comisiones-guardar').click()
    await ingresarPin(page)
    await expect(modal.getByText('Comisión guardada.')).toBeVisible()
    await expect(modal.getByTestId('comision-valor')).toHaveValue('')
    const lista = await listaApi(page, c.id)
    expect(lista.historial).toHaveLength(1)
    expect(lista.historial[0]).toMatchObject({ medio: 'QR', comision_pb: 99 })
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('alta incierta (RN-26 RN-21): si el GET siguiente también falla, guardar queda apagado y «Reintentar» resuelve igual', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    await altaIncierta(page, c.id, true)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('0,99')
    await modal.getByTestId('comisiones-guardar').click()
    await ingresarPin(page)
    await expect(modal.getByTestId('comisiones-carga-error')).toBeVisible()
    await expect(modal.getByTestId('comisiones-guardar')).toBeDisabled()
    await modal.getByRole('button', { name: 'Reintentar' }).click()
    await expect(modal.getByText('Comisión guardada.')).toBeVisible()
    await expect(modal.getByTestId('comisiones-vigentes').getByTestId('comision-fila')).toHaveCount(1)
    await expect(modal.getByTestId('comision-valor')).toHaveValue('')
    expect((await listaApi(page, c.id)).historial).toHaveLength(1)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('Tarjeta: 6 cuotas con 22,5 y sin cuotas con 3,25', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    await modal.getByTestId('comision-medio-TARJETA').click()
    await modal.getByTestId('comision-cuotas').fill('6')
    await modal.getByTestId('comision-valor').fill('22,5')
    expect(await guardarConPin(page, modal, c.id)).toEqual({ medio: 'TARJETA', cuotas: 6, comision_pb: 2250, vigente_desde: null, pin: PIN_E2E })
    const vig = modal.getByTestId('comisiones-vigentes')
    await expect(vig.getByText('Tarjeta · 6 cuotas')).toBeVisible()
    await expect(vig.getByText('22,5 %')).toBeVisible()
    await expect(modal.getByTestId('comision-cuotas')).toHaveValue('')
    await modal.getByTestId('comision-valor').fill('3,25')
    // ADR 0133: con el PIN bueno de recién, el Dueño quedó verificado: no sale la ventana y va sin PIN.
    const segundo = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith(`/api/cuentas-cobro/${c.id}/comisiones`))
    await modal.getByTestId('comisiones-guardar').click()
    expect((await segundo).postDataJSON()).toEqual({ medio: 'TARJETA', cuotas: null, comision_pb: 325, vigente_desde: null, pin: '' })
    await expect(vig.getByText('Tarjeta · 1 pago')).toBeVisible()
    await expect(vig.getByText('3,25 %')).toBeVisible()
    await expect(ventanaPin(page)).toHaveCount(0)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('error de rango: 150 se rechaza en la pantalla y no sale ningún POST; «0,999» se frena en «0,99»', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    const cuerpos = cuerposPost(page, c.id)
    const valor = modal.getByTestId('comision-valor')
    await modal.getByTestId('comision-medio-QR').click()
    await valor.pressSequentially('0,999')
    await expect(valor).toHaveValue('0,99')
    await valor.fill('150')
    await modal.getByTestId('comisiones-guardar').click()
    await expect(modal.locator('#comision-valor-error')).toHaveText('La comisión va de 0 % a 100 %.')
    await expect(valor).toHaveAttribute('aria-invalid', 'true')
    await expect(valor).toHaveAttribute('aria-describedby', 'comision-valor-error')
    await expect(ventanaPin(page)).toHaveCount(0)
    expect(cuerpos).toHaveLength(0)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('fecha anterior con filas cargadas: el backend la rechaza y va bajo «Vale desde»', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    await cargarApi(page, c.id, { medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: null })
    const modal = await abrirModal(page, c)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('1')
    await modal.getByTestId('comision-desde').fill(ddmmaaaa(dia(-1)))
    const antes = (await listaApi(page, c.id)).historial.length
    await guardarConPin(page, modal, c.id)
    await expect(modal.locator('#comision-desde-error')).toHaveText('Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.')
    await expect(modal.getByTestId('comision-desde')).toHaveAttribute('aria-invalid', 'true')
    expect((await listaApi(page, c.id)).historial).toHaveLength(antes)
    await expect(ventanaPin(page)).toHaveCount(0)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('fecha futura: queda en el Historial, no en Vigentes', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    await cargarApi(page, c.id, { medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: null })
    const modal = await abrirModal(page, c)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('1,5')
    await modal.getByTestId('comision-desde').fill(ddmmaaaa(dia(10)))
    await guardarConPin(page, modal, c.id)
    const historial = modal.getByTestId('comisiones-historial')
    await expect(historial).toBeVisible()
    await expect(historial.getByTestId('comision-fila').first()).toContainText(new RegExp(`1,5 %\\s*${ddmmaaaa(dia(10))}`))
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('PIN (RN-21): uno malo deja la ventanita abierta y cancelar no inserta nada', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('2')
    let primera = true
    await page.route(`**/api/cuentas-cobro/${c.id}/comisiones`, async (route: Route) => {
      if (route.request().method() === 'POST' && primera) {
        primera = false
        return route.fulfill({ status: 403, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } }) })
      }
      return route.continue()
    })
    await modal.getByTestId('comisiones-guardar').click()
    await ingresarPin(page, '0000')
    await expect(ventanaPin(page).getByRole('alert')).toContainText('PIN incorrecto.')
    expect((await listaApi(page, c.id)).historial).toHaveLength(0)
    await page.getByTestId('ventana-pin-cerrar').click()
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(modal).toBeVisible()
    expect((await listaApi(page, c.id)).historial).toHaveLength(0)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('cuenta dada de baja con el modal abierto: el aviso va en el renglón bajo el formulario', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  const modal = await abrirModal(page, c)
  await darDeBaja(page, c.id)
  await modal.getByTestId('comision-medio-QR').click()
  await modal.getByTestId('comision-valor').fill('2')
  await guardarConPin(page, modal, c.id)
  await expect(modal.getByTestId('comisiones-error')).toHaveText('Esa cuenta está dada de baja.')
})

test('lector (RN-15): una ráfaga con el foco en Comisión suena el error, deja el campo igual y no manda nada', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    const modal = await abrirModal(page, c)
    const cuerpos = cuerposPost(page, c.id)
    await modal.getByTestId('comision-medio-QR').click()
    const valor = modal.getByTestId('comision-valor')
    await valor.fill('1,5')
    await valor.focus()
    const antes = await tonosError(page)
    await escanearConLector(page, '0412') // el lector necesita 4 caracteres (LARGO_MINIMO_LECTURA)
    await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
    await expect(valor).toHaveValue('1,5')
    await expect(ventanaPin(page)).toHaveCount(0)
    expect(cuerpos).toHaveLength(0)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('carga fallida: panel con «Reintentar» y, al volver el servidor, aparecen las filas', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  try {
    await cargarApi(page, c.id, { medio: 'QR', cuotas: null, comision_pb: 99, vigente_desde: null })
    const patron = `**/api/cuentas-cobro/${c.id}/comisiones`
    await page.route(patron, (route) => (route.request().method() === 'GET' ? route.fulfill({ status: 500, contentType: 'application/json', body: '{}' }) : route.continue()))
    const modal = await abrirModal(page, c)
    await expect(modal.getByTestId('comisiones-carga-error')).toContainText('No se pudieron cargar las comisiones.')
    await page.unroute(patron)
    await modal.getByRole('button', { name: 'Reintentar' }).click()
    await expect(modal.getByTestId('comisiones-vigentes').getByTestId('comision-fila')).toHaveCount(1)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('el Cajero no ve «Comisiones»', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/\d/g, 'x')}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario.id
  const dueno = ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios.find((u) => u.rol === 'DUENO')!.id
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajero, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    await esperarConectada(page)
    // El menú del Cajero no tiene «Configuración» (C-Venta): se entra por la dirección.
    await page.goto('/#/configuracion/cuentas-de-cobro')
    await expect(page.getByTestId(`cuenta-cobro-${c.id}`)).toBeVisible()
    await expect(page.getByRole('button', { name: 'Comisiones', exact: true })).toHaveCount(0)
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero}/baja`, con({ pin: PIN_E2E }))
    await darDeBaja(page, c.id)
  }
})

// RF-22, RF-75, RN-26, CP-92, HU-12 «Mercado Pago cobra otra comisión» (propuesta 0132, ADR 0127). El token
// `TEST-transf-fee-…-recibidos` informa 0,99 % y trae 2 transferencias por token: con 5 tokens de la misma cuenta son 10.
async function captura(page: Page, nombre: string): Promise<void> {
  const carpeta = process.env.CAPTURAS_DIR
  if (!carpeta) return
  mkdirSync(carpeta, { recursive: true })
  await page.mouse.move(2, 2)
  await page.screenshot({ path: `${carpeta}/${nombre}.png` })
}

test('Mercado Pago cobra otra comisión: Hoy avisa, el botón abre las comisiones de la cuenta y «Usar desde hoy» lo resuelve', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page, { saludReal: true })
  const c = await crearCuenta(page)
  const marca = `${Date.now()}`
  const conectar = async (token: string) => {
    const r = await page.request.post(`/api/cuentas-cobro/${c.id}/mp`, con({ token, pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
  }
  const leerCobros = async () => {
    const r = await page.request.post('/api/cobros-recibidos/actualizar', con({}))
    expect(r.status(), await r.text()).toBe(200)
  }
  try {
    await cargarApi(page, c.id, { medio: 'TRANSFERENCIA', cuotas: null, comision_pb: 50, vigente_desde: dia(-5) })
    await conectar(`TEST-transf-fee-${marca}`)
    const ver = await page.request.put(`/api/cuentas-cobro/${c.id}/cobros`, con({ ver_cobros: true, sonido_cobros: false, pin: PIN_E2E }))
    expect(ver.status(), await ver.text()).toBe(200)
    await leerCobros()
    for (let i = 0; i < 5; i++) {
      await conectar(`TEST-transf-fee-${marca}-recibidos-${i}`)
      await leerCobros()
    }
    await irAGestion(page, 'Hoy')
    const aviso = page.getByTestId('hoy-aviso-info').filter({ hasText: c.nombre })
    await expect(aviso).toContainText('En transferencia te cobran 0,99 % y tenés cargado 0,5 %.')
    await expect(aviso).toContainText(`Cuenta ${c.nombre}.`)
    await captura(page, 'hoy-comision')
    await aviso.getByRole('link', { name: 'Ir a Comisiones' }).click()

    const modal = page.getByRole('dialog', { name: `Comisiones · ${c.nombre}` })
    const distinta = modal.getByTestId('comision-distinta')
    await expect(distinta).toHaveCount(1)
    await expect(distinta).toContainText('En transferencia te cobran 0,99 % y tenés cargado 0,5 %.')
    await expect(distinta).toContainText(/Son 10 pagos desde el .*: \$23\.500 cobrados y \$232,65 descontados\./)
    // Lo que se estaba escribiendo a mano no se pierde.
    await modal.getByTestId('comision-valor').fill('3')
    const pedido = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith(`/api/cuentas-cobro/${c.id}/comisiones`))
    await distinta.getByRole('button', { name: 'Usar desde hoy' }).click()
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText(`Guardar 0,99 % para Transferencia en ${c.nombre} desde hoy.`)
    await ingresarPin(page)
    expect((await pedido).postDataJSON()).toEqual({ medio: 'TRANSFERENCIA', cuotas: null, comision_pb: 99, vigente_desde: null, pin: PIN_E2E })
    await expect(modal.getByText('Comisión guardada.')).toBeVisible()
    await expect(distinta).toHaveCount(0)
    await expect(modal.getByTestId('comisiones-vigentes').getByTestId('comision-fila')).toContainText('0,99 %')
    await expect(modal.getByTestId('comision-valor')).toHaveValue('3')

    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page).toHaveURL(/#\/configuracion\/cuentas-de-cobro$/)
    // La ficha de la misma cuenta, con la comisión nueva.
    await expect(page.getByTestId('cuenta-comision-qr')).toContainText('0,99 %')
    await expect(page.getByTestId(`cuenta-comisiones-${c.id}`)).toBeFocused()
    await irAGestion(page, 'Hoy')
    await expect(page.getByTestId('hoy-avisos')).toBeVisible()
    await expect(page.getByTestId('hoy-aviso-info').filter({ hasText: c.nombre })).toHaveCount(0)
    const avisos = (await (await page.request.get('/api/salud/avisos')).json()) as { avisos: Array<{ codigo: string; datos: { cuenta_id?: number } }> }
    expect(avisos.avisos.filter((a) => a.codigo === 'COMISION_DISTINTA' && a.datos.cuenta_id === c.id)).toHaveLength(0)
  } finally {
    // Los 10 cobros sin venta quedarían en el Cierre Z de las specs que siguen, que miden su ventana.
    const { cobros } = (await (await page.request.get(`/api/cobros-recibidos?cuenta_cobro_id=${c.id}`)).json()) as { cobros: Array<{ id: number }> }
    for (const { id } of cobros) expect((await page.request.post(`/api/cobros-recibidos/${id}/no-es-venta`, con({}))).status()).toBe(200)
    await page.request.post(`/api/cuentas-cobro/${c.id}/mp/quitar`, con({ pin: PIN_E2E }))
    await darDeBaja(page, c.id)
  }
})

test('comisión distinta en tarjeta: recuerda el recargo, manda las cuotas y el rechazo se ve sin marcar los campos', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  const inf = (medio: string, cuotas: number | null, promedio: number, cargada: number | null, avisar = true) => ({
    medio, cuotas, pagos: 23, monto_centavos: 23_000_000, comision_centavos: 2300 * promedio, promedio_pb: promedio, cargada_pb: cargada, desde: '2026-12-07T12:00:00.000Z', avisar,
  })
  const cuerpos: unknown[] = []
  await page.route(`**/api/cuentas-cobro/${c.id}/comisiones`, async (route) => {
    if (route.request().method() === 'POST') {
      cuerpos.push(route.request().postDataJSON())
      return route.fulfill({ status: 409, json: { error: { codigo: 'cuenta_inactiva', mensaje: 'Esa cuenta está dada de baja.' } } })
    }
    const real = (await (await route.fetch()).json()) as object
    return route.fulfill({ json: { ...real, informadas: [inf('TRANSFERENCIA', null, 1, 0, false), inf('QR', null, 120, 80), inf('TARJETA', null, 325, 320, false), inf('TARJETA', 6, 1290, null)] } })
  })
  try {
    await cargarApi(page, c.id, { medio: 'QR', cuotas: null, comision_pb: 80, vigente_desde: null })
    await cargarApi(page, c.id, { medio: 'TARJETA', cuotas: null, comision_pb: 320, vigente_desde: null })
    const modal = await abrirModal(page, c)
    const distintas = modal.getByTestId('comision-distinta')
    await expect(distintas).toHaveCount(2) // las que no avisan no van
    await expect(distintas.nth(0)).toContainText('En QR te cobran 1,2 % y tenés cargado 0,8 %.')
    await expect(distintas.nth(0)).not.toContainText('recargo')
    await expect(distintas.nth(1)).toContainText('En tarjeta en 6 cuotas te cobran 12,9 % y no tenés cargada la comisión.')
    await expect(distintas.nth(1)).toContainText('Revisá también el recargo por cuotas.')
    await captura(page, 'comisiones-distintas')
    await modal.getByTestId('comision-usar-TARJETA-6').click()
    await ingresarPin(page)
    await expect(modal.getByTestId('comisiones-informada-error')).toHaveText('Esa cuenta está dada de baja.')
    await expect(modal.getByTestId('comisiones-error')).toHaveCount(0)
    await captura(page, 'comisiones-distintas-error')
    expect(cuerpos).toEqual([{ medio: 'TARJETA', cuotas: 6, comision_pb: 1290, vigente_desde: null, pin: PIN_E2E }])
    await expect(distintas).toHaveCount(2)
  } finally {
    await darDeBaja(page, c.id)
  }
})

test('una cuenta sin comisiones cargadas: los cuatro avisos entran enteros a 1366×768, con «Usar desde hoy» a la vista', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  const inf = (medio: string, cuotas: number | null, promedio: number) => ({
    medio, cuotas, pagos: 23, monto_centavos: 23_000_000, comision_centavos: 2300 * promedio, promedio_pb: promedio, cargada_pb: null, desde: '2026-12-07T12:00:00.000Z', avisar: true,
  })
  await page.route(`**/api/cuentas-cobro/${c.id}/comisiones`, (route) =>
    route.fulfill({ json: { vigentes: [], historial: [], informadas: [inf('TRANSFERENCIA', null, 60), inf('QR', null, 120), inf('TARJETA', null, 325), inf('TARJETA', 6, 1290)] } }),
  )
  try {
    const modal = await abrirModal(page, c)
    await expect(modal.getByTestId('comision-distinta')).toHaveCount(4)
    const tapado = await modal.getByTestId('comisiones-distintas').evaluate((n) => n.scrollHeight - n.clientHeight)
    expect(tapado, 'px de avisos sin ver').toBeLessThanOrEqual(0)
    await expect(modal.getByTestId('comision-usar-TARJETA-6')).toBeInViewport({ ratio: 1 })
    await expect(modal.getByTestId('comisiones-guardar')).toBeInViewport({ ratio: 1 })
    await captura(page, 'comisiones-cuatro-avisos')
  } finally {
    await darDeBaja(page, c.id)
  }
})

// Capturas de los dibujos (solo si se pide con CAPTURAS_DIR=<carpeta>; CAPTURAS_COMISIONES sigue valiendo como alias): datos del dibujo con page.route.
test('capturas de Comisiones', async ({ page }) => {
  const carpeta = process.env.CAPTURAS_DIR ?? process.env.CAPTURAS_COMISIONES
  test.skip(!carpeta, 'sin CAPTURAS_DIR')
  mkdirSync(carpeta!, { recursive: true })
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirEmparejada(page)
  const c = await crearCuenta(page)
  const f = (id: number, medio: string, cuotas: number | null, pb: number, desde: string, creada: string) => ({ id, medio, cuotas, comision_pb: pb, vigente_desde: desde, usuario_id: 1, created_at: creada })
  const vigentes = [f(1, 'TRANSFERENCIA', null, 0, '2026-10-01T03:00:00Z', '2026-09-30T13:00:00Z'), f(2, 'QR', null, 99, '2026-12-01T03:00:00Z', '2026-11-28T13:14:00Z'), f(3, 'TARJETA', null, 325, '2026-10-01T03:00:00Z', '2026-09-30T13:00:00Z'), f(4, 'TARJETA', 3, 1500, '2026-10-15T03:00:00Z', '2026-10-14T13:00:00Z')]
  let lista: { vigentes: unknown[]; historial: unknown[] } = { vigentes, historial: [...vigentes, f(5, 'QR', null, 80, '2026-10-01T03:00:00Z', '2026-09-30T13:05:00Z')] }
  await page.route(`**/api/cuentas-cobro/${c.id}/comisiones`, (route) => (route.request().method() === 'GET' ? route.fulfill({ json: lista }) : route.continue()))
  try {
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    await expect(page.getByTestId(`cuenta-cobro-${c.id}`)).toBeVisible()
    await page.mouse.move(2, 2)
    await page.screenshot({ path: `${carpeta}/CuentasCobroComisiones.png` })
    await page.getByTestId(`cuenta-cobro-${c.id}`).getByRole('button').click()
    await page.getByTestId(`cuenta-comisiones-${c.id}`).click()
    const modal = page.getByRole('dialog', { name: `Comisiones · ${c.nombre}` })
    await expect(modal).toBeVisible()
    const fuera = () => page.mouse.move(2, 2)
    await expect(modal.getByTestId('comision-fila')).toHaveCount(4)
    await modal.getByTestId('comision-medio-QR').click()
    await fuera()
    await page.screenshot({ path: `${carpeta}/Comisiones.png` })
    await modal.getByTestId('comisiones-vista-historial').click()
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesHistorial.png` })
    await modal.getByTestId('comisiones-vista-vigentes').click()
    await modal.getByTestId('comision-medio-TARJETA').click()
    await modal.getByTestId('comision-cuotas').fill('6')
    await modal.getByTestId('comision-valor').fill('22,5')
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesTarjeta.png` })
    // ComisionesError: «QR» (sin Cuotas), 150 % y el mouse fuera del botón.
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('150')
    await modal.getByTestId('comisiones-guardar').click()
    await expect(modal.locator('#comision-valor-error')).toBeVisible()
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesError.png` })
    // ComisionesErrorFecha: el backend rechaza la fecha (respuesta simulada).
    const patronPost = `**/api/cuentas-cobro/${c.id}/comisiones`
    await page.route(patronPost, (route) =>
      route.request().method() === 'POST'
        ? route.fulfill({ status: 400, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'fecha_invalida', mensaje: 'Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.' } }) })
        : route.fallback(),
    )
    await modal.getByTestId('comision-medio-TARJETA').click()
    await modal.getByTestId('comision-cuotas').fill('3')
    await modal.getByTestId('comision-valor').fill('14,5')
    await modal.getByTestId('comision-desde').fill('01/11/2026')
    await modal.getByTestId('comisiones-guardar').click()
    await ingresarPin(page)
    await expect(modal.locator('#comision-desde-error')).toBeVisible()
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesErrorFecha.png` })
    await page.unroute(patronPost)
    // ComisionesPin: la ventanita con dos puntos llenos.
    await modal.getByTestId('comision-medio-QR').click()
    await modal.getByTestId('comision-valor').fill('0,99')
    await modal.getByTestId('comision-desde').fill('')
    await modal.getByTestId('comisiones-guardar').click()
    await expect(ventanaPin(page)).toBeVisible()
    await ventanaPin(page).getByLabel(LABEL_PIN).fill('12')
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesPin.png` })
    await page.getByTestId('ventana-pin-cerrar').click()
    lista = { vigentes: [], historial: [] }
    await page.keyboard.press('Escape')
    await page.getByTestId(`cuenta-cobro-${c.id}`).getByRole('button').click()
    await page.getByTestId(`cuenta-comisiones-${c.id}`).click()
    await expect(page.getByText('Todavía no hay comisiones.')).toBeVisible()
    await fuera()
    await page.screenshot({ path: `${carpeta}/ComisionesVacia.png` })
    writeFileSync(`${carpeta}/LEEME-comisiones.txt`, 'Capturas de la tanda 2 de T-PC5-06 (e2e/comisiones.spec.ts).\n')
  } finally {
    await darDeBaja(page, c.id)
  }
})
