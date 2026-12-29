// Correcciones de la ficha de Productos (auditoría 2026-12-20): «+ Nuevo producto» después de crear abre una ficha en
// blanco (no la del recién creado), Enter en «Agregar código» no manda el formulario del producto, producto y grupo
// inexistentes muestran su aviso con «Volver a la lista» y «Dar de baja» pide confirmar. Sin pruebas de teclado de la caja.
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarProducto } from './ayudas'

const S = `${Date.now() % 100000}`
const NOMBRE = `Ficha Corr ${S}`

async function irAProductos(page: Page): Promise<void> {
  await page.goto('/#/productos')
  await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
}

test('«+ Nuevo producto» después de crear deja la ficha en blanco y lo creado no se pisa', async ({ page }) => {
  await abrirEmparejada(page)
  await irAProductos(page)
  // Con la lista vacía, «Producto nuevo» está también en el cartel «Todavía no cargaste productos.»: va el de la cabecera.
  const nuevo = page.getByTestId('cabecera-gestion').getByRole('link', { name: 'Producto nuevo' })
  await nuevo.click()
  await expect(page.getByRole('heading', { name: 'Producto nuevo', level: 2 })).toBeVisible()
  await page.getByLabel('Nombre', { exact: true }).fill(NOMBRE)
  await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })
  await page.getByLabel('Precio de venta', { exact: true }).fill('800')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: NOMBRE, level: 2 })).toBeVisible()

  await nuevo.click()
  await expect(page).toHaveURL(/#\/productos\/nuevo$/)
  await expect(page.getByRole('heading', { name: 'Producto nuevo', level: 2 })).toBeVisible()
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue('')
  await expect(page.getByLabel('Precio de venta', { exact: true })).toHaveValue('')
})

test('producto inexistente por enlace: «No encontramos ese producto.» y «Volver a la lista», sin formulario', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/999999999')
  await expect(page.getByText('No encontramos ese producto.')).toBeVisible()
  await expect(page.getByTestId('producto-error-carga').getByRole('button', { name: 'Volver a la lista' })).toBeVisible()
  await expect(page.getByTestId('ficha-panel')).toHaveCount(0)
  await page.getByRole('button', { name: 'Volver a la lista' }).click()
  await expect(page).toHaveURL(/#\/productos$/)
})

test('grupo inexistente por enlace: aviso con «Volver a la lista» y sin Guardar', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/grupos/999999999')
  await expect(page.getByTestId('grupo-error-carga')).toBeVisible()
  await expect(page.getByTestId('ficha-grupo-panel').getByRole('button', { name: 'Guardar' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Volver a la lista' }).click()
  await expect(page).toHaveURL(/#\/productos\/grupos$/)
})

test('Enter en «Otro código» guarda la ficha con el código nuevo (RF-12)', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: `Codigo Enter ${S}`, precioCentavos: 100_000 })
  await page.goto(`/#/productos/${id}`)
  const panel = page.getByTestId('ficha-panel')
  await expect(panel.getByRole('heading', { name: `Codigo Enter ${S}`, level: 2 })).toBeVisible()
  const nuevo = `77988${S}`.padEnd(13, '0')
  await panel.getByTestId('agregar-codigo').click()
  const campo = panel.getByLabel('Otro código', { exact: true }).first()
  await campo.fill(nuevo)
  await campo.press('Enter')
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  // El producto no tenía código: el primero de una unidad queda como principal.
  await expect(panel.getByLabel('Código principal', { exact: true })).toHaveValue(nuevo)
})

test('«Dar de baja» pide confirmar (foco en Cancelar) y solo cambia el estado, sin pisar lo escrito', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: `Baja Conf ${S}`, precioCentavos: 100_000 })
  await page.goto(`/#/productos/${id}`)
  const panel = page.getByTestId('ficha-panel')
  await expect(panel.getByRole('heading', { name: `Baja Conf ${S}`, level: 2 })).toBeVisible()
  await panel.getByLabel('Marca', { exact: true }).fill('Escrita sin guardar')
  await page.getByTestId('ficha-baja').click()
  const modal = page.getByTestId('modal-baja-producto')
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('baja-cancelar')).toBeFocused()
  await page.getByTestId('baja-cancelar').click()
  await expect(modal).toHaveCount(0)
  expect(((await (await page.request.get(`/api/productos/${id}`)).json()) as { activo: boolean }).activo).toBe(true)

  await page.getByTestId('ficha-baja').click()
  await page.getByTestId('baja-confirmar').click()
  await expect(modal).toHaveCount(0)
  await expect(panel.getByLabel('Marca', { exact: true })).toHaveValue('Escrita sin guardar')
  expect(((await (await page.request.get(`/api/productos/${id}`)).json()) as { activo: boolean }).activo).toBe(false)
})

// P-Producto-nuevo: la etiqueta viene marcada. P-Categorias: «Borrar» solo donde se puede (propuesta 0161).
test('alta con «Imprimir la etiqueta» marcada y sin «Borrar» en un rubro con productos', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/nuevo')
  await expect(page.getByTestId('imprimir-al-guardar')).toBeChecked()
  await asegurarProducto(page, { nombre: `${NOMBRE} rubro`, precioCentavos: 100_000 })
  await page.goto('/#/productos/categorias')
  const noBorrables = page.getByTestId('rubro-fila').filter({ hasNotText: 'Se puede borrar' })
  await expect(noBorrables.filter({ hasText: /categoría/ }).first()).toBeVisible()
  await expect(noBorrables.getByRole('button', { name: 'Borrar', exact: true })).toHaveCount(0)
})

// RF-40: con «Calculado: costo + margen» a la vista, el precio se tiene que leer entero.
test('el precio calculado desde el costo se ve entero en el recuadro amarillo', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 720 })
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: `Precio Entero ${S}`, precioCentavos: 100_000 })
  await page.goto(`/#/productos/${id}`)
  const panel = page.getByTestId('ficha-panel')
  await panel.getByLabel('Costo', { exact: true }).fill('950950')
  await panel.getByLabel('Margen', { exact: true }).fill('35')
  await expect(panel.getByText('Calculado: costo + margen')).toBeVisible()
  const precio = panel.getByLabel('Precio de venta', { exact: true })
  await expect(precio).toHaveValue('1.283.782,50')
  expect(await precio.evaluate((c) => c.scrollWidth - c.clientWidth)).toBeLessThanOrEqual(0)
  await panel.getByTestId('bloque-precio').screenshot({ path: test.info().outputPath('precio.png') })
})
