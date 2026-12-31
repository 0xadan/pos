// T-AND3-02. RF-57 RF-73 HU-11 CP-27 @AND-3: publicar ofertas con Compartir (láminas docs/diseno/android/04b y 04p).
// Chromium de prueba no tiene menú Compartir: se pone uno falso que anota lo que recibe. Backend con POS_LLM=falso.
import { readFileSync } from 'node:fs'
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, bajarCajeros } from './ayudas'
import { videoDe } from './ayudas-camara'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []
const ofertas: number[] = []

test.use({
  actionTimeout: 15_000,
  launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-video-capture=${videoDe('7797777004326')}`] },
})

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const r = await page.request.put('/api/ia/clave', con({ clave: 'clave-falsa-e2e-celular', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(204)
})

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  for (const id of ofertas.splice(0)) await page.request.post(`/api/ofertas/${id}/finalizar`, con({})).catch(() => undefined)
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E })).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const captura = async (t: Page, nombre: string) => {
  if (!process.env.CAPTURAS) return
  await t.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))).then(() => undefined))
  await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}

interface Mandado {
  nombre: string
  tipo: string
  ancho: number
  alto: number
  texto: string
}

/** El celular del Dueño. `menu`: con menú Compartir, que anota en `window.mandados`; `window.cerrarMenu` lo cancela. */
async function celular(page: Page, browser: Browser, menu: boolean): Promise<Page> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 772 }, hasTouch: true, isMobile: true, permissions: ['camera', 'clipboard-read', 'clipboard-write'] })
  abiertos.push(context)
  if (menu)
    await context.addInitScript(() => {
      const w = window as unknown as { mandados: unknown[]; cerrarMenu: boolean }
      w.mandados = []
      Object.assign(navigator, {
        canShare: (d: ShareData) => (d.files ?? []).every((f) => f.type === 'image/png'),
        share: async (d: ShareData) => {
          // Como el de verdad: sin un toque no abre.
          if (!navigator.userActivation.isActive) throw new DOMException('', 'NotAllowedError')
          if (w.cerrarMenu) throw new DOMException('', 'AbortError')
          const f = d.files![0]
          const b = await createImageBitmap(f)
          w.mandados.push({ nombre: f.name, tipo: f.type, ancho: b.width, alto: b.height, texto: d.text ?? '' })
        },
      })
    })
  const t = await context.newPage()
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await t.getByRole('radio').filter({ hasText: /Dueño/ }).first().click()
  await t.getByLabel(/^PIN de /).fill(PIN_E2E)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return t
}

const mandados = (t: Page) => t.evaluate(() => (window as unknown as { mandados: unknown[] }).mandados) as Promise<Mandado[]>

/** Los botones de abajo y lo de la pantalla respetan el margen de 16 en un teléfono de 360. */
const entra = async (t: Page): Promise<void> =>
  expect(await t.evaluate(() => [...document.querySelectorAll('main > *, .pie-fijo-app > *')].filter((n) => !n.classList.contains('fuera-de-pantalla') && n.getBoundingClientRect().right > innerWidth - (n.matches(".pie-fijo-app > *") ? 15 : 3)).map((n) => n.textContent))).toEqual([])

/** Un producto y su oferta vigente «2 por $3.500». */
async function oferta(page: Page, conFoto: boolean): Promise<{ id: number; producto: number; nombre: string; titulo: string }> {
  const nombre = `Yogur Tregar ${sufijo()}`
  const [cat] = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number }>
  const alta = await page.request.post(
    '/api/productos',
    con({
      tipo: 'NORMAL', nombre, categoria_id: cat.id, precio_venta_centavos: 190_000, costo_centavos: 110_000, referencia: null, marca: null,
      proveedor_id: null, codigo_generico: null, plu: null, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const { id: producto } = (await alta.json()) as { id: number }
  if (conFoto) {
    const f = await page.request.post(`/api/productos/${producto}/foto`, { headers: { Origin: ORIGEN, 'Content-Type': 'image/png' }, data: PNG })
    expect(f.ok(), await f.text()).toBe(true)
  }
  const tit = `2 ${nombre} a $3.500`
  const r = await page.request.post(
    '/api/ofertas',
    con({
      titulo: tit, tipo: 'CANTIDAD', estado: 'ACTIVA', precio_centavos: 350_000, cantidad_minima: 2, items: [{ producto_id: producto, cantidad_milesimas: 1000, rol: 'ITEM' }],
      vigencia_desde: new Date(Date.now() - 86_400_000).toISOString(), vigencia_hasta: new Date(Date.now() + 3 * 86_400_000).toISOString(),
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = ((await r.json()) as { oferta: { id: number } }).oferta
  ofertas.push(id)
  return { id, producto, nombre, titulo: tit }
}

const publicadaEn = async (page: Page, id: number): Promise<string | null> =>
  ((await (await page.request.get(`/api/ofertas/${id}/publicacion`)).json()) as { publicada_en: string | null }).publicada_en

async function aCarteles(t: Page): Promise<void> {
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Imprimir', exact: true }).click()
  await t.getByRole('button', { name: /^Carteles de oferta/ }).click()
}

test('celular: HU-11 CP-27 publicar una oferta con Compartir, con su texto de la IA', async ({ page, browser }) => {
  const o = await oferta(page, true)
  const t = await celular(page, browser, true)
  await aCarteles(t)
  await expect(boton(t, 'Publicar')).toBeDisabled()
  await t.getByRole('checkbox').filter({ hasText: o.titulo }).click()
  await entra(t)
  await captura(t, 'publicar-lista')
  await boton(t, 'Publicar').click()
  await expect(titulo(t, 'Publicar oferta')).toBeVisible()
  const compartir = boton(t, 'Compartir')
  await expect(compartir).toBeEnabled()
  const texto = t.getByLabel('Texto para acompañar')
  await expect(texto).toHaveValue(new RegExp(o.nombre))
  await expect(texto).toHaveValue(/\$3\.500/)
  await expect(t.getByText('no tiene foto')).toHaveCount(0)
  await expect(t.getByText('Diseño 1 de 4', { exact: true })).toBeVisible()
  await captura(t, 'publicar-azul')

  await entra(t)

  // El texto de la IA se puede deshacer; se vuelve a pedir y queda.
  const original = await texto.inputValue()
  await t.getByRole('button', { name: /^Proponer otro texto con IA · quedan? \d+ hoy$/ }).click()
  await expect(t.getByText('Texto cambiado')).toBeVisible()
  const deIA = await texto.inputValue()
  expect(deIA).not.toBe(original)
  await captura(t, 'publicar-ia')
  await boton(t, 'Deshacer').click()
  await expect(texto).toHaveValue(original)
  await texto.fill('¡Dos yogures por $3.500!')

  // Cerrar el menú no pregunta nada.
  await t.evaluate(() => void ((window as unknown as { cerrarMenu: boolean }).cerrarMenu = true))
  await compartir.click()
  await expect(compartir).toBeEnabled()
  await expect(t.getByRole('dialog')).toHaveCount(0)
  await t.evaluate(() => void ((window as unknown as { cerrarMenu: boolean }).cerrarMenu = false))

  // Los cuatro diseños, cada uno con su medida.
  for (const [rotulo, alto] of [['Diseño 1 de 4', 1350], ['Diseño 2 de 4', 1350], ['Diseño 3 de 4', 1080], ['Diseño 4 de 4 · para Estados', 1920]] as const) {
    await expect(t.getByText(rotulo, { exact: true })).toBeVisible()
    await expect(compartir).toBeEnabled()
    await captura(t, `publicar-${rotulo.slice(7, 8)}`)
    await compartir.click()
    await expect(t.getByRole('dialog', { name: '¿La publicaste?' })).toBeVisible()
    const ultimo = (await mandados(t)).at(-1)!
    expect(ultimo).toMatchObject({ tipo: 'image/png', ancho: 1080, alto, texto: '¡Dos yogures por $3.500!' })
    await captura(t, 'publicar-pregunta')
    await boton(t, 'Todavía no').click()
    await expect(t.getByRole('dialog')).toHaveCount(0)
    await boton(t, 'Diseño siguiente').click()
  }
  expect(await publicadaEn(page, o.id)).toBeNull()

  await expect(compartir).toBeEnabled()
  await compartir.click()
  await boton(t, 'Sí').click()
  await expect(t.getByText('Anotada como publicada', { exact: true })).toBeVisible()
  await expect(titulo(t, 'Imprimir')).toBeVisible()
  expect(await publicadaEn(page, o.id)).not.toBeNull()

  // Si después cambia la oferta, el texto que nadie tocó sale con el precio nuevo.
  const abrir = async () => {
    await t.getByRole('checkbox').filter({ hasText: o.titulo }).click()
    await boton(t, 'Publicar').click()
    await expect(t.getByText(/^Diseño 1 de 4 · Publicada el /)).toBeVisible()
  }
  await abrir()
  await expect(texto).toHaveValue(original)
  await boton(t, 'Volver').click()
  await expect(titulo(t, 'Imprimir')).toBeVisible()
  const ver = (await (await page.request.get(`/api/ofertas/${o.id}`)).json()) as Record<string, unknown>
  const cambio = await page.request.put(`/api/ofertas/${o.id}`, con({
    titulo: o.titulo, tipo: 'CANTIDAD', precio_centavos: 330_000, cantidad_minima: 2, items: [{ producto_id: o.producto, cantidad_milesimas: 1000, rol: 'ITEM' }],
    vigencia_desde: ver.vigencia_desde, vigencia_hasta: ver.vigencia_hasta,
  }))
  expect(cambio.ok(), await cambio.text()).toBe(true)
  await abrir()
  await expect(texto).toHaveValue(/\$3\.300/)
  // «Atrás» del teléfono vuelve a la lista, y otra vez no reabre la oferta.
  await t.goBack()
  await expect(titulo(t, 'Imprimir')).toBeVisible()
  await t.goBack()
  await expect(titulo(t, 'Publicar oferta')).toHaveCount(0)
})

test('celular: RF-57 varias ofertas en una imagen, y CU-04 tomar la foto que falta sin perder el texto', async ({ page, browser }) => {
  const a = await oferta(page, true)
  const b = await oferta(page, false)
  const t = await celular(page, browser, true)
  await aCarteles(t)
  for (const o of [a, b]) await t.getByRole('checkbox').filter({ hasText: o.titulo }).click()
  await boton(t, 'Publicar').click()
  await expect(titulo(t, 'Publicar 2 ofertas')).toBeVisible()
  await expect(t.getByText(`${b.nombre} no tiene foto`)).toBeVisible()
  await captura(t, 'publicar-varias')
  const texto = t.getByLabel('Texto para acompañar')
  await expect(texto).toHaveValue(new RegExp(`${a.nombre}[^]*${b.nombre}`))
  await texto.fill('Lo mío')

  // Volver de la cámara sin sacar nada, y después sacándola.
  await boton(t, 'Tomar la foto ahora').click()
  await expect(t.locator('.producto')).toHaveText(`${b.nombre}Sin foto`, { timeout: 20_000 })
  await t.goBack()
  await expect(titulo(t, 'Publicar 2 ofertas')).toBeVisible()
  await expect(texto).toHaveValue('Lo mío')
  await boton(t, 'Tomar la foto ahora').click()
  await expect(t.locator('.producto')).toHaveText(`${b.nombre}Sin foto`, { timeout: 20_000 })
  await expect(boton(t, 'Otro producto')).toHaveCount(0)
  await captura(t, 'publicar-camara')
  await boton(t, 'Sacar la foto').click()
  await t.getByRole('dialog', { name: b.nombre }).getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(titulo(t, 'Publicar 2 ofertas')).toBeVisible()
  await expect(texto).toHaveValue('Lo mío')
  await expect(boton(t, 'Compartir')).toBeEnabled()
  await expect(t.getByText('no tiene foto')).toHaveCount(0)

  await boton(t, 'Compartir').click()
  await boton(t, 'Sí').click()
  await expect(titulo(t, 'Imprimir')).toBeVisible()
  expect(await publicadaEn(page, a.id)).not.toBeNull()
  expect(await publicadaEn(page, b.id)).not.toBeNull()
})

test('celular: CU-04 sin menú Compartir se guarda la imagen y se copia el texto', async ({ page, browser }) => {
  const o = await oferta(page, false)
  const t = await celular(page, browser, false)
  await aCarteles(t)
  await t.getByRole('checkbox').filter({ hasText: o.titulo }).click()
  await boton(t, 'Publicar').click()
  await expect(t.getByText('Este producto no tiene foto')).toBeVisible()
  const guardar = boton(t, 'Guardar la imagen')
  await expect(guardar).toBeVisible()
  await expect(boton(t, 'Compartir')).toHaveCount(0)
  await entra(t)
  await captura(t, 'publicar-sin-menu')
  const [bajada] = await Promise.all([t.waitForEvent('download'), guardar.click()])
  expect(bajada.suggestedFilename()).toMatch(/^oferta-\d{4}-\d{2}-\d{2}\.png$/)
  const png = readFileSync(await bajada.path())
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([1080, 1350])
  await boton(t, 'Copiar el texto').click()
  await expect(t.getByText('Texto copiado')).toBeVisible()
  expect(await t.evaluate(() => navigator.clipboard.readText())).toContain(o.nombre)
  await boton(t, 'Ya la publiqué').click()
  await boton(t, 'Sí').click()
  await expect(titulo(t, 'Imprimir')).toBeVisible()
  expect(await publicadaEn(page, o.id)).not.toBeNull()
})
