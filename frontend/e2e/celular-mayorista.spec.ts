// T-AND2-02. RF-42 RN-17 RN-30 HU-10 CP-18 CP-113 @AND-2: la calculadora de pack con la cámara, con conexión y sin ella
// (láminas docs/diseno/android/04b-pantallas.html y 04k-pantallas.html). La cámara es un video falso de Chromium.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, bajarCajeros } from './ayudas'
import { videoDe } from './ayudas-camara'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const EAN = '7797777004210'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

test.use({
  actionTimeout: 15_000,
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe(EAN)}`] },
})

/** El producto con el código de la cámara queda libre para la próxima corrida. */
async function bajarAceites(page: Page): Promise<void> {
  const l = (await (await page.request.get('/api/productos?tipo=NORMAL')).json()) as Array<{ id: number; nombre: string; activo: boolean }>
  for (const p of l) if (p.activo && p.nombre.startsWith('Aceite mayorista ')) await page.request.post(`/api/productos/${p.id}/baja`, con({ pin: PIN_E2E }))
}

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  await bajarAceites(page).catch(() => undefined)
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })

async function celular(page: Page, browser: Browser, quien: RegExp, pin: string): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, permissions: ['camera'] })
  abiertos.push(context)
  const t = await context.newPage()
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await t.waitForFunction(async () => {
    await navigator.serviceWorker.ready
    return navigator.serviceWorker.controller !== null
  })
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return { context, t }
}

/** El aceite de HU-10 con el código que ve la cámara, y un proveedor. */
async function preparar(page: Page): Promise<{ id: number; nombre: string; proveedor: string; sugerido: string }> {
  const n = sufijo()
  const [nombre, proveedor] = [`Aceite mayorista ${n}`, `Mayorista ${n}`]
  const [cat] = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number }>
  const alta = await page.request.post(
    '/api/productos',
    con({
      tipo: 'NORMAL', nombre, categoria_id: cat.id, precio_venta_centavos: 250_000, costo_centavos: 185_000, referencia: null, marca: null,
      proveedor_id: null, codigo_generico: null, plu: null, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const { id } = (await alta.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: EAN, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(cod.ok(), await cod.text()).toBe(true)
  const prov = await page.request.post('/api/proveedores', con({ nombre: proveedor, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(prov.status(), await prov.text()).toBe(201)
  // Lo que diría la PC para ese costo.
  const s = await page.request.post('/api/catalogo/precio-sugerido', con({ costo_centavos: 200_000, categoria_id: cat.id }))
  const pesos = ((await s.json()) as { precio_centavos: number }).precio_centavos / 100
  return { id, nombre, proveedor, sugerido: `$${String(pesos).replace(/\B(?=(\d{3})+$)/g, '.')},00` }
}

test('celular: HU-10 CP-18 CP-113 pack x 12 en el mayorista, guardar el costo visto y hacerlo sin conexión', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await bajarAceites(page)
  const { id, nombre, proveedor, sugerido } = await preparar(page)
  const { context, t } = await celular(page, browser, /Dueño/, PIN_E2E)

  // Desde Compras, la cámara abre lista para calcular.
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Compras', exact: true }).click()
  await boton(t, 'Escanear').click()
  await expect(boton(t, 'Mayorista')).toHaveAttribute('aria-pressed', 'true')
  const cuenta = t.getByRole('dialog', { name: nombre })
  await expect(cuenta).toBeVisible({ timeout: 20_000 })
  await expect(cuenta.getByText('Tu último costo: $1.850,00')).toBeVisible()
  await expect(cuenta.getByLabel('Unidades')).toBeFocused()
  await expect(cuenta.getByRole('button', { name: 'Guardar este costo' })).toBeDisabled()

  const cargar = async () => {
    await cuenta.getByLabel('Unidades').fill('12')
    await cuenta.getByLabel('Precio del pack').fill('24000')
    await expect(cuenta.locator('.placa strong')).toHaveText('$2.000,00')
    await expect(cuenta.getByRole('status')).toContainText('8,1 % más caro que la última vez')
    await expect(cuenta.getByRole('status')).toContainText(`el precio de venta daría ${sugerido}`)
  }
  await cargar()
  await cuenta.getByRole('button', { name: 'Guardar este costo' }).click()
  const donde = t.getByRole('dialog', { name: 'Guardar este costo' })
  await expect(donde.getByRole('button', { name: 'Guardar', exact: true })).toBeDisabled()
  await donde.getByRole('radio', { name: proveedor }).click()
  // Mientras guarda no se cierra; si llega y se pierde la respuesta, queda anotado y se guarda una sola vez (CP-114).
  let soltar = () => {}
  const frenada = new Promise<void>((r) => (soltar = r))
  await context.route('**/api/celular/costos-vistos', async (ruta) => {
    await frenada
    await ruta.fetch()
    await ruta.abort('connectionreset')
  })
  await donde.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(donde.getByRole('button', { name: 'Volver', exact: true })).toBeDisabled()
  await t.goBack()
  await donde.getByRole('button', { name: 'Volver a la cuenta' }).click()
  await expect(donde).toBeVisible()
  const subida = t.waitForResponse((r) => r.url().includes('/api/celular/anotaciones'))
  soltar()
  await expect(t.getByText('Costo anotado. Sube solo al volver la conexión')).toBeVisible()
  expect(((await (await subida).json()) as { resultados: Array<{ estado: string }> }).resultados.map((r) => r.estado)).toEqual(['APLICADA'])
  await context.unroute('**/api/celular/costos-vistos')

  // Queda en la comparación de la PC y el costo sigue igual (CP-113).
  const r = (await (await page.request.get(`/api/compras/listas/comparar?producto_id=${id}`)).json()) as {
    productos: Array<{ costo_actual_centavos: number; cotizaciones: Array<{ proveedor_nombre: string; costo_unitario_centavos: number; costo_visto: boolean }> }>
  }
  expect(r.productos[0].costo_actual_centavos).toBe(185_000)
  expect(r.productos[0].cotizaciones).toHaveLength(1)
  expect(r.productos[0].cotizaciones[0]).toMatchObject({ proveedor_nombre: proveedor, costo_unitario_centavos: 200_000, costo_visto: true })

  // Sin conexión y con la app abierta de nuevo: se calcula igual (CP-18) y el costo queda anotado (RN-29).
  await expect(cuenta).toBeVisible({ timeout: 20_000 })
  await context.setOffline(true)
  await t.reload()
  await expect(titulo(t, 'Productos')).toBeVisible()
  await boton(t, 'Escanear').click()
  await expect(boton(t, 'Mayorista')).toBeVisible()
  await expect(boton(t, 'Etiqueta')).toBeVisible()
  await boton(t, 'Mayorista').click()
  await expect(cuenta).toBeVisible({ timeout: 20_000 })
  await cargar()
  await expect(cuenta.getByText(/^Precios de la copia de hoy \d\d:\d\d\.$/)).toBeVisible()
  await cuenta.getByRole('button', { name: 'Guardar este costo' }).click()
  await donde.getByRole('radio', { name: proveedor }).click()
  await donde.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(t.getByText('Costo anotado. Sube cuando entre el Dueño')).toBeVisible()
})

test('celular: CP-105 el Cajero no tiene el modo Mayorista, ni sin conexión', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  expect((await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))).status()).toBe(201)
  const { context, t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Productos', exact: true }).click()
  await boton(t, 'Escanear').click()
  await expect(boton(t, 'Etiqueta')).toBeVisible()
  await expect(boton(t, 'Mayorista')).toHaveCount(0)
  await context.setOffline(true)
  await t.reload()
  await boton(t, 'Escanear').click()
  await expect(t.getByText('Apuntá al código de barras')).toBeVisible()
  await expect(boton(t, 'Mayorista')).toHaveCount(0)
})
