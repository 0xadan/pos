// T-PC5-03 tanda 3 y T-DIS-18: carteles de ofertas, ahora en la pestaña «Carteles de oferta» de #/etiquetas/carteles, a la que llevan
// el «Cartel» de cada oferta y la selección de Ofertas (RF-16, ADR 0068; CP-73; RN-15, RN-21).
// Dibujos Almacén: OfertasSeleccion, OfertaGuardada, CartelMostrador, CartelVidriera, CartelFiambre, CartelLote,
// CartelLista, CartelNoExiste, CartelError, CartelNoImprimible, CartelSinPermiso, CartelColaLlena, CartelCopiasTope.
// Plan: docs/tareas/T-PC5-03/02-plan-pantalla.md «Tanda 3». Backend e2e con POS_IMPRESORA=falso (los bytes caen en
// <POS_E2E_TMP>/pos-e2e-datos/impresora-falsa.bin). Las ofertas y los productos se arman por API con el Dueño; cada
// producto lleva el sufijo SUF para no chocar con otras specs, y cada prueba termina las ofertas que creó.
import { expect, test, type Page } from '@playwright/test'
import { EAN_COCA, ORIGEN, PIN_E2E, abrirEmparejada, asegurarCocaCola, asegurarTurnoAbierto, escanearConLector, esperarConectada, esperarLetra, irAGestion, leerImpresoraFalsa, limpiarTicketSiExiste, tituloCaja } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 20_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const GS_V_0_72 = Buffer.from([0x1d, 0x76, 0x30, 0x00, 0x48, 0x00])

function diaBA(offsetDias: number): string {
  const f = new Date(Date.now() + offsetDias * 86_400_000)
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(f)
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}

interface Prod {
  id: number
  nombre: string
}
async function producto(page: Page, nombre: string, precio: number, costo: number, extra: Record<string, unknown> = {}): Promise<Prod> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General') ?? cats[0]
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
      ...extra,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { id: number }).id, nombre: nom }
}
async function crearOferta(page: Page, cuerpo: Record<string, unknown>): Promise<{ id: number; titulo: string }> {
  const r = await page.request.post('/api/ofertas', con({ vigencia_desde: instante(-1, false), vigencia_hasta: instante(5, true), ...cuerpo }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number; titulo: string } }).oferta
}
async function terminar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
}
/** 3 por $2.500 de un producto de $1.000 con 500 g de contenido. */
async function porCantidad(page: Page, etiqueta: string): Promise<{ id: number; titulo: string; prod: Prod }> {
  const prod = await producto(page, `Cartel Prod ${etiqueta}`, 100_000, 50_000, { contenido_milesimas: 500, unidad_contenido: 'G' })
  const titulo = `3 ${etiqueta} ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'CANTIDAD', cantidad_minima: 3, precio_centavos: 250_000, items: [{ producto_id: prod.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  return { ...o, prod }
}

interface CartelCola {
  oferta_id: number | null
  copias: number
  estado: string
}
async function cola(page: Page, estado = 'IMPRESA'): Promise<CartelCola[]> {
  const r = await page.request.get(`/api/carteles?estado=${estado}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as CartelCola[]
}
const deOferta = (cs: CartelCola[], id: number | null) => cs.filter((c) => c.oferta_id === id)

async function irALista(page: Page): Promise<void> {
  await irAGestion(page, 'Ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}
const filaDe = (page: Page, titulo: string) => page.locator('[data-testid="oferta-fila"]', { hasText: titulo })
async function abrirCartel(page: Page, titulo: string): Promise<void> {
  await filaDe(page, titulo).getByTestId('oferta-cartel').click()
  await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
  await expect(page.getByTestId('cartel-molde')).toBeVisible()
}
async function captura(nombre: string, page: Page): Promise<void> {
  await test.info().attach(nombre, { body: await page.screenshot(), contentType: 'image/png' })
}
const errorApi = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })

// CP-73 @PC-5 (RF-16): el cartel sale por la cola con GS v 0 y, si la oferta cambió, pide revisar.
test('carteles: CP-73 RF-16 cartel por cantidad sale por la cola con GS v 0 y el cambio de precio pide revisar', async ({ page }) => {
  const consola: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') consola.push(m.text())
  })
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Alfajor')
  try {
    await irALista(page)
    await abrirCartel(page, o.titulo)
    // La vista previa usa las letras propias (la CSP del backend no deja un <style> en línea) y no hay error de CSP.
    await expect.poll(() => page.evaluate(() => document.fonts.check('700 16px CartelSans'))).toBe(true)
    expect(await page.evaluate(() => [...document.fonts].filter((f) => f.family.replace(/["']/g, '').startsWith('Cartel') && f.status === 'loaded').length)).toBeGreaterThanOrEqual(2)
    expect(consola.filter((t) => /Content Security Policy|violates/i.test(t))).toEqual([])
    await page.getByTestId('cartel-medio-mostrador').click()
    await expect(page.getByTestId('cartel-molde')).toContainText('2.500')
    await page.getByTestId('cartel-modelo-estrella').click()
    await expect(page.getByTestId('cartel-molde')).toContainText(/AHORRÁS\s*\$500/)
    await captura('CartelMostrador', page)
    const antes = leerImpresoraFalsa().length
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-impreso')).toContainText('✓ Impreso')
    await captura('CartelImpreso', page)
    expect(leerImpresoraFalsa().subarray(antes).indexOf(GS_V_0_72)).toBeGreaterThanOrEqual(0)
    const hechos = deOferta(await cola(page), o.id)
    expect(hechos).toHaveLength(1)
    expect(hechos[0].copias).toBe(1)

    // Cambia el precio del producto: el cartel que se ve ya no es el vigente.
    const g = (await (await page.request.get(`/api/productos/${o.prod.id}`)).json()) as Record<string, unknown>
    const cuerpo = Object.fromEntries(
      ['referencia', 'nombre', 'marca', 'categoria_id', 'proveedor_id', 'tipo', 'codigo_generico', 'plu', 'costo_centavos', 'precio_kg_centavos', 'margen_estimado_pb', 'contenido_milesimas', 'unidad_contenido'].map((k) => [k, g[k] ?? null]),
    )
    const r = await page.request.put(`/api/productos/${o.prod.id}`, con({ ...cuerpo, precio_venta_centavos: 120_000 }))
    expect(r.status(), await r.text()).toBe(200)
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-error')).toHaveText('La oferta cambió. Revisá el cartel.')
    await expect(page.getByTestId('cartel-molde')).toContainText(/AHORRÁS\s*\$1\.100/)
    await expect(page.getByTestId('cartel-imprimir')).toBeEnabled()
    await captura('CartelDesactualizado', page)
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-impreso')).toBeVisible()
    expect(deOferta(await cola(page), o.id)).toHaveLength(2)
  } finally {
    await terminar(page, o.id)
  }
})

test('carteles: RF-16 Vidriera de a 2 baja un PDF que empieza con %PDF-', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Galletita')
  try {
    await irALista(page)
    await abrirCartel(page, o.titulo)
    await page.getByTestId('cartel-medio-vidriera').click()
    await page.getByTestId('cartel-por-hoja-2').click()
    await expect(page.getByTestId('cartel-guardar-pdf')).toBeEnabled()
    await captura('CartelVidriera', page)
    const [descarga] = await Promise.all([page.waitForEvent('download', { timeout: 60_000 }), page.getByTestId('cartel-guardar-pdf').click()])
    expect(descarga.suggestedFilename()).toBe('carteles.pdf')
    const ruta = await descarga.path()
    const { readFileSync } = await import('node:fs')
    expect(readFileSync(ruta).subarray(0, 5).toString('latin1')).toBe('%PDF-')
  } finally {
    await terminar(page, o.id)
  }
})

test('carteles: RF-16 el lote saltea la venta cruzada y «Quitar de la lista» suelta la selección', async ({ page }) => {
  await abrirEmparejada(page)
  const a = await porCantidad(page, 'Fideo')
  const b = await porCantidad(page, 'Arroz')
  const d1 = await producto(page, 'Cruzada Disp', 100_000, 50_000)
  const d2 = await producto(page, 'Cruzada Comp', 100_000, 50_000)
  const c = await crearOferta(page, {
    titulo: `Cruzada ${SUF}`,
    tipo: 'CRUZADA',
    descuento_centavos: 10_000,
    items: [
      { producto_id: d1.id, cantidad_milesimas: 1000, rol: 'DISPARADOR' },
      { producto_id: d2.id, cantidad_milesimas: 1000, rol: 'COMPLEMENTO' },
    ],
  })
  const ofertas = [a, b, c]
  try {
    await irALista(page)
    await expect(page.getByTestId('ofertas-barra-seleccion')).toHaveCount(0)
    for (const o of ofertas) await filaDe(page, o.titulo).getByTestId('oferta-casilla').check()
    await expect(page.getByTestId('ofertas-elegidas')).toHaveText('3 elegidas')
    await expect(page.getByTestId('lista-de-ofertas')).toHaveCount(0)
    await captura('OfertasSeleccion', page)
    await page.getByTestId('imprimir-carteles').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await expect(page.getByTestId('carteles-elegidas')).toHaveText('3 elegidas')
    await page.getByTestId('cartel-medio-mostrador').click()
    await expect(page.getByTestId('cartel-imprimir')).toHaveText('Imprimir 2 carteles')
    await captura('CartelLote', page)
    await page.getByTestId('cartel-imprimir').click()
    await expect.poll(async () => deOferta(await cola(page), a.id).length + deOferta(await cola(page), b.id).length, { timeout: 60_000 }).toBe(2)
    expect(deOferta(await cola(page), c.id)).toHaveLength(0)
    await expect(page.getByTestId('cartel-pie').getByTestId('cartel-impreso')).toBeVisible()
    await page.getByTestId('carteles-quitar').click()
    await expect(page.getByTestId('carteles-elegidas')).toHaveText('0 elegidas')
  } finally {
    for (const o of ofertas) await terminar(page, o.id)
  }
})

test('carteles: RF-16 «Imprimir lista de ofertas» de la pestaña sale con oferta_id nulo', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Yerba')
  try {
    await page.goto('/#/etiquetas/carteles')
    await expect(page.getByTestId('pestana-carteles')).toBeVisible()
    const antes = deOferta(await cola(page), null).length
    await page.getByTestId('lista-de-ofertas').click()
    await expect(page.getByTestId('lista-pie').getByTestId('cartel-impreso')).toBeVisible()
    await captura('CartelLista', page)
    expect(deOferta(await cola(page), null)).toHaveLength(antes + 1)
  } finally {
    await terminar(page, o.id)
  }
})

// El backend solo deja productos por peso en una venta CRUZADA (400 «Los productos por peso solo van en una venta
// cruzada»), así que el combo se arma con productos por unidad y las `Partes` se completan con page.route como las
// daría un combo de fiambrería (pesable, precio por kilo e importe de 100 g). Lo que se prueba es el dibujo.
test('carteles: RF-16 fiambrería con el precio por kilo y el importe de cada producto', async ({ page }) => {
  await abrirEmparejada(page)
  const jamon = await producto(page, 'Jamón Cartel', 100_000, 70_000)
  const queso = await producto(page, 'Queso Cartel', 100_000, 50_000)
  const titulo = `Picada ${SUF}`
  const o = await crearOferta(page, {
    titulo,
    tipo: 'COMBO',
    precio_centavos: 150_000,
    items: [
      { producto_id: jamon.id, cantidad_milesimas: 1000, rol: 'ITEM' },
      { producto_id: queso.id, cantidad_milesimas: 1000, rol: 'ITEM' },
    ],
  })
  const kilo = [1_200_000, 900_000]
  await page.route(new RegExp(`/api/ofertas/${o.id}/cartel$`), async (r) => {
    const real = await r.fetch()
    const partes = (await real.json()) as { productos: Array<Record<string, unknown>> }
    partes.productos.forEach((p, i) => Object.assign(p, { pesable: true, cantidad_milesimas: 100, precio_normal_centavos: kilo[i], importe_centavos: kilo[i] / 10 }))
    await r.fulfill({ response: real, json: partes })
  })
  try {
    await irALista(page)
    await abrirCartel(page, titulo)
    await page.getByTestId('cartel-medio-vidriera').click()
    await page.getByTestId('cartel-modelo-fiambreria').click()
    const molde = page.getByTestId('cartel-molde')
    await expect(molde).toContainText('$ 12.000 el kilo · 100 g = $ 1.200')
    await expect(molde).toContainText('$ 9.000 el kilo · 100 g = $ 900')
    await expect(page.getByTestId('cartel-orientacion-horizontal')).toBeDisabled()
    await captura('CartelFiambre', page)
  } finally {
    await terminar(page, o.id)
  }
})

// RN-15: en la pestaña de carteles, una lectura del lector se ignora y no llega a ningún ticket.
test('carteles: RN-15 el lector no llega a la caja desde la pestaña de carteles', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  const o = await porCantidad(page, 'Lector')
  try {
    const campo = page.getByLabel('Código')
    await campo.click()
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await irALista(page)
    await abrirCartel(page, o.titulo)
    const antes = await page.getByTestId('cartel-molde').innerHTML()
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('pestana-carteles')).toBeVisible()
    expect(await page.getByTestId('cartel-molde').innerHTML()).toBe(antes)
    await page.evaluate(() => (location.hash = '#/'))
    await expect(tituloCaja(page)).toBeVisible()
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    const t = (await (await page.request.get('/api/caja/ticket')).json()) as { venta: { items: Array<{ cantidad_milesimas: number }> } }
    expect(t.venta.items).toHaveLength(1)
    expect(t.venta.items[0].cantidad_milesimas).toBe(1000)
  } finally {
    await limpiarTicketSiExiste(page)
    await terminar(page, o.id)
  }
})

test('carteles: Esc y Alt+V vuelven de Carteles de oferta a Etiquetas de góndola', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Teclas')
  try {
    await irALista(page)
    await abrirCartel(page, o.titulo)
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/etiquetas$/)
    await page.goto('/#/etiquetas/carteles')
    await expect(page.getByTestId('pestana-carteles')).toBeVisible()
    await page.keyboard.press('Alt+v')
    await expect(page).toHaveURL(/#\/etiquetas$/)
    await expect(page.getByRole('heading', { name: 'Etiquetas y carteles', level: 1 })).toBeVisible()
  } finally {
    await terminar(page, o.id)
  }
})

test('carteles: la ficha tiene «Cartel» y, al guardar una oferta vigente, «Oferta guardada.» con «Imprimir cartel»', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Ficha')
  try {
    await page.goto(`/#/ofertas/${o.id}`)
    await expect(page.getByTestId('oferta-cartel-ficha')).toBeVisible()
    await page.getByTestId('oferta-cartel-ficha').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await expect(page.getByTestId('cartel-molde')).toBeVisible()
    await page.goto(`/#/ofertas/${o.id}`)
    await page.getByTestId('oferta-guardar').click()
    await expect(page.getByTestId('oferta-ok')).toContainText('Oferta guardada.')
    await captura('OfertaGuardada', page)
    await page.getByTestId('oferta-imprimir-cartel').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await expect(page.getByTestId('cartel-molde')).toBeVisible()
  } finally {
    await terminar(page, o.id)
  }
})

test('carteles: errores del backend en el pie y al abrir, y el tope de 10 copias', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Errores')
  try {
    await irALista(page)
    const imprimirPost = (estado: number, codigo: string, mensaje: string) =>
      page.route('**/api/carteles/imprimir*', (r) => r.fulfill({ status: estado, json: errorApi(codigo, mensaje) }))

    // 409 cola_llena: queda el mensaje y se puede reintentar.
    await imprimirPost(409, 'cola_llena', 'Hay 20 carteles en la cola. Imprimí o descartá alguno.')
    await abrirCartel(page, o.titulo)
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-error')).toHaveText('Hay 20 carteles en la cola. Imprimí o descartá alguno.')
    await expect(page.getByTestId('cartel-imprimir')).toBeEnabled()
    await captura('CartelColaLlena', page)
    await page.unroute('**/api/carteles/imprimir*')

    // 409 oferta_no_imprimible: apaga Imprimir.
    await imprimirPost(409, 'oferta_no_imprimible', 'Esa oferta no está activa o ya venció.')
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-error')).toHaveText('Esa oferta no está activa o ya venció.')
    await expect(page.getByTestId('cartel-imprimir')).toBeDisabled()
    await captura('CartelNoImprimible', page)
    await page.unroute('**/api/carteles/imprimir*')
    await irALista(page)

    // 403: apagado.
    await imprimirPost(403, 'sin_permiso', 'Esto lo puede hacer solo el Dueño.')
    await abrirCartel(page, o.titulo)
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-error')).toHaveText('Esto lo puede hacer solo el Dueño.')
    await expect(page.getByTestId('cartel-imprimir')).toBeDisabled()
    await captura('CartelSinPermiso', page)
    await page.unroute('**/api/carteles/imprimir*')
    await irALista(page)

    // Tope de copias.
    await abrirCartel(page, o.titulo)
    for (let i = 0; i < 9; i++) await page.getByTestId('cartel-copias-mas').click()
    await expect(page.getByTestId('cartel-copias-numero')).toHaveText('10')
    await expect(page.getByTestId('cartel-copias-mas')).toBeDisabled()
    await captura('CartelCopiasTope', page)
    await irALista(page)

    // 404 y 500 al abrir.
    const rutaPartes = new RegExp(`/api/ofertas/${o.id}/cartel$`)
    await page.route(rutaPartes, (r) => r.fulfill({ status: 404, json: errorApi('no_existe', 'Esa oferta no existe.') }))
    await filaDe(page, o.titulo).getByTestId('oferta-cartel').click()
    await expect(page.getByTestId('cartel-carga-error')).toContainText('Esa oferta no existe.')
    await expect(page.getByTestId('cartel-imprimir')).toBeDisabled()
    await captura('CartelNoExiste', page)
    await page.unroute(rutaPartes)
    await irALista(page)

    let fallar = true
    await page.route(rutaPartes, (r) => (fallar ? r.fulfill({ status: 500, json: errorApi('error_interno', 'Algo falló. Probá de nuevo.') }) : r.fallback()))
    await filaDe(page, o.titulo).getByTestId('oferta-cartel').click()
    await expect(page.getByTestId('cartel-carga-error')).toContainText('Algo falló. Probá de nuevo.')
    await captura('CartelError', page)
    fallar = false
    await page.getByTestId('cartel-reintentar').click()
    await expect(page.getByTestId('cartel-molde')).toBeVisible()
  } finally {
    await terminar(page, o.id)
  }
})

// RN-21: el Cajero no entra a Ofertas ni a las pestañas de carteles y modelos: solo ve «Etiquetas de góndola».
test('carteles: RN-21 el Cajero no ve carteles', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await porCantidad(page, 'Cajero')
  const nombre = `CajeroCar${SUF}${Math.floor(Math.random() * 1e4)}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario
  const operar = async (id: number, pin: string) => expect((await page.request.post('/api/operador', con({ usuario_id: id, pin }))).status()).toBe(200)
  try {
    await operar(cajero.id, PIN_CAJERO)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)
    for (const ruta of ['#/ofertas', `#/ofertas/${o.id}`]) {
      await page.goto(`/${ruta}`)
      await expect(tituloCaja(page)).toBeVisible()
      for (const t of ['oferta-cartel', 'oferta-cartel-ficha', 'oferta-casilla', 'lista-de-ofertas', 'imprimir-carteles']) await expect(page.getByTestId(t)).toHaveCount(0)
    }
    for (const ruta of ['#/etiquetas/carteles', '#/etiquetas/modelos']) {
      await page.goto(`/${ruta}`)
      await expect(page.getByTestId('pestana-etiquetas')).toBeVisible()
      for (const t of ['pestana-carteles', 'pestana-modelos', 'pestanas-etiquetas', 'lista-de-ofertas']) await expect(page.getByTestId(t)).toHaveCount(0)
    }
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    await operar(lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
    await terminar(page, o.id)
  }
})
