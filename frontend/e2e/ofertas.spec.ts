// T-PC5-01 tandas 1 y 2 (pantalla de Ofertas del Dueño): lista, ficha y simulador. HU-11 @PC-5 (RF-14, RF-85, RN-25,
// CP-58, CP-60, RN-21, RN-15). Dibujos Almacén: Ofertas, OfertasBajoPiso, OfertasVacia, OfertasError, OfertaCantidad,
// OfertaCruzada, OfertaBajoPiso, OfertaPin, OfertaPrecioAlerta, OfertaSolapada, OfertaTerminar, OfertaTerminada,
// OfertaConVentas. Plan: docs/tareas/T-PC5-01/02-plan.md «Plan de pantalla» + «Cambios de la Parada 1 (v2)».
//
// Contrato de pantalla (data-testid del plan): nueva-oferta, ofertas-aviso-piso, ofertas-aviso-ver, filtro-ofertas-<chip>
// (todas|activas|borradores|terminadas|bajo-piso), tabla-ofertas, oferta-fila (data-id, data-estado), oferta-margen,
// oferta-marca (data-marca = bajo-piso | costo-estimado), oferta-estado, oferta-abrir, ofertas-vacia, ofertas-error;
// ficha: oferta-titulo, oferta-tipo-<TIPO>, oferta-cantidad-minima, oferta-precio, oferta-descuento-pesos,
// oferta-descuento-pct, oferta-margen-minimo, oferta-desde, oferta-hasta, oferta-producto (data-rol, data-producto-id),
// buscar-producto-oferta, buscar-producto-complemento, oferta-resultado-busqueda, oferta-nota, oferta-error,
// oferta-ok, oferta-volver, oferta-guardar-borrador, oferta-guardar-activar, oferta-guardar, oferta-terminar,
// oferta-terminar-confirmar; simulador: sim-margen (data-bajo-piso), sim-margen-pct, sim-seguro, sim-bajo-piso (caja roja
// del 409), oferta-pin, oferta-pin-error. Las ofertas se arman por API con el Dueño; los productos son propios de cada prueba
// (sufijo SUF) para no chocar con AD-4 (sin solapes) ni con otras specs, y cada prueba termina las ofertas que creó.
import { expect, test, type Page, type Route } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  irAGestion,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
  ventanaPin,
} from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

// --- Fechas en Buenos Aires (UTC−3 fijo) ---
function diaBA(offsetDias: number): string {
  const f = new Date(Date.now() + offsetDias * 86_400_000)
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(f)
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}

// --- Datos por API ---
interface ProductoOf {
  id: number
  nombre: string
  ean: string
}
let contador = 0
/** EAN-13 válido a partir de los 12 primeros dígitos. */
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}
/** Producto NORMAL propio con precio y costo explícitos y un EAN único. */
async function producto(page: Page, nombre: string, precio: number, costo: number): Promise<ProductoOf> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null,
      nombre: nom,
      marca: null,
      categoria_id: cat.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: costo,
      precio_venta_centavos: precio,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  contador += 1
  const ean = ean13(`7798${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect([201, 409], await c.text()).toContain(c.status())
  return { id, nombre: nom, ean }
}

interface OfertaAPI {
  id: number
  titulo: string
  estado: string
}
async function crearOferta(page: Page, cuerpo: Record<string, unknown>): Promise<OfertaAPI> {
  const r = await page.request.post('/api/ofertas', con({ vigencia_desde: instante(-1, false), vigencia_hasta: instante(30, true), ...cuerpo }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: OfertaAPI }).oferta
}
async function listarOfertas(page: Page): Promise<Array<OfertaAPI & Record<string, unknown>>> {
  const r = await page.request.get('/api/ofertas')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { ofertas: Array<OfertaAPI & Record<string, unknown>> }).ofertas
}
async function terminar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
}
/** Termina todas las ofertas ACTIVA con ese título (limpieza de una prueba). */
async function terminarPorTitulo(page: Page, titulo: string): Promise<void> {
  for (const o of await listarOfertas(page)) if (o.titulo === titulo && o.estado === 'ACTIVA') await terminar(page, o.id)
}
async function proveedor(page: Page): Promise<number> {
  const r = await page.request.post('/api/proveedores', con({ nombre: `Proveedor Ofertas ${SUF}-${contador++}`, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}
/** RF-65: una compra deja el costo del producto en `costo` (CP-60). */
async function subirCosto(page: Page, productoId: number, costo: number): Promise<void> {
  const prov = await proveedor(page)
  const r = await page.request.post(
    '/api/compras',
    con({
      clave_solicitud: `ofertas-${SUF}-${Date.now()}-${productoId}`,
      proveedor_id: prov,
      fecha: diaBA(0),
      numero_comprobante: null,
      aceptar_numero_repetido: false,
      lineas: [{ producto_id: productoId, modo: 'UNIDAD', cantidad_milesimas: 10_000, costo_unitario_centavos: costo }],
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
}

// --- UI ---
async function irALista(page: Page): Promise<void> {
  await irAGestion(page, 'Ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}
async function abrirNueva(page: Page): Promise<void> {
  await irALista(page)
  await page.getByTestId('nueva-oferta').click()
  await expect(page).toHaveURL(/#\/ofertas\/nueva$/)
}
/** Cuerpo completo de GET /resultado sin ventas (la ficha valida la forma; un cuerpo incompleto la deja bloqueada). */
const RESULTADO_SIN_VENTAS = (id: number): unknown => {
  const t = { monto_centavos: 0, costo_centavos: 0, ganancia_centavos: 0, comision_centavos: 0, neta_centavos: 0, ganancia_tipo: 'real', comision_tipo: 'ninguna' }
  return {
    oferta_id: id, titulo: 'x', tipo: 'PRECIO', estado: 'ACTIVA', vigencia_desde: '2026-12-01T03:00:00.000Z', vigencia_hasta: '2026-12-31T02:59:59.999Z',
    final: false, avisos_mostrados: 0, avisos_aceptados: 0, ventas_asociadas: 0, margen_minimo_pb: 1500, oferta: t,
    conjunto: { ...t, margen_requerido_centavos: 0, cumple_piso: true }, avisos_comision: [],
  }
}
async function irAFicha(page: Page, id: number): Promise<void> {
  await page.goto(`/#/ofertas/${id}`)
  await expect(page.getByTestId('oferta-titulo')).toBeVisible()
}
/** Elige un producto con el buscador de la ficha (con un solo resultado se elige solo). */
async function elegirProducto(page: Page, rol: string, p: ProductoOf): Promise<void> {
  await page.getByTestId(rol === 'COMPLEMENTO' ? 'buscar-producto-complemento' : 'buscar-producto-oferta').fill(p.nombre)
  const fila = page.locator(`[data-testid="oferta-producto"][data-producto-id="${p.id}"]`)
  await expect(async () => {
    const res = page.getByTestId('oferta-resultado-busqueda').first()
    if (await res.isVisible()) await res.click()
    await expect(fila).toBeVisible({ timeout: 1000 })
  }).toPass()
}
async function llenarFechas(page: Page, desde = -1, hasta = 30): Promise<void> {
  await page.getByTestId('oferta-desde').fill(diaBA(desde))
  await page.getByTestId('oferta-hasta').fill(diaBA(hasta))
}
async function conteoPosts(page: Page, patron: RegExp): Promise<{ n: () => number }> {
  let n = 0
  await page.route(patron, async (ruta: Route) => {
    if (ruta.request().method() === 'POST' && !ruta.request().url().endsWith('/simular')) n += 1
    await ruta.fallback()
  })
  return { n: () => n }
}

// --- Lista (tanda 1): datos del dibujo con fechas relativas a hoy ---
function ofertaJSON(p: { id: number; titulo: string; tipo: string; estado?: string; desde: number; hasta: number; pb: number; estimado?: boolean; vigente: boolean }) {
  return {
    id: p.id,
    titulo: p.titulo,
    tipo: p.tipo,
    estado: p.estado ?? 'ACTIVA',
    origen: 'MANUAL',
    asistente_paso_id: null,
    precio_centavos: 110_000,
    cantidad_minima: null,
    descuento_centavos: null,
    descuento_pb: null,
    margen_minimo_pb: 1500,
    vigencia_desde: instante(p.desde, false),
    vigencia_hasta: instante(p.hasta, true),
    vigente: p.vigente,
    items: [],
    evaluacion: {
      precio_normal_centavos: 120_000,
      precio_oferta_centavos: 110_000,
      descuento_centavos: 10_000,
      costo_total_centavos: 80_000,
      costo_estimado: p.estimado ?? false,
      margen_centavos: 30_000,
      margen_pb: p.pb,
      margen_sin_oferta_centavos: 40_000,
      margen_requerido_centavos: 12_000,
      cumple_piso: p.id !== 3,
      descuento_maximo_seguro_centavos: 10_000,
      ventas_extra_cada_100: 33,
      no_alcanza: false,
    },
    created_at: '2026-12-01T12:00:00.000Z',
    updated_at: '2026-12-01T12:00:00.000Z',
  }
}
const SIETE = [
  ofertaJSON({ id: 1, titulo: '2 Yogures Tregar 900ml a $3.500', tipo: 'CANTIDAD', desde: -6, hasta: 3, pb: 2060, vigente: true }),
  ofertaJSON({ id: 2, titulo: 'Hamburguesa + pan: 100 g de cheddar con $300 menos', tipo: 'CRUZADA', desde: -5, hasta: 14, pb: 1734, vigente: true }),
  ofertaJSON({ id: 3, titulo: 'Fideos Matarazzo 500 g a $1.100', tipo: 'PRECIO', desde: -16, hasta: 7, pb: 1000, vigente: true }),
  ofertaJSON({ id: 4, titulo: 'Combo mate: yerba + azúcar a $5.500', tipo: 'COMBO', desde: 2, hasta: 4, pb: 1820, estimado: true, vigente: false }),
  ofertaJSON({ id: 5, titulo: 'Coca-Cola 2,25 L a $1.350', tipo: 'PRECIO', estado: 'BORRADOR', desde: 3, hasta: 10, pb: 1640, vigente: false }),
  ofertaJSON({ id: 6, titulo: '3 Alfajores Jorgito a $2.000', tipo: 'CANTIDAD', desde: -16, hasta: -10, pb: 2100, vigente: false }),
  ofertaJSON({ id: 7, titulo: 'Combo merienda: galletitas + leche a $2.400', tipo: 'COMBO', estado: 'FINALIZADA', desde: -27, hasta: -17, pb: 2000, estimado: true, vigente: false }),
]
const ALERTA_FIDEOS = { alertas: [{ oferta_id: 3, titulo: SIETE[2].titulo, evaluacion: { ...SIETE[2].evaluacion, cumple_piso: false } }] }

async function simularLista(page: Page, ofertas: unknown[], alertas: unknown = { alertas: [] }): Promise<void> {
  await page.route(/\/api\/ofertas(\?.*)?$/, (r) => (r.request().method() === 'GET' ? r.fulfill({ json: { ofertas } }) : r.fallback()))
  await page.route(/\/api\/ofertas\/alertas$/, (r) => r.fulfill({ json: alertas }))
}

/** La fila de una oferta: el id va en el título (lámina P-Ofertas). */
const filaDe = (page: Page, id: number) => page.getByTestId('oferta-fila').filter({ has: page.locator(`[data-id="${id}"]`) })

// HU-11 @PC-5, CP-60, RN-25 (lámina P-Ofertas): tarjetas que filtran, marcas y estados con ícono y palabra.
test('ofertas: HU-11 CP-60 la lista muestra las tarjetas, las marcas y los 7 estados', async ({ page }) => {
  await simularLista(page, SIETE, ALERTA_FIDEOS)
  await abrirEmparejada(page)
  await irALista(page)

  await expect(page.getByTestId('resumen-bajo-piso')).toContainText('revisala')
  await expect(page.getByTestId('oferta-fila')).toHaveCount(7)
  // Orden del backend.
  await expect(page.getByTestId('oferta-fila').locator('[data-testid="oferta-estado"]')).toHaveText([
    'Vence en 3 días',
    'Vigente',
    'Bajo tu margen',
    new RegExp(`^Empieza el \\d{2}/\\d{2}$`),
    'Borrador',
    'Vencida',
    'Terminada',
  ])
  await expect(filaDe(page, 1).getByTestId('oferta-margen')).toHaveText('20,6 %')
  await expect(filaDe(page, 2).getByTestId('oferta-margen')).toHaveText('17,34 %')
  await expect(filaDe(page, 3).getByTestId('oferta-margen')).toHaveText('10 %')
  // Marcas: «Bajo tu margen» gana sobre «costo estimado»; los fideos están en alertas.
  await expect(filaDe(page, 3).getByTestId('oferta-marca')).toHaveAttribute('data-marca', 'bajo-piso')
  await expect(filaDe(page, 4).getByTestId('oferta-marca')).toHaveAttribute('data-marca', 'costo-estimado')
  await expect(filaDe(page, 4).getByTestId('oferta-marca')).toContainText('costo estimado')
  await expect(filaDe(page, 1).getByTestId('oferta-marca')).toHaveCount(0)
  await expect(filaDe(page, 1).getByTestId('oferta-abrir')).toHaveAttribute('href', /#\/ofertas\/1$/)
  await expect(filaDe(page, 7).getByTestId('oferta-abrir')).toHaveAttribute('href', /#\/ofertas\/7$/)
  await test.info().attach('Ofertas', { body: await page.screenshot(), contentType: 'image/png' })

  // La tarjeta «Bajo tu margen» deja solo los fideos.
  await page.getByTestId('resumen-bajo-piso').click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(1)
  await expect(filaDe(page, 3)).toBeVisible()
  await test.info().attach('OfertasBajoPiso', { body: await page.screenshot(), contentType: 'image/png' })

  // «Terminadas» incluye la vencida y la finalizada; «Vigentes» incluye la que empieza pronto.
  await page.getByTestId('filtro-ofertas-terminadas').click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(2)
  // La tarjeta «Vigentes» filtra (la píldora se sacó, propuesta 0161).
  await page.getByTestId('resumen-activas').click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(4)
  await page.getByTestId('filtro-ofertas-borradores').click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(1)
})

// CP-60 (diferencia 4 del plan): sin alertas la tarjeta queda en cero; un filtro sin filas lo dice.
test('ofertas: sin alertas la tarjeta de margen queda en cero; un filtro vacío lo dice', async ({ page }) => {
  await simularLista(page, SIETE.slice(0, 2))
  await abrirEmparejada(page)
  await irALista(page)
  await expect(page.getByTestId('oferta-fila')).toHaveCount(2)
  await expect(page.getByTestId('resumen-bajo-piso')).toContainText('0')
  await expect(page.getByTestId('resumen-bajo-piso')).not.toContainText('revisala')
  await page.getByTestId('filtro-ofertas-borradores').click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(0)
  await expect(page.getByText('Ninguna oferta en este filtro.')).toBeVisible()
})

// HU-11 (dibujos OfertasVacia y OfertasError, 3.9 y 3.10): vacía y error con «Reintentar».
test('ofertas: HU-11 la lista vacía y el error de carga con «Reintentar»', async ({ page }) => {
  let falla = true
  await page.route(/\/api\/ofertas\/alertas$/, (r) => r.fulfill({ json: { alertas: [] } }))
  await page.route(/\/api\/ofertas(\?.*)?$/, (r) => {
    if (r.request().method() !== 'GET') return r.fallback()
    return falla ? r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'x' } } }) : r.fulfill({ json: { ofertas: SIETE.slice(0, 2) } })
  })
  await abrirEmparejada(page)
  await irALista(page)
  await expect(page.getByTestId('ofertas-error')).toContainText('No se pudieron leer las ofertas.')
  await expect(page.getByTestId('tabla-ofertas')).toHaveCount(0)
  await test.info().attach('OfertasError', { body: await page.screenshot(), contentType: 'image/png' })
  falla = false
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByTestId('oferta-fila')).toHaveCount(2)
  await expect(page.getByTestId('ofertas-error')).toHaveCount(0)

  await page.unroute(/\/api\/ofertas(\?.*)?$/)
  await page.route(/\/api\/ofertas(\?.*)?$/, (r) => (r.request().method() === 'GET' ? r.fulfill({ json: { ofertas: [] } }) : r.fallback()))
  await page.reload()
  await expect(page.getByTestId('ofertas-vacia')).toContainText('Todavía no armaste ninguna oferta.')
  await test.info().attach('OfertasVacia', { body: await page.screenshot(), contentType: 'image/png' })
})

// --- Cajero (RN-21, AD-12) ---
interface Cajero {
  id: number
  nombre: string
}
async function crearCajero(page: Page): Promise<Cajero> {
  const nombre = `CajeroOf${SUF}${Math.floor(Math.random() * 1e4)}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number; nombre: string } }
  return { id: usuario.id, nombre: usuario.nombre }
}
async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}
async function restaurarDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  await operarComo(page, lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
  await page.request.post('/api/operador/salir', con({}))
}

// RN-21, AD-12 (T-NUE-161): en «Ofertas» el Cajero ve solo Sorteos; las rutas de ofertas lo devuelven a la caja y nunca
// pide /api/ofertas, /simular ni /resultado.
test('ofertas: RN-21 AD-12 el Cajero solo ve Sorteos en Ofertas y no pide la API de ofertas', async ({ page }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  try {
    await operarComo(page, cajero.id, PIN_CAJERO)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)

    const pedidos: string[] = []
    page.on('request', (r) => {
      if (/^\/api\/ofertas(\/|$)/.test(new URL(r.url()).pathname)) pedidos.push(`${r.method()} ${r.url()}`)
    })

    await expect(page.getByTestId('nav-gestion-productos')).toBeVisible()
    await expect(page.getByTestId('nav-gestion-ofertas')).toBeVisible()
    await page.goto('/#/productos')
    await expect(page.getByTestId('nav-gestion-productos')).toBeVisible()
    await expect(page.getByTestId('nav-gestion-ofertas')).toBeVisible()
    await expect(page.getByTestId('contador-nav-ofertas')).toHaveCount(0)

    const ausentes = ['ofertas-pestana', 'ofertas-combos', 'nueva-oferta', 'oferta-titulo', 'tabla-ofertas']
    await page.goto('/#/ofertas')
    await expect(page.getByTestId('sorteos-pestana')).toBeVisible()
    for (const t of ausentes) await expect(page.getByTestId(t)).toHaveCount(0)

    for (const ruta of ['#/ofertas/nueva', '#/ofertas/1']) {
      await page.goto(`/${ruta}`)
      await expect(tituloCaja(page)).toBeVisible()
      for (const t of ausentes) await expect(page.getByTestId(t)).toHaveCount(0)
    }
    expect(pedidos, 'el Cajero no pide la API de ofertas (alertas, lista, simular ni resultado)').toEqual([])
  } finally {
    await restaurarDueno(page)
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})

// --- Ficha (tanda 2), backend real ---

// HU-11 @PC-5 «La oferta se aplica en caja» (CP-26, RF-14, RF-85 b) — dibujo OfertaCantidad: «2 Yogures Tregar 900ml a $3.500»
// con el buscador, el simulador en vivo ($600, 20,6 %, precio mínimo seguro $3.335 con costo $1.450 c/u) y «Guardar y activar».
test('ofertas: HU-11 CP-26 alta de «2 Yogures a $3.500» con el simulador y «Guardar y activar»', async ({ page }) => {
  await abrirEmparejada(page)
  const yogur = await producto(page, 'Yogur Tregar 900ml', 210_000, 145_000)
  const titulo = `2 Yogures Tregar 900ml a $3.500 ${SUF}`
  await abrirNueva(page)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await page.getByTestId('oferta-tipo-CANTIDAD').click()
  await page.getByTestId('oferta-cantidad-minima').fill('2')
  await page.getByTestId('oferta-precio').fill('3500')
  await elegirProducto(page, 'ITEM', yogur)
  await llenarFechas(page)

  await expect(page.getByTestId('sim-margen')).toContainText('$600')
  await expect(page.getByTestId('sim-margen')).toHaveAttribute('data-bajo-piso', 'false')
  await expect(page.getByTestId('oferta-margen')).toHaveValue(/^20,/)
  await test.info().attach('OfertaCantidad', { body: await page.screenshot(), contentType: 'image/png' })

  try {
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toContainText('Guardado')
    await expect(page).toHaveURL(/#\/ofertas\/\d+$/)
    const guardada = (await listarOfertas(page)).find((o) => o.titulo === titulo) as Record<string, unknown> | undefined
    expect(guardada).toMatchObject({ estado: 'ACTIVA', tipo: 'CANTIDAD', cantidad_minima: 2, precio_centavos: 350_000 })
    expect((guardada!.items as Array<{ cantidad_milesimas: number; producto_id: number }>)[0]).toMatchObject({ producto_id: yogur.id, cantidad_milesimas: 1000 })

    await page.getByTestId('oferta-cerrar').click()
    const fila = page.locator('[data-testid="oferta-fila"]', { hasText: titulo })
    await expect(fila.getByTestId('oferta-estado')).toHaveText('Vigente')
  } finally {
    await terminarPorTitulo(page, titulo)
  }
})

// Al tomar el foco con el teclado el precio queda elegido: lo que se escribe reemplaza, no se pega al anterior.
test('ofertas: al volver al precio con Tab, lo escrito reemplaza al importe', async ({ page }) => {
  await abrirEmparejada(page)
  await abrirNueva(page)
  await page.getByTestId('oferta-tipo-PRECIO').click()
  const precio = page.getByTestId('oferta-precio')
  await precio.fill('6900')
  await page.getByTestId('oferta-titulo').click()
  await expect(precio).toHaveValue('6.900')
  await precio.focus()
  await page.keyboard.type('3200')
  await expect(precio).toHaveValue('3200')
})

// AD-1 (candado en vuelo): un doble clic en guardar manda un solo POST.
test('ofertas: AD-1 doble clic en «Guardar borrador» manda un solo POST y crea una sola oferta', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Galletitas Doble Clic', 100_000, 50_000)
  const titulo = `Borrador doble clic ${SUF}`
  await abrirNueva(page)
  const posts = await conteoPosts(page, /\/api\/ofertas$/)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await page.getByTestId('oferta-tipo-PRECIO').click()
  await page.getByTestId('oferta-precio').fill('900')
  await elegirProducto(page, 'ITEM', p)
  await llenarFechas(page)
  await page.getByTestId('oferta-guardar-borrador').dblclick()
  await expect(page.getByTestId('oferta-ok')).toBeVisible()
  expect(posts.n()).toBe(1)
  expect((await listarOfertas(page)).filter((o) => o.titulo === titulo)).toHaveLength(1)
})

// AD-1, F-045: tras perder la respuesta de un alta (sin_conexion), el reintento lleva la misma clave de solicitud: si el
// borrador quedó creado, vuelve ese y no se duplica.
test('ofertas: AD-1 si se pierde la respuesta de un alta, el reintento no duplica la oferta', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Galletitas Respuesta Perdida', 100_000, 50_000)
  const titulo = `Alta sin respuesta ${SUF}`
  await abrirNueva(page)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await page.getByTestId('oferta-tipo-PRECIO').click()
  await page.getByTestId('oferta-precio').fill('900')
  await elegirProducto(page, 'ITEM', p)
  await llenarFechas(page)

  let perdida = false
  await page.route(/\/api\/ofertas$/, async (ruta) => {
    if (ruta.request().method() !== 'POST' || perdida) return ruta.fallback()
    perdida = true
    await ruta.fetch() // el backend la guarda
    await ruta.abort() // y la respuesta no llega
  })
  await page.getByTestId('oferta-guardar-borrador').click()
  await expect(page.getByRole('alert').first()).toBeVisible()
  expect((await listarOfertas(page)).filter((o) => o.titulo === titulo)).toHaveLength(1)

  await page.getByTestId('oferta-guardar-borrador').click()
  await expect(page.getByTestId('oferta-ok')).toBeVisible()
  expect((await listarOfertas(page)).filter((o) => o.titulo === titulo), 'no se duplicó').toHaveLength(1)
})

// F-045, RF-14: entre los dos intentos cambió el precio y el botón. Se corrige y se activa la que ya se había creado.
test('ofertas: F-045 con la respuesta perdida y otro precio, el reintento corrige la oferta ya creada', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Galletitas Otro Precio', 100_000, 50_000)
  const titulo = `Alta corregida ${SUF}`
  await abrirNueva(page)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await page.getByTestId('oferta-tipo-PRECIO').click()
  await page.getByTestId('oferta-precio').fill('900')
  await elegirProducto(page, 'ITEM', p)
  await llenarFechas(page)

  let perdida = false
  await page.route(/\/api\/ofertas$/, async (ruta) => {
    if (ruta.request().method() !== 'POST' || perdida) return ruta.fallback()
    perdida = true
    await ruta.fetch()
    await ruta.abort()
  })
  await page.getByTestId('oferta-guardar-borrador').click()
  await expect(page.getByRole('alert').first()).toBeVisible()

  await page.getByTestId('oferta-precio').fill('850')
  await page.getByTestId('oferta-guardar-activar').click()
  await expect(page.getByTestId('oferta-ok')).toBeVisible()
  const suyas = (await listarOfertas(page)).filter((o) => o.titulo === titulo)
  await terminarPorTitulo(page, titulo)
  expect(suyas).toHaveLength(1)
  expect(suyas[0]).toMatchObject({ estado: 'ACTIVA', precio_centavos: 85_000 })
})

// «No se guarda una oferta por debajo del piso» (HU-11 @PC-5, CP-58, RN-25, RN-21, AD-4, AD-10) — lámina P-Oferta-bajo-margen: cruzada hamburguesa + pan con $500 (máximo seguro $420).
test('ofertas: HU-11 CP-58 no se guarda bajo el piso; el PIN del Dueño fuerza; $420 guarda sin PIN', async ({ page }) => {
  await abrirEmparejada(page)
  const hamburguesa = await producto(page, 'Hamburguesa Piso', 170_000, 120_000)
  const pan = await producto(page, 'Pan Piso', 102_000, 80_000)
  const titulo = `Hamburguesa + pan con $500 ${SUF}`
  const titulo420 = `Hamburguesa + pan con $420 ${SUF}`
  await abrirNueva(page)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await page.getByTestId('oferta-tipo-CRUZADA').click()
  await elegirProducto(page, 'DISPARADOR', hamburguesa)
  await elegirProducto(page, 'COMPLEMENTO', pan)
  await page.getByTestId('oferta-descuento-pesos').fill('500')
  await llenarFechas(page)

  // El margen queda marcado (el descuento máximo seguro lo dice el 409).
  await expect(page.getByTestId('sim-margen')).toHaveAttribute('data-bajo-piso', 'true')
  await test.info().attach('OfertaCruzada', { body: await page.screenshot(), contentType: 'image/png' })

  try {
    await page.getByTestId('oferta-guardar-activar').click()
    const caja = page.getByTestId('sim-bajo-piso')
    await expect(caja).toContainText('La oferta queda por debajo del margen mínimo')
    await expect(caja).toContainText('El descuento máximo seguro es $420.')
    // AD-10: el importe es el que dice el 409 del backend.
    const enMensaje = /seguro es (\$[\d.,]+)\./.exec((await caja.textContent()) ?? '')?.[1]
    expect(enMensaje).toBe('$420')
    expect((await listarOfertas(page)).some((o) => o.titulo === titulo), 'no se guardó').toBe(false)
    await test.info().attach('OfertaBajoPiso', { body: await page.screenshot(), contentType: 'image/png' })

    // AD-4: cualquier edición borra el mensaje del backend.
    await page.getByTestId('oferta-descuento-pesos').fill('510')
    await expect(page.getByTestId('sim-bajo-piso')).not.toContainText('El descuento máximo seguro')
    await page.getByTestId('oferta-descuento-pesos').fill('500')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('sim-bajo-piso')).toContainText('El descuento máximo seguro')

    // Un PIN malo deja el error al lado del campo; con el PIN se guarda.
    const campo = page.getByTestId('oferta-pin')
    await campo.fill(PIN_MALO)
    await campo.press('Enter')
    await expect(page.getByTestId('oferta-pin-error')).toContainText('PIN incorrecto.')
    expect((await listarOfertas(page)).some((o) => o.titulo === titulo)).toBe(false)
    await campo.fill(PIN_E2E)
    await campo.press('Enter')
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    const guardada = (await listarOfertas(page)).find((o) => o.titulo === titulo)
    expect(guardada, 'se guardó con el PIN del Dueño').toMatchObject({ estado: 'ACTIVA', descuento_centavos: 50_000 })
    await terminarPorTitulo(page, titulo) // libera los productos (AD-4, sin solapes)

    // Otra con $420 (el máximo seguro) se guarda sin PIN.
    await abrirNuevaDesdeFicha(page)
    await page.getByTestId('oferta-titulo').fill(titulo420)
    await page.getByTestId('oferta-tipo-CRUZADA').click()
    await elegirProducto(page, 'DISPARADOR', hamburguesa)
    await elegirProducto(page, 'COMPLEMENTO', pan)
    await page.getByTestId('oferta-descuento-pesos').fill('420')
    await llenarFechas(page)
    await expect(page.getByTestId('sim-margen')).toHaveAttribute('data-bajo-piso', 'false')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    await expect(page.getByTestId('oferta-pin')).toHaveCount(0)
    expect((await listarOfertas(page)).find((o) => o.titulo === titulo420)).toMatchObject({ estado: 'ACTIVA' })
  } finally {
    await terminarPorTitulo(page, titulo)
    await terminarPorTitulo(page, titulo420)
  }
})

async function abrirNuevaDesdeFicha(page: Page): Promise<void> {
  await page.getByTestId('oferta-cerrar').click()
  await expect(page.getByTestId('nueva-oferta')).toBeVisible()
  await page.getByTestId('nueva-oferta').click()
  await expect(page).toHaveURL(/#\/ofertas\/nueva$/)
}

// AD-5 (H4): «Guardar y activar» de un borrador: si el PUT pasa y /activar falla, la ficha dice «Se guardó como borrador; no se
// activó.» y el reintento hace solo /activar (no repite el PUT).
test('ofertas: AD-5 si /activar falla tras guardar el borrador, avisa y el reintento no repite el PUT', async ({ page }) => {
  await abrirEmparejada(page)
  const a = await producto(page, 'Alfajor Activar', 100_000, 50_000)
  const b = await producto(page, 'Leche Activar', 100_000, 50_000)
  const titulo = `Borrador a activar ${SUF}`
  const oferta = await crearOferta(page, {
    titulo,
    tipo: 'CRUZADA',
    estado: 'BORRADOR',
    descuento_centavos: 10_000,
    items: [
      { producto_id: a.id, cantidad_milesimas: 1000, rol: 'DISPARADOR' },
      { producto_id: b.id, cantidad_milesimas: 1000, rol: 'COMPLEMENTO' },
    ],
  })
  let puts = 0
  let activar = 0
  await page.route(new RegExp(`/api/ofertas/${oferta.id}$`), (r) => {
    if (r.request().method() === 'PUT') puts += 1
    return r.fallback()
  })
  await page.route(new RegExp(`/api/ofertas/${oferta.id}/activar$`), (r) => {
    activar += 1
    if (activar === 1) return r.fulfill({ status: 409, json: { error: { codigo: 'oferta_solapada', mensaje: 'Algo ya está en otra oferta en esas fechas. Terminala o cambiá las fechas.' } } })
    return r.fallback()
  })
  try {
    await irAFicha(page, oferta.id)
    await page.getByTestId('oferta-titulo').fill(`${titulo} editado`)
    await page.getByTestId('oferta-guardar-activar').click()
    const error = page.getByTestId('oferta-error')
    await expect(error).toContainText('Se guardó como borrador; no se activó.')
    await expect(error).toContainText('Terminala o cambiá las fechas.')
    expect(puts).toBe(1)
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    expect(puts, 'el reintento no repite el PUT').toBe(1)
    expect(activar).toBe(2)
    expect((await listarOfertas(page)).find((o) => o.id === oferta.id)).toMatchObject({ estado: 'ACTIVA', titulo: `${titulo} editado` })
  } finally {
    await terminar(page, oferta.id)
  }
})

// Lámina P-Oferta (ADR 0098): dos ofertas del mismo producto se guardan igual y la ficha avisa con cuál se pisa.
test('ofertas: AD-4 una oferta con el mismo producto y fechas superpuestas se guarda y avisa que se pisa', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Fideos Solape', 100_000, 50_000)
  const tituloA = `Fideos a $900 ${SUF}`
  const tituloB = `Fideos a $950 ${SUF}`
  const a = await crearOferta(page, { titulo: tituloA, tipo: 'PRECIO', precio_centavos: 90_000, items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  try {
    await abrirNueva(page)
    await page.getByTestId('oferta-titulo').fill(tituloB)
    await page.getByTestId('oferta-tipo-PRECIO').click()
    await page.getByTestId('oferta-precio').fill('950')
    await elegirProducto(page, 'ITEM', p)
    await llenarFechas(page, 0, 10)
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    await expect(page.getByTestId('oferta-se-pisa')).toContainText(`Se pisa con «${tituloA}»`)
    expect((await listarOfertas(page)).some((o) => o.titulo === tituloB)).toBe(true)
    await test.info().attach('OfertaSolapada', { body: await page.screenshot(), contentType: 'image/png' })
  } finally {
    await terminarPorTitulo(page, tituloB)
    await terminar(page, a.id)
  }
})

// HU-11 (dibujos OfertaTerminar y OfertaTerminada), AD-6: «Terminar oferta» pide confirmación sin PIN; el foco inicial va a «Cancelar»;
// después todo queda apagado y solo queda «Volver a la lista».
test('ofertas: HU-11 AD-6 terminar pide confirmación con el foco en «Cancelar» y deja la ficha en solo lectura', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Arroz Terminar', 100_000, 50_000)
  const titulo = `Arroz a $900 ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'PRECIO', precio_centavos: 90_000, items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  try {
    await irAFicha(page, o.id)
    await expect(page.getByTestId('oferta-guardar')).toBeVisible()
    await page.getByTestId('oferta-terminar').click()
    const modal = page.getByRole('dialog', { name: '¿Terminar la oferta?' })
    await expect(modal).toBeVisible()
    await expect(modal).toContainText('No se puede deshacer.')
    await expect(modal.getByRole('button', { name: 'Volver' })).toBeFocused()
    await test.info().attach('OfertaTerminar', { body: await page.screenshot(), contentType: 'image/png' })
    await modal.getByRole('button', { name: 'Volver' }).click()
    await expect(modal).toHaveCount(0)
    expect((await listarOfertas(page)).find((x) => x.id === o.id)?.estado).toBe('ACTIVA')

    await page.getByTestId('oferta-terminar').click()
    await expect(ventanaPin(page)).toHaveCount(0) // sin PIN
    await page.getByTestId('oferta-terminar-confirmar').click()
    await expect(page.getByTestId('oferta-nota')).toHaveText('Esta oferta ya terminó: se puede ver, no cambiar.')
    await expect(page.getByTestId('oferta-titulo')).toBeDisabled()
    await expect(page.getByTestId('oferta-precio')).toBeDisabled()
    await expect(page.getByTestId('oferta-hasta')).toBeDisabled()
    await expect(page.getByTestId('oferta-guardar')).toHaveCount(0)
    await expect(page.getByTestId('oferta-terminar')).toHaveCount(0)
    await expect(page.getByTestId('oferta-guardar-borrador')).toHaveCount(0)
    await expect(page.getByText('Terminada').first()).toBeVisible()
    await test.info().attach('OfertaTerminada', { body: await page.screenshot(), contentType: 'image/png' })
    expect((await listarOfertas(page)).find((x) => x.id === o.id)?.estado).toBe('FINALIZADA')
  } finally {
    await terminar(page, o.id)
  }
})

// AD-5, H2, O3 (dibujo OfertaConVentas), backend real: después de una venta con la oferta solo cambian el título y el fin.
test('ofertas: AD-5 O3 con ventas solo se editan el título y el fin (venta real por API)', async ({ page }) => {
  await abrirEmparejada(page)
  const yogur = await producto(page, 'Yogur Con Ventas', 190_000, 110_000)
  const titulo = `2 Yogures con ventas ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'CANTIDAD', cantidad_minima: 2, precio_centavos: 350_000, items: [{ producto_id: yogur.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  try {
    for (let i = 0; i < 2; i++) {
      const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: yogur.ean, origen: 'lector', multiplicador: 1 }))
      expect(e.status(), await e.text()).toBe(200)
    }
    const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 350_000, efectivo_recibido_centavos: 350_000 }] }))
    expect(c.status(), await c.text()).toBe(200)

    await irAFicha(page, o.id)
    await expect(page.getByTestId('oferta-nota')).toHaveText('Esta oferta ya tuvo ventas. Solo se puede cambiar el título y la fecha de fin.')
    await expect(page.getByTestId('oferta-titulo')).toBeEnabled()
    await expect(page.getByTestId('oferta-hasta')).toBeEnabled()
    await expect(page.getByTestId('oferta-precio')).toBeDisabled()
    await expect(page.getByTestId('oferta-cantidad-minima')).toBeDisabled()
    await expect(page.getByTestId('oferta-desde')).toBeDisabled()
    await test.info().attach('OfertaConVentas', { body: await page.screenshot(), contentType: 'image/png' })

    await page.getByTestId('oferta-titulo').fill(`${titulo} (renovada)`)
    await page.getByTestId('oferta-guardar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    expect((await listarOfertas(page)).find((x) => x.id === o.id)).toMatchObject({ titulo: `${titulo} (renovada)`, precio_centavos: 350_000, cantidad_minima: 2 })
  } finally {
    await terminar(page, o.id)
  }
})

// AD-5, H2: con /resultado en 0 el PUT puede dar 409 oferta_con_ventas: el mensaje va tal cual y la ficha pasa al modo «con ventas».
// (Con page.route porque la condición de carrera no se arma con el backend real; la cobertura real está en la prueba anterior y en
// TestDevolucion_ConAjusteDeOferta.)
test('ofertas: AD-5 un 409 oferta_con_ventas va tal cual y la ficha pasa al modo «con ventas»', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Harina Con Ventas', 100_000, 50_000)
  const titulo = `Harina a $900 ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'PRECIO', precio_centavos: 90_000, items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  const MSG = 'Esa oferta ya tuvo ventas: solo se puede cambiar el título y el fin.'
  await page.route(new RegExp(`/api/ofertas/${o.id}/resultado$`), (r) => r.fulfill({ json: RESULTADO_SIN_VENTAS(o.id) }))
  await page.route(new RegExp(`/api/ofertas/${o.id}$`), (r) =>
    r.request().method() === 'PUT' ? r.fulfill({ status: 409, json: { error: { codigo: 'oferta_con_ventas', mensaje: MSG } } }) : r.fallback(),
  )
  try {
    await irAFicha(page, o.id)
    await expect(page.getByTestId('oferta-nota')).toHaveCount(0)
    await page.getByTestId('oferta-precio').fill('880')
    await page.getByTestId('oferta-guardar').click()
    await expect(page.getByTestId('oferta-error')).toHaveText(MSG)
    await expect(page.getByTestId('oferta-nota')).toHaveText('Esta oferta ya tuvo ventas. Solo se puede cambiar el título y la fecha de fin.')
    await expect(page.getByTestId('oferta-precio')).toBeDisabled()
  } finally {
    await terminar(page, o.id)
  }
})

// CP-60, RN-25 (dibujo OfertaPrecioAlerta), O3 backend real: sube el costo por una compra (RF-65); la oferta sigue vigente y
// aparecen el aviso, el contador, el filtro y la tarjeta ámbar del simulador.
test('ofertas: CP-60 una compra que sube el costo deja la oferta vigente y la marca bajo el piso', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Fideos Alerta', 110_000, 60_000)
  const titulo = `Fideos a $1.000 ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'PRECIO', precio_centavos: 100_000, items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  try {
    await subirCosto(page, p.id, 95_000) // piso 15 % sobre costo: 1.092,50 > $1.000
    await irALista(page)
    await expect(page.getByTestId('resumen-bajo-piso')).toContainText('revisala')
    const fila = filaDe(page, o.id)
    await expect(fila.getByTestId('oferta-marca')).toHaveAttribute('data-marca', 'bajo-piso')
    await expect(fila.getByTestId('oferta-estado')).toHaveText('Bajo tu margen')
    await page.getByTestId('resumen-bajo-piso').click()
    await expect(fila).toBeVisible()
    await fila.getByTestId('oferta-abrir').click()
    await expect(page.getByTestId('res-vacio')).toBeVisible()
    await expect(page.getByTestId('sim-margen')).toHaveAttribute('data-bajo-piso', 'true')
    await test.info().attach('OfertaPrecioAlerta', { body: await page.screenshot(), contentType: 'image/png' })
    expect((await listarOfertas(page)).find((x) => x.id === o.id)).toMatchObject({ estado: 'ACTIVA', vigente: true })
  } finally {
    await terminar(page, o.id)
  }
})

// RN-15, AD-6: con el foco en el buscador la lectura llena su campo y elige el producto; en cualquier otro campo se deshace con
// sonido de error y el Enter nunca envía; con «¿Terminar la oferta?» abierto no confirma nada.
test('ofertas: RN-15 AD-6 el lector solo llena el buscador de productos; en otro campo o en el modal de terminar se ignora', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const p = await producto(page, 'Gaseosa Lector', 100_000, 50_000)
  const q = await producto(page, 'Jugo Lector', 100_000, 50_000)
  const titulo = `Jugo a $900 ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'PRECIO', precio_centavos: 90_000, items: [{ producto_id: q.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  try {
    await abrirNueva(page)
    const posts = await conteoPosts(page, /\/api\/ofertas(\/.*)?$/)
    // 1) con el buscador enfocado, la lectura llena el campo y elige el producto (un solo resultado).
    await page.getByTestId('oferta-tipo-PRECIO').click()
    await page.getByTestId('buscar-producto-oferta').click()
    await escanearConLector(page, p.ean)
    await expect(page.locator(`[data-testid="oferta-producto"][data-producto-id="${p.id}"]`)).toBeVisible()

    // 2) otro campo (precio): se deshace, suena el error y no se envía nada.
    const antes = await tonosError(page)
    await page.getByTestId('oferta-precio').fill('900')
    await page.getByTestId('oferta-precio').focus()
    await escanearConLector(page, p.ean)
    await expect(page.getByTestId('oferta-precio')).toHaveValue('900')
    expect(await tonosError(page)).toBe(antes + 2) // un tono de error = 2 osciladores
    expect(posts.n(), 'el Enter de la ráfaga no envía el formulario').toBe(0)

    // 2b) con el foco en el título: la ráfaga + Enter deja el valor intacto y no manda ningún pedido.
    await page.getByTestId('oferta-titulo').fill('Título intacto')
    await page.getByTestId('oferta-titulo').focus()
    await escanearConLector(page, p.ean)
    await expect(page.getByTestId('oferta-titulo')).toHaveValue('Título intacto')
    expect(posts.n(), 'la ráfaga en el título no envía nada').toBe(0)

    // 3) con «¿Terminar la oferta?» abierto: nada cambia y no se manda /finalizar.
    // (Se recarga: la ficha quedó con cambios sin guardar y salir de ella preguntaría.)
    await page.reload()
    await irAFicha(page, o.id)
    await page.getByTestId('oferta-terminar').click()
    const modal = page.getByRole('dialog', { name: '¿Terminar la oferta?' })
    await expect(modal.getByRole('button', { name: 'Volver' })).toBeFocused()
    const antes2 = await tonosError(page)
    await escanearConLector(page, q.ean)
    await expect(modal).toBeVisible()
    expect(await tonosError(page)).toBe(antes2 + 2)
    expect(posts.n(), 'sin pedidos con la ráfaga').toBe(0)
    expect((await listarOfertas(page)).find((x) => x.id === o.id)?.estado).toBe('ACTIVA')
  } finally {
    await terminar(page, o.id)
  }
})

// U-095, U-072: en «Oferta nueva» el foco arranca en Título; al guardar incompleta salen todos los errores juntos, cada uno en
// su campo, sin pedido al backend. Con ese primer foco y el título vacío, la lectura sigue yendo al producto (RN-15).
test('ofertas: oferta nueva con foco en Título, errores juntos y lectura al producto', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Yerba Errores', 100_000, 50_000)
  await abrirNueva(page)
  const titulo = page.getByTestId('oferta-titulo')
  await expect(titulo).toBeFocused()
  await escanearConLector(page, p.ean)
  await expect(page.locator(`[data-testid="oferta-producto"][data-producto-id="${p.id}"]`)).toBeVisible()
  await expect(titulo).toHaveValue('')

  const posts = await conteoPosts(page, /\/api\/ofertas$/)
  await page.getByTestId('oferta-guardar-borrador').click()
  await expect(titulo).toBeFocused()
  for (const texto of ['Poné un título.', 'Poné el precio.', 'Poné hasta cuándo.']) {
    await expect(page.getByRole('alert').filter({ hasText: texto })).toBeVisible()
  }
  await expect(page.getByTestId('oferta-error')).toHaveCount(0)
  expect(posts.n()).toBe(0)
})

// U-066: en el buscador de la oferta la flecha recorre los resultados y Enter elige el marcado.
test('ofertas: U-066 flecha y Enter eligen en el buscador de productos', async ({ page }) => {
  await abrirEmparejada(page)
  await producto(page, 'Teclas Buscador A', 100_000, 50_000)
  const b = await producto(page, 'Teclas Buscador B', 100_000, 50_000)
  await abrirNueva(page)
  const campo = page.getByTestId('buscar-producto-oferta')
  await campo.fill('Teclas Buscador')
  const resultados = page.getByTestId('oferta-resultado-busqueda')
  await expect(resultados.filter({ hasText: b.nombre })).toBeVisible()
  await expect(resultados.first()).toHaveAttribute('aria-current', 'true')
  await campo.press('ArrowDown')
  await expect(resultados.nth(1)).toHaveAttribute('aria-current', 'true')
  const nombre = (await resultados.nth(1).textContent())!.trim()
  await campo.press('Enter')
  await expect(page.getByTestId('oferta-producto')).toContainText(nombre)
})

// U-132: una oferta que pierde plata no se activa sin preguntar.
test('ofertas: U-132 activar un precio que pierde plata pregunta antes, con el importe', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Pierde Plata', 100_000, 60_000)
  const titulo = `Pierde plata ${SUF}`
  await abrirNueva(page)
  await page.getByTestId('oferta-titulo').fill(titulo)
  await elegirProducto(page, 'ITEM', p)
  await page.getByTestId('oferta-precio').fill('555,38')
  await llenarFechas(page)
  try {
    await page.getByTestId('oferta-guardar-activar').click()
    const pregunta = page.getByTestId('oferta-perdida')
    await expect(pregunta).toContainText('Con este precio perdés $44,62 por unidad.')
    await page.getByTestId('oferta-perdida-volver').click()
    await expect(pregunta).toHaveCount(0)
    expect((await listarOfertas(page)).some((o) => o.titulo === titulo), 'no se guardó').toBe(false)
    await page.getByTestId('oferta-guardar-activar').click()
    await page.getByTestId('oferta-perdida-confirmar').click()
    // Sigue como siempre: queda bajo el margen mínimo y lo dice.
    await expect(page.getByTestId('sim-bajo-piso').or(page.getByTestId('oferta-ok')).first()).toBeVisible()
  } finally {
    await terminarPorTitulo(page, titulo)
  }
})

// U-010: una oferta nueva sin nada escrito no dice «Sin guardar».
test('ofertas: la nueva avisa «Sin guardar» recién cuando se escribe algo', async ({ page }) => {
  await abrirEmparejada(page)
  await abrirNueva(page)
  await expect(page.getByTestId('oferta-titulo')).toBeVisible()
  await expect(page.getByTestId('oferta-sin-guardar')).toHaveCount(0)
  await page.getByTestId('oferta-titulo').fill('Prueba sin guardar')
  await expect(page.getByTestId('oferta-sin-guardar')).toContainText('Sin guardar')
})
