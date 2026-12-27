// Auditoría de uso, zona Mercadería: lo que solo se ve con el navegador (teclas y foco). U-066 (lista de productos),
// U-094 (el error bajo el campo), U-070 (Enter en «Anotar un pago» y en «Impuestos del costo»), U-056 (imprimir las
// etiquetas después de aumentar) y U-129 (el pie de la lista en un renglón).
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function crear(page: Page, nombre: string, marca: string | null = null): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const r = await page.request.post(
    '/api/productos',
    con({ referencia: null, nombre, marca, categoria_id: cats.find((c) => c.nombre === 'General')!.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: 50_000, precio_venta_centavos: 100_000, precio_kg_centavos: null, margen_estimado_pb: null }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

test('U-066: en la lista de productos, ↓ pasa a la lista y Enter abre el primero', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await crear(page, `Flecha Lista ${SUF}`)
  await page.goto('/#/productos')
  const buscar = page.getByTestId('buscar-productos')
  await buscar.fill(`Flecha Lista ${SUF}`)
  await buscar.press('Enter')
  await expect(page).toHaveURL(new RegExp(`#/productos/${id}$`))
  await page.goto('/#/productos')
  await buscar.fill(`Flecha Lista ${SUF}`)
  await buscar.press('ArrowDown')
  await expect(page.getByTestId('producto-fila').first()).toBeFocused()
})

test('U-094: sin categoría, el error va debajo del campo y el foco queda ahí', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/nuevo')
  await page.locator('#prod-nombre').fill(`Sin categoria ${SUF}`)
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(page.locator('#prod-categoria-error')).toHaveText('Falta la categoría.')
  await expect(page.locator('#prod-categoria')).toBeFocused()
})

test('U-070: Enter confirma en «Impuestos del costo»', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/nuevo')
  await page.getByTestId('impuestos-abrir').click()
  await page.getByTestId('impuestos-costo').fill('1200')
  await page.getByTestId('impuestos-costo').press('Enter')
  await expect(page.getByTestId('modal-impuestos')).toHaveCount(0)
})

test('U-070: Enter confirma en «Anotar un pago»', async ({ page }) => {
  await abrirEmparejada(page)
  const r = await page.request.post('/api/proveedores', con({ nombre: `Proveedor Enter ${SUF}`, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  await page.goto('/#/compras/reposicion/agenda')
  await page.getByTestId('agenda-anotar').click()
  const m = page.getByTestId('modal-pago-nuevo')
  await m.getByTestId('pago-proveedor').selectOption(String(id))
  await m.getByTestId('pago-concepto').fill(`Enter ${SUF}`)
  // Dentro de la ventana que acepta el backend: a 5 días de hoy.
  await m.getByTestId('pago-vence').fill(new Date(Date.now() + 5 * 86_400_000).toISOString().slice(0, 10))
  await m.getByLabel('Importe').fill('1500')
  await m.getByLabel('Importe').press('Enter')
  await expect(m).toHaveCount(0)
})

test('U-056: después de aumentar, «Imprimir las etiquetas» lleva a Etiquetas', async ({ page }) => {
  await abrirEmparejada(page)
  const marca = `MarcaEtiq${SUF}`
  await crear(page, `Aumento Etiqueta ${SUF}`, marca)
  await page.goto('/#/productos/aumento')
  await page.locator('#aum-marca').selectOption(marca)
  await page.locator('#aum-valor').fill('10')
  await page.getByRole('button', { name: 'Ver cómo quedan' }).click()
  await page.getByTestId('aumento-aplicar').click()
  await page.getByTestId('aumento-confirmar').click()
  await page.getByTestId('aumento-imprimir').click()
  await expect(page).toHaveURL(/#\/etiquetas$/)
})

test('U-129: el pie de la lista de productos va en un renglón', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: 'Pie Lista E2E', precioCentavos: 100_000 })
  expect(id).toBeGreaterThan(0)
  await page.goto('/#/productos')
  // El contador y «Marcar varios» comparten renglón (antes el pie tenía dos). «Ver más» sale solo con más de una página
  // de productos y va en el mismo renglón; acá no se simula.
  const pie = page.getByTestId('pie-productos')
  const marcar = pie.getByRole('button', { name: 'Marcar varios' })
  await expect(marcar).toBeVisible()
  const [b, c] = await Promise.all([marcar.boundingBox(), page.getByTestId('contador-productos').boundingBox()])
  expect(c!.y).toBeLessThan(b!.y + b!.height)
  expect(c!.y + c!.height).toBeGreaterThan(b!.y)
})
