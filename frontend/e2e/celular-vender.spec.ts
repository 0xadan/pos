// T-AND1-02 tanda 4. RF-23 @AND-1 (riesgos R2 y R3): vender desde el celular en efectivo, con la respuesta cortada
// después de cobrar, y la venta que la PC cancela (láminas docs/diseno/android/04e-pantallas.html).
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros } from './ayudas'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const PRODUCTO = 'Yerba vender celular'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)

test.use({ actionTimeout: 15_000 })

const abiertos: BrowserContext[] = []
const ventas: number[] = []

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  // Un ticket a medias del celular trabaría el Cierre Z de las specs que siguen.
  for (const id of ventas.splice(0)) {
    await page.request.post(`/api/caja/tickets-celular/${id}/cancelar`, con({ motivo: 'limpieza e2e', cancelar_cobro: true })).catch(() => undefined)
  }
  const r = await page.request.get('/api/dispositivos').catch(() => undefined)
  if (r?.ok()) {
    const { dispositivos } = (await r.json()) as { dispositivos: Array<{ id: number }> }
    for (const d of dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  }
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

/** Celular vinculado con un Cajero adentro, sin service worker para poder cortar respuestas. */
async function celularDeCajero(page: Page, browser: Browser): Promise<Page> {
  await bajarCajeros(page)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const alta = await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, serviceWorkers: 'block' })
  abiertos.push(context)
  const t = await context.newPage()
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
  return t
}

/** Entra a Vender desde Más, busca el producto y lo suma; devuelve el id de la venta. */
async function ticketConUno(t: Page): Promise<number> {
  await t.getByRole('navigation', { name: 'Secciones' }).getByRole('link', { name: 'Más', exact: true }).click()
  await t.getByRole('main').getByText('Vender', { exact: true }).click()
  await t.getByRole('button', { name: 'Buscar', exact: true }).click()
  await t.getByPlaceholder('Nombre o código').fill(PRODUCTO)
  const sumado = t.waitForResponse((r) => r.url().includes('/api/caja/ticket/') && r.request().method() === 'POST')
  await t.getByRole('button', { name: `Sumar ${PRODUCTO} al ticket` }).click()
  const { venta } = (await (await sumado).json()) as { venta: { id: number } }
  ventas.push(venta.id)
  await expect(t.getByRole('main')).toContainText(PRODUCTO)
  return venta.id
}

async function preparar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarProducto(page, { nombre: PRODUCTO, precioCentavos: 250_000 })
}

/** «Cobrar» del ticket y «Cobrar» de la pantalla, en efectivo y justo. */
async function cobrarJusto(t: Page): Promise<void> {
  await t.getByRole('button', { name: 'Cobrar', exact: true }).click()
  await expect(t.getByRole('button', { name: 'Efectivo' })).toHaveAttribute('aria-pressed', 'true')
  await t.getByRole('button', { name: 'Cobrar', exact: true }).click()
}

test('celular: respuesta cortada después de cobrar muestra «Venta hecha», con un solo cobro', async ({ page, browser }) => {
  await preparar(page)
  const t = await celularDeCajero(page, browser)
  await ticketConUno(t)
  let cobros = 0
  await t.route('**/api/caja/ticket/cobrar', async (ruta) => {
    cobros++
    await ruta.fetch() // la caja cobra
    await ruta.abort('connectionreset') // y la respuesta se pierde
  })
  await cobrarJusto(t)
  await expect(t.getByRole('heading', { name: 'Venta hecha' })).toBeVisible()
  await expect(t.getByRole('main')).toContainText('$2.500,00')
  await expect(t.getByRole('button', { name: /^Cobrar/ })).toHaveCount(0)
  expect(cobros).toBe(1)
  await t.getByRole('button', { name: 'Otra venta' }).click()
  await expect(t.getByRole('main')).not.toContainText(PRODUCTO)
})

test('celular: la venta que cancela la PC se avisa al cobrar', async ({ page, browser }) => {
  await preparar(page)
  const t = await celularDeCajero(page, browser)
  const venta = await ticketConUno(t)
  const r = await page.request.post(`/api/caja/tickets-celular/${venta}/cancelar`, con({ motivo: 'sin batería' }))
  expect(r.status(), await r.text()).toBe(200)
  // Con el ticket quieto el celular no consulta: se entera al tocar «Cobrar».
  await cobrarJusto(t)
  await expect(t.getByText('La caja canceló esta venta')).toBeVisible()
  await expect(t.getByRole('heading', { name: 'Venta hecha' })).toHaveCount(0)
})
