// T-AND2-05. RF-24 RN-29 HU-20 @AND-2: anotar sin conexión y que suba solo (láminas docs/diseno/android/04l-pantallas.html).
// Sin red de verdad (setOffline); lo que llegó se mira en la PC.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros, descartarEtiquetasPendientesDe } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

async function bajarCelulares(page: Page): Promise<void> {
  const r = await page.request.get('/api/dispositivos')
  if (!r.ok()) return
  const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
  for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
}

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  await bajarCelulares(page).catch(() => undefined)
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const franja = (t: Page) => t.locator('.franja')
const buscador = (t: Page) => t.getByRole('searchbox')

async function crearCajero(page: Page): Promise<string> {
  await bajarCajeros(page)
  const nombre = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return nombre
}

/** Celular vinculado, en «¿Quién sos?», con el service worker andando. */
async function celular(page: Page, browser: Browser): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const t = await context.newPage()
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await t.waitForFunction(async () => {
    await navigator.serviceWorker.ready
    return navigator.serviceWorker.controller !== null
  })
  return { context, t }
}

/** Entra y espera la copia. */
async function entrar(t: Page, quien: RegExp, pin: string): Promise<void> {
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
  await expect(franja(t)).toHaveText(/^Al día · datos de /)
}

const faltantesDe = async (page: Page, id: number): Promise<number> => {
  const l = (await (await page.request.get('/api/faltantes')).json()) as { faltantes?: unknown[] } | unknown[]
  return (JSON.stringify(l).match(new RegExp(`"producto_id":${id}[,}]`, 'g')) ?? []).length
}
const etiquetasDe = async (page: Page, id: number): Promise<number> =>
  (JSON.stringify(await (await page.request.get('/api/etiquetas')).json()).match(new RegExp(`"producto_id":${id}[,}]`, 'g')) ?? []).length

test('celular: CP-114 CP-115 lo anotado sin conexión sube solo, una sola vez, y lo que no entra dice por qué', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const n = sufijo()
  const [queda, sale] = [`Anotar queda ${n}`, `Anotar sale ${n}`]
  const idQueda = await asegurarProducto(page, { nombre: queda, precioCentavos: 485_000 })
  const idSale = await asegurarProducto(page, { nombre: sale, precioCentavos: 123_000 })
  const cajero = await crearCajero(page)
  const { context, t } = await celular(page, browser)
  await entrar(t, new RegExp(cajero), PIN_CAJERO)
  expect(await faltantesDe(page, idQueda)).toBe(0)
  await descartarEtiquetasPendientesDe(page, queda)
  expect(await etiquetasDe(page, idQueda)).toBe(0)

  await context.setOffline(true)
  await t.reload()
  await expect(titulo(t, 'Productos')).toBeVisible()
  const abrirProducto = async (nombre: string) => {
    await buscador(t).fill(String(n))
    await t.getByText(nombre).click()
    await expect(titulo(t, 'Producto')).toBeVisible()
    await expect(t.getByRole('main')).toContainText(nombre)
  }
  await abrirProducto(queda)
  await boton(t, 'Se acabó').click()
  await expect(t.getByText('Anotado. Sube solo al volver la conexión')).toBeVisible()
  await expect(boton(t, 'Se acabó')).toBeDisabled()
  await expect(franja(t)).toHaveText(/^Sin conexión · datos de hoy \d\d:\d\d · 1 por subir$/)
  // Deshacer antes de que salga, y otra vez.
  await boton(t, 'Deshacer').click()
  await expect(boton(t, 'Se acabó')).toBeEnabled()
  await boton(t, 'Se acabó').click()
  await boton(t, 'Pedir etiqueta').click()
  await expect(t.getByText('Etiqueta pedida. Sube solo al volver la conexión')).toBeVisible()
  await boton(t, 'Volver').click()
  await abrirProducto(sale)
  await boton(t, 'Se acabó').click()
  await expect(franja(t)).toHaveText(/ · 3 por subir$/)

  // Sigue ahí al cerrar y abrir la app.
  await t.reload()
  await franja(t).click()
  await expect(t.getByText('Por subir · 3')).toBeVisible()
  await expect(t.getByRole('main')).toContainText(`Etiqueta de ${queda}hoy `)

  const baja = await page.request.post(`/api/productos/${idSale}/baja`, con({ pin: PIN_E2E }))
  expect(baja.ok(), await baja.text()).toBe(true)
  // El primer envío llega y se pierde la respuesta.
  let envios = 0
  await context.route('**/api/celular/anotaciones', async (ruta) => {
    envios++
    if (envios > 1) return ruta.continue()
    await ruta.fetch()
    await ruta.abort('connectionreset')
  })
  await context.setOffline(false)

  await expect(t.getByText('No se pudo subir · 1')).toBeVisible({ timeout: 40_000 })
  expect(envios).toBeGreaterThan(1)
  await expect(t.getByText(/^Por subir/)).toHaveCount(0)
  await expect(t.getByText('El producto está dado de baja.')).toBeVisible()
  await expect(franja(t)).toHaveText(/^1 cambio no se pudo subir · /)
  expect(await faltantesDe(page, idQueda)).toBe(1)
  expect(await etiquetasDe(page, idQueda)).toBe(1)
  expect(await faltantesDe(page, idSale)).toBe(0)

  // Reintentar dice lo mismo; descartar la saca y no vuelve.
  const otra = t.waitForResponse((r) => r.url().includes('/api/celular/anotaciones'))
  await boton(t, 'Reintentar').click()
  await otra
  await expect(t.getByText('No se pudo subir · 1')).toBeVisible()
  await boton(t, 'Descartar').click()
  await t.getByRole('dialog').getByRole('button', { name: 'Descartar', exact: true }).click()
  await expect(t.getByText(/^No se pudo subir/)).toHaveCount(0)
  // La hoja sale del historial (lib/atras.ts): recargar en el medio corta la navegación.
  await t.waitForFunction(() => (history.state as { posAtras?: boolean } | null)?.posAtras !== true)
  await t.reload()
  await expect(franja(t)).toHaveText(/^(Al día|Conectado) · /)
  await page.request.delete(`/api/productos/${idQueda}/faltante`, { headers: { Origin: ORIGEN } })
})
