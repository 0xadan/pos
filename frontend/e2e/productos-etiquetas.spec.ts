// Productos y etiquetas (T-PC1-20, tanda D). CP-13 de punta a punta con el
// consultor EAN falso (POS_EAN=falso en servidor.sh): en #/productos y en
// «Crear producto ahora» de la caja, un EAN encontrado completa nombre y marca
// y deja el foco en costo (caja) o en el precio de venta (#/productos, T-DIS-21); «sin conexión» deja los campos vacíos y se guarda
// igual. Aumento +10% a Bebidas con vista previa, historial y cola. Alt+E en
// la caja lleva a «Etiquetas» (T-DIS-18: el modal pasó a la pantalla; sus flujos están en
// etiquetas-y-carteles.spec.ts); con el cobro abierto no navega. Enlace a
// #/productos en la barra de la caja.
// RF-12, RF-13, RF-15, RN-15, CP-13, CP-38, @PC-1 HU-06.
//
// EAN fijos del falso (backend/internal/catalogo/adaptadores/falso/ean.go):
//   7790000000010 → «Galletitas de agua», marca «Marca Ejemplo», 300 g
//     (nombre armado: «Galletitas de agua 300 g»);
//   7790000000997 → no encontrado; 7790000000508 → sin conexión.
// La base es nueva en cada corrida (servidor.sh); las pruebas van en serie y
// la de la caja usa el EAN encontrado ANTES de que #/productos lo dé de alta.
//
// Contrato de pantalla que asume la spec (lo que falta, tanda D):
//   - ModalProductoRapido («Crear producto ahora», role="dialog"): al abrir y al
//     recibir una lectura consulta GET /api/catalogo/ean/{codigo}; si hay datos
//     rellena solo Nombre y Marca vacíos y pasa el foco a «Costo (opcional)».
//     Junto al dato completado va la fuente (T-DIS-22, ADR 0080): con el falso,
//     «Nombre · Datos de prueba». No encontrado: nada cambia y el foco sigue en
//     Nombre.
//   - Alta en #/productos/nuevo (T-DIS-22): `ean-fuente-nombre` y
//     `ean-fuente-marca` junto al código; tarjeta Foto con `foto-sugerida`,
//     `foto-sugerida-miniatura` (ruta propia) y `foto-usar-sugerida`; elegida,
//     `foto-miniatura` y `foto-atribucion`. La foto se baja al guardar.
//   - CajaPC: enlace «Productos» (href="#/productos") en la barra, junto a
//     «Clientes».
//   - Alt+E en Escaneo (sin cobro abierto) navega a #/etiquetas. En el cobro, Alt+E no hace nada.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tituloCaja,
  type ProductoE2E,
  esperarConectada, TITULO_COBRO, BOTON_CREAR_PRODUCTO, RE_CODIGO_INEXISTENTE,
  TITULO_PRODUCTO_NUEVO, LABEL_PRECIO,
} from './ayudas'

// Orden de archivo con un solo worker (playwright.config.ts). Sin 'serial': una
// falla no saltea las siguientes (cada prueba arma lo suyo; la de Alt+E usa la
// cola que deja el aumento y la tolera más larga).

const EAN_ENCONTRADO = '7790000000010'
const EAN_NO_ENCONTRADO = '7790000000997'
const EAN_SIN_CONEXION = '7790000000508'
const NOMBRE_OFF = 'Galletitas de agua 300 g'
const MARCA_OFF = 'Marca Ejemplo'
const AVISO_SIN_CONEXION = 'No pudimos buscar los datos del código. Cargalos a mano.'

const AGUA: ProductoE2E = {
  nombre: 'Agua Mineral E2E 1,5 L',
  categoria: 'Bebidas',
  precioCentavos: 100_000,
  codigos: [{ codigo: '7798005000011' }],
}
const GASEOSA: ProductoE2E = {
  nombre: 'Gaseosa Naranja E2E 2 L',
  categoria: 'Bebidas',
  precioCentavos: 125_000,
  codigos: [{ codigo: '7798005000028' }],
}
/** Fuera de Bebidas: el aumento no la toca; se agrega a la cola con el lector. */
const EAN_SODA = '7798005000035'
const SODA: ProductoE2E = { nombre: 'Soda E2E 1,5 L', precioCentavos: 60_000, codigos: [{ codigo: EAN_SODA }] }

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

async function asegurarCategoriaBebidas(page: Page): Promise<number> {
  const r = await page.request.get('/api/categorias')
  expect(r.status()).toBe(200)
  const cats = (await r.json()) as Array<{ id: number; nombre: string }>
  const ya = cats.find((c) => c.nombre === 'Bebidas')
  if (ya) return ya.id
  const rr = await page.request.get('/api/rubros')
  expect(rr.status()).toBe(200)
  const almacen = ((await rr.json()) as Array<{ id: number; nombre: string }>).find((x) => x.nombre === 'Almacén')
  if (!almacen) throw new Error('rubro Almacén no encontrado')
  const c = await page.request.post('/api/categorias', {
    headers: { Origin: ORIGEN },
    data: { rubro_id: almacen.id, nombre: 'Bebidas', margen_objetivo_pb: 3000 },
  })
  expect(c.status(), await c.text()).toBe(201)
  return ((await c.json()) as { id: number }).id
}

async function etiquetasPendientesAPI(page: Page): Promise<Array<{ id: number; nombre: string }>> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  expect(r.status()).toBe(200)
  return (await r.json()) as Array<{ id: number; nombre: string }>
}

async function precioAPI(page: Page, id: number): Promise<number | null> {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status()).toBe(200)
  return ((await r.json()) as { precio_venta_centavos: number | null }).precio_venta_centavos
}

async function cajaLista(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function irAProductos(page: Page): Promise<void> {
  await page.goto('/#/productos')
  await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
}

/** Lista → «+ Nuevo producto» (T-DIS-06: página #/productos/nuevo): el campo de código queda con foco. */
async function nuevoProducto(page: Page): Promise<void> {
  await page.getByRole('link', { name: '+ Nuevo producto' }).click()
  await expect(page.getByRole('heading', { name: 'Nuevo producto', level: 2 })).toBeVisible()
  await expect(page.getByLabel('Código de barras')).toBeFocused()
}

// CP-13 CP-38 RF-12 RN-15 @PC-1 HU-06: «Crear producto ahora» consulta el EAN
// al abrir (nombre, marca y foco en costo) y no pisa lo escrito
// cuando llega una lectura. No se confirma: #/productos da de alta este EAN.
test('caja: CP-13 Crear producto ahora con EAN encontrado → nombre y marca, foco en costo; la lectura no pisa lo escrito', async ({ page }) => {
  await cajaLista(page)

  await escanearConLector(page, EAN_ENCONTRADO)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()

  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_ENCONTRADO)
  await expect(modal.getByLabel('Nombre')).toHaveValue(NOMBRE_OFF)
  // T-DIS-04 carril A: sin campo Marca (la de Open Food Facts se guarda igual al crear).
  await expect(modal.getByLabel('Marca (opcional)')).toHaveCount(0)
  await expect(modal.getByLabel('Costo (opcional)')).toBeFocused()
  // T-DIS-22: de dónde vino el dato; se va cuando el cajero lo cambia.
  await expect(modal.getByTestId('ean-fuente-nombre')).toHaveText('Nombre · Datos de prueba')
  await expect(modal.getByTestId('ean-fuente-marca')).toHaveCount(0)
  // Precio a mano: el EAN no trae precio.
  await expect(modal.getByLabel(LABEL_PRECIO, { exact: true })).toHaveValue('')
  await modal.getByLabel(LABEL_PRECIO, { exact: true }).fill('800')
  await expect(modal.getByLabel(LABEL_PRECIO, { exact: true })).toHaveValue('$800')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  // No encontrado: nada se completa y el foco sigue en Nombre. Lo que el
  // cajero escribe no se pisa cuando una lectura trae datos.
  await pausaHumana(page)
  await page.getByLabel('Código').focus()
  await escanearConLector(page, EAN_NO_ENCONTRADO)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_NO_ENCONTRADO)
  const nombre = modal.getByLabel('Nombre')
  await expect(nombre).toBeFocused()
  await expect(nombre).toHaveValue('')
  await teclearHumano(nombre, 'Galletas mías')
  await escanearConLector(page, EAN_ENCONTRADO)
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_ENCONTRADO)
  await expect(nombre).toHaveValue('Galletas mías')
  await expect(modal).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})

// RF-12 RN-15 @PC-1 (04-revision #1 y #2): con el cajero en Precio, la
// respuesta del EAN completa pero no le saca el foco; un código que ya es de
// un producto avisa sin trabar la caja.
test('caja: Crear producto ahora no mueve el foco fuera de Precio y avisa si el código ya existe', async ({ page }) => {
  await cajaLista(page)
  // La spec no depende de que otra haya creado antes la Coca-Cola (partes en paralelo).
  await asegurarCocaCola(page)

  await escanearConLector(page, EAN_NO_ENCONTRADO)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_NO_ENCONTRADO)

  const precio = modal.getByLabel(LABEL_PRECIO, { exact: true })
  await precio.focus()
  await escanearConLector(page, EAN_ENCONTRADO)
  await expect(modal.getByLabel('Nombre')).toHaveValue(NOMBRE_OFF)
  await expect(precio).toBeFocused()

  await pausaHumana(page)
  await escanearConLector(page, EAN_COCA)
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_COCA)
  await expect(modal.getByText('Ese código ya existe.')).toBeVisible()
  await expect(modal).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})

// CP-13 RF-12 @PC-1 HU-06: en #/productos el lector carga el EAN, se
// completan nombre y marca y el foco queda en lo que falta cargar («costo y
// precio», CP-13): desde T-DIS-21 el precio de venta va primero y ahí cae el
// foco; el costo se carga en «Calcular desde el costo». El precio se escribe
// a mano y se guarda con ese código.
test('productos: CP-13 lector con EAN encontrado → nombre y marca, foco en precio, costo y precio a mano y guardar', async ({ page }) => {
  await abrirEmparejada(page)
  await irAProductos(page)
  await nuevoProducto(page)

  await escanearConLector(page, EAN_ENCONTRADO)
  await expect(page.getByLabel('Código de barras')).toHaveValue(EAN_ENCONTRADO)
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(NOMBRE_OFF)
  await expect(page.getByLabel('Marca', { exact: true })).toHaveValue(MARCA_OFF)
  const costo = page.getByLabel('Costo', { exact: true })
  const precio = page.getByLabel('Precio de venta', { exact: true })
  await expect(precio).toBeFocused()
  await expect(precio).toHaveValue('')
  await expect(costo).toBeVisible()

  // T-DIS-22 (RF-12, ADR 0080): cada dato completado dice su fuente y la foto sugerida no se usa sola.
  await expect(page.getByTestId('ean-fuente-nombre')).toHaveText('Nombre · Datos de prueba')
  await expect(page.getByTestId('ean-fuente-marca')).toHaveText('Marca · Datos de prueba')
  // Lienzo 00f4: la foto sugerida se ve en la ventana de la foto, que abre la miniatura «Sugerida» de la cabecera.
  await page.getByTestId('foto-abrir').click()
  const sugerida = page.getByTestId('foto-sugerida')
  await expect(sugerida).toBeVisible()
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  await expect(page.getByTestId('foto-sugerida-miniatura')).toHaveAttribute('src', `/api/catalogo/ean/${EAN_ENCONTRADO}/foto-sugerida`)
  await expect.poll(() => page.getByTestId('foto-sugerida-miniatura').evaluate((i: HTMLImageElement) => i.naturalWidth)).toBeGreaterThan(0)
  await page.getByTestId('foto-usar-sugerida').click()
  await expect(sugerida).toHaveCount(0)
  await expect(page.getByTestId('foto-miniatura')).toHaveAttribute('src', `/api/catalogo/ean/${EAN_ENCONTRADO}/foto-sugerida`)
  await expect(page.getByTestId('foto-atribucion')).toContainText('Datos de prueba')
  await page.getByTestId('modal-foto-producto').getByRole('button', { name: 'Cerrar', exact: true }).click()
  // Editar la marca saca su indicador; el del nombre sigue.
  await page.getByLabel('Marca', { exact: true }).fill('Otra marca')
  await expect(page.getByTestId('ean-fuente-marca')).toHaveCount(0)
  await expect(page.getByTestId('ean-fuente-nombre')).toBeVisible()

  await costo.fill('500')
  await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })
  await page.getByLabel('Precio de venta', { exact: true }).fill('800')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Producto guardado.' })).toBeVisible()

  const r = await page.request.get(`/api/catalogo/ean/${EAN_ENCONTRADO}`)
  expect(r.status()).toBe(200)
  const existente = (await r.json()) as { estado: string; producto_id: number }
  expect(existente.estado).toBe('existe_producto')
  // La foto sugerida se bajó al crear el producto y quedó con su atribución.
  const ficha = (await (await page.request.get(`/api/productos/${existente.producto_id}`)).json()) as {
    foto_url: string | null
    foto_atribucion: { fuente: string } | null
  }
  expect(ficha.foto_url).toMatch(new RegExp(`^/api/productos/${existente.producto_id}/foto\\?v=[0-9a-f]+$`))
  expect(ficha.foto_atribucion?.fuente).toBe('falso')
})

// RF-12 (offline primero) @PC-1 HU-06: sin conexión con Open Food Facts, aviso
// suave, campos vacíos, foco en Nombre, y el alta se guarda igual.
test('productos: EAN sin conexión → aviso, campos vacíos y se guarda igual', async ({ page }) => {
  await abrirEmparejada(page)
  await irAProductos(page)
  await nuevoProducto(page)

  await escanearConLector(page, EAN_SIN_CONEXION)
  await expect(page.getByLabel('Código de barras')).toHaveValue(EAN_SIN_CONEXION)
  await expect(page.getByText(AVISO_SIN_CONEXION)).toBeVisible()
  await expect(page.getByTestId('ean-fuentes')).toHaveCount(0)
  await expect(page.getByTestId('foto-sugerida')).toHaveCount(0)
  const nombre = page.getByLabel('Nombre', { exact: true })
  await expect(nombre).toHaveValue('')
  await expect(page.getByLabel('Marca', { exact: true })).toHaveValue('')
  await expect(nombre).toBeFocused()

  await nombre.fill('Producto sin datos E2E')
  await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })
  await page.getByLabel('Precio de venta', { exact: true }).fill('700')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Producto guardado.' })).toBeVisible()

  const r = await page.request.get(`/api/catalogo/ean/${EAN_SIN_CONEXION}`)
  expect(r.status()).toBe(200)
  expect(((await r.json()) as { estado: string }).estado).toBe('existe_producto')
})

// RF-13 RF-40 @PC-1 HU-06: +10% a Bebidas (redondeo_precio_multiplo_centavos
// = 0 en config/features.json: sin redondeo extra). $1.000 → $1.100 y
// $1.250 → $1.375. Vista previa obligatoria, aplicar (confirmación), historial
// con origen «Aumento» y las dos etiquetas en la cola.
test('productos: aumento +10% Bebidas con vista previa, aplicar, historial y cola', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarCategoriaBebidas(page)
  const idAgua = await asegurarProducto(page, AGUA)
  const idGaseosa = await asegurarProducto(page, GASEOSA)
  await asegurarProducto(page, SODA)
  expect(await precioAPI(page, idAgua)).toBe(100_000)
  expect(await precioAPI(page, idGaseosa)).toBe(125_000)

  await irAProductos(page)
  await page.getByTestId('productos-mas').click()
  await page.getByRole('menuitem', { name: /Aumento masivo/ }).click()
  await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
  await page.locator('#aum-categoria').selectOption({ label: 'Bebidas' })
  await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Porcentaje (%)' }).click()
  await page.getByLabel('Aumento (%)').fill('10')
  await page.getByRole('button', { name: 'Ver vista previa' }).click()

  await expect(page.getByRole('heading', { name: 'Así quedan' })).toBeVisible()
  await expect(page.getByTestId('barra-aumento')).toContainText('2 productos cambian de precio')
  const filaAgua = page.getByRole('row').filter({ hasText: AGUA.nombre })
  await expect(filaAgua).toContainText('$1.000')
  await expect(filaAgua).toContainText('$1.100')
  const filaGaseosa = page.getByRole('row').filter({ hasText: GASEOSA.nombre })
  await expect(filaGaseosa).toContainText('$1.250')
  await expect(filaGaseosa).toContainText('$1.375')
  await expect(page.getByRole('row').filter({ hasText: SODA.nombre })).toHaveCount(0)

  // T-DIS-06: la confirmación es un modal (antes, confirm() del navegador).
  await page.getByTestId('aumento-aplicar').click()
  await page.getByRole('dialog', { name: 'Aplicar aumento' }).getByRole('button', { name: 'Aplicar aumento' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Listo: 2 precios actualizados.' })).toBeVisible()
  expect(await precioAPI(page, idAgua)).toBe(110_000)
  expect(await precioAPI(page, idGaseosa)).toBe(137_500)

  // Historial del Agua: origen «Aumento», $1.000 → $1.100.
  await page.goto('/#/productos')
  await page.getByLabel('Buscar productos').fill(AGUA.nombre)
  const filaLista = page.getByTestId('producto-fila').filter({ hasText: AGUA.nombre })
  await expect(filaLista).toContainText('$1.100')
  await filaLista.click()
  await page.getByTestId('abrir-historial').click()
  const filaHist = page.getByTestId('historial-fila').filter({ hasText: 'Aumento' })
  await expect(filaHist).toHaveCount(1)
  await expect(filaHist).toContainText('$1.000 → $1.100')
  await page.keyboard.press('Escape')

  // Cola («Etiquetas · N», T-DIS-06): las dos de Bebidas con el precio anterior tachado y el nuevo; la Soda no.
  await page.getByTestId('productos-mas').click()
  await page.getByTestId('boton-etiquetas').click()
  await expect(page).toHaveURL(/#\/etiquetas$/)
  const lista = page.getByTestId('etiquetas-lista')
  await expect(lista.getByTestId('etiqueta-pendiente').filter({ hasText: AGUA.nombre })).toContainText(/antes \$1\.000.*\$1\.100/)
  await expect(lista.getByTestId('etiqueta-pendiente').filter({ hasText: GASEOSA.nombre })).toContainText(/antes \$1\.250.*\$1\.375/)
  // La Soda no entró en el aumento: si tiene etiqueta es la de su alta («Producto nuevo»), sin precio anterior ni motivo «Aumento».
  const soda = lista.getByTestId('etiqueta-pendiente').filter({ hasText: SODA.nombre })
  await expect(soda.filter({ hasText: 'Aumento' })).toHaveCount(0)
  await expect(soda.filter({ hasText: /\$1\.375|\$1\.100/ })).toHaveCount(0)
  expect((await etiquetasPendientesAPI(page)).filter((e) => e.nombre === SODA.nombre).length).toBeLessThanOrEqual(1)
})

// RN-15 RF-13: con el cobro abierto, Alt+E no navega a las etiquetas (sigue el cobro).
test('caja: con el cobro abierto Alt+E no navega a las etiquetas', async ({ page }) => {
  await cajaLista(page)
  await asegurarCocaCola(page)

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(cobro).toBeVisible()

  await pausaHumana(page)
  await page.keyboard.press('Alt+e')
  await page.waitForTimeout(300)
  await expect(page).not.toHaveURL(/#\/etiquetas/)
  await expect(cobro).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(cobro).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-13 (plan T-PC1-20, Frontend; T-DIS-15): el botón «Gestión» de la caja entra directo. Lienzo 64be: el Dueño, sin última
// pantalla guardada, entra por «Hoy» (#/hoy); el Cajero sigue entrando por Productos.
test('caja: el botón Gestión lleva a #/hoy y se vuelve a la caja', async ({ page }) => {
  await abrirEmparejada(page)
  await page.getByRole('button', { name: 'Gestión' }).click()
  await expect(page).toHaveURL(/#\/hoy$/)
  await expect(page.getByRole('heading', { name: 'Hoy', level: 1 })).toBeVisible()
  await page.getByRole('link', { name: 'Ir a la caja' }).click()
  await expect(tituloCaja(page)).toBeVisible()
})
