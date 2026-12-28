// T-PC6-02 (RF-18, RF-90, HU-14, CP-70, RN-15, RN-21, @PC-6): Reposición y pedidos al proveedor.
//
// Contrato de pantalla que asume la spec:
//   - #/compras/reposicion: h1 «Compras», desplegable de días (reposicion-dias; «otro» abre reposicion-otro), renglones de
//     proveedor (reposicion-proveedor, se eligen con clic), el grupo elegido (reposicion-grupo) con «Armar el pedido» /
//     «Editar el pedido» y filas reposicion-fila.
//   - Borrador: h2 «<proveedor> · borrador», buscador pedido-buscar, filas pedido-item con «Menos», «Más», «Cantidad» (en
//     packs si entra justo), «Unidades por pack» en el renglón elegido y «Quitar»; a la derecha «Así le llega» con la vista
//     previa, «Incluir el último costo», «Copiar el texto» y «Enviar por WhatsApp» o «Marcar como enviado».
//   - Enviado: [data-testid="pedido-enviado-estado"] = «Enviado el dd/mm por WhatsApp a <contacto>. Ya no se puede
//     cambiar.», solo lectura, con «Copiar el texto» y «Abrir WhatsApp».
//   - Historial: #/compras/reposicion/pedidos: lista con «Todos · Borradores · Enviados · Recibidos».
// Datos por API con nombres únicos: el backend se comparte entre specs y la lista de reposición trae todas las ventas.
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

let contador = 0

function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return base12 + String((10 - (suma % 10)) % 10)
}

/** EAN-13 de prefijo 779 con nueve dígitos al azar (el backend se comparte entre specs). */
function eanUnico(): string {
  return ean13('779' + String(Math.floor(Math.random() * 1e9)).padStart(9, '0'))
}

interface Datos {
  s: string
  proveedorId: number
  proveedor: string
  yerba: string
  azucar: string
  eanYerba: string
  eanAzucar: string
}

async function categoriaGeneral(page: Page): Promise<number> {
  const r = await page.request.get('/api/categorias')
  expect(r.status()).toBe(200)
  const c = ((await r.json()) as Array<{ id: number; nombre: string }>).find((x) => x.nombre === 'General')
  if (!c) throw new Error('categoría General no encontrada')
  return c.id
}

async function crearProveedor(page: Page, nombre: string, telefono: string | null): Promise<number> {
  const r = await page.request.post('/api/proveedores', {
    headers: { Origin: ORIGEN },
    data: { nombre, cuit: null, telefono, contacto: null, dias_visita: null, notas: null },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

async function crearProducto(
  page: Page,
  p: { nombre: string; proveedorId: number | null; costo: number; precio: number; ean: string; pack?: { ean: string; unidades: number } },
): Promise<number> {
  const cat = await categoriaGeneral(page)
  const c = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre: p.nombre,
      marca: null,
      categoria_id: cat,
      proveedor_id: p.proveedorId,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: p.costo,
      precio_venta_centavos: p.precio,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(c.status(), await c.text()).toBe(201)
  const id = ((await c.json()) as { id: number }).id
  const cods: Array<{ codigo: string; unidades_por_pack: number; precio_pack_centavos: number | null }> = [{ codigo: p.ean, unidades_por_pack: 1, precio_pack_centavos: null }]
  if (p.pack) cods.push({ codigo: p.pack.ean, unidades_por_pack: p.pack.unidades, precio_pack_centavos: p.precio * p.pack.unidades })
  for (const d of cods) {
    const r = await page.request.post(`/api/productos/${id}/codigos`, { headers: { Origin: ORIGEN }, data: d })
    expect(r.status(), await r.text()).toBe(201)
  }
  return id
}

async function escanearAPI(page: Page, codigo: string, cantidad: number): Promise<void> {
  const e = await page.request.post('/api/caja/ticket/escanear', {
    headers: { Origin: ORIGEN },
    data: { codigo, origen: 'teclado', multiplicador: cantidad, importe_centavos: null },
  })
  expect(e.status(), await e.text()).toBe(200)
}

/** Proveedor con Yerba (pack de 12, 24 vendidas) y Azúcar (pack de 10, 12 vendidas): HU-14. */
async function prepararDatos(page: Page, telefono: string | null = '011 15-1234-5678'): Promise<Datos> {
  const s = `${Date.now()}${++contador}`
  const proveedor = `Distribuidora ${s}`
  const proveedorId = await crearProveedor(page, proveedor, telefono)
  const yerba = `Yerba ${s}`
  const azucar = `Azúcar ${s}`
  const eanYerba = eanUnico()
  const eanAzucar = eanUnico()
  await crearProducto(page, { nombre: yerba, proveedorId, costo: 330_000, precio: 50_000, ean: eanYerba, pack: { ean: eanUnico(), unidades: 12 } })
  await crearProducto(page, { nombre: azucar, proveedorId, costo: 95_000, precio: 20_000, ean: eanAzucar, pack: { ean: eanUnico(), unidades: 10 } })
  await limpiarTicketSiExiste(page)
  await escanearAPI(page, eanYerba, 24)
  await escanearAPI(page, eanAzucar, 12)
  const total = 24 * 50_000 + 12 * 20_000
  const c = await page.request.post('/api/caja/ticket/cobrar', {
    headers: { Origin: ORIGEN },
    data: { pagos: [{ medio: 'EFECTIVO', monto_centavos: total, efectivo_recibido_centavos: total }], imprimir: false },
  })
  expect(c.status(), await c.text()).toBe(200)
  return { s, proveedorId, proveedor, yerba, azucar, eanYerba, eanAzucar }
}

async function entrar(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
}

async function irAReposicion(page: Page, d: Datos): Promise<void> {
  // Recarga: la lista de proveedores de Compras se pide al montar y esta spec da de alta proveedores por API.
  await page.goto('/#/compras/reposicion')
  await page.reload()
  await expect(page.getByTestId('pestanas-compras-reposicion')).toHaveAttribute('aria-selected', 'true')
  await elegirProveedor(page, d.proveedor)
}

async function elegirProveedor(page: Page, proveedor: string): Promise<void> {
  await page.getByTestId('reposicion-proveedor').filter({ hasText: proveedor }).click()
  await expect(page.getByTestId('reposicion-grupo')).toHaveAttribute('data-proveedor', proveedor)
}

async function armar(page: Page, d: Datos): Promise<void> {
  await irAReposicion(page, d)
  await page.getByRole('button', { name: 'Armar el pedido' }).click()
  await expect(page).toHaveURL(/#\/compras\/reposicion\/pedidos\/\d+$/)
  await expect(page.getByRole('heading', { name: `${d.proveedor} · borrador`, level: 2 })).toBeVisible()
}

function fila(page: Page, nombre: string) {
  return page.getByTestId('pedido-item').filter({ hasText: nombre })
}

async function esperarGuardado(page: Page): Promise<void> {
  await expect(page.getByTestId('pedido-guardado')).toHaveText('Guardado')
}

async function idPedidoDeUrl(page: Page): Promise<number> {
  return Number(/pedidos\/(\d+)$/.exec(page.url())![1])
}

test.beforeEach(async ({ page }) => {
  await page.context().route(/wa\.me/, (ruta) => ruta.fulfill({ status: 200, contentType: 'text/html', body: '<p>WhatsApp</p>' }))
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: ORIGEN })
})

// HU-14 «Reposición por rotación» + «Pedido al proveedor desde la reposición», CP-70 (con teléfono), cambios 1 y 3.
test('HU-14: rotación 24 y 12 en orden; armar, «+» en yerba = 3 packs (36); enviar por WhatsApp sin costos y queda solo lectura', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await irAReposicion(page, d)

  const filas = page.getByTestId('reposicion-fila')
  await expect(filas).toHaveCount(2)
  await expect(filas.nth(0)).toContainText(d.yerba)
  await expect(filas.nth(0)).toContainText('24')
  await expect(filas.nth(0)).toContainText('12')
  await expect(filas.nth(1)).toContainText(d.azucar)
  await expect(page.getByTestId('reposicion-grupo')).toContainText('2 productos')

  await page.getByRole('button', { name: 'Armar el pedido' }).click()
  await expect(page).toHaveURL(/#\/compras\/reposicion\/pedidos\/\d+$/)
  await expect(page.getByRole('heading', { name: `${d.proveedor} · borrador`, level: 2 })).toBeVisible()
  const items = page.getByTestId('pedido-item')
  await expect(items).toHaveCount(2)
  await expect(fila(page, d.yerba).getByLabel('Cantidad')).toHaveValue('2')
  await expect(fila(page, d.azucar).getByLabel('Cantidad')).toHaveValue('2') // RF-18: se sugiere en packs enteros (12 vendidas, pack de 10 = 2 packs)
  await expect(fila(page, d.azucar).getByTestId('pedido-son')).toHaveText('20 u.')

  const guardar = page.waitForResponse((r) => r.request().method() === 'PUT' && /\/api\/pedidos\/\d+$/.test(new URL(r.url()).pathname))
  await fila(page, d.yerba).getByLabel('Más').click()
  await expect(fila(page, d.yerba).getByLabel('Cantidad')).toHaveValue('3')
  await expect(fila(page, d.yerba).getByTestId('pedido-son')).toHaveText('36 u.')
  expect((await guardar).status()).toBe(200)
  await esperarGuardado(page)

  const vista = page.getByTestId('enviar-vista-previa')
  await expect(vista).toContainText(`• 3 packs ${d.yerba}`)
  await expect(vista).toContainText(`• 2 packs ${d.azucar}`)
  expect(await vista.innerText()).not.toContain('$')

  await page.getByRole('button', { name: 'Copiar el texto' }).click()
  await expect(page.getByRole('button', { name: 'Copiado' })).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(`• 3 packs ${d.yerba}`)

  const emergente = page.waitForEvent('popup')
  await page.getByRole('button', { name: 'Mandar por WhatsApp' }).click()
  const wa = await emergente
  await wa.waitForURL(/^https:\/\/wa\.me\/5491112345678\?text=/)
  const textoWa = decodeURIComponent(new URL(wa.url()).searchParams.get('text') ?? '')
  expect(textoWa).toContain(`• 3 packs ${d.yerba}`)
  expect(textoWa).not.toContain('$')
  await wa.close()

  // Cambio 1: la insignia dice cuándo y cómo se mandó; el texto mandado se puede volver a copiar.
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText(/Enviado el \d{2}\/\d{2} por WhatsApp/)
  await page.getByTestId('pedido-copiar').click()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(`• 3 packs ${d.yerba}`)
  await expect(page.getByTestId('pedido-abrir-whatsapp')).toHaveAttribute('href', /^https:\/\/wa\.me\/5491112345678\?text=/)

  // Cambio 3 (CP-70, «no se puede editar»): ni botones ni campos editables.
  await expect(page.getByRole('button', { name: 'Más' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Menos' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Quitar' })).toHaveCount(0)
  await expect(page.getByLabel('Cantidad')).toHaveCount(0)
  await expect(page.getByLabel('Unidades por pack')).toHaveCount(0)
  await expect(page.getByTestId('enviar-confirmar')).toHaveCount(0)
})

// Cambio 2: con costos la vista previa y el enlace llevan «$»; sin costos, ninguno.
test('HU-14: «Incluir el último costo» muestra el total estimado y el texto y el enlace de WhatsApp llevan «$»', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)

  await page.getByLabel('Incluir el último costo').check()
  await expect(page.getByTestId('pedido-total')).toHaveText('$98.200', { timeout: 10_000 })
  await expect(fila(page, d.yerba).getByTestId('pedido-costo')).toHaveText('$3.300')
  await expect(fila(page, d.azucar).getByTestId('pedido-costo')).toHaveText('$950')
  await esperarGuardado(page)

  const vista = page.getByTestId('enviar-vista-previa')
  await expect(vista).toContainText('$3.300')
  await expect(vista).toContainText('Total estimado: $98.200')
  const emergente = page.waitForEvent('popup')
  await page.getByRole('button', { name: 'Mandar por WhatsApp' }).click()
  const wa = await emergente
  await wa.waitForURL(/^https:\/\/wa\.me\/5491112345678\?text=/)
  expect(decodeURIComponent(new URL(wa.url()).searchParams.get('text') ?? '')).toContain('$')
  await wa.close()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Enviado el')
  await expect(fila(page, d.yerba).getByTestId('pedido-costo')).toHaveText('$3.300')
  await expect(page.getByTestId('pedido-total')).toHaveText('$98.200')
})

// H19 (AUDITORIA-PC-6): tildar «Incluir último costo» y tocar enviar enseguida no puede perder los costos.
for (const esperaMs of [0, 700]) {
test(`HU-14: enviar a los ${esperaMs} ms de tildar «Incluir el último costo» espera al guardado y envía con costos`, async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)

  // El guardado tarda: el envío tiene que esperarlo.
  await page.route(/\/api\/pedidos\/\d+$/, async (ruta) => {
    if (ruta.request().method() === 'PUT') await new Promise((r) => setTimeout(r, 1200))
    await ruta.continue()
  })
  await page.getByLabel('Incluir el último costo').check()
  await page.waitForTimeout(esperaMs) // 0: el guardado aún no salió; 700: salió y todavía no volvió
  const emergente = page.waitForEvent('popup')
  await page.getByRole('button', { name: 'Mandar por WhatsApp' }).click()
  const wa = await emergente
  await wa.waitForURL(/^https:\/\/wa\.me\/5491112345678\?text=/)
  expect(decodeURIComponent(new URL(wa.url()).searchParams.get('text') ?? '')).toContain('$3.300')
  await wa.close()
  const enviado = (await (await page.request.get(`/api/pedidos/${await idPedidoDeUrl(page)}`)).json()) as { texto_enviado: string }
  expect(enviado.texto_enviado).toContain('$3.300')
})
}

// I34: la ventana de la caja (Tauri) no abre ventanas en blanco; el enlace se pide cuando ya se conoce.
test('RF-90: en la ventana de la caja, enviar pide el enlace de WhatsApp ya armado', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)
  await page.evaluate(() => {
    const pedidas: string[] = []
    Object.assign(window, { POS_VENTANA: true, pedidas, open: (u: string) => (pedidas.push(u), null) })
  })
  await page.getByRole('button', { name: 'Mandar por WhatsApp' }).click()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('por WhatsApp')
  const pedidas = await page.evaluate(() => (window as unknown as { pedidas: string[] }).pedidas)
  expect(pedidas.at(-1)).toMatch(/^https:\/\/wa\.me\/5491112345678\?text=/)
  // Sin respuesta de la ventana, se avisa; el enlace queda a mano.
  await expect(page.getByTestId('aviso-enlace')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('pedido-abrir-whatsapp')).toBeVisible()
})

// CP-70: proveedor sin teléfono válido.
test('CP-70: sin teléfono avisa que no hay WhatsApp, «Copiar el texto» sirve y «Marcar como enviado» no abre ningún enlace', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page, null)
  await irAReposicion(page, d)
  await page.getByRole('button', { name: 'Armar el pedido' }).click()
  await expect(page.getByRole('heading', { name: `${d.proveedor} · borrador`, level: 2 })).toBeVisible()

  await expect(page.getByTestId('enviar-sin-telefono')).toBeVisible()
  await expect(page.getByTestId('enviar-ir-ficha')).toHaveAttribute('href', /#\/compras\/proveedores\/\d+$/)
  await expect(page.getByRole('button', { name: 'Mandar por WhatsApp' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Copiar el texto' }).click()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(`• 2 packs ${d.yerba}`)

  let ventanas = 0
  page.context().on('page', () => ventanas++)
  await page.getByRole('button', { name: 'Marcar como enviado' }).click()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Enviado el')
  await expect(page.getByTestId('pedido-abrir-whatsapp')).toHaveCount(0)
  await page.getByTestId('pedido-copiar').click()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(`• 2 packs ${d.azucar}`)
  expect(ventanas).toBe(0)
})

// Cambios 3 y 5: 409 con dos pestañas y proveedor dado de baja.
test('409: el pedido ya enviado en otra pestaña se muestra enviado con aviso; proveedor de baja muestra el mensaje del backend', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)
  const id = await idPedidoDeUrl(page)

  // Otra pestaña lo envía.
  const r = await page.request.post(`/api/pedidos/${id}/enviar`, { headers: { Origin: ORIGEN }, data: {} })
  expect(r.status(), await r.text()).toBe(200)
  await fila(page, d.yerba).getByLabel('Más').click()
  await expect(page.getByTestId('pedido-aviso-enviado')).toContainText('Ese pedido ya se envió y no se puede editar.')
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Enviado el')
  await expect(page.getByRole('button', { name: 'Más' })).toHaveCount(0)

  // Proveedor de baja (cambio 5): el mensaje es el del backend.
  const e = await prepararDatos(page)
  await armar(page, e)
  const baja = await page.request.post(`/api/proveedores/${e.proveedorId}/baja`, { headers: { Origin: ORIGEN } })
  expect(baja.status(), await baja.text()).toBe(204)
  await page.getByRole('button', { name: 'Mandar por WhatsApp' }).click()
  await expect(page.getByTestId('pedido-error')).toContainText('El proveedor está dado de baja.')
})

test('descartar: el modal pide confirmar y el borrador desaparece (el grupo vuelve a «Armar el pedido»)', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)
  const id = await idPedidoDeUrl(page)
  await page.getByTestId('pedido-descartar').click()
  const modal = page.getByRole('dialog', { name: 'Descartar el pedido' })
  await expect(modal.getByText('No se puede deshacer.')).toBeVisible()
  await modal.getByRole('button', { name: 'Descartar pedido' }).click()
  await expect(page).toHaveURL(/#\/compras\/reposicion$/)
  expect((await page.request.get(`/api/pedidos/${id}`)).status()).toBe(404)
  await elegirProveedor(page, d.proveedor)
  await expect(page.getByTestId('reposicion-armar')).toBeVisible()
})

test('«Otro» con 91 días muestra el error sin pedir al backend y la tabla no salta', async ({ page }) => {
  await entrar(page)
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (new URL(r.url()).pathname === '/api/reposicion') pedidos.push(new URL(r.url()).search)
  })
  await page.goto('/#/compras/reposicion')
  await expect(page.getByTestId('pestanas-compras-reposicion')).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByTestId('tabla-reposicion')).toBeVisible()
  await page.getByTestId('reposicion-dias').selectOption('otro')
  await page.getByTestId('reposicion-otro').fill('91')
  await expect(page.getByTestId('reposicion-error-dias')).toHaveText('Elegí entre 1 y 90 días.')
  await expect(page.getByTestId('tabla-reposicion')).toBeVisible()
  expect(pedidos.some((q) => q.includes('dias=91'))).toBe(false)
  await page.getByTestId('reposicion-otro').fill('15')
  await expect(page.getByTestId('reposicion-error-dias')).toHaveCount(0)
  await expect.poll(() => pedidos.some((q) => q.includes('dias=15'))).toBe(true)
})

test('historial: lista con Todos, Borradores y Enviados; el renglón abre el pedido', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const a = await prepararDatos(page)
  await armar(page, a)
  const idA = await idPedidoDeUrl(page)
  const e = await page.request.post(`/api/pedidos/${idA}/enviar`, { headers: { Origin: ORIGEN }, data: {} })
  expect(e.status()).toBe(200)
  const b = await prepararDatos(page)
  await armar(page, b)
  await page.goto('/#/compras/reposicion')
  await page.getByTestId('pestanas-compras-pedidos').click()
  await expect(page.getByTestId('pestanas-compras-pedidos')).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
  const filas = page.getByTestId('pedido-fila')
  await expect(filas.filter({ hasText: a.proveedor })).toContainText('Enviado el')
  await expect(filas.filter({ hasText: b.proveedor })).toContainText('Borrador')
  await page.getByRole('radio', { name: 'Borradores' }).click()
  await expect(filas.filter({ hasText: b.proveedor })).toHaveCount(1)
  await expect(filas.filter({ hasText: a.proveedor })).toHaveCount(0)
  await page.getByRole('radio', { name: 'Enviados' }).click()
  await expect(filas.filter({ hasText: a.proveedor })).toHaveCount(1)
  await expect(filas.filter({ hasText: b.proveedor })).toHaveCount(0)
  await filas.filter({ hasText: a.proveedor }).click()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Enviado el')
})

// Cambio 4: doble toque y borradores frescos.
test('«Armar el pedido»: un doble toque crea un solo borrador y, si ya hay uno, abre ese', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  const creados: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/pedidos') creados.push(r.url())
  })
  await irAReposicion(page, d)
  await page.getByTestId('reposicion-armar').dblclick()
  await expect(page).toHaveURL(/#\/compras\/reposicion\/pedidos\/\d+$/)
  expect(creados).toHaveLength(1)
  const id = await idPedidoDeUrl(page)

  // La lista quedó vieja: otro borrador ya existe para este proveedor. «Armar pedido» abre el que hay.
  const e = await prepararDatos(page)
  await irAReposicion(page, e)
  const ya = await page.request.post('/api/pedidos', {
    headers: { Origin: ORIGEN },
    data: { proveedor_id: e.proveedorId, incluye_costos: false, items: [{ producto_id: await productoId(page, e.yerba), cantidad_milesimas: 24000, unidades_por_pack: 12, cantidad_sugerida_milesimas: 24000 }] },
  })
  expect(ya.status(), await ya.text()).toBe(201)
  const idYa = ((await ya.json()) as { id: number }).id
  creados.length = 0
  await page.getByTestId('reposicion-armar').click()
  await expect(page).toHaveURL(new RegExp(`#/compras/reposicion/pedidos/${idYa}$`))
  expect(creados).toHaveLength(0)
  expect(id).not.toBe(idYa)
})

async function productoId(page: Page, nombre: string): Promise<number> {
  const r = await page.request.get(`/api/productos?texto=${encodeURIComponent(nombre)}`)
  return ((await r.json()) as Array<{ id: number }>)[0]!.id
}

// RN-15: en el borrador la lectura suma el producto; en la lista suena error.
test('lector: en el borrador suma el producto y en la lista se ignora con sonido de error', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  const fideos = `Fideos ${d.s}`
  const eanFideos = eanUnico()
  await crearProducto(page, { nombre: fideos, proveedorId: d.proveedorId, costo: 100_000, precio: 150_000, ean: eanFideos })
  await irAReposicion(page, d)

  // En la lista: se ignora, suena el error y no pasa nada más.
  const antes = await tonosError(page)
  await page.getByRole('heading', { name: 'Compras', level: 1 }).click()
  await escanearConLector(page, eanFideos)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(page.getByTestId('reposicion-fila')).toHaveCount(2)

  await page.getByRole('button', { name: 'Armar el pedido' }).click()
  await expect(page.getByTestId('pedido-item')).toHaveCount(2)
  await page.getByRole('heading', { name: `${d.proveedor} · borrador`, level: 2 }).click()
  await escanearConLector(page, eanFideos)
  await expect(page.getByTestId('pedido-item')).toHaveCount(3)
  await expect(fila(page, fideos).getByLabel('Cantidad')).toHaveValue('1')
  await expect(page.getByTestId('pedido-buscar')).toHaveValue('')

  // Con un modal abierto la lectura se ignora (RN-15).
  await page.getByTestId('pedido-descartar').click()
  await expect(page.getByRole('dialog', { name: 'Descartar el pedido' })).toBeVisible()
  const antes2 = await tonosError(page)
  await escanearConLector(page, eanFideos)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes2)
  await expect(page.getByTestId('pedido-item')).toHaveCount(3)
})

// Cambio 6: lo tecleado pasa a milésimas sin float; lo inválido no se guarda.
test('cantidades: «0» y letras marcan el campo y no guardan; un pack inválido tampoco', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await prepararDatos(page)
  await armar(page, d)
  const puts: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'PUT') puts.push(r.postData() ?? '')
  })
  const cant = fila(page, d.yerba).getByLabel('Cantidad')
  await cant.fill('0')
  await expect(cant).toHaveAttribute('aria-invalid', 'true')
  await cant.fill('abc')
  await expect(cant).toHaveAttribute('aria-invalid', 'true')
  // «Pack de» aparece al tocar el renglón.
  await cant.click()
  const pack = fila(page, d.yerba).getByLabel('Unidades por pack')
  await pack.fill('10000')
  await expect(pack).toHaveAttribute('aria-invalid', 'true')
  await page.waitForTimeout(700)
  expect(puts).toHaveLength(0)
  await cant.fill('30')
  await expect(cant).not.toHaveAttribute('aria-invalid', 'true')
  await expect.poll(() => puts.length).toBe(1)
  expect(JSON.parse(puts[0]!).items.find((i: { cantidad_milesimas: number }) => i.cantidad_milesimas === 360000)).toBeTruthy()
})
