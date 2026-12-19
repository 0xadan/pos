// T-DIS-06, carril A: Productos como el lienzo (Productos, ProductoFicha, Etiquetas) y los bocetos aprobados
// (ProductoAlta, ProductoFichaPesable, ProductosAumento(Confirmar), ProductosCategorias, ProductosExportarPLU).
// La tanda 0 dejó el marco de gestión, la navegación y las ayudas compartidas en e2e/ayudas.ts (sección
// «T-DIS-06»): este carril solo las lee.
//
// Contrato de pantalla:
//   - Lista (#/productos): h1 «Productos» y «N productos» (GET /api/productos/total); cabecera con «Más»
//     (Categorías y rubros, Exportar a la balanza), «Aumento masivo», «Etiquetas · N» y «+ Nuevo producto».
//     Buscador «Buscar productos», chips Todos / Pesables / Dados de baja (no hay «Sin rubro»), botón «Filtros».
//     Tabla «Productos» (role=table) con Código / Producto / Rubro / Precio / Precio cambiado; la fila entera
//     (data-testid=producto-fila) abre la ficha #/productos/<id>.
//   - Ficha: h1 con el nombre, miga «Productos › Ficha», «Volver a la lista», «Imprimir etiqueta», «Guardar»;
//     rubro fijo de la categoría (chip de solo lectura «Rubro X», testid rubro-producto), tipo en un segmentado de tres, códigos como
//     chips con ✕ y «+ Agregar código»; historial a la derecha. «Dar de baja» al pie.
//   - Aumento masivo: «Aplicar aumento» en la cabecera pide confirmar en un modal (no confirm()).
//   - «Etiquetas · N» lleva a la pantalla «Etiquetas y carteles» (T-DIS-18).
// RF-12, RF-13, RF-15, RF-40, RN-15, ADR 0028.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto, type ProductoE2E } from './ayudas'

const YERBA: ProductoE2E = {
  nombre: 'Yerba DisA 1 kg',
  marca: 'Playadito',
  precioCentavos: 450_000,
  codigos: [{ codigo: '7798006100017' }],
}
const QUESO: ProductoE2E = { nombre: 'Queso DisA', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 379, precioKgCentavos: 1_200_000 } // PLU propio: modales-diseno-a usa el 377 y asegurarProducto busca pesables por PLU

async function irAProductos(page: Page): Promise<void> {
  await page.goto('/#/productos')
  await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
}

async function total(page: Page, qs = ''): Promise<number> {
  const r = await page.request.get(`/api/productos/total${qs}`)
  expect(r.status()).toBe(200)
  return ((await r.json()) as { total: number }).total
}

function miles(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

async function alto(page: Page, sel: ReturnType<Page['locator']>): Promise<number> {
  const b = await sel.boundingBox()
  expect(b).not.toBeNull()
  return Math.round(b!.height)
}

test.describe('gestión, carril A: Productos', () => {
  // RF-12 RF-13 (1.1, 1.3, 1.5–1.7, 1.10)
  test('lista: contador, cabecera, chips Pesables y Dados de baja, código y precio por kilo; la fila abre la ficha', async ({ page }) => {
    await abrirEmparejada(page)
    const idYerba = await asegurarProducto(page, YERBA)
    await asegurarProducto(page, QUESO)
    await irAProductos(page)

    await expect(page.getByTestId('subtitulo-gestion')).toHaveText(new RegExp(`^${miles(await total(page))} productos( · \\d+ grupos? de precio)?$`)) // T-DIS-23: con grupos el subtítulo los suma
    const cabecera = page.getByTestId('cabecera-gestion')
    await expect(cabecera.getByRole('button', { name: 'Más' })).toBeVisible()
    await expect(cabecera.getByRole('link', { name: 'Aumento masivo' })).toBeVisible()
    await expect(cabecera.getByRole('link', { name: /^Etiquetas/ })).toBeVisible()
    await expect(cabecera.getByRole('link', { name: '+ Nuevo producto' })).toBeVisible()
    for (const b of await cabecera.locator('a, button').all()) expect(await alto(page, b)).toBeGreaterThanOrEqual(44)

    const chips = page.getByRole('radiogroup', { name: 'Mostrar' })
    await expect(chips.getByRole('radio')).toHaveText(['Todos', 'Pesables', 'Dados de baja'])
    await expect(page.getByRole('table', { name: 'Productos' }).getByRole('columnheader')).toHaveText([
      'Código',
      'Producto',
      'Rubro',
      'Precio',
      'Precio cambiado',
    ])

    await page.getByLabel('Buscar productos').fill('DisA')
    const filaYerba = page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })
    await expect(filaYerba).toContainText('7798006100017')
    await expect(filaYerba).toContainText('Playadito')
    await expect(filaYerba).toContainText('Almacén')
    await expect(filaYerba).toContainText('$4.500')
    await expect(filaYerba).toContainText('hoy')
    expect(await alto(page, filaYerba)).toBeGreaterThanOrEqual(56)
    const filaQueso = page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })
    await expect(filaQueso).toContainText(String(QUESO.plu))
    await expect(filaQueso).toContainText('$12.000 / kg')

    await chips.getByRole('radio', { name: 'Pesables' }).click()
    await expect(page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })).toBeVisible()
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)
    await expect(page.getByTestId('subtitulo-gestion')).toHaveText(new RegExp(`^${miles(await total(page, '?tipo=PESABLE&buscar=DisA'))} productos?( · \\d+ grupos? de precio)?$`)) // T-DIS-20: el buscador manda `buscar`

    await chips.getByRole('radio', { name: 'Todos' }).click()
    await filaYerba.click()
    await expect(page).toHaveURL(new RegExp(`#/productos/${idYerba}$`))
    await expect(page.getByRole('heading', { name: YERBA.nombre, level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toHaveText(/Productos\s*›\s*Ficha/)
  })

  // RF-12 (1.6): «Dados de baja» reemplaza la casilla y a «Sin rubro».
  test('lista: «Dados de baja» muestra solo los dados de baja, con insignia', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, { nombre: 'Baja DisA', precioCentavos: 10_000 })
    expect((await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
    await irAProductos(page)
    await page.getByLabel('Buscar productos').fill('DisA')
    await expect(page.getByTestId('producto-fila').filter({ hasText: 'Baja DisA' })).toHaveCount(0)
    await page.getByRole('radio', { name: 'Dados de baja' }).click()
    const fila = page.getByTestId('producto-fila').filter({ hasText: 'Baja DisA' }).first()
    await expect(fila).toContainText('De baja')
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)
  })

  // RF-12 (1.4): categoría, rubro, marca y proveedor siguen, en «Filtros».
  test('lista: «Filtros» despliega categoría, rubro, marca y proveedor', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarProducto(page, YERBA)
    await asegurarProducto(page, QUESO)
    await irAProductos(page)
    await page.getByLabel('Buscar productos').fill('DisA')
    await page.getByRole('button', { name: 'Filtros' }).click()
    const filtros = page.getByTestId('filtros-productos')
    await expect(filtros.getByLabel('Categoría')).toBeVisible()
    await expect(filtros.getByLabel('Marca')).toBeVisible()
    await expect(filtros.getByLabel('Proveedor')).toBeVisible()
    await filtros.getByLabel('Rubro').selectOption({ label: 'Fiambrería' })
    await expect(page.getByRole('button', { name: 'Filtros · 1' })).toBeVisible()
    await expect(page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })).toBeVisible()
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)
  })

  // RF-12 RF-15 (2.2, 2.3, 2.6, 2.7, 2.10)
  test('ficha: rubro fijo de la categoría, tipo en segmentado, chips de códigos e «Imprimir etiqueta»', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, YERBA)
    await page.goto(`/#/productos/${id}`)
    await expect(page.getByRole('heading', { name: YERBA.nombre, level: 1 })).toBeVisible()

    // T-DIS-23: el rubro de la categoría es un chip de solo lectura («Rubro Almacén»), no un campo.
    const rubro = page.getByTestId('rubro-producto')
    await expect(rubro).toContainText('Rubro Almacén')
    await expect(page.getByLabel('Rubro', { exact: true })).toHaveCount(0)
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'Fiambrería' })
    await expect(rubro).toContainText('Rubro Fiambrería')
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })

    const tipo = page.getByRole('tablist', { name: 'Tipo de producto' })
    await expect(tipo.getByRole('tab')).toHaveText(['Por unidad', 'Pesable (por kg)', 'Precio libre'])
    await expect(tipo.getByRole('tab', { name: 'Por unidad' })).toHaveAttribute('aria-selected', 'true')
    await expect(page.getByLabel('Precio de venta')).toHaveValue('4.500') // relevamiento completo 76: con miles
    // Relevamiento completo 76 (regla de Fable): «12.50» sigue siendo $12,50; lo ambiguo se marca, no se corrige solo.
    const precio = page.getByLabel('Precio de venta')
    await precio.fill('12.50')
    await precio.blur()
    await expect(precio).toHaveValue('12,50')
    await precio.fill('3,300')
    await precio.blur()
    await expect(precio).toHaveAttribute('aria-invalid', 'true')
    await expect(page.getByText('No se entiende el importe.')).toBeVisible()
    await precio.fill('1.234.567')
    await precio.blur()
    await expect(precio).toHaveValue('1.234.567')
    await precio.focus()
    await expect(precio).toHaveValue('1234567')
    await precio.fill('4500')
    await precio.blur()
    await expect(precio).toHaveValue('4.500')
    await tipo.getByRole('tab', { name: 'Pesable (por kg)' }).click()
    await expect(page.getByLabel('PLU (100 a 399)')).toBeVisible()
    await expect(page.getByLabel('Costo por kg')).toBeVisible()
    await tipo.getByRole('tab', { name: 'Por unidad' }).click()

    // Códigos: chip con ✕ y «+ Agregar código» que despliega los tres campos.
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100017' })).toBeVisible()
    await page.getByRole('button', { name: '+ Agregar código' }).click()
    await page.getByLabel('Agregar código').fill('7798006100024')
    await page.getByLabel('Unidades').fill('6')
    await page.getByLabel('Precio pack ($, opcional)').fill('25000')
    await page.getByRole('button', { name: 'Agregar', exact: true }).click()
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100024 · pack ×6 · $25.000' })).toBeVisible()
    // T-DIS-13 (RF-12): «Cambiar» abre los mismos campos con los valores del código; guarda el nuevo y quita el viejo.
    await page.getByRole('button', { name: 'Cambiar código 7798006100024' }).click()
    const campoCambio = page.getByLabel('Cambiar 7798006100024 por')
    await expect(campoCambio).toHaveValue('7798006100024')
    await expect(page.getByLabel('Unidades')).toHaveValue('6')
    await expect(page.getByLabel('Precio pack ($, opcional)')).toHaveValue('25000')
    await campoCambio.fill('7798006100031')
    await page.getByTestId('codigo-guardar').click()
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100031 · pack ×6 · $25.000' })).toBeVisible()
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100024' })).toHaveCount(0)
    // El código de otro producto: el error de hoy y el código queda como estaba.
    await page.getByRole('button', { name: 'Cambiar código 7798006100031' }).click()
    await page.getByLabel('Cambiar 7798006100031 por').fill('7798006100017')
    await page.getByTestId('codigo-guardar').click()
    await expect(page.getByTestId('codigos-producto').getByRole('alert')).toBeVisible()
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100031' })).toBeVisible()
    await page.getByRole('button', { name: 'Cancelar' }).click()
    await page.getByRole('button', { name: 'Quitar código 7798006100031' }).click()
    const modal = page.getByRole('dialog', { name: 'Quitar código' })
    await modal.getByRole('button', { name: 'Quitar código' }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100031' })).toHaveCount(0)

    // T-DIS-13 (mejora 3): «Guardar» queda a la vista aunque el contenido se desplace hasta el final (1366×768).
    await page.getByTestId('contenido-gestion').evaluate((m) => m.scrollTo(0, m.scrollHeight))
    await page.locator('#form-producto').evaluate((f) => f.scrollTo(0, f.scrollHeight))
    await expect(page.getByRole('button', { name: 'Guardar', exact: true })).toBeInViewport()

    // T-DIS-21: «Imprimir etiqueta» abre «Etiquetas y carteles» con el producto tildado; después se vuelve a la ficha.
    await page.getByRole('button', { name: 'Imprimir etiqueta' }).click()
    await expect(page).toHaveURL(/#\/etiquetas/)
    await page.goBack()
    await expect(page).toHaveURL(new RegExp(`#/productos/${id}$`))

    await expect(page.getByRole('button', { name: 'Dar de baja' })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Historial de precios' })).toBeVisible()
    await page.getByRole('button', { name: 'Volver a la lista' }).click()
    await expect(page).toHaveURL(/#\/productos$/)
  })

  // RF-12 CP-13 (2.1): alta como página, foco en el código.
  test('alta: página «Nuevo producto» con miga y foco en el código', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByRole('link', { name: '+ Nuevo producto' }).click()
    await expect(page).toHaveURL(/#\/productos\/nuevo$/)
    await expect(page.getByRole('heading', { name: 'Nuevo producto', level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toHaveText(/Productos\s*›\s*Nuevo/)
    await expect(page.getByLabel('Código de barras')).toBeFocused()
    await expect(page.getByRole('button', { name: 'Imprimir etiqueta' })).toHaveCount(0)
    await page.keyboard.press('Tab')
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/productos$/)
  })

  // RF-13 RF-40 (LEEME-1 §8): la confirmación es un modal, no confirm().
  test('aumento masivo: «Aplicar aumento» pide confirmar en un modal; Esc no aplica', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, { nombre: 'Aumento DisA', marca: 'MarcaDisA', precioCentavos: 100_000 })
    await irAProductos(page)
    await page.getByRole('link', { name: 'Aumento masivo' }).click()
    await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toHaveText(/Productos\s*›\s*Aumento masivo/)
    const aplicar = page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Aplicar aumento' })
    await expect(aplicar).toBeDisabled()
    await page.getByLabel('Marca').fill('MarcaDisA')
    await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Importe fijo ($)' }).click()
    await page.getByLabel('Aumento ($)').fill('50')
    await page.getByRole('button', { name: 'Ver vista previa' }).click()
    await expect(page.getByRole('heading', { name: /^Vista previa: \d+ productos$/ })).toBeVisible()
    await expect(page.getByRole('row').filter({ hasText: 'Aumento DisA' })).toContainText('$1.050')

    let dialogos = 0
    page.on('dialog', (d) => {
      dialogos++
      void d.dismiss()
    })
    await aplicar.click()
    const modal = page.getByRole('dialog', { name: 'Aplicar aumento' })
    await expect(modal).toContainText(/¿Aplicar el aumento a \d+ productos?\?/)
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    expect(dialogos).toBe(0)
    const r = await page.request.get(`/api/productos/${id}`)
    expect(((await r.json()) as { precio_venta_centavos: number }).precio_venta_centavos).toBe(100_000)
  })

  // RF-13 RF-15 (1.3, 10.1, 10.4)
  test('«Etiquetas · N» lleva a «Etiquetas y carteles» con la cola y el contador', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, YERBA)
    // La cola guarda una sola etiqueta pendiente por producto y no le cambia el motivo: se descarta la que dejó el
    // alta («Producto nuevo») para que la agregada a mano sea la del caso. Antes la sacaba «Imprimir etiqueta» de la
    // ficha, que desde T-DIS-21 ya no imprime sola.
    const previas = (await (await page.request.get('/api/etiquetas?estado=PENDIENTE')).json()) as Array<{ id: number; producto_id: number }>
    for (const e of previas.filter((x) => x.producto_id === id)) {
      expect((await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })).status()).toBeLessThan(300)
    }
    expect((await page.request.post('/api/etiquetas', { headers: { Origin: ORIGEN }, data: { producto_id: id } })).status()).toBeLessThan(300)
    const pendientes = ((await (await page.request.get('/api/etiquetas?estado=PENDIENTE')).json()) as unknown[]).length
    await irAProductos(page)
    const boton = page.getByTestId('boton-etiquetas')
    await expect(boton).toHaveText(`Etiquetas · ${pendientes}`)
    await boton.click()
    await expect(page).toHaveURL(/#\/etiquetas$/)
    const pantalla = page.getByTestId('contenido-gestion')
    // T-DIS-18 (propuesta 0061): una pantalla con tres pestañas; el Dueño las ve todas.
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: /^Carteles de oferta/ })).toBeVisible()
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: 'Mis modelos' })).toBeVisible()
    await expect(pantalla.getByTestId('etiqueta-pendiente').filter({ hasText: YERBA.nombre }).first()).toContainText('Agregada a mano')
    await expect(pantalla.getByRole('button', { name: /^Imprimir \d+ etiquetas?$/ })).toBeVisible()
  })

  // RF-40 (relevamiento c.3; boceto ProductosCategorias)
  test('«Más» → Categorías y rubros: subpantalla con miga, «Guardar rubro» y «Guardar categoría»', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByRole('button', { name: 'Más' }).click()
    const menu = page.getByRole('menu', { name: 'Más' })
    await expect(menu.getByRole('menuitem')).toHaveText(['Categorías y rubros', 'Sinónimos de búsqueda', 'Exportar a la balanza'])
    await menu.getByRole('menuitem', { name: 'Categorías y rubros' }).click()
    await expect(page).toHaveURL(/#\/productos\/categorias$/)
    await expect(page.getByRole('heading', { name: 'Categorías y rubros', level: 1 })).toBeVisible()
    await expect(page.getByRole('table', { name: 'Rubros' }).getByRole('row').filter({ hasText: 'Fiambrería' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Guardar rubro' })).toBeVisible()
    await page.getByRole('button', { name: 'Editar General' }).click()
    await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue('General')
    await expect(page.getByLabel('Margen (%)')).toHaveValue('30')
    await page.getByRole('button', { name: 'Cancelar' }).click()
    await expect(page.getByLabel('Nueva categoría')).toHaveValue('')
    await page.getByRole('button', { name: 'Volver a la lista' }).click()
    await expect(page).toHaveURL(/#\/productos$/)
  })
})
