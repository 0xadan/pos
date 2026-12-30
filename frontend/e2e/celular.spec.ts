// T-AND1-01 tanda 5. RF-23 RF-26 RN-21 CP-103 CP-104 @AND-1: la app del celular de punta a punta (láminas
// docs/diseno/android/04c-pantallas.html). La app corre en un contexto de navegador aparte, a 390×844, contra la
// entrada remota de e2e/servidor.sh (puerto de la caja + 100), sin Tailscale.
// El backend se comparte entre specs: NUNCA se le erra el PIN al Dueño, y al terminar no quedan celulares ni cajeros.
// Sin «serial»: si una prueba falla, las demás corren igual (cada una empareja y limpia lo suyo).
import { expect, test, type Browser, type BrowserContext, type Page, type WebSocketRoute } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  PUERTO_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  bajarCajeros,
  escanearConLector,
  esperarConectada,
  irAConfiguracion,
  limpiarTicketSiExiste,
  tituloCaja,
} from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const PIN_MALO = '0000'
const SECCIONES = ['Inicio', 'Productos', 'Compras', 'Imprimir', 'Más']
/** Inicio lleva el nombre del negocio (lámina 04d). */
const TITULO_INICIO = 'El Molino'
const TXT_CODIGO_MALO = 'Ese código no sirve o ya venció. Pedí otro en la PC.'
const TXT_NOMBRE_REPETIDO = 'Ya hay un celular con ese nombre. Poné otro.'
// La franja: hay conexión (con o sin datos guardados todavía), datos recién bajados, y sin conexión con datos.
const AL_DIA = /^Al día · datos de (recién|hace \d+ min)$/
const CONECTADO = /^(Conectado con el local|Al día · datos de (recién|hace \d+ min))$/
const SIN_RED_CON_DATOS = /^Sin conexión · datos de hoy \d\d:\d\d$/
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const nombreNuevo = (): string => `Celular e2e ${Math.floor(Math.random() * 1_000_000)}`
const cajeroNuevo = (): string => {
  const abc = 'abcdefghijklmnopqrstuvwxyz'
  return 'Cajero' + Array.from({ length: 8 }, () => abc[Math.floor(Math.random() * abc.length)]).join('')
}

// Fallas de red que provoca cada prueba (lo único que se acepta en la consola del celular).
const SIN_VINCULAR = /status of 401 .* \/api\/celular\/sesion$/
const CODIGO_RECHAZADO = /status of 403 .* \/api\/celular\/vincular$/
const NOMBRE_RECHAZADO = /status of 409 .* \/api\/celular\/vincular$/
const PIN_RECHAZADO = /status of 403 .* \/api\/celular\/operador$/
const RED_CORTADA = /ERR_INTERNET_DISCONNECTED|ERR_FAILED|ERR_CONNECTION|status of 502 /
const WS_CORTADO = /WebSocket connection to '.*\/ws' failed/

interface Telefono {
  context: BrowserContext
  page: Page
  /** Errores de consola y excepciones, con la ruta del pedido que los causó. */
  errores: string[]
  /** La prueba falla si hay un error que no esté en la lista. */
  sinErrores(permitidos?: RegExp[]): void
}

const abiertos: BrowserContext[] = []

async function telefono(browser: Browser): Promise<Telefono> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const page = await context.newPage()
  page.setDefaultTimeout(15_000)
  const errores: string[] = []
  page.on('console', (m) => {
    if (m.type() !== 'error') return
    const url = m.location().url
    errores.push(`${m.text()} ${url === '' ? '' : new URL(url).pathname}`.trim())
  })
  page.on('pageerror', (e) => errores.push(`excepción: ${e.message}`))
  const sinErrores = (permitidos: RegExp[] = []) => expect(errores.filter((e) => !permitidos.some((r) => r.test(e)))).toEqual([])
  return { context, page, errores, sinErrores }
}

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await page.request.post('/api/dispositivos/codigo/anular', con({})).catch(() => undefined)
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

// ───────── Ayudas de la PC ─────────

async function pedirCodigo(page: Page): Promise<{ codigo: string; enlace: string }> {
  const r = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return (await r.json()) as { codigo: string; enlace: string }
}

async function celulares(page: Page): Promise<Array<{ id: number; nombre: string }>> {
  return ((await (await page.request.get('/api/dispositivos')).json()) as { dispositivos: Array<{ id: number; nombre: string }> }).dispositivos
}

async function crearCajero(page: Page): Promise<string> {
  await bajarCajeros(page)
  const nombre = cajeroNuevo()
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return nombre
}

// ───────── Ayudas del celular ─────────

const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const seccion = (t: Page, nombre: string) => t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: nombre, exact: true })
const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const franja = (t: Page) => t.locator('.franja')
const campoCodigo = (t: Page) => t.getByLabel('Código de 6 números')
const campoNombre = (t: Page) => t.getByLabel('Nombre de este celular')
const persona = (t: Page, nombre: string) => t.getByRole('radio', { name: new RegExp(`^${nombre}\\b`) })

/** La primera persona de la lista con rol Dueño (su nombre lo pone la semilla). */
const radioDueno = (t: Page) => t.getByRole('radio').filter({ hasText: 'Dueño' }).first()

/** Vincula desde el enlace del QR y deja la app en «¿Quién sos?». */
async function vincular(page: Page, t: Page, nombre = nombreNuevo()): Promise<{ nombre: string; codigo: string }> {
  const { codigo, enlace } = await pedirCodigo(page)
  await t.goto(enlace)
  await campoNombre(t).fill(nombre)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  return { nombre, codigo }
}

async function ponerPin(t: Page, pin: string): Promise<void> {
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
}

async function entrarCajero(t: Page, nombre: string): Promise<void> {
  await persona(t, nombre).click()
  await ponerPin(t, PIN_CAJERO)
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()
}

/** Entra el Dueño y devuelve la llave que le dio el servidor. */
async function entrarDueno(t: Page): Promise<string> {
  await radioDueno(t).click()
  const respuesta = t.waitForResponse((r) => r.url().endsWith('/api/celular/operador') && r.status() === 200)
  await ponerPin(t, PIN_E2E)
  const { llave } = (await (await respuesta).json()) as { llave: string }
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()
  expect(llave).toMatch(/^\S{20,}$/)
  return llave
}

async function serviceWorkerActivo(t: Page): Promise<void> {
  await t.waitForFunction(async () => {
    await navigator.serviceWorker.ready
    return navigator.serviceWorker.controller !== null
  })
}

// ───────── 1. CP-103 ─────────

// CP-103 RF-23 HU-09 @AND-1: vincular por el enlace del QR sin tocar la caja, y las cinco secciones.
test('celular: CP-103 vincular por el enlace, entrar y recorrer las secciones; la caja no se entera', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, EAN_COCA)
  const item = page.getByTestId('ticket-item')
  await expect(item).toHaveCount(1)
  try {
    const cajero = await crearCajero(page)
    const socketsDeLaCaja: string[] = []
    page.on('websocket', (w) => socketsDeLaCaja.push(w.url()))
    const tel = await telefono(browser)
    const t = tel.page
    const nombre = nombreNuevo()
    const { codigo, enlace } = await pedirCodigo(page)
    expect(enlace).toBe(`${REMOTO}/#vincular=${codigo}`)

    await t.goto(enlace)
    await expect(titulo(t, 'Vincular este celular')).toBeVisible()
    // El código sale de la barra de direcciones y queda escrito en su campo.
    await expect(t).toHaveURL(`${REMOTO}/`)
    await expect(campoCodigo(t)).toHaveValue(`${codigo.slice(0, 3)} ${codigo.slice(3)}`)
    for (const texto of ['Pedí un código en la PC de la caja:', 'Abrí Configuración › Dispositivos.', 'Tocá «Vincular un celular».', 'Apuntá la cámara al QR, o escribí el código acá.']) {
      await expect(t.getByText(texto, { exact: true })).toBeVisible()
    }
    await expect(boton(t, 'Vincular')).toBeDisabled()
    await campoNombre(t).fill(nombre)
    await boton(t, 'Vincular').click()

    await expect(titulo(t, 'Instalar la app')).toBeVisible()
    await expect(t.getByRole('status')).toHaveText('Listo, quedó vinculado')
    for (const texto of ['Dejala a mano en este celular', 'Se instala en tres pasos:', 'Elegí «Agregar a la pantalla principal».', 'Si no aparece esa opción, abrí esta dirección en Chrome.']) {
      await expect(t.getByText(texto, { exact: true })).toBeVisible()
    }
    await boton(t, 'Seguir sin instalar').click()

    await expect(titulo(t, '¿Quién sos?')).toBeVisible()
    // Sin elegir quién sos no se ve nada más.
    await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
    await expect(boton(t, 'Entrar')).toBeDisabled()
    await persona(t, cajero).click()
    await expect(persona(t, cajero)).toHaveAttribute('aria-checked', 'true')
    await expect(persona(t, cajero)).toContainText('Cajero')
    await expect(t.getByLabel(`PIN de ${cajero}`)).toBeFocused()
    await ponerPin(t, PIN_CAJERO)

    for (const s of SECCIONES) {
      await seccion(t, s).click()
      await expect(titulo(t, s === 'Inicio' ? TITULO_INICIO : s)).toBeVisible()
      await expect(seccion(t, s)).toHaveAttribute('aria-current', 'page')
      await expect(franja(t)).toHaveText(CONECTADO)
    }
    // Más: quién está y qué celular es.
    const cuerpo = t.getByRole('main')
    for (const texto of ['Quién está', cajero, 'Cajero', 'Este celular', nombre, 'Vinculado', 'Instalar la app']) {
      await expect(cuerpo).toContainText(texto)
    }
    await expect(cuerpo).toContainText(/\d{2}\/\d{2}\/\d{4}/)
    await expect(boton(t, 'Cambiar de persona')).toBeVisible()

    // La caja sigue como estaba: conectada, sin reconectar y con su ticket.
    await esperarConectada(page)
    await expect(tituloCaja(page)).toBeVisible()
    await expect(item).toHaveCount(1)
    expect(socketsDeLaCaja).toEqual([])
    expect((await celulares(page)).map((d) => d.nombre)).toEqual([nombre])
    tel.sinErrores([SIN_VINCULAR])
  } finally {
    await limpiarTicketSiExiste(page)
  }
})

// Lámina «Instalar la app»: con el aviso del navegador hay botón; «Ahora no» deja la invitación en Más.
test('celular: instalar con el botón del navegador, «Ahora no» y la invitación en Más', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  const { enlace } = await pedirCodigo(page)
  await t.goto(enlace)
  await expect(titulo(t, 'Vincular este celular')).toBeVisible()
  // Chrome sin pantalla no ofrece instalar: se manda el evento a mano.
  await t.evaluate(() => {
    const e = new Event('beforeinstallprompt', { cancelable: true })
    Object.assign(e, {
      prompt: () => {
        ;(window as unknown as { pedidos: number }).pedidos = 1
        return Promise.resolve()
      },
      userChoice: Promise.resolve({ outcome: 'dismissed' }),
    })
    window.dispatchEvent(e)
  })
  await campoNombre(t).fill(nombreNuevo())
  await boton(t, 'Vincular').click()
  await expect(t.getByText('Queda con su ícono y se abre de un toque.', { exact: true })).toBeVisible()
  await boton(t, 'Ahora no').click()
  await entrarCajero(t, cajero)
  await seccion(t, 'Más').click()
  await t.getByRole('main').getByRole('button', { name: 'Instalar la app' }).click()
  // El aviso de Chrome sirve una vez: se usa desde Más.
  expect(await t.evaluate(() => (window as unknown as { pedidos?: number }).pedidos)).toBe(1)
  tel.sinErrores([SIN_VINCULAR])
})

// El Atrás de Android cierra la guía que se abrió desde Más, sin salir de la app ni cambiar de sección.
test('celular: el botón Atrás cierra la guía de instalación', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await entrarCajero(t, cajero)
  await seccion(t, 'Más').click()
  const instalar = t.getByRole('main').getByRole('button', { name: 'Instalar la app' })
  for (const cerrar of [() => t.goBack(), () => boton(t, 'Seguir sin instalar').click()]) {
    await instalar.click()
    await expect(titulo(t, 'Instalar la app')).toBeVisible()
    await cerrar()
    await expect(titulo(t, 'Más')).toBeVisible()
    await expect(instalar).toBeVisible()
  }
  await t.goBack()
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()
  tel.sinErrores([SIN_VINCULAR])
})

// ───────── 2. Código a mano ─────────

// CP-103: código escrito a mano; uno malo se dice; un nombre repetido no quema el código.
test('celular: CP-103 código a mano, código malo y nombre repetido sin quemar el código', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const tel = await telefono(browser)
  const t = tel.page
  const { codigo } = await pedirCodigo(page)
  await t.goto('/')
  await expect(titulo(t, 'Vincular este celular')).toBeVisible()
  await expect(campoCodigo(t)).toHaveValue('')
  await expect(campoCodigo(t)).toHaveAttribute('inputmode', 'numeric')
  await expect(campoCodigo(t)).toBeFocused()

  const malo = codigo === '000000' ? '111111' : '000000'
  await campoCodigo(t).pressSequentially(malo)
  await expect(boton(t, 'Vincular')).toBeDisabled()
  await campoNombre(t).fill('Caja PC')
  await boton(t, 'Vincular').click()
  await expect(t.getByRole('alert')).toHaveText(TXT_CODIGO_MALO)
  await expect(campoCodigo(t)).toHaveAttribute('aria-invalid', 'true')
  await expect(campoCodigo(t)).toHaveAccessibleDescription(TXT_CODIGO_MALO)
  await expect(campoCodigo(t)).toBeFocused()

  // El campo quedó seleccionado: se escribe encima.
  await t.keyboard.type(codigo)
  await expect(campoCodigo(t)).toHaveValue(`${codigo.slice(0, 3)} ${codigo.slice(3)}`)
  await boton(t, 'Vincular').click()
  await expect(t.getByRole('alert')).toHaveText(TXT_NOMBRE_REPETIDO)
  await expect(campoNombre(t)).toHaveAttribute('aria-invalid', 'true')
  await expect(campoCodigo(t)).not.toHaveAttribute('aria-invalid', 'true')

  const nombre = nombreNuevo()
  await campoNombre(t).fill(nombre)
  await boton(t, 'Vincular').click()
  await expect(t.getByRole('status')).toHaveText('Listo, quedó vinculado')
  expect((await celulares(page)).map((d) => d.nombre)).toEqual([nombre])
  tel.sinErrores([SIN_VINCULAR, CODIGO_RECHAZADO, NOMBRE_RECHAZADO])
})

// Si la lista no cargó por un corte, al volver la conexión se pide de nuevo sin tocar nada.
test('celular: la lista de personas se recarga sola cuando vuelve la conexión', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await entrarCajero(t, cajero)
  await t.route('**/api/celular/personas', (r) => r.fulfill({ status: 502 }))
  await seccion(t, 'Más').click()
  await boton(t, 'Cambiar de persona').click()
  await expect(t.getByRole('alert')).toHaveText('Sin conexión con el local.')
  await t.unroute('**/api/celular/personas')
  await expect(persona(t, cajero)).toBeVisible({ timeout: 20_000 })
  await expect(t.getByRole('alert')).toHaveCount(0)
  tel.sinErrores([SIN_VINCULAR, /502/])
})

// ───────── 3. PIN y recarga ─────────

// RF-26: PIN malo con los intentos que quedan; el Cajero sigue al recargar.
test('celular: RF-26 PIN malo dice cuántos intentos quedan y el Cajero sigue al recargar', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await persona(t, cajero).click()
  await ponerPin(t, PIN_MALO)
  const aviso = t.getByRole('alert')
  await expect(aviso).toHaveText(/^Ese PIN no es\. Te quedan \d+ intentos\.$/)
  const quedan = Number(/\d+/.exec((await aviso.textContent()) ?? '')![0])
  await expect(t.getByLabel(`PIN de ${cajero}`)).toHaveAttribute('aria-invalid', 'true')
  await expect(t.getByLabel(`PIN de ${cajero}`)).toBeFocused()
  // Escribir encima reemplaza el PIN rechazado.
  await t.keyboard.type(PIN_MALO)
  await t.keyboard.press('Enter')
  await expect(aviso).toContainText(quedan - 1 === 1 ? 'Te queda 1 intento.' : `Te quedan ${quedan - 1} intentos.`)
  await ponerPin(t, PIN_CAJERO)
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()

  await seccion(t, 'Más').click()
  await t.reload()
  await expect(titulo(t, 'Más')).toBeVisible()
  await expect(t.getByRole('main')).toContainText(cajero)
  await expect(t.getByLabel(/^PIN de /)).toHaveCount(0)
  tel.sinErrores([SIN_VINCULAR, PIN_RECHAZADO])
})

// RF-26: el Dueño vive en memoria: cada pedido lleva la llave y al recargar vuelve a poner el PIN.
test('celular: RF-26 el Dueño al recargar vuelve a poner el PIN', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  const llave = await entrarDueno(t)
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toBeVisible()

  // Se espera la respuesta entera: si no, la de abajo podría ser todavía esta.
  const conLlave = t.waitForResponse((r) => r.url().endsWith('/api/celular/sesion'))
  await t.evaluate(() => window.dispatchEvent(new Event('online')))
  expect((await conLlave).request().headers()['x-pos-llave']).toBe(llave)

  const sesion = t.waitForResponse((r) => r.url().endsWith('/api/celular/sesion'))
  await t.reload()
  const r = await sesion
  expect(r.request().headers()['x-pos-llave']).toBeUndefined()
  expect(((await r.json()) as { operador: unknown }).operador).toBeNull()
  await expect(titulo(t, 'Poné tu PIN de nuevo')).toBeVisible()
  await expect(t.getByText('Pasaron 15 minutos sin usar la app.')).toHaveCount(0)
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  await expect(boton(t, 'Seguir')).toBeDisabled()
  await expect(t.getByLabel(/^PIN de /)).toBeFocused()
  await ponerPin(t, PIN_E2E)
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()

  await t.reload()
  await boton(t, 'Cambiar de persona').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  // Ya olvidó al Dueño: al recargar pregunta quién sos.
  await t.reload()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  tel.sinErrores([SIN_VINCULAR])
})

// ───────── 4. 15 minutos ─────────

// RF-26: con el reloj del navegador. El vencimiento del servidor (llave a 14:59.999 sí, a 15:00 no) lo cubren
// backend/internal/shared/usuarios/celular_test.go y cmd/server/celulares_test.go.
test('celular: RF-26 a los 15 minutos sin tocarla pide el PIN del Dueño; tocarla reinicia la cuenta', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const tel = await telefono(browser)
  const t = tel.page
  await t.clock.install()
  await vincular(page, t)
  await entrarDueno(t)

  await t.clock.fastForward('14:00')
  await seccion(t, 'Compras').click()
  await expect(titulo(t, 'Compras')).toBeVisible()
  await t.clock.fastForward('14:00')
  await expect(titulo(t, 'Compras')).toBeVisible()

  const salir = t.waitForRequest((r) => r.url().endsWith('/api/celular/operador/salir'))
  await t.clock.fastForward('01:05')
  await expect(titulo(t, 'Poné tu PIN de nuevo')).toBeVisible()
  await expect(t.getByText('Pasaron 15 minutos sin usar la app.', { exact: true })).toBeVisible()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  await salir
  await ponerPin(t, PIN_E2E)
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()

  // En segundo plano Android frena los temporizadores: al primer toque se mira la hora y ese toque no entra.
  await t.clock.setSystemTime(new Date((await t.evaluate(() => Date.now())) + 16 * 60_000))
  await seccion(t, 'Imprimir').click()
  await expect(titulo(t, 'Poné tu PIN de nuevo')).toBeVisible()
  tel.sinErrores([SIN_VINCULAR])
})

test('celular: RF-26 al Cajero no lo vencen los 15 minutos', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await t.clock.install()
  await vincular(page, t)
  await entrarCajero(t, cajero)
  await t.clock.fastForward('45:00')
  await seccion(t, 'Más').click()
  await expect(titulo(t, 'Más')).toBeVisible()
  await expect(t.getByRole('main')).toContainText(cajero)
  tel.sinErrores([SIN_VINCULAR])
})

// ───────── 5. CP-104 ─────────

// CP-104: baja desde la pantalla de la PC con la app abierta; después se vincula de nuevo (a mano y con otro QR).
test('celular: CP-104 la baja en la PC corta la app sola y «Vincular de nuevo» funciona', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const tel = await telefono(browser)
  const t = tel.page
  const { nombre } = await vincular(page, t)
  await entrarDueno(t)

  await irAConfiguracion(page, 'dispositivos')
  const region = page.getByRole('region', { name: 'Dispositivos', exact: true })
  await region.getByRole('row').filter({ hasText: nombre }).getByRole('button', { name: 'Dar de baja', exact: true }).click()
  const baja = page.getByRole('dialog', { name: `Dar de baja «${nombre}»`, exact: true })
  await baja.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await baja.getByRole('button', { name: 'Dar de baja el celular', exact: true }).click()

  // Sin tocar el celular.
  await expect(titulo(t, 'Celular dado de baja')).toBeVisible()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  expect(await t.evaluate(() => localStorage.length)).toBe(0)

  await boton(t, 'Vincular de nuevo').click()
  await expect(titulo(t, 'Vincular este celular')).toBeVisible()
  await expect(campoCodigo(t)).toHaveValue('')
  await expect(campoCodigo(t)).toBeFocused()
  // Un QR escaneado con esta pantalla abierta completa el código: falta el nombre.
  await t.evaluate(() => (location.hash = '#vincular=000000'))
  await expect(campoCodigo(t)).toHaveValue('000 000')
  await expect(campoNombre(t)).toBeFocused()
  const otro = await pedirCodigo(page)
  await campoCodigo(t).fill(otro.codigo)
  await campoNombre(t).fill(nombre)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()

  // Segunda baja: se escanea otro QR con la app abierta (solo cambia el fragmento).
  const [d] = await celulares(page)
  expect((await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))).status()).toBe(204)
  await expect(titulo(t, 'Celular dado de baja')).toBeVisible()
  const tercero = await pedirCodigo(page)
  await t.goto(tercero.enlace)
  await expect(titulo(t, 'Vincular este celular')).toBeVisible()
  await expect(campoCodigo(t)).toHaveValue(`${tercero.codigo.slice(0, 3)} ${tercero.codigo.slice(3)}`)
  await expect(t).toHaveURL(`${REMOTO}/`)
  tel.sinErrores([SIN_VINCULAR, WS_CORTADO, /status of 401 /])
})

// ───────── 6. Sin conexión ─────────

async function revisarSinConexion(t: Page): Promise<void> {
  await expect(titulo(t, 'Sin conexión con el local')).toBeVisible()
  for (const texto of ['La app entra sola cuando vuelva la conexión', 'Qué revisar', 'Que la PC del local esté prendida', 'Que este celular tenga internet', 'Que Tailscale esté conectado', 'Es la app que une este celular con el local']) {
    await expect(t.getByText(texto, { exact: true })).toBeVisible()
  }
  await expect(boton(t, 'Probar de nuevo')).toBeEnabled()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
}

// CP-119 RF-24: la app instalada abre sin red (service worker) y entra sola cuando vuelve.
// Acá no entró nadie, así que no hay datos guardados; con datos se consulta (celular-copia.spec.ts).
test('celular: sin red la app abre igual, dice «Sin conexión con el local» y entra sola', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await serviceWorkerActivo(t)

  await tel.context.setOffline(true)
  await t.reload()
  await revisarSinConexion(t)
  await boton(t, 'Probar de nuevo').click()
  await revisarSinConexion(t)
  await tel.context.setOffline(false)
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await entrarCajero(t, cajero)
  await expect(franja(t)).toHaveText(CONECTADO)
  tel.sinErrores([SIN_VINCULAR, RED_CORTADA, WS_CORTADO])
})

// CP-119 RF-24: el 502 de `tailscale serve` con el servicio detenido es lo mismo que no llegar.
test('celular: un 502 al abrir es estar sin conexión: se consulta con lo guardado, no borra nada y entra solo al volver', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await entrarCajero(t, cajero)
  await expect(franja(t)).toHaveText(AL_DIA)
  await serviceWorkerActivo(t)
  const guardado = await t.evaluate(() => JSON.stringify(localStorage))

  let rechazados = 0
  await tel.context.route('**/api/**', (r) => {
    rechazados++
    return r.fulfill({ status: 502, contentType: 'text/plain', body: 'Bad Gateway' })
  })
  await t.reload()
  await expect(titulo(t, 'Productos')).toBeVisible()
  await expect(franja(t)).toHaveText(SIN_RED_CON_DATOS)
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  expect(rechazados).toBeGreaterThan(0)
  expect(await t.evaluate(() => JSON.stringify(localStorage))).toBe(guardado)
  await tel.context.unroute('**/api/**')
  // Sin tocar nada: reintenta con espera creciente.
  await expect(titulo(t, TITULO_INICIO)).toBeVisible({ timeout: 40_000 })
  tel.sinErrores([SIN_VINCULAR, RED_CORTADA])
})

test('celular: corte en uso, franja «Sin conexión con el local» y vuelve sola', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  let caido = false
  let socket: WebSocketRoute | undefined
  await t.routeWebSocket(/\/ws$/, (ws) => {
    if (caido) return void ws.close()
    socket = ws
    ws.connectToServer()
  })
  await vincular(page, t)
  await entrarCajero(t, cajero)
  await expect(franja(t)).toHaveText(AL_DIA)

  // La PC se apaga: se corta el WebSocket y la API da 502.
  caido = true
  await tel.context.route('**/api/**', (r) => r.fulfill({ status: 502, body: '' }))
  await socket!.close()
  await expect(franja(t)).toHaveText(SIN_RED_CON_DATOS)
  // La app sigue donde estaba: se puede navegar.
  await seccion(t, 'Productos').click()
  await expect(titulo(t, 'Productos')).toBeVisible()
  await expect(franja(t)).toHaveText(SIN_RED_CON_DATOS)
  caido = false
  await tel.context.unroute('**/api/**')
  await expect(franja(t)).toHaveText(CONECTADO, { timeout: 40_000 })
  await expect(titulo(t, 'Productos')).toBeVisible()

  // El celular se queda sin red (evento del navegador).
  await tel.context.setOffline(true)
  await expect(franja(t)).toHaveText(SIN_RED_CON_DATOS)
  await tel.context.setOffline(false)
  await expect(franja(t)).toHaveText(CONECTADO, { timeout: 40_000 })
  tel.sinErrores([SIN_VINCULAR, RED_CORTADA, WS_CORTADO])
})

// ───────── 7. Secretos ─────────

/** Todo lo que la app pudo dejar en el navegador. */
async function loGuardado(t: Page): Promise<{ texto: string; cuerpos: string; urlsDeCache: string[] }> {
  return t.evaluate(async () => {
    const bases: unknown[] = []
    for (const info of await indexedDB.databases()) {
      const db = await new Promise<IDBDatabase>((ok, mal) => {
        const p = indexedDB.open(info.name!)
        p.onsuccess = () => ok(p.result)
        p.onerror = () => mal(p.error)
      })
      for (const tabla of Array.from(db.objectStoreNames)) {
        const filas = await new Promise<unknown[]>((ok, mal) => {
          const p = db.transaction(tabla).objectStore(tabla).getAll()
          p.onsuccess = () => ok(p.result as unknown[])
          p.onerror = () => mal(p.error)
        })
        bases.push([info.name, tabla, filas])
      }
      db.close()
    }
    const urlsDeCache: string[] = []
    let cuerpos = ''
    for (const nombre of await caches.keys()) {
      const c = await caches.open(nombre)
      for (const pedido of await c.keys()) {
        urlsDeCache.push(pedido.url)
        cuerpos += await (await c.match(pedido))!.text()
      }
    }
    const texto = JSON.stringify({
      local: { ...localStorage },
      sesion: { ...sessionStorage },
      bases,
      url: location.href,
      estado: history.state,
      cookiesVisibles: document.cookie,
      urlsDeCache,
    })
    return { texto, cuerpos, urlsDeCache }
  })
}

// RN-21: ni la llave ni el código ni el token quedan guardados en el navegador.
test('celular: la llave, el código y el token no quedan guardados en ningún lado', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const tel = await telefono(browser)
  const t = tel.page
  const urls: string[] = []
  t.on('request', (r) => urls.push(r.url()))
  const { codigo } = await vincular(page, t)
  const llave = await entrarDueno(t)
  await serviceWorkerActivo(t)
  await t.reload()
  await ponerPin(t, PIN_E2E)
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()

  const [cookie] = await tel.context.cookies()
  expect(cookie).toMatchObject({ name: 'pos_celular', httpOnly: true, sameSite: 'Strict' })
  const g = await loGuardado(t)
  expect(g.urlsDeCache.length).toBeGreaterThan(3)
  // La caché tiene solo archivos de la app: nada de /api.
  expect(g.urlsDeCache.filter((u) => /^\/(api\/|ws$)/.test(new URL(u).pathname) || u.includes('#'))).toEqual([])
  for (const secreto of [llave, codigo, cookie.value, PIN_E2E.repeat(2)]) expect(g.texto).not.toContain(secreto)
  expect(g.cuerpos).not.toContain(llave)
  expect(g.cuerpos).not.toContain(cookie.value)
  expect(g.cuerpos).not.toContain(`vincular=${codigo}`)
  // Ninguna dirección pedida lleva secretos.
  expect(urls.filter((u) => u.includes(llave) || u.includes(codigo) || u.includes(cookie.value))).toEqual([])
  expect(tel.errores.join('\n')).not.toContain(llave)
  tel.sinErrores([SIN_VINCULAR])
})

// ───────── 8. Personas ─────────

// RF-26: cambiar de persona en el celular no toca la caja ni deja la llave del Dueño.
test('celular: RF-26 cambiar de persona, del Dueño al Cajero', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  await vincular(page, t)
  await entrarDueno(t)
  await seccion(t, 'Más').click()
  await expect(t.getByRole('main')).toContainText('Dueño')
  await boton(t, 'Cambiar de persona').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await expect(t).toHaveURL(`${REMOTO}/`)

  const despues = t.waitForRequest((r) => r.url().endsWith('/api/celular/operador'))
  await persona(t, cajero).click()
  await ponerPin(t, PIN_CAJERO)
  expect((await despues).headers()['x-pos-llave']).toBeUndefined()
  // La persona nueva arranca en Inicio.
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()
  await seccion(t, 'Más').click()
  await expect(t.getByRole('main')).toContainText(cajero)
  const operadorCaja = (await (await page.request.get('/api/operador')).json()) as { operador: { nombre: string } }
  expect(operadorCaja.operador.nombre).not.toBe(cajero)
  tel.sinErrores([SIN_VINCULAR])
})

// RN-21: dar de baja a la persona en Usuarios (PC) la saca del celular en el momento.
test('celular: la baja de la persona en Usuarios la saca de la app sin tocar el celular', async ({ page, browser }) => {
  await abrirEmparejada(page, { verificado: true })
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  const { nombre } = await vincular(page, t)
  await entrarCajero(t, cajero)

  await irAConfiguracion(page, 'usuarios')
  const region = page.getByRole('region', { name: 'Usuarios', exact: true })
  await region.getByTestId('usuario-fila').filter({ hasText: cajero }).getByRole('button', { name: 'Dar de baja', exact: true }).click()
  const baja = page.getByRole('dialog', { name: `¿Dar de baja a ${cajero}?`, exact: true })
  await baja.getByRole('button', { name: 'Dar de baja', exact: true }).click()
  await expect(baja).toHaveCount(0)

  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await expect(radioDueno(t)).toBeVisible()
  await expect(persona(t, cajero)).toHaveCount(0)
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  // El celular sigue vinculado.
  expect((await celulares(page)).map((d) => d.nombre)).toEqual([nombre])
  tel.sinErrores([SIN_VINCULAR, WS_CORTADO])
})

// ───────── 9. Accesibilidad ─────────

/** Cada control visible mide 48 px o más, y cada campo tiene etiqueta. */
async function revisarTamanos(t: Page, pantalla: string): Promise<void> {
  const chicos = await t.locator('.app :is(button, a[href], input):visible').evaluateAll((els) =>
    els.flatMap((el) => {
      // Un campo se toca en toda su caja.
      const r = (el.closest('.caja') ?? el).getBoundingClientRect()
      return r.height >= 48 && r.width >= 48 ? [] : [`${el.tagName} «${el.textContent?.trim()}» ${Math.round(r.width)}×${Math.round(r.height)}`]
    }),
  )
  expect(chicos, `objetivos de menos de 48 px en ${pantalla}`).toEqual([])
  const sinEtiqueta = await t.locator('.app input').evaluateAll((els) => els.filter((el) => (el as HTMLInputElement).labels?.length !== 1 && !el.getAttribute('aria-label')).length)
  expect(sinEtiqueta, `campos sin etiqueta en ${pantalla}`).toBe(0)
}

/**
 * Recorre con Tab y junta lo que recibe el foco. Del anillo de foco mira que exista y que no quede entero recortado
 * por un contenedor con `overflow` (ahí no se ve nada).
 */
async function recorrerConTab(t: Page, pantalla: string): Promise<void> {
  const total = await t.locator('.app :is(button:not(:disabled), a[href], input):visible').count()
  await t.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  const vistos = new Set<string>()
  const sinAnillo: string[] = []
  for (let i = 0; i < total * 2 + 2 && vistos.size < total; i++) {
    await t.keyboard.press('Tab')
    const f = await t.evaluate(() => {
      const el = document.activeElement as HTMLElement | null
      if (el === null || el === document.body) return null
      const todos = Array.from(document.querySelectorAll('.app :is(button, a[href], input)'))
      const marcado = el.tagName === 'INPUT' ? (el.closest<HTMLElement>('.caja') ?? el) : el
      const e = getComputedStyle(marcado)
      const ancho = parseFloat(e.outlineWidth)
      const fuera = parseFloat(e.outlineOffset) + ancho
      const r = marcado.getBoundingClientRect()
      // Lados del anillo: arriba, derecha, abajo, izquierda.
      const lados = [true, true, true, true]
      for (let p = marcado.parentElement; p !== null; p = p.parentElement) {
        if (getComputedStyle(p).overflow === 'visible') continue
        const c = p.getBoundingClientRect()
        lados[0] &&= r.top - fuera >= c.top - 0.5
        lados[1] &&= r.right + fuera <= c.right + 0.5
        lados[2] &&= r.bottom + fuera <= c.bottom + 0.5
        lados[3] &&= r.left - fuera >= c.left - 0.5
      }
      return {
        id: `${todos.indexOf(el)}`,
        nombre: `${el.tagName} «${el.textContent?.trim() || el.getAttribute('name')}»`,
        visible: e.outlineStyle !== 'none' && ancho >= 2 && lados.some(Boolean),
      }
    })
    if (f === null) continue
    vistos.add(f.id)
    if (!f.visible && !sinAnillo.includes(f.nombre)) sinAnillo.push(f.nombre)
  }
  expect(vistos.size, `controles alcanzables con Tab en ${pantalla}`).toBe(total)
  expect.soft(sinAnillo, `controles sin foco visible en ${pantalla}`).toEqual([])
}

test('celular: etiquetas, objetivos de 48 px, teclado y foco visible en cada pantalla', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  const tel = await telefono(browser)
  const t = tel.page
  const revisar = async (pantalla: string) => {
    await revisarTamanos(t, pantalla)
    await recorrerConTab(t, pantalla)
  }
  const { enlace } = await pedirCodigo(page)
  await t.goto(enlace)
  await campoNombre(t).fill(nombreNuevo())
  await revisar('Vincular')
  await boton(t, 'Vincular').focus()
  await t.keyboard.press('Enter')
  await expect(titulo(t, 'Instalar la app')).toBeVisible()
  await revisar('Instalar')
  await boton(t, 'Seguir sin instalar').focus()
  await t.keyboard.press('Enter')
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()

  // Sin nadie que haya entrado no hay datos guardados.
  await tel.context.route('**/api/**', (r) => r.fulfill({ status: 502, body: '' }))
  await t.reload()
  await revisarSinConexion(t)
  await revisar('Sin conexión')
  await tel.context.unroute('**/api/**')
  await t.reload()

  await persona(t, cajero).focus()
  await t.keyboard.press('Space')
  await expect(t.getByLabel(`PIN de ${cajero}`)).toBeFocused()
  await t.keyboard.type(PIN_CAJERO)
  await revisar('¿Quién sos?')
  await t.getByLabel(`PIN de ${cajero}`).focus()
  await t.keyboard.press('Enter')
  await expect(titulo(t, TITULO_INICIO)).toBeVisible()
  await revisar('Inicio')
  await seccion(t, 'Más').focus()
  await t.keyboard.press('Enter')
  await expect(titulo(t, 'Más')).toBeVisible()
  await revisar('Más')
  await boton(t, 'Cambiar de persona').focus()
  await t.keyboard.press('Enter')

  await entrarDueno(t)
  await t.reload()
  await expect(titulo(t, 'Poné tu PIN de nuevo')).toBeVisible()
  await t.getByLabel(/^PIN de /).fill('1')
  await revisar('PIN de nuevo')

  await tel.context.route('**/api/**', (r) => r.fulfill({ status: 502, body: '' }))
  await t.reload()
  // Con datos guardados se consulta.
  await expect(titulo(t, 'Productos')).toBeVisible()
  await revisar('Productos sin conexión')
  await t.locator('button.franja').focus()
  await t.keyboard.press('Enter')
  await expect(titulo(t, 'Datos en el celular')).toBeVisible()
  await revisar('Datos en el celular')
  await tel.context.unroute('**/api/**')

  const [d] = await celulares(page)
  await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  await t.reload()
  // Recién abierta, sin nada guardado que vencer: llega a «Celular dado de baja» o a «Vincular».
  await expect(titulo(t, 'Celular dado de baja')).toBeVisible()
  await revisar('Dado de baja')
  tel.sinErrores([SIN_VINCULAR, RED_CORTADA, /status of 401 /])
})

// ───────── 10. La caja ─────────

// La PC no carga nada del celular ni registra el service worker.
test('celular: la caja no registra service worker ni pide archivos del celular', async ({ page }) => {
  const pedidos: string[] = []
  page.on('request', (r) => pedidos.push(new URL(r.url()).pathname))
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'dispositivos')
  await expect(page.getByRole('region', { name: 'Dispositivos', exact: true })).toBeVisible()
  expect(await page.evaluate(async () => (await navigator.serviceWorker.getRegistrations()).length)).toBe(0)
  await expect(page.locator('link[rel="manifest"][href*="celular"]')).toHaveCount(0)

  // Lo propio de celular.html, según el sw.js de la entrada remota.
  const sw = await (await page.request.get(`${REMOTO}/sw.js`)).text()
  const delCelular = (JSON.parse(/const ARCHIVOS = (\[.*?\])/.exec(sw)![1]) as string[]).filter((a) => /celular/.test(a))
  expect(delCelular.filter((a) => /^\/assets\/celular-.*\.(js|css)$/.test(a)).length).toBeGreaterThanOrEqual(2)
  expect(pedidos.filter((p) => delCelular.includes(p) || p.startsWith('/celular') || p === '/sw.js')).toEqual([])
  const local = await page.request.get('/sw.js')
  expect(local.status()).toBe(404)
})
