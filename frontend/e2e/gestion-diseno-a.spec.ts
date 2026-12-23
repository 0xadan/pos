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
//   - «Etiquetas · N» lleva a la pantalla «Etiquetas» (T-DIS-18).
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

    // Lienzo 00f4: la cabecera lleva las pestañas, «Más» y «+ Nuevo producto»; aumento y etiquetas viven dentro de «Más».
    const cabecera = page.getByTestId('cabecera-gestion')
    await expect(cabecera.getByRole('tab', { name: /^Productos/ })).toBeVisible()
    await expect(cabecera.getByRole('button', { name: 'Más', exact: true })).toBeVisible()
    await expect(cabecera.getByRole('link', { name: '+ Nuevo producto' })).toBeVisible()
    for (const b of await cabecera.locator('a, button').all()) expect(await alto(page, b)).toBeGreaterThanOrEqual(44)

    const chips = page.getByRole('radiogroup', { name: 'Mostrar' })
    await expect(chips.getByRole('radio')).toHaveText(['Todos', 'Pesables', 'Dados de baja'])
    await page.getByLabel('Buscar productos').fill('DisA')
    const filaYerba = page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })
    await expect(filaYerba).toContainText('Playadito')
    await expect(filaYerba).toContainText('Almacén')
    await expect(filaYerba).toContainText('$4.500')
    await expect(filaYerba).toContainText('hoy')
    expect(await alto(page, filaYerba)).toBeGreaterThanOrEqual(56)
    const filaQueso = page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })
    await expect(filaQueso).toContainText('$12.000')

    await chips.getByRole('radio', { name: 'Pesables' }).click()
    await expect(page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })).toBeVisible()
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)

    await chips.getByRole('radio', { name: 'Todos' }).click()
    await filaYerba.click()
    await expect(page).toHaveURL(new RegExp(`#/productos/${idYerba}$`))
    await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: YERBA.nombre, level: 2 })).toBeVisible()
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
    await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: YERBA.nombre, level: 2 })).toBeVisible()

    // T-DIS-23: el rubro de la categoría es un chip de solo lectura («Rubro Almacén»), no un campo.
    const rubro = page.getByTestId('rubro-producto')
    await expect(rubro).toContainText('Almacén')
    await expect(page.getByLabel('Rubro', { exact: true })).toHaveCount(0)
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'Fiambrería' })
    await expect(rubro).toContainText('Fiambrería')
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })

    const tipo = page.getByRole('tablist', { name: 'Tipo de producto' })
    await expect(tipo.getByRole('tab')).toHaveText(['Por unidad', 'Pesable (kg)', 'Precio libre'])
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
    await tipo.getByRole('tab', { name: 'Pesable (kg)' }).click()
    await expect(page.getByLabel('PLU (100 a 399)')).toBeVisible()
    await expect(page.getByLabel('Costo por kg')).toBeVisible()
    await tipo.getByRole('tab', { name: 'Por unidad' }).click()

    // Códigos: chip con ✕ y «+ Agregar código» que despliega los tres campos.
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100017' })).toBeVisible()
    await page.getByRole('button', { name: 'Agregar otro código' }).click()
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
    // Lienzo 00f4: «Quitar» está dentro del formulario de «Cambiar» del código.
    await page.getByRole('button', { name: 'Cambiar código 7798006100031' }).click()
    await page.getByRole('button', { name: 'Quitar código 7798006100031' }).click()
    const modal = page.getByRole('dialog', { name: 'Quitar código' })
    await modal.getByRole('button', { name: 'Quitar código' }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('codigo-chip').filter({ hasText: '7798006100031' })).toHaveCount(0)

    // Lienzo 00f4: «Guardar» vive en la cabecera fija del panel, siempre a la vista (1366×768).
    await expect(page.getByRole('button', { name: 'Guardar', exact: true })).toBeInViewport()

    // «Imprimir etiqueta» está en el menú «⋯» del panel y abre «Etiquetas» con el producto tildado.
    await page.getByTestId('ficha-mas').click()
    await expect(page.getByRole('menuitem', { name: /Dar de baja/ })).toBeVisible()
    await page.getByRole('menuitem', { name: /Imprimir etiqueta/ }).click()
    // La ficha quedó con cambios sin guardar (categoría y precio tocados arriba): salir pregunta, con «Seguir editando» elegido.
    await expect(page.getByTestId('sin-guardar-quedarse')).toBeFocused()
    await page.getByTestId('sin-guardar-salir').click()
    await expect(page).toHaveURL(/#\/etiquetas/)
    await page.goBack()
    await expect(page).toHaveURL(new RegExp(`#/productos/${id}$`))
    // El historial de precios abre en una ventana desde «Historial».
    await page.getByTestId('abrir-historial').click()
    await expect(page.getByTestId('modal-historial-precio').getByRole('heading', { name: 'Historial de precios' }).first()).toBeVisible()
  })

  // RF-12 CP-13 (2.1): alta como página, foco en el código.
  test('alta: página «Nuevo producto» con miga y foco en el código', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByRole('link', { name: '+ Nuevo producto' }).click()
    await expect(page).toHaveURL(/#\/productos\/nuevo$/)
    await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: 'Nuevo producto', level: 2 })).toBeVisible()
    await expect(page.getByLabel('Código de barras')).toBeFocused()
    await expect(page.getByRole('button', { name: 'Imprimir etiqueta' })).toHaveCount(0)
  })

  // RF-13 RF-40 (LEEME-1 §8): la confirmación es un modal, no confirm().
  test('aumento masivo: «Aplicar aumento» pide confirmar en un modal; Esc no aplica', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, { nombre: 'Aumento DisA', marca: 'MarcaDisA', precioCentavos: 100_000 })
    await irAProductos(page)
    await page.getByTestId('productos-mas').click()
    await page.getByRole('menuitem', { name: /Aumento masivo/ }).click()
    await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toHaveText(/Productos\s*›\s*Aumento masivo/)
    const aplicar = page.getByTestId('aumento-aplicar')
    await expect(aplicar).toHaveCount(0) // la barra de abajo aparece con la vista previa
    await page.getByLabel('Marca').fill('MarcaDisA')
    await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Importe fijo ($)' }).click()
    await page.getByLabel('Aumento ($)').fill('50')
    await page.getByRole('button', { name: 'Ver vista previa' }).click()
    await expect(page.getByRole('heading', { name: 'Así quedan' })).toBeVisible()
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
  test('«Etiquetas · N» lleva a «Etiquetas» con la cola y el contador', async ({ page }) => {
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
    await page.getByTestId('productos-mas').click()
    const boton = page.getByTestId('boton-etiquetas')
    await expect(boton).toContainText(String(pendientes))
    await boton.click()
    await expect(page).toHaveURL(/#\/etiquetas$/)
    const pantalla = page.getByTestId('contenido-gestion')
    // T-DIS-18 (propuesta 0061): una pantalla con tres pestañas; el Dueño las ve todas.
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: /^Etiquetas/ })).toBeVisible()
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: 'Modelos' })).toBeVisible()
    await expect(pantalla.getByTestId('etiqueta-pendiente').filter({ hasText: YERBA.nombre }).first()).toContainText('Agregada a mano')
    await expect(pantalla.getByRole('button', { name: /^Imprimir \d+ etiquetas?$/ })).toBeVisible()
  })

  // RF-40 (lienzo 00f4 ProdCategorias): «Categorías y rubros» es una pestaña con lista de rubros y el panel del rubro.
  test('pestaña «Categorías y rubros»: rubros a la izquierda, el rubro elegido a la derecha', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByRole('tab', { name: 'Categorías y rubros' }).click()
    await expect(page).toHaveURL(/#\/productos\/categorias$/)
    await expect(page.getByTestId('tabla-rubros').getByTestId('rubro-fila').filter({ hasText: 'Fiambrería' })).toBeVisible()
    await page.getByTestId('rubro-fila').filter({ hasText: 'Almacén' }).click()
    const panel = page.getByTestId('rubro-panel')
    await expect(panel.getByRole('heading', { name: 'Almacén', level: 2 })).toBeVisible()
    await expect(panel.getByLabel('Nombre del rubro')).toHaveValue('Almacén')
    await expect(panel.getByTestId('tabla-categorias')).toBeVisible()
    await expect(panel.getByRole('button', { name: 'Guardar', exact: true })).toBeVisible()
  })
})
