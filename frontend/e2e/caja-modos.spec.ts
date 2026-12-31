// Caja II: modos de teclado y lector (T-PC1-11). RF-27 (tres modos con
// indicador siempre visible, mapa de config/atajos.json, ayuda H), RN-15
// (letras en Búsqueda no son comandos; destino de cada lectura del lector),
// RN-20 (una ráfaga viaja con origen 'lector'), RF-31 (sonido de error al
// ignorar una lectura), RNF-01 (< 300 ms desde el Enter), sección 11
// (indicador de modo) y la protección para códigos con letras (Parada 1).
// CP-25, CP-37 (completo: genérico, fondo fijo, ModalCobro real en selector/
// efectivo/fiado/PIN y ModalCancelarTicket F11), CP-38 y CP-01 con lector;
// @PC-1 HU-01 "Letras en modo Búsqueda no disparan comandos", "El lector no
// cambia el total durante el cobro", "Código inexistente" (segunda mitad) y
// "Multiplicador, genérico…". Plan T-PC1-11 / T-PC1-16.
// T-PC1-13 (RF-01, RF-30): CP-25 con resultados, panel de búsqueda sin el
// aviso provisorio y V habilitada en la ayuda H.
//
// Convención (e2e/ayudas.ts): lector = escanearConLector (5 ms por tecla +
// Enter); persona = teclearHumano (120 ms) o fill().
//
// Contrato de pantalla que asume la spec (CajaPC.svelte y componentes nuevos):
//   - IndicadorModo: data-testid="indicador-modo" con el texto exacto
//     "ESCANEO", "BÚSQUEDA" o "MODAL"; visible con y sin turno.
//   - Pie de la caja con el texto "H Ayuda".
//   - PanelBusqueda: data-testid="panel-busqueda", heading "Buscar artículo"
//     (A), "Buscar por nombre" (M) o "Buscar por código de referencia" (B),
//     campo con etiqueta "Buscar" (con foco al abrir). Desde T-PC1-13 ya no
//     muestra "Los resultados llegan en una próxima versión." sino las filas
//     data-testid="resultado-busqueda" (caja-busqueda.spec.ts).
//   - ModalAyuda: role="dialog" con nombre "Ayuda de teclas"; una fila por
//     acción del mapa con data-testid="ayuda-fila" y data-accion="<accion>",
//     que muestra la tecla, la descripción y la nota ("Próximamente" o
//     "Desde PC-x"); las eliminadas en data-testid="ayuda-eliminadas".
//   - AvisoLector: data-testid="aviso-lector" con el aviso de la lectura
//     ignorada ("Cerrá esta ventana antes de escanear.", "Terminá el cobro
//     antes de escanear", "Primero abrí el turno.").
//   - Tecla del mapa sin implementar: texto "Todavía no está disponible.".
//   - Lo ya existente: "Código" (campo), "ticket-item", "ticket-total",
//     diálogos "Abrir turno" (campo "Fondo fijo"), genérico (campo
//     "Importe") y "Crear producto ahora" (campos "Código" y "Nombre").
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PRODUCTO_REXONA,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  MS_HUMANO,
  teclearHumano,
  tituloCaja,
  tonosError, LABEL_RECIBIDO, TITULO_COBRO, elegirMedio, BOTON_CREAR_PRODUCTO, RE_CODIGO_INEXISTENTE,
  BOTON_CREAR_Y_AGREGAR, LABEL_FONDO_FIJO, LABEL_PRECIO, TITULO_ABRIR_TURNO, TITULO_AYUDA, TITULO_PRODUCTO_NUEVO,
  MOTIVOS_CANCELAR, TITULO_CANCELAR_TICKET, TITULO_CLIENTE,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
const AVISO_COBRO = 'Terminá el cobro antes de escanear'
const AVISO_SIN_TURNO = 'Primero abrí el turno.'
const TXT_NO_DISPONIBLE = 'Todavía no está disponible.'
const TXT_RESULTADOS = 'Los resultados llegan en una próxima versión.'
const EAN_NUEVO_1 = '7799999000071'
const EAN_NUEVO_2 = '7799999000064'
const EAN_NUEVO_3 = '7799999000056'
const TXT_ESPERA = 'Esperá un momento y volvé a escanear.'
const TXT_INVALIDO = 'Ingresá un código válido.'

interface PostCapturado {
  ruta: string
  cuerpo: unknown
}

/** Registra los POST que salen de la página (ruta y cuerpo JSON). */
function capturarPosts(page: Page): PostCapturado[] {
  const out: PostCapturado[] = []
  page.on('request', (r) => {
    if (r.method() !== 'POST') return
    let cuerpo: unknown
    try {
      cuerpo = r.postDataJSON()
    } catch {
      cuerpo = r.postData()
    }
    out.push({ ruta: new URL(r.url()).pathname, cuerpo })
  })
  return out
}

function indicador(page: Page) {
  return page.getByTestId('indicador-modo')
}

function panelBusqueda(page: Page) {
  return page.getByTestId('panel-busqueda')
}

function avisoLector(page: Page) {
  return page.getByTestId('aviso-lector')
}

/** Pausa de persona entre dos teclas (más que lector_umbral_ms). */
async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

/** Caja emparejada, con turno, Coca-Cola en el catálogo y ticket vacío. */
async function cajaLista(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
}

/** La página pasa a creer que no hay turno (GET /api/caja/turno simulado {"turno":null}). */
async function simularSinTurno(page: Page): Promise<void> {
  await page.route('**/api/caja/turno', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }),
  )
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
}

/** Caja emparejada que se cree sin turno. */
async function cajaSinTurno(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await simularSinTurno(page)
}

/** Agrega una Coca-Cola con el lector y espera $1.500. */
async function ticketConCoca(page: Page): Promise<void> {
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
}

// RF-27 sección 11: el indicador acompaña al modo; Esc y Alt+V vuelven.
test('modos: indicador ESCANEO → M → BÚSQUEDA → Esc → ESCANEO', async ({ page }) => {
  await cajaLista(page)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  // Hallazgo 8 (hueco 15): "H Ayuda" va en el pie, no en el encabezado.
  await expect(page.getByTestId('pie-caja')).toContainText('H Ayuda')
  await expect(page.locator('header')).not.toContainText('Ayuda')

  await page.keyboard.press('m')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(panelBusqueda(page)).toBeVisible()
  await expect(panelBusqueda(page).getByRole('heading', { name: 'Buscar por nombre' })).toBeVisible()
  // T-PC1-13: el aviso provisorio de T-PC1-11 ya no está.
  await expect(panelBusqueda(page).getByText(TXT_RESULTADOS)).toHaveCount(0)
  await expect(panelBusqueda(page).getByLabel('Buscar')).toBeFocused()

  await page.keyboard.press('Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(panelBusqueda(page)).toHaveCount(0)
  await expect(page.getByLabel('Código')).toBeFocused()

  // A y B también abren; Alt+V vuelve.
  await page.keyboard.press('a')
  await expect(panelBusqueda(page).getByRole('heading', { name: 'Buscar artículo' })).toBeVisible()
  await page.keyboard.press('Alt+v')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await page.keyboard.press('Shift+B')
  await expect(panelBusqueda(page).getByRole('heading', { name: 'Buscar por código de referencia' })).toBeVisible()
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await page.keyboard.press('Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
})

// CP-25 RN-15 @PC-1 HU-01 "Letras en modo Búsqueda no disparan comandos":
// con M abierto, "Rexona" tecleado a mano no dispara R ni E, el buscador
// muestra el resultado (T-PC1-13) y el ticket no cambia. Enter con
// resultados agrega (lo prueba caja-busqueda.spec.ts); acá se sale con Esc.
test('modos: CP-25 M + "Rexona" humano no dispara comandos; muestra resultados; ticket igual', async ({ page }) => {
  await cajaLista(page)
  await asegurarProducto(page, PRODUCTO_REXONA)
  await ticketConCoca(page)
  const posts = capturarPosts(page)

  await page.keyboard.press('m')
  const campo = panelBusqueda(page).getByLabel('Buscar')
  await expect(campo).toBeFocused()
  await teclearHumano(campo, 'Rexona')
  await expect(campo).toHaveValue('Rexona')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByText(TXT_NO_DISPONIBLE)).toHaveCount(0)

  await expect(panelBusqueda(page).getByTestId('resultado-busqueda').filter({ hasText: 'Rexona' }).first()).toBeVisible()
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(campo).toHaveValue('Rexona')

  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts).toEqual([])

  await page.keyboard.press('Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

// RN-15: en Búsqueda la lectura va al ticket (origen 'lector', RN-20) y la
// Búsqueda sigue abierta con lo que el cajero había escrito.
test('modos: lector con Búsqueda abierta suma al ticket y la Búsqueda sigue', async ({ page }) => {
  await cajaLista(page)
  const posts = capturarPosts(page)

  await page.keyboard.press('m')
  const campo = panelBusqueda(page).getByLabel('Buscar')
  await teclearHumano(campo, 'Rex')
  await escanearConLector(page, EAN_COCA)

  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(panelBusqueda(page)).toBeVisible()
  await expect(campo).toHaveValue('Rex')
  await expect(campo).toBeFocused()

  const escaneos = posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')
  expect(escaneos).toHaveLength(1)
  expect(escaneos[0].cuerpo).toMatchObject({ codigo: EAN_COCA, origen: 'lector' })
})

// CP-37 RN-15 RF-31 @PC-1 HU-01 "El lector no cambia el total durante el
// cobro" (parcial, decisión 2 del Dueño): con el genérico abierto la lectura
// se ignora con sonido y aviso, el importe queda vacío, no confirma y el
// total no cambia.
test('modos: CP-37 lector en genérico 02 → error, aviso, importe vacío, total igual', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const posts = capturarPosts(page)

  await teclearHumano(page.getByLabel('Código'), '02')
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  const importe = modal.getByLabel('Importe')
  await expect(importe).toBeFocused()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)

  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(importe).toHaveValue('')
  await expect(importe).toBeFocused()
  await expect(modal).toBeVisible()
  await expect(modal.getByText('Ingresá un importe mayor a $0.')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])

  // El aviso se va solo (3 s) y el modal sigue usable.
  await expect(avisoLector(page)).toHaveCount(0, { timeout: 6_000 })
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

// CP-37 RN-15: con el fondo fijo abierto la lectura se ignora; el campo
// queda intacto y no se abre el turno.
test('modos: CP-37 lector en fondo fijo → ignorado, campo intacto, no confirma', async ({ page }) => {
  await cajaSinTurno(page)
  const posts = capturarPosts(page)
  await expect(indicador(page)).toHaveText('Modo Escaneo')

  await page.keyboard.press('f')
  const modal = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  const fondo = modal.getByLabel(LABEL_FONDO_FIJO)
  await expect(fondo).toBeFocused()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  await teclearHumano(fondo, '5')

  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(fondo).toHaveValue('5')
  await expect(modal).toBeVisible()
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/apertura')).toEqual([])

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await page.unroute('**/api/caja/turno')
})

// CP-38 CP-02 RN-15 @PC-1 HU-01 "Código inexistente": en «Crear producto
// ahora» la lectura llena Código (el mismo código y otro), no toca Nombre,
// el foco no se mueve, no confirma y no se suma al ticket.
test('modos: CP-38 inexistente → Crear producto ahora → lector llena Código, Nombre intacto, foco igual, no confirma, ticket igual', async ({
  page,
}) => {
  await cajaLista(page)
  await ticketConCoca(page)

  await escanearConLector(page, EAN_NUEVO_1)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()

  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  const codigo = modal.getByLabel('Código')
  const nombre = modal.getByLabel('Nombre')
  await expect(codigo).toHaveValue(EAN_NUEVO_1)
  await expect(nombre).toBeFocused()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  const posts = capturarPosts(page)

  // El escenario: con el alta abierta, se escanea el mismo código.
  await codigo.fill('')
  await nombre.focus()
  await teclearHumano(nombre, 'Alfa')
  await escanearConLector(page, EAN_NUEVO_1)
  await expect(codigo).toHaveValue(EAN_NUEVO_1)
  await expect(nombre).toHaveValue('Alfa')
  await expect(nombre).toBeFocused()
  await expect(modal).toBeVisible()

  // Otro código reemplaza el del campo.
  await escanearConLector(page, EAN_NUEVO_2)
  await expect(codigo).toHaveValue(EAN_NUEVO_2)
  await expect(nombre).toHaveValue('Alfa')
  await expect(nombre).toBeFocused()
  await expect(modal).toBeVisible()
  await expect(avisoLector(page)).toHaveCount(0)

  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts).toEqual([])

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

// CP-01 RN-15 RN-20 RNF-01 @PC-1 HU-01 "Multiplicador, genérico de precio
// libre y agrupación no consecutiva" con lector real: 3* a mano + ráfaga da
// x3, 02 a mano pide importe, la segunda ráfaga agrupa en x4; cada acción en
// menos de 300 ms desde el Enter.
test('modos: CP-01 con lector real (3* humano + ráfaga) → x4 y Pan; < 300 ms desde el Enter', async ({ page }) => {
  await cajaLista(page)
  const posts = capturarPosts(page)
  const campo = page.getByLabel('Código')

  await teclearHumano(campo, '3*')
  const t1 = await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(performance.now() - t1).toBeLessThan(300)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('3')

  await teclearHumano(campo, '02')
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  await teclearHumano(modal.getByLabel('Importe'), '1500')
  const t2 = performance.now()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  expect(performance.now() - t2).toBeLessThan(300)

  const t3 = await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('4')
  expect(performance.now() - t3).toBeLessThan(300)

  const items = page.getByTestId('ticket-item')
  await expect(items).toHaveCount(2)
  await expect(items.nth(0)).toContainText('Coca-Cola 2.25L')
  await expect(items.nth(0)).toContainText('$6.000')
  await expect(items.nth(1)).toContainText('Pan')
  await expect(items.nth(1)).toContainText('$1.500')
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.500')

  const escaneos = posts.filter((p) => p.ruta === '/api/caja/ticket/escanear').map((p) => p.cuerpo)
  expect(escaneos).toHaveLength(3)
  expect(escaneos[0]).toMatchObject({ codigo: EAN_COCA, origen: 'lector', multiplicador: 3 })
  expect(escaneos[1]).toMatchObject({ codigo: '02', origen: 'teclado' })
  expect(escaneos[2]).toMatchObject({ codigo: EAN_COCA, origen: 'lector' })
})

// RN-15 hueco 14: sin turno la lectura se ignora con sonido y aviso.
test('modos: lector sin turno → "Primero abrí el turno."', async ({ page }) => {
  await cajaSinTurno(page)
  const posts = capturarPosts(page)

  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_SIN_TURNO)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
  await page.unroute('**/api/caja/turno')
})

// Buscar en la ayuda una tecla encuentra su fila aunque muestre más de una.
test('modos: la ayuda encuentra una fila por cualquiera de sus teclas', async ({ page }) => {
  await cajaLista(page)
  await page.keyboard.press('h')
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  const buscar = ayuda.getByRole('searchbox').or(ayuda.getByLabel('Buscar en la ayuda')).first()
  for (const [tecla, accion] of [['p', 'reimprimir_ultimo'], ['Alt+P', 'reimprimir_ultimo'], ['←', 'panel_pestana_1']]) {
    await buscar.fill(tecla)
    await expect(ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`), tecla).toBeVisible()
  }
})

// RF-27 huecos 6, 7 y 15: H abre la ayuda generada del mapa (disponibles,
// "Próximamente", "Desde PC-x", eliminadas); H, Esc y Alt+V la cierran; una
// tecla del mapa sin implementar avisa y no toca el ticket.
test('modos: H abre la ayuda generada del mapa; tecla no disponible avisa', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  const fila = (accion: string) => ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`)

  await page.keyboard.press('h')
  await expect(ayuda).toBeVisible()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(fila('fondo_fijo')).toContainText('F')
  await expect(fila('fondo_fijo')).toContainText('Abrir turno')
  await expect(fila('fondo_fijo')).not.toContainText('Próximamente')
  await expect(fila('buscar_nombre')).not.toContainText('Próximamente')
  // T-PC1-13 RF-30: V (consultar precio) habilitada.
  await expect(fila('consultar_precio')).toContainText('V')
  await expect(fila('consultar_precio')).toContainText('Consultar precio')
  await expect(fila('consultar_precio')).not.toContainText('Próximamente')
  // T-PC1-18 (cambio a propósito): R ya está; T-PC1-19: E (recargo) ya está; la tecla de PC-1 sin hacer pasa a Alt+Z (reportes, T-PC1-22).
  await expect(fila('retiro')).toContainText('Retiro')
  await expect(fila('retiro')).not.toContainText('Próximamente')
  await expect(fila('recargo')).toContainText('Recargo')
  await expect(fila('recargo')).not.toContainText('Próximamente')
  await expect(fila('reportes')).not.toContainText('Próximamente')
  // T-PC3-04 (cambio a propósito): C (factura del ticket) ya está habilitada.
  await expect(fila('alternar_factura')).toContainText('Factura')
  await expect(fila('alternar_factura')).not.toContainText('Desde PC-3')
  // T-DIS-04 carril D: texto corto del catálogo, etapa futura «· PC-x» y deshabilitada; filas con el mismo corto unidas.
  // T-PC4-02 (cambio a propósito): U (cambiar operador) ya está habilitada; Stock (Alt+S, T-PC6-04) también está habilitada.
  await expect(fila('cambiar_usuario')).toContainText('Cambiar de usuario')
  await expect(fila('cambiar_usuario')).not.toContainText('PC-4')
  await expect(fila('cambiar_usuario')).not.toHaveAttribute('aria-disabled', 'true')
  await expect(fila('stock_articulo')).toContainText('Stock')
  await expect(fila('stock_articulo')).not.toContainText('PC-6')
  await expect(fila('stock_articulo')).not.toHaveAttribute('aria-disabled', 'true')
  await expect(fila('panel_pestana_1')).toContainText('Alt+1')
  // Las 51 acciones del mapa están, cada una en una sola fila.
  const acciones = (await ayuda.locator('[data-testid="ayuda-fila"]').evaluateAll((fs) => fs.map((f) => f.getAttribute('data-acciones') ?? ''))).flatMap((a) => a.split(' '))
  expect(acciones).toHaveLength(51)
  expect(new Set(acciones).size).toBe(51)
  for (const k of ['N', 'L', 'F9', 'F4', 'F12', 'I']) {
    await expect(ayuda.getByTestId('ayuda-eliminadas')).toContainText(k)
  }
  // FIX-20261231: «P» sola también reimprime, así que ya no figura sin uso.
  await expect(ayuda.getByTestId('ayuda-eliminadas')).not.toContainText(/\bP\b/)
  await expect(fila('reimprimir_ultimo')).toHaveAttribute('data-tecla', 'P Alt+P')
  // Hallazgo 6 (hueco 15): también las teclas fijas, las bloqueadas y las reservadas de la API.
  const fijas = ayuda.getByTestId('ayuda-fija')
  // T-DIS-05, decisión 13: más las dos del teclado del cobro (↑ ↓ y los dígitos del monto); Alt+1…Alt+5 salen del mapa (D41). Y las dos de «Tickets en espera» (CP-98).
  await expect(fijas).toHaveCount(9)
  await expect(ayuda.locator('[data-testid="ayuda-fila"][data-acciones~="medio_qr"]')).toContainText('Alt+1…5')
  for (const [tecla, texto] of [
    ['3* y el código', 'Varios iguales'],
    ['01…09', 'Genérico (importe libre)'],
    ['Enter', 'Confirmar'],
    ['Esc', 'Volver'],
    [',', 'Decimales (o el punto del numérico)'],
    ['↑ ↓', 'Otro medio'],
    ['0…9', 'Escribir el monto'],
  ]) {
    await expect(fijas.filter({ hasText: tecla }).filter({ hasText: texto })).toHaveCount(1)
  }
  for (const k of ['F12', 'Ctrl+R', 'Ctrl+W']) {
    await expect(ayuda.getByTestId('ayuda-bloqueadas')).toContainText(k)
  }
  await expect(ayuda.getByTestId('ayuda-reservadas')).toContainText('K')

  // Entre dos H, una pausa de persona: a menos de 50 ms la segunda sería
  // parte de una ráfaga del lector (protección para códigos con letras).
  await pausaHumana(page)
  await page.keyboard.press('h')
  await expect(ayuda).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await pausaHumana(page)
  await page.keyboard.press('h')
  await expect(ayuda).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ayuda).toHaveCount(0)
  await pausaHumana(page)
  await page.keyboard.press('h')
  await expect(ayuda).toBeVisible()
  await page.keyboard.press('Alt+v')
  await expect(ayuda).toHaveCount(0)

  // Alt+S (stock, T-PC6-04) ya existe: en Búsqueda no avisa «no disponible» y sigue en Búsqueda.
  await pausaHumana(page)
  // Alt+S es de Búsqueda: se abre con A.
  await page.keyboard.press('a')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await page.keyboard.press('Alt+S')
  await expect(page.getByText(TXT_NO_DISPONIBLE)).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await page.keyboard.press('Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

// Protección para códigos con letras (Parada 1, RN-15): una lectura con
// letras después de un dígito no dispara H, M ni F: se trata como lectura
// (al ticket, que la rechaza por no ser numérica; sin turno, se ignora con
// aviso). La primera letra de un código que empieza con letra sí es
// comando (límite conocido, ADR 0013): lo prueban los casos del hallazgo 1.
test('modos: lectura con letras tras un dígito no dispara H/M/F y se trata como lectura', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)

  await escanearConLector(page, '7HMF1234')
  await expect(page.getByText('Ingresá un código válido.')).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(panelBusqueda(page)).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByText(TXT_NO_DISPONIBLE)).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.keyboard.press('Escape')

  // Sin turno: la F dentro de la ráfaga no abre el fondo fijo.
  await simularSinTurno(page)
  await escanearConLector(page, '7F123456')
  await expect(avisoLector(page)).toHaveText(AVISO_SIN_TURNO)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.unroute('**/api/caja/turno')
})

// Hallazgo 1 (RN-15, protección para códigos con letras): una lectura que
// empieza con letra llega entera. La primera letra sí es comando (A abre la
// Búsqueda: límite conocido), pero el resto no se pierde ni se trunca: la
// lectura completa va al destino del modo en que arrancó (Escaneo → ticket,
// que la rechaza por no ser numérica). No queda nada escrito en el buscador.
test('modos: lectura que empieza con A en Escaneo llega entera; ticket y total igual', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const posts = capturarPosts(page)
  const buscar = panelBusqueda(page).getByLabel('Buscar')

  await escanearConLector(page, 'A123456')
  await expect(page.getByText(TXT_INVALIDO)).toBeVisible()
  await expect(panelBusqueda(page)).toBeVisible()
  await expect(buscar).toHaveValue('')
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Con un EAN que existe: truncado sumaría una Coca-Cola.
  await page.keyboard.press('Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await pausaHumana(page)
  await escanearConLector(page, `A${EAN_COCA}`)
  await expect(page.getByText(TXT_INVALIDO)).toBeVisible()
  await expect(buscar).toHaveValue('')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
})

// Hallazgo 1 (RN-15): con la ayuda abierta, una lectura que empieza con H
// cierra la ayuda (la H sí es comando) pero arrancó en un modal: se ignora
// con sonido y aviso, el resto no queda en Código y el ticket no cambia.
test('modos: lectura que empieza con H con la ayuda abierta se ignora; ticket y total igual', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const posts = capturarPosts(page)
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  const codigo = page.getByLabel('Código')

  await page.keyboard.press('h')
  await expect(ayuda).toBeVisible()
  await pausaHumana(page)
  const antes = await tonosError(page)
  await escanearConLector(page, 'H123456')
  await expect(avisoLector(page)).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(codigo).toHaveValue('')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Con un EAN que existe.
  await pausaHumana(page)
  if ((await ayuda.count()) === 0) await page.keyboard.press('h')
  await expect(ayuda).toBeVisible()
  await pausaHumana(page)
  await escanearConLector(page, `H${EAN_COCA}`)
  await expect(codigo).toHaveValue('')
  await page.waitForTimeout(300)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
})

// Hallazgo 2 (RF-27): la ayuda toma el foco (las flechas no la sacan: desde T-DIS-04 entra entera, sin
// desplazamiento), lo que se teclea no llega al código de atrás y al cerrar el foco vuelve.
test('modos: la ayuda toma el foco, entra sin desplazar y lo devuelve al cerrar', async ({ page }) => {
  await cajaLista(page)
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  const codigo = page.getByLabel('Código')

  await page.keyboard.press('h')
  const cuerpo = ayuda.getByTestId('ayuda-cuerpo')
  await expect(cuerpo).toBeFocused()
  for (const k of ['1', '2', '3']) {
    await pausaHumana(page)
    await page.keyboard.press(k)
  }
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowDown')
  expect(await cuerpo.evaluate((e) => e.scrollHeight <= e.clientHeight + 1)).toBe(true)
  await expect(cuerpo).toBeFocused()

  await page.keyboard.press('Escape')
  await expect(ayuda).toHaveCount(0)
  await expect(codigo).toBeFocused()
  await expect(codigo).toHaveValue('')
})

// Hallazgo 3 (RF-27, RN-15): con la Búsqueda abierta y sin modal, el foco
// vuelve a Buscar después de tocar el ticket y de cerrar «Crear producto ahora».
test('modos: con la Búsqueda abierta el foco vuelve a Buscar', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)

  await page.keyboard.press('m')
  const buscar = panelBusqueda(page).getByLabel('Buscar')
  await expect(buscar).toBeFocused()

  // T-DIS-05: con la lista de arriba hacia abajo, la primera fila queda bajo el panel flotante de búsqueda
  // (se resuelve en la tanda 3): se despachan los eventos del toque sobre la fila.
  const fila = page.getByTestId('ticket-item').first()
  await fila.dispatchEvent('mousedown')
  await fila.dispatchEvent('click')
  await expect(buscar).toBeFocused()

  // Sin la pausa, en una máquina rápida la «m» queda a menos de 50 ms y se pega a la lectura (RN-15).
  await pausaHumana(page)
  await escanearConLector(page, EAN_NUEVO_1)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await expect(modal).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(buscar).toBeFocused()
  await page.keyboard.press('Escape')
})

// Hallazgo 9 (CP-01, RN-15): el multiplicador se toma al leer; no se pierde
// si la lectura espera en la cola detrás de otra que todavía no volvió.
test('modos: el multiplicador viaja con la lectura aunque espere en la cola', async ({ page }) => {
  await cajaLista(page)
  const posts = capturarPosts(page)
  const campo = page.getByLabel('Código')
  let primera = true
  await page.route('**/api/caja/ticket/escanear', async (r) => {
    if (primera) {
      primera = false
      await new Promise((res) => setTimeout(res, 1000))
    }
    await r.continue()
  })

  await escanearConLector(page, EAN_COCA)
  await teclearHumano(campo, '3*')
  await expect(page.getByTestId('multiplicador-activo')).toHaveText('3×')
  await escanearConLector(page, EAN_COCA)

  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('4')
  await expect(page.getByTestId('ticket-total')).toHaveText('$6.000')
  const escaneos = posts.filter((p) => p.ruta === '/api/caja/ticket/escanear').map((p) => p.cuerpo)
  expect(escaneos).toHaveLength(2)
  expect(escaneos[1]).toMatchObject({ codigo: EAN_COCA, origen: 'lector', multiplicador: 3 })
  await page.unroute('**/api/caja/ticket/escanear')
})

// Hallazgo 10 (RN-15): una lectura con el foco en Categoría (un <select>)
// llena Código y no cambia la categoría elegida.
test('modos: lectura con el foco en Categoría no cambia la categoría', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_NUEVO_2)
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  const categoria = modal.getByLabel('Categoría')
  await expect(categoria.locator('option:checked')).toHaveText('General')

  await categoria.focus()
  await escanearConLector(page, 'P1234')
  await expect(modal.getByLabel('Código')).toHaveValue('P1234')
  await expect(categoria.locator('option:checked')).toHaveText('General')
  await expect(categoria).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})

// Hallazgo 11 (RN-15, RF-31): una lectura mientras se confirma «Crear
// producto ahora» no se pierde en silencio: sonido de error y aviso.
test('modos: lectura mientras se confirma el alta rápida avisa', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_NUEVO_3)
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await modal.getByLabel('Nombre').fill('Gamma')
  await modal.getByLabel(LABEL_PRECIO, { exact: true }).fill('100')
  await expect(modal.getByRole('button', { name: BOTON_CREAR_Y_AGREGAR, exact: true })).toBeEnabled()
  await page.route('**/api/caja/ticket/producto-rapido', async (r) => {
    await new Promise((res) => setTimeout(res, 1000))
    await r.continue()
  })

  await pausaHumana(page)
  await page.keyboard.press('Enter')
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(TXT_ESPERA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)

  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Gamma')
  await page.unroute('**/api/caja/ticket/producto-rapido')
})

// CP-37 RN-15 RF-27 RF-31 @PC-1 HU-01 "El lector no cambia el total durante el
// cobro" (completo sobre ModalCobro real, T-PC1-16): al escanear dentro de
// selector de medios, efectivo (con importe parcial), fiado y subpaso PIN
// (type="password"), se ignora con AVISO_COBRO y tonosError, sin POST escanear
// y sin cambiar total ni campos; también se ignora en ModalCancelarTicket (F11).
test('modos: CP-37 lector ignorado en ModalCobro real (selector, efectivo, fiado, PIN) y en F11', async ({ page }) => {
  await cajaLista(page)
  const cliRes = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: {
      nombre: `Cliente CP37 ${Date.now()}`,
      telefono: null,
      doc_nro: null,
      limite_centavos: 2_000_000,
      saldo_inicial_centavos: 1_900_000,
    },
  })
  expect(cliRes.status()).toBe(201)

  await ticketConCoca(page)
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Cliente CP37')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  const posts = capturarPosts(page)

  // 1) Selector de medios: lectura ignorada con AVISO_COBRO.
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(modal.getByTestId('cobro-selector')).toBeVisible()

  const tonos1 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_COBRO)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // 2) Subpanel Efectivo con importe parcial: no contamina «Recibió».
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  const recibido = modal.getByLabel(LABEL_RECIBIDO)
  await expect(recibido).toBeFocused()
  await teclearHumano(recibido, '2')
  const tonos2 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_COBRO)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos2)
  await expect(recibido).toHaveValue('2')
  await expect(modal).toBeVisible()

  // Volver al selector para pasar a Fiado y subpaso PIN.
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal.getByTestId('cobro-selector')).toBeVisible()

  // 3) Subpanel Fiado: lector ignorado con AVISO_COBRO.
  await pausaHumana(page)
  await elegirMedio(page, 'FIADO')
  await expect(modal.getByTestId('cobro-fiado')).toBeVisible()
  const tonos3 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_COBRO)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos3)

  // 4) Subpaso PIN (type="password"): lector ignorado y el código NO entra al campo PIN.
  await page.keyboard.press('Enter')
  const pasoPIN = modal.getByTestId('cobro-pin')
  await expect(pasoPIN).toBeVisible()
  const campoPin = pasoPIN.getByLabel('PIN del Dueño')
  await expect(campoPin).toHaveAttribute('type', 'password')
  await teclearHumano(campoPin, '73')
  const tonos4 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_COBRO)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos4)
  await expect(campoPin).toHaveValue('73')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  // 5) ModalCancelarTicket (F11): lector ignorado con AVISO_MODAL, letras escriben motivo.
  await pausaHumana(page)
  await page.keyboard.press('F11')
  const modalCancel = page.getByRole('dialog', { name: TITULO_CANCELAR_TICKET })
  await expect(modalCancel).toBeVisible()
  await modalCancel.getByRole('radio', { name: MOTIVOS_CANCELAR[2] }).click()
  const motivo = modalCancel.getByLabel('Motivo', { exact: true })
  await teclearHumano(motivo, 'error')
  const tonos5 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(avisoLector(page)).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos5)
  await expect(motivo).toHaveValue('error')

  await page.keyboard.press('Escape')
  await expect(modalCancel).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])

  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', {
    headers: { Origin: ORIGEN },
    data: { cliente_id: null },
  })
})
