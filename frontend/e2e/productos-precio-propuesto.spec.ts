// Auditoría 2026-12-26, U-124, U-125 y U-126 (propuesta 0150, opción A). RF-40.
// En un producto ya guardado, cargar el costo no cambia el precio de venta: la ficha propone el que saldría y el Dueño
// lo acepta con «Usar $…». El recuadro «Margen» muestra lo que se gana de verdad, igual que el renglón «Ganás…».
// Escribir el margen sí calcula el precio. La e2e corre sin redondeo de precios (e2e/servidor.sh): los importes son exactos.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, teclearHumano } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const SUF = Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 6) || 'abcdef'
const CATEGORIA = `Almacén ${SUF}`
const OTRA_CATEGORIA = `Kiosco ${SUF}`
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const ids: number[] = []
let categoriaId = 0

const costo = (page: Page) => page.locator('#prod-costo')
const precio = (page: Page) => page.locator('#prod-precio')
const margen = (page: Page) => page.locator('#prod-margen-calculo')
const ganancia = (page: Page) => page.getByTestId('costo-final-ganancia')
const propuesta = (page: Page) => page.getByTestId('precio-propuesto')
const usar = (page: Page) => page.getByTestId('usar-precio-propuesto')
const guardar = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

/** Categoría propia con 30 % de margen (se crea una vez). */
async function categoria(page: Page): Promise<number> {
  if (categoriaId > 0) return categoriaId
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
  const general = cats.find((x) => x.nombre === 'General')
  if (!general) throw new Error('falta la categoría General')
  const r = await page.request.post('/api/categorias', con({ rubro_id: general.rubro_id, nombre: CATEGORIA, margen_objetivo_pb: 3000, controla_stock: false }))
  expect(r.status(), await r.text()).toBe(201)
  categoriaId = ((await r.json()) as { id: number }).id
  return categoriaId
}

async function crear(page: Page, nombre: string, costoCentavos: number, precioCentavos: number): Promise<number> {
  const r = await page.request.post('/api/productos', con({
    referencia: null, nombre, marca: null, categoria_id: await categoria(page), proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
    costo_centavos: costoCentavos, precio_venta_centavos: precioCentavos, precio_kg_centavos: null, margen_estimado_pb: null,
  }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  ids.push(id)
  return id
}

async function abrir(page: Page, id: number, nombre: string): Promise<void> {
  await page.goto(`/#/productos/${id}`)
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(nombre)
}

async function guardado(page: Page, id: number): Promise<[number, number]> {
  const p = (await (await page.request.get(`/api/productos/${id}`)).json()) as { costo_centavos: number; precio_venta_centavos: number }
  return [p.costo_centavos, p.precio_venta_centavos]
}

// U-124 y U-126: producto a $110 sin costo. Se tipea «70» tecla por tecla.
test('tipear el costo no cambia el precio, no traba el guardado y el Margen es el real', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Galletitas ${SUF}`
  const id = await crear(page, nombre, 0, 11_000) // sin costo
  await abrir(page, id, nombre)
  await expect(precio(page)).toHaveValue('110')

  // Sin costo el recuadro trae «0»: se vacía y se tipea de a una tecla.
  await costo(page).fill('')
  await teclearHumano(costo(page), '70')

  // El precio no se toca y el margen es el del costo entero: (110 − 70) / 70 = 57,1 %, no el del primer dígito.
  await expect(ganancia(page)).toContainText('Costo $70')
  await expect(ganancia(page)).toContainText('Ganás $40 (57,1 %)')
  await expect(margen(page)).toHaveValue('57,1')
  await expect(precio(page)).toHaveValue('110')
  await expect(page.getByTestId('precio-calculo-error')).toHaveCount(0)
  await expect(page.getByText('Calculado: costo + margen')).toHaveCount(0)

  // Sin costo anterior, propone con el margen de la categoría: $70 + 30 % = $91.
  await expect(propuesta(page)).toContainText(`Con 30 % de margen (${CATEGORIA}) daría $91.`)
  await expect(usar(page)).toHaveText('Usar $91')

  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await guardado(page, id)).toEqual([7_000, 11_000])
})

// U-125: producto con costo $100 y precio $150 (gana 50 %). El costo pasa a $120.
test('cambiar el costo propone el precio con el margen que tenía y «Usar» lo escribe', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Chocolinas ${SUF}`
  const id = await crear(page, nombre, 10_000, 15_000)
  await abrir(page, id, nombre)
  await expect(ganancia(page)).toContainText('Ganás $50 (50 %)')
  await expect(margen(page)).toHaveValue('50')

  await costo(page).fill('120')
  await expect(ganancia(page)).toContainText('Ganás $30 (25 %)')
  await expect(margen(page)).toHaveValue('25')
  await expect(precio(page)).toHaveValue('150')
  await expect(propuesta(page)).toContainText('Para seguir ganando 50 % daría $180.')
  // Sin tocar «Usar», el precio sigue igual aunque pase el tiempo del cálculo.
  await page.waitForTimeout(600)
  await expect(precio(page)).toHaveValue('150')

  // Con el teclado: «Usar» se activa con Enter sin guardar la ficha, y el foco pasa al precio, donde Enter sí guarda.
  await usar(page).focus()
  await page.keyboard.press('Enter')
  await expect(precio(page)).toHaveValue('180')
  await expect(margen(page)).toHaveValue('50')
  await expect(ganancia(page)).toContainText('Ganás $60 (50 %)')
  await expect(propuesta(page)).toHaveCount(0)
  await expect(precio(page)).toBeFocused()
  expect(await guardado(page, id)).toEqual([10_000, 15_000])

  await page.keyboard.press('Enter')
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await guardado(page, id)).toEqual([12_000, 18_000])
})

// El margen «que tenía» es el exacto, no el que se lee con un decimal: $110 sobre $70 es 57,14 %, y con «57,1» el
// mismo costo daría $109,97.
test('el margen que tenía no pierde precisión: el mismo costo no propone nada y el doble propone el doble', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Galletitas ${SUF}`
  const id = await crear(page, nombre, 7_000, 11_000)
  await abrir(page, id, nombre)
  await expect(margen(page)).toHaveValue('57,1')

  await costo(page).fill('70,00')
  await expect(ganancia(page)).toContainText('Ganás $40 (57,1 %)')
  await page.waitForTimeout(600)
  await expect(propuesta(page)).toHaveCount(0)

  await costo(page).fill('140')
  await expect(propuesta(page)).toContainText('Para seguir ganando 57,1 % daría $220.')
  await expect(usar(page)).toHaveText('Usar $220')
  await expect(precio(page)).toHaveValue('110')
})

// Con una propuesta a la vista, cambiar la categoría la vuelve a calcular con el margen de la categoría nueva, y el
// recuadro «Margen» sigue diciendo lo que se gana con el precio que está arriba.
test('cambiar la categoría con una propuesta a la vista la recalcula', async ({ page }) => {
  await abrirEmparejada(page)
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; rubro_id: number }>
  const r = await page.request.post('/api/categorias', con({ rubro_id: cats.find((x) => x.id === categoriaId)!.rubro_id, nombre: OTRA_CATEGORIA, margen_objetivo_pb: 5000, controla_stock: false }))
  expect(r.status(), await r.text()).toBe(201)
  const nombre = `Caramelos ${SUF}`
  const id = await crear(page, nombre, 0, 11_000)
  await abrir(page, id, nombre)

  await costo(page).fill('70')
  await expect(propuesta(page)).toContainText(`Con 30 % de margen (${CATEGORIA}) daría $91.`)
  await expect(margen(page)).toHaveValue('57,1')

  await page.locator('#prod-categoria').selectOption({ label: OTRA_CATEGORIA })
  await expect(propuesta(page)).toContainText(`Con 50 % de margen (${OTRA_CATEGORIA}) daría $105.`)
  await expect(usar(page)).toHaveText('Usar $105')
  await expect(margen(page)).toHaveValue('57,1')
  await expect(precio(page)).toHaveValue('110')
})

// Escribir el margen es pedir el precio: se sigue calculando solo. Y un costo con Enter enseguida guarda el costo, no otro precio.
test('escribir el Margen calcula el precio; el costo con Enter enseguida no lo cambia', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Yerba ${SUF}`
  const id = await crear(page, nombre, 10_000, 15_000)
  await abrir(page, id, nombre)
  await expect(margen(page)).toHaveValue('50')

  await margen(page).fill('40')
  await expect(precio(page)).toHaveValue('140')
  await expect(page.getByText('Calculado: costo + margen')).toBeVisible()
  await expect(propuesta(page)).toHaveCount(0)

  await costo(page).fill('200')
  await costo(page).press('Enter')
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await guardado(page, id)).toEqual([20_000, 14_000])
})

test('limpieza: da de baja los productos de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  for (const id of ids) await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
  expect(ids.length).toBe(5)
})
