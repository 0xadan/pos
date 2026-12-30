// T-AND2-01. RF-24 RF-95 RN-28 CP-105 @AND-2: la copia de datos del celular (láminas docs/diseno/android/04g-pantallas.html).
// Sin red de verdad (setOffline) y con IndexedDB del navegador; se mira lo que quedó guardado, no solo la pantalla.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'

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

/** Lo que quedó escrito en el celular. */
const guardado = (t: Page): Promise<{ productos: Array<Record<string, unknown>>; todo: string }> =>
  t.evaluate(async () => {
    const db = await new Promise<IDBDatabase>((si, no) => {
      const r = indexedDB.open('pos-copia')
      r.onsuccess = () => si(r.result)
      r.onerror = () => no(r.error)
    })
    const leer = (almacen: string) =>
      new Promise<unknown[]>((si, no) => {
        const r = db.transaction(almacen).objectStore(almacen).getAll()
        r.onsuccess = () => si(r.result as unknown[])
        r.onerror = () => no(r.error)
      })
    const productos = (await leer('productos')) as Array<Record<string, unknown>>
    const datos = await leer('datos')
    db.close()
    return { productos, todo: JSON.stringify([productos, datos]) }
  })

test('celular: RF-24 en modo avión se abre la app y se consulta un producto; el que se dio de baja se va al actualizar', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const n = sufijo()
  const [queda, sale] = [`Copia queda ${n}`, `Copia sale ${n}`]
  await asegurarProducto(page, { nombre: queda, precioCentavos: 485_000 })
  const idSale = await asegurarProducto(page, { nombre: sale, precioCentavos: 123_000 })
  const cajero = await crearCajero(page)
  const { context, t } = await celular(page, browser)
  await entrar(t, new RegExp(cajero), PIN_CAJERO)

  await context.setOffline(true)
  await t.reload()
  await expect(titulo(t, 'Productos')).toBeVisible()
  await expect(franja(t)).toHaveText(/^Sin conexión · datos de hoy \d\d:\d\d$/)
  await expect(boton(t, 'Producto nuevo')).toHaveCount(0)
  await buscador(t).fill(String(n))
  await expect(t.getByText(sale)).toBeVisible()
  await t.getByText(queda).click()
  // Primero lo que solo tiene la ficha: en la lista puede haber otro producto con el mismo precio.
  await expect(t.getByText(/^Precio de la copia de hoy /)).toBeVisible()
  await expect(t.getByText('$4.850,00')).toBeVisible()
  await expect(boton(t, 'Cambiar precio')).toBeDisabled()
  await expect(boton(t, 'Imprimir etiqueta')).toHaveCount(0)
  await expect(t.getByText(/costo|gana/i)).toHaveCount(0)

  const baja = await page.request.post(`/api/productos/${idSale}/baja`, con({ pin: PIN_E2E }))
  expect(baja.ok(), await baja.text()).toBe(true)
  await context.setOffline(false)
  // Vuelve sola a la ficha que se estaba mirando, ahora con lo de la PC.
  await expect(boton(t, 'Cambiar precio')).toBeEnabled({ timeout: 20_000 })
  await expect(t.getByText(/^Precio de la copia/)).toHaveCount(0)
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Productos', exact: true }).click()
  await franja(t).click()
  await expect(titulo(t, 'Datos en el celular')).toBeVisible()
  const copia = t.waitForResponse((r) => r.url().includes('/api/celular/copia/catalogo?desde='))
  await boton(t, 'Actualizar ahora').click()
  const { completa, borrados } = (await (await copia).json()) as { completa: boolean; borrados: number[] }
  expect(completa).toBe(false)
  expect(borrados).toContain(idSale)
  await expect(boton(t, 'Actualizar ahora')).toBeEnabled()

  await context.setOffline(true)
  await t.reload()
  await buscador(t).fill(String(n))
  await expect(t.getByText(queda)).toBeVisible()
  await expect(t.getByText(sale)).toHaveCount(0)
})

test('celular: CP-105 RF-95 el costo del Dueño no queda guardado cuando entra un Cajero; la baja borra la copia', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const nombre = `Copia del Dueño ${sufijo()}`
  const id = await asegurarProducto(page, { nombre, precioCentavos: 200_000 })
  const cajero = await crearCajero(page)
  const { t } = await celular(page, browser)
  await entrar(t, /Dueño/, PIN_E2E)
  await expect.poll(async () => (await guardado(t)).productos.find((p) => p.id === id)?.costo_centavos).toBe(100_000)

  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Más', exact: true }).click()
  await boton(t, 'Cambiar de persona').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await expect.poll(async () => (await guardado(t)).todo).not.toMatch(/costo|proveedor_id/)
  await entrar(t, new RegExp(cajero), PIN_CAJERO)
  const deCajero = await guardado(t)
  expect(deCajero.productos.find((p) => p.id === id)).toMatchObject({ nombre, precio_centavos: 200_000 })
  expect(deCajero.todo).not.toMatch(/costo|proveedor_id/)

  await bajarCelulares(page)
  await expect(titulo(t, 'Celular dado de baja')).toBeVisible({ timeout: 40_000 })
  await expect.poll(async () => (await guardado(t)).todo).toBe('[[],[]]')
})
