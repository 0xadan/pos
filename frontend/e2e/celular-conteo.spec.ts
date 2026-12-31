// T-AND3-05. RF-97 CP-116 RN-21 @AND-3: contar stock con la cámara y por nombre, retomar, aplicar con el PIN y descartar
// (láminas docs/diseno/android/04b-pantallas.html y 04s-pantallas.html). Cámara falsa.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'
import { guardarFlagsMedios } from './ayudas-medios'
import { videoDe } from './ayudas-camara'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const EAN = '7797777004432'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

test.use({
  actionTimeout: 15_000,
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe(EAN)}`] },
})

let prendido: boolean | null = null
test.afterEach(async ({ page }) => {
  // Las specs comparten el backend: ni un conteo abierto ni el control de stock prendido.
  if (abiertos.length > 0) await cerrarConteo(abiertos.at(-1)!).catch(() => undefined)
  if (prendido !== null) await guardarFlagsMedios(page, { stock_control_global: prendido }).catch(() => undefined)
  prendido = null
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  const u = await page.request.get('/api/usuarios?incluir_bajas=1').catch(() => undefined)
  if (u?.ok()) {
    const { usuarios } = (await u.json()) as { usuarios: Array<{ id: number; rol: string; activo: boolean }> }
    for (const e of usuarios.filter((x) => x.rol === 'ENCARGADO' && x.activo)) await page.request.post(`/api/usuarios/${e.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarCajeros(page).catch(() => undefined)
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

async function cerrarConteo(c: BrowserContext): Promise<void> {
  const r = await c.request.get(`${REMOTO}/api/celular/conteo`)
  if (!r.ok()) return
  const { conteo } = (await r.json()) as { conteo: { id: number; hasta: number } | null }
  if (conteo) await c.request.post(`${REMOTO}/api/celular/conteo/${conteo.id}/descartar`, { headers: { Origin: REMOTO }, data: { hasta: conteo.hasta } })
}

const producto = async (page: Page, id: number) => (await (await page.request.get(`/api/productos/${id}`)).json()) as Record<string, unknown> & { stock_milesimas: number | null }
const stock = async (page: Page, id: number) => (await producto(page, id)).stock_milesimas

/** Lo marca para controlar stock y lo deja en tanto, con un ajuste a mano. */
async function dejarEn(page: Page, id: number, milesimas: number): Promise<void> {
  const p = await producto(page, id)
  if (p.controla_stock_efectivo !== true) {
    const campos = ['referencia', 'nombre', 'marca', 'categoria_id', 'proveedor_id', 'tipo', 'codigo_generico', 'plu', 'costo_centavos', 'precio_venta_centavos', 'precio_kg_centavos', 'margen_estimado_pb']
    const r = await page.request.put(`/api/productos/${id}`, con({ ...Object.fromEntries(campos.map((c) => [c, p[c] ?? null])), controla_stock: true }))
    expect(r.ok(), await r.text()).toBe(true)
  }
  const antes = (await stock(page, id)) ?? 0
  if (antes === milesimas) return
  const r = await page.request.post(`/api/productos/${id}/stock/ajuste`, con({ clave_solicitud: crypto.randomUUID(), stock_anterior_milesimas: antes, stock_nuevo_milesimas: milesimas, motivo: 'Conteo' }))
  expect(r.status(), await r.text()).toBe(201)
}

async function preparar(page: Page): Promise<{ yerba: { id: number; nombre: string }; sal: { id: number; nombre: string }; cajero: string }> {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { valores: Record<string, unknown> } }
  prendido = flags.valores.stock_control_global === true
  await guardarFlagsMedios(page, { stock_control_global: true })
  const n = sufijo()
  const sal = { nombre: `Sal conteo ${n}`, id: 0 }
  sal.id = await asegurarProducto(page, { nombre: sal.nombre, precioCentavos: 90_000 })
  const hay = await page.request.get(`/api/caja/consultor/${EAN}?origen=lector`)
  const yerba = { nombre: `Yerba conteo ${n}`, id: 0 }
  if (hay.ok()) {
    const { producto: p } = (await hay.json()) as { producto: { producto_id: number; nombre: string } }
    yerba.id = p.producto_id
    yerba.nombre = p.nombre
  } else {
    yerba.id = await asegurarProducto(page, { nombre: yerba.nombre, precioCentavos: 485_000 })
    const cod = await page.request.post(`/api/productos/${yerba.id}/codigos`, con({ codigo: EAN, unidades_por_pack: 1, precio_pack_centavos: null }))
    expect(cod.ok(), await cod.text()).toBe(true)
  }
  await dejarEn(page, yerba.id, 14_000)
  await dejarEn(page, sal.id, 6000)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  expect((await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))).status()).toBe(201)
  return { yerba, sal, cajero }
}

const renglon = (t: Page, nombre: string) => t.locator('.renglon.de-conteo').filter({ hasText: nombre })

test('celular: CP-116 un cajero cuenta con la cámara y el stock cambia recién al aplicar con el PIN del Dueño', async ({ page, browser }) => {
  const { yerba, sal, cajero } = await preparar(page)
  const { context, t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)

  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Más', exact: true }).click()
  await t.getByRole('link', { name: 'Contar stock' }).click()
  await expect(titulo(t, 'Contar stock')).toBeVisible()
  await expect(t.getByText('Todavía no contaste nada')).toBeVisible()
  await captura(t, '1-vacio')

  // Con la cámara: dos lecturas del mismo producto, en dos lugares.
  await boton(t, 'Escanear').click()
  const hoja = t.getByRole('dialog', { name: yerba.nombre })
  await expect(hoja).toBeVisible({ timeout: 20_000 })
  await expect(hoja).toContainText('El sistema dice 14.')
  await hoja.getByLabel('¿Cuántas unidades hay?').fill('1,5')
  await expect(hoja.getByRole('button', { name: 'Guardar' })).toBeDisabled()
  await hoja.getByLabel('¿Cuántas unidades hay?').fill('10')
  await captura(t, '2-hoja')
  await hoja.getByRole('button', { name: 'Guardar' }).click()
  await expect(t.getByText(`${yerba.nombre} · 10`)).toBeVisible()
  await expect(hoja).toHaveCount(0)
  await t.goBack()
  await expect(renglon(t, yerba.nombre)).toContainText('Faltan 4')
  await renglon(t, yerba.nombre).getByRole('button', { name: yerba.nombre }).first().click()
  await expect(hoja).toContainText('Ya contaste 10.')
  await captura(t, '3-ya-contado')
  await hoja.getByLabel('¿Cuántas unidades hay?').fill('3')
  await hoja.getByRole('button', { name: 'Sumar' }).click()
  await expect(renglon(t, yerba.nombre)).toContainText('Falta 1')
  await boton(t, `Uno más de ${yerba.nombre}`).click()
  await expect(renglon(t, yerba.nombre).locator('.sello')).toHaveCount(0)

  // Por nombre.
  await boton(t, 'Buscar un producto').click()
  await t.getByLabel('Buscar por nombre o código').fill(sal.nombre)
  await t.getByRole('button', { name: sal.nombre }).click()
  const hojaSal = t.getByRole('dialog', { name: sal.nombre })
  await hojaSal.getByLabel('¿Cuántas unidades hay?').fill('4')
  await t.keyboard.press('Enter')
  await expect(renglon(t, sal.nombre)).toContainText('Faltan 2')
  await expect(t.getByText('2 contados')).toBeVisible()
  await captura(t, '4-lista')
  expect([await stock(page, yerba.id), await stock(page, sal.id)]).toEqual([14_000, 6000])

  // Se cierra la app y se retoma.
  await t.goto('/#/mas')
  await expect(t.getByRole('link', { name: 'Contar stock' })).toContainText('2 sin aplicar')
  await captura(t, '5-mas')
  await t.getByRole('link', { name: 'Contar stock' }).click()
  await expect(renglon(t, sal.nombre)).toContainText('Faltan 2')

  // Sin conexión queda a la vista, pero no se toca.
  await context.setOffline(true)
  await expect(t.locator('.franja')).toHaveText(/^Sin conexión/)
  await expect(boton(t, 'Aplicar el conteo')).toBeDisabled()
  await expect(renglon(t, sal.nombre)).toBeVisible()
  await captura(t, '6-sin-red')
  await context.setOffline(false)
  await expect(boton(t, 'Aplicar el conteo')).toBeEnabled({ timeout: 30_000 })

  // Aplicar: con otro PIN no; con el del Dueño, sí.
  await boton(t, 'Aplicar el conteo').click()
  const pin = t.getByRole('dialog', { name: 'Aplicar el conteo' })
  await expect(pin).toContainText('Se corrige el stock de 1 producto.')
  await captura(t, '7-pin')
  await pin.getByLabel('PIN del Dueño').fill('000000')
  await pin.getByRole('button', { name: 'Aplicar' }).click()
  await expect(pin.getByRole('alert')).toContainText(/^Ese PIN no es\. Quedan? /)
  expect(await stock(page, sal.id)).toBe(6000)
  await pin.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await pin.getByRole('button', { name: 'Aplicar' }).click()
  await expect(t.getByText('Conteo aplicado · 1 producto corregido')).toBeVisible()
  await expect(t.getByText('Último conteo: hoy')).toBeVisible()
  await captura(t, '8-aplicado')
  expect([await stock(page, yerba.id), await stock(page, sal.id)]).toEqual([14_000, 4000])
})

test('celular: RF-97 el Dueño no repite el PIN; lo corregido a mano se cuenta de nuevo; descartar no cambia nada', async ({ page, browser }) => {
  const { yerba, sal } = await preparar(page)
  const { t } = await celular(page, browser, /Dueño/, PIN_E2E)
  const contar = async (nombre: string, cuantos: string) => {
    await boton(t, 'Buscar un producto').click()
    await t.getByLabel('Buscar por nombre o código').fill(nombre)
    await t.getByRole('button', { name: nombre }).click()
    await t.getByRole('dialog', { name: nombre }).getByLabel('¿Cuántas unidades hay?').fill(cuantos)
    await t.keyboard.press('Enter')
    await expect(renglon(t, nombre)).toBeVisible()
  }
  await t.goto('/#/mas/conteo')
  await expect(t.getByText('Todavía no contaste nada')).toBeVisible()
  await contar(sal.nombre, '5')
  await contar(yerba.nombre, '20')

  // En la PC le corrigen el stock a la sal.
  await dejarEn(page, sal.id, 5000)
  await t.goto('/#/mas')
  await t.getByRole('link', { name: 'Contar stock' }).click()
  await expect(renglon(t, sal.nombre)).toContainText('Contalo de nuevo')
  await expect(boton(t, 'Aplicar el conteo')).toBeDisabled()
  await captura(t, '9-de-nuevo')
  await renglon(t, sal.nombre).getByRole('button', { name: sal.nombre }).click()
  await t.getByRole('dialog', { name: sal.nombre }).getByRole('button', { name: 'Sacar del conteo' }).click()
  await expect(renglon(t, sal.nombre)).toHaveCount(0)

  await boton(t, 'Descartar el conteo').click()
  const descartar = t.getByRole('dialog', { name: '¿Descartar el conteo?' })
  await captura(t, '10-descartar')
  await descartar.getByRole('button', { name: 'Descartar' }).click()
  await expect(t.getByText('Todavía no contaste nada')).toBeVisible()
  expect([await stock(page, yerba.id), await stock(page, sal.id)]).toEqual([14_000, 5000])

  await contar(sal.nombre, '9')
  await boton(t, 'Aplicar el conteo').click()
  const hoja = t.getByRole('dialog', { name: 'Aplicar el conteo' })
  await expect(hoja.getByLabel('PIN del Dueño')).toHaveCount(0)
  await hoja.getByRole('button', { name: 'Aplicar' }).click()
  await expect(t.getByText('Conteo aplicado · 1 producto corregido')).toBeVisible()
  expect(await stock(page, sal.id)).toBe(9000)
})

test('celular: RF-97 si «Sumar» entró y se perdió la respuesta, repetirlo no suma dos veces; lo que aplicó otro se relee', async ({ page, browser }) => {
  const { sal, cajero } = await preparar(page)
  const { context, t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)
  const api = async (ruta: string, data: object) => {
    const r = await context.request.post(`${REMOTO}/api/celular/conteo/${ruta}`, { headers: { Origin: REMOTO }, data })
    expect(r.ok(), await r.text()).toBe(true)
  }
  await api('renglones', { clave_solicitud: crypto.randomUUID(), conteo_id: 0, producto_id: sal.id, modo: 'CONTAR', cantidad_milesimas: 10_000 })
  await t.goto('/#/mas/conteo')
  await renglon(t, sal.nombre).getByRole('button', { name: sal.nombre }).first().click()
  const hoja = t.getByRole('dialog', { name: sal.nombre })
  await hoja.getByLabel('¿Cuántas unidades hay?').fill('3')
  let cortar = true
  await t.route('**/api/celular/conteo/renglones', async (r) => {
    if (!cortar) return r.continue()
    cortar = false
    await r.fetch()
    await r.abort()
  })
  await hoja.getByRole('button', { name: 'Sumar' }).click()
  await expect(hoja.getByRole('alert')).toBeVisible()
  // Vuelve a la app: se relee el conteo con la hoja abierta.
  const releido = t.waitForResponse((r) => r.url().endsWith('/api/celular/conteo'))
  await t.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  await releido
  await hoja.getByRole('button', { name: 'Sumar' }).click()
  await expect(hoja).toHaveCount(0)
  await expect(renglon(t, sal.nombre).locator('.contador b')).toHaveText('13')

  // Otro celular lo descarta mientras acá se carga un producto.
  await renglon(t, sal.nombre).getByRole('button', { name: sal.nombre }).first().click()
  await cerrarConteo(context)
  await hoja.getByLabel('¿Cuántas unidades hay?').fill('4')
  await hoja.getByRole('button', { name: 'Contar de nuevo' }).click()
  await expect(hoja.getByRole('alert')).toBeVisible()
  await hoja.getByRole('button', { name: 'Guardar' }).click()
  await expect(renglon(t, sal.nombre).locator('.contador b')).toHaveText('4')
  await expect(t.getByText('1 contado')).toBeVisible()
})
