// Productos y etiquetas (T-PC1-20, tanda D). CP-13 de punta a punta con el
// consultor EAN falso (POS_EAN=falso en servidor.sh): en #/productos y en
// «Crear producto ahora» de la caja, un EAN encontrado completa nombre y marca
// y deja el foco en costo; «sin conexión» deja los campos vacíos y se guarda
// igual. Aumento +10% a Bebidas con vista previa, historial y cola. Alt+E en
// la caja abre la cola: la lectura agrega, Supr descarta, Enter imprime
// (impresora falsa), Esc cierra; con el cobro abierto no abre. Enlace a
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
//     (La atribución «Datos de Open Food Facts» sale solo con fuente
//     openfoodfacts; el falso responde fuente «falso»: acá no se verifica.) No encontrado: nada
//     cambia y el foco sigue en Nombre.
//   - CajaPC: enlace «Productos» (href="#/productos") en la barra, junto a
//     «Clientes».
//   - Alt+E en Escaneo (sin cobro abierto) abre role="dialog" con nombre
//     «Etiquetas» que contiene ColaEtiquetas (lista «Etiquetas pendientes»,
//     campo «Agregar producto»). Es un modal 'campo_codigo': una lectura del
//     lector agrega ese producto a la cola. Con el campo vacío: Enter imprime
//     las tildadas (todas por defecto), Supr descarta la etiqueta en foco (o la
//     primera). Esc y Alt+V cierran. En el cobro, Alt+E no hace nada.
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
  leerImpresoraFalsa,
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
  await expect(page.getByRole('heading', { name: 'Nuevo producto', level: 1 })).toBeVisible()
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
// completan nombre y marca, el foco queda en costo, el
// precio se escribe a mano y se guarda con ese código.
test('productos: CP-13 lector con EAN encontrado → nombre y marca, foco en costo, precio a mano y guardar', async ({ page }) => {
  await abrirEmparejada(page)
  await irAProductos(page)
  await nuevoProducto(page)

  await escanearConLector(page, EAN_ENCONTRADO)
  await expect(page.getByLabel('Código de barras')).toHaveValue(EAN_ENCONTRADO)
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(NOMBRE_OFF)
  await expect(page.getByLabel('Marca', { exact: true })).toHaveValue(MARCA_OFF)
  const costo = page.getByLabel('Costo', { exact: true })
  await expect(costo).toBeFocused()
  await expect(page.getByLabel('Precio de venta', { exact: true })).toHaveValue('')

  await costo.fill('500')
  await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })
  await page.getByLabel('Precio de venta', { exact: true }).fill('800')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Producto guardado.' })).toBeVisible()

  const r = await page.request.get(`/api/catalogo/ean/${EAN_ENCONTRADO}`)
  expect(r.status()).toBe(200)
  expect(((await r.json()) as { estado: string }).estado).toBe('existe_producto')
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
  await page.getByRole('link', { name: 'Aumento masivo' }).click()
  await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
  await page.locator('#aum-categoria').selectOption({ label: 'Bebidas' })
  await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Porcentaje (%)' }).click()
  await page.getByLabel('Aumento (%)').fill('10')
  await page.getByRole('button', { name: 'Ver vista previa' }).click()

  await expect(page.getByRole('heading', { name: 'Vista previa: 2 productos' })).toBeVisible()
  const filaAgua = page.getByRole('row').filter({ hasText: AGUA.nombre })
  await expect(filaAgua).toContainText('$1.000')
  await expect(filaAgua).toContainText('$1.100')
  const filaGaseosa = page.getByRole('row').filter({ hasText: GASEOSA.nombre })
  await expect(filaGaseosa).toContainText('$1.250')
  await expect(filaGaseosa).toContainText('$1.375')
  await expect(page.getByRole('row').filter({ hasText: SODA.nombre })).toHaveCount(0)

  // T-DIS-06: la confirmación es un modal (antes, confirm() del navegador).
  await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Aplicar aumento' }).click()
  await page.getByRole('dialog', { name: 'Aplicar aumento' }).getByRole('button', { name: 'Aplicar aumento' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Listo: 2 precios actualizados.' })).toBeVisible()
  expect(await precioAPI(page, idAgua)).toBe(110_000)
  expect(await precioAPI(page, idGaseosa)).toBe(137_500)

  // Historial del Agua: origen «Aumento», $1.000 → $1.100.
  await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Volver a la lista' }).click()
  await page.getByLabel('Buscar productos').fill(AGUA.nombre)
  const filaLista = page.getByTestId('producto-fila').filter({ hasText: AGUA.nombre })
  await expect(filaLista).toContainText('$1.100')
  await filaLista.click()
  const filaHist = page.getByTestId('historial-fila').filter({ hasText: 'Aumento' })
  await expect(filaHist).toHaveCount(1)
  await expect(filaHist).toContainText('antes $1.000')
  await expect(filaHist).toContainText('$1.100')

  // Cola («Etiquetas · N», T-DIS-06): las dos de Bebidas con el precio anterior tachado y el nuevo; la Soda no.
  await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Volver a la lista' }).click()
  await page.getByTestId('boton-etiquetas').click()
  const lista = page.getByRole('list', { name: 'Etiquetas pendientes' })
  await expect(lista.getByRole('listitem').filter({ hasText: AGUA.nombre })).toContainText(/\$1\.000.*\$1\.100/)
  await expect(lista.getByRole('listitem').filter({ hasText: GASEOSA.nombre })).toContainText(/\$1\.250.*\$1\.375/)
  // La Soda no entró en el aumento: si tiene etiqueta es la de su alta («Producto nuevo»), sin precio anterior ni motivo «Aumento».
  const soda = lista.getByRole('listitem').filter({ hasText: SODA.nombre })
  await expect(soda.filter({ hasText: 'Aumento' })).toHaveCount(0)
  await expect(soda.filter({ hasText: /\$1\.375|\$1\.100/ })).toHaveCount(0)
  expect((await etiquetasPendientesAPI(page)).filter((e) => e.nombre === SODA.nombre).length).toBeLessThanOrEqual(1)
})

// RF-13 RF-15 RN-15 @PC-1 HU-06: Alt+E abre la cola en la caja. Supr descarta
// una, Esc cierra; la lectura agrega la Soda (modal con campo de código, no va
// al ticket); Enter imprime todas: la cola queda vacía y la impresora falsa
// recibe la etiqueta. Alt+V también cierra.
test('caja: Alt+E abre la cola; Supr descarta, Esc cierra, la lectura agrega y Enter imprime', async ({ page }) => {
  await cajaLista(page)
  // RF-13, CP-74: dar de alta la Soda dejó su etiqueta pendiente; se descarta para probar
  // que la lectura la agrega a la cola (si ya estuviera pendiente, no sumaría una fila).
  for (const e of (await etiquetasPendientesAPI(page)).filter((x) => x.nombre === SODA.nombre)) {
    expect((await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
  }
  const antes = await etiquetasPendientesAPI(page)
  expect(antes.length).toBeGreaterThanOrEqual(2) // las del aumento

  await pausaHumana(page)
  await page.keyboard.press('Alt+e')
  const modal = page.getByRole('dialog', { name: 'Etiquetas y carteles' })
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')
  const lista = modal.getByRole('list', { name: 'Etiquetas pendientes' })
  const items = lista.getByRole('listitem').filter({ has: page.getByRole('checkbox') })
  await expect(items).toHaveCount(antes.length)
  await expect(modal.getByLabel('Sumar un producto')).toHaveValue('')

  // Supr: descarta una.
  await pausaHumana(page)
  await page.keyboard.press('Delete')
  await expect(items).toHaveCount(antes.length - 1)
  await expect.poll(async () => (await etiquetasPendientesAPI(page)).length).toBe(antes.length - 1)

  // Esc cierra sin tocar el ticket.
  await pausaHumana(page)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')

  // Reabre; la lectura agrega la Soda a la cola y no toca el ticket.
  await pausaHumana(page)
  await page.keyboard.press('Alt+e')
  await expect(modal).toBeVisible()
  await escanearConLector(page, EAN_SODA)
  await expect(lista.getByRole('listitem').filter({ hasText: SODA.nombre })).toBeVisible()
  await expect(items).toHaveCount(antes.length)
  await expect(modal.getByLabel('Sumar un producto')).toHaveValue('')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  // Enter imprime las tildadas (todas): cola vacía y bytes nuevos en la impresora falsa.
  const bytesAntes = leerImpresoraFalsa().length
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(lista).toContainText('No hay etiquetas pendientes.')
  await expect.poll(async () => (await etiquetasPendientesAPI(page)).length).toBe(0)
  await expect
    .poll(() => leerImpresoraFalsa().subarray(bytesAntes).includes(Buffer.from(SODA.nombre, 'latin1')))
    .toBe(true)
  expect(leerImpresoraFalsa().length).toBeGreaterThan(bytesAntes)

  // Alt+V cierra.
  await pausaHumana(page)
  await page.keyboard.press('Alt+v')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})

// T-DIS-14 (RF-15, RF-87): «Sumar» busca por nombre; Enter suma el resaltado, Esc borra la búsqueda sin cerrar
// y, con el campo vacío, Esc cierra como siempre.
test('caja: Alt+E suma un producto buscándolo por nombre', async ({ page }) => {
  await cajaLista(page)
  for (const e of (await etiquetasPendientesAPI(page)).filter((x) => x.nombre === SODA.nombre)) {
    expect((await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
  }
  await pausaHumana(page)
  await page.keyboard.press('Alt+e')
  const modal = page.getByRole('dialog', { name: 'Etiquetas y carteles' })
  await expect(modal).toBeVisible()
  const lista = modal.getByRole('list', { name: 'Etiquetas pendientes' })
  const campo = modal.getByLabel('Sumar un producto')

  // Esc con una búsqueda escrita la borra y el modal sigue abierto.
  await campo.pressSequentially('soda e2e', { delay: 90 })
  await expect(modal.getByTestId('cola-resultado').first()).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(campo).toHaveValue('')
  await expect(modal).toBeVisible()

  // Enter suma el resultado resaltado (sin tocar el ticket).
  await campo.pressSequentially('soda e2e', { delay: 90 })
  await expect(modal.getByTestId('cola-resultado').filter({ hasText: SODA.nombre })).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(lista.getByRole('listitem').filter({ hasText: SODA.nombre })).toBeVisible()
  await expect(campo).toHaveValue('')
  await expect(modal.getByTestId('cola-resultados-nombre')).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})

// RN-15 RF-13: con el cobro abierto, Alt+E no abre la cola (sigue el cobro).
test('caja: con el cobro abierto Alt+E no abre la cola', async ({ page }) => {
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
  await expect(page.getByRole('dialog', { name: 'Etiquetas y carteles' })).toHaveCount(0)
  await expect(cobro).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(cobro).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-13 (plan T-PC1-20, Frontend): enlace a #/productos en el menú «Gestión» de la caja.
test('caja: el enlace Productos lleva a #/productos y se vuelve a la caja', async ({ page }) => {
  await abrirEmparejada(page)
  await page.getByRole('button', { name: 'Gestión' }).click()
  const enlace = page.getByTestId('menu-gestion').getByRole('link', { name: 'Productos', exact: true })
  await expect(enlace).toHaveAttribute('href', '#/productos')
  await enlace.click()
  await expect(page).toHaveURL(/#\/productos$/)
  await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
  await page.getByRole('link', { name: 'Volver a la caja' }).click()
  await expect(tituloCaja(page)).toBeVisible()
})
