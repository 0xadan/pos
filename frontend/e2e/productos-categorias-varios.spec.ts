// RF-62, HU-05 (auditoría I43): pedir categorías a la IA fuera del importador, siguiendo desde donde quedó y con el PIN
// ahí mismo; y cambiar la categoría de varios productos marcados en la lista.
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada, PIN_E2E } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

/** La IA contesta 403 hasta que se entra con el PIN; después, un lote por pedido. Devuelve los `desde_id` pedidos. */
async function iaConPin(page: Page): Promise<number[]> {
  const pedidos: number[] = []
  let conPin = false
  page.on('response', (r) => {
    if (r.url().endsWith('/api/operador') && r.request().method() === 'POST' && r.ok()) conPin = true
  })
  await page.route('**/api/ia/categorizacion/sugerir', (r) => {
    if (!conPin) return r.fulfill({ status: 403, json: { error: { codigo: 'dueno_sin_verificar', mensaje: 'Entrá como Dueño con tu PIN para pedir sugerencias.' } } })
    const desde = (r.request().postDataJSON() as { desde_id: number }).desde_id
    pedidos.push(desde)
    return r.fulfill({ json: { sugerencias: [], sin_sugerencia: [{ producto_id: desde + 1, nombre: `PRODUCTO ${desde + 1}`, motivo: 'sin_respuesta' }], siguiente_desde_id: desde === 0 ? 50 : null } })
  })
  return pedidos
}

async function ponerPin(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Poner el PIN' }).click()
  await page.getByRole('dialog').locator('input').fill(PIN_E2E)
  await page.keyboard.press('Enter')
}

test('categorías: «Sugerir categorías» pide el PIN ahí mismo y sigue desde donde quedó', async ({ page }) => {
  await abrirEmparejada(page)
  const pedidos = await iaConPin(page)
  await page.goto('/#/productos/categorias')
  await page.getByRole('button', { name: 'Sugerir categorías' }).click()
  await ponerPin(page)
  await expect(page.getByTestId('importar-sin-sugerencia')).toContainText('PRODUCTO 1')
  await page.screenshot({ path: 'test-results/sugerir-categorias.png' })
  await page.getByRole('button', { name: 'Pedir las siguientes' }).click()
  await expect(page.getByTestId('importar-sin-sugerencia')).toContainText('PRODUCTO 51')
  await page.getByRole('button', { name: 'Volver a las categorías' }).click()
  await expect(page.getByTestId('tabla-categorias')).toBeVisible()
  await page.getByRole('button', { name: 'Sugerir categorías' }).click()
  await expect(page.getByTestId('importar-sin-sugerencia')).toContainText('PRODUCTO 51')
  expect(pedidos).toEqual([0, 50, 50])
})

test('importar: el paso 4 pide el PIN ahí mismo', async ({ page }) => {
  const resumen = { formato: {}, totales: { leidos: 1, nuevos: 1, existentes: 0, descartados: 0, con_error: 0 }, detalle: [] }
  await page.route('**/api/catalogo/importar/starpos/previsualizar', (r) => r.fulfill({ json: resumen }))
  await page.route('**/api/catalogo/importar/starpos', (r) => r.fulfill({ json: resumen }))
  await abrirEmparejada(page)
  await iaConPin(page)
  await page.goto('/#/productos/balanza')
  await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from('nombre;precio\nBolsa de hielo;1500', 'utf-8') })
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByTestId('importar-confirmar').click()
  await ponerPin(page)
  await expect(page.getByTestId('importar-sin-sugerencia')).toContainText('PRODUCTO 1')
})

test('lista: marcar varios y pasarlos juntos a otra categoría', async ({ page }) => {
  await abrirEmparejada(page)
  // Otras specs comparten el backend: nombres propios.
  const sufijo = String(Date.now()).slice(-9)
  const destino = await page.evaluate(async (s) => {
    const pedir = async (metodo: string, ruta: string, cuerpo?: unknown) => {
      const r = await fetch(ruta, { method: metodo, headers: { 'Content-Type': 'application/json' }, body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo) })
      if (!r.ok) throw new Error(`${ruta} ${r.status} ${await r.text()}`)
      return r.json()
    }
    const cats = (await pedir('GET', '/api/categorias')) as { id: number; rubro_id: number; nombre: string }[]
    const general = cats.find((c) => c.nombre === 'General') ?? cats[0]
    for (const n of ['Uno', 'Dos', 'Tres']) {
      await pedir('POST', '/api/productos', { referencia: null, nombre: `Marcable${s} ${n}`, marca: null, categoria_id: general.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: 0, precio_venta_centavos: 100000, precio_kg_centavos: null, margen_estimado_pb: null })
    }
    const nueva = (await pedir('POST', '/api/categorias', { rubro_id: general.rubro_id, nombre: `Destino ${s}`, margen_objetivo_pb: 3000 })) as { id: number }
    return nueva.id
  }, sufijo)
  await page.goto('/#/productos')
  await page.getByTestId('buscar-productos').fill(`Marcable${sufijo}`)
  await expect(page.getByTestId('producto-fila')).toHaveCount(3)
  await page.getByRole('button', { name: 'Marcar varios' }).click()
  await page.getByRole('button', { name: 'Marcar los de la lista' }).click()
  await page.getByRole('checkbox', { name: `Marcar Marcable${sufijo} Tres` }).uncheck()
  await expect(page.getByTestId('marcados')).toHaveText('2 marcados')
  await page.screenshot({ path: 'test-results/marcar-varios.png' })
  await page.getByRole('button', { name: 'Cambiar categoría' }).click()
  await page.getByRole('dialog').getByLabel('Categoría').selectOption(String(destino))
  await page.getByRole('dialog').getByRole('button', { name: 'Cambiar 2 productos' }).click()
  await expect(page.getByTestId('lista-aviso')).toContainText(`2 productos pasaron a «Destino ${sufijo}».`)
  await page.getByTestId('filtro-rubro').selectOption(`c${destino}`)
  await expect(page.getByTestId('producto-fila')).toHaveCount(2)
})
