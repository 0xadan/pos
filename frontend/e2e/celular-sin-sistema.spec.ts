// T-AND2-04. RF-95 RN-28 HU-24 @AND-2: vender sin conexión con el local y pasar las ventas a la caja (láminas
// docs/diseno/android/04h-pantallas.html). Sin red de verdad (setOffline) y con lo que quedó escrito en el celular.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros, esperadoDelTurno } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const franja = (t: Page) => t.locator('.franja')
const capturar = async (t: Page, nombre: string) => {
  if (process.env.CAPTURAS) await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}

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

async function crearCajero(page: Page): Promise<string> {
  await bajarCajeros(page)
  const nombre = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return nombre
}

async function vincular(page: Page, t: Page, nombre: string): Promise<void> {
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(nombre)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
}

async function celular(page: Page, browser: Browser, nombre: string, serviceWorkers: 'allow' | 'block'): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, serviceWorkers })
  abiertos.push(context)
  const t = await context.newPage()
  await vincular(page, t, nombre)
  if (serviceWorkers === 'allow') {
    await t.waitForFunction(async () => {
      await navigator.serviceWorker.ready
      return navigator.serviceWorker.controller !== null
    })
  }
  return { context, t }
}

/** Entra y espera la copia. */
async function entrar(t: Page, quien: RegExp, pin: string): Promise<void> {
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
  await expect(franja(t)).toHaveText(/^Al día · datos de /)
}

const irA = (t: Page, seccion: string) => t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: seccion, exact: true }).click()

/** Desde el ticket sin sistema: suma el producto, cobra en efectivo con el importe justo y guarda. */
async function venderEnEfectivo(t: Page, producto: string): Promise<void> {
  await boton(t, 'Buscar').click()
  await t.getByPlaceholder('Nombre o código').fill(producto)
  await boton(t, `Sumar ${producto} al ticket`).click()
  await capturar(t, 'ticket')
  await boton(t, 'Cobrar').click()
  await expect(titulo(t, 'Cobrar')).toBeVisible()
  await capturar(t, 'cobrar')
  await boton(t, 'Guardar la venta').click()
  await expect(titulo(t, 'Venta guardada')).toBeVisible()
}

const enIDB = (t: Page, base: string): Promise<string> =>
  t.evaluate(async (nombre) => {
    const db = await new Promise<IDBDatabase>((si, no) => {
      const r = indexedDB.open(nombre)
      r.onsuccess = () => si(r.result)
      r.onerror = () => no(r.error)
    })
    const todo = await Promise.all(
      [...db.objectStoreNames].map(
        (a) =>
          new Promise<unknown>((si, no) => {
            const r = db.transaction(a).objectStore(a).getAll()
            r.onsuccess = () => si(r.result)
            r.onerror = () => no(r.error)
          }),
      ),
    )
    db.close()
    return JSON.stringify(todo)
  }, base)

/** El efectivo que la caja espera: si una venta entrara dos veces, subiría de más. */
const esperado = async (page: Page): Promise<number> => (await esperadoDelTurno(page)).esperado_efectivo_centavos

test('celular: HU-24 CP-109 CP-112 CP-121 se vende sin conexión, el Cierre avisa, y se pasa con el PIN del Dueño aunque se pierda la respuesta', async ({ page, browser }) => {
  test.slow()
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const producto = `Sin sistema ${sufijo()}`
  await asegurarProducto(page, { nombre: producto, precioCentavos: 250_000 })
  const cajero = await crearCajero(page)
  const nombre = `Celular e2e ${sufijo()}`
  const { context, t } = await celular(page, browser, nombre, 'block')
  await entrar(t, new RegExp(cajero), PIN_CAJERO)
  const antes = await esperado(page)

  await context.setOffline(true)
  await irA(t, 'Más')
  await t.getByRole('main').getByText('Vender', { exact: true }).click()
  await expect(t.getByRole('main')).toContainText(`Vende ${cajero}`, { timeout: 40_000 })
  await expect(t.getByRole('main')).not.toContainText('Sin PIN')
  await expect(franja(t)).toHaveText(/^Sin conexión · precios de hoy \d\d:\d\d$/)
  await venderEnEfectivo(t, producto)
  await capturar(t, 'guardada')
  await boton(t, 'Otra venta').click()
  await venderEnEfectivo(t, producto)

  await context.setOffline(false)
  await boton(t, 'Ver las guardadas').click()
  await expect(t.getByRole('main')).toContainText('2 ventas')
  await expect(franja(t)).toHaveText(/^(Al día|Conectado) · /, { timeout: 40_000 })

  // La PC se entera sola: el Cierre Z lo avisa y no se frena (CP-121).
  type Aviso = { con_ventas: { nombre: string; cantidad: number; total_centavos: number }[] }
  await expect
    .poll(async () => ((await (await page.request.get('/api/caja/ventas-en-celulares')).json()) as Aviso).con_ventas.find((c) => c.nombre === nombre))
    .toMatchObject({ cantidad: 2, total_centavos: 500_000 })
  await page.keyboard.press('z')
  const z = page.getByRole('dialog', { name: 'Cerrar el turno' })
  await z.getByLabel('Monedas').fill('0')
  await z.getByLabel('Monedas').press('Enter')
  await expect(z.getByTestId('cierre-aviso-celular').filter({ hasText: nombre })).toContainText('tiene 2 ventas sin pasar por $5.000.')
  await expect(z.getByRole('button', { name: /^Cerrar el turno/ })).toBeEnabled()
  if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/cierre.png` })
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')

  await t.evaluate(() => (location.hash = '#/mas'))
  await t.getByText('Tenés 2 ventas para pasar a la caja').click()
  await expect(boton(t, 'Pasar 2 ventas')).toBeEnabled()
  await capturar(t, 'pasar')
  await boton(t, 'Pasar 2 ventas').click()
  await t.getByLabel('PIN del Dueño').fill('0000')
  await boton(t, 'Pasar').click()
  await expect(t.getByRole('alert')).toBeVisible()
  expect(await esperado(page)).toBe(antes)

  // La caja las recibe y la respuesta se pierde.
  await t.route('**/api/celular/ventas-sin-sistema/pasar', async (ruta) => {
    await ruta.fetch()
    await ruta.abort('connectionreset')
  })
  await t.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await boton(t, 'Pasar').click()
  await expect(t.getByRole('main')).toContainText('Se cortó mientras pasaban')
  await capturar(t, 'corte')
  expect(await esperado(page)).toBe(antes + 500_000)

  await t.unroute('**/api/celular/ventas-sin-sistema/pasar')
  await boton(t, 'Pasar de nuevo').click()
  await t.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await boton(t, 'Pasar').click()
  await expect(titulo(t, 'Listo')).toBeVisible()
  await expect(t.getByRole('main')).toContainText('2 ventas')
  await capturar(t, 'listo')
  expect(await esperado(page)).toBe(antes + 500_000)
  await boton(t, 'Terminar').click()
  await expect(titulo(t, 'Más')).toBeVisible()
  await expect(t.getByText('Ventas guardadas')).toHaveCount(0)
  expect(await enIDB(t, 'pos-ventas')).not.toContain(producto)
})

test('celular: CP-120 CP-122 sin nadie adentro se elige el nombre y se borran los costos; dado de baja, las ventas siguen y las pasa el Dueño sin PIN', async ({ page, browser }) => {
  test.slow()
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const producto = `Sin sistema ${sufijo()}`
  await asegurarProducto(page, { nombre: producto, precioCentavos: 180_000 })
  const cajero = await crearCajero(page)
  const { context, t } = await celular(page, browser, `Celular e2e ${sufijo()}`, 'allow')
  await entrar(t, /Dueño/, PIN_E2E)
  await expect.poll(() => enIDB(t, 'pos-copia')).toContain('costo_centavos')

  await context.setOffline(true)
  await t.reload()
  await boton(t, 'Vender').click()
  await expect(titulo(t, '¿Quién vende?')).toBeVisible()
  await capturar(t, 'quien')
  await boton(t, `${cajero} Cajero`).click()
  await expect(t.getByRole('main')).toContainText(`Vende ${cajero}`)
  await expect(t.getByRole('main')).toContainText('Sin PIN')
  await expect.poll(() => enIDB(t, 'pos-copia')).not.toContain('costo_centavos')

  // El ticket a medias sobrevive a cerrar la app.
  await boton(t, 'Buscar').click()
  await t.getByPlaceholder('Nombre o código').fill(producto)
  await boton(t, `Sumar ${producto} al ticket`).click()
  await expect.poll(() => enIDB(t, 'pos-ventas')).toContain(producto)
  expect(await enIDB(t, 'pos-ventas')).toContain('"precios":')
  await t.reload()
  await expect(t.getByRole('main')).toContainText(producto)
  await expect(t.getByRole('main')).toContainText(`Vende ${cajero}`)
  await boton(t, 'Cancelar la venta').click()
  await t.getByRole('alertdialog').getByRole('button', { name: 'Cancelar la venta' }).click()
  await expect.poll(() => enIDB(t, 'pos-ventas')).not.toContain(producto)

  // Con un cobro del que no se sabe, ni reabriendo la app en esa dirección se puede cargar otra venta.
  const PENDIENTE = 'pos.celular.venta_pendiente'
  await t.evaluate((k) => localStorage.setItem(k, JSON.stringify({ ventaId: 999_999, totalCentavos: 180_000, medio: 'EFECTIVO' })), PENDIENTE)
  await t.evaluate(() => (location.hash = '#/sin-sistema'))
  await t.reload()
  await expect(t.getByRole('main')).toBeVisible()
  await expect(t.getByRole('main')).toContainText('No sabemos si una venta quedó hecha')
  await expect(boton(t, 'Vender')).toHaveCount(0)
  await expect(titulo(t, '¿Quién vende?')).toHaveCount(0)
  await t.evaluate((k) => localStorage.removeItem(k), PENDIENTE)
  await t.evaluate(() => (location.hash = '#/sin-sistema'))
  await t.reload()
  await expect(titulo(t, '¿Quién vende?')).toBeVisible()
  await boton(t, `${cajero} Cajero`).click()

  await venderEnEfectivo(t, producto)
  // El borrador se fue en la misma escritura que la venta.
  expect(await enIDB(t, 'pos-ventas')).not.toContain('"precios":')
  await boton(t, 'Otra venta').click()
  await venderEnEfectivo(t, producto)

  // Cargada por error: se tacha, no se borra ni se pasa.
  await boton(t, 'Ver las guardadas').click()
  await t.getByRole('main').getByRole('link').first().click()
  await boton(t, 'Marcar como cargada por error').click()
  await boton(t, 'Marcar').click()
  await expect(t.getByRole('main')).toContainText('1 venta')
  await expect(t.getByText('Por error')).toHaveCount(1)
  await capturar(t, 'guardadas')

  // La baja borra la copia y no las ventas.
  await bajarCelulares(page)
  await context.setOffline(false)
  await expect(titulo(t, 'Celular dado de baja')).toBeVisible({ timeout: 40_000 })
  await expect(t.getByRole('main')).toContainText('Hay 1 venta guardada sin pasar')
  await capturar(t, 'baja')
  await expect.poll(() => enIDB(t, 'pos-copia')).not.toContain(producto)
  expect(await enIDB(t, 'pos-ventas')).toContain(producto)

  await vincular(page, t, `Celular e2e ${sufijo()}`)
  await entrar(t, /Dueño/, PIN_E2E)
  await t.getByText('Tenés 1 venta para pasar a la caja').click()
  await expect(t.getByRole('main')).toContainText('1 cargada por error')
  await boton(t, 'Pasar 1 venta').click()
  await expect(titulo(t, 'Listo')).toBeVisible()
  await expect(t.getByRole('main')).toContainText('Entró 1 venta')
  await expect(t.getByLabel('PIN del Dueño')).toHaveCount(0)
})
