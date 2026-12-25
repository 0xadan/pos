// T-NUE-136 (RF-18, RF-30, HU-14, CP-87, RN-15, propuesta 0129, láminas 0129-1 a -3): «Se acabó».
// En la caja se anota sin tocar el ticket ni perder el cursor de Buscar; en Reposición queda primero, con quién y cuándo.
// Con CAPTURAS=<carpeta> guarda las pantallas para mirarlas al lado de la lámina.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste, teclearHumano } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const S = `${Date.now()}`.slice(-7)
const YERBA = `Yerba Taragüí ${S}`
const YERBA_2 = `Yerba Playadito ${S}`
const YERBA_LARGA = 'Yerba Taragüí con palo 500 g'
const GENERICO = `Importe suelto ${S}`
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

test('HU-14 en la búsqueda: «Se acabó» anota sin agregar al ticket ni sacar el cursor, y se sigue vendiendo', async ({ page }) => {
  await abrirEmparejada(page)
  proveedorId = (await post<{ id: number }>(page, '/api/proveedores', { nombre: PROVEEDOR, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })).id
  await crearProducto(page, YERBA)
  await crearProducto(page, YERBA_2)
  await caja(page)
  const alTicket: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().includes('/api/caja/')) alTicket.push(r.url())
  })

  await page.keyboard.press('m')
  await teclearHumano(buscarEn(page), S)
  await expect(renglon(page, YERBA)).toBeVisible()
  // Un doble clic apurado también la deja anotada, una sola vez.
  await renglon(page, YERBA).getByTestId('se-acabo').dblclick()
  await expect(renglon(page, YERBA).getByTestId('se-acabo-anotado')).toHaveText('Anotado hoy')
  await expect(buscarEn(page)).toBeFocused()
  await expect(renglon(page, YERBA_2).getByTestId('se-acabo')).toBeVisible()
  await capturar(page, 'busqueda')

  // Quitar y volver a anotar, ahí mismo.
  await renglon(page, YERBA).getByTestId('se-acabo-quitar').click()
  await renglon(page, YERBA).getByTestId('se-acabo').click()
  await expect(renglon(page, YERBA).getByTestId('se-acabo-anotado')).toBeVisible()
  await expect(buscarEn(page)).toBeFocused()
  expect(alTicket).toEqual([])
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  // Tampoco agrega tocar «Anotado hoy», ni un doble clic en el borde izquierdo de «Se acabó», donde después queda ese texto.
  await renglon(page, YERBA).getByTestId('se-acabo-anotado').click()
  await renglon(page, YERBA_2).getByTestId('se-acabo').dblclick({ position: { x: 4, y: 14 } })
  await expect(renglon(page, YERBA_2).getByTestId('se-acabo-anotado')).toBeVisible()
  await expect(page.getByTestId('panel-busqueda')).toBeVisible()
  await expect(buscarEn(page)).toBeFocused()
  expect(alTicket).toEqual([])
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await renglon(page, YERBA_2).getByTestId('se-acabo-quitar').click()

  // Si no se puede guardar dice qué no se hizo y con cuál; al buscar otra cosa se va.
  await page.route('**/api/productos/*/faltante', (r) => r.abort())
  await renglon(page, YERBA).getByTestId('se-acabo-quitar').click()
  await expect(page.getByTestId('se-acabo-error')).toHaveText(`No se quitó ${YERBA}. Sin conexión con el sistema.`)
  await capturar(page, 'busqueda-error')
  await buscarEn(page).fill(YERBA_2)
  await expect(renglon(page, YERBA)).toHaveCount(0)
  await expect(renglon(page, YERBA_2)).toBeVisible()
  await expect(page.getByTestId('se-acabo-error')).toHaveCount(0)
  await page.unroute('**/api/productos/*/faltante')
  await buscarEn(page).fill(S)

  // No impide venderlo: tocar el renglón lo agrega como siempre.
  await renglon(page, YERBA).click({ position: { x: 80, y: 20 } })
  await expect(page.getByTestId('ticket-item').filter({ hasText: YERBA })).toHaveCount(1)
  await limpiarTicketSiExiste(page)
})

test('RF-30: la consulta de precio anota, queda abierta y ofrece «Quitar»', async ({ page }) => {
  await abrirEmparejada(page)
  await caja(page)
  await page.keyboard.press('v')
  const v = page.getByTestId('modal-consultor')
  await v.getByLabel('Código o nombre').fill(YERBA_2)
  await expect(v.getByTestId('se-acabo')).toHaveCount(0) // sin producto no hay qué anotar
  await page.keyboard.press('Enter')
  await expect(v.getByTestId('se-acabo')).toBeVisible()
  await capturar(page, 'consulta')
  await v.getByTestId('se-acabo').click()
  await expect(v.getByTestId('se-acabo-anotado')).toHaveText('Anotado hoy')
  await expect(v.getByLabel('Código o nombre')).toBeFocused()
  await capturar(page, 'consulta-anotado')
  await v.getByTestId('se-acabo-quitar').click()
  await expect(v.getByTestId('se-acabo')).toBeVisible()

  // Si no se puede guardar lo dice y no queda anotado.
  await page.route('**/api/productos/*/faltante', (r) => r.abort())
  await v.getByTestId('se-acabo').click()
  await expect(v.getByTestId('se-acabo-error')).toHaveText(`No se anotó ${YERBA_2}. Sin conexión con el sistema.`)
  await expect(v.getByTestId('se-acabo')).toBeVisible()
  await capturar(page, 'consulta-error')

  // El aviso es de ese producto: no queda debajo del precio de otro.
  await v.getByLabel('Código o nombre').fill(YERBA)
  await page.keyboard.press('Enter')
  await expect(v.getByTestId('ficha-consultor')).toContainText(YERBA)
  await expect(v.getByTestId('se-acabo-error')).toHaveCount(0)
})

test('un genérico de precio libre no se puede anotar', async ({ page }) => {
  await abrirEmparejada(page)
  await caja(page)
  const generico = { producto_id: 999_999, nombre: GENERICO, marca: null, tipo: 'PRECIO_LIBRE', precio_venta_centavos: null, precio_kg_centavos: null, codigo_generico: '09', plu: null, referencia: null, codigo: null, codigo_exacto: false, unidades_por_pack: 1, precio_pack_centavos: null, rubro_nombre: 'Almacén', categoria_nombre: 'General' }
  await page.route('**/api/caja/busqueda?*', (r) => r.fulfill({ json: { resultados: [generico], hay_mas: false } }))
  await page.keyboard.press('m')
  await teclearHumano(buscarEn(page), 'suelto')
  await expect(renglon(page, GENERICO)).toBeVisible()
  await expect(page.getByTestId('se-acabo')).toHaveCount(0)
})

test('anotado otro día dice la fecha, sin pisar el precio', async ({ page }) => {
  await abrirEmparejada(page)
  await caja(page)
  await page.route('**/api/faltantes', (r) => r.fulfill({ json: [{ producto_id: ids[YERBA], anotado_en: '2026-01-02T12:00:00Z', usuario_id: 1, usuario_nombre: 'Marta' }] }))
  await page.keyboard.press('m')
  await teclearHumano(buscarEn(page), S)
  const marca = renglon(page, YERBA).getByTestId('se-acabo-anotado')
  await expect(marca).toHaveText('Anotado el 02/01')
  const precio = (await renglon(page, YERBA).getByText('$2.700').boundingBox())!
  expect((await marca.boundingBox())!.x).toBeGreaterThanOrEqual(precio.x + precio.width + 8)
  await capturar(page, 'busqueda-fecha')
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
  await expect(fila(YERBA).getByTestId('reposicion-anotado')).toHaveText(/^Anotado hoy · \S/)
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
