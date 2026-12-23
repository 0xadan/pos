// T-PC5-12 tanda 3 (combos sugeridos y resultado de ofertas): HU-11 @PC-5 «Combo sugerido desde las ventas» (RF-85, RN-25,
// RN-17, RN-21, RN-15, CP-61). Dibujos Almacén: OfertasCombos, CombosSugeridos, CombosCargando, CombosVacio, CombosError,
// CombosBorradorCreado, CombosSolapada, CombosVencida, OfertaResultadoParcial, OfertaResultadoFinal, OfertaResultadoBajoPiso,
// OfertaResultadoSinComision, OfertaResultadoSinVentas, OfertaResultadoError, OfertaBorradorSugerida, OfertaBorradorSinResultado.
// Plan: docs/tareas/T-PC5-12/02-plan-pantalla.md «Tanda 3» y «Condiciones v2» 6 y 7.
//
// Todo con clics (ADR 0028); el teclado solo se usa para simular al lector (RN-15). Las ventas del historial y los cobros van por
// API. Valores exactos calculados a mano con H $1.500/$1.000, P $600/$400 y C $2.000/$1.200 (precio/costo):
//   precio normal 1.500 + 600 + 2.000 = $4.100; costo 1.000 + 400 + 1.200 = $2.600; margen sin oferta $1.500;
//   piso 15 % del costo = $390; descuento máximo seguro = 1.500 − 390 = $1.110; propuesto = mitad = $555 (menos que la mitad de C).
//   6 tickets con H, P y C de 8 con H y P: «6 de 8 · 75,0 %» (6 × 10000 / 8 = 7500 pb).
import { readFileSync } from 'node:fs'
import { expect, test, type Page, type Route } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  irAGestion,
  limpiarTicketSiExiste,
  tituloCaja,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const fixture = <T,>(nombre: string): T => JSON.parse(readFileSync(`src/lib/fixtures/${nombre}.json`, 'utf8')) as T
const MENOS = (pesos: string): RegExp => new RegExp(`[-−]\\s?\\$${pesos}`)

// --- Fechas en Buenos Aires ---
function diaBA(offsetDias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offsetDias * 86_400_000))
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}

// --- Datos por API ---
interface Prod {
  id: number
  nombre: string
  ean: string
}
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}
async function producto(page: Page, nombre: string, precio: number, costo: number): Promise<Prod> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  const nom = `${nombre} ${SUF}${contador}`
  const r = await page.request.post(
    '/api/productos',
    con({ referencia: null, nombre: nom, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: costo, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  contador += 1
  const ean = ean13(`7796${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect([201, 409], await c.text()).toContain(c.status())
  return { id, nombre: nom, ean }
}
interface Trio {
  h: Prod
  p: Prod
  c: Prod
}
/** Hamburguesa $1.500 (costo $1.000), pan $600 ($400) y cheddar $2.000 ($1.200). */
async function trio(page: Page): Promise<Trio> {
  return { h: await producto(page, 'Hamburguesa Combo', 150_000, 100_000), p: await producto(page, 'Pan Combo', 60_000, 40_000), c: await producto(page, 'Cheddar Combo', 200_000, 120_000) }
}
async function ticketActual(page: Page): Promise<{ id: number; total_final_centavos: number; items: Array<{ tipo: string; descripcion: string }> }> {
  const r = await page.request.get('/api/caja/ticket')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { venta: Awaited<ReturnType<typeof ticketActual>> }).venta
}
async function cobrarEfectivoPorAPI(page: Page): Promise<void> {
  const v = await ticketActual(page)
  const r = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: v.total_final_centavos, efectivo_recibido_centavos: v.total_final_centavos }] }))
  expect(r.status(), await r.text()).toBe(200)
}
/** Vende por API un ticket con esos productos, en efectivo. */
async function vender(page: Page, ps: Prod[]): Promise<void> {
  for (const p of ps) {
    const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: p.ean, origen: 'lector', multiplicador: 1 }))
    expect(e.status(), await e.text()).toBe(200)
  }
  await cobrarEfectivoPorAPI(page)
}
/** Historial: 8 tickets con H y P, 6 de ellos también con C. */
async function historial(page: Page, t: Trio): Promise<void> {
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  for (let i = 0; i < 8; i++) await vender(page, i < 6 ? [t.h, t.p, t.c] : [t.h, t.p])
}
async function crearCruzada(page: Page, t: Trio, titulo: string, descuento: number): Promise<number> {
  const r = await page.request.post(
    '/api/ofertas',
    con({
      titulo,
      tipo: 'CRUZADA',
      descuento_centavos: descuento,
      items: [
        { producto_id: t.h.id, cantidad_milesimas: 1000, rol: 'DISPARADOR' },
        { producto_id: t.p.id, cantidad_milesimas: 1000, rol: 'DISPARADOR' },
        { producto_id: t.c.id, cantidad_milesimas: 1000, rol: 'COMPLEMENTO' },
      ],
      vigencia_desde: instante(-1, false),
      vigencia_hasta: instante(30, true),
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number } }).oferta.id
}
async function terminar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
}
// --- UI ---
const captura = async (page: Page, nombre: string): Promise<void> => {
  await test.info().attach(nombre, { body: await page.screenshot(), contentType: 'image/png' })
}
async function irALista(page: Page): Promise<void> {
  // Desde dentro de Gestión no hay botón «Gestión»: se vuelve a la lista por la dirección.
  if (/#\/ofertas/.test(page.url())) await page.goto('/#/ofertas')
  else await irAGestion(page, 'Ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}
/** Desde la lista: clic en «Combos sugeridos». */
async function irACombos(page: Page): Promise<void> {
  await irALista(page)
  await page.getByTestId('ofertas-combos').click()
  await expect(page).toHaveURL(/#\/ofertas\/combos$/)
  await expect(page.getByTestId('combos')).toBeVisible()
}
const claveDe = (t: Trio): string => `${t.h.id},${t.p.id}>${t.c.id}`
const filaDe = (page: Page, t: Trio) => page.locator(`[data-testid="combo-fila"][data-clave="${claveDe(t)}"]`)
async function irAFicha(page: Page, id: number): Promise<void> {
  await page.goto('/#/ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
  await page.goto(`/#/ofertas/${id}`)
  await expect(page.getByTestId('oferta-titulo')).toBeVisible()
}
async function aCaja(page: Page): Promise<void> {
  await page.goto('/')
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

// --- Cajero (RN-21, AD-12) ---
async function crearCajero(page: Page): Promise<{ id: number }> {
  const nombre = `CajeroCb${SUF}${Math.floor(Math.random() * 1e4)}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { usuario: { id: number } }).usuario.id }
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

interface SugerenciaAPI {
  titulo: string
  disparadores: Array<{ producto_id: number }>
  complemento: { producto_id: number }
  tickets_grupo: number
  tickets_disparadores: number
  frecuencia_pb: number
  descuento_maximo_seguro_centavos: number
  descuento_propuesto_centavos: number
  oferta_existente_id: number | null
  solapa_con_oferta_id?: number | null
  aceptable?: boolean
}
async function sugerenciaAPI(page: Page, t: Trio): Promise<SugerenciaAPI> {
  const r = await page.request.get('/api/ofertas/sugerencias')
  expect(r.status()).toBe(200)
  const lista = ((await r.json()) as { sugerencias: SugerenciaAPI[] }).sugerencias
  const s = lista.find((x) => x.disparadores.map((d) => d.producto_id).join(',') === `${t.h.id},${t.p.id}` && x.complemento.producto_id === t.c.id)
  if (!s) throw new Error('la sugerencia H + P → C no está entre las primeras 20: subir los tickets del historial')
  return s
}

// HU-11 @PC-5 «Combo sugerido desde las ventas», CP-61, RF-85 a y b, RN-25, RN-17 (dibujos OfertasCombos, CombosSugeridos,
// CombosBorradorCreado, OfertaBorradorSugerida, OfertaBorradorSinResultado).
test('combos: HU-11 CP-61 de las ventas al borrador, sin tocar la caja, y «Guardar y activar» la enciende', async ({ page }) => {
  const fuera: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!(u.startsWith(ORIGEN + '/') || u.startsWith('data:') || u.startsWith('blob:')) || new URL(u).pathname.startsWith('/api/ia')) fuera.push(u)
  })
  await abrirEmparejada(page)
  const t = await trio(page)
  await historial(page, t)
  let ofertaId = 0
  try {
    await irALista(page)
    await captura(page, 'OfertasCombos')
    await page.getByTestId('ofertas-combos').click()
    await expect(page).toHaveURL(/#\/ofertas\/combos$/)
    const fila = filaDe(page, t)
    await expect(fila).toBeVisible()
    await expect(page.getByTestId('tabla-combos')).toContainText(/Se llevan juntos.*Aguanta hasta.*Sugerido/) // lienzo 64be: cabeceras nuevas

    // Valores exactos calculados a mano (ver arriba) y los mismos que muestra la pantalla.
    const s = await sugerenciaAPI(page, t)
    expect(s).toMatchObject({ tickets_grupo: 6, tickets_disparadores: 8, frecuencia_pb: 7500, descuento_maximo_seguro_centavos: 111_000, descuento_propuesto_centavos: 55_500 })
    await expect(fila.getByTestId('combo-titulo')).toHaveText(`${t.h.nombre} + ${t.p.nombre} → ${t.c.nombre}`)
    await expect(fila.getByTestId('combo-tickets')).toHaveText('6 de 8 · 75,0 %')
    await expect(fila.getByTestId('combo-maximo')).toHaveText('$1.110')
    await expect(fila.getByTestId('combo-propuesto')).toHaveText('$555')
    await expect(fila.getByTestId('combo-insignia')).toHaveCount(0)
    await captura(page, 'CombosSugeridos')

    // «Crear borrador»: el cuerpo lleva solo ids, en el orden de la sugerencia.
    const pedido = page.waitForRequest((r) => r.url().endsWith('/api/ofertas/sugerencias/aceptar') && r.method() === 'POST')
    const respuesta = page.waitForResponse((r) => r.url().endsWith('/api/ofertas/sugerencias/aceptar'))
    await fila.getByTestId('combo-crear').click()
    expect((await pedido).postDataJSON()).toEqual({ disparadores: [t.h.id, t.p.id], complemento_id: t.c.id })
    const resp = await respuesta
    expect(resp.status()).toBe(201)
    const creada = ((await resp.json()) as { oferta: { id: number; tipo: string; estado: string; origen: string; descuento_centavos: number } }).oferta
    ofertaId = creada.id
    expect(creada).toMatchObject({ tipo: 'CRUZADA', estado: 'BORRADOR', origen: 'SUGERIDA', descuento_centavos: 55_500 })
    await expect(page.getByTestId('combos-aviso-texto')).toHaveText('Borrador creado.')
    await expect(page).toHaveURL(/#\/ofertas\/combos$/) // se queda en la lista
    await expect(filaDe(page, t).getByTestId('combo-ver')).toBeVisible()
    await expect(filaDe(page, t).getByTestId('combo-crear')).toHaveCount(0)
    await captura(page, 'CombosBorradorCreado')

    // La caja no cambia: un borrador no ofrece nada ni deja ajuste.
    await aCaja(page)
    await escanearConLector(page, t.h.ean)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    await escanearConLector(page, t.p.ean)
    await expect(page.getByTestId('ticket-total')).toHaveText('$2.100')
    await expect(page.getByTestId('tarjeta-cruzada')).toHaveCount(0)
    await expect(page.getByTestId('cruzada-texto')).toHaveCount(0)
    expect((await ticketActual(page)).items.filter((i) => i.tipo === 'AJUSTE')).toEqual([])
    await limpiarTicketSiExiste(page)

    // «Ver oferta» abre la ficha en «Borrador» con el simulador (OfertaBorradorSugerida).
    await page.goto('/#/ofertas/combos')
    await filaDe(page, t).getByTestId('combo-ver').click()
    await expect(page).toHaveURL(new RegExp(`#/ofertas/${ofertaId}$`))
    await expect(page.getByTestId('oferta-estado-ficha')).toHaveText('Borrador')
    await expect(page.getByTestId('oferta-pestanas-simulador')).toHaveAttribute('aria-selected', 'true')
    await expect(page.getByTestId('sim-margen')).toBeVisible()
    await captura(page, 'OfertaBorradorSugerida')
    await page.getByTestId('oferta-pestanas-resultado').click()
    await expect(page.getByTestId('res-error-texto')).toHaveText('Esa oferta todavía es un borrador: no tiene resultado.')
    await expect(page.getByTestId('res-reintentar')).toHaveCount(0)
    await captura(page, 'OfertaBorradorSinResultado')

    // «Guardar y activar»: ahora la caja ofrece la venta cruzada.
    await page.getByTestId('oferta-pestanas-simulador').click()
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toContainText('✓ Oferta guardada.')
    await aCaja(page)
    await escanearConLector(page, t.h.ean)
    await escanearConLector(page, t.p.ean)
    await expect(page.getByTestId('tarjeta-cruzada')).toBeVisible()
    await expect(page.getByTestId('cruzada-texto')).toContainText(t.c.nombre)
    expect(fuera, 'ningún pedido sale del origen ni va a /api/ia').toEqual([])
  } finally {
    await limpiarTicketSiExiste(page)
    if (ofertaId > 0) await terminar(page, ofertaId)
  }
})

// RF-85 b, RN-25, RN-17: la ficha de una venta cruzada vigente abre en «Resultado» con el importe exacto de lo vendido.
// Venta: H $1.500 + P $600 + C $2.000 − $500 de la oferta = $3.600; costo $2.600; ganancia $1.000; efectivo: sin comisión.
// Solo C: $2.000 − $500 = $1.500, costo $1.200, ganancia $300.
test('combos: RF-85 b el Resultado real de una cruzada: «Va dejando $1.000» y, al terminarla, «La oferta dejó»', async ({ page }) => {
  await abrirEmparejada(page)
  const t = await trio(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const id = await crearCruzada(page, t, `Cheddar con $500 menos ${SUF}`, 50_000)
  try {
    await aCaja(page)
    await escanearConLector(page, t.h.ean)
    await escanearConLector(page, t.p.ean)
    await expect(page.getByTestId('tarjeta-cruzada')).toBeVisible()
    await page.getByTestId('cruzada-agregar').click()
    await expect(page.getByTestId('ticket-total')).toHaveText('$3.600')
    await cobrarEfectivoPorAPI(page)

    await irAFicha(page, id)
    await expect(page.getByTestId('oferta-pestanas-resultado')).toHaveAttribute('aria-selected', 'true')
    await expect(page.getByTestId('res-rotulo')).toHaveText('Va dejando')
    await expect(page.getByTestId('res-cifra')).toContainText('$1.000')
    await expect(page.getByTestId('res-insignia-estado')).toContainText('Parcial')
    await expect(page.getByTestId('res-fila-avisos')).toContainText('1 de 1')
    await expect(page.getByTestId('res-fila-ventas')).toContainText('1')
    await expect(page.getByTestId('res-fila-vendido')).toContainText('$3.600')
    await expect(page.getByTestId('res-fila-costo')).toContainText('$2.600')
    await expect(page.getByTestId('res-fila-ganancia')).toContainText('$1.000')
    await expect(page.getByTestId('res-solo-ofrecido')).toContainText('$300')
    await captura(page, 'OfertaResultadoParcial')

    await page.getByTestId('oferta-terminar').click()
    await page.getByTestId('oferta-terminar-confirmar').click()
    await expect(page.getByTestId('res-rotulo')).toHaveText('La oferta dejó')
    await expect(page.getByTestId('res-insignia-estado')).toContainText('Final')
    await expect(page.getByTestId('res-cifra')).toContainText('$1.000')
  } finally {
    await terminar(page, id)
    await limpiarTicketSiExiste(page)
  }
})

// Condición 6: el doble clic real manda un solo POST; un segundo intento sobre la misma sugerencia da el mensaje del servidor tal cual.
test('combos: condición 6 el doble clic en «Crear borrador» manda un solo POST y repetir la sugerencia muestra sugerencia_ya_aceptada', async ({ page }) => {
  await abrirEmparejada(page)
  const t = await trio(page)
  await historial(page, t)
  let posts = 0
  await page.route(/\/api\/ofertas\/sugerencias\/aceptar$/, async (r: Route) => {
    if (r.request().method() === 'POST') posts += 1
    await r.fallback()
  })
  let id = 0
  try {
    await irACombos(page)
    const fila = filaDe(page, t)
    await expect(fila.getByTestId('combo-crear')).toBeVisible()
    await fila.getByTestId('combo-crear').dblclick()
    await expect(page.getByTestId('combos-aviso-texto')).toHaveText('Borrador creado.')
    await page.waitForTimeout(500)
    expect(posts, 'un solo POST con doble clic').toBe(1)
    id = (await sugerenciaAPI(page, t)).oferta_existente_id ?? 0
    expect(id).toBeGreaterThan(0)

    // Segundo intento por API: 409 con el mensaje del servidor; la pantalla lo muestra tal cual al pedir lo mismo.
    const cuerpo = { disparadores: [t.h.id, t.p.id], complemento_id: t.c.id }
    const otra = await page.request.post('/api/ofertas/sugerencias/aceptar', con(cuerpo))
    expect(otra.status()).toBe(409)
    const err = ((await otra.json()) as { error: { codigo: string; mensaje: string } }).error
    expect(err.codigo).toBe('sugerencia_ya_aceptada')
    // La pantalla vieja (con la fila todavía en «Crear borrador») recibe el mismo 409.
    await page.route(/\/api\/ofertas\/sugerencias$/, async (r: Route) => {
      const real = await r.fetch()
      const j = (await real.json()) as { sugerencias: SugerenciaAPI[] }
      for (const x of j.sugerencias)
        if (x.oferta_existente_id === id) {
          x.oferta_existente_id = null
          x.solapa_con_oferta_id = null
          x.aceptable = true
        }
      return r.fulfill({ response: real, json: j })
    })
    await irACombos(page)
    await filaDe(page, t).getByTestId('combo-crear').click()
    await expect(page.getByTestId('combos-aviso-texto')).toHaveText(err.mensaje)
    await expect(page.getByTestId('combos-aviso-texto')).not.toHaveText('Borrador creado.')
    expect(posts).toBe(2)
  } finally {
    if (id > 0) await terminar(page, id)
  }
})

// Estados del dibujo de la lista con page.route (CombosSugeridos con las 7 filas, Cargando, Vacio, Error, Solapada, Vencida).
test('combos: estados del dibujo con page.route (7 filas, Cargando, Vacío, Error, Solapada, Vencida)', async ({ page }) => {
  await abrirEmparejada(page)
  const lista = fixture<{ sugerencias: unknown[] }>('combos')
  const GET = '**/api/ofertas/sugerencias'
  const POST = '**/api/ofertas/sugerencias/aceptar'
  const conGET = async (resp: (n: number) => Promise<object | null>): Promise<{ n: () => number }> => {
    let n = 0
    await page.route(GET, async (r: Route) => {
      n += 1
      const j = await resp(n)
      if (j === null) return r.fulfill({ status: 500, json: { error: { codigo: 'interno', mensaje: 'Algo falló.' } } })
      return r.fulfill({ json: j })
    })
    return { n: () => n }
  }
  const nueva = async (): Promise<void> => {
    await page.unrouteAll({ behavior: 'ignoreErrors' })
  }

  // Siete filas del dibujo.
  await conGET(async () => lista)
  await irACombos(page)
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)
  await expect(page.getByTestId('combo-sin-margen')).toBeDisabled()
  await expect(page.getByTestId('combo-ver')).toHaveCount(2)
  await expect(page.getByTestId('combo-crear')).toHaveCount(4)
  await expect(page.getByTestId('combo-tickets').first()).toHaveText('35 de 120 · 29,2 %')
  await captura(page, 'CombosSugeridos')

  // Cargando: la respuesta espera hasta soltarla.
  await nueva()
  let soltar: () => void = () => {}
  const compuerta = new Promise<void>((ok) => (soltar = ok))
  await conGET(async () => {
    await compuerta
    return lista
  })
  await page.goto('/#/ofertas')
  await irACombos(page)
  await expect(page.getByTestId('combos-cargando')).toContainText('Cargando…')
  await captura(page, 'CombosCargando')
  soltar()
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)

  // Vacío.
  await nueva()
  await conGET(async () => ({ ...lista, sugerencias: [] }))
  await page.goto('/#/ofertas')
  await irACombos(page)
  await expect(page.getByTestId('combos-vacio')).toContainText('Todavía no hay combos para sugerir.')
  await captura(page, 'CombosVacio')

  // Error: «Reintentar» hace un solo GET.
  await nueva()
  const gets = await conGET(async (n) => (n === 1 ? null : lista))
  await page.goto('/#/ofertas')
  await irACombos(page)
  await expect(page.getByTestId('combos-error')).toContainText('No se pudieron cargar los combos sugeridos.')
  await captura(page, 'CombosError')
  expect(gets.n()).toBe(1)
  await page.getByTestId('combos-reintentar').click()
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)
  expect(gets.n()).toBe(2)

  // Solapada: el mensaje del 409 tal cual, sin ✕ ni botón.
  await nueva()
  const MSG_SOLAPA = 'Uno de esos productos ya está en otra oferta vigente: «Combo mate: yerba + azúcar a $5.500».'
  await conGET(async () => lista)
  await page.route(POST, (r) => r.fulfill({ status: 409, json: { error: { codigo: 'oferta_solapada', mensaje: MSG_SOLAPA } } }))
  await page.goto('/#/ofertas')
  await irACombos(page)
  await page.getByTestId('combo-crear').first().click()
  await expect(page.getByTestId('combos-aviso-texto')).toHaveText(MSG_SOLAPA)
  await expect(page.getByTestId('combos-actualizar')).toHaveCount(0)
  await expect(page.getByTestId('combos-ver-creada')).toHaveCount(0)
  await expect(page.getByTestId('combo-crear').first()).toBeEnabled()
  await captura(page, 'CombosSolapada')

  // Vencida: «Actualizar» vuelve a pedir la lista (con «Cargando…») y borra el aviso.
  await nueva()
  const MSG_VENCIDA = 'Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.'
  const g2 = await conGET(async () => lista)
  await page.route(POST, (r) => r.fulfill({ status: 409, json: { error: { codigo: 'sugerencia_vencida', mensaje: MSG_VENCIDA } } }))
  await page.goto('/#/ofertas')
  await irACombos(page)
  await page.getByTestId('combo-crear').first().click()
  await expect(page.getByTestId('combos-aviso-texto')).toHaveText(MSG_VENCIDA)
  await expect(page.getByTestId('combos-actualizar')).toBeVisible()
  await captura(page, 'CombosVencida')
  await expect.poll(g2.n).toBe(2) // al entrar y el refresco silencioso tras el 409
  const antes = g2.n()
  await page.getByTestId('combos-actualizar').click()
  await expect(page.getByTestId('combos-aviso')).toHaveCount(0)
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)
  expect(g2.n()).toBe(antes + 1)
})

// Estados del dibujo de la pestaña «Resultado» con page.route sobre una oferta real vigente (el panel solo muestra lo que
// manda el backend): Parcial, Final, BajoPiso, SinComision, SinVentas, Error.
test('combos: estados del Resultado con page.route (Parcial, Final, BajoPiso, SinComision, SinVentas, Error)', async ({ page }) => {
  await abrirEmparejada(page)
  const t = await trio(page)
  const id = await crearCruzada(page, t, `Resultado simulado ${SUF}`, 50_000)
  const fx = fixture<Record<string, Record<string, unknown>>>('resultadoOferta')
  const RES = new RegExp(`/api/ofertas/${id}/resultado$`)
  const servir = async (clave: string): Promise<void> => {
    await page.unrouteAll({ behavior: 'ignoreErrors' })
    await page.route(RES, (r) => r.fulfill({ json: { ...fx[clave], oferta_id: id, estado: 'ACTIVA' } }))
    await irAFicha(page, id)
    await expect(page.getByTestId('oferta-pestanas-resultado')).toHaveAttribute('aria-selected', 'true')
  }
  try {
    await servir('parcial')
    await expect(page.getByTestId('res-rotulo')).toHaveText('Va dejando')
    await expect(page.getByTestId('res-cifra')).toContainText('$10.150')
    await expect(page.getByTestId('res-fila-avisos')).toContainText('12 de 31')
    await expect(page.getByTestId('res-fila-comisiones')).toContainText(MENOS('650'))
    await expect(page.getByTestId('res-solo-ofrecido')).toContainText(MENOS('710'))
    await captura(page, 'OfertaResultadoParcial')

    await servir('final')
    await expect(page.getByTestId('res-rotulo')).toHaveText('La oferta dejó')
    await expect(page.getByTestId('res-insignia-estado')).toContainText('Final')
    await expect(page.getByTestId('res-insignia-costo')).toHaveText('Costo estimado')
    await expect(page.getByTestId('res-fila-costo')).toContainText('Costo estimado')
    await expect(page.getByTestId('res-cifra')).toContainText('$14.150')
    await captura(page, 'OfertaResultadoFinal')

    await servir('bajoPiso')
    await expect(page.getByTestId('res-cifra')).toHaveAttribute('data-bajo-piso', 'true')
    await expect(page.getByTestId('res-bajo-piso')).toHaveText('! Bajo el piso')
    await expect(page.getByTestId('res-fila-minimo')).toContainText('$19.500')
    await captura(page, 'OfertaResultadoBajoPiso')

    await servir('sinComision')
    await expect(page.getByTestId('res-avisos-comision')).toContainText('La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.')
    await captura(page, 'OfertaResultadoSinComision')
    await page.getByTestId('res-cargar-comisiones').click()
    await expect(page).toHaveURL(/#\/configuracion\/cuentas-de-cobro$/)

    await servir('sinVentas')
    await expect(page.getByTestId('res-vacio')).toContainText('Todavía no tuvo ventas.')
    await captura(page, 'OfertaResultadoSinVentas')

    // Error: «Reintentar» pide el resultado de nuevo, una sola vez.
    await page.unrouteAll({ behavior: 'ignoreErrors' })
    let n = 0
    await page.route(RES, (r) => {
      n += 1
      if (n === 1) return r.fulfill({ status: 500, json: { error: { codigo: 'interno', mensaje: 'Algo falló.' } } })
      return r.fulfill({ json: { ...fx.parcial, oferta_id: id, estado: 'ACTIVA' } })
    })
    await irAFicha(page, id)
    await expect(page.getByTestId('res-error-texto')).toHaveText('Algo falló. Probá de nuevo.')
    await captura(page, 'OfertaResultadoError')
    // Condición 2 (falla cerrado): sin saber si tuvo ventas, la ficha vigente no deja guardar.
    await expect(page.getByTestId('oferta-guardar')).toBeDisabled()
    await expect(page.getByText('No pudimos ver si ya tuvo ventas. Probá de nuevo.')).toBeVisible()
    expect(n).toBe(1)
    await page.getByTestId('res-reintentar').click()
    await expect(page.getByTestId('res-rotulo')).toHaveText('Va dejando')
    expect(n).toBe(2)
  } finally {
    await terminar(page, id)
  }
})

// RN-21, AD-12: el Cajero no entra a combos y no sale ningún pedido a la API de sugerencias.
test('combos: RN-21 el Cajero en #/ofertas/combos vuelve a la caja y no pide /api/ofertas/sugerencias', async ({ page }) => {
  await abrirEmparejada(page)
  const cajero = await crearCajero(page)
  try {
    await operarComo(page, cajero.id, PIN_CAJERO)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    const pedidos: string[] = []
    page.on('request', (r) => {
      if (/^\/api\/ofertas(\/|$)/.test(new URL(r.url()).pathname)) pedidos.push(`${r.method()} ${r.url()}`)
    })
    await page.goto('/#/ofertas/combos')
    await expect(tituloCaja(page)).toBeVisible()
    await expect(page.getByTestId('combos')).toHaveCount(0)
    await expect(page.getByTestId('tabla-combos')).toHaveCount(0)
    expect(pedidos, 'el Cajero no pide la API de ofertas').toEqual([])
  } finally {
    await restaurarDueno(page)
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})

// RN-15: en combos el lector no hace nada: ningún POST y la tabla queda igual.
test('combos: RN-15 el lector en combos no manda ningún POST ni cambia la tabla', async ({ page }) => {
  await abrirEmparejada(page)
  const lista = fixture<{ sugerencias: unknown[] }>('combos')
  await page.route('**/api/ofertas/sugerencias', (r) => r.fulfill({ json: lista }))
  await irACombos(page)
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)
  const textoAntes = await page.getByTestId('tabla-combos').innerText()
  const posts: string[] = []
  page.on('request', (r) => {
    if (r.method() !== 'GET') posts.push(`${r.method()} ${r.url()}`)
  })
  await escanearConLector(page, '7790895000997')
  await page.waitForTimeout(400)
  expect(posts).toEqual([])
  await expect(page.getByTestId('combo-fila')).toHaveCount(7)
  expect(await page.getByTestId('tabla-combos').innerText()).toBe(textoAntes)
  await expect(page).toHaveURL(/#\/ofertas\/combos$/)
  await expect(page.getByTestId('combos-aviso')).toHaveCount(0)
})
