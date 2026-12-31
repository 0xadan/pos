// Mermas y consumo interno (RF-51, CP-15 «Merma que resta rentabilidad», T-PC5-07; RN-15, ADR 0028).
// Fija, en Informes › Mermas: región "Mermas y consumo" (testid "mermas-modal"; tarjetas "mermas-total" /
// "mermas-consumo"; filas "merma-fila" con data-destacado; "mermas-baja-hecha") y el panel fijo "baja-modal":
// "baja-buscar", "baja-resultado", "baja-elegido", "baja-cantidad" (kg o u.), "baja-motivo" (radios; «Uso del local»
// es consumo interno), "baja-motivo-texto", "baja-aviso", "baja-cantidad-error", "baja-confirmar". Las specs comparten
// backend: las sumas se comparan contra la API, nunca contra absolutos.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, contarTonosError, escanearConLector, limpiarTicketSiExiste, tonosError } from './ayudas'
import { OSC_POR_SONIDO } from './caracterizacion-ayudas'
import { formatearPantalla } from '../src/lib/dinero'

test.use({ locale: 'es-AR', viewport: { width: 1366, height: 768 } })
test.describe.configure({ mode: 'serial' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const unico = (): string => `${Date.now()}${Math.floor(Math.random() * 100)}`

function ean13(base12: string): string {
  let s = 0
  for (let i = 0; i < 12; i++) s += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return base12 + String((10 - (s % 10)) % 10)
}

interface Producto {
  id: number
  codigo: string
  nombre: string
}
async function crearProducto(page: Page, nombre: string, precio: number, costo: number): Promise<Producto> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General') ?? cats[0]
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null,
      nombre,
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
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  const codigo = ean13(`779${unico().padStart(9, '0').slice(-9)}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, codigo, nombre }
}

interface ResumenApi {
  desde: string
  hasta: string
  mermas: Array<{
    id: number
    producto: string
    tipo: string
    cantidad_milesimas: number
    costo_centavos: number
    motivo: string
  }>
  costo_merma_centavos: number
  costo_consumo_centavos: number
  costo_total_centavos: number
}
async function resumenApi(page: Page): Promise<ResumenApi> {
  const r = await page.request.get('/api/mermas')
  expect(r.status(), await r.text()).toBe(200)
  return (await r.json()) as ResumenApi
}

async function abrirListado(page: Page) {
  await page.goto('#/informes/mermas')
  const m = page.getByRole('region', { name: 'Mermas y consumo' })
  await expect(m).toBeVisible()
  await expect(m.getByTestId('mermas-total')).not.toHaveText('—')
  return m
}

async function preparar(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
}

test('CP-15 RF-51: dar de baja 3 unidades con clics suma el costo del momento al resumen del mes', async ({ page }) => {
  await preparar(page)
  const prod = await crearProducto(page, `Yogur mermas ${unico()}`, 150_000, 85_000)
  const antes = await resumenApi(page)

  const m = await abrirListado(page)
  await expect(m.getByTestId('mermas-total')).toHaveText(formatearPantalla(antes.costo_total_centavos))

  const b = page.getByTestId('baja-modal')
  await expect(b).toBeVisible()
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  await b.getByTestId('baja-buscar').fill(prod.nombre)
  await b.getByTestId('baja-resultado').first().click()
  await expect(b.getByTestId('baja-elegido').getByTestId('baja-buscar')).toHaveValue(prod.nombre)
  await b.getByTestId('baja-cantidad').fill('3')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Vencido' }).click()
  await expect(b.getByTestId('baja-confirmar')).toHaveText('Dar de baja') // RF-51, FIX-20261228 R-1
  await b.getByTestId('baja-confirmar').click()

  // El panel queda limpio y la fila nueva arriba y destacada, totales al día, marca de éxito.
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  const fila = m.getByTestId('merma-fila').first()
  await expect(fila).toHaveAttribute('data-destacado', 'true')
  await expect(fila).toContainText(prod.nombre)
  await expect(fila).toContainText('Vencido')
  await expect(m.getByTestId('mermas-baja-hecha')).toBeVisible()
  const despues = await resumenApi(page)
  expect(despues.costo_merma_centavos - antes.costo_merma_centavos).toBe(255_000)
  expect(despues.costo_total_centavos - antes.costo_total_centavos).toBe(255_000)
  expect(despues.costo_consumo_centavos).toBe(antes.costo_consumo_centavos)
  await expect(m.getByTestId('mermas-total')).toHaveText(formatearPantalla(despues.costo_total_centavos))
  await expect(fila.getByTestId('merma-costo')).toContainText(formatearPantalla(255_000))
  await expect(b.getByTestId('baja-buscar')).toBeFocused()
  expect(await tonosError(page)).toBe(0)

  // Esc: el primero suelta el campo, el segundo vuelve a la caja.
  await page.keyboard.press('Escape')
  await expect(b.getByTestId('baja-buscar')).not.toBeFocused() // el campo se suelta recién después del Esc
  await page.keyboard.press('Escape')
  await expect(m).toBeHidden()
})

test('RN-15: el lector elige el producto en «Dar de baja mercadería»', async ({ page }) => {
  await preparar(page)
  const a = await crearProducto(page, `Galletitas mermas ${unico()}`, 90_000, 40_000)
  const b2 = await crearProducto(page, `Alfajor mermas ${unico()}`, 70_000, 30_000)
  const m = await abrirListado(page)

  const b = page.getByTestId('baja-modal')
  await escanearConLector(page, a.codigo)
  await expect(b.getByTestId('baja-elegido').getByTestId('baja-buscar')).toHaveValue(a.nombre)
  // Con uno elegido, otra lectura lo cambia.
  await escanearConLector(page, b2.codigo)
  await expect(b.getByTestId('baja-elegido').getByTestId('baja-buscar')).toHaveValue(b2.nombre)
  // Un código que no existe: aviso arriba y un tono de error más.
  const tonos1 = await tonosError(page)
  await escanearConLector(page, '7790000000000')
  await expect(b.getByTestId('baja-aviso')).toBeVisible()
  await expect.poll(() => tonosError(page)).toBe(tonos1 + OSC_POR_SONIDO)

  // Consumo interno con «Otro» escrito.
  await escanearConLector(page, a.codigo)
  // Al llegar el producto nuevo la cantidad se vacía: se escribe después, como quien ve el nombre en pantalla.
  await expect(b.getByTestId('baja-elegido').getByTestId('baja-buscar')).toHaveValue(a.nombre)
  await b.getByTestId('baja-cantidad').fill('2')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Uso del local' }).click()
  const antes = await resumenApi(page)
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  const fila = m.getByTestId('merma-fila').first()
  await expect(fila).toContainText('Uso del local')
  const despues = await resumenApi(page)
  expect(despues.costo_consumo_centavos - antes.costo_consumo_centavos).toBe(80_000)
  await expect(m.getByTestId('mermas-consumo')).toHaveText(formatearPantalla(despues.costo_consumo_centavos))
})

test('RN-15: mientras carga el producto leído no se puede confirmar la baja del anterior', async ({ page }) => {
  await preparar(page)
  const a = await crearProducto(page, `Vainillas mermas ${unico()}`, 90_000, 40_000)
  const b2 = await crearProducto(page, `Turron mermas ${unico()}`, 70_000, 30_000)
  await abrirListado(page)

  const b = page.getByTestId('baja-modal')
  const nombre = b.getByTestId('baja-elegido').getByTestId('baja-buscar')
  await escanearConLector(page, a.codigo)
  await expect(nombre).toHaveValue(a.nombre)
  await b.getByTestId('baja-cantidad').fill('2')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Roto' }).click()
  await expect(b.getByTestId('baja-confirmar')).toBeEnabled()

  // La consulta de la segunda lectura queda retenida: el formulario todavía muestra el producto anterior.
  let soltar = (): void => {}
  const retenida = new Promise<void>((ok) => (soltar = ok))
  await page.route('**/api/caja/consultor/**', async (ruta) => {
    await retenida
    await ruta.continue()
  })
  const antes = await resumenApi(page)
  await escanearConLector(page, b2.codigo)
  await expect(nombre).toHaveValue(a.nombre)
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  await b.getByTestId('baja-cantidad').press('Enter')

  soltar()
  await expect(nombre).toHaveValue(b2.nombre)
  expect((await resumenApi(page)).costo_total_centavos).toBe(antes.costo_total_centavos)
  await b.getByTestId('baja-cantidad').fill('1')
  await b.getByTestId('baja-confirmar').click()
  await expect(page.getByTestId('merma-fila').first()).toContainText(b2.nombre)
})

test('RF-51 RN-15: un pesable con la etiqueta de la balanza carga los gramos, editables, y la fila sale en kg', async ({ page }) => {
  await preparar(page)
  const plu = 120 + Math.floor(Math.random() * 60) // 120–179: libre en las demás specs (usan 101–109, 187, 200+)
  const nombre = `Jamón mermas ${unico()}`
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const creado = await page.request.post(
    '/api/productos',
    con({
      referencia: null,
      nombre,
      marca: null,
      categoria_id: (cats.find((c) => c.nombre === 'Fiambrería') ?? cats[0]).id,
      proveedor_id: null,
      tipo: 'PESABLE',
      codigo_generico: null,
      plu,
      costo_centavos: 800_000,
      precio_venta_centavos: null,
      precio_kg_centavos: 1_200_000,
      margen_estimado_pb: null,
    }),
  )
  expect(creado.status(), await creado.text()).toBe(201)
  const etiqueta = ean13(`20${String(plu).padStart(5, '0')}01200`)
  const antes = await resumenApi(page)

  const m = await abrirListado(page)
  const b = page.getByTestId('baja-modal')
  await escanearConLector(page, etiqueta)
  await expect(b.getByTestId('baja-elegido').getByTestId('baja-buscar')).toHaveValue(nombre)
  // La etiqueta trae el peso: el campo va en kilos y no está vacío; se edita a 0,350.
  await expect(b.getByTestId('baja-cantidad')).not.toHaveValue('')
  await b.getByTestId('baja-cantidad').fill('0,350')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Uso del local' }).click()
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  const fila = m.getByTestId('merma-fila').first()
  await expect(fila).toContainText(nombre)
  await expect(fila.getByTestId('merma-cantidad')).toHaveText('0,35 kg')
  await expect(fila).toContainText('Uso del local')
  const despues = await resumenApi(page)
  expect(despues.costo_consumo_centavos - antes.costo_consumo_centavos).toBe(280_000)
  await expect(m.getByTestId('mermas-consumo')).toHaveText(formatearPantalla(despues.costo_consumo_centavos))
})

test('errores del contrato: 409 arriba, 400 bajo el campo, «Otro» vacío sin pedido, listado que reintenta', async ({ page }) => {
  await preparar(page)
  const prod = await crearProducto(page, `Fideos mermas ${unico()}`, 60_000, 25_000)
  let posts = 0
  await page.route('**/api/mermas', async (r) => {
    if (r.request().method() !== 'POST') return r.fallback()
    posts++
    if (posts === 1)
      return r.fulfill({
        status: 409,
        contentType: 'application/json',
        body: '{"error":{"codigo":"producto_inactivo","mensaje":"Ese producto está dado de baja."}}',
      })
    if (posts === 2)
      return r.fulfill({
        status: 400,
        contentType: 'application/json',
        body: '{"error":{"codigo":"datos_invalidos","mensaje":"La cantidad tiene que ser mayor a cero."}}',
      })
    return r.fulfill({
      status: 500,
      contentType: 'application/json',
      body: '{}',
    })
  })
  const m = await abrirListado(page)
  const b = page.getByTestId('baja-modal')
  await b.getByTestId('baja-buscar').fill(prod.nombre)
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('1')

  // «Otro» vacío: error del campo y ningún pedido.
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Otro' }).click()
  await b.getByTestId('baja-confirmar').click({ force: true })
  expect(posts).toBe(0)

  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Roto' }).click()
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByTestId('baja-aviso')).toContainText('Ese producto está dado de baja.')
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByTestId('baja-cantidad-error')).toContainText('La cantidad tiene que ser mayor a cero.')
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByText('No se pudo dar de baja.')).toBeVisible()
  expect(posts).toBe(3)
  await page.unroute('**/api/mermas')

  // Esc limpia el formulario sin registrar nada.
  await page.keyboard.press('Escape')
  await expect(b.getByTestId('baja-confirmar')).toBeDisabled()
  await expect(m).toBeVisible()
})

test('período y buscador: «Mes pasado» pide el mes completo; el buscador deja afuera los de precio libre', async ({ page }) => {
  await preparar(page)
  const pedidos: string[] = []
  await page.route('**/api/mermas?*', (r) => {
    pedidos.push(r.request().url())
    return r.fallback()
  })
  const m = await abrirListado(page)
  await m.getByTestId('mermas-periodo').selectOption('mes_pasado')
  await expect.poll(() => pedidos.length).toBeGreaterThanOrEqual(2)
  const u = new URL(pedidos[pedidos.length - 1])
  expect(u.searchParams.get('desde')).toMatch(/^\d{4}-\d{2}-01$/)
  expect(u.searchParams.get('hasta')).toMatch(/^\d{4}-\d{2}-(28|29|30|31)$/)
  await page.route('**/api/caja/consultor?*', (r) =>
    r.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        hay_mas: false,
        resultados: [
          {
            producto_id: 1,
            nombre: 'Varios libre',
            marca: null,
            tipo: 'PRECIO_LIBRE',
            precio_venta_centavos: 1000,
            precio_kg_centavos: null,
            codigo_generico: null,
            plu: null,
            referencia: null,
            codigo: null,
            codigo_exacto: false,
            unidades_por_pack: 1,
            precio_pack_centavos: null,
            rubro_nombre: 'Almacén',
            categoria_nombre: 'General',
          },
          {
            producto_id: 2,
            nombre: 'Azúcar libre test',
            marca: null,
            tipo: 'NORMAL',
            precio_venta_centavos: 1000,
            precio_kg_centavos: null,
            codigo_generico: null,
            plu: null,
            referencia: null,
            codigo: null,
            codigo_exacto: false,
            unidades_por_pack: 1,
            precio_pack_centavos: null,
            rubro_nombre: 'Almacén',
            categoria_nombre: 'General',
          },
        ],
      }),
    }),
  )
  const b = page.getByTestId('baja-modal')
  await b.getByTestId('baja-buscar').fill('libre')
  await expect(b.getByTestId('baja-resultado')).toHaveCount(1)
  await expect(b.getByTestId('baja-resultado').first()).toHaveText('Azúcar libre test')
})
