// T-PC6-18, plan de pantalla (tanda 1), RF-16: «Contenido neto» en la ficha del producto, de punta a punta
// con el backend real. Producto propio (nombre al azar). Carga 400 g y reaparece; 2.250 ml;
// vacío manda null/null; el 400 del contrato queda en el campo; pasar a pesable lo oculta y lo vacía.
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarProducto } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const NOMBRE = `Dulce e2e ${Math.random().toString(36).slice(2, 8)}`
let productoId = 0

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(NOMBRE)
}

const campo = (page: Page) => page.locator('#prod-contenido')
const unidad = (page: Page) => page.locator('#prod-contenido-unidad')
const guardar = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

async function api(page: Page): Promise<{ contenido_milesimas: number | null; unidad_contenido: string | null; tipo: string }> {
  return (await (await page.request.get(`/api/productos/${productoId}`)).json()) as never
}

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 260_000 })
  expect(productoId).toBeGreaterThan(0)
})

// RF-16: 400 g se guarda y reaparece.
test('contenido neto: 400 g se guarda y reaparece', async ({ page }) => {
  await entrar(page)
  // T-DIS-21: el rótulo es «Contenido neto» y no hay frase de ayuda fija; la unidad se elige entre g y ml.
  await expect(page.getByLabel('Contenido neto', { exact: true })).toBeVisible()
  await expect(page.getByLabel('Unidad del contenido neto')).toHaveValue('G')
  await expect(unidad(page).locator('option')).toHaveText(['g', 'ml'])
  await campo(page).fill('400')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await api(page)).toMatchObject({ contenido_milesimas: 400, unidad_contenido: 'G' })
  await page.reload()
  await expect(campo(page)).toHaveValue('400')
  await expect(unidad(page)).toHaveValue('G')
})

// RF-16: 2.250 ml.
test('contenido neto: 2.250 ml se guarda y reaparece', async ({ page }) => {
  await entrar(page)
  await unidad(page).selectOption('ML')
  await expect(unidad(page)).toHaveValue('ML')
  await campo(page).fill('2.250')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await api(page)).toMatchObject({ contenido_milesimas: 2250, unidad_contenido: 'ML' })
  await page.reload()
  await expect(campo(page)).toHaveValue('2.250')
  await expect(unidad(page)).toHaveValue('ML')
})

// RF-16: el 400 del contrato queda en el campo.
test('contenido neto: el 400 del contrato se muestra en el campo', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('0')
  await guardar(page).click()
  await expect(page.locator('#prod-contenido-error')).toHaveText('El contenido neto no es válido.')
  await expect(campo(page)).toHaveAttribute('aria-invalid', 'true')
  expect(await api(page)).toMatchObject({ contenido_milesimas: 2250 })
})

// RF-16: sin dato manda null/null.
test('contenido neto: vacío borra el dato', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await api(page)).toMatchObject({ contenido_milesimas: null, unidad_contenido: null })
})

// RF-16: pasar a pesable oculta el campo y manda vacío (el backend rechaza el contenido en pesables).
test('contenido neto: pasar a pesable lo oculta y lo vacía', async ({ page }) => {
  await entrar(page)
  await campo(page).fill('400')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  await page.getByTestId('tipo-producto').selectOption('PESABLE')
  await expect(campo(page)).toHaveCount(0)
  await page.getByLabel('Precio por kg').fill('2600')
  await page.getByLabel('PLU (100 a 399)').fill(String(200 + Math.floor(Math.random() * 100)))
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await api(page)).toMatchObject({ tipo: 'PESABLE', contenido_milesimas: null, unidad_contenido: null })
})
