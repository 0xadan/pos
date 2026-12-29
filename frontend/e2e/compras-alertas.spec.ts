// Compra a mano con alertas de costo (HU-20, HU-12, RF-72, RF-65; T-PC5-09, tanda 4). @PC-5.
// Backend real con el umbral de siempre (alerta_costo_pb = 1000 en config/features.json). Sin Gemini.
//
// Contrato de pantalla que asume la spec:
//   - #/compras/nueva: cada línea con alerta (suba de costo mayor al umbral o margen bajo) muestra bajo el nombre
//     «Subió X%» (linea-alerta-variacion) y «Margen bajo: N %» (linea-margen-bajo); debajo de la tabla,
//     el sugerido de la primera suba (aviso-alerta-costo). Sin «Cambiar precio».
//   - Al guardar se navega a #/compras/<id>: «Compra guardada.» (compra-guardada-aviso), tarjetas de «Alertas de costo»
//     (alerta-costo) con el precio nuevo y «Aplicar N precios» (aplicar-precios), y «Cargar otra» (cargar-otra).
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada } from './ayudas'

interface Revision {
  alerta_costo: boolean
  margen_bajo: boolean
  variacion_pb: number | null
  precio_vigente_centavos: number | null
  precio_sugerido_centavos: number | null
}

const CAPTURAS = process.env.POS_CAPTURAS_T3 ?? ''
async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS === '') return
  await page.setViewportSize({ width: 1366, height: 768 })
  await page.mouse.move(0, 0)
  await page.screenshot({ path: `${CAPTURAS}/${nombre}.png`, animations: 'disabled' })
}

/** $1.250,50 a partir de centavos (el mismo formato que la pantalla; acá solo para comparar). */
function pesos(centavos: number, kg = false): string {
  const resto = centavos % 100
  const enteros = String((centavos - resto) / 100).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  return `$${enteros}${resto === 0 ? '' : `,${String(resto).padStart(2, '0')}`}${kg ? '/kg' : ''}`
}

async function crearProveedor(page: Page, nombre: string): Promise<void> {
  const r = await page.request.post('/api/proveedores', {
    headers: { Origin: ORIGEN },
    data: { nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
  })
  expect([201, 409], await r.text()).toContain(r.status())
}

/** Producto con costo conocido (una sola vez por nombre). Devuelve el id. */
async function producto(page: Page, nombre: string, tipo: 'NORMAL' | 'PESABLE', precio: number, costo: number, plu: number | null): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const r = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre,
      marca: null,
      categoria_id: cats.find((c) => c.nombre === 'General')?.id,
      proveedor_id: null,
      tipo,
      codigo_generico: null,
      plu,
      costo_centavos: costo,
      precio_venta_centavos: tipo === 'NORMAL' ? precio : null,
      precio_kg_centavos: tipo === 'PESABLE' ? precio : null,
      margen_estimado_pb: null,
    },
  })
  if (r.status() === 201) return ((await r.json()) as { id: number }).id
  const lista = (await (await page.request.get(`/api/productos?tipo=${tipo}`)).json()) as Array<{ id: number; nombre: string }>
  const ya = lista.find((x) => x.nombre === nombre)
  if (!ya) throw new Error(`no se pudo crear ${nombre}: ${r.status()} ${await r.text()}`)
  return ya.id
}

/** Lo que el backend dice de ese costo nuevo (la fuente de verdad de la vista previa). */
async function revisar(page: Page, productoId: number, costo: number): Promise<Revision> {
  const r = await page.request.post('/api/compras/revisar-costos', { headers: { Origin: ORIGEN }, data: { lineas: [{ producto_id: productoId, costo_unitario_centavos: costo }] } })
  expect(r.status(), await r.text()).toBe(200)
  return ((await r.json()) as { revisiones: Revision[] }).revisiones[0]
}

async function nuevaCompra(page: Page, proveedor: string): Promise<void> {
  await page.goto('/#/compras/nueva')
  await expect(page.getByRole('heading', { name: 'Cargar una compra', level: 2 })).toBeVisible()
  await page.getByLabel('Proveedor').selectOption({ label: proveedor })
}

async function lineaPorNombre(page: Page, nombre: string, cantidad: string, costo: string, etiquetaCosto = 'Costo unitario'): Promise<void> {
  const buscar = page.getByLabel('Código o nombre')
  await buscar.fill(nombre)
  await buscar.press('Enter')
  await expect(page.getByTestId('linea-nombre')).toHaveText(nombre)
  await page.getByLabel(cantidad === '' ? 'Cantidad' : /^Cantidad/).fill(cantidad)
  await page.getByLabel(etiquetaCosto).fill(costo)
  await page.getByLabel(etiquetaCosto).press('Enter')
}

const fila = (page: Page, nombre: string) => page.getByTestId('compra-linea').filter({ hasText: nombre })

// 1. HU-20 @PC-5 «Costo que subió más del umbral».
test('HU-20: el costo que sube más del umbral muestra «Subió 15%», el margen y el precio sugerido del backend', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Alertas E2E')
  // Costo $1.000 y precio $1.300: con la suba de 15 %, el sugerido supera el precio de hoy.
  const aceite = await producto(page, 'Aceite Alertas E2E', 'NORMAL', 130_000, 100_000, null)
  // Costo $500 y precio $1.000: con costo $900 el margen queda bajo.
  const yerba = await producto(page, 'Yerba Alertas E2E', 'NORMAL', 100_000, 50_000, null)
  // Pesable: costo $7.000/kg y precio $14.000/kg.
  const queso = await producto(page, 'Queso Alertas E2E', 'PESABLE', 1_400_000, 700_000, 368)
  await nuevaCompra(page, 'Distribuidora Alertas E2E')

  await lineaPorNombre(page, 'Aceite Alertas E2E', '6', '1150')
  const revAceite = await revisar(page, aceite, 115_000)
  expect(revAceite.alerta_costo).toBe(true)
  const a = fila(page, 'Aceite Alertas E2E')
  await expect(a.getByTestId('linea-alerta-variacion')).toHaveText('Subió 15 %')
  await expect(a.getByTestId('linea-margen-bajo')).toHaveCount(revAceite.margen_bajo ? 1 : 0)
  expect(revAceite.precio_sugerido_centavos).not.toBeNull()
  await expect(page.getByTestId('aviso-alerta-costo')).toContainText(`el precio sugerido es ${pesos(revAceite.precio_sugerido_centavos!)} (hoy ${pesos(revAceite.precio_vigente_centavos!)})`)
  // Sin «Cambiar precio» en la vista previa.
  await expect(page.getByRole('link', { name: 'Cambiar precio' })).toHaveCount(0)

  await lineaPorNombre(page, 'Yerba Alertas E2E', '4', '900')
  const revYerba = await revisar(page, yerba, 90_000)
  expect(revYerba.margen_bajo).toBe(true)
  const y = fila(page, 'Yerba Alertas E2E')
  await expect(y.getByTestId('linea-margen-bajo')).toHaveText(/^Margen bajo: -?\d+ %$/)
  await expect(y.getByTestId('linea-alerta-variacion')).toHaveText('Subió 80 %')

  await lineaPorNombre(page, 'Queso Alertas E2E', '4', '8400', 'Costo por kg')
  const revQueso = await revisar(page, queso, 840_000)
  expect(revQueso.alerta_costo).toBe(true)
  await expect(fila(page, 'Queso Alertas E2E').getByTestId('linea-alerta-variacion')).toBeVisible()
  // Al pie van el pago («Ya la pagué» por defecto) y el total.
  await expect(page.locator('[data-testid="pago-compra"][data-estado]')).toHaveAttribute('data-estado', 'PAGADA')
  await captura(page, 'CompraNuevaAlertas')
})

// 2. CompraGuardadaAlertas.
test('HU-20: al guardar se navega al detalle con «Compra guardada.», la tarjeta de alerta y «Cargar otra»', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Alertas Guardar E2E')
  const aceite = await producto(page, 'Aceite Alertas Guardar E2E', 'NORMAL', 200_000, 100_000, null)
  await nuevaCompra(page, 'Distribuidora Alertas Guardar E2E')
  await lineaPorNombre(page, 'Aceite Alertas Guardar E2E', '6', '1150')
  await expect(fila(page, 'Aceite Alertas Guardar E2E').getByTestId('linea-alerta-variacion')).toHaveText('Subió 15 %')
  // Con precio $2.000 el sugerido es menor: no se propone bajar el precio.
  await expect(page.getByTestId('aviso-alerta-costo')).toContainText('Tu precio de hoy ya cubre el margen de la categoría.')

  await page.getByTestId('guardar-compra').click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await expect(page.getByTestId('compra-guardada-aviso')).toContainText('Compra guardada.')
  const tarjeta = page.getByTestId('alerta-costo')
  await expect(tarjeta).toHaveCount(1)
  await expect(tarjeta.getByTestId('alerta-nombre')).toHaveText('Aceite Alertas Guardar E2E')
  await expect(tarjeta.getByTestId('alerta-detalle')).toContainText('$1.000 → $1.150')
  await expect(page.getByTestId('cargar-otra')).toBeVisible()
  await expect(page.getByTestId('leer-otra-boleta')).toHaveCount(0)
  await captura(page, 'CompraGuardadaAlertas')

  // Lienzo 64be: la tarjeta trae el precio nuevo editable (arranca en el sugerido) y «Aplicar N precios».
  // RF-72, HU-20: «Aplicar» cambia el precio de venta de los tildados de una vez y lo dice; el precio queda en el producto.
  await expect(page.getByText('Precios para revisar · 1')).toBeVisible()
  // El sugerido no supera el precio de hoy: la fila arranca sin tildar; escribir un precio la tilda.
  await expect(tarjeta.getByRole('checkbox')).not.toBeChecked()
  await expect(page.getByTestId('aplicar-precios')).toBeDisabled()
  // El margen sigue al precio escrito: $900 con costo $1.150 pierde.
  await tarjeta.getByTestId('alerta-precio').fill('900')
  await expect(tarjeta.getByTestId('alerta-margen')).toHaveText(/→ -22 %\s*$/)
  await tarjeta.getByTestId('alerta-precio').fill('2350')
  await page.getByTestId('aplicar-precios').click()
  await expect(page.getByTestId('aplicar-precios-hecho')).toContainText('Se cambió 1 precio.')
  await expect(tarjeta.getByTestId('alerta-aplicado')).toHaveText('Precio cambiado')
  await expect(page.getByTestId('aplicar-precios')).toBeDisabled()
  const despues = (await (await page.request.get(`/api/productos/${aceite}`)).json()) as { precio_venta_centavos: number; costo_centavos: number }
  expect(despues.precio_venta_centavos).toBe(235_000)
  expect(despues.costo_centavos).toBe(115_000)

  // «Cargar otra» abre una compra nueva, vacía.
  await page.getByTestId('cargar-otra').click()
  await expect(page.getByRole('heading', { name: 'Cargar una compra', level: 2 })).toBeVisible()
  await expect(page.getByTestId('compra-linea')).toHaveCount(0)
})


// RF-65, RF-43 (decisión del Dueño, 2026-12-20): al cargar la compra se dice si ya se pagó o si queda a pagar; solo
// «Queda a pagar» anota el pago en la agenda, y la lista de compras lo muestra en la columna «Pago».
test('RF-65, RF-43: «Queda a pagar» anota el pago en la agenda; «Ya la pagué» no anota nada', async ({ page }) => {
  await abrirEmparejada(page)
  const sufijo = Date.now().toString(36)
  const proveedor = `Distribuidora Pago ${sufijo}`
  const nombre = `Arroz Pago ${sufijo}`
  await crearProveedor(page, proveedor)
  await producto(page, nombre, 'NORMAL', 200_000, 100_000, null)
  const pagosDe = async () =>
    ((await (await page.request.get('/api/pagos-pendientes')).json()) as Array<{ proveedor_nombre: string; monto_centavos: number; vence: string; estado: string }>).filter(
      (x) => x.proveedor_nombre === proveedor,
    )
  const vence = diaBA(10)

  // Por defecto «Ya la pagué»: no pide fecha ni anota nada.
  await nuevaCompra(page, proveedor)
  await expect(page.locator('[data-testid="pago-compra"][data-estado]')).toHaveAttribute('data-estado', 'PAGADA')
  await expect(page.getByTestId('pago-compra-vence')).toHaveCount(0)
  await lineaPorNombre(page, nombre, '2', '1000')
  await page.getByTestId('guardar-compra').click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  expect(await pagosDe()).toHaveLength(0)

  // «Queda a pagar» sin fecha no guarda y dice qué falta; con fecha, la compra y su pago nacen juntos.
  await nuevaCompra(page, proveedor)
  await page.getByTestId('pago-compra-pendiente').click()
  await lineaPorNombre(page, nombre, '3', '1000')
  await page.getByTestId('guardar-compra').click()
  await expect(page.getByText('Elegí cuándo vence el pago.')).toBeVisible()
  await expect(page).toHaveURL(/#\/compras\/nueva$/)
  await page.getByTestId('pago-compra-vence').fill(vence)
  await page.getByTestId('guardar-compra').click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  const pagos = await pagosDe()
  expect(pagos).toHaveLength(1)
  expect(pagos[0]).toMatchObject({ monto_centavos: 300_000, vence, estado: 'PENDIENTE' })

  // La lista de compras dice cómo está cada una.
  await page.getByTestId('pestanas-compras-compras').click()
  const filas = page.getByTestId('compra-fila').filter({ hasText: proveedor })
  await expect(filas).toHaveCount(2)
  await expect(filas.getByTestId('compra-pago').filter({ hasText: 'Queda a pagar · vence' })).toHaveCount(1)
  await expect(filas.getByTestId('compra-pago').filter({ hasText: 'Pagada' })).toHaveCount(1)
})

// --- CP-60 (tanda 5): una oferta por API que cumple el piso con el costo de hoy y deja de cumplirlo con el de la compra ---
function diaBA(offsetDias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offsetDias * 86_400_000))
}
function instanteBA(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}
/** «2 a $2.500» de un producto de costo $1.000 (piso 15 % sobre el costo: $2.300). Con costo $1.150,50 el piso pasa de $2.500. */
async function ofertaDosPor(page: Page, titulo: string, productoId: number): Promise<number> {
  const r = await page.request.post('/api/ofertas', {
    headers: { Origin: ORIGEN },
    data: {
      titulo,
      tipo: 'CANTIDAD',
      cantidad_minima: 2,
      precio_centavos: 250_000,
      vigencia_desde: instanteBA(-1, false),
      vigencia_hasta: instanteBA(30, true),
      items: [{ producto_id: productoId, cantidad_milesimas: 1000, rol: 'ITEM' }],
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number } }).oferta.id
}
async function terminarOferta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, { headers: { Origin: ORIGEN }, data: {} })
}
async function cantidadBajoPiso(page: Page): Promise<number> {
  const r = await page.request.get('/api/ofertas/alertas')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { alertas: unknown[] }).alertas.length
}
function textoBajoPiso(n: number): string {
  return n === 1 ? 'queda bajo tu margen mínimo.' : `${n} ofertas quedan bajo tu margen mínimo.`
}

// CP-60, RN-25: la compra a mano que sube el costo deja una oferta bajo el piso y la pantalla lo avisa.
test('CP-60, RN-25: tras guardar la compra a mano se avisa que una oferta está bajo el piso, con «Ver ofertas»', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Alertas Piso E2E')
  const fideos = await producto(page, 'Fideos Alertas Piso E2E', 'NORMAL', 200_000, 100_000, null)
  const oferta = await ofertaDosPor(page, `2 Fideos a $2.500 Compra Piso ${Date.now()}`, fideos)
  try {
    await nuevaCompra(page, 'Distribuidora Alertas Piso E2E')
    await lineaPorNombre(page, 'Fideos Alertas Piso E2E', '6', '1150,50')
    await page.getByTestId('guardar-compra').click()
    await expect(page).toHaveURL(/#\/compras\/\d+$/)
    const aviso = page.getByTestId('aviso-ofertas-bajo-piso')
    await expect(aviso).toBeVisible()
    await expect(aviso).toContainText(textoBajoPiso(await cantidadBajoPiso(page)))
    await expect(aviso.getByTestId('aviso-ofertas-ver')).toHaveAttribute('href', '#/ofertas')
    await captura(page, 'CompraGuardadaConAviso')
    await aviso.getByTestId('aviso-ofertas-ver').click()
    await expect(page).toHaveURL(/#\/ofertas$/)
  } finally {
    await terminarOferta(page, oferta)
  }
})

// 3. Sin suba, sin chips.
test('HU-20: un producto sin suba de costo no muestra insignias ni precios', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Alertas Sin E2E')
  await producto(page, 'Fideos Alertas Sin E2E', 'NORMAL', 200_000, 100_000, null)
  await nuevaCompra(page, 'Distribuidora Alertas Sin E2E')
  await lineaPorNombre(page, 'Fideos Alertas Sin E2E', '10', '1000')
  await expect(fila(page, 'Fideos Alertas Sin E2E')).toBeVisible()
  await page.waitForTimeout(300) // la vista previa ya respondió: no hay nada que mostrar
  await expect(page.getByTestId('linea-alerta-variacion')).toHaveCount(0)
  await expect(page.getByTestId('linea-margen-bajo')).toHaveCount(0)

  await page.getByTestId('guardar-compra').click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await expect(page.getByTestId('compra-guardada-aviso')).toBeVisible()
  await expect(page.getByTestId('alertas-costo')).toHaveCount(0)
})
