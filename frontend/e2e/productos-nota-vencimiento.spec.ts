// T-PC6-05, plan de pantalla (tanda 2), RF-36: la «Nota de vencimiento» en la ficha del producto y su línea ámbar en
// el listado, de punta a punta con el backend real. Producto propio (nombre al azar, se da de baja al final) y un
// Cajero con nombre al azar (se da de baja al final). Guardar, insignia, listado, borrar, 121 letras y el Cajero.
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const NOMBRE = `Queso e2e ${Math.random().toString(36).slice(2, 8)}`
const NOTA = 'Vence 22/12, queda 1 pieza'
let productoId = 0
let cajeroId = 0

const campo = (page: Page) => page.getByLabel('Nota de vencimiento', { exact: true })
const boton = (page: Page) => page.getByTestId('nota-boton')
// Dueño: la nota se guarda con el «Guardar» general de la ficha (T-DIS-23); «Guardar nota» es solo del Cajero.
const guardarFicha = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  await expect(campo(page)).toBeVisible()
}

async function notaApi(page: Page): Promise<string | null> {
  return ((await (await page.request.get(`/api/productos/${productoId}`)).json()) as { nota_vencimiento: string | null }).nota_vencimiento
}

const filaLista = (page: Page) => page.getByTestId('producto-fila').filter({ hasText: NOMBRE })

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 260_000 })
  expect(productoId).toBeGreaterThan(0)
})

// RF-36: sin nota el botón está apagado; al escribir cuenta y se activa; al guardar queda en la ficha.
test('nota: se guarda, y queda en la ficha', async ({ page }) => {
  await entrar(page)
  await expect(page.getByTestId('nota-contador')).toHaveText('0 / 120')
  await expect(boton(page)).toHaveCount(0)
  await campo(page).fill(NOTA)
  await expect(page.getByTestId('nota-contador')).toHaveText('26 / 120')
  await guardarFicha(page).click()
  await expect(page.getByTestId('cambios-sin-guardar')).toHaveCount(0)
  await expect.poll(() => notaApi(page)).toBe(NOTA)
  expect(await notaApi(page)).toBe(NOTA)
  await page.reload()
  await expect(campo(page)).toHaveValue(NOTA)
})

// Un margen con decimales entra en su campo.
test('ficha: el margen con decimales no se corta', async ({ page }) => {
  await entrar(page)
  const margen = page.locator('#prod-margen-calculo')
  await margen.evaluate((i: HTMLInputElement) => (i.value = '39,96'))
  expect(await margen.evaluate((i) => i.scrollWidth <= i.clientWidth)).toBe(true)
})

// RF-36: la ventana «Hay cambios sin guardar» muestra la nota nueva, no la palabra «cambiada».
test('nota: al salir sin guardar se ve la nota nueva', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('Vence 05/2027')
  await page.evaluate(() => (location.hash = '#/ofertas'))
  const ventana = page.getByRole('dialog', { name: 'Hay cambios sin guardar' })
  await expect(ventana).toContainText('Vence 05/2027')
  await expect(ventana).not.toContainText('cambiada')
  await ventana.getByRole('button', { name: 'Descartar los cambios' }).click()
  expect(await notaApi(page)).toBe(NOTA)
})

// RF-36: «Para revisar» › «Con nota de vencimiento» deja el producto en la lista.
test('nota: el filtro «Con nota de vencimiento» lo muestra', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByTestId('para-revisar-por_vencer').click()
  await page.getByTestId('buscar-productos').fill(NOMBRE)
  await expect(filaLista(page)).toHaveCount(1)
})

// RF-36: 121 letras da el error del contrato y no guarda.
test('nota: 121 letras muestra el error y no guarda', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('a'.repeat(121))
  await expect(page.getByTestId('nota-contador')).toHaveText('121 / 120')
  await expect(page.getByRole('alert').filter({ hasText: 'La nota de vencimiento puede tener hasta 120 letras.' })).toBeVisible()
  await expect(campo(page)).toHaveAttribute('aria-invalid', 'true')
  await guardarFicha(page).click()
  expect(await notaApi(page)).toBe(NOTA)
})

// RF-36: el 400 del servidor también se muestra (simulado: el cliente ya frena las 121 letras).
test('nota: el 400 del servidor se muestra tal cual', async ({ page }) => {
  await entrar(page)
  await page.route('**/api/productos/*/nota-vencimiento', (r) =>
    r.fulfill({ status: 400, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'datos_invalidos', mensaje: 'La nota de vencimiento puede tener hasta 120 letras.' } }) }),
  )
  await campo(page).fill('Vence 23/12')
  await guardarFicha(page).click()
  await expect(page.getByRole('alert').filter({ hasText: 'La nota de vencimiento puede tener hasta 120 letras.' })).toBeVisible()
  await page.unroute('**/api/productos/*/nota-vencimiento')
})

// RF-36: vaciar el campo y guardar la ficha borra la nota.
test('nota: se borra vaciando el campo y guardando la ficha', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('')
  await guardarFicha(page).click()
  await expect.poll(() => notaApi(page)).toBeNull()
  expect(await notaApi(page)).toBeNull()
})

// RF-36, RN-21: el Cajero ve la ficha de solo lectura pero puede guardar la nota (sin PIN).
test('nota: el Cajero puede guardarla', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 8) || 'abcdefgh'}`
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  cajeroId = ((await c.json()) as { usuario: { id: number } }).usuario.id
  const o = await page.request.post('/api/operador', con({ usuario_id: cajeroId, pin: PIN_CAJERO }))
  expect(o.status(), await o.text()).toBe(200)
  await page.goto(`/#/productos/${productoId}`)
  await page.reload()
  await expect(campo(page)).toBeVisible()
  await expect(page.getByLabel('Nombre', { exact: true })).toBeDisabled()
  await campo(page).fill('Vence 30/12')
  await boton(page).click()
  // Guardada: el botón queda apagado y la nota está en el backend.
  await expect(boton(page)).toBeDisabled()
  expect(await notaApi(page)).toBe('Vence 30/12')
})

test.afterAll(async ({ browser }: { browser: Browser }) => {
  const ctx = await browser.newContext({ baseURL: ORIGEN })
  try {
    const page = await ctx.newPage()
    await page.goto('/')
    await emparejar(page)
    await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
    const r = ctx.request
    const h = { Origin: ORIGEN }
    const lista = (await (await r.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')
    if (dueno) await r.post('/api/operador', { headers: h, data: { usuario_id: dueno.id, pin: PIN_E2E } })
    if (productoId > 0) await r.post(`/api/productos/${productoId}/baja`, { headers: h })
    if (cajeroId > 0) await r.post(`/api/usuarios/${cajeroId}/baja`, { headers: h, data: { pin: PIN_E2E } })
  } finally {
    await ctx.close()
  }
})
