// T-AND2-03 tanda 3. RF-18 RF-78 RF-90 RN-21 HU-10 @AND-2: el Dueño anota «Queda poco», arma el pedido con la lista
// sugerida y lo manda desde su celular (láminas docs/diseno/android/04b, 04m §5 y 04n). Lo que quedó se mira en la PC.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const abiertos: BrowserContext[] = []

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  const r = await page.request.get('/api/dispositivos').catch(() => null)
  if (r?.ok()) for (const d of ((await r.json()) as { dispositivos: { id: number }[] }).dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const suma = (t: Page) => t.getByTestId('suma-pedido')
const captura = async (t: Page, nombre: string): Promise<void> => {
  if (process.env.POS_E2E_CAPTURAS) await t.screenshot({ path: `${process.env.POS_E2E_CAPTURAS}/${nombre}.png` })
}
const cifras = (n: number) => Array.from(String(n), (d) => 'abcdefghij'[Number(d)]).join('')

async function pedir<T>(page: Page, metodo: 'GET' | 'POST' | 'PUT', ruta: string, data?: object): Promise<T> {
  const r = await page.request.fetch(ruta, { method: metodo, headers: { Origin: ORIGEN }, data })
  expect(r.ok(), `${metodo} ${ruta}: ${await r.text()}`).toBe(true)
  const texto = await r.text()
  return (texto === '' ? undefined : JSON.parse(texto)) as T
}
const idDe = (r: Record<string, unknown>): number => (r.id ?? Object.values(r).map((x) => (x as { id?: number } | null)?.id).find((x) => x !== undefined)) as number

async function preparar(page: Page, telefono: string | null) {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const n = Math.floor(Math.random() * 1_000_000)
  const yerba = `Yerba Playadito ${n}`
  // El costo queda en la mitad del precio.
  const yerbaId = await asegurarProducto(page, { nombre: yerba, precioCentavos: 482_000 })
  const proveedor = `Maxiconsumo ${n}`
  const proveedorId = idDe(await pedir(page, 'POST', '/api/proveedores', { nombre: proveedor, cuit: null, telefono, contacto: null, dias_visita: null, notas: null }))
  return { n, yerba, yerbaId, proveedor, proveedorId }
}

async function entrarDueno(page: Page, browser: Browser): Promise<{ context: BrowserContext; t: Page }> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 800 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const t = await context.newPage()
  await t.goto((await pedir<{ enlace: string }>(page, 'POST', '/api/dispositivos/codigo', { pin: PIN_E2E })).enlace)
  await t.getByLabel('Nombre de este celular').fill('Celular del Dueño')
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await t.getByRole('radio').filter({ hasText: 'Dueño' }).first().click()
  await t.getByLabel(/^PIN de /).fill(PIN_E2E)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return { context, t }
}

async function armar(t: Page, proveedor: string): Promise<void> {
  await t.goto('/#/compras/pedidos')
  await boton(t, 'Armar un pedido').click()
  const filtro = t.getByLabel('Buscar proveedor')
  await expect(t.getByText('¿A qué proveedor?')).toBeVisible()
  await expect(t.locator('.renglon').first()).toBeVisible()
  if (await filtro.isVisible()) await filtro.fill(proveedor)
  await boton(t, proveedor).click()
  await expect(titulo(t, `Pedido a ${proveedor}`)).toBeVisible()
}

interface Pedido { id: number; estado: string; medio_envio?: string; items: { producto_id: number; cantidad_milesimas: number }[] }
const pedidosDe = (page: Page, proveedorId: number) => pedir<{ pedidos: { id: number; estado: string }[] } | { id: number; estado: string }[]>(page, 'GET', `/api/pedidos?proveedor_id=${proveedorId}`).then((r) => (Array.isArray(r) ? r : r.pedidos))

test('celular: RF-18 RF-78 el Dueño anota que queda poco, arma el pedido sugerido y lo manda una sola vez', async ({ page, browser }) => {
  const a = await preparar(page, null)
  await pedir(page, 'POST', '/api/reposicion/asignar-proveedor', { producto_id: a.yerbaId, proveedor_id: a.proveedorId })
  const cajero = `Marta${cifras(a.n)}`
  const cajeroId = idDe(await pedir(page, 'POST', '/api/usuarios', { nombre: cajero, pin_cajero: '4321', pin: PIN_E2E }))
  await pedir(page, 'PUT', `/api/usuarios/${cajeroId}/permisos`, { descuentos: false, abrir_cajon: false, devoluciones: false, compras: true, pin: PIN_E2E })
  const { context, t } = await entrarDueno(page, browser)

  await t.goto(`/#/productos/${a.yerbaId}`)
  await boton(t, 'Se acabó').click()
  await expect(t.getByText('Anotado en Faltantes')).toBeVisible()
  await expect(boton(t, 'Se acabó')).toBeDisabled()
  await boton(t, 'Queda poco').click()
  await expect(t.getByText('Anotado: queda poco')).toBeVisible()
  await expect(boton(t, 'Queda poco')).toBeDisabled()
  await expect(t.getByRole('main')).toContainText(/FaltanteQueda poco · hoy \d\d:\d\d/)
  await captura(t, 'ficha')
  // «Deshacer» vuelve a como estaba.
  await boton(t, 'Deshacer').click()
  await expect(boton(t, 'Se acabó')).toBeDisabled()
  await boton(t, 'Queda poco').click()
  await expect(boton(t, 'Queda poco')).toBeDisabled()

  await t.goto('/#/compras')
  await t.getByRole('button', { name: /^Queda poco · / }).click()
  await expect(t.locator('.renglon').filter({ hasText: a.yerba }).locator('.sello')).toHaveText('Queda poco')
  await captura(t, 'faltantes')

  await armar(t, a.proveedor)
  await expect(suma(t)).toHaveText('Suma$2.410,001 producto')
  const renglon = t.locator('.renglon').filter({ hasText: a.yerba })
  await expect(renglon).toContainText('No se vendió')
  await expect(renglon).toContainText('Lo anotaste vos')
  await expect(renglon.locator('.sello')).toHaveText('Queda poco')
  await t.getByRole('button', { name: `Una unidad más de ${a.yerba}` }).click()
  await expect(suma(t)).toContainText('$4.820,00')
  await captura(t, 'sugerida')
  // Volver con cambios pregunta; cerrar la pregunta deja todo como estaba.
  await boton(t, 'Volver').click()
  await expect(t.getByRole('dialog', { name: '¿Guardar el pedido?' })).toBeVisible()
  await captura(t, 'salir')
  await boton(t, 'Cerrar').click()
  await expect(suma(t)).toContainText('$4.820,00')

  await boton(t, 'Mandar al celular…').click()
  const hoja = t.getByRole('dialog', { name: 'Mandar la compra' })
  await hoja.getByRole('button', { name: cajero, exact: true }).click()
  // Puede venir con el de la última vez. Se toca antes de borrar: al entrar al campo se van los puntos de miles.
  const tope = hoja.getByLabel('Que no gaste más de')
  await tope.click()
  await tope.fill('')
  await expect(tope).toHaveValue('')
  await expect(hoja.getByRole('button', { name: `Mandar a ${cajero}` })).toBeDisabled()
  await tope.fill('250000')
  const efectivo = hoja.getByLabel(/^Efectivo que le das/)
  await efectivo.click()
  await efectivo.fill('200000')
  await expect(efectivo).toHaveValue('200000')
  await hoja.getByLabel('Que te consulte si algo sube').fill('12,5')
  await captura(t, 'mandar')
  // Llega a la PC y se pierde la respuesta: el segundo toque no manda otro.
  let envios = 0
  await context.route('**/encargar', async (ruta) => {
    envios++
    if (envios > 1) return ruta.continue()
    await ruta.fetch()
    await ruta.abort()
  })
  await hoja.getByRole('button', { name: `Mandar a ${cajero}` }).click()
  await expect(hoja.getByRole('alert')).toBeVisible()
  await hoja.getByRole('button', { name: `Mandar a ${cajero}` }).click()
  await expect(t.getByText('Compra mandada')).toBeVisible()
  await expect(t.getByRole('main')).toContainText(`${cajero} la ve en su celular.`)
  await captura(t, 'mandada')
  expect(envios).toBe(2)

  const ps = await pedidosDe(page, a.proveedorId)
  expect(ps.map((p) => p.estado)).toEqual(['ENVIADO'])
  const e = await pedir<{ comprador_id: number; tope_centavos: number; efectivo_centavos: number; consultar_desde_pb: number; renglones: { motivo: string; cantidad_milesimas: number }[] }>(page, 'GET', `/api/pedidos/${ps[0].id}/encargo`)
  expect(e).toMatchObject({ comprador_id: cajeroId, tope_centavos: 25_000_000, efectivo_centavos: 20_000_000, consultar_desde_pb: 1250, renglones: [{ motivo: 'QUEDA_POCO', cantidad_milesimas: 2000 }] })
  await boton(t, 'Volver a Pedidos').click()
  await expect(boton(t, 'Armar un pedido')).toBeVisible()
  await expect(t.getByRole('main')).not.toContainText(a.proveedor)
})

test('celular: RF-90 el Dueño agrega un producto, guarda el pedido y lo manda por WhatsApp', async ({ page, browser }) => {
  const a = await preparar(page, '11 5555-1234')
  const { t } = await entrarDueno(page, browser)
  await armar(t, a.proveedor)
  await expect(t.getByText('No hay nada para sugerir')).toBeVisible()
  await expect(boton(t, 'Mandar al celular…')).toBeDisabled()
  await captura(t, 'vacia')
  await t.getByRole('main').getByRole('button', { name: 'Agregar un producto' }).click()
  await boton(t, 'Buscar por nombre').click()
  await t.getByRole('searchbox').fill(a.yerba)
  await t.getByRole('button', { name: new RegExp(a.yerba) }).click()
  await expect(suma(t)).toHaveText('Suma$2.410,001 producto')
  await expect(t.locator('.renglon').filter({ hasText: a.yerba })).toContainText('Agregado a mano')

  await boton(t, 'Volver').click()
  await t.getByRole('dialog').getByRole('button', { name: 'Guardar', exact: true }).click()
  await t.getByRole('link', { name: new RegExp(a.proveedor) }).click()
  await expect(suma(t)).toHaveText('Suma$2.410,001 producto')
  await expect(boton(t, 'Descartar')).toBeVisible()

  await boton(t, 'Mandar el pedido por WhatsApp').click()
  const hoja = t.getByRole('dialog', { name: 'Mandar por WhatsApp' })
  await expect(hoja).toContainText(`1 producto a ${a.proveedor}. Una vez mandado, el pedido no se cambia.`)
  await hoja.getByRole('button', { name: 'Mandar', exact: true }).click()
  await expect(t.getByText('Pedido mandado')).toBeVisible()
  await captura(t, 'whatsapp')
  const enlace = decodeURIComponent((await t.getByRole('link', { name: 'Abrir WhatsApp' }).getAttribute('href')) ?? '')
  expect(enlace).toContain('https://wa.me/5491155551234')
  expect(enlace).toContain(a.yerba)
  expect(enlace).not.toContain('$')
  const [p] = await pedidosDe(page, a.proveedorId)
  expect(p.estado).toBe('ENVIADO')
  expect((await pedir<Pedido>(page, 'GET', `/api/pedidos/${p.id}`)).items).toMatchObject([{ producto_id: a.yerbaId, cantidad_milesimas: 1000 }])
})
