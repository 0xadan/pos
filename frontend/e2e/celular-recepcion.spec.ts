// T-AND3-06. RF-98 CP-117 @AND-3: recibir un pedido renglón por renglón con el celular del Dueño y cargar la compra en la
// PC con lo que llegó (láminas docs/diseno/android/04b y 04t, y Q-Pedido-recibido-en-el-celular).
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const captura = async (t: Page, nombre: string): Promise<void> => {
  if (!process.env.CAPTURAS) return
  // La hoja entra con una animación.
  await t.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))).then(() => undefined))
  await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}
/** El id viene suelto o adentro de lo creado. */
const idDe = (r: Record<string, unknown>): number => (r.id ?? Object.values(r).map((x) => (x as { id?: number } | null)?.id).find((x) => x !== undefined)) as number

async function crear(page: Page, ruta: string, data: object): Promise<Record<string, unknown>> {
  const r = await page.request.post(ruta, con(data))
  expect(r.status(), await r.text()).toBe(201)
  return (await r.json()) as Record<string, unknown>
}

/** Un pedido enviado: 2 packs de 8 de gaseosa, 1 de 12 de fideos y 6 sales sueltas. */
async function enviarPedido(page: Page) {
  await abrirEmparejada(page)
  const n = sufijo()
  const [gaseosa, fideos, sal] = [`Sprite recepción ${n}`, `Fideos recepción ${n}`, `Sal recepción ${n}`]
  const proveedor = `Distribuidora Sur ${n}`
  const linea = (producto_id: number, packs: number, pack: number) => ({ producto_id, cantidad_milesimas: packs * pack * 1000, unidades_por_pack: pack })
  const items = [
    // El costo queda en la mitad del precio (asegurarProducto).
    linea(await asegurarProducto(page, { nombre: gaseosa, precioCentavos: 400_000 }), 2, 8),
    linea(await asegurarProducto(page, { nombre: fideos, precioCentavos: 150_000 }), 1, 12),
    linea(await asegurarProducto(page, { nombre: sal, precioCentavos: 90_000 }), 6, 1),
  ]
  const prov = await crear(page, '/api/proveedores', { nombre: proveedor, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })
  const pedido = idDe(await crear(page, '/api/pedidos', { proveedor_id: idDe(prov), incluye_costos: false, items }))
  const r = await page.request.post(`/api/pedidos/${pedido}/enviar`, con({ incluye_costos: false, medio: 'COPIADO' }))
  expect(r.status(), await r.text()).toBe(200)
  return { pedido, proveedor, gaseosa, fideos, sal }
}

async function celularDelDueno(page: Page, browser: Browser): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 772 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const t = await context.newPage()
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await t.getByRole('radio').filter({ hasText: 'Dueño' }).first().click()
  await t.getByLabel(/^PIN de /).fill(PIN_E2E)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return { context, t }
}

test('CP-117 de 2 packs llegó 1: la compra se abre en la PC con 1 y el pedido anota lo que faltó', async ({ page, browser }) => {
  test.setTimeout(120_000)
  const a = await enviarPedido(page)
  const { context, t } = await celularDelDueno(page, browser)

  await t.getByRole('navigation').getByRole('link', { name: 'Compras' }).click()
  await t.getByRole('button', { name: /^Pedidos/ }).click()
  const fila = t.getByRole('link').filter({ hasText: a.proveedor })
  await expect(t.getByRole('heading', { name: /^Para recibir · \d+$/ })).toBeVisible()
  await expect(fila).toContainText('3 productos · enviado el')
  await captura(t, 'cel-lista')
  await fila.click()

  await expect(titulo(t, 'Recibir pedido')).toBeVisible()
  await expect(t.getByText('0 de 3')).toBeVisible()
  await expect(boton(t, 'Terminar')).toBeDisabled()
  await expect(boton(t, a.gaseosa)).toHaveCount(0)
  const renglon = (nombre: string) => t.locator('.de-recepcion').filter({ hasText: nombre })
  await expect(renglon(a.gaseosa)).toContainText('Pediste 2 packs de 8')
  await expect(renglon(a.sal)).toContainText('Pediste 6 unidades')

  // La casilla tilda lo pedido; el nombre corrige.
  await t.getByRole('checkbox', { name: `Llegó ${a.fideos}` }).click()
  await expect(t.getByRole('checkbox', { name: `Llegó ${a.fideos}` })).toBeChecked()
  await renglon(a.gaseosa).getByText(a.gaseosa).click()
  await expect(t.getByRole('heading', { name: a.gaseosa })).toBeVisible()
  await t.getByLabel('¿Cuántos packs llegaron?').fill('1')
  await captura(t, 'cel-hoja')
  await boton(t, 'Guardar').click()
  await expect(renglon(a.gaseosa)).toContainText('Llegó 1 pack')
  await expect(renglon(a.gaseosa)).toContainText('Falta 1 pack')
  await expect(t.getByText('2 de 3')).toBeVisible()

  // La foto del remito; la misma dos veces queda una sola.
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64')
  for (let i = 0; i < 2; i++) {
    const subida = t.waitForResponse((r) => r.url().endsWith('/recepcion/fotos'))
    await t.getByTestId('foto-remito').setInputFiles({ name: 'remito.png', mimeType: 'image/png', buffer: png })
    expect((await subida).ok()).toBe(true)
    await expect(t.getByText('1 foto sacada')).toBeVisible()
  }
  await captura(t, 'cel-recibir')

  // Salir y volver a entrar no pierde lo tildado.
  await boton(t, 'Volver').click()
  await fila.click()
  await expect(t.getByText('2 de 3')).toBeVisible()

  // La respuesta del primer envío se pierde: al repetir no queda anotado dos veces.
  let envios = 0
  await context.route(`**/api/celular/pedidos/${a.pedido}/recepcion`, async (ruta) => {
    if (ruta.request().method() !== 'POST') return ruta.continue()
    envios++
    if (envios > 1) return ruta.continue()
    await ruta.fetch()
    await ruta.abort('connectionreset')
  })
  await boton(t, 'Terminar').click()
  await expect(t.getByText('No llegó 1 producto y 1 llegó incompleto. Queda anotado en el pedido.')).toBeVisible()
  // Ningún aviso de abajo tapa lo que faltó.
  await expect(t.locator('.aviso')).toHaveCount(0)
  await captura(t, 'cel-terminar')
  await t.getByRole('dialog').getByRole('button', { name: 'Terminar' }).click()
  await expect(t.getByRole('alert')).toBeVisible()
  await boton(t, 'Terminar').click()
  const respuesta = t.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/recepcion'))
  await t.getByRole('dialog').getByRole('button', { name: 'Terminar' }).click()
  // 200: esa clave ya había entrado.
  expect((await respuesta).status()).toBe(200)
  expect(envios).toBe(2)
  await expect(t.getByText('Recibido. La compra se carga en la PC')).toBeVisible()
  await expect(fila).toContainText('Recibido · falta cargar la compra')
  await captura(t, 'cel-recibido')

  // En la PC: el pedido dice qué llegó y qué faltó, con la foto.
  await page.goto(`/#/compras/reposicion/pedidos/${a.pedido}`)
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText(/Lo recibiste con el celular hoy \d\d:\d\d\. Faltaron 2 productos\. Falta cargar la compra\./)
  await expect(page.getByTestId('pedido-fila').filter({ hasText: a.proveedor })).toContainText('Recibido · falta la compra')
  const enPC = (nombre: string) => page.getByTestId('pedido-item').filter({ hasText: nombre }).getByTestId('pedido-llego-renglon')
  await expect(enPC(a.gaseosa)).toHaveText('1 pack · faltó 1')
  await expect(enPC(a.fideos)).toHaveText('1 pack')
  await expect(enPC(a.sal)).toHaveText('No llegó')
  await expect(page.getByTestId('pedido-remito-foto')).toHaveCount(1)
  await captura(page, 'pc-pedido')
  await page.getByTestId('pedido-remito-foto').click()
  await expect(page.getByTestId('pedido-remito-grande')).toBeVisible()
  await boton(page, 'Volver').click()

  // La compra se abre con 1 pack, el último costo y sin lo que no llegó.
  await page.getByTestId('pedido-llego').click()
  await expect(page.getByText('Es lo que recibiste con el celular')).toBeVisible()
  await expect(page.getByText('Faltaron 2 productos.')).toBeVisible()
  await expect(page.getByText(a.gaseosa)).toBeVisible()
  await expect(page.getByText(a.fideos)).toBeVisible()
  await expect(page.getByText(a.sal)).toHaveCount(0)
  // 8 × $2.000 + 12 × $750.
  await expect(page.getByTestId('compra-total')).toHaveText(/\$25\.000$/)
  await captura(page, 'pc-compra')

  // Con esa compra cargada y otra entrega recibida, el pedido dice qué llegó y qué faltó de la nueva.
  const items = ((await (await page.request.get(`/api/pedidos/${a.pedido}`)).json()) as { proveedor_id: number; items: Array<{ producto_id: number }> })
  const linea = (i: number, cantidad: number, costo: number) => ({ producto_id: items.items[i]!.producto_id, cantidad_milesimas: cantidad, costo_unitario_centavos: costo, modo: 'UNIDAD', packs: 0, unidades_por_pack: 0 })
  await crear(page, '/api/compras', {
    clave_solicitud: `rec-${a.pedido}`, proveedor_id: items.proveedor_id, fecha: '2026-01-02', numero_comprobante: null, aceptar_numero_repetido: false, pedido_id: a.pedido,
    pago: null, iva_centavos: null, percepciones_centavos: null, descuento_centavos: null, lineas: [linea(0, 8_000, 200_000), linea(1, 12_000, 75_000)],
  })
  await fila.click()
  await expect(t.getByText('0 de 2')).toBeVisible()
  await t.getByRole('checkbox', { name: `Llegó ${a.gaseosa}` }).click()
  await boton(t, 'Terminar').click()
  await t.getByRole('dialog').getByRole('button', { name: 'Terminar' }).click()
  await expect(t.getByText('Recibido. La compra se carga en la PC')).toBeVisible()
  await page.goto('/#/compras')
  await page.goto(`/#/compras/reposicion/pedidos/${a.pedido}`)
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Faltó 1 producto. Falta cargar la compra.')
  const comparado = (nombre: string) => page.getByTestId('comparacion-renglon').filter({ hasText: nombre })
  await expect(comparado(a.gaseosa).getByTestId('comparacion-llego')).toHaveText('1 pack')
  await expect(comparado(a.sal).getByTestId('comparacion-llego')).toHaveText('No llegó')
  await expect(comparado(a.fideos).getByTestId('comparacion-llego')).toHaveCount(0)
  await captura(page, 'pc-segunda-entrega')
})
