// RF-36 (propuesta 0143): «Vence el» en la ficha del producto, su aviso en la lista y «Vence pronto», de punta a punta
// con el backend real. Producto y Cajero propios (nombre al azar, se dan de baja al final).
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const NOMBRE = `Queso e2e ${Math.random().toString(36).slice(2, 8)}`
/** Día de Buenos Aires a `n` días de hoy, «AAAA-MM-DD». */
const dia = (n: number) => new Date(Date.now() - 3 * 3_600_000 + n * 86_400_000).toISOString().slice(0, 10)
const VENCE = dia(3)
const alReves = (d: string) => d.split('-').reverse().join('/')
let productoId = 0
let cajeroId = 0

const campo = (page: Page) => page.getByLabel('Vence el', { exact: true })
const boton = (page: Page) => page.getByTestId('vence-boton')
// Dueño: la fecha se guarda con el «Guardar» general de la ficha; «Guardar la fecha» es solo del Cajero.
const guardarFicha = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  await expect(campo(page)).toBeVisible()
}

async function venceApi(page: Page): Promise<string | null> {
  return ((await (await page.request.get(`/api/productos/${productoId}`)).json()) as { vence_el: string | null }).vence_el
}

const filaLista = (page: Page) => page.getByTestId('producto-fila').filter({ hasText: NOMBRE })

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 260_000 })
  expect(productoId).toBeGreaterThan(0)
})

// RF-36: la fecha se guarda con la ficha y queda.
test('vencimiento: se guarda con la ficha', async ({ page }) => {
  await entrar(page)
  await expect(boton(page)).toHaveCount(0)
  await campo(page).fill(VENCE)
  await expect(page.getByTestId('vence-aviso')).toHaveText('en 3 días')
  await guardarFicha(page).click()
  await expect(page.getByTestId('cambios-sin-guardar')).toHaveCount(0)
  await expect.poll(() => venceApi(page)).toBe(VENCE)
  await page.reload()
  await expect(campo(page)).toHaveValue(VENCE)
})

// Un margen con decimales entra en su campo.
test('ficha: el margen con decimales no se corta', async ({ page }) => {
  await entrar(page)
  const margen = page.locator('#prod-margen-calculo')
  await margen.evaluate((i: HTMLInputElement) => (i.value = '39,96'))
  expect(await margen.evaluate((i) => i.scrollWidth <= i.clientWidth)).toBe(true)
})

// RF-36: la ventana «Hay cambios sin guardar» muestra la fecha nueva.
test('vencimiento: al salir sin guardar se ve la fecha nueva', async ({ page }) => {
  await entrar(page)
  await campo(page).fill(dia(60))
  await page.evaluate(() => (location.hash = '#/ofertas'))
  const ventana = page.getByRole('dialog', { name: 'Hay cambios sin guardar' })
  await expect(ventana).toContainText(alReves(dia(60)))
  await ventana.getByRole('button', { name: 'Descartar los cambios' }).click()
  expect(await venceApi(page)).toBe(VENCE)
})

// RF-36: «Vence pronto» deja el producto en la lista, con el aviso en su renglón; «Quitar filtros» vuelve a todo.
test('vencimiento: el filtro «Vence pronto» lo muestra', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByTestId('para-revisar-por_vencer').click()
  await page.getByTestId('buscar-productos').fill(NOMBRE)
  await expect(filaLista(page)).toHaveCount(1)
  await expect(filaLista(page).getByTestId('fila-vence')).toContainText('Vence el')
  await page.getByTestId('quitar-filtros').click()
  await expect(page.getByTestId('para-revisar-por_vencer')).toHaveAttribute('aria-pressed', 'false')
  await expect(page.getByTestId('buscar-productos')).toHaveValue('')
})

// RF-36: una fecha a medias se avisa y no borra la guardada.
test('vencimiento: una fecha a medias no borra la guardada', async ({ page }) => {
  await entrar(page)
  await campo(page).focus()
  await page.keyboard.press('Delete')
  await guardarFicha(page).click()
  await expect(page.getByRole('alert').filter({ hasText: 'Completá la fecha' })).toBeVisible()
  expect(await venceApi(page)).toBe(VENCE)
})

// RF-36: el error del servidor se muestra en el campo.
test('vencimiento: el error del servidor se muestra tal cual', async ({ page }) => {
  await entrar(page)
  await page.route('**/api/productos/*/vencimiento', (r) =>
    r.fulfill({ status: 400, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'datos_invalidos', mensaje: 'Esa fecha de vencimiento no es válida.' } }) }),
  )
  await campo(page).fill(dia(5))
  await guardarFicha(page).click()
  await expect(page.getByRole('alert').filter({ hasText: 'Esa fecha de vencimiento no es válida.' })).toBeVisible()
})

// RF-36: vaciar el campo y guardar borra la fecha.
test('vencimiento: se borra vaciando el campo', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('')
  await guardarFicha(page).click()
  await expect.poll(() => venceApi(page)).toBeNull()
})

// RF-36, RN-21: el Cajero ve la ficha de solo lectura pero puede guardar la fecha (sin PIN).
test('vencimiento: el Cajero puede guardarlo', async ({ page }) => {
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
  await campo(page).fill(dia(4))
  await boton(page).click()
  // Guardada: el botón queda apagado y la fecha está en el backend.
  await expect(boton(page)).toBeDisabled()
  expect(await venceApi(page)).toBe(dia(4))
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
