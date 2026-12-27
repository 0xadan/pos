// T-PC5-06 tanda 3: «Rentabilidad» en «Caja y cierres» › «Otros» (RF-22, RN-26, HU-12 @PC-5, CP-66, CP-67, RN-15, ADR 0028).
// Fija, en ModalRentabilidad: role="dialog" "Rentabilidad"; item de menú `menu-item-rentabilidad` (solo Dueño);
// `rent-vista-{producto|rubro}`; `rent-periodo` (lista; «Otro rango» abre #rent-desde / #rent-hasta),
// `rent-error` (renglón de fecha); `rent-tarjeta-{neta|vendido|margen|comisiones}-cifra`; `rent-fila` con `rent-celda-*`
// (CeldaImporte: `<span aria-label="estimada">≈ </span>`); `rent-avisos`, `rent-aviso`, `rent-cargar-comisiones`;
// `rent-otras-comisiones`; `rent-vacio`; `rent-error-reintentar` (error de carga); `mapa-dias-{30|60}`, `mapa-grupo-<G>`,
// `mapa-fila` (data-producto-id), `mapa-vacio`. Backend real con POS_MP=falso; los estados del dibujo, con page.route.
import { mkdirSync, readFileSync } from 'node:fs'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirCuenta,
  elegirMedio,
  elegirOtroRango,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  MS_HUMANO,
  TITULO_COBRO,
  LABEL_RECIBIDO,
  tonosError,
} from './ayudas'
import { crearCuentaMedios, guardarFlagsMedios, limpiarMedios } from './ayudas-medios'
import { OSC_POR_SONIDO } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const hoy = (): string => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
const unico = (): string => `${Date.now()}${Math.floor(Math.random() * 100)}`

const fixture = <T,>(nombre: string): T => JSON.parse(readFileSync(`src/lib/fixtures/${nombre}.json`, 'utf8')) as T

interface InformeFix {
  productos: unknown[]
  rubros: unknown[]
  avisos: unknown[]
  comisiones_aparte: object
  totales: object
}
interface MapaFix {
  productos: Array<{ categoria: string }>
  avisos?: unknown[]
}

/** EAN-13 con dígito verificador a partir de 12 dígitos. */
function ean13(base12: string): string {
  let s = 0
  for (let i = 0; i < 12; i++) s += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return base12 + String((10 - (s % 10)) % 10)
}

interface ProductoCreado {
  id: number
  codigo: string
  nombre: string
}
/** Producto NORMAL con costo y precio dados (centavos) y un código propio. */
async function crearProducto(page: Page, nombre: string, precio: number, costo: number): Promise<ProductoCreado> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: costo, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  const codigo = ean13(`779${unico().padStart(9, '0').slice(-9)}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, codigo, nombre }
}

async function cargarComision(page: Page, cuenta: number, pb: number): Promise<void> {
  const r = await page.request.post(`/api/cuentas-cobro/${cuenta}/comisiones`, con({ medio: 'QR', cuotas: null, comision_pb: pb, vigente_desde: null, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
}

interface FilaApi {
  producto_id: number | null
  ganancia_tipo: string
  comision_tipo: string
  neta_centavos: number
  ganancia_centavos: number
}
async function filaApi(page: Page, id: number, desde: string, hasta: string): Promise<FilaApi | undefined> {
  const r = await page.request.get(`/api/informes/rentabilidad?desde=${desde}&hasta=${hasta}`)
  expect(r.status(), await r.text()).toBe(200)
  return ((await r.json()) as { productos: FilaApi[] }).productos.find((p) => p.producto_id === id)
}

async function prepararCaja(page: Page, flags: Record<string, unknown> = { mp_integracion_enabled: false }): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlagsMedios(page, flags)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
}

const dialogoCobro = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

/** Escanea el producto y cobra: en efectivo con «recibido» exacto o por QR con la cuenta Manual indicada. */
async function vender(page: Page, codigo: string, medio: { efectivo: true } | { qr: number }): Promise<void> {
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, codigo)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  await expect(dialogoCobro(page)).toBeVisible()
  if ('qr' in medio) {
    await elegirMedio(page, 'QR')
    await elegirCuenta(dialogoCobro(page).getByTestId('cobro-qr'), medio.qr)
  } else {
    await elegirMedio(page, 'EFECTIVO')
    const total = (await page.getByTestId('ticket-total').innerText()).replace(/[^\d,]/g, '').replace(',', '.')
    await dialogoCobro(page).getByLabel(LABEL_RECIBIDO).fill(String(Number(total)))
  }
  const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
  await dialogoCobro(page).getByTestId('boton-confirmar-cobro').click()
  expect((await resp).status()).toBe(200)
  await expect(dialogoCobro(page)).toHaveCount(0)
}

async function abrirRentabilidad(page: Page): Promise<Locator> {
  await page.goto('#/informes/rentabilidad')
  const m = page.getByRole('region', { name: 'Rentabilidad' })
  await expect(m).toBeVisible()
  return m
}

// Lienzo 00f4: el mapa es su propia pestaña de Informes («Mapa de productos»), no una vista del modal de ganancia.
async function abrirMapa(page: Page): Promise<Locator> {
  await page.goto('#/informes/mapa')
  const m = page.getByRole('region', { name: 'Rentabilidad' })
  await expect(m).toBeVisible()
  return m
}

const esRent = (url: string): boolean => new URL(url).pathname === '/api/informes/rentabilidad'
const esMapa = (url: string): boolean => new URL(url).pathname === '/api/informes/mapa-productos'

// Estado compartido de HU-12 / CP-67 (los dos tests corren en orden).
let cuentaId = 0
let yerba: ProductoCreado
const NOMBRE_CUENTA = `Almacén MP ${unico()}`

test('HU-12 @PC-5 «descuenta la comisión» RF-22 RN-26 CP-66: Yerba a $10.000 por QR con 0,99 % da ganancia real, comisión estimada y neta $2.901', async ({ page }) => {
  test.setTimeout(120_000)
  await prepararCaja(page)
  cuentaId = await crearCuentaMedios(page, { nombre: NOMBRE_CUENTA, medio: 'QR' })
  await cargarComision(page, cuentaId, 99)
  yerba = await crearProducto(page, `Yerba 1kg ${unico()}`, 1_000_000, 700_000)
  await page.reload()
  await esperarConectada(page)
  await vender(page, yerba.codigo, { qr: cuentaId })

  // La costo real sale del producto: la primera aserción es sobre lo que devuelve el backend.
  const api = await filaApi(page, yerba.id, hoy(), hoy())
  expect(api?.ganancia_tipo).toBe('real')
  expect(api?.comision_tipo).toBe('estimada')

  // Se abre desde «Caja y cierres» y arranca en «Este mes»: se verifica el rango pedido, no la píldora (condición 17).
  const primera = page.waitForRequest((r) => esRent(r.url()))
  const modal = await abrirRentabilidad(page)
  expect(new URL((await primera).url()).searchParams.get('desde')).toBe(`${hoy().slice(0, 8)}01`)
  // «Hoy» con un clic (ADR 0028).
  if (!hoy().endsWith('-01')) {
    const hoyReq = page.waitForRequest((r) => esRent(r.url()) && new URL(r.url()).searchParams.get('desde') === hoy())
    await modal.getByTestId('rent-periodo').selectOption('hoy')
    await hoyReq
  } else await modal.getByTestId('rent-periodo').selectOption('hoy')
  const fila = modal.getByTestId('rent-fila').filter({ hasText: yerba.nombre })
  await expect(fila).toHaveCount(1)
  await expect(fila.getByTestId('rent-celda-costo')).toHaveText('$7.000')
  await expect(fila.getByTestId('rent-celda-costo').locator('[aria-label="estimada"]')).toHaveCount(0)
  await expect(fila.getByTestId('rent-celda-comision')).toHaveText('≈ $99')
  await expect(fila.getByTestId('rent-celda-comision').locator('[aria-label="estimada"]')).toHaveCount(1)
  await expect(fila.getByTestId('rent-celda-neta')).toHaveText('$2.901')
  await expect(modal.getByTestId('rent-leyenda-estimada')).toBeVisible()
})

test('CP-67 RN-26: una comisión nueva de 500 pb (vigente_desde null) no cambia la neta de la venta anterior', async ({ page }) => {
  test.setTimeout(90_000)
  await prepararCaja(page)
  await cargarComision(page, cuentaId, 500)
  const modal = await abrirRentabilidad(page)
  await modal.getByTestId('rent-periodo').selectOption('hoy')
  const fila = modal.getByTestId('rent-fila').filter({ hasText: yerba.nombre })
  await expect(fila.getByTestId('rent-celda-neta')).toHaveText('$2.901')
  await expect(fila.getByTestId('rent-celda-comision')).toHaveText('≈ $99')
  const api = await filaApi(page, yerba.id, hoy(), hoy())
  expect(api?.neta_centavos).toBe(290_100)
  await limpiarMedios(page, [cuentaId])
})

test('HU-12 @PC-5 «Mapa de productos» CP-67 RF-22: Fideos con costo mayor que el precio quedan solo en «A revisar»', async ({ page }) => {
  test.setTimeout(120_000)
  await prepararCaja(page)
  const fideos = await crearProducto(page, `Fideos ${unico()}`, 100_000, 200_000)
  await vender(page, fideos.codigo, { efectivo: true })
  const pedido30 = page.waitForRequest((r) => esMapa(r.url()))
  const modal = await abrirMapa(page)
  expect(new URL((await pedido30).url()).searchParams.get('dias')).toBe('30')

  const idsPorGrupo = new Map<string, string[]>()
  const textoPorGrupo = new Map<string, string>()
  // Un grupo vacío no tiene botón (U-016): se entra por «A revisar» (ahí están los fideos) y se cambia de grupo arriba.
  await modal.getByTestId('mapa-grupo-A_REVISAR').click()
  for (const g of ['ESTRELLA', 'GANCHO', 'INMOVILIZADO', 'A_REVISAR']) {
    await modal.getByTestId(`mapa-grupo-${g}`).click()
    await expect(modal.getByTestId(`mapa-grupo-${g}`)).toHaveAttribute('aria-pressed', 'true')
    const filas = modal.getByTestId('mapa-fila')
    const ids = await filas.evaluateAll((els) => els.map((e) => e.getAttribute('data-producto-id') ?? ''))
    idsPorGrupo.set(g, ids)
    textoPorGrupo.set(g, (await modal.getByTestId('mapa-tabla').textContent()) ?? '')
    if (g === 'A_REVISAR') {
      const f = modal.locator(`[data-testid="mapa-fila"][data-producto-id="${fideos.id}"]`)
      await expect(f).toHaveCount(1)
      await expect(f.getByTestId('mapa-celda-neta')).toHaveText('− $1.000')
      await expect(f.getByTestId('mapa-celda-margen')).toContainText('−')
    } else expect(ids, `grupo ${g}`).not.toContain(String(fideos.id))
  }
  const todos = [...idsPorGrupo.values()].flat().filter((x) => x !== '')
  expect(new Set(todos).size, 'cada producto en un solo grupo').toBe(todos.length)

  // Se vuelve a cargar: mismas tablas (determinista).
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  const otra = await abrirMapa(page)
  await otra.getByTestId('mapa-grupo-A_REVISAR').click()
  for (const [g, texto] of textoPorGrupo) {
    await otra.getByTestId(`mapa-grupo-${g}`).click()
    await expect.poll(() => otra.getByTestId('mapa-tabla').textContent()).toBe(texto)
  }
  // «60 días» pide dias=60.
  const pedido60 = page.waitForRequest((r) => esMapa(r.url()) && new URL(r.url()).searchParams.get('dias') === '60')
  await otra.getByTestId('mapa-dias-60').click()
  await pedido60
})

test('RentabilidadFecha RF-22 RN-26: «Otro rango» de más de un año muestra el error bajo la fila, con las fechas en rojo', async ({ page }) => {
  await prepararCaja(page)
  const modal = await abrirRentabilidad(page)
  await elegirOtroRango(modal, 'rent', '2025-10-01', '2026-12-12')
  await expect(modal.getByTestId('rent-error')).toContainText('Elegí un período de hasta un año.')
  await expect(modal.locator('#rent-desde')).toHaveAttribute('aria-invalid', 'true')
  await expect(modal.locator('#rent-hasta')).toHaveAttribute('aria-invalid', 'true')
  await expect(modal.locator('#rent-desde')).toHaveClass(/border-error/)
  for (const t of ['neta', 'vendido', 'margen', 'comisiones']) await expect(modal.getByTestId(`rent-tarjeta-${t}-cifra`)).toHaveText('—')
  await expect(modal.getByTestId('rent-fila')).toHaveCount(0)
})

test('RN-15 RF-22: el lector se ignora con tono de error, el ticket no cambia, el modal sigue y el período no se toca', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const modal = await abrirRentabilidad(page)
  await elegirOtroRango(modal, 'rent', '2026-12-01', hoy())
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (esRent(r.url())) pedidos.push(r.url())
  })
  const desde = modal.locator('#rent-desde')
  await desde.focus()
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA) // 13 caracteres: pasa LARGO_MINIMO_LECTURA (4)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  // El campo de fecha de Chromium dispara `change` con cada tecla de la ráfaga: esperamos a que termine (el último
  // pedido restaura el período y no quedan pedidos en vuelo) y recién ahí comprobamos el estado final.
  await expect.poll(() => pedidos.at(-1) ?? '').toContain(`desde=2026-12-01&hasta=${hoy()}`)
  let largo = -1
  await expect
    .poll(async () => {
      const estable = pedidos.length === largo
      largo = pedidos.length
      await page.waitForTimeout(300)
      return estable && pedidos.length === largo
    })
    .toBe(true)
  await expect(desde).toHaveValue('2026-12-01')
  await expect(modal.locator('#rent-hasta')).toHaveValue(hoy())
  await expect(modal.getByTestId('rent-error')).toHaveCount(0)
})

test('RN-15 ADR 0028: con el foco en «Cargar comisiones» la ráfaga no navega ni activa el botón', async ({ page }) => {
  await prepararCaja(page)
  const informe = fixture<InformeFix>('rentabilidad')
  await page.route('**/api/informes/rentabilidad*', (route) => route.fulfill({ json: informe }))
  const modal = await abrirRentabilidad(page)
  const boton = modal.getByTestId('rent-cargar-comisiones')
  await expect(boton).toBeVisible()
  await boton.focus()
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(modal).toBeVisible()
  expect(page.url()).not.toContain('#/configuracion')
})

test('ADR 0028 RN-26 Avisos: dos avisos, franja «Otras comisiones» y «Cargar comisiones» cierra el modal y va a Cuentas de cobro', async ({ page }) => {
  await prepararCaja(page)
  const informe = fixture<InformeFix>('rentabilidad')
  await page.route('**/api/informes/rentabilidad*', (route) => route.fulfill({ json: informe }))
  const modal = await abrirRentabilidad(page)
  await expect(modal.getByTestId('rent-fila')).toHaveCount(informe.productos.length)
  // U-013: varios avisos van en un solo renglón.
  await expect(modal.getByTestId('rent-aviso')).toHaveText('Hay pagos sin comisión en 2 cuentas (Almacén MP y Mercado Pago Local): se toman como cero.')
  await expect(modal.getByTestId('rent-otras-comisiones')).toBeVisible()
  await modal.getByTestId('rent-cargar-comisiones').click()
  await expect(modal).toHaveCount(0)
  await expect(page).toHaveURL(/#\/configuracion\/cuentas-de-cobro/)
})

test('ADR 0028 RentabilidadRubro: «Por rubro» con un clic muestra los rubros del fixture', async ({ page }) => {
  await prepararCaja(page)
  const informe = fixture<InformeFix>('rentabilidad')
  await page.route('**/api/informes/rentabilidad*', (route) => route.fulfill({ json: informe }))
  const modal = await abrirRentabilidad(page)
  await modal.getByTestId('rent-vista-rubro').click()
  await expect(modal.getByTestId('rent-fila')).toHaveCount(informe.rubros.length)
  await expect(modal.getByTestId('rent-celda-cantidad')).toHaveCount(0)
})

test('ADR 0028 RentabilidadVacia: sin ventas, mensaje vacío y neta en tono suave', async ({ page }) => {
  await prepararCaja(page)
  const informe = { ...fixture<InformeFix>('rentabilidad'), productos: [], rubros: [], avisos: [] }
  await page.route('**/api/informes/rentabilidad*', (route) => route.fulfill({ json: informe }))
  const modal = await abrirRentabilidad(page)
  await expect(modal.getByTestId('rent-vacio')).toBeVisible()
  await expect(modal.getByTestId('rent-leyenda-estimada')).toHaveCount(0)
})

test('ADR 0028 RentabilidadError: panel con «Reintentar» y un solo pedido nuevo', async ({ page }) => {
  await prepararCaja(page)
  const informe = fixture<InformeFix>('rentabilidad')
  let rotos = true
  let pedidos = 0
  await page.route('**/api/informes/rentabilidad*', (route) => {
    pedidos++
    return rotos ? route.fulfill({ status: 500, contentType: 'application/json', body: '{}' }) : route.fulfill({ json: informe })
  })
  const modal = await abrirRentabilidad(page)
  await expect(modal.getByTestId('rent-error')).toBeVisible()
  const antes = pedidos
  rotos = false
  await modal.getByTestId('rent-error-reintentar').click()
  await expect(modal.getByTestId('rent-fila')).toHaveCount(informe.productos.length)
  expect(pedidos - antes).toBe(1)
})

test('ADR 0028 MapaProductos: A revisar y grupo vacío con los datos del dibujo', async ({ page }) => {
  await prepararCaja(page)
  const mapa = fixture<MapaFix>('mapaProductos')
  await page.route('**/api/informes/mapa-productos*', (route) => route.fulfill({ json: mapa }))
  const modal = await abrirMapa(page)
  await modal.getByTestId('mapa-grupo-ESTRELLA').click()
  await expect(modal.getByTestId('mapa-grupo-ESTRELLA')).toHaveAttribute('aria-pressed', 'true')
  await expect(modal.getByTestId('mapa-fila')).toHaveCount(mapa.productos.filter((p) => p.categoria === 'ESTRELLA').length)
  await modal.getByTestId('mapa-grupo-A_REVISAR').click()
  await expect(modal.getByTestId('mapa-fila')).toHaveCount(mapa.productos.filter((p) => p.categoria === 'A_REVISAR').length)
  await page.unroute('**/api/informes/mapa-productos*')
  const sinEstrellas = { ...mapa, productos: mapa.productos.filter((p) => p.categoria !== 'ESTRELLA') }
  await page.route('**/api/informes/mapa-productos*', (route) => route.fulfill({ json: sinEstrellas }))
  await modal.getByTestId('mapa-dias-60').click()
  await modal.getByTestId('mapa-grupo-ESTRELLA').click()
  await expect(modal.getByTestId('mapa-vacio')).toBeVisible()
})

test('RN-21 RF-22: el Cajero no ve «Rentabilidad» en «Caja y cierres»', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/\d/g, 'x')}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario.id
  const dueno = ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios.find((u) => u.rol === 'DUENO')!.id
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajero, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    await esperarConectada(page)
    await page.getByRole('button', { name: 'Caja y turno' }).click()
    await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
    await expect(page.getByTestId('menu-item-rentabilidad')).toHaveCount(0)
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero}/baja`, con({ pin: PIN_E2E }))
  }
})

// Capturas para el comparador (solo con CAPTURAS_DIR=<carpeta>): 1366×768, nombres de los artboards.
test('capturas de Rentabilidad y Mapa de productos', async ({ page }) => {
  const carpeta = process.env.CAPTURAS_DIR
  test.skip(!carpeta, 'sin CAPTURAS_DIR')
  mkdirSync(carpeta!, { recursive: true })
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)
  const base = fixture<InformeFix>('rentabilidad')
  const mapa = fixture<MapaFix>('mapaProductos')
  let informe: InformeFix = base
  let rotoRent = false
  let mapaActual: MapaFix = mapa
  await page.route('**/api/informes/rentabilidad*', (route) =>
    rotoRent ? route.fulfill({ status: 500, contentType: 'application/json', body: '{}' }) : route.fulfill({ json: informe }),
  )
  await page.route('**/api/informes/mapa-productos*', (route) => route.fulfill({ json: mapaActual }))
  const foto = (n: string) => page.screenshot({ path: `${carpeta}/${n}.png` })
  const recargar = async (mapa = false): Promise<Locator> => {
    await page.keyboard.press('Escape')
    return mapa ? abrirMapa(page) : abrirRentabilidad(page)
  }

  informe = { ...base, avisos: [] }
  let modal = await abrirRentabilidad(page)
  await expect(modal.getByTestId('rent-fila').first()).toBeVisible()
  await foto('Rentabilidad')
  informe = base
  modal = await recargar()
  await expect(modal.getByTestId('rent-aviso').first()).toBeVisible()
  await foto('RentabilidadAvisos')
  informe = { ...base, avisos: [] }
  modal = await recargar()
  await modal.getByTestId('rent-vista-rubro').click()
  await expect(modal.getByTestId('rent-fila').first()).toBeVisible()
  await expect(modal.getByTestId('rent-aviso')).toHaveCount(0)
  await foto('RentabilidadRubro')
  // Vacía en «Hoy»: sin ventas, las cuatro tarjetas en $0.
  const ceros = { monto_centavos: 0, costo_centavos: 0, ganancia_centavos: 0, comision_centavos: 0, neta_centavos: 0 }
  informe = { ...base, productos: [], rubros: [], avisos: [], totales: ceros, comisiones_aparte: { cuenta_corriente_centavos: 0, cobros_recibidos_centavos: 0, ventas_sin_productos_centavos: 0 } }
  modal = await recargar()
  await modal.getByTestId('rent-periodo').selectOption('hoy')
  await expect(modal.getByTestId('rent-vacio')).toBeVisible()
  for (const t of ['neta', 'vendido', 'margen', 'comisiones']) await expect(modal.getByTestId(`rent-tarjeta-${t}-cifra`)).toHaveText('$0')
  await page.mouse.move(2, 2)
  await foto('RentabilidadVacia')
  rotoRent = true
  modal = await recargar()
  await expect(modal.getByTestId('rent-error')).toBeVisible()
  await foto('RentabilidadError')
  rotoRent = false
  await page.unroute('**/api/informes/rentabilidad*')
  modal = await recargar()
  await elegirOtroRango(modal, 'rent', '2025-10-01', '2026-12-12')
  await expect(modal.getByTestId('rent-error')).toBeVisible()
  await modal.locator('#rent-hasta').blur()
  await page.mouse.move(2, 2)
  await foto('RentabilidadFecha')

  modal = await recargar(true)
  await modal.getByTestId('mapa-grupo-ESTRELLA').click()
  await expect(modal.getByTestId('mapa-fila').first()).toBeVisible()
  await foto('MapaProductos')
  await modal.getByTestId('mapa-grupo-A_REVISAR').click()
  await foto('MapaProductosARevisar')
  mapaActual = { ...mapa, productos: mapa.productos.filter((p) => p.categoria !== 'ESTRELLA') }
  modal = await recargar(true)
  await expect(modal.getByTestId('mapa-grupo-ESTRELLA')).toHaveCount(0) // U-016: vacío, sin botón en el mapa.
  await modal.getByTestId('mapa-grupo-A_REVISAR').click()
  await modal.getByTestId('mapa-grupo-ESTRELLA').click()
  await expect(modal.getByTestId('mapa-vacio')).toBeVisible()
  await foto('MapaProductosGrupoVacio')
})
