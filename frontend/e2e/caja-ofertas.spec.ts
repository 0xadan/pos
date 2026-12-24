// T-PC5-01 tanda 3 (ofertas en la caja): la oferta se aplica en el ticket, la tarjeta de venta cruzada, el ajuste que no se
// quita a mano y la devolución de una oferta. HU-11 @PC-5 (RF-84, RN-25, RN-18, RN-15, CP-26, CP-59, CP-61).
// Dibujos Almacén: CajaOferta, CajaOferta1920, CajaCruzada, CajaCruzada1920, CajaCruzadaPesable, CajaCruzadaAplicada,
// CajaCruzadaConCliente, CajaOfertaSupr, CajaOfertaNetoCero, DevolucionOferta. Plan: docs/tareas/T-PC5-01/02-plan.md
// «Tanda 3: caja» + «Cambios de la Parada 1 (v2)» (AD-2, AD-3, AD-7, AD-8, O5).
//
// Contrato de pantalla (data-testid del plan): tarjeta-cruzada, cruzada-texto, cruzada-agregar, cruzada-cerrar; el ajuste de
// oferta es un `ticket-item` con data-oferta="true" y data-tipo="AJUSTE", sin `quitar-item` ni insignia «AJUSTE». Las ofertas
// se arman por API con el Dueño; los productos son propios de cada prueba (sufijo SUF, AD-4 de ofertas: sin solapes) y cada
// prueba termina las ofertas que creó. Ningún pedido sale de ORIGEN (CP-61).
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  ORIGEN_WS,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  contarTonosOk,
  elegirMedio,
  escanearConLector,
  esperarConectada,
  filaUltimo,
  limpiarTicketSiExiste,
  tonosError,
  tonosOk,
  TITULO_COBRO,
} from './ayudas'
import { abrirDevolucion, confirmarDevolucion, elegirMotivo, modalVentas, sumarDevolucion } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const MENOS = (pesos: string): RegExp => new RegExp(`[-−]\\s?\\$${pesos}`)
const MSG_NETO_CERO = 'Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero.'
const MSG_AJUSTE_SUPR = 'El descuento de la oferta se quita solo: sacá el producto que lo da.'

// --- Datos por API ---
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}
interface Prod {
  id: number
  nombre: string
  ean: string
}
async function categoriaGeneral(page: Page): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  return cat.id
}
/** Producto NORMAL con precio y costo explícitos y un EAN propio. */
async function producto(page: Page, nombre: string, precio: number, costo: number): Promise<Prod> {
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({ referencia: null, nombre: nom, marca: null, categoria_id: await categoriaGeneral(page), proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: costo, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  contador += 1
  const ean = ean13(`7797${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect([201, 409], await c.text()).toContain(c.status())
  return { id, nombre: nom, ean }
}
/** Producto PESABLE con PLU propio (reintenta con otro si el PLU está tomado). Entre 200 y 349: de 350 para arriba
 * hay PLU fijos de otras specs del mismo backend (350, 377 a 379, 381 a 384, 392) que lo tomarían por suyo. */
async function pesable(page: Page, nombre: string, precioKg: number, costoKg: number): Promise<Prod & { plu: number }> {
  const nom = `${nombre} ${SUF}`
  for (let i = 0; i < 8; i++) {
    const plu = 200 + ((Date.now() + i * 7) % 150)
    const r = await page.request.post(
      '/api/productos',
      con({ referencia: null, nombre: nom, marca: null, categoria_id: await categoriaGeneral(page), proveedor_id: null, tipo: 'PESABLE', codigo_generico: null, plu, costo_centavos: costoKg, precio_venta_centavos: null, precio_kg_centavos: precioKg, margen_estimado_pb: null }),
    )
    if (r.status() === 201) return { id: ((await r.json()) as { id: number }).id, nombre: nom, ean: '', plu }
  }
  throw new Error('no se pudo dar de alta el pesable con PLU libre')
}

function diaBA(offsetDias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offsetDias * 86_400_000))
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}
interface Rol {
  p: Prod
  cantidad: number
  rol: 'ITEM' | 'DISPARADOR' | 'COMPLEMENTO'
}
async function crearOferta(page: Page, titulo: string, tipo: 'CANTIDAD' | 'CRUZADA', items: Rol[], extra: Record<string, unknown>): Promise<number> {
  const r = await page.request.post(
    '/api/ofertas',
    con({
      titulo,
      tipo,
      items: items.map((i) => ({ producto_id: i.p.id, cantidad_milesimas: i.cantidad, rol: i.rol })),
      vigencia_desde: instante(-1, false),
      vigencia_hasta: instante(30, true),
      ...extra,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number } }).oferta.id
}
async function terminarOfertas(page: Page, ids: number[]): Promise<void> {
  for (const id of ids) await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
}

// --- Caja ---
async function prepararCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await contarTonosOk(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}
const filas = (page: Page) => page.getByTestId('ticket-item')
const filaAjusteOferta = (page: Page) => page.locator('[data-testid="ticket-item"][data-oferta="true"]')
const total = (page: Page) => page.getByTestId('ticket-total')
const tarjeta = (page: Page) => page.getByTestId('tarjeta-cruzada')
async function escanear(page: Page, ean: string, totalEsperado?: string): Promise<void> {
  await escanearConLector(page, ean)
  if (totalEsperado !== undefined) await expect(total(page)).toHaveText(totalEsperado)
}
async function captura(page: Page, nombre: string): Promise<void> {
  await test.info().attach(nombre, { body: await page.screenshot(), contentType: 'image/png' })
}
async function ticketActual(page: Page): Promise<{ id: number; total_final_centavos: number; items: Array<{ id: number; oferta_id: number | null; tipo: string; descripcion: string; cantidad_milesimas: number }> }> {
  const r = await page.request.get('/api/caja/ticket')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { venta: Awaited<ReturnType<typeof ticketActual>> }).venta
}
async function cobrarEfectivoPorAPI(page: Page): Promise<number> {
  const v = await ticketActual(page)
  const r = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: v.total_final_centavos, efectivo_recibido_centavos: v.total_final_centavos }] }))
  expect(r.status(), await r.text()).toBe(200)
  return v.id
}
/** Cuenta los POST a `…/aviso/mostrado` y `…/aviso/aceptado`. */
async function contarAvisos(page: Page): Promise<{ mostrado: () => number; aceptado: () => number }> {
  let mostrado = 0
  let aceptado = 0
  await page.route(/\/api\/caja\/ofertas\/aviso\/(mostrado|aceptado)$/, async (ruta) => {
    if (ruta.request().method() === 'POST') {
      if (ruta.request().url().endsWith('/mostrado')) mostrado += 1
      else aceptado += 1
    }
    await ruta.fallback()
  })
  return { mostrado: () => mostrado, aceptado: () => aceptado }
}

/** Cruzada de las hamburguesas (dibujos CajaCruzada*): 4 hamburguesas + pan, 100 g de cheddar con $300 menos. */
async function armarCruzadaPesable(page: Page) {
  const hamb = await producto(page, 'Hamburguesa', 150_000, 100_000)
  const pan = await producto(page, 'Pan', 60_000, 40_000)
  const cheddar = await pesable(page, 'Cheddar', 1_300_000, 700_000)
  const titulo = `Hamburguesa + pan: 100 g de cheddar con $300 menos ${SUF}`
  const id = await crearOferta(page, titulo, 'CRUZADA', [{ p: hamb, cantidad: 4000, rol: 'DISPARADOR' }, { p: pan, cantidad: 1000, rol: 'DISPARADOR' }, { p: cheddar, cantidad: 100, rol: 'COMPLEMENTO' }], { descuento_centavos: 30_000 })
  return { hamb, pan, cheddar, titulo, id }
}
async function llenarDisparadores(page: Page, d: { hamb: Prod; pan: Prod }): Promise<void> {
  await escanear(page, d.hamb.ean, '$1.500')
  await escanear(page, d.hamb.ean, '$3.000')
  await escanear(page, d.hamb.ean, '$4.500')
  await escanear(page, d.hamb.ean, '$6.000')
  await expect(tarjeta(page)).toHaveCount(0)
  await escanear(page, d.pan.ean, '$6.600')
}

// HU-11 «La oferta se aplica en caja», CP-26, RF-84, RN-25 (CajaOferta, CajaOferta1920): 2 yogures a $3.500.
test('caja con oferta: 2 yogures → línea «$2.100 c/u $4.200», ajuste «− $700» y total $3.500 (CP-26)', async ({ page }) => {
  await prepararCaja(page)
  const yogur = await producto(page, 'Tregar Yogur Bebible 900ml', 210_000, 110_000)
  const oferta = await crearOferta(page, `2 Yogures a $3.500 ${SUF}`, 'CANTIDAD', [{ p: yogur, cantidad: 1000, rol: 'ITEM' }], { precio_centavos: 350_000, cantidad_minima: 2 })
  try {
    await escanear(page, yogur.ean, '$2.100')
    await expect(filaAjusteOferta(page)).toHaveCount(0)
    await escanear(page, yogur.ean, '$3.500')
    await expect(filas(page)).toHaveCount(2)
    // CP-26 RF-84: la línea y, pegado debajo, el ajuste de la oferta.
    const linea = filas(page).nth(0)
    await expect(linea).toContainText(yogur.nombre)
    await expect(linea).toContainText('$2.100 c/u')
    await expect(linea).toContainText('$4.200')
    const ajuste = filaAjusteOferta(page)
    await expect(ajuste).toHaveCount(1)
    await expect(filas(page).nth(1)).toHaveAttribute('data-oferta', 'true')
    await expect(ajuste).toContainText(/Oferta: 2 Yogures/)
    await expect(ajuste).toContainText(MENOS('700'))
    // El ajuste de oferta no se dibuja como AJUSTE del cajero: sin insignia, sin ✕ ni «Quitar», sin cantidad (decisión 9).
    await expect(ajuste).not.toContainText('AJUSTE')
    await expect(ajuste.getByTestId('quitar-item')).toHaveCount(0)
    await expect(ajuste.getByTestId('item-cantidad')).toHaveCount(0)
    // O5: la línea de precio de oferta no muestra un rótulo inventado.
    await expect(page.getByText('Precio de oferta')).toHaveCount(0)
    // RF-68: el «último agregado» es el yogur, nunca el ajuste (AD-7).
    await expect(filaUltimo(page)).toHaveCount(1)
    await expect(filaUltimo(page)).not.toHaveAttribute('data-oferta', 'true')
    await captura(page, 'CajaOferta')
    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect(total(page)).toHaveText('$3.500')
    await captura(page, 'CajaOferta1920')
    await page.setViewportSize({ width: 1366, height: 768 })

    // Cobro en efectivo (con el teclado, como las demás specs) y la venta confirmada guarda las dos filas con oferta_id.
    const ventaId = (await ticketActual(page)).id
    await page.keyboard.press(' ')
    await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
    await elegirMedio(page, 'EFECTIVO')
    await page.keyboard.press('j')
    await page.keyboard.press('Enter')
    await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toHaveCount(0)
    const r = await page.request.get(`/api/ventas/${ventaId}`)
    expect(r.status()).toBe(200)
    const items = ((await r.json()) as { venta: { total_final_centavos: number; items: Array<{ oferta_id: number | null; tipo: string; cantidad_milesimas: number }> } }).venta
    expect(items.total_final_centavos).toBe(350_000)
    const conOferta = items.items.filter((i) => i.oferta_id === oferta && i.cantidad_milesimas > 0)
    expect(conOferta.map((i) => i.tipo).sort()).toEqual(['AJUSTE', 'PRODUCTO'])
  } finally {
    await terminarOfertas(page, [oferta])
    await limpiarTicketSiExiste(page)
  }
})

// HU-11 «Venta cruzada con piso de margen», RF-84, RN-25, RN-18, AD-3 (CajaCruzada, CajaCruzada1920, CajaCruzadaPesable,
// CajaCruzadaAplicada): la tarjeta sale sola, sin sonido y una sola vez; «Agregar» abre el recuadro con 100 g.
test('venta cruzada: la tarjeta con el texto del backend, un solo «mostrado», 100 g y $1.300 en el recuadro y el ajuste de −$300', async ({ page }) => {
  await prepararCaja(page)
  const d = await armarCruzadaPesable(page)
  const avisos = await contarAvisos(page)
  try {
    const errorAntes = await tonosError(page)
    const okAntes = await tonosOk(page)
    await llenarDisparadores(page, d)
    await expect(tarjeta(page)).toBeVisible()
    // RF-84: el texto sale del backend tal cual (`aviso.texto`).
    const backend = (await (await page.request.get('/api/caja/ofertas/aviso')).json()) as { aviso: { texto: string; motivo: string; oferta_id: number } }
    expect(backend.aviso.texto).not.toBe('')
    await expect(page.getByTestId('cruzada-texto')).toHaveText(backend.aviso.texto)
    // C-Venta: al lado va el motivo («Oferta porque lleva …»), también del backend.
    expect(backend.aviso.motivo).toMatch(/^Oferta porque lleva /)
    await expect(page.getByTestId('cruzada-motivo')).toHaveText(backend.aviso.motivo)
    // RF-30 (lienzo C-Consultor): desde el disparador, el consultor dice con qué se lleva.
    await page.keyboard.press('v')
    const consultor = page.getByTestId('modal-consultor')
    await consultor.getByLabel('Código o nombre').fill(d.hamb.ean)
    await page.keyboard.press('Enter')
    await expect(consultor.getByTestId('ficha-consultor')).toContainText(`Con 100 g de ${d.cheddar.nombre}: $300 menos`)
    await page.keyboard.press('Escape')
    await expect(consultor).toHaveCount(0)
    // «No suena» (ni error ni ok) y el foco sigue en el código para el lector.
    expect(await tonosError(page)).toBe(errorAntes)
    expect(await tonosOk(page)).toBe(okAntes)
    await expect(page.getByLabel('Código')).toBeFocused()
    await expect.poll(avisos.mostrado).toBe(1)
    await captura(page, 'CajaCruzada')
    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect(tarjeta(page)).toBeVisible()
    await captura(page, 'CajaCruzada1920')
    await page.setViewportSize({ width: 1366, height: 768 })
    // La tarjeta es pasiva: otro escaneo no la repite ni manda otro «mostrado».
    await expect(tarjeta(page)).toHaveCount(1)
    expect(avisos.mostrado()).toBe(1)

    // «Agregar»: primero `aceptado`, después el recuadro del pesable con 100 g y $1.300 ya puestos (H3).
    const aceptado = page.waitForRequest((r) => r.url().endsWith('/api/caja/ofertas/aviso/aceptado') && r.method() === 'POST')
    await page.getByTestId('cruzada-agregar').click()
    await aceptado
    const modal = page.getByRole('dialog')
    await expect(modal).toBeVisible()
    await expect(modal.getByLabel('Gramos')).toHaveValue('100')
    await expect(modal.getByTestId('vista-previa-pesable')).toContainText('$1.300')
    await captura(page, 'CajaCruzadaPesable')
    await page.keyboard.press('Enter')
    await expect(modal).toHaveCount(0)

    // Aplicada: el ajuste de −$300 bajo el cheddar, total $7.600 y la tarjeta se va.
    await expect(total(page)).toHaveText('$7.600')
    await expect(tarjeta(page)).toHaveCount(0)
    const ajuste = filaAjusteOferta(page)
    await expect(ajuste).toHaveCount(1)
    await expect(ajuste).toContainText(MENOS('300'))
    const nombres = await filas(page).evaluateAll((els) => els.map((e) => e.getAttribute('data-oferta') ?? 'no'))
    expect(nombres.indexOf('true')).toBe(nombres.length - 1) // pegado debajo del cheddar, que es la última línea
    await expect(filas(page).nth(nombres.length - 2)).toContainText(d.cheddar.nombre)
    expect(avisos.aceptado()).toBe(1)
    expect(avisos.mostrado()).toBe(1)
    await captura(page, 'CajaCruzadaAplicada')
  } finally {
    await terminarOfertas(page, [d.id])
    await limpiarTicketSiExiste(page)
  }
})

// AD-3 (H3): si el PLU del complemento devuelve otro producto_id, no se abre el recuadro del pesable: va la búsqueda con el nombre.
test('venta cruzada: AD-3 un PLU que devuelve otro producto no abre el recuadro de pesable y abre la búsqueda', async ({ page }) => {
  await prepararCaja(page)
  const d = await armarCruzadaPesable(page)
  await contarAvisos(page)
  await page.route(/\/api\/caja\/ticket\/codigo\/\d+$/, async (ruta) => {
    const real = await ruta.fetch()
    const cuerpo = (await real.json()) as { producto_id?: number; producto?: { producto_id: number } }
    if (cuerpo.producto_id !== undefined) cuerpo.producto_id += 99_999
    if (cuerpo.producto !== undefined) cuerpo.producto.producto_id += 99_999
    await ruta.fulfill({ response: real, json: cuerpo })
  })
  try {
    await llenarDisparadores(page, d)
    await expect(tarjeta(page)).toBeVisible()
    await page.getByTestId('cruzada-agregar').click()
    await expect(page.getByTestId('panel-busqueda')).toBeVisible()
    await expect(page.getByRole('combobox', { name: 'Buscar' })).toHaveValue(d.cheddar.nombre)
    await expect(page.getByRole('dialog')).toHaveCount(0)
  } finally {
    await terminarOfertas(page, [d.id])
    await limpiarTicketSiExiste(page)
  }
})

// HU-11, RF-84: ✕ la cierra y no vuelve (ni con otro escaneo ni recargando); con el cobro abierto no se ve; con un
// cliente asignado sigue en el panel de productos (CajaCruzadaConCliente).
test('venta cruzada: ✕ no vuelve, no se ve con el cobro abierto y convive con el cliente', async ({ page }) => {
  await prepararCaja(page)
  const d = await armarCruzadaPesable(page)
  const avisos = await contarAvisos(page)
  try {
    await llenarDisparadores(page, d)
    await expect(tarjeta(page)).toBeVisible()
    await page.getByTestId('cruzada-cerrar').click()
    await expect(tarjeta(page)).toHaveCount(0)
    await escanear(page, d.hamb.ean, '$8.100')
    await expect(tarjeta(page)).toHaveCount(0)
    await page.reload()
    await expect(total(page)).toHaveText('$8.100')
    await expect(tarjeta(page)).toHaveCount(0)
    expect(avisos.mostrado()).toBe(1)
    await cobrarEfectivoPorAPI(page)
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()

    // Otra venta: la tarjeta sale de nuevo y, al abrir Cobrar, no está.
    await llenarDisparadores(page, d)
    await expect(tarjeta(page)).toBeVisible()
    await page.keyboard.press(' ')
    await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
    await expect(tarjeta(page)).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toHaveCount(0)
    await cobrarEfectivoPorAPI(page)
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()

    // Con un cliente asignado (CajaCruzadaConCliente) la tarjeta sigue en el panel.
    const cr = await page.request.post('/api/clientes', con({ nombre: `Marta Ofertas ${SUF}`, telefono: null, doc_nro: null, limite_centavos: 5_000_000, saldo_inicial_centavos: 0 }))
    expect(cr.status(), await cr.text()).toBe(201)
    const clienteId = ((await cr.json()) as { cliente: { id: number } }).cliente.id
    await escanear(page, d.hamb.ean, '$1.500')
    const as = await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: clienteId }))
    expect(as.status(), await as.text()).toBe(200)
    await page.reload()
    await expect(page.getByTestId('cliente-ticket')).toBeVisible()
    await escanear(page, d.hamb.ean, '$3.000')
    await escanear(page, d.hamb.ean, '$4.500')
    await escanear(page, d.hamb.ean, '$6.000')
    await escanear(page, d.pan.ean, '$6.600')
    await expect(tarjeta(page)).toBeVisible()
    await expect(page.getByTestId('cliente-ticket')).toBeVisible()
    await captura(page, 'CajaCruzadaConCliente')
  } finally {
    await terminarOfertas(page, [d.id])
    await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
    await limpiarTicketSiExiste(page)
  }
})

// CP-59, RN-25, AD-2, AD-7, RF-68 (CajaOfertaSupr): el ajuste no se quita a mano; Supr actúa sobre la fila resaltada aunque el
// ajuste haya quedado reubicado entre otras filas; «Agregar» con doble clic agrega una sola vez.
test('ajuste de oferta: sin «Quitar», Supr da el mensaje, quitar el disparador lo saca y el doble clic en «Agregar» suma una vez (CP-59, AD-2, AD-7)', async ({ page }) => {
  await prepararCaja(page)
  const a = await producto(page, 'Fideos Matarazzo', 100_000, 50_000)
  const b = await producto(page, 'Salsa de tomate', 80_000, 40_000)
  const queso = await producto(page, 'Queso rallado', 90_000, 40_000)
  const otro = await producto(page, 'Galletitas', 70_000, 30_000)
  const id = await crearOferta(page, `Fideos + salsa: queso con $200 menos ${SUF}`, 'CRUZADA', [{ p: a, cantidad: 1000, rol: 'DISPARADOR' }, { p: b, cantidad: 1000, rol: 'DISPARADOR' }, { p: queso, cantidad: 1000, rol: 'COMPLEMENTO' }], { descuento_centavos: 20_000 })
  const avisos = await contarAvisos(page)
  try {
    await escanear(page, a.ean, '$1.000')
    await escanear(page, b.ean, '$1.800')
    await expect(tarjeta(page)).toBeVisible()

    // AD-2: doble clic en «Agregar» → un solo `aceptado` y una sola línea del complemento.
    await page.getByTestId('cruzada-agregar').dblclick()
    await expect(total(page)).toHaveText('$2.500') // 1.000 + 800 + 900 − 200
    await expect(tarjeta(page)).toHaveCount(0)
    await expect(filas(page).filter({ hasText: queso.nombre })).toHaveCount(1)
    await expect(filas(page)).toHaveCount(4) // fideos, salsa, queso y el ajuste: el segundo clic no agregó otra cosa
    expect(avisos.aceptado()).toBe(1)
    // AD-7 / RF-68: el «último agregado» es el queso, no el ajuste.
    await expect(filaUltimo(page)).toContainText(queso.nombre)
    await expect(filaUltimo(page)).not.toHaveAttribute('data-oferta', 'true')

    // Otro escaneo después: el ajuste sigue pegado bajo el queso, con la fila nueva debajo (AD-7: orden de `ordenarTicket`).
    await escanear(page, otro.ean, '$3.200')
    const orden = await filas(page).evaluateAll((els) => els.map((e) => e.textContent ?? ''))
    expect(orden).toHaveLength(5)
    expect(orden[2]).toContain(queso.nombre)
    expect(orden[3]).toContain('Oferta:')
    expect(orden[4]).toContain(otro.nombre)

    // CP-59: elegido el ajuste no hay «Quitar»; Supr da el mensaje tal cual y no toca la fila de abajo (la resaltada es la del ajuste).
    const ajuste = filaAjusteOferta(page)
    await ajuste.click()
    await expect(ajuste).toHaveAttribute('data-seleccionado', 'true')
    await expect(ajuste.getByTestId('quitar-item')).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Quitar' })).toHaveCount(0)
    await page.keyboard.press('Delete')
    await expect(page.getByRole('alert').filter({ hasText: MSG_AJUSTE_SUPR })).toBeVisible()
    await expect(filas(page)).toHaveCount(5)
    await expect(total(page)).toHaveText('$3.200')
    await captura(page, 'CajaOfertaSupr')
    await page.keyboard.press('Escape')

    // Elegir una de las filas de arriba (la salsa) y Supr: se va y, con ella, el ajuste. El total vuelve al normal.
    await filas(page).filter({ hasText: b.nombre }).click()
    await page.keyboard.press('Delete')
    await expect(filaAjusteOferta(page)).toHaveCount(0)
    await expect(total(page)).toHaveText('$2.600') // fideos 1.000 + queso 900 + galletitas 700
    await expect(filas(page).filter({ hasText: otro.nombre })).toHaveCount(1)
  } finally {
    await terminarOfertas(page, [id])
    await limpiarTicketSiExiste(page)
  }
})

// CP-59, RN-25 (CajaOfertaNetoCero): una línea con descuento del cajero que con la oferta quedaría en $0 o menos se rechaza
// con el mensaje del backend y el ticket no cambia.
test('neto ≤ 0: yogur con $2.000 de descuento + otro yogur → mensaje tal cual y el ticket sin cambios', async ({ page }) => {
  await prepararCaja(page)
  const yogur = await producto(page, 'Yogur Neto', 210_000, 10_000)
  const oferta = await crearOferta(page, `2 Yogures a $1.000 ${SUF}`, 'CANTIDAD', [{ p: yogur, cantidad: 1000, rol: 'ITEM' }], { precio_centavos: 100_000, cantidad_minima: 2 })
  try {
    await escanear(page, yogur.ean, '$2.100')
    const linea = (await ticketActual(page)).items[0]
    const r = await page.request.post('/api/caja/ticket/ajustes', con({ tipo: 'DESCUENTO', alcance: 'ITEM', item_id: linea.id, modo: 'IMPORTE', valor: 200_000, descripcion: 'Envase roto', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
    await page.reload()
    await expect(total(page)).toHaveText('$100')
    const antes = await filas(page).count()
    await escanear(page, yogur.ean)
    await expect(page.getByRole('alert').filter({ hasText: MSG_NETO_CERO })).toBeVisible()
    await expect(total(page)).toHaveText('$100')
    await expect(filas(page)).toHaveCount(antes)
    await expect(filaAjusteOferta(page)).toHaveCount(0)
    await captura(page, 'CajaOfertaNetoCero')
  } finally {
    await terminarOfertas(page, [oferta])
    await limpiarTicketSiExiste(page)
  }
})

// CP-61, RF-84, RN-15: todo pedido fuera de ORIGEN se aborta y se cuenta; la venta cruzada completa anda sin internet.
test('sin internet: la venta cruzada completa anda y ningún pedido sale del origen (CP-61)', async ({ page }) => {
  const ajenas: string[] = []
  const esMio = (u: string): boolean => u.startsWith(ORIGEN + '/') || u.startsWith(ORIGEN_WS + '/') || u.startsWith('data:')
  page.on('request', (r) => {
    if (!esMio(r.url())) ajenas.push(r.url())
  })
  page.on('websocket', (ws) => {
    if (!ws.url().startsWith(ORIGEN_WS + '/')) ajenas.push(ws.url())
  })
  await page.route((url) => !esMio(url.href), (r) => r.abort('internetdisconnected'))
  await prepararCaja(page)
  const d = await armarCruzadaPesable(page)
  try {
    await llenarDisparadores(page, d)
    await expect(tarjeta(page)).toBeVisible()
    await page.getByTestId('cruzada-agregar').click()
    const modal = page.getByRole('dialog')
    await expect(modal.getByLabel('Gramos')).toHaveValue('100')
    await page.keyboard.press('Enter')
    await expect(total(page)).toHaveText('$7.600')
    await expect(filaAjusteOferta(page)).toHaveCount(1)
    expect(ajenas).toEqual([])
  } finally {
    await terminarOfertas(page, [d.id])
    await limpiarTicketSiExiste(page)
  }
})

// HU-11, RF-84 (DevolucionOferta): devolver solo una parte de lo que entró en la oferta da el 409 `oferta_incompleta` tal
// cual; devolver todo junto sí devuelve.
test('devolución de una oferta: 1 de 2 yogures → mensaje tal cual; los 2 → devuelve', async ({ page }) => {
  await prepararCaja(page)
  const yogur = await producto(page, 'Yogur Devolución', 350_000, 110_000)
  const titulo = `2 yogures a $6.500 devolución ${SUF}`
  const oferta = await crearOferta(page, titulo, 'CANTIDAD', [{ p: yogur, cantidad: 1000, rol: 'ITEM' }], { precio_centavos: 650_000, cantidad_minima: 2 })
  try {
    await escanear(page, yogur.ean, '$3.500')
    await escanear(page, yogur.ean, '$6.500')
    await cobrarEfectivoPorAPI(page)
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()

    await page.keyboard.press('Alt+t')
    await expect(modalVentas(page)).toBeVisible()
    await modalVentas(page).getByTestId('venta-fila').first().click()
    const dev = await abrirDevolucion(page)
    await sumarDevolucion(dev, yogur.nombre)
    await elegirMotivo(dev, 'Se equivocó')
    await confirmarDevolucion(page, dev)
    const aviso = dev.getByRole('alert')
    await expect(aviso).toBeVisible()
    await expect(aviso).toContainText(`Ese producto entró en la oferta "${titulo}": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.`)
    await captura(page, 'DevolucionOferta')

    await sumarDevolucion(dev, yogur.nombre)
    await confirmarDevolucion(page, dev)
    await expect(dev).toHaveCount(0)
  } finally {
    await terminarOfertas(page, [oferta])
    await page.keyboard.press('Escape')
    await limpiarTicketSiExiste(page)
  }
})
