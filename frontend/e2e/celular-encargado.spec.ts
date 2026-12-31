// T-AND1-04 tanda 4. RF-26 RF-99 RN-30 CP-124 CP-125 CP-128 @AND-1: el Encargado en el celular, con la vista simple
// (láminas docs/diseno/android/04f-pantallas.html). El backend se comparte entre specs: cada prueba crea lo suyo y al
// terminar no quedan celulares ni encargados.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarTurnoAbierto, escanearConLector, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_ENCARGADO = '4827'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const letras = () => Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')

const abiertos: BrowserContext[] = []

async function bajarEncargados(page: Page): Promise<void> {
  const r = await page.request.get('/api/usuarios?incluir_bajas=1')
  const { usuarios } = (await r.json()) as { usuarios: Array<{ id: number; rol: string; activo: boolean }> }
  for (const u of usuarios.filter((x) => x.rol === 'ENCARGADO' && x.activo)) {
    await page.request.post(`/api/usuarios/${u.id}/baja`, con({ pin: PIN_E2E }))
  }
}

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarEncargados(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

interface Encargado {
  id: number
  nombre: string
}

async function crearEncargado(page: Page): Promise<Encargado> {
  await bajarEncargados(page)
  const nombre = 'Encargado' + letras()
  const r = await page.request.post('/api/usuarios', con({ nombre, rol: 'ENCARGADO', pin_cajero: PIN_ENCARGADO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return { id: ((await r.json()) as { usuario: { id: number } }).usuario.id, nombre }
}

async function vistaSimple(page: Page, id: number, valor: boolean): Promise<void> {
  const r = await page.request.put(`/api/usuarios/${id}/vista-simple`, con({ vista_simple: valor, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(204)
}

async function producto(page: Page, precio: number, costo: number): Promise<{ id: number; nombre: string }> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const nombre = `Encargado ${letras()}`
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null,
      nombre,
      marca: null,
      categoria_id: cats.find((c) => c.nombre === 'General')!.id,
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
  return { id: ((await r.json()) as { id: number }).id, nombre }
}

async function celularDe(page: Page, browser: Browser, quien: Encargado): Promise<Page> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const t = await context.newPage()
  t.setDefaultTimeout(15_000)
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await t.getByRole('button', { name: 'Vincular', exact: true }).click()
  await t.getByRole('button', { name: 'Seguir sin instalar' }).click()
  await t.getByRole('radio', { name: new RegExp(`^${quien.nombre}\\b`) }).click()
  await t.getByLabel(/^PIN de /).fill(PIN_ENCARGADO)
  await t.keyboard.press('Enter')
  await expect(t.getByRole('button', { name: 'Ver un precio' }).or(t.getByRole('navigation', { name: 'Secciones' }))).toBeVisible()
  return t
}

/** Pide desde el celular, por fuera de la pantalla: devuelve el estado. */
const pedirDesde = (t: Page, metodo: string, ruta: string, cuerpo?: object) =>
  t.evaluate(
    async ([m, r, c]) => (await fetch(r!, { method: m!, headers: { 'Content-Type': 'application/json' }, body: c ?? undefined })).status,
    [metodo, ruta, cuerpo === undefined ? null : JSON.stringify(cuerpo)] as const,
  )

const boton = (t: Page, nombre: string | RegExp) => t.getByRole('button', { name: nombre, exact: typeof nombre === 'string' })

async function abrirFicha(t: Page, nombre: string): Promise<void> {
  await boton(t, 'Ver un precio').click()
  await boton(t, 'Buscar por nombre').click()
  await t.getByLabel('Buscar por nombre o código').fill(nombre)
  await boton(t, new RegExp(nombre)).click()
  await expect(t.getByRole('main')).toContainText('Costo')
}

test('celular: CP-124 el Encargado ve costos, no ve ganancias y no vende ni toca lo del Dueño', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 190_000, 150_000)
  const t = await celularDe(page, browser, await crearEncargado(page))
  for (const n of ['Ver un precio', 'Producto nuevo', 'Etiquetas', 'Ofertas', 'Pedidos']) await expect(boton(t, n)).toBeVisible()
  await expect(boton(t, 'Más')).toHaveCount(0)

  await abrirFicha(t, p.nombre)
  await expect(t.getByRole('main')).toContainText('$1.500,00')
  await expect(t.getByRole('main')).not.toContainText(/gana|ganancia|margen|vendido/i)
  await boton(t, 'Comparar costos').click()
  await expect(t.getByRole('main')).toContainText('No hay listas de este producto')

  // Vender no está: la ruta vuelve al inicio.
  await t.goto(`${REMOTO}/#/mas/vender`)
  await expect(boton(t, 'Ver un precio')).toBeVisible()

  expect(await pedirDesde(t, 'POST', '/api/caja/ticket/escanear', { codigo: '1' })).toBe(403)
  expect(await pedirDesde(t, 'POST', '/api/caja/ticket/cobrar', {})).toBe(403)
  expect(await pedirDesde(t, 'PUT', `/api/productos/${p.id}`, { costo_centavos: 1 })).toBe(403)
  expect(await pedirDesde(t, 'POST', '/api/ofertas/1/activar', {})).toBe(403)
  expect(await pedirDesde(t, 'POST', '/api/pedidos/1/enviar', {})).toBe(403)
  expect(await pedirDesde(t, 'GET', `/api/productos/${p.id}/ventas-resumen`)).toBe(403)
})

test('celular: CP-125 el Encargado sube un precio y no puede bajarlo del costo', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 190_000, 150_000)
  const quien = await crearEncargado(page)
  const t = await celularDe(page, browser, quien)
  await abrirFicha(t, p.nombre)

  await boton(t, 'Cambiar precio').click()
  await t.getByLabel('Precio nuevo').fill('1400')
  await expect(t.getByRole('main')).toContainText('Queda por debajo del costo. No se puede guardar.')
  await expect(boton(t, 'Seguir')).toBeDisabled()

  await t.getByLabel('Precio nuevo').fill('2100')
  await boton(t, 'Seguir').click()
  await expect(t.getByRole('main')).toContainText('¿Cambiar el precio?')
  await expect(t.getByRole('group', { name: 'Antes $1.900,00, ahora $2.100,00' })).toBeVisible()
  await boton(t, 'Sí, cambiar el precio').click()
  await expect(t.getByRole('main')).toContainText('Precio cambiado')
  await boton(t, 'Volver').click()
  await expect(t.getByRole('main')).toContainText('$2.100,00')

  // Por fuera de la pantalla tampoco.
  expect(
    await pedirDesde(t, 'POST', `/api/celular/productos/${p.id}/precio`, { precio_centavos: 140_000, precio_visto_centavos: 210_000, clave_solicitud: `e2e-${sufijo()}` }),
  ).toBe(409)
  const historial = (await (await page.request.get(`/api/productos/${p.id}/historial-precios`)).json()) as Array<{ usuario: string; precio_centavos: number }>
  expect(historial.filter((h) => h.precio_centavos === 210_000).map((h) => h.usuario)).toEqual([quien.nombre])
})

test('celular: CP-128 con la vista simple apagada cambian el inicio y el tamaño, no lo que se puede', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 190_000, 150_000)
  const quien = await crearEncargado(page)
  const t = await celularDe(page, browser, quien)
  await expect(t.locator('.app.simple')).toBeVisible()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  expect(await pedirDesde(t, 'POST', '/api/caja/ticket/cobrar', {})).toBe(403)

  await vistaSimple(page, quien.id, false)
  await t.reload()
  // El cambio rige al volver a pedir la sesión.
  const secciones = t.getByRole('navigation', { name: 'Secciones' })
  await expect(secciones).toBeVisible()
  await expect(t.locator('.app.simple')).toHaveCount(0)
  expect(await pedirDesde(t, 'POST', '/api/caja/ticket/cobrar', {})).toBe(403)

  await secciones.getByRole('link', { name: 'Productos', exact: true }).click()
  await t.getByLabel('Buscar por nombre o código').fill(p.nombre)
  await boton(t, new RegExp(p.nombre)).click()
  await expect(t.getByRole('main')).toContainText('Costo $1.500,00')
  await expect(t.getByRole('main')).not.toContainText(/gana|vendido/i)
  await expect(boton(t, 'Cambiar precio')).toBeVisible()
  await secciones.getByRole('link', { name: 'Más', exact: true }).click()
  await expect(t.getByRole('main')).toContainText('Encargado')
  await expect(t.getByRole('main')).not.toContainText(/Vender|Clientes|Avisos/)
})

test('celular: RF-99 el Encargado carga un producto por pasos, con el costo y sus impuestos', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const t = await celularDe(page, browser, await crearEncargado(page))
  const nombre = `Alta encargado ${letras()}`
  const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
  const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
  const general = categorias.find((c) => c.nombre === 'General')!
  const rubro = rubros.find((r) => r.id === general.rubro_id)!.nombre

  await boton(t, 'Producto nuevo').click()
  await boton(t, 'No tiene código').click()
  await expect(t.getByRole('main')).toContainText('Paso 2 de 7')
  await t.getByLabel('Nombre', { exact: true }).fill(nombre)
  await boton(t, 'Seguir').click()
  await t.getByRole('radio', { name: rubro, exact: true }).click()
  await boton(t, 'Seguir').click()
  if (categorias.filter((c) => c.rubro_id === general.rubro_id).length > 1) {
    await t.getByRole('radio', { name: general.nombre, exact: true }).click()
    await boton(t, 'Seguir').click()
  }
  await t.getByLabel('Precio de venta').fill('2350')
  await boton(t, 'Seguir').click()
  await t.getByRole('textbox', { name: 'Costo', exact: true }).fill('1500')
  await boton(t, 'Seguir').click()
  await boton(t, 'Falta sumar impuestos').click()
  await expect(t.getByRole('main')).toContainText('$1.815,00')
  await boton(t, 'Seguir').click()
  // RF-36: el último paso es el vencimiento; «Volver» conserva lo escrito y «Sin fecha» lo borra.
  await expect(t.getByRole('main')).toContainText('Paso 7 de 7')
  await expect(boton(t, 'Seguir')).toBeDisabled()
  await t.getByLabel('Vence el').fill('2099-01-20')
  await boton(t, 'Sin fecha').click()
  await expect(t.getByRole('main')).toContainText('Sin fecha')
  await boton(t, 'Volver').click()
  await t.getByLabel('Vence el').fill('2099-01-20')
  await boton(t, 'Seguir').click()
  await expect(t.getByRole('main')).toContainText('20/01/2099')
  await expect(t.getByRole('main')).toContainText('Vas a crear este producto')
  await boton(t, 'Crear el producto').click()
  await expect(t.getByRole('main')).toContainText('Producto creado')
  await boton(t, 'Volver').click()
  await expect(t.getByRole('main')).toContainText('$2.350,00')
  await expect(t.getByRole('main')).toContainText('$1.815,00')

  const prods = (await (await page.request.get('/api/productos?tipo=NORMAL')).json()) as Array<{ nombre: string; costo_centavos: number; precio_venta_centavos: number; vence_el: string | null }>
  expect(prods.filter((p) => p.nombre === nombre).map((p) => [p.precio_venta_centavos, p.costo_centavos, p.vence_el])).toEqual([[235_000, 181_500, '2099-01-20']])
})

async function ofertasDe(page: Page, productoId: number): Promise<Array<{ id: number; estado: string; titulo: string }>> {
  const { ofertas } = (await (await page.request.get('/api/ofertas')).json()) as {
    ofertas: Array<{ id: number; estado: string; titulo: string; items: Array<{ producto_id: number }> }>
  }
  return ofertas.filter((o) => o.items.some((i) => i.producto_id === productoId))
}

async function cajaCobra(page: Page, ean: string, total: string): Promise<void> {
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
  await limpiarTicketSiExiste(page)
}

test('celular: CP-126 la oferta armada en el celular no rige hasta que el Dueño la activa', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const p = await producto(page, 200_000, 100_000)
  const base = `7798${String(sufijo()).padStart(8, '0')}`
  const suma = [...base].reduce((n, d, i) => n + Number(d) * (i % 2 === 0 ? 1 : 3), 0)
  const ean = `${base}${(10 - (suma % 10)) % 10}`
  const c = await page.request.post(`/api/productos/${p.id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  const t = await celularDe(page, browser, await crearEncargado(page))

  await boton(t, 'Ofertas').click()
  await boton(t, 'Hacer una oferta').click()
  await boton(t, 'Buscar por nombre').click()
  await t.getByLabel('Buscar por nombre o código').fill(p.nombre)
  await boton(t, new RegExp(p.nombre)).click()
  await boton(t, /^Precio más bajo/).click()
  await t.getByLabel('Precio de oferta').fill('1700')
  await boton(t, 'Seguir').click()
  await boton(t, 'Seguir').click()
  await expect(t.getByRole('main')).toContainText('Vas a guardar esta oferta')
  await boton(t, 'Guardar para que el Dueño la vea').click()
  await expect(t.getByRole('main')).toContainText('Oferta guardada')
  await boton(t, 'Volver').click()
  await expect(t.getByRole('main')).toContainText('Espera al Dueño')

  const [oferta] = await ofertasDe(page, p.id)
  expect(oferta.estado).toBe('BORRADOR')
  try {
    await cajaCobra(page, ean, '$2.000')
    const r = await page.request.post(`/api/ofertas/${oferta.id}/activar`, con({}))
    expect(r.status(), await r.text()).toBe(200)
    await cajaCobra(page, ean, '$1.700')
  } finally {
    await page.request.post(`/api/ofertas/${oferta.id}/finalizar`, con({}))
  }
})

test('celular: RF-99 el Encargado arma un pedido y lo descarta', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 190_000, 150_000)
  const proveedor = `Proveedor ${letras()}`
  const r = await page.request.post('/api/proveedores', con({ nombre: proveedor, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(r.status(), await r.text()).toBe(201)
  const t = await celularDe(page, browser, await crearEncargado(page))

  await boton(t, 'Pedidos').click()
  await boton(t, 'Armar un pedido').click()
  await boton(t, proveedor).click()
  await boton(t, 'Agregar un producto').click()
  await boton(t, 'Buscar por nombre').click()
  await t.getByLabel('Buscar por nombre o código').fill(p.nombre)
  await boton(t, new RegExp(p.nombre)).click()
  await boton(t, `Sumar uno a ${p.nombre}`).click()
  await boton(t, 'Seguir').click()
  await expect(t.getByRole('main')).toContainText('Lo manda el Dueño')
  await boton(t, 'Guardar el pedido').click()
  await expect(t.getByRole('main')).toContainText('Pedido guardado')
  await boton(t, 'Volver').click()
  await t.getByRole('link', { name: new RegExp(proveedor) }).click()
  await expect(t.getByRole('main')).toContainText('$3.000,00')
  await boton(t, 'Descartar').click()
  await expect(t.getByRole('main')).toContainText('¿Descartar este pedido?')
  await boton(t, 'Sí, descartar').click()
  await expect(boton(t, 'Armar un pedido')).toBeVisible()
  await expect(t.getByRole('main')).not.toContainText(proveedor)
})

test('celular: RF-99 el Encargado imprime el cartel de una oferta activa', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 200_000, 100_000)
  const titulo = `Cartel ${letras()}`
  const ahora = Date.now()
  const r = await page.request.post(
    '/api/ofertas',
    con({
      titulo,
      tipo: 'PRECIO',
      precio_centavos: 170_000,
      items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }],
      vigencia_desde: new Date(ahora - 86_400_000).toISOString(),
      vigencia_hasta: new Date(ahora + 7 * 86_400_000).toISOString(),
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { oferta: { id: number } }).oferta.id
  try {
    const t = await celularDe(page, browser, await crearEncargado(page))
    await boton(t, 'Ofertas').click()
    await boton(t, 'Imprimir carteles').click()
    await t.getByRole('checkbox', { name: new RegExp(titulo) }).click()
    await boton(t, 'Imprimir 1 cartel').click()
    await expect(t.getByRole('main')).toContainText('¿Imprimir 1 cartel?')
    await boton(t, 'Sí, imprimir').click()
    await expect(t.getByRole('main')).toContainText('Se mandó a imprimir')
  } finally {
    await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
  }
})


test('celular: RF-99 el Cajero en vista simple llega a Faltantes y a las notas del turno', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const nombre = 'Cajero' + letras()
  const r = await page.request.post('/api/usuarios', con({ nombre, rol: 'CAJERO', pin_cajero: PIN_ENCARGADO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { usuario: { id: number } }).usuario.id
  try {
    await vistaSimple(page, id, true)
    const t = await celularDe(page, browser, { id, nombre })
    // RF-36: sin el paso del costo, el vencimiento es el 6 de 6.
    await boton(t, 'Producto nuevo').click()
    await boton(t, 'No tiene código').click()
    await t.getByLabel('Nombre', { exact: true }).fill(`Alta cajero ${letras()}`)
    await boton(t, 'Seguir').click()
    const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
    const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
    const general = categorias.find((c) => c.nombre === 'General')!
    await t.getByRole('radio', { name: rubros.find((x) => x.id === general.rubro_id)!.nombre, exact: true }).click()
    await boton(t, 'Seguir').click()
    if (categorias.filter((c) => c.rubro_id === general.rubro_id).length > 1) {
      await t.getByRole('radio', { name: general.nombre, exact: true }).click()
      await boton(t, 'Seguir').click()
    }
    await t.getByLabel('Precio de venta').fill('2350')
    await boton(t, 'Seguir').click()
    await expect(t.getByRole('main')).toContainText('Paso 6 de 6')
    await expect(t.getByLabel('Vence el')).toBeVisible()
    await boton(t, 'Inicio').click()
    await boton(t, 'Más').click()
    await t.getByRole('link', { name: 'Faltantes', exact: true }).click()
    await expect(t.getByRole('heading', { name: 'Faltantes', level: 1 })).toBeVisible()
    await expect(t.locator('.app.simple')).toBeVisible()
    await boton(t, 'Volver').click()
    await t.getByRole('link', { name: 'Notas del turno', exact: true }).click()
    await expect(boton(t, 'Dejar una nota del turno')).toBeVisible()
  } finally {
    await page.request.post(`/api/usuarios/${id}/baja`, con({ pin: PIN_E2E }))
  }
})
