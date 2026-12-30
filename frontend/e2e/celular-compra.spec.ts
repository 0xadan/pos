// T-AND2-03. RF-78 RF-94 RN-27 RN-29 HU-10 @AND-2: la compra encargada en el celular de quien compra (láminas
// docs/diseno/android/04 y 04m). Sin red de verdad (setOffline); lo que llegó se mira en la PC.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const PIN_OTRO = '8642'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const abiertos: BrowserContext[] = []

async function bajarCelulares(page: Page): Promise<void> {
  const r = await page.request.get('/api/dispositivos')
  if (!r.ok()) return
  const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
  for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
}

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  await bajarCelulares(page).catch(() => undefined)
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
/** Para comparar con las láminas: `POS_E2E_CAPTURAS=<carpeta>`. */
const captura = async (t: Page, nombre: string): Promise<void> => {
  if (process.env.POS_E2E_CAPTURAS) await t.screenshot({ path: `${process.env.POS_E2E_CAPTURAS}/${nombre}.png` })
}
const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const franja = (t: Page) => t.locator('.franja')
const cuenta = (t: Page) => t.getByTestId('cuenta-compra')
const eanDe = (n: number): string => {
  const d = `779${String(n).padStart(9, '0')}`
  const suma = [...d].reduce((s, c, i) => s + Number(c) * (i % 2 === 0 ? 1 : 3), 0)
  return d + String((10 - (suma % 10)) % 10)
}
const cifras = (n: number) => Array.from(String(n), (d) => 'abcdefghij'[Number(d)]).join('')

async function crear(page: Page, ruta: string, data: object): Promise<Record<string, unknown>> {
  const r = await page.request.post(ruta, con(data))
  expect(r.status(), await r.text()).toBe(201)
  return (await r.json()) as Record<string, unknown>
}

/** El id viene suelto o adentro de lo creado. */
const idDe = (r: Record<string, unknown>): number => (r.id ?? Object.values(r).map((x) => (x as { id?: number } | null)?.id).find((x) => x !== undefined)) as number

interface Armada {
  n: number
  cajero: string
  cajeroId: number
  proveedor: string
  pedido: number
  aceite: string
  yerba: string
  sal: string
}

/** Un pedido de tres productos mandado al celular de un cajero que hace las compras. */
async function mandar(page: Page, conCostos: boolean): Promise<Armada> {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const n = sufijo()
  const [aceite, yerba, sal] = [`Aceite Natura ${n}`, `Yerba Playadito ${n}`, `Sal fina ${n}`]
  // El costo queda en la mitad del precio (asegurarProducto).
  const ids = [
    await asegurarProducto(page, { nombre: aceite, precioCentavos: 482_000 }),
    await asegurarProducto(page, { nombre: yerba, precioCentavos: 724_000 }),
    await asegurarProducto(page, { nombre: sal, precioCentavos: 100_000 }),
  ]
  const cajero = `Marta${cifras(n)}`
  const u = await crear(page, '/api/usuarios', { nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E })
  const cajeroId = idDe(u)
  const p = await page.request.put(`/api/usuarios/${cajeroId}/permisos`, con({ descuentos: false, abrir_cajon: false, devoluciones: false, compras: true, pin: PIN_E2E }))
  expect(p.status(), await p.text()).toBe(204)
  const proveedor = `Maxiconsumo ${n}`
  const prov = await crear(page, '/api/proveedores', { nombre: proveedor, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })
  const linea = (producto_id: number, bultos: number, pack: number, motivo: string) => ({ producto_id, cantidad_milesimas: bultos * pack * 1000, unidades_por_pack: pack, motivo })
  const ped = await crear(page, '/api/pedidos', {
    proveedor_id: idDe(prov),
    incluye_costos: false,
    items: [linea(ids[0], 2, 12, 'SE_ACABO'), linea(ids[1], 3, 10, 'QUEDA_POCO'), linea(ids[2], 1, 6, 'SE_VENDE')],
  })
  const pedido = idDe(ped)
  await crear(page, `/api/pedidos/${pedido}/encargar`, { comprador_id: cajeroId, tope_centavos: 16_000_000, efectivo_centavos: 20_000_000, consultar_desde_pb: 1000, incluye_costos: conCostos, clave_solicitud: `enc-${n}` })
  return { n, cajero, cajeroId, proveedor, pedido, aceite, yerba, sal }
}

async function celular(page: Page, browser: Browser): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 800 }, hasTouch: true, isMobile: true })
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
  return { context, t }
}

async function entrar(t: Page, quien: string, pin = PIN_CAJERO): Promise<void> {
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
  await expect(franja(t)).toHaveText(/^Al día · datos de /)
}

interface EncargoPC {
  gastado_centavos: number
  vuelto_centavos: number
  cierre: { gastado_informado_centavos: number } | null
  fotos: { id: number }[]
  renglones: { descripcion: string; respuesta: { resultado: string; cantidad_milesimas: number; precio_bulto_centavos: number | null } | null }[]
}
const enLaPC = async (page: Page, pedido: number): Promise<EncargoPC> => (await (await page.request.get(`/api/pedidos/${pedido}/encargo`)).json()) as EncargoPC

test('celular: CP-106 CP-108 HU-10 la compra encargada se hace sin conexión, avisa el aumento y rinde', async ({ page, browser }) => {
  const a = await mandar(page, true)
  const { context, t } = await celular(page, browser)
  await entrar(t, a.cajero)
  await expect(t.getByText('3 productos · hasta $160.000,00')).toBeVisible()
  await captura(t, 'inicio')
  await boton(t, 'Empezar la compra').click()
  await expect(titulo(t, `Compra en ${a.proveedor}`)).toBeVisible()
  await expect(cuenta(t)).toContainText('0 de 3 productos')
  await expect(cuenta(t)).toContainText('Consultar si sube 10 % o más')
  await expect(t.getByRole('button', { name: new RegExp(a.aceite) })).toContainText('Último: $28.920,00')
  await captura(t, 'lista')

  await context.setOffline(true)
  await t.getByRole('button', { name: new RegExp(a.aceite) }).click()
  const hoja = t.getByRole('dialog')
  await expect(hoja).toContainText('Pedido: 2 bultos de 12. La última vez, $28.920,00 el bulto.')
  await hoja.getByLabel('¿Cuánto sale hoy el bulto?').fill('34200')
  await expect(hoja).toContainText('18 % más caro que la última vez')
  await expect(hoja).toContainText('$2.850,00 cada uno; antes $2.410,00.')
  await captura(t, 'caro')
  const aviso = hoja.getByRole('link', { name: /^Avisarle a / })
  expect(decodeURIComponent((await aviso.getAttribute('href')) ?? '')).toContain(`https://wa.me/?text=${a.aceite} en ${a.proveedor}: hoy $34.200,00 el bulto de 12`)
  await hoja.getByRole('button', { name: 'Lo llevo igual' }).click()
  await expect(cuenta(t)).toContainText('$68.400,00')

  // Tres bultos de yerba a $36.200,00: se pasa del tope, avisa y no traba.
  await t.getByRole('button', { name: new RegExp(a.yerba) }).click()
  await hoja.getByRole('button', { name: 'Lo llevé', exact: true }).click()
  await expect(cuenta(t)).toContainText('Te pasaste por $17.000,00')
  await captura(t, 'pasada')

  // Se cierra la app sin red y sigue ahí; se cambia de idea con la yerba.
  await t.reload()
  await expect(cuenta(t)).toContainText('2 de 3 productos')
  await boton(t, 'Todo').click()
  await t.getByRole('button', { name: new RegExp(a.yerba) }).click()
  await expect(hoja.getByRole('button', { name: 'Llevé menos' })).toBeVisible()
  await hoja.getByRole('button', { name: 'Llevé menos' }).click()
  await expect(hoja).toContainText('$72.400,00')
  await captura(t, 'menos')
  await hoja.getByRole('button', { name: 'Guardar' }).click()
  await expect(cuenta(t)).toContainText('$140.800,00')

  await boton(t, 'Terminar').click()
  await expect(t.getByRole('heading', { name: 'Falta 1 producto sin marcar' })).toBeVisible()
  await captura(t, 'faltan')
  await boton(t, 'Marcar como «No había»').click()
  await expect(titulo(t, 'Terminar la compra')).toBeVisible()
  await expect(t.getByTestId('rendicion')).toContainText('Gastaste$140.800,00')
  await expect(t.getByTestId('rendicion')).toContainText('Tenés que devolver$59.200,00')
  await expect(t.getByText('Sacá la foto de la boleta')).toBeVisible()
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64')
  await t.getByTestId('foto-boleta').setInputFiles({ name: 'boleta.png', mimeType: 'image/png', buffer: png })
  await expect(t.getByText('1 foto sacada')).toBeVisible()
  await captura(t, 'terminar')
  await boton(t, 'Terminé la compra').click()
  await expect(t.getByText('Compra terminada. Sube sola al volver la conexión')).toBeVisible()
  await expect(t.getByText(`Compra en ${a.proveedor}`)).toHaveCount(0)
  expect((await enLaPC(page, a.pedido)).cierre).toBeNull()

  // El primer envío llega y se pierde la respuesta: nada queda dos veces.
  let envios = 0
  await context.route('**/api/celular/anotaciones', async (ruta) => {
    envios++
    if (envios > 1) return ruta.continue()
    await ruta.fetch()
    await ruta.abort('connectionreset')
  })
  await context.setOffline(false)
  await expect.poll(async () => (await enLaPC(page, a.pedido)).fotos.length, { timeout: 45_000 }).toBe(1)
  expect(envios).toBeGreaterThan(1)
  const e = await enLaPC(page, a.pedido)
  expect([e.gastado_centavos, e.vuelto_centavos, e.cierre?.gastado_informado_centavos]).toEqual([14_080_000, 5_920_000, 14_080_000])
  expect(e.renglones.map((r) => [r.descripcion, r.respuesta?.resultado, r.respuesta?.cantidad_milesimas])).toEqual([
    [a.aceite, 'LLEVADO', 24_000],
    [a.yerba, 'MENOS', 20_000],
    [a.sal, 'NO_HABIA', 0],
  ])
  await expect(franja(t)).not.toContainText('por subir')
  await expect(t.getByText(`Compra en ${a.proveedor}`)).toHaveCount(0)
})

test('celular: CP-107 sin costos pide el precio, y otra persona no ve la compra', async ({ page, browser }) => {
  const a = await mandar(page, false)
  const reemplazo = `Aceite Cocinero ${a.n}`
  const ean = eanDe(a.n)
  await asegurarProducto(page, { nombre: reemplazo, precioCentavos: 777_700, codigos: [{ codigo: ean }] })
  const otro = `Lucas${cifras(a.n)}`
  await crear(page, '/api/usuarios', { nombre: otro, pin_cajero: PIN_OTRO, pin: PIN_E2E })
  const { t } = await celular(page, browser)
  await entrar(t, a.cajero)
  await boton(t, 'Empezar la compra').click()
  await expect(t.getByRole('button', { name: new RegExp(a.aceite) })).toBeVisible()
  await expect(t.getByRole('main')).not.toContainText('Último')
  await expect(cuenta(t)).not.toContainText('Consultar')
  await t.getByRole('button', { name: new RegExp(a.aceite) }).click()
  const hoja = t.getByRole('dialog')
  await expect(hoja).toContainText('Hace falta para la cuenta.')
  await captura(t, 'sin-costos')
  await expect(hoja.getByRole('button', { name: 'Lo llevé', exact: true })).toBeDisabled()
  await expect(hoja.getByRole('button', { name: 'Llevé menos' })).toHaveCount(0)
  await hoja.getByLabel('¿Cuánto sale hoy el bulto?').fill('99999')
  await expect(hoja).not.toContainText('más caro')
  await hoja.getByRole('button', { name: 'Estaba caro' }).click()
  await expect(cuenta(t)).toContainText('$0,00')
  await expect(cuenta(t)).toContainText('1 de 3 productos')
  await expect.poll(async () => (await enLaPC(page, a.pedido)).renglones[0].respuesta?.resultado, { timeout: 20_000 }).toBe('CARO')

  // «Llevé otro», escribiendo el código: ni ahí se ve el precio de venta.
  await t.getByRole('button', { name: new RegExp(a.yerba) }).click()
  await hoja.getByRole('button', { name: 'Llevé otro: escanear el reemplazo' }).click()
  await t.getByRole('button', { name: 'Escribir el código' }).first().click()
  await hoja.getByLabel('Código de barras').fill(ean)
  await hoja.getByRole('button', { name: 'Buscar' }).click()
  await expect(hoja).toContainText(`En lugar de ${a.yerba}.`)
  await expect(hoja).toContainText(reemplazo)
  await expect(t.locator('body')).not.toContainText('7.777')
  await hoja.getByLabel('Unidades por bulto').fill('12')
  await hoja.getByLabel('Precio del bulto').fill('26800')
  await expect(hoja).toContainText('Suma a la compra$80.400,00')
  await captura(t, 'reemplazo')
  await hoja.getByRole('button', { name: 'Guardar' }).click()
  await expect(cuenta(t)).toContainText('$80.400,00')
  await expect.poll(async () => (await enLaPC(page, a.pedido)).gastado_centavos, { timeout: 20_000 }).toBe(8_040_000)

  await t.goto('/#/mas')
  await boton(t, 'Cambiar de persona').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await entrar(t, otro, PIN_OTRO)
  await expect(t.getByText('Dejar una nota del turno')).toBeVisible()
  await expect(t.getByText(/^Compra en /)).toHaveCount(0)
  await t.goto(`/#/compra/${a.pedido}`)
  await expect(t.getByText('Esta compra no está en este celular')).toBeVisible()
})
