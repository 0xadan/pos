// T-AND3-04. RF-96 RF-15 RN-29 @AND-3: control de góndola con la cámara, desde la lista y sin conexión (láminas
// docs/diseno/android/04b-pantallas.html y 04r-pantallas.html). Cámara e impresora falsas.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros, descartarEtiquetasPendientesDe } from './ayudas'
import { videoDe } from './ayudas-camara'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const EAN = '7797777004425'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

test.use({
  actionTimeout: 15_000,
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe(EAN)}`] },
})

test.afterEach(async ({ page }) => {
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

/** El producto que ve la cámara. Un código no se puede volver a cargar: es el mismo en todas. */
async function conCodigo(page: Page): Promise<{ id: number; nombre: string }> {
  const hay = await page.request.get(`/api/caja/consultor/${EAN}?origen=lector`)
  if (hay.ok()) {
    const { producto } = (await hay.json()) as { producto: { producto_id: number; nombre: string } }
    return { id: producto.producto_id, nombre: producto.nombre }
  }
  // Con «AA» queda entre los primeros de la lista.
  const nombre = `AA Yerba control ${sufijo()}`
  const id = await asegurarProducto(page, { nombre, precioCentavos: 485_000 })
  const cod = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: EAN, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(cod.ok(), await cod.text()).toBe(true)
  return { id, nombre }
}

const etiquetas = async (page: Page, id: number, estado: string): Promise<number> =>
  ((await (await page.request.get(`/api/etiquetas?estado=${estado}`)).json()) as Array<{ producto_id: number }>).filter((e) => e.producto_id === id).length
/** Lo que subió el celular, según contestó la PC. */
const controles = (t: Page) => {
  const vistos: Array<{ tipo: string; producto_id: number; coincide?: boolean; precio_centavos?: number; estado: string }> = []
  t.on('response', (r) => {
    if (!r.url().endsWith('/api/celular/anotaciones')) return
    void r.json().then((j: { resultados: Array<{ estado: string }> }) => {
      const { anotaciones } = r.request().postDataJSON() as { anotaciones: typeof vistos }
      anotaciones.forEach((a, i) => vistos.push({ ...a, estado: j.resultados[i].estado }))
    }, () => undefined)
  })
  return vistos
}

test('celular: RF-96 leer, «No, imprimir» manda la etiqueta y queda anotado cuándo se controló', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const yerba = await conCodigo(page)
  const n = sufijo()
  const otro = `AA Arroz control ${n}`
  const idOtro = await asegurarProducto(page, { nombre: otro, precioCentavos: 189_000 })
  await descartarEtiquetasPendientesDe(page, yerba.nombre)
  await descartarEtiquetasPendientesDe(page, otro)
  const impresas = await etiquetas(page, yerba.id, 'IMPRESA')
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  expect((await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))).status()).toBe(201)
  const { context, t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)
  const subidos = controles(t)

  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Imprimir', exact: true }).click()
  await captura(t, '1-imprimir')
  await t.getByRole('link', { name: 'Control de góndola' }).click()
  await expect(titulo(t, 'Control de góndola')).toBeVisible()
  await expect(t.getByRole('button', { name: otro })).toContainText('Nunca se miró')
  // Tocar el rubro que ya está elegido no cambia nada.
  await boton(t, 'Todos').click()
  await expect(t.getByRole('button', { name: otro })).toBeVisible()
  await captura(t, '2-lista')

  // Desde la lista, sin cámara.
  await t.getByRole('button', { name: otro }).click()
  const hojaOtro = t.getByRole('dialog', { name: otro })
  await expect(hojaOtro.locator('.placa strong')).toHaveText('$1.890,00')
  await captura(t, '3-lista-pregunta')
  await hojaOtro.getByRole('button', { name: 'Sí, está bien' }).click()
  await expect(t.getByText('Anotado', { exact: true })).toBeVisible()
  await expect(t.getByRole('button', { name: otro })).toHaveCount(0)

  // Con la cámara.
  await boton(t, 'Escanear').click()
  await expect(boton(t, 'Control')).toHaveAttribute('aria-pressed', 'true')
  await expect(boton(t, 'Control')).toBeInViewport({ ratio: 1 })
  const hoja = t.getByRole('dialog', { name: yerba.nombre })
  await expect(hoja).toBeVisible({ timeout: 20_000 })
  await expect(hoja.locator('.placa strong')).toHaveText('$4.850,00')
  await expect(t.getByText('1 controlado', { exact: true })).toBeVisible()
  await captura(t, '4-pregunta')
  // Mientras imprime no se cierra ni se contesta de nuevo.
  let soltar = () => {}
  const frenada = new Promise<void>((r) => (soltar = r))
  await context.route('**/api/etiquetas', async (ruta) => {
    await frenada
    await ruta.continue()
  })
  await hoja.getByRole('button', { name: 'No, imprimir' }).click()
  await expect(hoja.getByRole('button', { name: 'Sí, está bien' })).toBeDisabled()
  await hoja.getByRole('button', { name: 'Cerrar y seguir escaneando' }).click()
  await expect(hoja).toBeVisible()
  soltar()
  await expect(t.getByText('Etiqueta impresa', { exact: true })).toBeVisible()
  await expect(t.getByText('2 controlados · 1 mal')).toBeVisible()
  await captura(t, '5-impresa')
  expect(await etiquetas(page, yerba.id, 'IMPRESA')).toBe(impresas + 1)
  expect(await etiquetas(page, yerba.id, 'PENDIENTE')).toBe(0)
  await expect.poll(() => subidos).toEqual([
    expect.objectContaining({ tipo: 'CONTROL', producto_id: idOtro, coincide: true, precio_centavos: 189_000, estado: 'APLICADA' }),
    expect.objectContaining({ tipo: 'CONTROL', producto_id: yerba.id, coincide: false, precio_centavos: 485_000, estado: 'APLICADA' }),
  ])
  // El mismo código sigue delante de la cámara: no pregunta otra vez.
  await t.waitForTimeout(3000)
  await expect(hoja).toHaveCount(0)

  // Quedó cuándo: con la app abierta de nuevo ya no es de los que nunca se miraron.
  await t.goto('/#/imprimir/control')
  await t.reload()
  await expect(titulo(t, 'Control de góndola')).toBeVisible()
  const { productos } = (await (await t.request.get('/api/celular/control-gondola')).json()) as { productos: Array<{ producto_id: number; controlado_en: string | null }> }
  expect(productos.filter((p) => [yerba.id, idOtro].includes(p.producto_id) && p.controlado_en === null)).toEqual([])

  // Sin conexión: se anota, la etiqueta queda pedida y todo sube una vez.
  await context.setOffline(true)
  await expect(t.locator('.franja')).toHaveText(/^Sin conexión/)
  await captura(t, '6-lista-sin-red')
  await boton(t, 'Escanear').click()
  await expect(hoja).toBeVisible({ timeout: 20_000 })
  await expect(hoja).toContainText('Precio de la copia de hoy')
  await captura(t, '7-pregunta-sin-red')
  subidos.length = 0
  await hoja.getByRole('button', { name: 'No, pedir etiqueta' }).click()
  await expect(t.getByText('Etiqueta pedida. Sube sola al volver la conexión')).toBeVisible()
  await expect(t.locator('.franja')).toHaveText(/ · 2 por subir$/)
  await context.setOffline(false)
  await expect.poll(() => subidos.map((x) => [x.tipo, x.estado]), { timeout: 30_000 }).toEqual([['CONTROL', 'APLICADA'], ['ETIQUETA', 'APLICADA']])
  expect(await etiquetas(page, yerba.id, 'PENDIENTE')).toBe(1)
  await descartarEtiquetasPendientesDe(page, yerba.nombre)
})

test('celular: RF-96 RF-99 el Dueño tiene los cinco modos y el Encargado, en la vista simple, uno solo', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const yerba = await conCodigo(page)
  const dueno = (await celular(page, browser, /Dueño/, PIN_E2E)).t
  await dueno.goto('/#/escanear/control')
  await expect(dueno.locator('.visor .modos .chip')).toHaveText(['Consultar', 'Etiqueta', 'Mayorista', 'Foto', 'Control'])
  await expect(boton(dueno, 'Control')).toBeInViewport({ ratio: 1 })
  const hoja = (t: Page) => t.getByRole('dialog', { name: yerba.nombre })
  await expect(hoja(dueno)).toBeVisible({ timeout: 20_000 })
  await hoja(dueno).getByRole('button', { name: 'Sí, está bien' }).click()
  await expect(dueno.getByText('1 controlado', { exact: true })).toBeVisible()
  await captura(dueno, '8-cinco-modos')
  await dueno.context().close()

  const nombre = 'Encargado' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const alta = await page.request.post('/api/usuarios', con({ nombre, rol: 'ENCARGADO', pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { t } = await celular(page, browser, new RegExp(nombre), PIN_CAJERO)
  await boton(t, 'Etiquetas').click()
  await t.getByRole('link', { name: 'Control de góndola' }).click()
  await expect(titulo(t, 'Control de góndola')).toBeVisible()
  await expect(boton(t, 'Inicio')).toBeVisible()
  await captura(t, '9-simple-lista')
  await boton(t, 'Escanear').click()
  await expect(hoja(t)).toBeVisible({ timeout: 20_000 })
  await expect(t.locator('.visor .modos')).toHaveCount(0)
  await captura(t, '10-simple-camara')
})
