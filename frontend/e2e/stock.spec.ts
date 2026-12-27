// T-PC6-04 tanda 5: stock opcional (RF-19, RN-05, RF-22, RN-15, RN-21, RN-17, HU-14 @PC-6). Backend real con
// adaptadores falsos; el control global se prende desde Configuración (con PIN, sin reiniciar) y se vuelve a apagar al
// final: las specs comparten el backend.
// Pantalla que asume: `flag-stock_control_global` en Configuración › Fiado, precios y stock; ficha `fila-stock`, `stock-cambiar` (radios `stock-controlar-categoria|siempre` y `stock-usar`),
// `stock-valor`, `stock-ajustar`, `stock-por-categoria`; modal `ajustar-stock-modal` (`ajustar-stock-nuevo`,
// `ajustar-stock-confirmar`, `ajustar-stock-aviso`); categorías `cat-stock`, `cat-controlar`;
// búsqueda `resultado-busqueda`, `boton-stock`, `insignia-stock`; mapa `mapa-celda-capital`.
import { randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirMedio,
  escanearConLector,
  esperarConectada,
  irAConfiguracion,
  limpiarTicketSiExiste,
  TITULO_COBRO,
  LABEL_RECIBIDO,
  LABEL_PIN,
  NOMBRE_ACEPTAR_PIN,
  teclearHumano,
  tonosError,
} from './ayudas'
import { bajarCajeros } from './ayudas'
import { guardarFlagsMedios } from './ayudas-medios'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const unico = (): string => `${Date.now()}${Math.floor(Math.random() * 1000)}`.slice(-9)
const PIN_CAJERO = '4321'
const MENOS = '−'

function ean13(base12: string): string {
  let s = 0
  for (let i = 0; i < 12; i++) s += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return base12 + String((10 - (s % 10)) % 10)
}

interface Prod {
  id: number
  nombre: string
  codigo: string | null
}

async function categoriaId(page: Page, nombre: string): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const c = cats.find((x) => x.nombre === nombre)
  if (!c) throw new Error(`falta la categoría ${nombre}`)
  return c.id
}

/** Producto NORMAL con código propio (por API). `controla` lo marca (Dueño verificado, sin PIN). */
async function crearNormal(page: Page, nombre: string, controla: boolean, extra: object = {}): Promise<Prod> {
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre, marca: null, categoria_id: await categoriaId(page, 'General'), proveedor_id: null, tipo: 'NORMAL',
      codigo_generico: null, plu: null, costo_centavos: 50_000, precio_venta_centavos: 100_000, precio_kg_centavos: null,
      margen_estimado_pb: null, controla_stock: controla, ...extra,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  const codigo = ean13(`779${unico().padStart(9, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, nombre, codigo }
}

async function crearPesable(page: Page, nombre: string): Promise<Prod> {
  const cat = await categoriaId(page, 'Fiambrería')
  for (let i = 0; i < 20; i++) {
    const plu = 200 + Math.floor(Math.random() * 199)
    const r = await page.request.post(
      '/api/productos',
      con({
        referencia: null, nombre, marca: null, categoria_id: cat, proveedor_id: null, tipo: 'PESABLE', codigo_generico: null, plu,
        costo_centavos: 600_000, precio_venta_centavos: null, precio_kg_centavos: 1_200_000, margen_estimado_pb: null, controla_stock: true,
      }),
    )
    if (r.status() === 409) continue
    expect(r.status(), await r.text()).toBe(201)
    return { id: ((await r.json()) as { id: number }).id, nombre, codigo: null }
  }
  throw new Error('no se pudo elegir un PLU libre')
}

interface ProductoApi {
  controla_stock: boolean
  controla_stock_efectivo: boolean
  stock_milesimas: number | null
}
async function leerProducto(page: Page, id: number): Promise<ProductoApi> {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status(), await r.text()).toBe(200)
  return (await r.json()) as ProductoApi
}

async function ajustarPorApi(page: Page, id: number, nuevo: number): Promise<void> {
  const p = await leerProducto(page, id)
  const r = await page.request.post(
    `/api/productos/${id}/stock/ajuste`,
    con({ clave_solicitud: randomUUID(), stock_anterior_milesimas: p.stock_milesimas ?? 0, stock_nuevo_milesimas: nuevo, motivo: 'Conteo e2e' }),
  )
  expect([200, 201], await r.text()).toContain(r.status())
}

/** Prende o apaga el control global por API (con PIN) y recarga la pantalla. */
async function globalPorApi(page: Page, activo: boolean): Promise<void> {
  await guardarFlagsMedios(page, { stock_control_global: activo })
}

async function estadoGlobal(page: Page): Promise<boolean> {
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { valores: Record<string, unknown> } }
  return flags.valores.stock_control_global === true
}

async function idDueno(page: Page): Promise<number> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  return lista.usuarios.find((u) => u.rol === 'DUENO')!.id
}

/** Deja al Dueño verificado con su PIN (las pantallas de stock lo piden); se desverifica al final de la spec. */
async function verificarDueno(page: Page): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: await idDueno(page), pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
}

async function desverificarDueno(page: Page): Promise<void> {
  await verificarDueno(page)
  const s = await page.request.post('/api/operador/salir', con({}))
  expect(((await s.json()) as { operador: { dueno_verificado: boolean } }).operador.dueno_verificado).toBe(false)
}

async function cajaLista(page: Page, verificado = true): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  if (verificado) await verificarDueno(page)
  else await desverificarDueno(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
}

const dialogoCobro = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

/** Escanea el código y cobra en efectivo exacto. */
async function vender(page: Page, codigo: string): Promise<void> {
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, codigo)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText(/\d/)
  await page.keyboard.press(' ')
  await expect(dialogoCobro(page)).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  const total = (await page.getByTestId('ticket-total').innerText()).replace(/[^\d,]/g, '').replace(',', '.')
  await dialogoCobro(page).getByLabel(LABEL_RECIBIDO).fill(String(Number(total)))
  const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
  await dialogoCobro(page).getByTestId('boton-confirmar-cobro').click()
  expect((await resp).status()).toBe(200)
  await expect(dialogoCobro(page)).toHaveCount(0)
}

/** Abre la búsqueda (A), escribe y espera el resultado resaltado. */
async function buscar(page: Page, texto: string): Promise<Locator> {
  await limpiarTicketSiExiste(page)
  await page.keyboard.press('a')
  const panel = page.getByTestId('panel-busqueda')
  await teclearHumano(panel.getByLabel('Buscar'), texto)
  const fila = panel.getByTestId('resultado-busqueda').filter({ hasText: texto }).first()
  await expect(fila).toBeVisible()
  return panel
}

async function cerrarBusqueda(page: Page): Promise<void> {
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('panel-busqueda').getByLabel('Buscar')).toHaveCount(0)
}

const ficha = async (page: Page, id: number): Promise<void> => {
  await page.goto(`/#/productos/${id}`)
  await expect(page.getByRole('button', { name: 'Guardar' }).first()).toBeVisible()
}

const nombreAzar = (p: string): string => `${p} ${unico()}`

let normal: Prod
let negativo: Prod
let pesable: Prod
let sinControl: Prod

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await globalPorApi(page, false)
    expect(await estadoGlobal(page)).toBe(false)
    await desverificarDueno(page)
  } finally {
    await page.close()
  }
})

// RF-19, RN-21: el Dueño prende el control con PIN y rige sin reiniciar (la ficha lo muestra al instante).
test('stock: activar el control global en Configuración con PIN, sin reiniciar', async ({ page }) => {
  await cajaLista(page, false)
  await globalPorApi(page, false)
  // Marcado de antemano: el Dueño sin verificar pide PIN al guardar y ve la fila (solo el stock) apenas prende el global.
  await verificarDueno(page)
  normal = await crearNormal(page, nombreAzar('Stock Normal'), true)
  await desverificarDueno(page)
  await page.reload()
  await ficha(page, normal.id)
  await expect(page.getByTestId('fila-stock')).toHaveCount(0)

  await page.goto('/#/')
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await irAConfiguracion(page, 'precios-y-stock')
  const casilla = page.getByTestId('flag-stock_control_global').getByRole('switch')
  await expect(casilla).toHaveAttribute('aria-checked', 'false')
  await casilla.click()
  const region = page.getByRole('region', { name: 'Fiado, precios y stock', exact: true })
  await region.getByRole('button', { name: 'Guardar · PIN' }).click()
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel(LABEL_PIN, { exact: true }).fill(PIN_E2E)
  await d.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true }).click()
  await expect(region.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  expect(await estadoGlobal(page)).toBe(true)

  // Sin recargar ni reiniciar: la ficha ya muestra la fila.
  await page.goto(`/#/productos/${normal.id}`)
  await expect(page.getByTestId('fila-stock')).toBeVisible()
})

// RF-19, RN-05: marcar el producto, ajustar el stock y verlo en la ficha.
test('stock: marcar un producto y ajustar su stock; la ficha muestra el nuevo', async ({ page }) => {
  await cajaLista(page)
  const otro = await crearNormal(page, nombreAzar('Stock Marcar'), false)
  await ficha(page, otro.id)
  await expect(page.getByTestId('fila-stock').getByTestId('stock-ajustar')).toHaveCount(0)
  await page.getByTestId('stock-cambiar').click()
  await page.getByTestId('stock-controlar-siempre').click()
  // «Guardar» de la ventana lo guarda en el momento.
  await page.getByTestId('stock-usar').click()
  await expect.poll(async () => (await leerProducto(page, otro.id)).controla_stock).toBe(true)
  await ficha(page, normal.id)
  const fila = page.getByTestId('fila-stock')
  await expect(fila.getByTestId('stock-valor')).toHaveText('0')
  // Sin stock no hay qué fechar; al cargarlo se habilita y queda propuesto el aviso (propuesta 0149).
  await expect(page.getByTestId('prod-vence')).toBeDisabled()

  await fila.getByTestId('stock-ajustar').click()
  const modal = page.getByTestId('ajustar-stock-modal')
  await expect(modal).toBeVisible()
  await expect(modal.getByTestId('ajustar-stock-confirmar')).toBeDisabled()
  await modal.getByTestId('ajustar-stock-nuevo').fill('10')
  await expect(modal.getByTestId('ajustar-stock-confirmar')).toHaveText('Guardar el ajuste')
  const resp = page.waitForResponse((x) => x.url().includes('/stock/ajuste'))
  await modal.getByTestId('ajustar-stock-confirmar').click()
  expect((await resp).status()).toBe(201)
  await expect(modal).toHaveCount(0)
  await expect(fila.getByTestId('stock-valor')).toHaveText('10')
  expect((await leerProducto(page, normal.id)).stock_milesimas).toBe(10_000)
  await expect(page.getByTestId('prod-vence')).toBeEnabled()
  await expect(page.getByTestId('stock-minimo')).toHaveValue('5')
})

// RF-19, RF-92 (T-NUE-106, M237): «Cambiar» el control de stock de un producto con «costo + IVA» se guarda y no toca el
// costo ni su IVA. Costo $1.000 + 21 % = $1.210.
test('stock: marcar un producto con costo + IVA lo guarda sin tocar el costo', async ({ page }) => {
  await cajaLista(page)
  const { id } = await crearNormal(page, nombreAzar('Stock IVA'), false, { costo_centavos: 121_000, costo_neto_centavos: 100_000, costo_iva_pb: 2100, costo_otros_impuestos_pb: 0 })
  await ficha(page, id)
  await page.getByTestId('stock-cambiar').click()
  await page.getByTestId('stock-controlar-siempre').click()
  const resp = page.waitForResponse((x) => new URL(x.url()).pathname === `/api/productos/${id}` && x.request().method() === 'PUT')
  await page.getByTestId('stock-usar').click()
  const r = await resp
  expect(r.status(), await r.text()).toBe(200)
  expect(await leerProducto(page, id)).toMatchObject({ controla_stock: true, costo_centavos: 121_000, costo_neto_centavos: 100_000, costo_iva_pb: 2100, costo_otros_impuestos_pb: 0 })
})

// RF-19: el modal ignora el lector (RN-15) y un doble clic manda un solo pedido.
test('stock: el modal ignora el lector y el doble clic manda un solo pedido', async ({ page }) => {
  await cajaLista(page)
  await ficha(page, normal.id)
  await page.getByTestId('stock-ajustar').click()
  const modal = page.getByTestId('ajustar-stock-modal')
  await expect(modal).toBeVisible()
  await escanearConLector(page, EAN_COCA)
  await expect(modal.getByTestId('ajustar-stock-nuevo')).toHaveValue('')
  await modal.getByTestId('ajustar-stock-nuevo').fill('11')
  let pedidos = 0
  await page.route('**/api/productos/*/stock/ajuste', async (r) => {
    pedidos++
    await new Promise((f) => setTimeout(f, 300))
    await r.continue()
  })
  await modal.getByTestId('ajustar-stock-confirmar').dblclick()
  await expect(modal).toHaveCount(0)
  expect(pedidos).toBe(1)
  await page.unroute('**/api/productos/*/stock/ajuste')
  await ajustarPorApi(page, normal.id, 10_000)
})

// RF-19, RN-05: vender descuenta; con la venta el stock baja de 10 a 9.
test('stock: una venta descuenta el stock', async ({ page }) => {
  await cajaLista(page)
  await ajustarPorApi(page, normal.id, 10_000).catch(() => undefined)
  const antes = (await leerProducto(page, normal.id)).stock_milesimas
  expect(antes).toBe(10_000)
  await vender(page, normal.codigo!)
  await expect.poll(async () => (await leerProducto(page, normal.id)).stock_milesimas).toBe(9_000)
  await ficha(page, normal.id)
  await expect(page.getByTestId('stock-valor')).toHaveText('9')
})

// RF-19: Alt+S en la búsqueda: unidades, negativo y pesable en kg; sin control no hay botón.
test('stock: Alt+S en la búsqueda muestra unidades, negativo y kg', async ({ page }) => {
  await cajaLista(page)
  negativo = await crearNormal(page, nombreAzar('Stock Negativo'), true)
  pesable = await crearPesable(page, nombreAzar('Stock Pesable'))
  sinControl = await crearNormal(page, nombreAzar('Stock SinControl'), false)
  await ajustarPorApi(page, pesable.id, 3_250)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)

  // El producto con stock 0 se vende una vez y queda en −1.
  await vender(page, negativo.codigo!)
  await expect.poll(async () => (await leerProducto(page, negativo.id)).stock_milesimas).toBe(-1_000)

  let panel = await buscar(page, normal.nombre)
  await expect(panel.getByTestId('insignia-stock')).toHaveCount(0)
  await page.keyboard.press('Alt+s')
  await expect(panel.getByTestId('insignia-stock')).toHaveText(/Stock 9 unidades/)
  await cerrarBusqueda(page)

  panel = await buscar(page, negativo.nombre)
  await page.keyboard.press('Alt+s')
  await expect(panel.getByTestId('insignia-stock')).toHaveText(new RegExp(`Stock ${MENOS}1 unidad`))
  await cerrarBusqueda(page)

  panel = await buscar(page, pesable.nombre)
  await page.keyboard.press('Alt+s')
  await expect(panel.getByTestId('insignia-stock')).toHaveText(/Stock 3,250 kg/)
  await cerrarBusqueda(page)

  panel = await buscar(page, sinControl.nombre)
  await expect(panel.getByTestId('boton-stock')).toHaveCount(0)
  await page.keyboard.press('Alt+s')
  await expect(panel.getByTestId('insignia-stock')).toHaveCount(0)
  await cerrarBusqueda(page)
})

// RF-19: la categoría lo controla (casilla en Categorías y «Lo controla la categoría.» en la ficha).
test('stock: categorías con columna y casilla; la ficha avisa que lo controla la categoría', async ({ page }) => {
  await cajaLista(page)
  const cat = await page.request.post('/api/categorias', con({ rubro_id: await rubroDe(page, 'General'), nombre: nombreAzar('CatStock'), margen_objetivo_pb: 3000, controla_stock: false }))
  expect(cat.status(), await cat.text()).toBe(201)
  const { id: catId, nombre: catNombre } = (await cat.json()) as { id: number; nombre: string }

  // El rubro abre en el panel de la derecha: la tabla dice «Controla stock» y se cambia en el formulario de abajo.
  await page.goto(`/#/productos/categorias/${await rubroDe(page, 'General')}`)
  await expect(page.getByTestId('rubro-panel')).toBeVisible()
  const fila = page.getByTestId('categoria-fila').filter({ hasText: catNombre })
  await expect(fila.getByTestId('cat-stock')).toHaveText('No')
  await fila.getByRole('button', { name: `Editar ${catNombre}` }).click()
  await expect(page.getByTestId('cat-controlar')).not.toBeChecked()
  await page.getByTestId('cat-controlar').check({ force: true })
  await page.getByTestId('rubro-guardar').click()
  await expect(page.getByText('Categoría guardada.')).toBeVisible()
  await expect(fila.getByTestId('cat-stock')).toContainText('Sí')

  const p = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: nombreAzar('Prod de CatStock'), marca: null, categoria_id: catId, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null,
      plu: null, costo_centavos: 1_000, precio_venta_centavos: 2_000, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(p.status(), await p.text()).toBe(201)
  const pid = ((await p.json()) as { id: number }).id
  await ficha(page, pid)
  await page.getByTestId('stock-cambiar').click()
  await expect(page.getByTestId('stock-controlar-categoria')).toBeChecked()
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('stock-valor')).toHaveText('0')
})

async function rubroDe(page: Page, categoria: string): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
  const c = cats.find((x) => x.nombre === categoria)
  if (!c) throw new Error(`falta ${categoria}`)
  return c.rubro_id
}

// RF-19: 409 stock_cambio muestra el stock nuevo, no reintenta solo y la clave del segundo intento es otra.
test('stock: 409 stock_cambio relee el stock y no reintenta solo', async ({ page }) => {
  await cajaLista(page)
  await ficha(page, normal.id)
  await page.getByTestId('stock-ajustar').click()
  const modal = page.getByTestId('ajustar-stock-modal')
  await modal.getByTestId('ajustar-stock-nuevo').fill('50')
  const claves: string[] = []
  await page.route('**/api/productos/*/stock/ajuste', async (r) => {
    const cuerpo = r.request().postDataJSON() as { clave_solicitud: string }
    claves.push(cuerpo.clave_solicitud)
    if (claves.length === 1) {
      // Alguien vende mientras tanto y el backend avisa.
      await r.fulfill({ status: 409, json: { error: { codigo: 'stock_cambio', mensaje: 'El stock cambió mientras lo editabas. Revisalo y probá de nuevo.' } } })
    } else {
      await r.continue()
    }
  })
  await modal.getByTestId('ajustar-stock-confirmar').click()
  await expect(modal.getByTestId('ajustar-stock-aviso')).toContainText('El stock cambió')
  // La relectura del stock llega después del aviso: con ella ya pasó el momento de un reintento automático.
  await expect(modal.getByTestId('ajustar-stock-actual')).toContainText('9')
  expect(claves).toHaveLength(1)
  await modal.getByTestId('ajustar-stock-confirmar').click()
  await expect(modal).toHaveCount(0)
  expect(claves).toHaveLength(2)
  expect(claves[1]).not.toBe(claves[0])
  await page.unroute('**/api/productos/*/stock/ajuste')
  expect((await leerProducto(page, normal.id)).stock_milesimas).toBe(50_000)
})

// RF-22, RN-17: capital parado del mapa: «—» sin dato y «≈» si el costo es estimado.
test('stock: el mapa muestra «—» y «≈» en Capital parado', async ({ page }) => {
  await cajaLista(page)
  const base = JSON.parse(readFileSync('src/lib/fixtures/mapaProductos.json', 'utf8')) as { productos: Array<Record<string, unknown>> }
  const inmov = base.productos.filter((p) => p.categoria === 'INMOVILIZADO')
  const mapa = {
    ...base,
    productos: [
      ...base.productos.filter((p) => p.categoria !== 'INMOVILIZADO'),
      { ...inmov[0], producto_id: 9001, nombre: 'Capital real', capital_parado_centavos: 1_250_050, capital_estimado: false },
      { ...inmov[0], producto_id: 9002, nombre: 'Capital estimado', capital_parado_centavos: 300_000, capital_estimado: true },
      { ...inmov[0], producto_id: 9003, nombre: 'Capital sin dato', capital_parado_centavos: null, capital_estimado: false },
    ],
  }
  await page.route('**/api/informes/mapa-productos*', (r) => r.fulfill({ json: mapa }))
  // Lienzo 00f4: el mapa es la pestaña «Mapa de productos» de Informes (#/informes/mapa), aparte de «Ganancia».
  await page.goto('#/informes/mapa')
  const m = page.getByRole('region', { name: 'Rentabilidad' })
  await expect(m).toBeVisible()
  await m.getByTestId('mapa-grupo-ESTRELLA').click()
  await expect(m.getByTestId('mapa-celda-capital')).toHaveCount(0)
  await m.getByTestId('mapa-grupo-INMOVILIZADO').click()
  const fila = (n: string): Locator => m.getByTestId('mapa-fila').filter({ hasText: n })
  await expect(m.getByText('Capital parado', { exact: true })).toBeVisible()
  await expect(fila('Capital real').getByTestId('mapa-celda-capital')).toHaveText('$12.500,50')
  await expect(fila('Capital estimado').getByTestId('mapa-celda-capital')).toHaveText(/^≈\s*\$3\.000/)
  await expect(fila('Capital sin dato').getByTestId('mapa-celda-capital')).toHaveText('—')
  await page.unroute('**/api/informes/mapa-productos*')
})

// RF-19, RN-21, HU-14, CP-94 (T-NUE-137, propuesta 0133): «Ver por qué cambió el stock de un producto».
test('stock: Movimientos muestra cómo se llegó al número, y el ajuste queda en Auditoría', async ({ page }) => {
  await cajaLista(page)
  const yerba = await crearNormal(page, nombreAzar('Yerba Movimientos'), true)
  const ini = await page.request.post(`/api/productos/${yerba.id}/stock/inicial`, con({ cantidad_milesimas: 20_000 }))
  expect(ini.ok(), await ini.text()).toBe(true)
  const prov = await page.request.post('/api/proveedores', con({ nombre: nombreAzar('Distribuidora Sur'), cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(prov.status(), await prov.text()).toBe(201)
  const { id: provId, nombre: provNombre } = (await prov.json()) as { id: number; nombre: string }
  const compra = await page.request.post(
    '/api/compras',
    con({
      clave_solicitud: randomUUID(), proveedor_id: provId, fecha: '2026-01-05', numero_comprobante: '0001-48', aceptar_numero_repetido: false,
      lineas: [{ producto_id: yerba.id, modo: 'UNIDAD', cantidad_milesimas: 12_000, costo_unitario_centavos: 50_000 }],
    }),
  )
  expect(compra.status(), await compra.text()).toBe(201)
  await vender(page, yerba.codigo!)

  // El ajuste se hace en la ficha y «Movimientos» está al lado.
  await ficha(page, yerba.id)
  await page.getByTestId('stock-ajustar').click()
  const modal = page.getByTestId('ajustar-stock-modal')
  await modal.getByTestId('ajustar-stock-nuevo').fill('28')
  await modal.getByTestId('ajustar-stock-confirmar').click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('stock-valor')).toHaveText('28')
  await page.getByTestId('stock-movimientos').click()

  const pantalla = page.getByTestId('movimientos-stock')
  await expect(pantalla.getByRole('heading')).toHaveText(`${yerba.nombre} · movimientos de stock`)
  await expect(pantalla.getByTestId('movimientos-stock-ahora')).toHaveText('Hay ahora 28 u.')
  await expect(pantalla).toContainText('Se anota solo lo que pasa con el control de stock prendido.')
  const filas = pantalla.getByTestId('movimiento-fila')
  const celdas = async (i: number): Promise<string[]> => (await filas.nth(i).getByRole('cell').allInnerTexts()).slice(1, 4).map((t) => t.trim())
  await expect(filas).toHaveCount(4)
  expect(await celdas(0)).toEqual(['Ajuste: «Conteo»', `${MENOS}3 u.`, '28 u.'])
  expect((await celdas(1))[0]).toMatch(/^Venta, ticket \d+$/)
  expect((await celdas(1)).slice(1)).toEqual([`${MENOS}1 u.`, '31 u.'])
  expect(await celdas(2)).toEqual([`Compra 0001-48, ${provNombre}`, '+12 u.', '32 u.'])
  expect(await celdas(3)).toEqual(['Stock inicial', '+20 u.', '20 u.'])

  // «Sin las ventas» saca solo la venta.
  await pantalla.getByTestId('movimientos-filtro-sin-ventas').click()
  await expect(filas).toHaveCount(3)
  await expect(pantalla).not.toContainText('Venta, ticket')
  expect((await celdas(1)).slice(1)).toEqual(['+12 u.', '32 u.'])

  // RN-15: una lectura acá se ignora con sonido de error y no saca de la pantalla.
  const tonos = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  await expect(pantalla).toBeVisible()

  await pantalla.getByTestId('movimientos-volver').click()
  await expect(page.getByTestId('stock-valor')).toHaveText('28')

  await page.goto('/#/informes/control/auditoria')
  const enAuditoria = page.getByTestId('auditoria-tabla').getByRole('row').filter({ hasText: yerba.nombre }).filter({ hasText: 'Stock ajustado' })
  await expect(enAuditoria).toHaveCount(1)
  await expect(enAuditoria).toContainText('31 u. → 28 u. · «Conteo»')
})

// RF-19 (T-NUE-137): de a 50 con «Ver más», un pesable en kilos y el producto sin movimientos.
test('stock: Movimientos de a 50, en kilos y vacío', async ({ page }) => {
  await cajaLista(page)
  const queso = await crearPesable(page, nombreAzar('Queso Movimientos'))
  await page.goto(`/#/productos/${queso.id}/movimientos`)
  const pantalla = page.getByTestId('movimientos-stock')
  await expect(pantalla.getByTestId('movimientos-vacio')).toHaveText('Todavía no hay movimientos.')
  for (let i = 1; i <= 52; i++) await ajustarPorApi(page, queso.id, i * 350)
  await page.reload()
  const filas = pantalla.getByTestId('movimiento-fila')
  await expect(filas).toHaveCount(50)
  await expect(filas.first()).toContainText('+0,350 kg')
  await expect(filas.first()).toContainText('18,200 kg')
  await pantalla.getByTestId('movimientos-ver-mas').click()
  await expect(filas).toHaveCount(52)
  await expect(pantalla.getByTestId('movimientos-ver-mas')).toHaveCount(0)

  // En la ficha, «Movimientos» no le quita lugar al número: «18,200» se lee entero también en una pantalla angosta.
  await pantalla.getByTestId('movimientos-volver').click()
  const valor = page.getByTestId('stock-valor')
  await expect(valor).toHaveText('18,200')
  for (const width of [1024, 1280, 1366, 1920]) {
    await page.setViewportSize({ width, height: 768 })
    await expect(page.getByTestId('stock-movimientos')).toBeVisible()
    await expect.poll(() => valor.evaluate((e) => e.scrollWidth - e.clientWidth), { message: `a ${width} px` }).toBe(0)
  }
})

// RN-21: el Cajero ve el stock pero no la casilla ni «Ajustar stock» (ni en Categorías).
test('stock: el Cajero no ve casilla ni «Ajustar stock»', async ({ page }) => {
  await cajaLista(page)
  const nombre = `CajeroStock${unico()}`.replace(/\d/g, (d) => 'abcdefghij'[Number(d)])
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario
  const dueno = await idDueno(page)
  try {
    const o = await page.request.post('/api/operador', con({ usuario_id: cajero.id, pin: PIN_CAJERO }))
    expect(o.status(), await o.text()).toBe(200)
    await page.goto(`/#/productos/${normal.id}`)
    await page.reload()
    await expect(page.getByRole('heading', { name: normal.nombre })).toBeVisible()
    await expect(page.getByTestId('fila-stock')).toBeVisible()
    await expect(page.getByTestId('stock-valor')).toBeVisible()
    await expect(page.getByTestId('stock-cambiar')).toBeDisabled()
    await expect(page.getByTestId('stock-ajustar')).toBeDisabled()
    // Auditoría E-2: en la pantalla de 1366×768 la ficha del Cajero entra sin desplazarse (los botones apagados no se
    // muestran); en la de 1920×1080 se ven apagados, como en la lámina «Vista del cajero».
    const ficha = page.locator('div.\\@container.overflow-y-auto')
    await page.setViewportSize({ width: 1366, height: 768 })
    await expect(page.getByTestId('stock-valor')).toBeVisible()
    await expect(page.getByTestId('stock-ajustar')).toBeHidden()
    await expect(page.getByTestId('agregar-codigo')).toBeHidden()
    await expect.poll(() => ficha.evaluate((e) => e.scrollHeight - e.clientHeight)).toBe(0)
    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect(page.getByTestId('stock-ajustar')).toBeVisible()
    await expect(page.getByTestId('stock-ajustar')).toBeDisabled()
    await expect(page.getByTestId('agregar-codigo')).toBeVisible()
    await expect.poll(() => ficha.evaluate((e) => e.scrollHeight - e.clientHeight)).toBe(0)
    // Los movimientos son solo del Dueño: sin botón, y por la dirección cae en la ficha.
    await expect(page.getByTestId('stock-movimientos')).toHaveCount(0)
    await page.goto(`/#/productos/${normal.id}/movimientos`)
    await expect(page.getByTestId('fila-stock')).toBeVisible()
    await expect(page.getByTestId('movimientos-stock')).toHaveCount(0)
    expect((await page.request.get(`/api/productos/${normal.id}/stock/movimientos`)).status()).toBe(403)
    await page.goto('/#/productos/categorias')
    await expect(page.getByTestId('cat-controlar')).toHaveCount(0)
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})

// RN-05: con el control global apagado no se ve nada de stock (ficha, categorías, búsqueda, mapa).
test('stock: con el control global apagado no hay nada de stock visible', async ({ page }) => {
  await cajaLista(page)
  await globalPorApi(page, false)
  expect(await estadoGlobal(page)).toBe(false)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)

  const panel = await buscar(page, normal.nombre)
  await expect(panel.getByTestId('boton-stock')).toHaveCount(0)
  await page.keyboard.press('Alt+s')
  await expect(panel.getByTestId('insignia-stock')).toHaveCount(0)
  await cerrarBusqueda(page)

  await page.goto(`/#/productos/${normal.id}`)
  await expect(page.getByRole('heading', { name: normal.nombre })).toBeVisible()
  await expect(page.getByTestId('fila-stock')).toHaveCount(0)
  await page.goto(`/#/productos/categorias/${await rubroDe(page, 'General')}`)
  await expect(page.getByTestId('rubro-panel')).toBeVisible()
  await expect(page.getByTestId('categoria-fila').first()).toBeVisible()
  await expect(page.getByTestId('cat-stock')).toHaveCount(0)
  await expect(page.getByTestId('cat-controlar')).toHaveCount(0)
  await expect(page.getByRole('columnheader', { name: 'Controla stock', exact: true })).toHaveCount(0)

  const base = JSON.parse(readFileSync('src/lib/fixtures/mapaProductos.json', 'utf8')) as { productos: Array<Record<string, unknown>> }
  const mapa = { ...base, productos: base.productos.map((p) => (p.categoria === 'INMOVILIZADO' ? { ...p, capital_parado_centavos: 100_000 } : p)) }
  await page.route('**/api/informes/mapa-productos*', (r) => r.fulfill({ json: mapa }))
  await page.goto('/#/')
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  // Lienzo 00f4: el mapa es la pestaña «Mapa de productos» de Informes (#/informes/mapa), aparte de «Ganancia».
  await page.goto('#/informes/mapa')
  const m = page.getByRole('region', { name: 'Rentabilidad' })
  await m.getByTestId('mapa-grupo-INMOVILIZADO').click()
  await expect(m.getByTestId('mapa-fila').first()).toBeVisible()
  await expect(m.getByText('Capital parado', { exact: true })).toHaveCount(0)
  await page.unroute('**/api/informes/mapa-productos*')
})
