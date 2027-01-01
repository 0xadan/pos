// T-NUE-157: la oferta que se apaga sola bajo el costo, por pantalla. HU-11 @PC-5, RN-25, CP-150.
// Láminas P-Ofertas-apagadas-*, P-Oferta-apagada* e I-Hoy-oferta-apagada (propuesta 0192). Backend real con adaptadores
// falsos. `POS_CAPTURAS=<carpeta>` guarda capturas.
//
// data-testid nuevos que asume: ofertas-aviso-cartel (uno por aviso, con el error adentro), ofertas-cartel-sacado
// (su botón) y oferta-apagada (aviso de la ficha). El resto ya existe.
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarTurnoAbierto, escanearConLector, esperarConectada, limpiarTicketSiExiste } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 20_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const ESTADO = 'Apagada sola: bajo el costo'
const DETALLE = 'Subió el costo a $1.700: se apagó sola y la caja cobra el precio normal.'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const enDias = (n: number): string => new Date(Date.now() + n * 86_400_000).toISOString()

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (dir) await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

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

/** Producto a $1.990 con costo $1.380 y un EAN propio. */
async function producto(page: Page, nombre: string): Promise<Prod> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General') ?? cats[0]
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: nom, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: 138_000, precio_venta_centavos: 199_000, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  contador += 1
  const ean = ean13(`7797${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, nombre: nom, ean }
}

interface OfertaAPI {
  id: number
  titulo: string
  estado: string
  vigente: boolean
  apagada: null | { motivo: string; costo_centavos: number; precio_centavos: number }
}
async function ofertaA1650(page: Page, p: Prod): Promise<OfertaAPI> {
  const r = await page.request.post(
    '/api/ofertas',
    con({ titulo: `${p.nombre} a $1.650`, tipo: 'PRECIO', precio_centavos: 165_000, vigencia_desde: enDias(-1), vigencia_hasta: enDias(20), items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: OfertaAPI }).oferta
}
async function leerOferta(page: Page, id: number): Promise<OfertaAPI> {
  const r = await page.request.get('/api/ofertas')
  expect(r.status()).toBe(200)
  const o = ((await r.json()) as { ofertas: OfertaAPI[] }).ofertas.find((x) => x.id === id)
  if (!o) throw new Error(`falta la oferta ${id}`)
  return o
}
/** Sube el costo a $1.700 con una compra: la oferta a $1.650 se apaga. */
async function subirCostoPorCompra(page: Page, p: Prod): Promise<void> {
  const prov = await page.request.post('/api/proveedores', con({ nombre: `Proveedor ${p.nombre} ${p.id}`, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(prov.status(), await prov.text()).toBe(201)
  const compra = await page.request.post(
    '/api/compras',
    con({
      clave_solicitud: `apagada-${SUF}-${p.id}`,
      proveedor_id: ((await prov.json()) as { id: number }).id,
      fecha: new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date()),
      numero_comprobante: null,
      aceptar_numero_repetido: false,
      lineas: [{ producto_id: p.id, modo: 'UNIDAD', cantidad_milesimas: 10_000, costo_unitario_centavos: 170_000 }],
    }),
  )
  expect(compra.status(), await compra.text()).toBe(201)
}

/** Deja la prueba sin oferta activa ni aviso colgado. */
async function limpiar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
  await page.request.post('/api/ofertas/carteles/sacados', con({ oferta_ids: [id] }))
}

async function irACaja(page: Page): Promise<void> {
  await page.goto('/')
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}
async function cajaVacia(page: Page): Promise<void> {
  await page.goto('/')
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await irACaja(page)
}
async function escanear(page: Page, ean: string, total: string): Promise<void> {
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
}

const fila = (page: Page, id: number) => page.getByTestId('oferta-fila').filter({ has: page.locator(`[data-id="${id}"]`) })
const avisoOfertas = (page: Page, titulo: string) => page.getByTestId('ofertas-aviso-cartel').filter({ hasText: titulo })
const avisoHoy = (page: Page, titulo: string) => page.getByTestId('hoy-aviso-cartel').filter({ hasText: titulo })
async function irALaLista(page: Page): Promise<void> {
  await page.goto('/#/ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}

// RN-25, CP-150.
test('CP-150: sube el costo en la ficha del producto, la oferta se apaga, avisa, y guardarla corregida la prende', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Galletitas Oreo')
  const o = await ofertaA1650(page, p)
  try {
    await cajaVacia(page)
    await escanear(page, p.ean, '$1.650')

    // El costo sube desde la ficha del producto.
    await page.goto(`/#/productos/${p.id}`)
    const panel = page.getByTestId('ficha-panel')
    await expect(panel.getByRole('heading', { name: p.nombre, level: 2 })).toBeVisible()
    await panel.getByLabel('Costo', { exact: true }).fill('1700')
    await panel.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByTestId('producto-guardado')).toBeVisible()
    expect(await leerOferta(page, o.id)).toMatchObject({ estado: 'ACTIVA', vigente: false, apagada: { motivo: 'SUBIO_COSTO', costo_centavos: 170_000, precio_centavos: 165_000 } })

    // Lo que ya estaba no cambia; lo que se carga después va a precio normal ($1.650 + $1.990).
    await irACaja(page)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.650')
    await escanear(page, p.ean, '$3.640')

    await irALaLista(page)
    const aviso = avisoOfertas(page, o.titulo)
    await expect(aviso).toContainText(`Sacá el cartel de ${o.titulo}.`)
    await expect(aviso).toContainText(DETALLE)
    const f = fila(page, o.id)
    await expect(f.getByTestId('oferta-estado')).toHaveText(ESTADO)
    await expect(f.getByTestId('oferta-fila-cartel')).toHaveCount(0)
    await expect(f.getByTestId('oferta-fila-whatsapp')).toHaveCount(0)
    await captura(page, 'ofertas-apagada')
    await page.getByTestId('resumen-activas').click()
    await expect(f).toHaveCount(0)

    await page.goto('/#/hoy')
    await expect(avisoHoy(page, o.titulo)).toContainText(DETALLE)
    await expect(avisoHoy(page, o.titulo).getByRole('button', { name: 'Ya lo saqué' })).toBeVisible()
    await captura(page, 'hoy-apagada')

    // «Ya lo saqué»: se va el aviso, la oferta sigue apagada.
    await irALaLista(page)
    await avisoOfertas(page, o.titulo).getByTestId('ofertas-cartel-sacado').click()
    await expect(avisoOfertas(page, o.titulo)).toHaveCount(0)
    await expect(f.getByTestId('oferta-estado')).toHaveText(ESTADO)
    await page.reload()
    await expect(f.getByTestId('oferta-estado')).toHaveText(ESTADO)
    await expect(avisoOfertas(page, o.titulo)).toHaveCount(0)
    await page.goto('/#/hoy')
    await expect(page.getByTestId('hoy-actualizar')).toHaveText('Actualizar')
    await expect(avisoHoy(page, o.titulo)).toHaveCount(0)

    // Guardarla con el precio corregido la vuelve a prender. Va con otra oferta, que no pasó por ningún ticket: un
    // renglón escaneado, aunque se descarte, ya cuenta como venta y deja el precio en solo lectura.
    const p2 = await producto(page, 'Galletitas Pepas')
    const o2 = await ofertaA1650(page, p2)
    try {
      await subirCostoPorCompra(page, p2)
      await page.goto(`/#/ofertas/${o2.id}`)
      await expect(page.getByTestId('oferta-estado-ficha')).toHaveText(ESTADO)
      await expect(page.getByTestId('oferta-apagada')).toContainText('Se apagó sola: la caja cobra el precio normal.')
      await expect(page.getByTestId('oferta-apagada')).toContainText('Subió el costo a $1.700. Vuelve cuando la guardes.')
      await expect(page.getByTestId('oferta-publicar-ficha')).toHaveCount(0)
      await expect(page.getByTestId('oferta-whatsapp')).toHaveCount(0)
      await expect(page.getByRole('button', { name: 'Ya lo saqué' })).toHaveCount(0)
      await captura(page, 'ficha-apagada')
      await page.getByTestId('oferta-precio').fill('1960')
      await page.getByTestId('oferta-guardar').click()
      await expect(page.getByTestId('oferta-ok')).toBeVisible()
      await expect(page.getByTestId('oferta-apagada')).toHaveCount(0)
      await expect(page.getByTestId('oferta-estado-ficha')).not.toHaveText(ESTADO)
      expect(await leerOferta(page, o2.id)).toMatchObject({ vigente: true, apagada: null })

      await cajaVacia(page)
      await escanear(page, p2.ean, '$1.960')
    } finally {
      await limpiarTicketSiExiste(page)
      await limpiar(page, o2.id)
    }
  } finally {
    await limpiarTicketSiExiste(page)
    await limpiar(page, o.id)
  }
})

// RN-25: con ventas solo se puede activar igual, con el PIN del Dueño.
test('RN-25: apagada con ventas: «Guardar» sin cambios avisa que queda bajo el costo y con el PIN la prende', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Alfajor Triple')
  const o = await ofertaA1650(page, p)
  try {
    await cajaVacia(page)
    await escanear(page, p.ean, '$1.650')
    const cobro = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 165_000, efectivo_recibido_centavos: 165_000 }] }))
    expect(cobro.status(), await cobro.text()).toBe(200)

    await subirCostoPorCompra(page, p)

    await page.goto(`/#/ofertas/${o.id}`)
    await expect(page.getByTestId('oferta-apagada')).toContainText('Subió el costo a $1.700. Vuelve cuando la guardes.')
    await expect(page.getByTestId('oferta-nota')).toHaveCount(0)
    const guardar = page.getByTestId('oferta-guardar')
    await expect(guardar).toBeEnabled()
    await guardar.click()
    const bajo = page.getByTestId('sim-bajo-piso')
    await expect(bajo).toContainText('El precio queda por debajo del costo ($1.700).')
    await expect(bajo).toContainText('Se puede activar igual con el PIN del Dueño.')
    await expect(page.getByText('Activar una oferta bajo el costo queda registrado.')).toBeVisible()
    expect((await leerOferta(page, o.id)).apagada).not.toBeNull()
    await captura(page, 'ficha-apagada-con-ventas-pin')

    const pin = page.getByTestId('oferta-pin')
    await pin.fill(PIN_E2E)
    await pin.press('Enter')
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    await expect(page.getByTestId('oferta-apagada')).toHaveCount(0)
    expect(await leerOferta(page, o.id)).toMatchObject({ vigente: true, apagada: null })

    await cajaVacia(page)
    await escanear(page, p.ean, '$1.650')
  } finally {
    await limpiarTicketSiExiste(page)
    await limpiar(page, o.id)
  }
})

// Láminas P-Ofertas-apagadas-marcando y -error, e I-Hoy-apagadas-y-terminadas (avisos simulados).
test('avisos: mientras marca no se puede marcar otro, el error queda en el que falló y en Hoy van primero las apagadas', async ({ page }) => {
  const comun = { termino_en: enDias(-1), termino_dia: '2026-12-20' }
  const apagada = (oferta_id: number, titulo: string) => ({
    ...comun, oferta_id, titulo, tipo: 'APAGADA', impreso_en: null,
    apagada: { motivo: 'SUBIO_COSTO', desde: enDias(-1), producto_nombre: titulo, grupo: false, costo_centavos: 170_000, precio_centavos: 165_000, por_kilo: false, cartel_sacado: false },
  })
  const terminada = (oferta_id: number, titulo: string) => ({ ...comun, oferta_id, titulo, tipo: 'TERMINADA', impreso_en: enDias(-6), apagada: null })
  const avisos = [terminada(901, 'Sidra'), apagada(902, 'Oreo'), terminada(903, 'Turrón'), terminada(904, 'Budín'), apagada(905, 'Fernet'), terminada(906, 'Jugo')]
  let soltar = (): void => {}
  const espera = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/ofertas/carteles/colgados', (r) => r.fulfill({ json: { avisos } }))
  await page.route('**/api/ofertas/carteles/sacados', async (r) => {
    await espera
    await r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'No se pudo guardar.' } } })
  })
  await abrirEmparejada(page)

  await irALaLista(page)
  // En Ofertas salen como aviso solo las apagadas.
  const enLista = page.getByTestId('ofertas-aviso-cartel')
  await expect(enLista).toHaveCount(2)
  const botones = page.getByTestId('ofertas-cartel-sacado')
  await botones.first().click()
  await expect(botones.nth(0)).toBeDisabled()
  await expect(botones.nth(1)).toBeDisabled()
  soltar()
  await expect(avisoOfertas(page, 'Oreo')).toContainText('No se pudo guardar.')
  await expect(avisoOfertas(page, 'Fernet')).not.toContainText('No se pudo guardar.')
  await expect(enLista).toHaveCount(2)
  await expect(botones.nth(0)).toBeEnabled()

  await page.goto('/#/hoy')
  const enHoy = page.getByTestId('hoy-aviso-cartel')
  await expect(enHoy).toHaveCount(3)
  await expect(enHoy.nth(0)).toContainText('Sacá el cartel de Oreo.')
  await expect(enHoy.nth(1)).toContainText('Sacá el cartel de Fernet.')
  await expect(enHoy.nth(2)).toContainText('Sacá los carteles de 4 ofertas.')
  await expect(enHoy.nth(2)).toContainText('Sidra, Turrón, Budín y Jugo.')
  await captura(page, 'hoy-apagadas-y-terminadas')
})
