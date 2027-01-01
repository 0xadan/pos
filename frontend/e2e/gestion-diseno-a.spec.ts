// T-DIS-06, carril A: Productos como el lienzo (Productos, ProductoFicha, Etiquetas) y los bocetos aprobados
// (ProductoAlta, ProductoFichaPesable, ProductosAumento(Confirmar), ProductosCategorias, ProductosExportarPLU).
// La tanda 0 dejó el marco de gestión, la navegación y las ayudas compartidas en e2e/ayudas.ts (sección
// «T-DIS-06»): este carril solo las lee.
//
// Contrato de pantalla:
//   - Lista (#/productos): encabezado con las pestañas (enlaces) y «Producto nuevo». Buscador «Buscar productos», chips
//     Todos / Pesables / Genéricos / De baja y los filtros Rubro, Marca y Proveedor a la vista. Cada fila
//     (data-testid=producto-fila) abre la ficha #/productos/<id>.
//   - Ficha: h1 con el nombre, miga «Productos › Ficha», «Volver a la lista», «Imprimir etiqueta», «Guardar»;
//     rubro de la categoría en el subtítulo, «Se vende» en una lista de tres, códigos en campos con «Agregar código o pack»
//     (se guardan con «Guardar»); historial a la derecha. «Dar de baja» al pie.
//   - Aumentar precios: «Aplicar el aumento» pide confirmar en un modal (no confirm()).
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

test.describe('gestión, carril A: Productos', () => {
  // RF-12 RF-13 (1.1, 1.3, 1.5–1.7, 1.10)
  test('lista: contador, cabecera, chips Pesables y De baja, precio por kilo; la fila abre la ficha', async ({ page }) => {
    await abrirEmparejada(page)
    const idYerba = await asegurarProducto(page, YERBA)
    await asegurarProducto(page, QUESO)
    await irAProductos(page)

    // La cabecera lleva las pestañas y «Producto nuevo».
    const cabecera = page.getByTestId('cabecera-gestion')
    await expect(cabecera.getByRole('link', { name: /^Lista/ })).toBeVisible()
    await expect(cabecera.getByRole('link', { name: 'Producto nuevo' })).toBeVisible()

    const chips = page.getByRole('radiogroup', { name: 'Mostrar' })
    await expect(chips.getByRole('radio')).toHaveText(['Todos', 'Pesables', 'Genéricos', 'De baja'])
    await page.getByLabel('Buscar productos').fill('DisA')
    const filaYerba = page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })
    await expect(filaYerba).toContainText('Playadito')
    await expect(filaYerba.getByRole('img', { name: 'Almacén' })).toBeVisible()
    await expect(filaYerba).toContainText('$4.500')
    await expect(filaYerba).not.toContainText('Cambió') // recién creada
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

  // RF-12 (1.6): «De baja» reemplaza la casilla y a «Sin rubro».
  test('lista: «De baja» muestra solo los dados de baja, con insignia', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, { nombre: 'Baja DisA', precioCentavos: 10_000 })
    expect((await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
    await irAProductos(page)
    await page.getByLabel('Buscar productos').fill('DisA')
    await expect(page.getByTestId('producto-fila').filter({ hasText: 'Baja DisA' })).toHaveCount(0)
    await page.getByRole('radio', { name: 'De baja' }).click()
    const fila = page.getByTestId('producto-fila').filter({ hasText: 'Baja DisA' }).first()
    await expect(fila).toContainText('De baja')
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)
  })

  // RF-12 (1.4): rubro (con sus categorías), marca y proveedor, a la vista.
  test('lista: los filtros de rubro, marca y proveedor están a la vista', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarProducto(page, YERBA)
    await asegurarProducto(page, QUESO)
    await irAProductos(page)
    await page.getByLabel('Buscar productos').fill('DisA')
    const filtros = page.getByTestId('filtros-productos')
    await expect(filtros.getByLabel('Marca')).toBeVisible()
    await expect(filtros.getByLabel('Proveedor')).toBeVisible()
    await filtros.getByLabel('Rubro').selectOption({ label: 'Fiambrería' })
    await expect(page.getByTestId('producto-fila').filter({ hasText: QUESO.nombre })).toBeVisible()
    await expect(page.getByTestId('producto-fila').filter({ hasText: YERBA.nombre })).toHaveCount(0)
  })

  // U-014 (RF-37, RF-49): mismo criterio que la lista, también después de «Guardar».
  test('ficha: no dice «Cambió hoy» por la importación; un precio cambiado a mano, sí', async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `Importado DisA ${Date.now()}`
    const referencia = String(Date.now()).slice(-9)
    const id = await asegurarProducto(page, { nombre, referencia, precioCentavos: 100_000 })
    const r = await page.request.post('/api/catalogo/importar/starpos', {
      headers: { Origin: ORIGEN },
      multipart: {
        archivo: { name: 'a.csv', mimeType: 'text/csv', buffer: Buffer.from(`referencia;nombre;precio\n${referencia};${nombre};1500.0\n`) },
        opciones: JSON.stringify({ actualizar_existentes: true }),
      },
    })
    expect(r.status()).toBe(200)

    await page.goto(`/#/productos/${id}`)
    const precio = page.getByTestId('bloque-precio')
    await expect(precio.locator('#prod-precio')).toHaveValue('1.500')
    await expect(precio).not.toContainText('Cambió')

    const guardar = async () => {
      const respuesta = page.waitForResponse((x) => x.request().method() === 'PUT' && x.url().endsWith(`/api/productos/${id}`))
      await page.getByRole('button', { name: 'Guardar', exact: true }).click()
      expect((await respuesta).status()).toBe(200)
      await expect(page.getByTestId('producto-guardado')).toBeVisible()
    }
    await page.locator('#prod-marca').fill('Otra')
    await guardar()
    await expect(precio).not.toContainText('Cambió')

    await precio.locator('#prod-precio').fill('1600')
    await guardar()
    await expect(precio).toContainText('Cambió hoy')
  })

  // RF-12 RF-15 (2.2, 2.3, 2.6, 2.7, 2.10)
  test('ficha: rubro de la categoría, «Se vende», campos de códigos y «Etiqueta»', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, YERBA)
    await page.goto(`/#/productos/${id}`)
    await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: YERBA.nombre, level: 2 })).toBeVisible()

    // El rubro sale de la categoría: se lee en el subtítulo, no es un campo.
    const rubro = page.getByTestId('ficha-panel').locator('header')
    await expect(rubro).toContainText('Almacén')
    await expect(page.getByTestId('ficha-panel').getByLabel('Rubro', { exact: true })).toHaveCount(0)
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'Fiambrería' })
    await expect(rubro).toContainText('Fiambrería')
    await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })

    const tipo = page.getByTestId('tipo-producto')
    await expect(tipo.locator('option')).toHaveText(['Por unidad', 'Por peso (kg)', 'Precio libre'])
    await expect(tipo).toHaveValue('NORMAL')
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
    await tipo.selectOption('PESABLE')
    await expect(page.getByLabel('PLU (100 a 399)')).toBeVisible()
    await expect(page.getByLabel('Costo por kg')).toBeVisible()
    await tipo.selectOption('NORMAL')

    // Códigos: campos comunes; «Agregar código o pack» muestra un renglón y todo se guarda con «Guardar».
    const guardar = page.getByRole('button', { name: 'Guardar', exact: true })
    const guardado = page.getByTestId('producto-guardado')
    await expect(page.getByLabel('Código principal', { exact: true })).toHaveValue('7798006100017')
    await page.getByTestId('agregar-codigo').click()
    await page.getByLabel('Otro código', { exact: true }).first().fill('7798006100024')
    await page.getByLabel('Unidades del pack').first().fill('6')
    await page.getByLabel('Precio del pack ($, opcional)').first().fill('25000')
    await guardar.click()
    await expect(guardado).toBeVisible()
    await expect(page.getByLabel('Código 7798006100024')).toHaveValue('7798006100024')
    await expect(page.getByLabel('Unidades del pack').first()).toHaveValue('6')
    // Cambiar el texto reemplaza el código (T-DIS-13, RF-12).
    await page.getByLabel('Código 7798006100024').fill('7798006100031')
    await guardar.click()
    await expect(page.getByLabel('Código 7798006100031')).toHaveValue('7798006100031')
    await expect(page.getByLabel('Código 7798006100024')).toHaveCount(0)
    // Un código repetido: el error y el guardado queda como estaba.
    await page.getByLabel('Código 7798006100031').fill('7798006100017')
    await guardar.click()
    await expect(page.getByTestId('codigos-producto').getByRole('alert').first()).toBeVisible()
    await page.getByLabel('Código 7798006100031').fill('7798006100031')
    // Borrar el texto saca el código.
    await page.getByLabel('Código 7798006100031').fill('')
    await guardar.click()
    await expect(page.getByLabel('Código 7798006100031')).toHaveCount(0)
    await page.getByTestId('ficha-panel').getByLabel('Marca', { exact: true }).fill('Otra marca')

    // Lienzo 00f4: «Guardar» vive en la cabecera fija del panel, siempre a la vista (1366×768).
    await expect(page.getByRole('button', { name: 'Guardar', exact: true })).toBeInViewport()

    // «Etiqueta» está en la cabecera de la ficha y abre «Etiquetas» con el producto tildado; la baja va al pie.
    await expect(page.getByTestId('ficha-baja')).toBeVisible()
    await page.getByTestId('ficha-etiqueta').click()
    // La ficha quedó con cambios sin guardar (la marca tocada arriba): salir pregunta, con «Seguir editando» elegido.
    await expect(page.getByTestId('sin-guardar-quedarse')).toBeFocused()
    await page.getByTestId('sin-guardar-salir').click()
    await expect(page).toHaveURL(/#\/etiquetas/)
    await page.goBack()
    await expect(page).toHaveURL(new RegExp(`#/productos/${id}$`))
    // El historial va en la ficha y entero en una ventana desde «N cambios». Hace falta al menos un cambio de precio.
    for (const nuevo of ['4600', '4500']) {
      await page.getByLabel('Precio de venta').fill(nuevo)
      await guardar.click()
      await expect(guardado).toBeVisible()
    }
    await page.getByTestId('historial-todo').click()
    await expect(page.getByTestId('modal-historial').getByRole('heading', { name: `${YERBA.nombre} · historial` })).toBeVisible()
  })

  // RF-12 CP-13 (2.1): alta como página, foco en el código.
  test('alta: página «Nuevo producto» con miga y foco en el código', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByRole('link', { name: 'Producto nuevo' }).click()
    await expect(page).toHaveURL(/#\/productos\/nuevo$/)
    await expect(page.getByTestId('ficha-panel').getByRole('heading', { name: 'Producto nuevo', level: 2 })).toBeVisible()
    await expect(page.getByLabel('Código principal', { exact: true })).toBeFocused()
    await expect(page.getByRole('button', { name: 'Imprimir etiqueta' })).toHaveCount(0)
  })

  // RF-13 RF-40 (LEEME-1 §8): la confirmación es un modal, no confirm().
  test('aumentar precios: «Aplicar el aumento» pide confirmar en un modal; Esc no aplica', async ({ page }) => {
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, { nombre: 'Aumento DisA', marca: 'MarcaDisA', precioCentavos: 100_000 })
    await irAProductos(page)
    await page.getByTestId('pestana-aumento').click()
    await expect(page.getByTestId('pestana-aumento')).toHaveAttribute('aria-current', 'page')
    const aplicar = page.getByTestId('aumento-aplicar')
    await expect(aplicar).toHaveCount(0) // «Aplicar» aparece con la vista previa
    await page.locator('#aum-marca').selectOption('MarcaDisA')
    await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Importe fijo' }).click()
    await page.getByLabel('Aumento', { exact: true }).fill('50')
    await page.getByRole('button', { name: 'Ver cómo quedan' }).click()
    await expect(page.getByTestId('tabla-aumento')).toBeVisible()
    await expect(page.getByRole('row').filter({ hasText: 'Aumento DisA' })).toContainText('$1.050')

    let dialogos = 0
    page.on('dialog', (d) => {
      dialogos++
      void d.dismiss()
    })
    await aplicar.click()
    const modal = page.getByRole('dialog', { name: '¿Aplicar el aumento?' })
    await expect(modal).toContainText(/Productos que cambian\s*\d+/)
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
    await page.getByRole('link', { name: 'Etiquetas', exact: true }).click()
    await expect(page).toHaveURL(/#\/etiquetas$/)
    const pantalla = page.getByTestId('contenido-gestion')
    // T-DIS-18 (propuesta 0061): una pantalla con tres pestañas; el Dueño las ve todas.
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: /^Para imprimir/ })).toBeVisible()
    await expect(pantalla.getByTestId('pestanas-etiquetas').getByRole('tab', { name: 'Modelos' })).toBeVisible()
    await expect(pantalla.getByTestId('etiqueta-pendiente').filter({ hasText: YERBA.nombre }).first()).toContainText('La pediste vos')
    await expect(pantalla.getByRole('button', { name: /^Imprimir \d+ etiquetas?$/ })).toBeVisible()
    expect(pendientes).toBeGreaterThan(0)
  })

  // RF-40 (lienzo 00f4 ProdCategorias): «Categorías y rubros» es una pestaña con lista de rubros y el panel del rubro.
  test('pestaña «Categorías y rubros»: rubros a la izquierda, el rubro elegido a la derecha', async ({ page }) => {
    await abrirEmparejada(page)
    await irAProductos(page)
    await page.getByTestId('pestana-categorias').click()
    await expect(page).toHaveURL(/#\/productos\/categorias$/)
    await expect(page.getByTestId('tabla-rubros').getByTestId('rubro-fila').filter({ hasText: 'Fiambrería' })).toBeVisible()
    await page.getByTestId('rubro-fila').filter({ hasText: 'Almacén' }).click()
    const panel = page.getByTestId('rubro-panel')
    await expect(panel.getByRole('heading', { name: /^Categorías de Almacén/, level: 2 })).toBeVisible()
    await expect(panel.getByTestId('tabla-categorias')).toBeVisible()
    await expect(panel.getByRole('button', { name: 'Guardar', exact: true })).toBeVisible()
  })
})
