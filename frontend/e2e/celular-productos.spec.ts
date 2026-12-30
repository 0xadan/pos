// T-AND1-02 tanda 2. CP-105 HU-09 CP-14 RF-15 RF-23 @AND-1: desde el celular, consultar con la cámara, cargar un producto,
// cambiar un precio e imprimir 7 etiquetas (láminas docs/diseno/android/04-pantallas.html y 04d-pantallas.html).
// La cámara es un video falso de Chromium con un EAN-13 dibujado acá; la impresora, la falsa.
import { writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, test, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
// Propio de esta spec: el backend se comparte y el de la Coca-Cola de la caja tiene otro precio.
const EAN = '7797777003213'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)

/** Video Y4M (640×480) de un EAN-13 quieto, para --use-file-for-fake-video-capture. */
function videoDe(ean: string): string {
  const L = ['0001101', '0011001', '0010011', '0111101', '0100011', '0110001', '0101111', '0111011', '0110111', '0001011']
  const paridad = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL']
  const R = L.map((s) => [...s].map((b) => (b === '1' ? '0' : '1')).join(''))
  const G = R.map((s) => [...s].reverse().join(''))
  const d = [...ean].map(Number)
  const izquierda = d.slice(1, 7).map((n, i) => (paridad[d[0]][i] === 'L' ? L[n] : G[n]))
  const barras = `101${izquierda.join('')}01010${d.slice(7).map((n) => R[n]).join('')}101`
  const [ancho, alto, modulo] = [640, 480, 4]
  const x0 = (ancho - barras.length * modulo) / 2
  const y = Buffer.alloc(ancho * alto, 235)
  for (let fila = 140; fila < 340; fila++) {
    for (let i = 0; i < barras.length * modulo; i++) if (barras[Math.floor(i / modulo)] === '1') y[fila * ancho + x0 + i] = 16
  }
  const cuadro = Buffer.concat([Buffer.from('FRAME\n'), y, Buffer.alloc((ancho * alto) / 2, 128)])
  const ruta = join(process.env.POS_E2E_TMP ?? tmpdir(), 'camara-ean.y4m')
  writeFileSync(ruta, Buffer.concat([Buffer.from(`YUV4MPEG2 W${ancho} H${alto} F10:1 Ip A1:1 C420jpeg\n`), ...Array<Buffer>(10).fill(cuadro)]))
  return ruta
}

test.use({
  actionTimeout: 15_000,
  launchOptions: {
    args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe(EAN)}`],
  },
})

const abiertos: BrowserContext[] = []

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await vaciarCola(page).catch(() => undefined)
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

async function vaciarCola(page: Page): Promise<void> {
  const ets = (await (await page.request.get('/api/etiquetas')).json()) as Array<{ id: number }>
  for (const e of ets) await page.request.post(`/api/etiquetas/${e.id}/descartar`, con({}))
}

/** Celular vinculado con un Cajero adentro. Junta los errores de consola y los pedidos a otro origen. */
async function celularDeCajero(page: Page, browser: import('@playwright/test').Browser) {
  await bajarCajeros(page)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const alta = await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, permissions: ['camera'] })
  abiertos.push(context)
  const t = await context.newPage()
  const errores: string[] = []
  const afuera: string[] = []
  t.on('console', (m) => {
    // El 401 de antes de vincular es esperado.
    if (m.type() === 'error' && !/status of 401 /.test(m.text())) errores.push(m.text())
  })
  t.on('pageerror', (e) => errores.push(`excepción: ${e.message}`))
  t.on('request', (r) => {
    if (!r.url().startsWith(REMOTO) && !r.url().startsWith('data:')) afuera.push(r.url())
  })
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await t.getByRole('button', { name: 'Vincular', exact: true }).click()
  await t.getByRole('button', { name: 'Seguir sin instalar' }).click()
  await t.getByRole('radio', { name: new RegExp(`^${cajero}\\b`) }).click()
  await t.getByLabel(/^PIN de /).fill(PIN_CAJERO)
  await t.keyboard.press('Enter')
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toBeVisible()
  const sinErrores = () => {
    expect(errores, 'consola (CSP incluida)').toEqual([])
    expect(afuera, 'nada sale a internet').toEqual([])
  }
  return { t, sinErrores }
}

const irA = (t: Page, seccion: string) => t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: seccion, exact: true }).click()
const sinCostos = (t: Page) => expect(t.getByText(/costo|gana/i)).toHaveCount(0)

/** El producto del video, con su precio de partida (el backend se comparte entre specs: puede existir de antes). */
async function productoDelVideo(page: Page): Promise<{ id: number; nombre: string }> {
  const s = await page.request.get(`/api/caja/consultor/${EAN}`)
  if (!s.ok()) await asegurarProducto(page, { nombre: 'Gaseosa de la cámara', precioCentavos: 365_000, codigos: [{ codigo: EAN }] })
  const prods = (await (await page.request.get('/api/productos?tipo=NORMAL')).json()) as Array<{ id: number; nombre: string }>
  for (const p of prods) {
    const cods = (await (await page.request.get(`/api/productos/${p.id}/codigos`)).json()) as Array<{ codigo: string }>
    if (cods.some((c) => c.codigo === EAN)) return p
  }
  throw new Error(`ningún producto tiene el código ${EAN}`)
}

test('celular: CP-105 consultar con la cámara, sin costos ni errores de CSP', async ({ page, browser }) => {
  await abrirEmparejada(page)
  const producto = await productoDelVideo(page)
  const { t, sinErrores } = await celularDeCajero(page, browser)
  await t.getByRole('button', { name: 'Escanear', exact: true }).click()
  const hoja = t.getByRole('dialog')
  await expect(hoja).toContainText(producto.nombre)
  await expect(hoja).toContainText(/\$\d/)
  await sinCostos(t)
  sinErrores()
})

test('celular: HU-09 cargar un producto y cambiar su precio, con la etiqueta saliendo en la caja', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await vaciarCola(page)
  const { t, sinErrores } = await celularDeCajero(page, browser)
  const nombre = `Alta celular ${sufijo()}`
  await irA(t, 'Productos')
  await t.getByRole('button', { name: 'Producto nuevo' }).click()
  await t.getByLabel('Nombre', { exact: true }).fill(nombre)
  await t.getByLabel('Precio de venta').fill('2350')
  const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
  const categorias = (await (await page.request.get('/api/categorias')).json()) as Array<{ nombre: string; rubro_id: number }>
  const general = categorias.find((c) => c.nombre === 'General')!
  await t.getByRole('button', { name: rubros.find((r) => r.id === general.rubro_id)!.nombre, exact: true }).click()
  const chip = t.getByRole('group', { name: 'Categoría' }).getByRole('button', { name: general.nombre, exact: true })
  if ((await chip.getAttribute('aria-pressed')) !== 'true') await chip.click()
  await t.getByRole('button', { name: 'Guardar producto' }).click()

  await irA(t, 'Productos')
  await t.getByLabel('Buscar por nombre o código').fill(nombre)
  await t.getByRole('button', { name: new RegExp(nombre) }).click()
  await expect(t.getByRole('main')).toContainText('$2.350,00')
  await sinCostos(t)
  await t.getByRole('button', { name: 'Cambiar precio' }).click()
  await t.getByRole('dialog').getByLabel('Precio nuevo').fill('2500')
  await t.getByRole('dialog').getByRole('button', { name: /^Guardar/ }).click()
  await expect(t.getByRole('main')).toContainText('$2.500,00')
  await sinCostos(t)

  const prods = (await (await page.request.get('/api/productos?tipo=NORMAL')).json()) as Array<{ nombre: string; precio_venta_centavos: number }>
  expect(prods.filter((p) => p.nombre === nombre).map((p) => p.precio_venta_centavos)).toEqual([250_000])
  sinErrores()
})

test('celular: HU-09 «Imprimir 7 etiquetas» manda las siete', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await vaciarCola(page)
  for (let i = 1; i <= 7; i++) {
    const id = await asegurarProducto(page, { nombre: `Góndola celular ${i}`, precioCentavos: 100_000 })
    expect((await page.request.post('/api/etiquetas', con({ producto_id: id }))).status()).toBe(201)
  }
  const { t, sinErrores } = await celularDeCajero(page, browser)
  await irA(t, 'Imprimir')
  await t.getByRole('button', { name: 'Imprimir 7 etiquetas' }).click()
  await expect.poll(async () => ((await (await page.request.get('/api/etiquetas')).json()) as unknown[]).length).toBe(0)
  sinErrores()
})
