// T-NUE-136 (RF-18, RF-30, HU-14, CP-87, RN-15, propuesta 0129, láminas 0129-1 a -3): anotar lo que falta.
// Se anota en Reposición (propuesta 0147) y queda primero, con quién y cuándo.
// Con CAPTURAS=<carpeta> guarda las pantallas para mirarlas al lado de la lámina.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste, teclearHumano } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const S = `${Date.now()}`.slice(-7)
const YERBA = `Yerba Taragüí ${S}`
const YERBA_2 = `Yerba Playadito ${S}`
const YERBA_LARGA = 'Yerba Taragüí con palo 500 g'
const PROVEEDOR = `Distribuidora Sur ${S}`
let proveedorId = 0
const ids: Record<string, number> = {}

async function post<T>(page: Page, ruta: string, data: unknown): Promise<T> {
  const r = await page.request.post(ruta, { headers: { Origin: ORIGEN }, data })
  expect([200, 201], `${ruta}: ${await r.text()}`).toContain(r.status())
  return (await r.json()) as T
}

async function crearProducto(page: Page, nombre: string, extra: Record<string, unknown> = {}): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const p = await post<{ id: number }>(page, '/api/productos', {
    referencia: null, nombre, marca: null, categoria_id: cats.find((c) => c.nombre === 'General')!.id, proveedor_id: proveedorId, tipo: 'NORMAL',
    codigo_generico: null, plu: null, costo_centavos: 100_000, precio_venta_centavos: 270_000, precio_kg_centavos: null, margen_estimado_pb: null, ...extra,
  })
  ids[nombre] = p.id
  return p.id
}

async function capturar(page: Page, nombre: string): Promise<void> {
  if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png`, animations: 'disabled' })
}

const renglon = (page: Page, nombre: string) => page.getByTestId('resultado-busqueda').filter({ hasText: nombre })
const buscarEn = (page: Page) => page.getByTestId('panel-busqueda').getByLabel('Buscar')

async function caja(page: Page): Promise<void> {
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function reposicion(page: Page): Promise<void> {
  await page.goto('/#/compras/reposicion')
  await page.reload()
  await page.getByTestId('reposicion-proveedor').filter({ hasText: PROVEEDOR }).click()
  await expect(page.getByTestId('reposicion-grupo')).toHaveAttribute('data-proveedor', PROVEEDOR)
}

test('la caja no lleva «Se acabó»: ni la búsqueda ni la consulta de precio (propuesta 0147)', async ({ page }) => {
  await abrirEmparejada(page)
  proveedorId = (await post<{ id: number }>(page, '/api/proveedores', { nombre: PROVEEDOR, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })).id
  await crearProducto(page, YERBA)
  await crearProducto(page, YERBA_2)
  await caja(page)
  await page.keyboard.press('m')
  await teclearHumano(buscarEn(page), S)
  await expect(renglon(page, YERBA)).toBeVisible()
  await expect(page.getByText('Se acabó')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await page.keyboard.press('v')
  const v = page.getByTestId('modal-consultor')
  await v.getByLabel('Código o nombre').fill(YERBA)
  await page.keyboard.press('Enter')
  await expect(v.getByTestId('ficha-consultor')).toContainText(YERBA)
  await expect(page.getByText('Se acabó')).toHaveCount(0)
})

test('en Reposición se anota un producto que falta y queda en su proveedor', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/compras/reposicion')
  await page.reload()
  await page.getByTestId('pedido-buscar').fill(YERBA)
  await page.keyboard.press('Enter')
  // RF-18 (T-AND2-03): aunque haya un solo resultado, se elige cuánto falta; anotar de nuevo cambia el nivel.
  const anotado = page.getByTestId('reposicion-fila').filter({ hasText: YERBA }).getByTestId('reposicion-anotado')
  await page.getByRole('button', { name: `Queda poco ${YERBA}`, exact: true }).click()
  await expect(page.getByTestId('reposicion-grupo')).toHaveAttribute('data-proveedor', PROVEEDOR)
  await expect(anotado).toHaveText(/^Queda poco\s+\S.* · hoy/)
  await capturar(page, 'queda-poco')
  await page.getByTestId('pedido-buscar').fill(YERBA)
  await page.keyboard.press('Enter')
  await page.getByRole('button', { name: `Se acabó ${YERBA}`, exact: true }).click()
  await expect(anotado).toHaveText(/^Se acabó\s+\S.* · hoy/)
  await expect(page.getByTestId('reposicion-dias').locator('option:checked')).toHaveText(/^Desde la última compra/)
})

test('CP-87 en Reposición: lo anotado va primero sin ventas, avisa lo que falta en el borrador, se quita y se va con la compra', async ({ page }) => {
  await abrirEmparejada(page)
  await page.request.post(`/api/productos/${ids[YERBA_2]}/faltante`, { headers: { Origin: ORIGEN } })
  await crearProducto(page, YERBA_LARGA)
  await page.request.post(`/api/productos/${ids[YERBA_LARGA]}/faltante`, { headers: { Origin: ORIGEN } })
  // Un borrador que solo tiene una de las tres.
  await post(page, '/api/pedidos', {
    proveedor_id: proveedorId, incluye_costos: false,
    items: [{ producto_id: ids[YERBA_2], cantidad_milesimas: 5000, unidades_por_pack: 1, cantidad_sugerida_milesimas: null }],
  })
  await reposicion(page)
  const fila = (n: string) => page.getByTestId('reposicion-fila').filter({ hasText: n })
  const proveedor = page.getByTestId('reposicion-proveedor').filter({ hasText: PROVEEDOR })
  await expect(proveedor.getByTestId('reposicion-anotados')).toHaveText('3 anotados')
  await expect(fila(YERBA).getByTestId('reposicion-anotado')).toHaveText(/^Se acabó\s+\S.* · hoy/)
  await expect(fila(YERBA).getByTestId('reposicion-pedir')).toHaveText('1')
  await expect(page.getByTestId('reposicion-fuera-borrador')).toHaveText('2 anotados no están en el borrador.')
  await capturar(page, 'reposicion')

  // El nombre usa todo el ancho de la columna: el tamaño (500 g o 1 kg) se lee aunque esté anotado.
  const nombre = fila(YERBA_LARGA).getByTestId('reposicion-nombre')
  await expect(nombre).toHaveAttribute('title', new RegExp(`^${YERBA_LARGA} · `))
  const entra = (soloNombre: boolean) =>
    nombre.evaluate((e, solo) => {
      const r = document.createRange()
      if (solo) r.selectNode([...e.childNodes].find((n) => n.nodeType === Node.TEXT_NODE && n.textContent !== '')!)
      else r.selectNodeContents(e)
      return r.getBoundingClientRect().width > 0 && r.getBoundingClientRect().right <= e.getBoundingClientRect().right
    }, soloNombre)
  expect(await entra(true)).toBe(true)
  // El encabezado queda en una línea, con el aviso pegado a «Editar el pedido».
  await page.setViewportSize({ width: 1536, height: 864 })
  expect(await entra(false)).toBe(true)
  const centro = async (id: string) => {
    const c = (await page.getByTestId(id).boundingBox())!
    return c.y + c.height / 2
  }
  expect(Math.abs((await centro('reposicion-ia')) - (await centro('reposicion-editar')))).toBeLessThan(2)
  expect(Math.abs((await centro('reposicion-fuera-borrador')) - (await centro('reposicion-editar')))).toBeLessThan(4)
  await capturar(page, 'reposicion-1536')
  await page.setViewportSize({ width: 1366, height: 768 })

  // Quitar una no pisa lo corregido en la otra ni cambia de proveedor.
  await fila(YERBA).getByRole('button', { name: `Más ${YERBA}` }).click()
  await fila(YERBA_2).getByTestId('reposicion-quitar-anotado').click()
  await expect(fila(YERBA_2)).toHaveCount(0)
  await expect(fila(YERBA).getByTestId('reposicion-pedir')).toHaveText('2')
  await expect(proveedor.getByTestId('reposicion-anotados')).toHaveText('2 anotados')

  // «Para reponer» se muestra solo con el control de stock prendido (propuesta 0160, punto 5).
  await page.route('**/api/configuracion', async (r) => {
    const respuesta = await r.fetch()
    const c = (await respuesta.json()) as { flags: { valores: Record<string, unknown> } }
    c.flags.valores.stock_control_global = true
    await r.fulfill({ response: respuesta, json: c })
  })
  await page.goto('/#/hoy')
  await expect(page.getByTestId('hoy-reponer-fila').first()).toContainText(YERBA)
  await page.getByTestId('hoy-reponer').scrollIntoViewIfNeeded()
  await capturar(page, 'hoy')

  await post(page, '/api/compras', {
    clave_solicitud: crypto.randomUUID(), proveedor_id: proveedorId, fecha: new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date()),
    numero_comprobante: null, pedido_id: null, aceptar_numero_repetido: false,
    lineas: [{ producto_id: ids[YERBA], modo: 'UNIDAD', cantidad_milesimas: 6000, costo_unitario_centavos: 100_000 }],
  })
  const marcas = (await (await page.request.get('/api/faltantes')).json()) as Array<{ producto_id: number }>
  expect(marcas.map((m) => m.producto_id)).not.toContain(ids[YERBA])
})
