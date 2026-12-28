// T-PC6-20, tanda 4a (RF-92, CP-75): «Sumar impuestos» en la ficha del producto, de punta a punta con el backend real
// (POST /api/catalogo/costo-con-impuestos). Producto propio (nombre al azar, se da de baja al final) y un Cajero con
// nombre al azar (se da de baja al final). $1.200 + IVA 21 % + otros 3 % → se guarda $1.488; «Ya es el precio final»
// → se guarda $1.200; el Cajero no ve el botón ni el costo. Tanda 4b: la compra a mano (franja «Impuestos de la boleta»,
// IVA por producto, «Recordarlo para …»), la boleta leída (LLM falso: la lectura se arma con page.route, sin gastar
// lecturas) y el proveedor («Cómo pasa los precios»).
import { readFileSync } from 'node:fs'
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const CLAVE_IA = 'clave-falsa-e2e-no-es-real'
const alAzar = () => Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 6) || 'abcdef'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const NOMBRE = `Gaseosa e2e ${Math.random().toString(36).slice(2, 8)}`
let productoId = 0
let cajeroId = 0
const idsAlta: number[] = []
const proveedoresAlta: number[] = []
const cajeroIdsExtra: number[] = []

const guardar = (page: Page) => page.getByRole('button', { name: 'Guardar', exact: true })

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(NOMBRE)
}

async function costoApi(page: Page): Promise<number> {
  return ((await (await page.request.get(`/api/productos/${productoId}`)).json()) as { costo_centavos: number }).costo_centavos
}

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 260_000 })
  expect(productoId).toBeGreaterThan(0)
})

// CP-75 (T-CERO-05, F-Impuestos): «Impuestos» abre la ventana «Impuestos del costo»: $1.200 + IVA 21 % + otros 3 % → costo
// final $1.488. Los «otros» son los cargados en Configuración; lo que se guarda es el costo final.
const costoFinal = (page: Page) => page.getByTestId('costo-final-ganancia')
const ventana = (page: Page) => page.getByTestId('modal-impuestos')
const OTRO = 'Otros e2e'

async function impuestosApi(page: Page): Promise<Array<{ id: number; nombre: string; pb: number; es_iva: boolean }>> {
  return ((await (await page.request.get('/api/catalogo/impuestos-compra')).json()) as { impuestos: Array<{ id: number; nombre: string; pb: number; es_iva: boolean }> }).impuestos
}
async function guardarImpuestos(page: Page, todos: Array<{ id?: number; nombre: string; pb: number; es_iva?: boolean }>): Promise<void> {
  // Los renglones de IVA no van en la lista que se guarda (se sacan y reponen aparte).
  const impuestos = todos.filter((i) => i.es_iva !== true)
  const r = await page.request.put('/api/catalogo/impuestos-compra', con({ pin: PIN_E2E, impuestos: impuestos.map((i) => ({ id: i.id, nombre: i.nombre, pb: i.pb })) }))
  expect(r.status(), await r.text()).toBe(200)
}
async function abrirImpuestos(page: Page, modo: 'SUMAR' | 'FINAL'): Promise<void> {
  await page.getByTestId('impuestos-abrir').click()
  await ventana(page).getByTestId(`impuestos-modo-${modo}`).check()
}

test('costo con impuestos: $1.200 + IVA 21 % + otros 3 % se guarda como $1.488', async ({ page }) => {
  await entrar(page)
  if (!(await impuestosApi(page)).some((i) => i.nombre === OTRO)) await guardarImpuestos(page, [...(await impuestosApi(page)), { nombre: OTRO, pb: 300 }])
  await page.reload()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  // Producto existente: su costo ya es el final.
  await expect(page.getByTestId('impuestos-abrir')).toHaveText('Incluidos')
  await expect(page.locator('#prod-costo')).toHaveValue('1.300')
  await abrirImpuestos(page, 'SUMAR')
  await ventana(page).getByTestId('impuestos-costo').fill('1200')
  await ventana(page).getByTestId('impuestos-iva').selectOption({ label: '21 %' })
  await ventana(page).getByTestId('impuestos-otros').fill('3')
  await expect(ventana(page).getByTestId('impuestos-final')).toHaveText('$1.488')
  await ventana(page).getByTestId('impuestos-usar').click()
  await expect(costoFinal(page)).toContainText('$1.488')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await costoApi(page)).toBe(148_800)
  // La ficha recuerda el costo sin impuestos y cuáles se sumaron (RF-92).
  await expect(page.locator('#prod-costo')).toHaveValue('1.200')
  await expect(page.getByTestId('impuestos-abrir')).toContainText('IVA 21 %')
})

// CP-75: «Ya es el precio final» no suma nada: $1.200 se guarda como $1.200.
test('costo con impuestos: «Ya es el precio final» guarda $1.200 sin sumar nada', async ({ page }) => {
  await entrar(page)
  await abrirImpuestos(page, 'FINAL')
  await ventana(page).getByTestId('impuestos-costo').fill('1200')
  await ventana(page).getByTestId('impuestos-usar').click()
  await expect(page.getByTestId('impuestos-abrir')).toHaveText('Incluidos')
  await expect(page.locator('#prod-costo')).toHaveValue('1.200')
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  expect(await costoApi(page)).toBe(120_000)
})

// El precio se puede escribir directo, sin costo: queda tal cual y no hay avisos (RF-40).
test('precio directo: sin tocar el costo, el precio escrito a mano se guarda tal cual', async ({ page }) => {
  await entrar(page)
  await page.locator('#prod-precio').fill('2.777')
  await page.locator('#prod-precio').blur()
  await expect(page.getByTestId('precio-calculo-error')).toHaveCount(0)
  await guardar(page).click()
  await expect(page.getByTestId('producto-guardado')).toBeVisible()
  const p = (await (await page.request.get(`/api/productos/${productoId}`)).json()) as { precio_venta_centavos: number }
  expect(p.precio_venta_centavos).toBe(277_700)
})

// Si la API no puede calcular, la ventana lo dice, no deja usar el costo y el producto no cambia.
test('costo con impuestos: si el cálculo falla muestra el error y no toca el costo', async ({ page }) => {
  await entrar(page)
  await page.route('**/api/catalogo/costo-con-impuestos', (r) => r.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }) }))
  await abrirImpuestos(page, 'SUMAR')
  await ventana(page).getByTestId('impuestos-iva').selectOption({ label: '21 %' })
  await expect(ventana(page).getByRole('alert')).toContainText('No se pudo calcular el costo final.')
  await expect(ventana(page).getByTestId('impuestos-usar')).toBeDisabled()
  expect(await costoApi(page)).toBe(120_000)
  await guardarImpuestos(page, (await impuestosApi(page)).filter((i) => i.nombre !== OTRO))
})

// RF-40, RF-92 (T-NUE-106, B2): guardar varias veces en la misma ficha no recalcula el precio de un producto con
// «costo + IVA»; el margen se sigue viendo sobre el costo con impuestos. Costo $1.000 + 21 % = $1.210; $1.573 es un 30 %.
test('costo con impuestos: guardar tres veces cambiando solo el nombre no toca el precio', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Yerba IVA ${alAzar()}`
  const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const r = await page.request.post('/api/productos', con({
    referencia: null, nombre, marca: null, categoria_id: categorias.find((c) => c.nombre === 'General')!.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
    costo_centavos: 121_000, precio_venta_centavos: 157_300, precio_kg_centavos: null, margen_estimado_pb: null,
    costo_neto_centavos: 100_000, costo_iva_pb: 2100, costo_otros_impuestos_pb: 0,
  }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  idsAlta.push(id)
  const guardado = async () => {
    const p = (await (await page.request.get(`/api/productos/${id}`)).json()) as { nombre: string; precio_venta_centavos: number; costo_centavos: number }
    return [p.nombre, p.precio_venta_centavos, p.costo_centavos]
  }

  await page.goto(`/#/productos/${id}`)
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(nombre)
  await expect(costoFinal(page)).toContainText('$1.210')
  for (const n of [1, 2, 3]) {
    await page.getByLabel('Nombre', { exact: true }).fill(`${nombre} ${n}`)
    await guardar(page).click()
    await expect.poll(guardado).toEqual([`${nombre} ${n}`, 157_300, 121_000])
    await expect(page.getByTestId('producto-guardado')).toBeVisible()
  }
  await expect(costoFinal(page)).toContainText('$1.210')
  await expect(page.locator('#prod-margen-calculo')).toHaveValue('30')

  // Propuesta 0150: en un producto ya guardado un costo recién escrito no mueve el precio. Se guarda el costo
  // ($2.000 + IVA = $2.420) y el precio queda; el que saldría ($2.420 + 30 % = $3.146) queda propuesto.
  await page.locator('#prod-costo').fill('2000')
  await expect(page.getByTestId('precio-propuesto')).toContainText('daría $3.146.')
  await guardar(page).click()
  await expect.poll(guardado).toEqual([`${nombre} 3`, 157_300, 242_000])
})

// RF-40 (propuesta 0150; antes T-NUE-106, I4): en un producto ya guardado, escribir el costo y apretar Enter enseguida
// guarda el costo y deja el precio como estaba.
for (const c of [
  { modo: 'Incluidos', costo: 100_000, neto: null, final: 200_000, precio: 150_000 },
  { modo: '+ IVA', costo: 121_000, neto: 100_000, final: 242_000, precio: 181_500 },
]) {
  test(`costo nuevo y Enter enseguida (${c.modo}): guarda el costo, no cambia el precio y respeta el escrito a mano`, async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `Fideos Enter ${alAzar()}`
    const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
    const r = await page.request.post('/api/productos', con({
      referencia: null, nombre, marca: null, categoria_id: categorias.find((x) => x.nombre === 'General')!.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: c.costo, precio_venta_centavos: 160_000, precio_kg_centavos: null, margen_estimado_pb: null,
      ...(c.neto === null ? {} : { costo_neto_centavos: c.neto, costo_iva_pb: 2100, costo_otros_impuestos_pb: 0 }),
    }))
    expect(r.status(), await r.text()).toBe(201)
    const id = ((await r.json()) as { id: number }).id
    idsAlta.push(id)
    const guardado = async () => {
      const p = (await (await page.request.get(`/api/productos/${id}`)).json()) as { precio_venta_centavos: number; costo_centavos: number }
      return [p.costo_centavos, p.precio_venta_centavos]
    }
    const costo = page.locator('#prod-costo')
    const precio = page.locator('#prod-precio')

    await page.goto(`/#/productos/${id}`)
    await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(nombre)
    await expect(costoFinal(page)).toContainText('Ganás')
    // Precio escrito a mano: queda en 50 % de margen. El costo que se escribe después no lo cambia.
    await precio.fill(String((c.costo * 3) / 200))
    await expect(page.locator('#prod-margen-calculo')).toHaveValue('50')

    await costo.fill('2000')
    await costo.press('Enter')
    await expect(page.getByTestId('producto-guardado')).toBeVisible()
    expect(await guardado()).toEqual([c.final, c.precio])

    // Si lo último que se escribió fue el precio, queda ese.
    await costo.fill('1000')
    await precio.fill('7777')
    await precio.press('Enter')
    await expect.poll(guardado).toEqual([c.costo, 777_700])
    await expect(page.getByTestId('producto-guardado')).toBeVisible()

    // Si el precio propuesto no se puede calcular, el costo nuevo se guarda igual y el precio no se toca.
    await page.route('**/api/catalogo/precio-sugerido*', (x) => x.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }) }))
    await costo.fill('2000')
    await costo.press('Enter')
    await expect.poll(guardado).toEqual([c.final, 777_700])
    await expect(page.getByTestId('precio-propuesto')).toHaveCount(0)
  })
}

// RF-92, RF-93, CP-77 (T-NUE-106, I5): crear o elegir un grupo desde la ficha de un producto con «costo + IVA» conserva
// el costo sin impuestos y su IVA; solo pregunta por el grupo si además se cambió el costo.
test('grupo de precio desde la ficha: conserva el IVA del costo y no pregunta de más', async ({ page }) => {
  await abrirEmparejada(page)
  const azar = alAzar()
  const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const crear = async (nombre: string, neto: number, final: number, precio: number) => {
    const r = await page.request.post('/api/productos', con({
      referencia: null, nombre, marca: null, categoria_id: categorias.find((x) => x.nombre === 'General')!.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: final, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null,
      costo_neto_centavos: neto, costo_iva_pb: 2100, costo_otros_impuestos_pb: 0,
    }))
    expect(r.status(), await r.text()).toBe(201)
    const id = ((await r.json()) as { id: number }).id
    idsAlta.push(id)
    return id
  }
  const guardado = async (id: number) => {
    const p = (await (await page.request.get(`/api/productos/${id}`)).json()) as { costo_neto_centavos: number | null; costo_iva_pb: number | null; costo_centavos: number; precio_venta_centavos: number; grupo_precio: { nombre: string } | null }
    return [p.grupo_precio?.nombre ?? null, p.costo_neto_centavos, p.costo_iva_pb, p.costo_centavos, p.precio_venta_centavos]
  }
  const abrir = async (id: number, nombre: string) => {
    await page.goto(`/#/productos/${id}`)
    await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(nombre)
    await expect(costoFinal(page)).toContainText('Ganás')
  }
  const elegirNuevo = async (grupo: string) => {
    await page.getByTestId('grupo-nuevo-boton').click()
    await page.getByTestId('grupo-crear-nuevo').click()
    await page.getByLabel('Nombre del grupo nuevo').fill(grupo)
    await page.getByTestId('grupo-crear-y-sumar').click()
    await expect(page.getByTestId('modal-elegir-grupo')).toHaveCount(0)
  }
  const confirmar = page.getByTestId('modal-confirmar-grupo')
  const listo = page.getByTestId('producto-guardado')

  // Crear el grupo sin tocar el costo.
  const a = await crear(`Gaseosa A ${azar}`, 100_000, 121_000, 165_000)
  await abrir(a, `Gaseosa A ${azar}`)
  await elegirNuevo(`Grupo A ${azar}`)
  await guardar(page).click()
  await expect(listo.or(confirmar)).toBeVisible()
  await expect(confirmar).toHaveCount(0)
  expect(await guardado(a)).toEqual([`Grupo A ${azar}`, 100_000, 2100, 121_000, 165_000])
  await expect(page.locator('#prod-costo')).toHaveValue('1.000')
  await expect(costoFinal(page)).toContainText('$1.210')

  // Elegir un grupo que ya existe: con el mismo costo conserva el suyo sin impuestos; con otro, toma el final del grupo.
  for (const x of [
    { letra: 'B', neto: 100_000, final: 121_000, precio: 165_000, queda: [100_000, 2100] },
    { letra: 'D', neto: 50_000, final: 60_500, precio: 80_000, queda: [null, null] },
  ]) {
    const id = await crear(`Gaseosa ${x.letra} ${azar}`, x.neto, x.final, x.precio)
    await abrir(id, `Gaseosa ${x.letra} ${azar}`)
    await page.getByTestId('grupo-buscar').selectOption({ label: `Grupo A ${azar}` })
    await guardar(page).click()
    await expect(listo.or(confirmar)).toBeVisible()
    await expect(confirmar).toHaveCount(0)
    expect(await guardado(id)).toEqual([`Grupo A ${azar}`, ...x.queda, 121_000, 165_000])
    // Sin impuestos aparte, el costo del grupo es el del campo; con ellos, además se dice el final.
    if (x.queda[0] === null) await expect(page.locator('#prod-costo')).toHaveValue('1.210')
    else await expect(costoFinal(page)).toContainText('$1.210')
  }

  // Con un costo recién escrito sí pregunta, y guarda ese costo con su IVA; el precio queda como estaba (propuesta 0150).
  const c = await crear(`Gaseosa C ${azar}`, 100_000, 121_000, 181_500)
  await abrir(c, `Gaseosa C ${azar}`)
  await expect(page.locator('#prod-margen-calculo')).toHaveValue('50')
  await elegirNuevo(`Grupo C ${azar}`)
  await page.locator('#prod-costo').fill('2000')
  await page.locator('#prod-costo').press('Enter')
  await expect(confirmar).toBeVisible()
  await page.getByTestId('cambiar-grupo').click()
  await expect(listo).toBeVisible()
  expect(await guardado(c)).toEqual([`Grupo C ${azar}`, 200_000, 2100, 242_000, 181_500])
})

// RN-21: el Cajero ve la ficha de solo lectura, sin costos y sin «Sumar impuestos».
test('costo con impuestos: el Cajero no ve el selector ni el costo', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 8) || 'abcdefgh'}`
  await bajarCajeros(page)
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  cajeroId = ((await c.json()) as { usuario: { id: number } }).usuario.id
  const o = await page.request.post('/api/operador', con({ usuario_id: cajeroId, pin: PIN_CAJERO }))
  expect(o.status(), await o.text()).toBe(200)
  await page.goto(`/#/productos/${productoId}`)
  await page.reload()
  await expect(page.getByLabel('Nombre', { exact: true })).toBeDisabled()
  await expect(page.getByTestId('impuestos-producto')).toHaveCount(0)
  await expect(page.locator('#prod-costo')).toHaveCount(0)
  await expect(page.getByTestId('impuestos-abrir')).toHaveCount(0)
  await expect(page.getByTestId('calcular-desde-costo')).toHaveCount(0)
})

// ---------- Tanda 4b: compra a mano, boleta leída y proveedor ----------

// Los tests del Cajero dejan al Cajero como operador del dispositivo: acá se vuelve al Dueño (RN-21).
async function comoDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!.id
  const r = await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
  await page.reload()
}

async function crearProveedor(page: Page, nombre: string, impuestos?: { costo_sin_impuestos: boolean; iva_pb: number; otros_impuestos_pb: number }): Promise<number> {
  const r = await page.request.post('/api/proveedores', con({ nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null, ...(impuestos ?? {}) }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  proveedoresAlta.push(id)
  return id
}

async function crearProducto(page: Page, nombre: string): Promise<number> {
  const id = await asegurarProducto(page, { nombre, precioCentavos: 300_000 })
  idsAlta.push(id)
  return id
}

async function proveedorApi(page: Page, id: number): Promise<{ costo_sin_impuestos: boolean; iva_pb: number; otros_impuestos_pb: number }> {
  return (await (await page.request.get(`/api/proveedores/${id}`)).json()) as { costo_sin_impuestos: boolean; iva_pb: number; otros_impuestos_pb: number }
}

// Desde 2026-12-20 los impuestos de la boleta se eligen en la misma franja (sin ventana aparte) y valen al toque.
const franja = (page: Page) => page.getByTestId('franja-impuestos')

async function agregarLinea(page: Page, nombre: string, costo: string): Promise<void> {
  await page.getByLabel('Código o nombre').fill(nombre)
  await page.getByLabel('Código o nombre').press('Enter')
  await expect(page.getByTestId('linea-nombre')).toHaveText(nombre)
  await page.getByLabel('Cantidad', { exact: true }).fill('1')
  await page.getByLabel('Costo unitario').fill(costo)
  await page.getByTestId('agregar-linea').click()
  await expect(page.getByTestId('linea-nombre')).toHaveCount(0)
}

// CP-75: un producto al 21 % y otro al 10,5 %, cada uno con su final; «Recordarlo» y la próxima compra lo precarga.
test('compra: franja de impuestos, un producto al 21 % y otro al 10,5 %, y «Recordarlo para el proveedor»', async ({ page }) => {
  await abrirEmparejada(page)
  await comoDueno(page)
  const sufijo = alAzar()
  const proveedor = `Distribuidora Imp ${sufijo}`
  const nombre1 = `Yerba Imp ${sufijo}`
  const nombre2 = `Aceite Imp ${sufijo}`
  const provId = await crearProveedor(page, proveedor)
  const id1 = await crearProducto(page, nombre1)
  const id2 = await crearProducto(page, nombre2)

  await page.goto('/#/compras/nueva')
  await expect(page.getByRole('heading', { name: 'Cargar una compra', level: 2 })).toBeVisible()
  await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: proveedor })
  // Sin preferencia del proveedor: «Ya es el precio final».
  await expect(franja(page)).toHaveAttribute('data-modo', 'FINAL')
  await expect(page.getByTestId('costo-otros')).toHaveCount(0)

  await page.getByTestId('costo-modo').selectOption('SUMAR')
  await page.getByTestId('costo-otros').fill('3')
  await page.getByTestId('impuestos-recordar').check()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(franja(page)).toHaveAttribute('data-modo', 'SUMAR')
  await expect(page.getByTestId('costo-iva')).toHaveValue('2100')
  await expect(page.getByTestId('impuestos-recordar')).toBeChecked()

  await agregarLinea(page, nombre1, '1200')
  await agregarLinea(page, nombre2, '1200')
  const filas = page.getByTestId('compra-linea')
  await expect(filas).toHaveCount(2)
  // El renglón muestra el precio de la boleta, sin los impuestos (se suman abajo y los renglones suman el subtotal).
  await expect(filas.nth(0).getByTestId('linea-costo')).toHaveText('$1.200')
  await expect(filas.nth(0).getByTestId('linea-importe')).toHaveText('$1.200')
  await expect(page.getByTestId('compra-subtotal')).toHaveText('$2.400')
  // El segundo producto va al 10,5 %: su final es $1.362 y el total usa los finales.
  await filas.nth(1).getByTestId('linea-iva').selectOption('1050')
  // «10,5 %» se lee entero: el texto elegido entra en la lista.
  const sobra = await filas.nth(1).getByTestId('linea-iva').evaluate((s: HTMLSelectElement) => {
    const e = getComputedStyle(s)
    const c = document.createElement('canvas').getContext('2d')!
    c.font = `${e.fontWeight} ${e.fontSize} ${e.fontFamily}`
    return s.clientWidth - parseFloat(e.paddingLeft) - parseFloat(e.paddingRight) - c.measureText(s.options[s.selectedIndex]!.text).width
  })
  expect(sobra).toBeGreaterThanOrEqual(6)
  await page.screenshot({ path: 'test-results/compra-iva.png' })
  await expect(filas.nth(1).getByTestId('linea-costo')).toHaveText('$1.200')
  await expect(filas.nth(0).getByTestId('linea-costo')).toHaveText('$1.200')
  await expect(page.getByTestId('compra-total')).toContainText('$2.850')

  // RF-41, RF-92: sumando impuestos, el descuento avisa que baja el total ya con impuestos; en precio final no hace falta.
  await expect(page.getByTestId('compra-descuento-rotulo')).toHaveText('Descuento (sobre el total con impuestos)')
  await page.getByLabel('Descuento de la boleta, sobre el total con impuestos').fill('100')
  await expect(page.getByTestId('compra-total')).toContainText('$2.750')
  await page.screenshot({ path: 'test-results/compra-descuento.png' })
  await page.getByTestId('compra-descuento').fill('')

  // Alternar «precio final» y «falta sumar» no compone impuestos.
  await page.getByTestId('costo-modo').selectOption('FINAL')
  await expect(page.getByTestId('compra-total')).toContainText('$2.400')
  await expect(page.getByTestId('compra-descuento-rotulo')).toHaveText('Descuento')
  await page.getByTestId('costo-modo').selectOption('SUMAR')
  await expect(page.getByTestId('compra-total')).toContainText('$2.850')

  await page.getByTestId('guardar-compra').click()
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
  // En el detalle, lo mismo: cada renglón sin impuestos.
  for (const renglon of await page.getByTestId('compra-detalle-linea').all()) await expect(renglon).toContainText('$1.200')
  await expect(page.getByTestId('compra-detalle')).not.toContainText('$1.488')
  const compras = (await (await page.request.get(`/api/compras?proveedor_id=${provId}`)).json()) as Array<{ id: number }>
  expect(compras).toHaveLength(1)
  // RF-65: la compra actualiza el costo de cada producto con el FINAL de su línea.
  const costo = async (id: number) => ((await (await page.request.get(`/api/productos/${id}`)).json()) as { costo_centavos: number }).costo_centavos
  expect(await costo(id1)).toBe(148_800)
  expect(await costo(id2)).toBe(136_200)
  expect(await proveedorApi(page, provId)).toMatchObject({ costo_sin_impuestos: true, iva_pb: 2100, otros_impuestos_pb: 300 })

  // La próxima compra de ese proveedor arranca como lo recordado.
  await page.goto('/#/compras/nueva')
  await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: proveedor })
  await expect(franja(page)).toHaveAttribute('data-modo', 'SUMAR')
  await expect(page.getByTestId('costo-iva')).toHaveValue('2100')
  await expect(page.getByTestId('costo-otros')).toHaveValue('3')
})

// Si «Recordar» falla, la compra queda guardada y se avisa suave.
test('compra: si no se pudo recordar, la compra se guarda igual y avisa sin trabar nada', async ({ page }) => {
  await abrirEmparejada(page)
  await comoDueno(page)
  const sufijo = alAzar()
  const proveedor = `Distribuidora Aviso ${sufijo}`
  const nombre1 = `Fideos Imp ${sufijo}`
  const provId = await crearProveedor(page, proveedor)
  await crearProducto(page, nombre1)
  await page.route('**/api/proveedores/*/impuestos', (route) => route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }) }))
  await page.goto('/#/compras/nueva')
  await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: proveedor })
  await page.getByTestId('costo-modo').selectOption('SUMAR')
  await page.getByTestId('impuestos-recordar').check()
  await agregarLinea(page, nombre1, '1000')
  await page.getByTestId('guardar-compra').click()
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
  await expect(page.getByTestId('aviso-recordar')).toContainText('No se pudo recordar. La próxima compra va a arrancar en “Ya es el precio final”.')
  expect(((await (await page.request.get(`/api/compras?proveedor_id=${provId}`)).json()) as unknown[]).length).toBe(1)
  expect((await proveedorApi(page, provId)).costo_sin_impuestos).toBe(false)
})

// Un porcentaje fuera de rango no deja aplicar y dice por qué.
test('compra: otros impuestos de 120 % no se pueden aplicar a la boleta', async ({ page }) => {
  await abrirEmparejada(page)
  await comoDueno(page)
  await page.goto('/#/compras/nueva')
  await page.getByTestId('costo-modo').selectOption('SUMAR')
  await page.getByTestId('costo-otros').fill('120')
  await expect(page.getByTestId('costo-error')).toHaveText('✕ Los otros impuestos van de 0 a 100 %.')
  // No se aplica: el campo queda marcado y con lo tipeado hasta corregirlo.
  await expect(page.getByTestId('costo-otros')).toHaveAttribute('aria-invalid', 'true')
  await page.getByTestId('costo-otros').fill('3')
  await expect(page.getByTestId('costo-error')).toHaveCount(0)
})

// Boleta leída (LLM falso: la lectura se arma con page.route, sin gastar lecturas): IVA por línea y costo final.
test('boleta leída: precarga lo del proveedor, el IVA se cambia por producto y se confirma el costo final', async ({ page }) => {
  await abrirEmparejada(page)
  await comoDueno(page)
  const r0 = await page.request.put('/api/ia/clave', con({ clave: CLAVE_IA, pin: PIN_E2E }))
  expect(r0.status(), await r0.text()).toBe(204)
  try {
    const sufijo = alAzar()
    const proveedor = `Distribuidora Boleta Imp ${sufijo}`
    const provId = await crearProveedor(page, proveedor, { costo_sin_impuestos: true, iva_pb: 2100, otros_impuestos_pb: 300 })
    const id1 = await crearProducto(page, `Galletitas Imp ${sufijo}`)
    const id2 = await crearProducto(page, `Mermelada Imp ${sufijo}`)
    const base = (JSON.parse(readFileSync('src/lib/fixtures/boletaLectura.json', 'utf8')).lectura as { lineas: Array<Record<string, unknown>> }).lineas[0]
    const linea = (indice: number, id: number, nombre: string) => ({
      ...base,
      indice,
      descripcion: nombre.toUpperCase(),
      producto: { id, nombre, tipo: 'NORMAL', categoria_id: 1 },
      candidatos: [],
      revision: null,
      dudosa: false,
      tildable: true,
      motivos: [],
      precio_costo_centavos: 120_000,
      cantidad_milesimas: 1000,
      propuesta: { modo: 'UNIDAD', cantidad_milesimas: 1000, costo_unitario_centavos: 120_000, packs: 0, unidades_por_pack: 1, costo_pack_centavos: 0 },
    })
    const lectura = { ...(JSON.parse(readFileSync('src/lib/fixtures/boletaLectura.json', 'utf8')).lectura as object), lineas: [linea(0, id1, `Galletitas Imp ${sufijo}`), linea(1, id2, `Mermelada Imp ${sufijo}`)], descartadas: 0, ya_cargada: null }
    await page.route('**/api/compras/boleta/leer*', (route) => route.fulfill({ json: { ...lectura, proveedor_id: provId } }))

    await page.goto('/#/compras/boleta')
    const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
    await page.getByTestId('boleta-foto-input').setInputFiles({ name: 'b.png', mimeType: 'image/png', buffer: png })
    await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: proveedor })
    await page.getByTestId('leer-boleta').click()
    await expect(page.getByTestId('revision-boleta')).toBeVisible()

    await page.getByTestId('pasar-compra').click()
    // La preferencia del proveedor se ve antes de confirmar y el precio leído se toma como precio del proveedor.
    await expect(franja(page)).toHaveAttribute('data-modo', 'SUMAR')
    await expect(page.getByTestId('costo-otros')).toHaveValue('3')
    const filas = page.getByTestId('boleta-linea')
    await expect(filas.nth(0).getByTestId('boleta-costo')).toHaveText('$1.200')

    // Editar la segunda línea: IVA de este producto al 10,5 %.
    await filas.nth(1).getByTestId('boleta-editar').click()
    await expect(page.getByTestId('editar-iva-boleta')).toHaveText('La boleta va con 21 %.')
    // Reabrir no compone: el campo muestra el precio del proveedor, no el final.
    await expect(page.getByTestId('editar-costo-unitario')).toHaveValue('1200')
    await page.getByTestId('editar-iva').selectOption('1050')
    await expect(page.getByTestId('editar-adelanto')).toContainText('$1.362')
    await page.getByTestId('editar-listo').click()
    // El renglón sigue en la compra y con el precio de la boleta; cambia el IVA y el total.
    await expect(filas.nth(1).getByTestId('linea-iva')).toHaveValue('1050')
    await expect(filas.nth(1).getByTestId('boleta-costo')).toHaveText('$1.200')
    await expect(filas.nth(0).getByTestId('boleta-quitar')).toBeVisible()
    await expect(filas.nth(1).getByTestId('boleta-quitar')).toBeVisible()
    await expect(page.getByTestId('boleta-total')).toHaveText('$2.850')

    // Lo que se confirma lleva el costo final (el backend de la boleta es falso: se corta antes de guardar).
    const confirmar = page.waitForRequest((r) => r.url().includes('/api/compras/boleta/confirmar') && r.method() === 'POST')
    await page.route('**/api/compras/boleta/confirmar', (route) => route.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'boleta_ya_cargada', mensaje: 'Esa boleta ya se cargó como compra.' } }) }))
    await page.getByTestId('guardar-boleta').click()
    const cuerpo = (await confirmar).postDataJSON() as { lineas: Array<{ producto_id: number; costo_unitario_centavos: number }> }
    expect(cuerpo.lineas.map((l) => [l.producto_id, l.costo_unitario_centavos])).toEqual([
      [id1, 148_800],
      [id2, 136_200],
    ])
  } finally {
    await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E }))
  }
})

// Proveedor: «Cómo pasa los precios».
test('proveedor: «Cómo pasa los precios» se guarda y un porcentaje fuera de rango muestra el error', async ({ page }) => {
  await abrirEmparejada(page)
  await comoDueno(page)
  const proveedor = `Proveedor Imp ${alAzar()}`
  const id = await crearProveedor(page, proveedor)
  await page.goto('/#/compras/proveedores')
  const fila = page.getByTestId('proveedor-fila').filter({ hasText: proveedor })
  await fila.click()
  const ficha = page.getByTestId('ficha-proveedor')
  await expect(ficha.getByText('Sus precios vienen')).toBeVisible()
  await expect(ficha.getByTestId('prov-segmento')).toHaveValue('incluidos')
  await ficha.getByTestId('prov-segmento').selectOption('iva105')
  await ficha.getByTestId('costo-otros').fill('120')
  // «Guardar» queda activo y muestra el mensaje del backend.
  await expect(page.getByRole('button', { name: 'Guardar' })).toBeEnabled()
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(ficha.getByTestId('costo-error')).toHaveText('✕ Los otros impuestos van de 0 a 100 %.')
  await ficha.getByTestId('costo-otros').fill('3')
  await page.getByRole('button', { name: 'Guardar' }).click()
  // Lienzo 00f4: guardar deja la ficha abierta en el panel (ya no vuelve a la lista).
  await expect(page.getByRole('button', { name: 'Guardar' })).toHaveCount(0)
  expect(await proveedorApi(page, id)).toMatchObject({ costo_sin_impuestos: true, iva_pb: 1050, otros_impuestos_pb: 300 })
  // Recargar y reabrir muestra lo guardado.
  await page.reload()
  await expect(page.getByTestId('prov-segmento')).toHaveValue('iva105')
  await expect(page.getByTestId('ficha-proveedor').getByTestId('costo-otros')).toHaveValue('3')
})

// RN-21: el Cajero no ve Compras, así que tampoco la franja ni el selector de impuestos.
test('compra: el Cajero no ve la franja de impuestos', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${alAzar()}`
  await bajarCajeros(page)
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  const id = ((await c.json()) as { usuario: { id: number } }).usuario.id
  cajeroIdsExtra.push(id)
  const o = await page.request.post('/api/operador', con({ usuario_id: id, pin: PIN_CAJERO }))
  expect(o.status(), await o.text()).toBe(200)
  await page.goto('/#/compras/nueva')
  await page.reload()
  await expect(page.getByTestId('franja-impuestos')).toHaveCount(0)
  await expect(page.getByTestId('guardar-compra')).toHaveCount(0)
})

test.afterAll(async ({ browser }: { browser: Browser }) => {
  const ctx = await browser.newContext({ baseURL: ORIGEN })
  try {
    const page = await ctx.newPage()
    await page.goto('/')
    await emparejar(page)
    await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
    const r = ctx.request
    const h = { Origin: ORIGEN }
    const lista = (await (await r.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')
    if (dueno) await r.post('/api/operador', { headers: h, data: { usuario_id: dueno.id, pin: PIN_E2E } })
    if (productoId > 0) await r.post(`/api/productos/${productoId}/baja`, { headers: h })
    if (cajeroId > 0) await r.post(`/api/usuarios/${cajeroId}/baja`, { headers: h, data: { pin: PIN_E2E } })
    for (const c of cajeroIdsExtra) await r.post(`/api/usuarios/${c}/baja`, { headers: h, data: { pin: PIN_E2E } })
    for (const id of idsAlta) await r.post(`/api/productos/${id}/baja`, { headers: h })
    for (const id of proveedoresAlta) await r.post(`/api/proveedores/${id}/baja`, { headers: h })
  } finally {
    await ctx.close()
  }
})
