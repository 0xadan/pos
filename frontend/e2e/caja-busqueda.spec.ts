// Caja IV: búsqueda (A, M, B) y consultor de precios (V). T-PC1-13.
// Acepta: buscar "yerba" y agregarlo con Enter; V muestra el precio sin
// sumarlo al ticket. RF-01 (búsqueda por nombre/código), RF-27 (modo
// Búsqueda, ↑/↓/Enter), RF-30 (consultor sin sumar, sin turno), RN-15 (en
// Búsqueda la lectura se agrega y la búsqueda sigue; en V la lectura llena su
// campo), RN-20 (V: 01–09, 100–399, código de barras, referencia), RF-28
// (genérico abre el importe), RF-34 (pack exacto vs. nombre), RF-60/RF-68
// (agrupación y contador como un escaneo), RF-63/RN-06 (pesable abre el
// recuadro; $/kg y $/100 g en Fiambrería), RF-31 (sonido de error), CP-25 y
// @PC-1 HU-01 "Letras en modo Búsqueda no disparan comandos". Plan T-PC1-13
// ("Teclado", "Plan de pruebas" → Playwright; huecos 1 a 18).
//
// Convención (e2e/ayudas.ts): lector = escanearConLector (5 ms por tecla +
// Enter); persona = teclearHumano (120 ms) o fill().
//
// Contrato de pantalla que asume la spec:
//   - PanelBusqueda (data-testid="panel-busqueda", heading y campo "Buscar"
//     como en T-PC1-11): ya NO muestra "Los resultados llegan en una próxima
//     versión."; lista con role="listbox" y una fila por resultado con
//     role="option" y data-testid="resultado-busqueda"; la resaltada lleva
//     aria-selected="true" (la primera al llegar resultados). Cada fila
//     muestra nombre, marca (si tiene), precio ("$4.500"; pesables "$12.000/kg";
//     genéricos "Precio libre"), referencia y código. Sin resultados: texto
//     "No hay resultados". Con hay_mas: "Hay más resultados: escribí más".
//     Clic/toque en una fila la agrega. Sin resultados, «Crear producto» solo para el Dueño (U-084).
//   - Al agregar un NORMAL (Enter o clic) la búsqueda se cierra: indicador
//     "ESCANEO" y foco en "Código". NORMAL por nombre/referencia → POST
//     /api/caja/ticket/productos {producto_id, multiplicador}; con
//     codigo_exacto → POST /api/caja/ticket/escanear {codigo, origen:'teclado',
//     multiplicador}. PESABLE → cierra y abre el recuadro (dialog con el
//     nombre, foco en "Gramos"); PRECIO_LIBRE → cierra y abre el importe
//     (dialog con "03 — Facturas", campo "Importe").
//   - ModalConsultor: role="dialog" con nombre "Consultar precio"; campo
//     "Código" (con foco al abrir); ficha data-testid="ficha-consultor" con
//     nombre y precio ("$1.500"; pesable "$12.000/kg" y "$1.200 / 100 g" en
//     Fiambrería; "Sin precio por kilo"; genérico "Precio libre"; pack
//     "Precio del pack $5.000", "Pack x 6" y "Unidad: $1.000"). Error en la ficha
//     (role="alert"): "No encontramos ese código." (sin "Crear producto
//     ahora"). Enter consulta lo tecleado (origen teclado); una lectura llena
//     el campo y consulta sola (origen lector); queda abierto hasta Esc; sin
//     botón para agregar. Indicador "MODAL".
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_CERVEZA_PACK,
  EAN_COCA,
  PRODUCTO_CERVEZA,
  PRODUCTO_JAMON,
  PRODUCTO_REXONA,
  PRODUCTO_YERBA_MANANITA,
  PRODUCTO_YERBA_PLAYADITO,
  PRODUCTO_YERBA_ROSAMONTE,
  ORIGEN,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tituloCaja,
  tonosError, BOTON_CREAR_PRODUCTO, PIN_E2E, bajarCajeros} from './ayudas'

test.describe.configure({ mode: 'serial' })

const TXT_SIN_RESULTADOS = 'No hay resultados'
const TXT_NO_ENCONTRADO = 'No encontramos ese código.'
const TXT_RESULTADOS_VIEJO = 'Los resultados llegan en una próxima versión.'
const EAN_INEXISTENTE = '7791301999998'

interface Pedido {
  metodo: string
  ruta: string
  params: URLSearchParams
  cuerpo: unknown
}

/** Registra los pedidos a /api/caja/* (método, ruta, query y cuerpo JSON). */
function capturarPedidos(page: Page): Pedido[] {
  const out: Pedido[] = []
  page.on('request', (r) => {
    const u = new URL(r.url())
    if (!u.pathname.startsWith('/api/caja/')) return
    let cuerpo: unknown = null
    if (r.method() === 'POST') {
      try {
        cuerpo = r.postDataJSON()
      } catch {
        cuerpo = r.postData()
      }
    }
    out.push({ metodo: r.method(), ruta: u.pathname, params: u.searchParams, cuerpo })
  })
  return out
}

const posts = (ps: Pedido[]) => ps.filter((p) => p.metodo === 'POST')

function indicador(page: Page) {
  return page.getByTestId('indicador-modo')
}
function panelBusqueda(page: Page) {
  return page.getByTestId('panel-busqueda')
}
function filas(page: Page) {
  return panelBusqueda(page).getByTestId('resultado-busqueda')
}
function consultor(page: Page) {
  return page.getByRole('dialog', { name: 'Consultar precio' })
}

interface Ids {
  mananita: number
  playadito: number
  rosamonte: number
  rexona: number
  cerveza: number
  jamon: number
  sinPrecio: number
}
let ids: Ids = { mananita: 0, playadito: 0, rosamonte: 0, rexona: 0, cerveza: 0, jamon: 0, sinPrecio: 0 }

/** Caja emparejada, con turno, productos de búsqueda y ticket vacío. */
async function cajaLista(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  ids = {
    mananita: await asegurarProducto(page, PRODUCTO_YERBA_MANANITA),
    playadito: await asegurarProducto(page, PRODUCTO_YERBA_PLAYADITO),
    rosamonte: await asegurarProducto(page, PRODUCTO_YERBA_ROSAMONTE),
    rexona: await asegurarProducto(page, PRODUCTO_REXONA),
    cerveza: await asegurarProducto(page, PRODUCTO_CERVEZA),
    jamon: await asegurarProducto(page, PRODUCTO_JAMON),
    sinPrecio: await asegurarProducto(page, {
      nombre: 'Salame sin precio',
      tipo: 'PESABLE',
      categoria: 'Fiambrería',
      plu: 107,
      precioKgCentavos: 0,
    }),
  }
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
}

/** Abre la búsqueda con la tecla y escribe como una persona. */
async function buscar(page: Page, tecla: 'a' | 'm' | 'b', texto: string): Promise<void> {
  await page.keyboard.press(tecla)
  const campo = panelBusqueda(page).getByLabel('Buscar')
  await expect(campo).toBeFocused()
  await teclearHumano(campo, texto)
}

async function cerroBusqueda(page: Page): Promise<void> {
  await expect(panelBusqueda(page)).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    // caja-ticket.spec.ts quiere el PLU 101 libre: baja de los PLU 101 y 107 de esta spec.
    const r = await page.request.get('/api/productos?tipo=PESABLE')
    if (r.status() === 200) {
      const prods = (await r.json()) as Array<{ id: number; plu: number | null; activo: boolean }>
      for (const p of prods) {
        if (!p.activo || (p.plu !== 101 && p.plu !== 107)) continue
        const b = await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
        expect([204, 409]).toContain(b.status())
      }
    }
  } finally {
    await page.close()
  }
})

// Acepta RF-01 RF-27 (huecos 1, 3, 7, 9): A "yerba" + Enter agrega la primera
// fila (orden alfabético sin acentos) y la búsqueda se cierra. Enter enseguida
// después de escribir no espera a mano el debounce.
test('búsqueda: Acepta A "yerba" + Enter agrega la primera y vuelve a Escaneo', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await page.keyboard.press('a')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(panelBusqueda(page).getByText(TXT_RESULTADOS_VIEJO)).toHaveCount(0)
  const campo = panelBusqueda(page).getByLabel('Buscar')
  await teclearHumano(campo, 'yerba')
  await page.keyboard.press('Enter')

  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Yerba Mañanita 500 g')
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.300')
  await cerroBusqueda(page)
  const agregados = posts(ps)
  expect(agregados).toHaveLength(1)
  expect(agregados[0].ruta).toBe('/api/caja/ticket/productos')
  expect(agregados[0].cuerpo).toMatchObject({ producto_id: ids.mananita, multiplicador: 1 })

  // La búsqueda pidió por GET con el tipo y el texto.
  const gets = ps.filter((p) => p.metodo === 'GET' && p.ruta === '/api/caja/busqueda')
  expect(gets.length).toBeGreaterThan(0)
  expect(gets.at(-1)?.params.get('tipo')).toBe('articulo')
  expect(gets.at(-1)?.params.get('texto')).toBe('yerba')
  await limpiarTicketSiExiste(page)
})

// RF-01 RF-27 RNF-12 (huecos 7, 8 y 9): filas con nombre, marca, precio,
// referencia y código; primera resaltada; ↓ + Enter agrega la segunda; clic
// agrega.
test('búsqueda: M "yerba" muestra filas, ↓ + Enter y clic agregan', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await buscar(page, 'm', 'yerba')
  await expect(filas(page)).toHaveCount(3)
  await expect(filas(page).nth(0)).toContainText('Yerba Mañanita 500 g')
  await expect(filas(page).nth(0)).toContainText('$2.300')
  await expect(filas(page).nth(1)).toContainText('Yerba Mate Playadito 1 kg')
  await expect(filas(page).nth(1)).toContainText('Playadito')
  await expect(filas(page).nth(1)).toContainText('$4.500')
  // T-DIS-05 (lienzo CajaBusqueda): cada fila es nombre, marca en gris y precio; sin referencia ni código.
  await expect(filas(page).nth(1)).not.toContainText('9101')
  await expect(filas(page).nth(1)).not.toContainText('7793704000928')
  await expect(filas(page).nth(2)).toContainText('Yerba Rosamonte 500 g')
  await expect(filas(page).nth(0)).toHaveAttribute('aria-selected', 'true')
  await expect(panelBusqueda(page).getByRole('listbox')).toBeVisible()
  await expect(panelBusqueda(page).getByText('Hay más resultados')).toHaveCount(0)

  await page.keyboard.press('ArrowDown')
  await expect(filas(page).nth(1)).toHaveAttribute('aria-selected', 'true')
  await expect(filas(page).nth(0)).not.toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowUp')
  await expect(filas(page).nth(0)).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Yerba Mate Playadito 1 kg')
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')
  await cerroBusqueda(page)

  // Clic/toque en una fila.
  await buscar(page, 'm', 'rosamonte')
  await expect(filas(page)).toHaveCount(1)
  await filas(page).first().click()
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.300')
  await cerroBusqueda(page)

  expect(posts(ps).map((p) => [p.ruta, (p.cuerpo as { producto_id?: number }).producto_id])).toEqual([
    ['/api/caja/ticket/productos', ids.playadito],
    ['/api/caja/ticket/productos', ids.rosamonte],
  ])
  await limpiarTicketSiExiste(page)
})

// RF-01 RF-27 RN-15 (huecos 4 y 5): sin acentos ni ñ; B por referencia.
test('búsqueda: sin acentos ni ñ (mananita, JAMON) y B por referencia', async ({ page }) => {
  await cajaLista(page)

  await buscar(page, 'm', 'mananita')
  await expect(filas(page)).toHaveCount(1)
  await expect(filas(page).first()).toContainText('Yerba Mañanita 500 g')
  await page.keyboard.press('Escape')
  await cerroBusqueda(page)

  await buscar(page, 'm', 'JAMON')
  await expect(filas(page).filter({ hasText: 'Jamón cocido' })).toHaveCount(1)
  await page.keyboard.press('Escape')

  await buscar(page, 'b', '9101')
  await expect(filas(page)).toHaveCount(1)
  await expect(filas(page).first()).toContainText('Yerba Mate Playadito 1 kg')
  await page.keyboard.press('Escape')

  await buscar(page, 'b', 'yerba')
  await expect(panelBusqueda(page).getByText(TXT_SIN_RESULTADOS)).toBeVisible()
  await page.keyboard.press('Escape')
  await cerroBusqueda(page)
})

// RF-27 RF-60 RF-68 (hueco 12): el N* pendiente se conserva al abrir la
// búsqueda y viaja con el producto; elegirlo otra vez agrupa la línea.
test('búsqueda: 3* + A "playadito" da x3; otra vez agrupa en x4 y el contador sigue', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await teclearHumano(page.getByLabel('Código'), '3*')
  await buscar(page, 'a', 'playadito')
  await expect(filas(page)).toHaveCount(1)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('3')
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.500')
  await cerroBusqueda(page)

  await buscar(page, 'a', 'playadito')
  await expect(filas(page)).toHaveCount(1)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('4')
  await expect(page.getByTestId('ticket-total')).toHaveText('$18.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('4')

  const agregados = posts(ps).filter((p) => p.ruta === '/api/caja/ticket/productos')
  expect(agregados.map((p) => p.cuerpo)).toEqual([
    { producto_id: ids.playadito, multiplicador: 3 },
    { producto_id: ids.playadito, multiplicador: 1 },
  ])
  await limpiarTicketSiExiste(page)
})

// RF-63 RN-06 HU-02 (hueco 10): un pesable elegido cierra la búsqueda y abre
// el recuadro; cancelar deja en Escaneo; confirmar suma por gramos.
test('búsqueda: M "jamon" abre el recuadro de pesable; Esc vuelve a Escaneo; 250 g suma $3.000', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await buscar(page, 'm', 'jamon')
  const fila = filas(page).filter({ hasText: 'Jamón cocido' })
  await expect(fila).toHaveCount(1)
  await expect(fila).toContainText('$12.000/kg')
  await page.keyboard.press('Enter')
  const recuadro = page.getByRole('dialog', { name: /Jamón cocido/ })
  await expect(recuadro).toBeVisible()
  await expect(panelBusqueda(page)).toHaveCount(0)
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(recuadro.getByLabel('Gramos')).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(recuadro).toHaveCount(0)
  await cerroBusqueda(page)
  expect(posts(ps)).toEqual([])

  await buscar(page, 'm', 'jamon')
  await expect(filas(page).filter({ hasText: 'Jamón cocido' })).toHaveCount(1)
  await page.keyboard.press('Enter')
  await expect(recuadro.getByLabel('Gramos')).toBeFocused()
  await teclearHumano(recuadro.getByLabel('Gramos'), '250')
  await page.keyboard.press('Enter')
  await expect(recuadro).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('0,250 kg')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  expect(posts(ps).map((p) => [p.ruta, p.cuerpo])).toEqual([
    ['/api/caja/ticket/pesables', { producto_id: ids.jamon, gramos_milesimas: 250 }],
  ])
  await limpiarTicketSiExiste(page)
})

// RF-28 RF-29 (hueco 10): un genérico de precio libre elegido abre el importe.
test('búsqueda: M "facturas" (genérico 03) muestra "Importe libre" y abre el importe', async ({ page }) => {
  await cajaLista(page)

  await buscar(page, 'm', 'facturas')
  await expect(filas(page)).toHaveCount(1)
  await expect(filas(page).first()).toContainText('Facturas')
  await expect(filas(page).first()).toContainText('Importe libre')
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  await expect(modal.getByRole('heading')).toHaveText('Facturas Importe libre') // T-DIS-04
  await expect(panelBusqueda(page)).toHaveCount(0)
  const importe = modal.getByLabel('Importe')
  await expect(importe).toBeFocused()
  await teclearHumano(importe, '1500')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Facturas')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await limpiarTicketSiExiste(page)
})

// RF-34 (hueco 11): el código de pack exacto se agrega como escaneado (x6 a
// $5.000); por nombre se agrega la unidad ($1.000).
test('búsqueda: A con el código del pack agrega el pack; por nombre, la unidad', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await page.keyboard.press('a')
  const campo = panelBusqueda(page).getByLabel('Buscar')
  await campo.fill(EAN_CERVEZA_PACK)
  await expect(filas(page)).toHaveCount(1)
  await expect(filas(page).first()).toContainText('Cerveza Quilmes lata 473')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('6')
  await cerroBusqueda(page)

  await buscar(page, 'm', 'quilmes')
  await expect(filas(page)).toHaveCount(1)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-total')).toHaveText('$6.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('7')

  expect(posts(ps).map((p) => [p.ruta, p.cuerpo])).toEqual([
    ['/api/caja/ticket/escanear', { codigo: EAN_CERVEZA_PACK, origen: 'teclado', multiplicador: 1, importe_centavos: null }],
    ['/api/caja/ticket/productos', { producto_id: ids.cerveza, multiplicador: 1 }],
  ])
  await limpiarTicketSiExiste(page)
})

/** Deja la caja con un Cajero elegido (RN-21); devuelve cómo volver al Dueño sin verificar y darlo de baja. */
async function operarComoCajero(page: Page): Promise<() => Promise<void>> {
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  await bajarCajeros(page)
  const nombre = `Cajero${[...String(Date.now())].map((d) => 'abcdefghij'[Number(d)]).join('')}`
  const alta = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { usuario } = (await alta.json()) as { usuario: { id: number } }
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!.id
  expect((await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))).status()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText(nombre)
  await expect(page.getByLabel('Código')).toBeFocused()
  return async () => {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
}

// RF-01 RF-31 (hueco 9): sin resultados, Enter suena error, la búsqueda sigue
// y a un Cajero no se le ofrece alta rápida (U-084).
test('búsqueda: sin resultados Enter suena error y a un Cajero no le ofrece alta', async ({ page }) => {
  await cajaLista(page)
  const volver = await operarComoCajero(page)
  try {
    const ps = capturarPedidos(page)

    await buscar(page, 'm', 'zzzz')
    await expect(panelBusqueda(page).getByText(TXT_SIN_RESULTADOS)).toBeVisible()
    await expect(filas(page)).toHaveCount(0)
    const antes = await tonosError(page)
    await page.keyboard.press('Enter')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(panelBusqueda(page)).toBeVisible()
    await expect(indicador(page)).toHaveText('Modo Búsqueda')
    await expect(panelBusqueda(page).getByLabel('Buscar')).toHaveValue('zzzz')
    await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
    await expect(page.getByTestId('ticket-item')).toHaveCount(0)
    expect(posts(ps)).toEqual([])
    await page.keyboard.press('Escape')
    await cerroBusqueda(page)
  } finally {
    await volver()
  }
})

// RF-01 RF-31 (U-084): al Dueño sí se le ofrece; Enter en Buscar no crea, y el botón abre el alta con lo tipeado.
test('búsqueda: sin resultados el Dueño crea el producto con el botón, nunca con Enter', async ({ page }) => {
  await cajaLista(page)
  const sello = String(Date.now())
  const nombre = `Zzqx ${sello}`
  const ps = capturarPedidos(page)
  const alta = page.getByRole('dialog', { name: 'Producto nuevo' })
  const boton = panelBusqueda(page).getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })

  await buscar(page, 'm', nombre)
  await expect(panelBusqueda(page).getByText(TXT_SIN_RESULTADOS)).toBeVisible()
  await expect(boton).toBeVisible()
  const antes = await tonosError(page)
  await page.keyboard.press('Enter')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(alta).toHaveCount(0)
  expect(posts(ps)).toEqual([])

  // Con el mouse: abre el alta con lo tipeado; Esc vuelve a la búsqueda.
  await boton.click()
  await expect(alta.getByLabel('Nombre')).toHaveValue(nombre)
  await page.keyboard.press('Escape')
  await expect(alta).toHaveCount(0)
  await expect(panelBusqueda(page).getByLabel('Buscar')).toBeFocused()

  // Con el teclado: Tab hasta el botón y Enter. Al crear, entra al ticket y la búsqueda se cierra.
  await page.keyboard.press('Tab')
  await expect(boton).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(alta.getByLabel('Nombre')).toHaveValue(nombre)
  await alta.getByLabel('Código leído').fill(sello)
  await alta.getByLabel('Precio', { exact: true }).fill('100')
  await alta.getByRole('button', { name: 'Crear y agregar al ticket' }).click()
  await expect(alta).toHaveCount(0)
  await cerroBusqueda(page)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await limpiarTicketSiExiste(page)
})

// CP-25 RN-15 @PC-1 HU-01 "Letras en modo Búsqueda no disparan comandos"
// ("el buscador muestra resultados y no se aplica ningún recargo ni retiro"):
// M + "Rexona" a mano muestra el resultado; con resultados, una lectura del
// lector se agrega y la búsqueda sigue abierta con su texto y sus filas.
test('búsqueda: CP-25 M "Rexona" muestra resultados; el lector suma y la búsqueda sigue', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await buscar(page, 'm', 'Rexona')
  await expect(filas(page).filter({ hasText: 'Rexona Desodorante Aerosol' })).toHaveCount(1)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByText('Todavía no está disponible.')).toHaveCount(0)
  expect(posts(ps)).toEqual([])

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await expect(panelBusqueda(page).getByLabel('Buscar')).toHaveValue('Rexona')
  await expect(panelBusqueda(page).getByLabel('Buscar')).toBeFocused()
  await expect(filas(page).filter({ hasText: 'Rexona Desodorante Aerosol' })).toHaveCount(1)
  expect(posts(ps).map((p) => [p.ruta, p.cuerpo])).toEqual([
    ['/api/caja/ticket/escanear', { codigo: EAN_COCA, origen: 'lector', multiplicador: 1, importe_centavos: null }],
  ])
  await page.keyboard.press('Escape')
  await cerroBusqueda(page)
  await limpiarTicketSiExiste(page)
})

// Acepta RF-30 (huecos 14 y 17): V + código tecleado + Enter muestra el
// precio; el ticket y el total no cambian y no sale ningún POST; el
// consultor queda abierto hasta Esc.
test('consultor: Acepta V + código tecleado muestra el precio sin sumarlo', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  const ps = capturarPedidos(page)

  await page.keyboard.press('v')
  const modal = consultor(page)
  await expect(modal).toBeVisible()
  await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)
  const campo = modal.getByLabel('Código')
  await expect(campo).toBeFocused()
  await teclearHumano(campo, '7793704000928')
  await page.keyboard.press('Enter')
  const ficha = modal.getByTestId('ficha-consultor')
  await expect(ficha).toContainText('Yerba Mate Playadito 1 kg')
  await expect(ficha).toContainText('$4.500')
  await expect(modal).toBeVisible()
  // El lienzo nuevo ofrece «Agregar al ticket» como acción aparte; consultar solo no suma (se verifica abajo).
  await expect(modal.getByTestId('consultor-agregar')).toHaveCount(1)

  const consultas = ps.filter((p) => p.ruta === '/api/caja/consultor/7793704000928')
  expect(consultas).toHaveLength(1)
  expect(consultas[0].metodo).toBe('GET')
  expect(consultas[0].params.get('origen')).toBe('teclado')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts(ps)).toEqual([])
  await limpiarTicketSiExiste(page)
})

// RF-30, D41: con varios productos por nombre, ↑/↓ marcan y Enter muestra el precio del marcado.
test('consultor: por nombre se elige con las flechas y Enter', async ({ page }) => {
  await cajaLista(page)
  await page.keyboard.press('v')
  const modal = consultor(page)
  const campo = modal.getByLabel('Código')
  await teclearHumano(campo, 'yerba')
  await page.keyboard.press('Enter')
  const opciones = modal.getByTestId('consultor-opcion')
  await expect(opciones.nth(1)).toBeVisible()
  await expect(opciones.nth(0)).toHaveAttribute('aria-current', 'true')
  const segundo = (await opciones.nth(1).locator('span').first().innerText()).trim()
  await page.keyboard.press('ArrowDown')
  await expect(opciones.nth(1)).toHaveAttribute('aria-current', 'true')
  await page.keyboard.press('Enter')
  await expect(modal.getByTestId('consultor-lista')).toHaveCount(0)
  await expect(modal.getByTestId('ficha-consultor')).toContainText(segundo)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})

// RF-30 RN-15 RN-20: con V abierto, una lectura llena su campo y consulta
// sola (origen lector); no toca el ticket ni hace POST; una segunda lectura
// reemplaza la consulta.
test('consultor: la lectura del lector llena el campo y consulta sin tocar el ticket', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  const ps = capturarPedidos(page)

  await page.keyboard.press('v')
  const modal = consultor(page)
  await expect(modal.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, '7791293000011')
  await expect(modal.getByLabel('Código')).toHaveValue('7791293000011')
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Rexona Desodorante Aerosol')
  await expect(modal.getByTestId('ficha-consultor')).toContainText('$3.200')
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)

  await escanearConLector(page, EAN_COCA)
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_COCA)
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Coca-Cola 2.25L')
  await expect(modal.getByTestId('ficha-consultor')).toContainText('$1.500')
  await expect(modal).toBeVisible()

  // La ficha pide además sus datos extra (`…/extra`): no son consultas nuevas.
  const consultas = ps.filter((p) => p.ruta.startsWith('/api/caja/consultor/') && !p.ruta.endsWith('/extra'))
  expect(consultas.map((p) => [p.ruta, p.params.get('origen')])).toEqual([
    ['/api/caja/consultor/7791293000011', 'lector'],
    [`/api/caja/consultor/${EAN_COCA}`, 'lector'],
  ])
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts(ps)).toEqual([])
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-30 RN-20 RF-34 RF-63 (huecos 15 y 16): fichas de inexistente, PLU de
// fiambre, pesable sin precio, genérico 02 y pack.
test('consultor: fichas de inexistente, PLU 101, sin precio, 02 y pack', async ({ page }) => {
  await cajaLista(page)
  await page.keyboard.press('v')
  const modal = consultor(page)
  const campo = modal.getByLabel('Código')
  const ficha = modal.getByTestId('ficha-consultor')

  const consultar = async (codigo: string) => {
    await campo.fill('')
    await teclearHumano(campo, codigo)
    await page.keyboard.press('Enter')
  }

  await consultar(EAN_INEXISTENTE)
  await expect(modal.getByRole('alert')).toHaveText(TXT_NO_ENCONTRADO)
  await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
  await expect(modal).toBeVisible()

  await consultar('101')
  await expect(ficha).toContainText('Jamón cocido')
  await expect(ficha).toContainText('$12.000 el kilo')
  await expect(ficha).toContainText('Cada 100 g')
  await expect(ficha).toContainText('$1.200')
  await expect(modal.getByRole('alert')).toHaveCount(0)

  await consultar('107')
  await expect(ficha).toContainText('Salame sin precio')
  await expect(ficha).toContainText('Sin precio por kilo')
  await expect(ficha).not.toContainText('$0')

  await consultar('02')
  await expect(ficha).toContainText('Pan')
  await expect(ficha).toContainText('Importe libre')

  await consultar(EAN_CERVEZA_PACK)
  await expect(ficha).toContainText('Cerveza Quilmes lata 473')
  await expect(ficha).toContainText('Pack x 6')
  await expect(ficha).toContainText('$5.000')
  await expect(ficha).toContainText('$1.000')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})

// RF-30 RN-15 (hueco 13): V anda sin turno; la lectura llena su campo (no
// avisa «Abrí la caja con F antes de escanear.»).
test('consultor: V sin turno consulta por teclado y por lector', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarCocaCola(page)
  await page.route('**/api/caja/turno', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }),
  )
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText('La caja está cerrada')).toBeVisible()
  const ps = capturarPedidos(page)

  await page.keyboard.press('v')
  const modal = consultor(page)
  await expect(modal).toBeVisible()
  await teclearHumano(modal.getByLabel('Código'), '02')
  await page.keyboard.press('Enter')
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Importe libre')

  await escanearConLector(page, EAN_COCA)
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_COCA)
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Coca-Cola 2.25L')
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  expect(posts(ps)).toEqual([])

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await page.unroute('**/api/caja/turno')
})

// ---------------------------------------------------------------------------
// Revisión F4 de T-PC1-13 (ronda 1).
// ---------------------------------------------------------------------------

const rutaBusqueda = (u: URL) => u.pathname === '/api/caja/busqueda'
const EAN_AGUA = '7798888000013'
const EAN_AGUA_PACK = '7798888000020'
const PRODUCTO_AGUA_PACK_SIN_PRECIO = {
  nombre: 'Agua Mineral Serrana 500 ml',
  referencia: '5001',
  precioCentavos: 80_000,
  codigos: [{ codigo: EAN_AGUA }, { codigo: EAN_AGUA_PACK, unidadesPorPack: 4 }],
}

// RF-34 (revisión F4, punto 1): pack sin precio propio. La ficha de V y la
// fila con código exacto muestran N × unitario, igual que lo que cobra el ticket.
test('F4: pack sin precio propio muestra N × unitario en V y en la búsqueda, y el ticket cobra eso', async ({ page }) => {
  await cajaLista(page)
  await asegurarProducto(page, PRODUCTO_AGUA_PACK_SIN_PRECIO)

  await page.keyboard.press('v')
  const modal = consultor(page)
  await teclearHumano(modal.getByLabel('Código'), EAN_AGUA_PACK)
  await page.keyboard.press('Enter')
  const ficha = modal.getByTestId('ficha-consultor')
  await expect(ficha).toContainText('Agua Mineral Serrana 500 ml')
  await expect(ficha).toContainText('Pack x 4')
  await expect(ficha).toContainText('$3.200')
  await expect(ficha).toContainText('Unidad: $800')
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  await page.keyboard.press('a')
  await panelBusqueda(page).getByLabel('Buscar').fill(EAN_AGUA_PACK)
  await expect(filas(page)).toHaveCount(1)
  await expect(filas(page).first()).toContainText('Pack x 4: $3.200')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.200')
  await expect(page.getByTestId('contador-unidades')).toHaveText('4')
  await cerroBusqueda(page)
  await limpiarTicketSiExiste(page)
})

async function seleccionCampo(page: Page): Promise<[number | null, number | null, number]> {
  return consultor(page)
    .getByLabel('Código')
    .evaluate((el) => {
      const i = el as HTMLInputElement
      return [i.selectionStart, i.selectionEnd, i.value.length] as [number | null, number | null, number]
    })
}

// RF-30 (revisión F4, punto 2): al llegar la ficha o el error el campo queda
// seleccionado y el próximo código tecleado lo reemplaza; lo tecleado
// mientras se esperaba la respuesta no se pisa.
test('F4: V con dos consultas seguidas sin borrar el campo; no pisa lo tecleado mientras espera', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)

  await page.keyboard.press('v')
  const modal = consultor(page)
  const campo = modal.getByLabel('Código')
  const ficha = modal.getByTestId('ficha-consultor')
  await expect(campo).toBeFocused()
  await page.keyboard.type('7793704000928', { delay: 120 })
  await page.keyboard.press('Enter')
  await expect(ficha).toContainText('Yerba Mate Playadito 1 kg')
  await expect.poll(() => seleccionCampo(page)).toEqual([0, 13, 13])

  await page.keyboard.type(EAN_COCA, { delay: 120 })
  await expect(campo).toHaveValue(EAN_COCA)
  await page.keyboard.press('Enter')
  await expect(ficha).toContainText('Coca-Cola 2.25L')

  // Error: también queda seleccionado.
  await page.keyboard.type(EAN_INEXISTENTE, { delay: 120 })
  await expect(campo).toHaveValue(EAN_INEXISTENTE)
  await page.keyboard.press('Enter')
  await expect(modal.getByRole('alert')).toHaveText(TXT_NO_ENCONTRADO)
  await expect.poll(() => seleccionCampo(page)).toEqual([0, 13, 13])

  // Respuesta lenta: lo que se teclea mientras tanto queda y no se selecciona.
  await page.route('**/api/caja/consultor/**', async (r) => {
    await new Promise((res) => setTimeout(res, 800))
    await r.continue()
  })
  await page.keyboard.type('7793704000928', { delay: 120 })
  await page.keyboard.press('Enter')
  await page.keyboard.type('77', { delay: 120 })
  await expect(ficha).toContainText('Yerba Mate Playadito 1 kg')
  await expect(campo).toHaveValue('779370400092877')
  const [ini, fin] = await seleccionCampo(page)
  expect(ini).toBe(fin)
  await page.unroute('**/api/caja/consultor/**')

  expect(ps.filter((p) => p.ruta.startsWith('/api/caja/consultor/') && !p.ruta.endsWith('/extra')).map((p) => p.ruta)).toEqual([
    '/api/caja/consultor/7793704000928',
    `/api/caja/consultor/${EAN_COCA}`,
    `/api/caja/consultor/${EAN_INEXISTENTE}`,
    '/api/caja/consultor/7793704000928',
  ])
  expect(posts(ps)).toEqual([])
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})

// RF-30 RN-15 (revisión F4, punto 4): `v` + EAN + Enter como una sola ráfaga
// del lector (límite de ADR 0013). El consultor recibe el código sin la v,
// con origen lector; ni POST, ni aviso, y el campo Código queda como estaba.
test('F4: v + EAN en una sola ráfaga con turno va al consultor sin la v', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)
  const codigo = page.getByLabel('Código')
  await teclearHumano(codigo, '12')
  await expect(codigo).toHaveValue('12')
  await page.waitForTimeout(200)

  await escanearConLector(page, 'v7791293000011')
  const modal = consultor(page)
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel('Código')).toHaveValue('7791293000011')
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Rexona Desodorante Aerosol')
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  expect(ps.filter((p) => p.ruta.startsWith('/api/caja/consultor/') && !p.ruta.endsWith('/extra')).map((p) => [p.ruta, p.params.get('origen')])).toEqual([
    ['/api/caja/consultor/7791293000011', 'lector'],
  ])
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(codigo).toHaveValue('12')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(posts(ps)).toEqual([])
  await page.keyboard.press('Escape')
  await expect(codigo).toHaveValue('')
})

test('F4: v + EAN en una sola ráfaga sin turno va al consultor sin la v', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarCocaCola(page)
  await page.route('**/api/caja/turno', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }),
  )
  await page.reload()
  await expect(page.getByText('La caja está cerrada')).toBeVisible()
  const ps = capturarPedidos(page)

  await escanearConLector(page, `v${EAN_COCA}`)
  const modal = consultor(page)
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_COCA)
  await expect(modal.getByTestId('ficha-consultor')).toContainText('Coca-Cola 2.25L')
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  await expect(page.getByText('Abrí la caja con F antes de escanear.')).toHaveCount(0)
  expect(ps.filter((p) => p.ruta.startsWith('/api/caja/consultor/') && !p.ruta.endsWith('/extra')).map((p) => [p.ruta, p.params.get('origen')])).toEqual([
    [`/api/caja/consultor/${EAN_COCA}`, 'lector'],
  ])
  expect(posts(ps)).toEqual([])
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await page.unroute('**/api/caja/turno')
})

// RF-27 RN-15 (revisión F4, punto 5): una lectura con la búsqueda abierta
// restaura el campo y la fila seleccionada se conserva, sin buscar de nuevo.
test('F4: la lectura en Búsqueda conserva la fila seleccionada', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)
  // La tecla a tecla (120 ms) es más lenta que la espera de la búsqueda (80 ms): cada prefijo pide, y «yer» ya da las
  // mismas 3 filas. Se espera la respuesta del texto completo para contar los pedidos.
  const completa = page.waitForResponse((r) => {
    const u = new URL(r.url())
    return u.pathname === '/api/caja/busqueda' && u.searchParams.get('texto') === 'yerba'
  })
  await buscar(page, 'm', 'yerba')
  await completa
  await expect(filas(page)).toHaveCount(3)
  await page.keyboard.press('ArrowDown')
  await expect(filas(page).nth(1)).toHaveAttribute('aria-selected', 'true')
  const getsAntes = ps.filter((p) => p.ruta === '/api/caja/busqueda').length

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(panelBusqueda(page).getByLabel('Buscar')).toHaveValue('yerba')
  await page.waitForTimeout(300)
  await expect(filas(page).nth(1)).toHaveAttribute('aria-selected', 'true')
  expect(ps.filter((p) => p.ruta === '/api/caja/busqueda').length).toBe(getsAntes)

  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$6.000')
  await expect(page.getByTestId('ticket-item').filter({ hasText: 'Yerba Mate Playadito 1 kg' })).toHaveCount(1)
  await cerroBusqueda(page)
  await limpiarTicketSiExiste(page)
})

// RF-31 (revisión F4, punto 6): Enter con la búsqueda en vuelo y Esc enseguida
// no suena error ni agrega.
test('F4: Enter en vuelo seguido de Esc no suena error', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)
  await page.route(rutaBusqueda, async (r) => {
    await new Promise((res) => setTimeout(res, 800))
    await r.continue().catch(() => {})
  })
  await page.keyboard.press('a')
  await panelBusqueda(page).getByLabel('Buscar').fill('yerba')
  await page.waitForTimeout(150)
  const antes = await tonosError(page)
  await page.keyboard.press('Enter')
  await page.keyboard.press('Escape')
  await cerroBusqueda(page)
  await page.waitForTimeout(1200)
  expect(await tonosError(page)).toBe(antes)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(posts(ps)).toEqual([])
  await page.unroute(rutaBusqueda)
})

// RNF-03 (revisión F4, punto 7): con la búsqueda en error, Enter la relanza
// y no agrega; el siguiente Enter, con las filas a la vista, agrega.
test('F4: Enter con la búsqueda en error la relanza sin agregar', async ({ page }) => {
  await cajaLista(page)
  const ps = capturarPedidos(page)
  await page.route(rutaBusqueda, (r) => r.abort())
  await buscar(page, 'm', 'yerba')
  await expect(panelBusqueda(page).getByText('Sin conexión con el sistema.')).toBeVisible()
  await page.unroute(rutaBusqueda)

  const antes = await tonosError(page)
  await page.keyboard.press('Enter')
  await expect(filas(page)).toHaveCount(3)
  await expect(panelBusqueda(page).getByText('Sin conexión con el sistema.')).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(posts(ps)).toEqual([])
  expect(await tonosError(page)).toBe(antes)

  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item').first()).toContainText('Yerba Mañanita 500 g')
  await cerroBusqueda(page)
  await limpiarTicketSiExiste(page)
})

// Corrección pc-2-7 (ADR 0028): la búsqueda por nombre se abre con un botón
// visible, sin teclado, y se elige el resultado con el toque. RF-01, RF-27.
test.describe('búsqueda sin teclado', () => {
  test.use({ hasTouch: true })
  test('búsqueda: botón «Buscar por nombre» (40 px, el alto del campo en C-Venta) abre la búsqueda y se agrega con un toque', async ({ page }) => {
    await cajaLista(page)
    await limpiarTicketSiExiste(page)
    const boton = page.getByTestId('boton-buscar-nombre')
    await expect(boton).toBeVisible()
    expect((await boton.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(40)
    await boton.tap()
    await expect(indicador(page)).toHaveText('Modo Búsqueda')
    await panelBusqueda(page).getByLabel('Buscar').fill('yerba')
    await expect(filas(page).first()).toBeVisible()
    await filas(page).first().tap()
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await cerroBusqueda(page)
    await limpiarTicketSiExiste(page)
  })
})
