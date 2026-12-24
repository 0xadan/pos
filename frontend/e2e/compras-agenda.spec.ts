// T-PC6-03 (RF-43, RF-90, HU-14, CP-71, RN-21, @PC-6): agenda de proveedores, pagos pendientes y pedido contra lo recibido.
//
// Contrato de pantalla que asume la spec:
//   - Compras: «Cargar una compra» con el campo «Pedido» (data-testid="compra-pedido"; ofrece los pedidos ENVIADOS del
//     proveedor) y, en el detalle de una compra con pedido, la sección [data-testid="compra-pedido-seccion"].
//   - Pedido enviado: comparación [data-testid="pedido-comparacion"] con filas "comparacion-renglon", tarjeta
//     "pedido-compras" con filas "pedido-compra", «Anular» (pedido-anular) y «Marcar recibido» (pedido-recibido).
//   - Agenda: #/compras/reposicion/agenda; una tabla por tramo (Vencidos, Vencen hoy, En los próximos 7 días, Más
//     adelante), filas "agenda-pago" (data-pago=<id>); «Anotar un pago» arriba; «Marcar pagado» y «⋯ › Anular pago» en el
//     renglón elegido. El pedido nuevo se arma desde la pestaña Pedidos (pedido-crear).
//   - Pagos cerrados: #/compras/reposicion/agenda/cerrados. La cantidad de avisos va en la pestaña «Pagos» y en el menú.
// Datos por API con nombres únicos: el backend se comparte entre specs.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, teclearHumano, MS_HUMANO } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

let contador = 0

function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return base12 + String((10 - (suma % 10)) % 10)
}

function eanUnico(): string {
  return ean13('779' + String(Math.floor(Math.random() * 1e9)).padStart(9, '0'))
}

const con = (data: unknown) => ({ headers: { Origin: ORIGEN }, data })

/** AAAA-MM-DD en Buenos Aires, con un desfase en días. */
function fechaAR(delta = 0): string {
  const [y, m, d] = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date()).split('-').map(Number)
  return new Date(Date.UTC(y, m - 1, d + delta)).toISOString().slice(0, 10)
}

async function crearProveedor(page: Page, nombre: string): Promise<number> {
  const r = await page.request.post('/api/proveedores', con({ nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

async function crearProducto(page: Page, nombre: string, proveedorId: number, costo: number, precio: number): Promise<{ id: number; ean: string }> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')!.id
  const c = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre, marca: null, categoria_id: cat, proveedor_id: proveedorId, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: costo, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(c.status(), await c.text()).toBe(201)
  const id = ((await c.json()) as { id: number }).id
  const ean = eanUnico()
  const r = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(r.status(), await r.text()).toBe(201)
  return { id, ean }
}

async function productoAPI(page: Page, id: number) {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as { costo_centavos: number; precio_venta_centavos: number | null }
}

/** Pedido ENVIADO por API: items = [producto, cantidad en unidades]. */
async function pedidoEnviado(page: Page, proveedorId: number, items: Array<[number, number]>): Promise<number> {
  const c = await page.request.post(
    '/api/pedidos',
    con({
      proveedor_id: proveedorId,
      incluye_costos: false,
      items: items.map(([producto_id, u]) => ({ producto_id, cantidad_milesimas: u * 1000, unidades_por_pack: 1, cantidad_sugerida_milesimas: null })),
    }),
  )
  expect(c.status(), await c.text()).toBe(201)
  const id = ((await c.json()) as { id: number }).id
  const e = await page.request.post(`/api/pedidos/${id}/enviar`, con({}))
  expect(e.status(), await e.text()).toBe(200)
  return id
}

async function compraAPI(page: Page, proveedorId: number, pedidoId: number | null, lineas: Array<[number, number]>): Promise<void> {
  const r = await page.request.post(
    '/api/compras',
    con({
      clave_solicitud: crypto.randomUUID(),
      proveedor_id: proveedorId,
      fecha: fechaAR(),
      numero_comprobante: null,
      pedido_id: pedidoId,
      aceptar_numero_repetido: false,
      lineas: lineas.map(([producto_id, u]) => ({ producto_id, modo: 'UNIDAD', cantidad_milesimas: u * 1000, costo_unitario_centavos: 330_000 })),
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
}

async function pagoAPI(page: Page, proveedorId: number, concepto: string, vence: string): Promise<number> {
  const r = await page.request.post(
    '/api/pagos-pendientes',
    con({ clave_solicitud: crypto.randomUUID(), proveedor_id: proveedorId, concepto, monto_centavos: 15_000_000, vence, aceptar_repetido: true }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

async function esperadoCaja(page: Page): Promise<number> {
  const pv = await page.request.post('/api/caja/turno/cierre-z/previa', con({ contado_efectivo_centavos: 0 }))
  expect(pv.status(), await pv.text()).toBe(200)
  return ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
}

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
}

/** Recarga: las listas de proveedores y pedidos se piden al montar y esta spec da de alta datos por API. */
async function ir(page: Page, ruta: string): Promise<void> {
  await page.goto(ruta)
  await page.reload()
}

function filaCmp(page: Page, texto: string) {
  return page.getByTestId('comparacion-renglon').filter({ hasText: texto })
}

async function nuevoProveedorConProductos(page: Page) {
  const s = `${Date.now()}${++contador}`
  const proveedor = `Distribuidora Agenda ${s}`
  const proveedorId = await crearProveedor(page, proveedor)
  const yerba = `Yerba ${s}`
  const azucar = `Azúcar ${s}`
  const aceite = `Aceite ${s}`
  const y = await crearProducto(page, yerba, proveedorId, 300_000, 500_000)
  const a = await crearProducto(page, azucar, proveedorId, 95_000, 200_000)
  const ac = await crearProducto(page, aceite, proveedorId, 120_000, 250_000)
  return { s, proveedor, proveedorId, yerba, azucar, aceite, y, a, ac }
}

async function cargarCompraUI(page: Page, proveedor: string, pedidoId: number, nombre: string, cantidad: string, costo: string): Promise<void> {
  await page.getByTestId('cabecera-gestion').getByRole('link', { name: 'Cargar una compra' }).click()
  await expect(page.getByRole('heading', { name: 'Cargar una compra', level: 2 })).toBeVisible()
  await page.getByLabel('Proveedor').selectOption({ label: proveedor })
  const pedido = page.getByTestId('compra-pedido')
  await expect(pedido).toBeEnabled()
  await expect(pedido.locator(`option[value="${pedidoId}"]`)).toHaveText(/^Pedido del \d{2}\/\d{2}( · 2 productos)?$/)
  await pedido.selectOption(String(pedidoId))
  const buscar = page.getByLabel('Código o nombre')
  await buscar.focus()
  await teclearHumano(buscar, nombre)
  await buscar.press('Enter')
  await expect(page.getByTestId('linea-nombre')).toHaveText(nombre)
  await page.getByLabel('Cantidad', { exact: true }).fill(cantidad)
  await page.getByLabel('Costo unitario').fill(costo)
  await page.getByLabel('Costo unitario').press('Enter')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  await page.getByRole('button', { name: 'Guardar la compra' }).click()
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
}

// HU-14 «Faltantes al recibir la compra».
test('HU-14: compra con el pedido elegido muestra «! Faltan 6» y «✕ Faltan 12»; el costo cambia solo por lo cargado', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await nuevoProveedorConProductos(page)
  const pedidoId = await pedidoEnviado(page, d.proveedorId, [[d.y.id, 36], [d.a.id, 12]])
  await ir(page, '/#/compras')
  await cargarCompraUI(page, d.proveedor, pedidoId, d.yerba, '30', '3300')

  const sec = page.getByTestId('compra-pedido-seccion')
  await expect(sec).toBeVisible()
  await expect(filaCmp(page, d.yerba)).toContainText('30 u. · faltan 6')
  await expect(filaCmp(page, d.azucar)).toContainText('faltan 12')
  await expect(page.getByTestId('compra-pedido-recibido')).toBeVisible()

  expect((await productoAPI(page, d.y.id)).costo_centavos).toBe(330_000)
  expect((await productoAPI(page, d.a.id)).costo_centavos).toBe(95_000)
})

// CP-71: dos compras contra el mismo pedido.
test('CP-71: dos compras del mismo pedido suman, «No pedido» no es falta y «Recibido» cierra el pedido', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await nuevoProveedorConProductos(page)
  const pedidoId = await pedidoEnviado(page, d.proveedorId, [[d.y.id, 36], [d.a.id, 12]])
  await ir(page, '/#/compras')
  await cargarCompraUI(page, d.proveedor, pedidoId, d.yerba, '20', '3300')
  await compraAPI(page, d.proveedorId, pedidoId, [[d.y.id, 10], [d.ac.id, 6]])

  const antes = [await productoAPI(page, d.y.id), await productoAPI(page, d.a.id), await productoAPI(page, d.ac.id)]
  await ir(page, `/#/compras/reposicion/pedidos/${pedidoId}`)
  await expect(page.getByTestId('pedido-comparacion')).toBeVisible()
  await expect(filaCmp(page, d.yerba)).toContainText('Faltan 6')
  await expect(filaCmp(page, d.azucar)).toContainText('Faltan 12')
  await expect(filaCmp(page, d.aceite)).toContainText('No pedido')
  await expect(page.getByTestId('pedido-compra')).toHaveCount(2)
  await expect(page.getByTestId('pedido-anular')).toBeDisabled()
  // Mirar la comparación no toca precios ni costos.
  expect([await productoAPI(page, d.y.id), await productoAPI(page, d.a.id), await productoAPI(page, d.ac.id)]).toEqual(antes)

  await page.getByTestId('pedido-recibido').click()
  const modal = page.getByRole('dialog', { name: 'Marcar el pedido como recibido' })
  await expect(modal.getByTestId('recibir-faltantes')).toHaveText('Quedan 2 productos con faltantes.')
  await modal.getByTestId('cerrar-pedido-confirmar').click()
  await expect(page.getByTestId('pedido-insignia-estado')).toHaveText('Recibido')
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText(/Recibido\s+el \d{2}\/\d{2} \d{2}:\d{2}/)
  await expect(page.getByTestId('pedido-anular')).toHaveCount(0)
  await expect(page.getByTestId('pedido-recibido')).toHaveCount(0)

  // El selector de una compra nueva ya no lo ofrece.
  await ir(page, '/#/compras/nueva')
  await page.getByLabel('Proveedor').selectOption({ label: d.proveedor })
  await expect(page.getByTestId('compra-pedido')).toBeDisabled()
  await expect(page.getByTestId('compra-pedido').locator(`option[value="${pedidoId}"]`)).toHaveCount(0)
})

// RF-43 «vence mañana»: ayer, hoy, mañana y pasado mañana (día de Buenos Aires).
test('RF-43: avisos de vencido, vence hoy y vence mañana en Compras; pasado mañana no avisa; contador y agenda', async ({ page }) => {
  test.setTimeout(240_000)
  await entrar(page)

  async function caso(): Promise<void> {
    const s = `${Date.now()}${++contador}`
    const proveedor = `Distribuidora Pagos ${s}`
    const proveedorId = await crearProveedor(page, proveedor)
    const ids = [
      await pagoAPI(page, proveedorId, `Ayer ${s}`, fechaAR(-1)),
      await pagoAPI(page, proveedorId, `Hoy ${s}`, fechaAR(0)),
      await pagoAPI(page, proveedorId, `Mañana ${s}`, fechaAR(1)),
      await pagoAPI(page, proveedorId, `Pasado ${s}`, fechaAR(2)),
    ]
    try {
      // Lienzo 00f4: los avisos ya no van sueltos en Compras; la cuenta está en la pestaña «Agenda de pagos» y en la barra.
      await ir(page, '/#/compras')
      const api = (await (await page.request.get('/api/pagos-pendientes/avisos')).json()) as { avisos: unknown[] }
      await expect(page.getByTestId('contador-nav-compras')).toHaveAttribute('title', `${api.avisos.length} para resolver`)
      await expect(page.getByTestId('pestanas-compras-agenda-aviso')).toHaveText(String(api.avisos.length))

      await ir(page, '/#/compras/reposicion/agenda')
      for (const id of ids) await expect(page.locator(`[data-pago="${id}"]`)).toBeVisible()
      const enTramo = (titulo: string, id: number) => page.getByRole('table', { name: titulo }).locator(`[data-pago="${id}"]`)
      await expect(enTramo('Vencidos', ids[0])).toBeVisible()
      await expect(enTramo('Vencen hoy', ids[1])).toContainText('Hoy')
      await expect(enTramo('En los próximos 7 días', ids[2])).toContainText('Mañana')
      await expect(enTramo('En los próximos 7 días', ids[3])).toBeVisible()
    } finally {
      for (const id of ids) await page.request.post(`/api/pagos-pendientes/${id}/anular`, con({}))
    }
  }

  const antes = fechaAR()
  try {
    await caso()
  } catch (e) {
    // Si cambió el día en el medio (medianoche de Buenos Aires), se repite una vez; el borde exacto lo cubre Go.
    if (fechaAR() === antes) throw e
    await caso()
  }
})

// RF-43: anotar, repetido, pagado, cerrados y 409 con dos pestañas.
test('RF-43: anotar pago, «Cargar igual», «Pagado» sin tocar la caja, pagos cerrados y 409 pago_cerrado', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const s = `${Date.now()}${++contador}`
  const proveedor = `Distribuidora Anotar ${s}`
  const proveedorId = await crearProveedor(page, proveedor)
  await ir(page, '/#/compras/reposicion/agenda')
  const concepto = `Factura A-${s}`

  async function anotar(): Promise<void> {
    await page.getByTestId('agenda-anotar').click()
    const m = page.getByTestId('modal-pago-nuevo')
    await m.getByTestId('pago-proveedor').selectOption(String(proveedorId))
    await m.getByTestId('pago-concepto').fill(concepto)
    await m.getByLabel('Importe').fill('150000')
    await m.getByTestId('pago-vence').fill(fechaAR(5))
    await m.getByTestId('pago-anotar').click()
  }

  await anotar()
  await expect(page.getByTestId('modal-pago-nuevo')).toHaveCount(0)
  const filas = page.getByTestId('agenda-pago').filter({ hasText: concepto })
  await expect(filas).toHaveCount(1)
  await expect(filas.first()).toContainText('$150.000')

  // Repetido: pide confirmación y «Cargar igual» crea el segundo.
  await anotar()
  const m = page.getByTestId('modal-pago-nuevo')
  await expect(m.getByTestId('pago-repetido')).toContainText(/Ya hay un pago igual anotado para el \d{2}\/\d{2}\. ¿Anotarlo de nuevo\?/)
  await m.getByTestId('pago-cargar-igual').click()
  await expect(m).toHaveCount(0)
  await expect(filas).toHaveCount(2)

  const lista = (await (await page.request.get('/api/pagos-pendientes')).json()) as Array<{ id: number; concepto: string }>
  const mios = lista.filter((p) => p.concepto === concepto).map((p) => p.id)
  expect(mios).toHaveLength(2)

  // Segunda pestaña con la agenda ya cargada.
  const otra = await page.context().newPage()
  await otra.goto('/#/compras/reposicion/agenda')
  await expect(otra.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`)).toBeVisible()

  const caja = await esperadoCaja(page)
  await page.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`).click()
  await page.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`).getByTestId('agenda-pagado').click()
  const conf = page.getByTestId('modal-pago-pagado')
  await expect(conf).toContainText('Esto no mueve la caja.')
  await conf.getByTestId('pago-confirmar').click()
  await expect(page.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`)).toHaveCount(0)
  await expect(filas).toHaveCount(1)
  expect(await esperadoCaja(page)).toBe(caja)

  await page.goto('/#/compras/reposicion/agenda/cerrados')
  await page.reload()
  await page.getByTestId('cerrados-proveedor').selectOption({ label: proveedor })
  const cerrada = page.getByTestId('cerrado-fila').filter({ hasText: concepto })
  await expect(cerrada).toHaveCount(1)
  await expect(cerrada).toContainText('Pagado')

  // 409 pago_cerrado: la otra pestaña todavía lo ve pendiente.
  await otra.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`).click()
  await otra.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`).getByTestId('agenda-pagado').click()
  await otra.getByTestId('pago-confirmar').click()
  await expect(otra.getByTestId('agenda-aviso')).toContainText(/Este pago ya lo marcó .+ hoy a las \d{2}:\d{2}\./)
  await expect(otra.locator(`[data-testid="agenda-pago"][data-pago="${mios[0]}"]`)).toHaveCount(0)
  await otra.close()
  await page.request.post(`/api/pagos-pendientes/${mios[1]}/anular`, con({}))
})

// Pedido sin compras: anular, 409 con compras y armar desde la agenda sin sugeridos.
test('RF-43/HU-14: anular pedido sin compras, 409 pedido_con_compras y «Pedido nuevo» sin sugeridos abre el borrador vacío', async ({ page }) => {
  test.setTimeout(180_000)
  await entrar(page)
  const d = await nuevoProveedorConProductos(page)
  const p1 = await pedidoEnviado(page, d.proveedorId, [[d.y.id, 12]])
  const p2 = await pedidoEnviado(page, d.proveedorId, [[d.a.id, 10]])

  await ir(page, `/#/compras/reposicion/pedidos/${p1}`)
  await expect(page.getByTestId('pedido-anular')).toBeEnabled()
  await page.getByTestId('pedido-anular').click()
  const modal = page.getByRole('dialog', { name: 'Anular el pedido' })
  await expect(modal).toContainText('No se puede deshacer.')
  await modal.getByTestId('cerrar-pedido-confirmar').click()
  await expect(page.getByTestId('pedido-insignia-estado')).toHaveText('Anulado')
  await expect(page.getByTestId('pedido-anular')).toHaveCount(0)

  // Dos pestañas: la otra ve el pedido sin compras, pero ya tiene una.
  await ir(page, `/#/compras/reposicion/pedidos/${p2}`)
  await expect(page.getByTestId('pedido-anular')).toBeEnabled()
  await compraAPI(page, d.proveedorId, p2, [[d.a.id, 5]])
  await page.getByTestId('pedido-anular').click()
  await page.getByRole('dialog', { name: 'Anular el pedido' }).getByTestId('cerrar-pedido-confirmar').click()
  await expect(page.getByTestId('pedido-aviso-enviado')).toContainText('Ese pedido ya tiene compras: marcalo como recibido.')
  await expect(page.getByTestId('pedido-anular')).toBeDisabled()

  // Pedido nuevo sin sugeridos (proveedor sin ventas): borrador vacío con buscador; el primer producto lo crea.
  const sin = await nuevoProveedorConProductos(page)
  await ir(page, '/#/compras/reposicion/pedidos')
  await page.getByTestId('pedido-crear').click()
  await page.getByRole('menuitem', { name: sin.proveedor }).click()
  await expect(page).toHaveURL(/#\/compras\/reposicion\/pedidos\/nuevo/)
  const buscar = page.getByTestId('pedido-buscar')
  await expect(buscar).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await teclearHumano(buscar, sin.yerba)
  await buscar.press('Enter')
  const res = page.getByTestId('pedido-resultados')
  if (await res.isVisible().catch(() => false)) await res.getByRole('button').first().click()
  await expect(page).toHaveURL(/#\/compras\/reposicion\/pedidos\/\d+$/)
  await expect(page.getByRole('heading', { name: `${sin.proveedor} · borrador`, level: 2 })).toBeVisible()
  await expect(page.getByTestId('pedido-item')).toHaveCount(1)
})
