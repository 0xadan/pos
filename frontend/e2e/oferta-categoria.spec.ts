// T-NUE-159: oferta por categoría, por pantalla y con mouse. RF-14, RN-31, RN-18, RF-16, CP-134, CP-135.
// Láminas P-Oferta-categoria-*, P-Ofertas-categoria-avisos, I-Hoy-oferta-categoria, C-Venta/Consultor-oferta-categoria,
// P-Cartel-categoria-* y P-WhatsApp-categoria. Backend real con adaptadores falsos.
// `POS_CAPTURAS=<carpeta>` guarda capturas a 1920×1080, la pantalla de la PC del local.
//
// data-testid nuevos que asume:
//   ficha: oferta-tipo-CATEGORIA; oferta-categoria (el <select>); participantes-cuenta («1 de 2»);
//     participante-afuera (un renglón por producto de afuera, con data-producto-id) y adentro participante-motivo,
//     participante-sumar y participante-error
//   «¿Conviene?»: sim-participan y sim-comision
//   Ofertas: ofertas-salidas (franja ámbar, una por oferta); Hoy: hoy-aviso-salidas
// El resto ya existe (oferta-titulo, oferta-descuento-pct, oferta-margen-minimo, oferta-guardar-activar, oferta-ok,
// oferta-fila, cartel-*, publicar-*, ticket-total, item-nombre, consultor-*).
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  bajarCajeros,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  teclearHumano,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const PIN_CAJERO = '4321'

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** `foco: true` en los paneles que se cierran si el campo pierde el foco (la búsqueda de la caja). */
async function captura(page: Page, nombre: string, { foco = false } = {}): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (!dir) return
  if (!foco) await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  await page.mouse.move(0, 0)
  // Transiciones terminadas (menú de gestión incluido); las animaciones sin fin (cargando) no se esperan.
  await page.waitForTimeout(300)
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getTiming().iterations !== Infinity)
        .map((a) => a.finished.catch(() => null)),
    ).then(() => null),
  )
  await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

interface Categoria {
  id: number
  nombre: string
}
async function crearCategoria(page: Page, nombre: string): Promise<Categoria> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
  const rubro_id = (cats.find((c) => c.nombre === 'General') ?? cats[0]).rubro_id
  const r = await page.request.post('/api/categorias', con({ rubro_id, nombre: `${nombre} ${SUF}`, margen_objetivo_pb: 3000, controla_stock: false }))
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { id: number }).id, nombre: `${nombre} ${SUF}` }
}

interface Prod {
  id: number
  nombre: string
  ean: string
  categoriaId: number
}
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}

const cuerpoProducto = (nombre: string, categoriaId: number, costo: number) => ({
  referencia: null, nombre, marca: null, categoria_id: categoriaId, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
  costo_centavos: costo, precio_venta_centavos: 100_000, precio_kg_centavos: null, margen_estimado_pb: null,
})

/** CP-134: producto a $1.000 en la categoría, con su costo y un EAN propio. */
async function producto(page: Page, nombre: string, cat: Categoria, costo: number): Promise<Prod> {
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post('/api/productos', con(cuerpoProducto(nom, cat.id, costo)))
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  contador += 1
  const ean = ean13(`7797${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, nombre: nom, ean, categoriaId: cat.id }
}

async function cambiarCosto(page: Page, p: Prod, costo: number): Promise<void> {
  const r = await page.request.put(`/api/productos/${p.id}`, con(cuerpoProducto(p.nombre, p.categoriaId, costo)))
  expect(r.status(), await r.text()).toBe(200)
}

interface OfertaAPI {
  id: number
  titulo: string
  tipo: string
  estado: string
  vigente: boolean
  categoria: { id: number; nombre: string } | null
  participan: number
  salidos: number
}
async function buscarOferta(page: Page, titulo: string): Promise<OfertaAPI | undefined> {
  const r = await page.request.get('/api/ofertas')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { ofertas: OfertaAPI[] }).ofertas.find((o) => o.titulo === titulo)
}
async function terminar(page: Page, titulo: string): Promise<void> {
  const o = await buscarOferta(page, titulo)
  if (!o) return
  await page.request.post(`/api/ofertas/${o.id}/finalizar`, con({}))
  await page.request.post('/api/ofertas/carteles/sacados', con({ oferta_ids: [o.id] }))
}

const diaBA = (offset: number): string =>
  new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offset * 86_400_000))

const afuera = (page: Page, p: Prod) => page.locator(`[data-testid="participante-afuera"][data-producto-id="${p.id}"]`)

async function abrirFicha(page: Page, titulo: string): Promise<void> {
  await page.goto('/#/ofertas')
  await page.getByTestId('oferta-fila').filter({ hasText: titulo }).getByTestId('oferta-abrir').click()
  await expect(page.getByTestId('oferta-titulo')).toHaveValue(titulo)
}

async function cajaVacia(page: Page): Promise<void> {
  await page.goto('/')
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}
async function escanear(page: Page, ean: string, total: string): Promise<void> {
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
}

interface Cajero {
  id: number
  nombre: string
}
async function crearCajero(page: Page): Promise<Cajero> {
  await bajarCajeros(page)
  const letras = Array.from({ length: 8 }, () => String.fromCharCode(97 + Math.floor(Math.random() * 26))).join('')
  const r = await page.request.post('/api/usuarios', con({ nombre: `Cajera${letras}`, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { usuario: Cajero }).usuario
}
async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}
/** Vuelve a dejar operando al Dueño, verificado. */
async function volverAlDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  await operarComo(page, lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
}

test('CP-134 y CP-135: el Dueño arma una oferta por categoría, la caja la cobra, un producto sale solo y vuelve con «Sumarlo»', async ({ page }) => {
  await abrirEmparejada(page)
  const cat = await crearCategoria(page, 'Lacteos')
  const a = await producto(page, 'Manteca A', cat, 70_000)
  const b = await producto(page, 'Queso B', cat, 90_000)
  // C participa siempre: así la oferta no queda «Sin productos» cuando sale A. No se escanea.
  await producto(page, 'Yogur C', cat, 50_000)
  const titulo = `${cat.nombre} 10 % menos`
  let cajera: Cajero | null = null
  try {
    // CP-134: alta con mouse.
    await page.goto('/#/ofertas')
    await page.getByTestId('nueva-oferta').click()
    await expect(page).toHaveURL(/#\/ofertas\/nueva$/)
    await page.getByTestId('oferta-titulo').fill(titulo)
    const tipo = page.getByTestId('oferta-tipo')
    await expect(tipo.getByText('Por monto', { exact: true })).toHaveCount(1)
    await expect(tipo.getByText('Sorteos', { exact: true })).toHaveCount(0)
    await page.getByTestId('oferta-tipo-CATEGORIA').click()
    await expect(page.getByTestId('oferta-precio')).toHaveCount(0)
    await expect(page.getByTestId('buscar-producto-oferta')).toHaveCount(0)
    await expect(page.getByText('Para ver cuánto ganás, elegí la categoría y el descuento.')).toBeVisible()

    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByText('Elegí una categoría.')).toBeVisible()
    await expect(page.getByText('El descuento va de 0,01 % a 99,99 %.')).toBeVisible()
    expect(await buscarOferta(page, titulo)).toBeUndefined()

    await page.getByTestId('oferta-categoria').selectOption({ label: cat.nombre })
    await page.getByTestId('oferta-descuento-pct').fill('10')
    await page.getByTestId('oferta-margen-minimo').fill('10')
    await page.getByTestId('oferta-desde').fill(diaBA(-1))
    await page.getByTestId('oferta-hasta').fill(diaBA(30))

    // B necesita $990 y quedaría en $900: afuera con su motivo.
    await expect(page.getByTestId('participantes-cuenta')).toHaveText('1 de 3')
    await expect(afuera(page, b).getByTestId('participante-motivo')).toHaveText('No llega a tu margen')
    await expect(afuera(page, b).getByTestId('participante-sumar')).toHaveCount(0)
    await expect(afuera(page, a)).toHaveCount(0)
    await expect(page.getByTestId('sim-participan')).toContainText('2 de 3 productos')
    await expect(page.getByTestId('sim-comision')).toContainText(/Comisión|comisión/)
    await expect(page.getByTestId('oferta-pin')).toHaveCount(0)
    await captura(page, 'categoria-ficha')

    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    expect(await buscarOferta(page, titulo)).toMatchObject({ tipo: 'CATEGORIA', vigente: true, categoria: { id: cat.id }, participan: 2, salidos: 0 })

    // RF-16: «Hacer el cartel» con el porcentaje y «en productos participantes», sin precios.
    await abrirFicha(page, titulo)
    await page.getByTestId('oferta-publicar-ficha').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await page.getByTestId('cartel-medio-mostrador').click()
    const molde = page.getByTestId('cartel-molde')
    for (const t of ['OFERTA', 'MENOS', 'en productos participantes']) await expect(molde).toContainText(t)
    await expect(molde).not.toContainText('$')
    await captura(page, 'categoria-cartel')

    // RF-57: «Publicar».
    await abrirFicha(page, titulo)
    await page.getByTestId('oferta-whatsapp').click()
    await expect(page.getByTestId('publicar-texto')).toHaveValue(new RegExp(`10 % menos\\*? en ${cat.nombre}, en productos participantes`))
    await expect(page.getByTestId('publicar-canvas')).toBeVisible()
    await captura(page, 'categoria-whatsapp')
    await page.getByTestId('modal-publicar-cerrar').click()

    // CP-134: en la caja A lleva el descuento y B no.
    await cajaVacia(page)
    await escanear(page, a.ean, '$900')
    await expect(page.getByTestId('item-nombre').filter({ hasText: titulo })).toBeVisible()
    await escanear(page, b.ean, '$1.900')
    await expect(page.getByTestId('item-nombre').filter({ hasText: titulo })).toHaveCount(1)
    // D1 (C-Venta-oferta-categoria): el producto va sin la marca «Oferta»; el descuento, en su renglón debajo.
    const renglones = page.getByTestId('ticket-item')
    await expect(renglones.filter({ hasText: a.nombre })).toHaveCount(1)
    await expect(page.getByTestId('item-oferta')).toHaveCount(0)
    await expect(renglones).toHaveCount(3)
    await expect(renglones.nth(0)).toContainText(a.nombre)
    await expect(renglones.nth(1)).toContainText(`Oferta: ${titulo}`)
    await expect(renglones.nth(1)).toContainText(/[−-]\$100(?![\d.,])/)
    await expect(renglones.nth(2)).toContainText(b.nombre)
    await captura(page, 'categoria-caja')

    // CP-135: con el ticket abierto sube el costo de A. La cargada conserva $900; otra paga $1.000.
    await cambiarCosto(page, a, 85_000)
    await escanear(page, a.ean, '$2.900')
    await limpiarTicketSiExiste(page)
    await expect.poll(async () => (await buscarOferta(page, titulo))?.salidos).toBe(1)

    // La franja en Ofertas y en Hoy, y el estado en la lista.
    await page.goto('/#/ofertas')
    const franja = page.getByTestId('ofertas-salidas').filter({ hasText: a.nombre })
    await expect(franja).toContainText('1 producto salió solo de su oferta.')
    await expect(franja).toContainText(`Ir a ${titulo}`)
    await expect(page.getByTestId('oferta-fila').filter({ hasText: titulo })).toContainText('Salió 1 producto')
    await captura(page, 'categoria-salio')
    await page.goto('/#/hoy')
    const enHoy = page.getByTestId('hoy-aviso-salidas').filter({ hasText: a.nombre })
    await expect(enHoy).toContainText('1 producto salió solo de su oferta.')
    await captura(page, 'categoria-hoy')

    // Al abrir la ficha la franja se apaga. Mientras no cumpla no hay «Sumarlo» y la API no lo deja entrar.
    await abrirFicha(page, titulo)
    await expect(afuera(page, a).getByTestId('participante-motivo')).toHaveText('No llega a tu margen')
    await expect(afuera(page, a)).toContainText('subió el')
    await expect(afuera(page, a).getByTestId('participante-sumar')).toHaveCount(0)
    const id = (await buscarOferta(page, titulo))!.id
    const rechazo = await page.request.post(`/api/ofertas/${id}/participantes/${a.id}/aceptar`, con({}))
    expect(rechazo.status(), await rechazo.text()).toBe(409)
    await page.goto('/#/ofertas')
    await expect(page.getByTestId('oferta-fila').filter({ hasText: titulo })).toBeVisible()
    await expect(page.getByTestId('ofertas-salidas').filter({ hasText: a.nombre })).toHaveCount(0)

    // Baja el costo: «Vuelve a cumplir», pero no entra solo.
    await cambiarCosto(page, a, 70_000)
    await abrirFicha(page, titulo)
    await expect(afuera(page, a).getByTestId('participante-motivo')).toHaveText('Vuelve a cumplir')
    await expect(page.getByTestId('participantes-cuenta')).toHaveText('2 de 3 · 1 para sumar')
    await cajaVacia(page)
    await escanear(page, a.ean, '$1.000')
    await limpiarTicketSiExiste(page)

    // Con la ficha abierta vuelve a subir: «Sumarlo» avisa y no lo deja entrar.
    await abrirFicha(page, titulo)
    await expect(afuera(page, a).getByTestId('participante-sumar')).toBeVisible()
    await cambiarCosto(page, a, 85_000)
    await afuera(page, a).getByTestId('participante-sumar').click()
    await expect(page.getByText('Ese producto ya no llega a tu margen.')).toBeVisible()
    await expect(afuera(page, a).getByTestId('participante-sumar')).toHaveCount(0)
    expect((await buscarOferta(page, titulo))?.participan).toBe(1)

    await cambiarCosto(page, a, 70_000)
    await abrirFicha(page, titulo)
    await afuera(page, a).getByTestId('participante-sumar').click()
    await expect(afuera(page, a)).toHaveCount(0)
    await expect(page.getByTestId('participantes-cuenta')).toHaveText('1 de 3')
    expect(await buscarOferta(page, titulo)).toMatchObject({ participan: 2, salidos: 0 })
    await cajaVacia(page)
    await escanear(page, a.ean, '$900')
    await limpiarTicketSiExiste(page)

    // Sesión de cajero: cobra con el descuento, sin motivos, costos ni márgenes.
    cajera = await crearCajero(page)
    await operarComo(page, cajera.id, PIN_CAJERO)
    expect((await page.request.get(`/api/ofertas/${id}`)).status()).toBe(403)
    expect((await page.request.get('/api/ofertas/salidas')).status()).toBe(403)
    await cajaVacia(page)
    await escanear(page, a.ean, '$900')
    await escanear(page, b.ean, '$1.900')
    for (const t of ['No llega a tu margen', 'Sin costo cargado', 'No cubre la comisión', 'Costo', 'Margen', 'salió solo']) {
      await expect(page.getByText(t)).toHaveCount(0)
    }
  } finally {
    if (cajera !== null) await volverAlDueno(page)
    await page.goto('/')
    await limpiarTicketSiExiste(page)
    await terminar(page, titulo)
    if (cajera !== null) {
      await page.request.post(`/api/usuarios/${cajera.id}/baja`, con({ pin: PIN_E2E }))
      await page.request.post('/api/operador/salir', con({}))
    }
  }
})

/** Oferta por categoría activa desde ayer, armada por API (10 % menos). */
async function ofertaPorAPI(page: Page, titulo: string, cat: Categoria): Promise<number> {
  const r = await page.request.post(
    '/api/ofertas',
    con({ titulo, tipo: 'CATEGORIA', items: [], categoria_id: cat.id, descuento_pb: 1000, margen_minimo_pb: 200, vigencia_desde: `${diaBA(-1)}T03:00:00.000Z`, vigencia_hasta: `${diaBA(30)}T02:59:59.999Z` }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return (await buscarOferta(page, titulo))!.id
}

const enBody = (page: Page): Promise<boolean> => page.evaluate(() => document.activeElement === document.body)

test('C1: en una oferta «Sin productos», «Sumarlo» la vuelve a prender en la ficha sin recargar', async ({ page }) => {
  await abrirEmparejada(page)
  const cat = await crearCategoria(page, 'Galletitas')
  const h = await producto(page, 'Galletita H', cat, 70_000)
  const i = await producto(page, 'Galletita I', cat, 70_000)
  const titulo = `${cat.nombre} 10 % menos`
  try {
    await ofertaPorAPI(page, titulo, cat)

    // Con el cartel impreso (impresora falsa), quedarse sin productos pide sacarlo.
    await abrirFicha(page, titulo)
    await page.getByTestId('oferta-publicar-ficha').click()
    await page.getByTestId('cartel-medio-mostrador').click()
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-pie').getByTestId('cartel-impreso')).toBeVisible()

    await cambiarCosto(page, h, 95_000)
    await cambiarCosto(page, i, 95_000)
    await page.goto('/#/ofertas')
    const sacar = page.getByTestId('ofertas-aviso-cartel').filter({ hasText: titulo })
    await expect(sacar).toContainText(`Sacá el cartel de ${titulo}.`)
    await expect(sacar.getByTestId('ofertas-cartel-sacado')).toHaveText('Ya lo saqué')
    await expect(page.getByTestId('oferta-fila').filter({ hasText: titulo })).toContainText('Sin productos')
    await captura(page, 'categoria-sacar-cartel')

    await abrirFicha(page, titulo)
    const aviso = page.getByTestId('oferta-sin-productos')
    const sinProductos = page.getByTestId('oferta-estado-ficha').filter({ hasText: 'Sin productos' })
    await expect(aviso).toBeVisible()
    await expect(sinProductos).toBeVisible()
    await expect(page.getByTestId('oferta-publicar-ficha')).toHaveCount(0)
    await expect(page.getByTestId('oferta-whatsapp')).toHaveCount(0)
    await expect(page.getByText('Hoy no participa ningún producto.')).toBeVisible()
    await captura(page, 'categoria-sin-productos')

    await cambiarCosto(page, h, 70_000)
    await abrirFicha(page, titulo)
    await expect(aviso).toBeVisible()
    await expect(afuera(page, h).getByTestId('participante-motivo')).toHaveText('Vuelve a cumplir')
    await afuera(page, h).getByTestId('participante-sumar').click()
    await expect(afuera(page, h)).toHaveCount(0)
    await expect(aviso).toHaveCount(0)
    await expect(sinProductos).toHaveCount(0)
    await expect(page.getByTestId('oferta-publicar-ficha')).toBeVisible()
    await expect(page.getByTestId('oferta-whatsapp')).toBeVisible()
    await page.waitForTimeout(200)
    expect(await enBody(page), 'tras «Sumarlo» el foco no queda en body').toBe(false)
  } finally {
    await terminar(page, titulo)
  }
})

const CUIT = '20123456786'

/** Cuenta manual con 6,3 % de comisión en tarjeta: la más alta cargada. */
async function cuentaConComision(page: Page): Promise<number> {
  const { cuits } = (await (await page.request.get('/api/cuits?incluir_bajas=1')).json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const cuit = cuits.find((c) => c.cuit === CUIT)
  if (!cuit) {
    const r = await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(201)
  } else if (!cuit.activo) await page.request.post(`/api/cuits/${CUIT}/reactivar`, con({ pin: PIN_E2E }))
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit: CUIT, tipo: 'MANUAL', nombre: `Comis cat ${SUF}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: false, admite_qr: false, admite_tarjeta: true, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = ((await r.json()) as { cuenta: { id: number } }).cuenta
  const c = await page.request.post(`/api/cuentas-cobro/${id}/comisiones`, con({ medio: 'TARJETA', cuotas: 1, comision_pb: 630, vigente_desde: null, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  return id
}

/** Producto por peso a $10.000 el kilo. */
async function pesable(page: Page, nombre: string, cat: Categoria): Promise<Prod> {
  const nom = `${nombre} ${SUF}`
  const plu = 300 + (Date.now() % 100)
  const r = await page.request.post(
    '/api/productos',
    con({ ...cuerpoProducto(nom, cat.id, 700_000), tipo: 'PESABLE', plu, precio_venta_centavos: null, precio_kg_centavos: 1_000_000 }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { id: number }).id, nombre: nom, ean: '', categoriaId: cat.id }
}

test('oferta por categoría con comisión: motivos, ventas, terminada, carteles, caja y WhatsApp', async ({ page }) => {
  test.setTimeout(120_000)
  await abrirEmparejada(page)
  const cat = await crearCategoria(page, 'Fiambres')
  const otra = await crearCategoria(page, 'Bebidas')
  const titulo = `${cat.nombre} 10 % menos`
  const segunda = `${otra.nombre} 10 % menos`
  let cuenta: number | null = null
  try {
    cuenta = await cuentaConComision(page)
    const u = await producto(page, 'Salame U', cat, 70_000)
    const p = await pesable(page, 'Jamón P', cat)
    // A $900 con 6,3 % quedan $843,30: $870 no lo cubre; $895 además no llega al 2 %.
    const e = await producto(page, 'Paté E', cat, 87_000)
    const d = await producto(page, 'Bondiola D', cat, 89_500)
    const f = await producto(page, 'Lomito F', cat, 0)
    const g = await producto(page, 'Mortadela G', cat, 70_000)
    await producto(page, 'Soda S', otra, 50_000)

    await page.goto('/#/ofertas/nueva')
    await page.getByTestId('oferta-titulo').fill(titulo)
    await page.getByTestId('oferta-tipo-CATEGORIA').click()
    await page.getByTestId('oferta-categoria').selectOption({ label: cat.nombre })
    await page.getByTestId('oferta-descuento-pct').fill('10')
    await page.getByTestId('oferta-margen-minimo').fill('2')
    await page.getByTestId('oferta-desde').fill(diaBA(-1))
    await page.getByTestId('oferta-hasta').fill(diaBA(30))
    await expect(page.getByTestId('participantes-cuenta')).toHaveText('3 de 6')
    await expect(afuera(page, d).getByTestId('participante-motivo')).toHaveText('No llega a tu margen')
    await expect(afuera(page, e).getByTestId('participante-motivo')).toHaveText('No cubre la comisión')
    await expect(afuera(page, f).getByTestId('participante-motivo')).toHaveText('Sin costo cargado')
    await expect(page.getByTestId('sim-comision')).toContainText('6,3 %')
    await captura(page, 'categoria-afuera')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    const id = (await buscarOferta(page, titulo))!.id

    // G sale por el costo y vuelve a cumplir: queda con «Sumarlo».
    await cambiarCosto(page, g, 95_000)
    await cambiarCosto(page, g, 70_000)
    await abrirFicha(page, titulo)
    await expect(afuera(page, g).getByTestId('participante-motivo')).toHaveText('Vuelve a cumplir')
    await expect(afuera(page, g).getByTestId('participante-sumar')).toBeVisible()
    await captura(page, 'categoria-comision')

    // Búsqueda y consultor de un producto participante.
    await cajaVacia(page)
    await page.keyboard.press('m')
    const campo = page.getByTestId('panel-busqueda').getByLabel('Buscar')
    await expect(campo).toBeFocused()
    await teclearHumano(campo, u.nombre)
    await expect(page.getByTestId('resultado-oferta')).toContainText('Oferta')
    await captura(page, 'categoria-busqueda', { foco: true })
    await page.keyboard.press('Escape')
    await expect(page.getByTestId('panel-busqueda')).toHaveCount(0)
    await page.keyboard.press('v')
    const consultor = page.getByTestId('modal-consultor')
    await consultor.getByLabel('Código o nombre').fill(u.ean)
    await page.keyboard.press('Enter')
    await expect(consultor.getByTestId('ficha-consultor')).toContainText('10 % menos: $900 hasta el')
    await captura(page, 'categoria-consultor')
    await page.keyboard.press('Escape')
    await expect(consultor).toHaveCount(0)

    // Una venta con una unidad y 400 g, para «Cómo le fue».
    await cajaVacia(page)
    await escanear(page, u.ean, '$900')
    const peso = await page.request.post('/api/caja/ticket/pesables', con({ producto_id: p.id, gramos_milesimas: 400 }))
    expect(peso.ok(), await peso.text()).toBe(true)
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 450_000, efectivo_recibido_centavos: 450_000 }], imprimir: false }),
    )
    expect(cobro.ok(), await cobro.text()).toBe(true)
    await abrirFicha(page, titulo)
    const resultado = page.getByTestId('resultado')
    await expect(resultado).toContainText('1 u.')
    await expect(resultado).toContainText('0,4 kg')
    await resultado.scrollIntoViewIfNeeded()
    await captura(page, 'categoria-con-ventas')

    // Cartel A4 (hoja entera y de a 2) y la lista de 80 mm, en la vista previa.
    await page.getByTestId('oferta-publicar-ficha').click()
    await page.getByTestId('cartel-medio-vidriera').click()
    const molde = page.getByTestId('cartel-molde')
    for (const [porHoja, nombre] of [['1', 'categoria-cartel-a4'], ['2', 'categoria-cartel-a4-2']]) {
      await page.getByTestId('cartel-por-hoja').selectOption(porHoja)
      await expect(molde.locator('svg').first()).toBeVisible()
      await expect(page.getByTestId('cartel-guardar-pdf')).toBeEnabled()
      await captura(page, nombre)
    }
    await page.getByTestId('carteles-lista-todas').click()
    const lista = page.getByTestId('cartel-lista-vista')
    await expect(lista).toContainText('en productos participantes')
    await captura(page, 'categoria-lista-80mm')
    await page.getByTestId('lista-ofertas-cerrar').click()
    await expect(lista).toHaveCount(0)

    // WhatsApp con dos ofertas.
    const idSegunda = await ofertaPorAPI(page, segunda, otra)
    await abrirFicha(page, titulo)
    await page.getByTestId('oferta-whatsapp').click()
    await page.locator(`[data-testid="whatsapp-oferta"][data-id="${idSegunda}"]`).check()
    const texto = page.getByTestId('publicar-texto')
    await expect(texto).toHaveValue(new RegExp(cat.nombre))
    await expect(texto).toHaveValue(new RegExp(otra.nombre))
    await expect(page.getByTestId('publicar-canvas')).toBeVisible()
    await captura(page, 'categoria-whatsapp-dos')
    await page.getByTestId('modal-publicar-cerrar').click()

    await terminar(page, titulo)
    // Se pasa por la lista para que la ficha se lea de nuevo.
    await page.goto('/#/ofertas')
    await expect(page.getByTestId('ficha-oferta')).toHaveCount(0)
    await page.goto(`/#/ofertas/${id}`)
    await expect(page.getByTestId('oferta-estado-ficha')).toContainText('Terminada')
    await expect(page.getByTestId('oferta-repetir')).toBeVisible()
    await expect(page.getByTestId('participante-sumar')).toHaveCount(0)
    await captura(page, 'categoria-terminada')
  } finally {
    await page.goto('/')
    await limpiarTicketSiExiste(page)
    await terminar(page, titulo)
    await terminar(page, segunda)
    if (cuenta !== null) await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
  }
})
