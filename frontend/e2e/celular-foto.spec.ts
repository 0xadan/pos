// T-AND3-01. RF-56 RN-29 CP-114 @AND-3: la foto rápida con la cámara, con conexión y sin ella (láminas
// docs/diseno/android/04o-pantallas.html). La cámara es un video falso de Chromium; backend con POS_LLM=falso.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, bajarCajeros } from './ayudas'
import { videoDe } from './ayudas-camara'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const EAN = '7797777004319'
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

test.use({
  actionTimeout: 15_000,
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe(EAN)}`] },
})

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const r = await page.request.put('/api/ia/clave', con({ clave: 'clave-falsa-e2e-celular', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(204)
})

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E })).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const captura = async (t: Page, nombre: string) => {
  if (!process.env.CAPTURAS) return
  // La hoja entra con una animación.
  await t.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))).then(() => undefined))
  await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}

async function celular(page: Page, browser: Browser, quien: RegExp, pin: string): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 772 }, hasTouch: true, isMobile: true, permissions: ['camera'] })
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

/** El producto con el código de la cámara, sin foto. Un código no se puede volver a cargar: es el mismo en todas. */
async function yerbaSinFoto(page: Page): Promise<{ id: number; nombre: string }> {
  const hay = await page.request.get(`/api/caja/consultor/${EAN}?origen=lector`)
  if (hay.ok()) {
    const { producto } = (await hay.json()) as { producto: { producto_id: number; nombre: string } }
    expect((await page.request.delete(`/api/productos/${producto.producto_id}/foto`, con({}))).status()).toBe(204)
    return { id: producto.producto_id, nombre: producto.nombre }
  }
  const nombre = `Yerba foto ${sufijo()}`
  const [cat] = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number }>
  const alta = await page.request.post(
    '/api/productos',
    con({
      tipo: 'NORMAL', nombre, categoria_id: cat.id, precio_venta_centavos: 485_000, costo_centavos: 360_000, referencia: null, marca: null,
      proveedor_id: null, codigo_generico: null, plu: null, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const { id } = (await alta.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: EAN, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(cod.ok(), await cod.text()).toBe(true)
  return { id, nombre }
}

/** La dirección de la foto en la PC: cambia con cada foto. */
const enLaPC = async (page: Page, id: number): Promise<string | null> => ((await (await page.request.get(`/api/productos/${id}`)).json()) as { foto_url: string | null }).foto_url

async function abrirFoto(t: Page): Promise<void> {
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Productos', exact: true }).click()
  await boton(t, 'Escanear').click()
  await boton(t, 'Foto').click()
}

test('celular: RF-56 escanear, sacar la foto y quitarle el fondo; se ve en la PC', async ({ page, browser }) => {
  const { id, nombre } = await yerbaSinFoto(page)
  const { context, t } = await celular(page, browser, /Dueño/, PIN_E2E)
  await abrirFoto(t)
  await expect(t.getByText('Que entre todo el producto')).toBeVisible({ timeout: 20_000 })
  await expect(t.locator('.producto')).toHaveText(`${nombre}Sin foto`)
  await captura(t, 'foto-encuadrar')

  // «Atrás» vuelve a leer códigos, sin salir de la cámara.
  await t.goBack()
  await expect(boton(t, 'Foto')).toHaveAttribute('aria-pressed', 'true')
  await captura(t, 'foto-modos')
  await expect(boton(t, 'Sacar la foto')).toBeVisible({ timeout: 20_000 })

  // La cruz cierra la cámara, aunque se esté encuadrando.
  await boton(t, 'Cerrar la cámara').click()
  await expect(boton(t, 'Escanear')).toBeVisible()
  await boton(t, 'Escanear').click()
  await boton(t, 'Foto').click()
  await expect(boton(t, 'Sacar la foto')).toBeVisible({ timeout: 20_000 })

  await boton(t, 'Sacar la foto').click()
  const hoja = t.getByRole('dialog', { name: nombre })
  const vista = hoja.getByRole('img', { name: `Foto de ${nombre}` })
  await expect(vista).toBeVisible()
  // Cuadrada, y con algo adentro.
  expect(await vista.evaluate((i: HTMLImageElement) => i.naturalWidth === i.naturalHeight && i.naturalWidth > 150)).toBe(true)
  await captura(t, 'foto-ver')
  await hoja.getByRole('button', { name: 'Sacar otra', exact: true }).click()
  await boton(t, 'Sacar la foto').click()
  expect(await enLaPC(page, id)).toBeNull()

  await hoja.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(t.getByText('Foto guardada')).toBeVisible()
  await expect(t.getByText('1 foto', { exact: true })).toBeVisible()
  const conFondo = await enLaPC(page, id)
  expect(conFondo).not.toBeNull()

  // El mismo producto otra vez: avisa que la reemplaza. Ahora se le quita el fondo.
  await expect(t.locator('.producto')).toHaveText(`${nombre}Ya tiene foto: la nueva la reemplaza`, { timeout: 20_000 })
  await boton(t, 'Sacar la foto').click()
  await hoja.getByRole('button', { name: 'Quitar fondo', exact: true }).click()
  await expect(hoja.getByRole('img', { name: 'Sin fondo' })).toBeVisible({ timeout: 20_000 })
  await captura(t, 'foto-comparar')
  const sinFondo = await enLaPC(page, id)
  expect(sinFondo).not.toBe(conFondo)
  await hoja.getByRole('button', { name: 'Volver a la original', exact: true }).click()
  await expect(t.getByText('2 fotos', { exact: true })).toBeVisible()
  expect(await enLaPC(page, id)).not.toBe(sinFondo)

  // En la ficha del celular se ve y también se le quita.
  await t.goto(`/#/productos/${id}`)
  await expect(t.getByRole('img', { name: `Foto de ${nombre}` })).toBeVisible()
  await captura(t, 'foto-ficha')
  await boton(t, 'Quitar fondo').click()
  await expect(hoja.getByRole('img', { name: 'Sin fondo' })).toBeVisible({ timeout: 20_000 })
  await hoja.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(hoja).toHaveCount(0)
  expect(await enLaPC(page, id)).toBe(sinFondo)

  // Se corta mientras quita el fondo: la hoja lo dice, y al volver la conexión no manda la foto otra vez.
  const otra = await page.request.post(`/api/productos/${id}/foto`, { headers: { Origin: ORIGEN, 'Content-Type': 'image/png' }, data: PNG })
  expect(otra.ok(), await otra.text()).toBe(true)
  await t.goto('/#/productos')
  await expect(boton(t, 'Escanear')).toBeVisible()
  await t.goto(`/#/productos/${id}`)
  let pedidos = 0
  await context.route('**/foto/quitar-fondo', async (r) => {
    pedidos++
    await context.setOffline(true)
    await r.abort()
  })
  await boton(t, 'Quitar fondo').click()
  await expect(hoja.getByText('Se cortó la conexión. Mirá en la ficha cómo quedó.')).toBeVisible()
  await expect(t.locator('.franja')).toContainText('Sin conexión', { timeout: 30_000 })
  await expect(hoja).toBeVisible()
  await context.setOffline(false)
  await expect(t.locator('.franja')).toHaveText(/^Al día/, { timeout: 40_000 })
  await hoja.getByRole('button', { name: 'Seguir', exact: true }).click()
  await expect(hoja).toHaveCount(0)
  expect(pedidos).toBe(1)

  // Y en la pantalla de Productos de la PC.
  await page.goto('/')
  expect((await page.request.get(sinFondo!)).headers()['content-type']).toBe('image/png')
})

test('celular: RF-56 RN-29 CP-114 sin conexión la foto espera en el celular y sube sola', async ({ page, browser }) => {
  const { id, nombre } = await yerbaSinFoto(page)
  const { context, t } = await celular(page, browser, /Dueño/, PIN_E2E)
  await abrirFoto(t)
  await expect(boton(t, 'Sacar la foto')).toBeVisible({ timeout: 20_000 })
  await context.setOffline(true)
  await expect(t.locator('.franja')).toContainText('Sin conexión', { timeout: 30_000 })
  await boton(t, 'Sacar la foto').click()
  const hoja = t.getByRole('dialog', { name: nombre })
  await expect(hoja.getByText('El fondo se quita después, desde la ficha.')).toBeVisible()
  await expect(hoja.getByRole('button', { name: 'Quitar fondo' })).toHaveCount(0)
  await captura(t, 'foto-sin-red')
  await hoja.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(t.getByText('Foto anotada. Sube sola al volver la conexión')).toBeVisible()
  await expect(t.locator('.producto')).toHaveText(`${nombre}Ya le sacaste una: la nueva la reemplaza`, { timeout: 20_000 })
  expect(await enLaPC(page, id)).toBeNull()

  await context.setOffline(false)
  await expect.poll(() => enLaPC(page, id), { timeout: 40_000 }).not.toBeNull()
})

test('celular: RF-56 el Cajero no tiene el modo Foto, y en la ficha ve la foto sin poder tocarla', async ({ page, browser }) => {
  const { id, nombre } = await yerbaSinFoto(page)
  const subida = await page.request.post(`/api/productos/${id}/foto`, { headers: { Origin: ORIGEN, 'Content-Type': 'image/png' }, data: PNG })
  expect(subida.ok(), await subida.text()).toBe(true)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  expect((await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))).status()).toBe(201)
  const { t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Productos', exact: true }).click()
  await boton(t, 'Escanear').click()
  await expect(boton(t, 'Etiqueta')).toBeVisible()
  await expect(boton(t, 'Foto')).toHaveCount(0)
  await t.goto(`/#/productos/${id}`)
  await expect(t.getByRole('img', { name: `Foto de ${nombre}` })).toBeVisible()
  await expect(boton(t, 'Quitar fondo')).toHaveCount(0)
})
