// T-PC6-20, tanda 4a (RF-92, CP-75): «Sumar impuestos» en la ficha del producto, de punta a punta con el backend real
// (POST /api/catalogo/costo-con-impuestos). Producto propio (nombre al azar, se da de baja al final) y un Cajero con
// nombre al azar (se da de baja al final). $1.200 + IVA 21 % + otros 3 % → se guarda $1.488; «Ya es el precio final»
// → se guarda $1.200; el Cajero no ve el botón ni el costo. La compra y la boleta van en la tanda siguiente.
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const NOMBRE = `Gaseosa e2e ${Math.random().toString(36).slice(2, 8)}`
let productoId = 0
let cajeroId = 0

const modal = (page: Page) => page.getByTestId('modal-costo-impuestos')
const guardar = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(NOMBRE)
}

async function costoApi(page: Page): Promise<number> {
  return ((await (await page.request.get(`/api/productos/${productoId}`)).json()) as { costo_centavos: number }).costo_centavos
}

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 260_000 })
  expect(productoId).toBeGreaterThan(0)
})

// CP-75: $1.200 + 21 % + 3 % → $1.488; el modal calcula con la API y «Usar» deja el costo final en el campo.
test('costo con impuestos: $1.200 + IVA 21 % + otros 3 % se guarda como $1.488', async ({ page }) => {
  await entrar(page)
  await page.getByTestId('sumar-impuestos').click()
  await expect(modal(page)).toBeVisible()
  await expect(modal(page).getByRole('heading', { name: `Costo de ${NOMBRE}` })).toBeVisible()
  // Producto existente: arranca en «Ya es el precio final» con su costo ($1.300).
  await expect(page.getByTestId('costo-modo-final')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('costo-precio')).toHaveValue('1.300')
  // Al pasar a «Falta sumar impuestos» el precio del proveedor arranca vacío (nunca se suma sobre un costo final).
  await page.getByTestId('costo-modo-sumar').click()
  await expect(page.getByTestId('costo-precio')).toHaveValue('')
  await expect(page.getByTestId('costo-usar')).toBeDisabled()
  await page.getByTestId('costo-precio').fill('1200')
  await expect(page.getByTestId('costo-iva-2100')).toHaveAttribute('aria-pressed', 'true')
  await page.getByTestId('costo-otros').fill('3')
  await expect(page.getByTestId('costo-final')).toHaveText('$1.488')
  await expect(page.getByTestId('costo-fila-iva')).toHaveText('$252')
  await expect(page.getByTestId('costo-fila-otros')).toHaveText('$36')
  await page.getByRole('button', { name: 'Usar $1.488' }).click()
  await expect(modal(page)).toHaveCount(0)
  await expect(page.locator('#prod-costo')).toHaveValue('1.488')
  await expect(page.getByTestId('costo-desglose-ficha')).toHaveText('Costo final: $1.200 + IVA 21 % ($252) + otros impuestos 3 % ($36).')
  await guardar(page).click()
  await expect(page.getByText('Cambios guardados.')).toBeVisible()
  expect(await costoApi(page)).toBe(148_800)
  await expect(page.getByTestId('costo-desglose-ficha')).toHaveCount(0)
})

// CP-75: «Ya es el precio final» no suma nada: $1.200 se guarda como $1.200.
test('costo con impuestos: «Ya es el precio final» guarda $1.200 sin sumar nada', async ({ page }) => {
  await entrar(page)
  await page.getByTestId('sumar-impuestos').click()
  await expect(page.getByTestId('costo-modo-final')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('costo-precio')).toHaveValue('1.488')
  await page.getByTestId('costo-precio').fill('1200')
  await expect(page.getByTestId('costo-final')).toHaveText('$1.200')
  await page.getByRole('button', { name: 'Usar $1.200' }).click()
  await expect(page.locator('#prod-costo')).toHaveValue('1.200')
  await expect(page.getByTestId('costo-desglose-ficha')).toHaveCount(0)
  await guardar(page).click()
  await expect(page.getByText('Cambios guardados.')).toBeVisible()
  expect(await costoApi(page)).toBe(120_000)
})

// El porcentaje fuera de 0 a 100 % lo rechaza la API: mensaje en el campo y «Usar» apagado (nunca cae al campo).
test('costo con impuestos: otros impuestos de 120 % muestra el error y no deja usar el costo', async ({ page }) => {
  await entrar(page)
  await page.getByTestId('sumar-impuestos').click()
  await page.getByTestId('costo-modo-sumar').click()
  await page.getByTestId('costo-precio').fill('1200')
  await page.getByTestId('costo-otros').fill('120')
  await expect(page.getByTestId('costo-error')).toHaveText('✕ Los otros impuestos van de 0 a 100 %.')
  await expect(page.getByTestId('costo-usar')).toBeDisabled()
  await expect(page.getByTestId('costo-usar')).toHaveText('Usar este costo')
  await page.getByTestId('costo-cancelar').click()
  await expect(modal(page)).toHaveCount(0)
  await expect(page.locator('#prod-costo')).toHaveValue('1.200')
  expect(await costoApi(page)).toBe(120_000)
})

// RN-21: el Cajero ve la ficha de solo lectura, sin costos y sin «Sumar impuestos».
test('costo con impuestos: el Cajero no ve el selector ni el costo', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 8) || 'abcdefgh'}`
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  cajeroId = ((await c.json()) as { usuario: { id: number } }).usuario.id
  const o = await page.request.post('/api/operador', con({ usuario_id: cajeroId, pin: PIN_CAJERO }))
  expect(o.status(), await o.text()).toBe(200)
  await page.goto(`/#/productos/${productoId}`)
  await page.reload()
  await expect(page.getByLabel('Nombre', { exact: true })).toBeDisabled()
  await expect(page.getByTestId('sumar-impuestos')).toHaveCount(0)
  await expect(page.locator('#prod-costo')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Calcular con el margen de la categoría' })).toHaveCount(0)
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
