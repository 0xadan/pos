// T-AND1-03. HU-23 @AND-1 RF-82 RF-83 RN-24 CP-56: el asistente desde el celular del Dueño (láminas
// docs/diseno/android/04b-pantallas.html y 04j-pantallas.html). Backend real con POS_LLM=falso.
import { expect, test, type BrowserContext, type Page } from '@playwright/test'
import { EAN_COCA, ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarCocaCola, asegurarTurnoAbierto } from './ayudas'
import { pngUnico } from './ayudas-asistente'

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const sufijo = () => Math.floor(Math.random() * 1_000_000)
const PREGUNTA = '¿Cuánto se vendió hoy por medio de pago?'

const abiertos: BrowserContext[] = []

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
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
  await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E })).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

async function celularDelDueno(page: Page, browser: import('@playwright/test').Browser): Promise<Page> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 772 }, hasTouch: true, isMobile: true, locale: 'es-AR' })
  abiertos.push(context)
  const t = await context.newPage()
  t.setDefaultTimeout(15_000)
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  expect(codigo.status()).toBe(201)
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill(`Celular e2e ${sufijo()}`)
  await t.getByRole('button', { name: 'Vincular', exact: true }).click()
  await t.getByRole('button', { name: 'Seguir sin instalar' }).click()
  await t.getByRole('radio', { name: /Dueño/ }).click()
  await t.getByLabel(/^PIN de /).fill(PIN_E2E)
  await t.keyboard.press('Enter')
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toBeVisible()
  return t
}

const captura = async (t: Page, nombre: string) => {
  if (process.env.CAPTURAS) await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}

test('celular: HU-23 @AND-1 lo vendido hoy por medio de pago coincide con el informe de la PC', async ({ page, browser }) => {
  await asegurarCocaCola(page)
  await asegurarTurnoAbierto(page)
  const ticket = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN_COCA, origen: 'lector', multiplicador: 1 }))
  expect(ticket.ok(), await ticket.text()).toBe(true)
  const total = ((await (await page.request.get('/api/caja/ticket')).json()) as { venta: { total_final_centavos: number } }).venta.total_final_centavos
  const cobro = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: total, efectivo_recibido_centavos: total }] }))
  expect(cobro.ok(), await cobro.text()).toBe(true)

  const t = await celularDelDueno(page, browser)
  const errores: string[] = []
  t.on('pageerror', (e) => errores.push(e.message))
  t.on('console', (m) => m.type() === 'error' && errores.push(m.text()))
  await t.getByRole('link', { name: 'Preguntale al asistente' }).click()
  await expect(t.getByRole('heading', { name: 'Asistente' })).toBeVisible()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toHaveCount(0)
  await expect(t.getByText(/^Te quedan? \d+ de \d+ consultas hoy\.$/)).toBeVisible()
  await captura(t, 'vacio')
  await t.getByRole('button', { name: 'Vendido hoy por medio de pago' }).click()
  const respuesta = t.getByTestId('asistente-respuesta')
  await expect(respuesta).toBeVisible()
  await expect(t.locator('.globo.yo')).toHaveText(PREGUNTA)

  // El día del local, no el del navegador.
  const hoy = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
  const informe = (await (await page.request.get(`/api/informes/ventas?desde=${hoy}&hasta=${hoy}`)).json()) as { medios: Array<{ medio: string; monto_centavos: number }> }
  const efectivo = informe.medios.find((m) => m.medio === 'EFECTIVO')!.monto_centavos
  expect(efectivo).toBeGreaterThanOrEqual(total)
  const escrito = '$' + new Intl.NumberFormat('es-AR', { minimumFractionDigits: 2 }).format(efectivo / 100)
  const fila = respuesta.locator('.dato').filter({ hasText: 'Efectivo' })
  await expect(fila).toContainText(escrito)
  await captura(t, 'respuesta')

  await t.getByRole('button', { name: /^Datos usados: ventas · / }).click()
  const hoja = t.getByRole('dialog', { name: 'Datos usados' })
  await expect(hoja).toContainText('Por medio de pago')
  await expect(hoja).not.toContainText(/centavos|EFECTIVO/)
  await t.waitForTimeout(process.env.CAPTURAS ? 400 : 0)
  await captura(t, 'datos')
  await hoja.getByRole('button', { name: 'Cerrar' }).click()

  // La misma conversación, desde el historial; y se puede empezar otra.
  await t.getByRole('button', { name: 'Ver conversaciones anteriores' }).click()
  const anteriores = t.getByRole('dialog', { name: 'Conversaciones' })
  await t.waitForTimeout(process.env.CAPTURAS ? 400 : 0)
  await captura(t, 'anteriores')
  await anteriores.getByRole('button', { name: 'Empezar otra' }).click()
  await expect(respuesta).toHaveCount(0)
  await t.getByRole('button', { name: 'Ver conversaciones anteriores' }).click()
  await anteriores.getByRole('button', { name: new RegExp(PREGUNTA.replace('?', '\\?')) }).first().click()
  await expect(fila).toContainText(escrito)

  // Escrita a mano: no cambia nada (RN-24).
  await t.getByLabel('Tu pregunta').fill('subí 10% el aceite')
  await t.getByRole('button', { name: 'Enviar la pregunta' }).click()
  await expect(respuesta.last()).toContainText('No puedo cambiar nada')
  await expect(t.getByLabel('Tu pregunta')).toHaveValue('')
  await t.getByRole('button', { name: 'Volver' }).click()
  await expect(t.getByRole('navigation', { name: 'Secciones' })).toBeVisible()
  expect(errores).toEqual([])
})

test('celular: RF-83 «cargala» deja la compra para revisar en la PC', async ({ page, browser }) => {
  const nombre = `Proveedor celular ${sufijo()}`
  const p = await page.request.post('/api/proveedores', con({ nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(p.status(), await p.text()).toBe(201)
  const t = await celularDelDueno(page, browser)
  await t.goto(`${REMOTO}/#/asistente`)
  await expect(t.getByRole('button', { name: 'Adjuntar la foto de una boleta' })).toBeEnabled()
  await t.getByTestId('asistente-foto').setInputFiles({ name: 'boleta.png', mimeType: 'image/png', buffer: pngUnico() })
  await expect(t.getByLabel('Tu pregunta')).toHaveValue('Cargala')
  // Sin proveedor no se manda.
  await expect(t.getByLabel('Boleta de').locator('option', { hasText: nombre })).toHaveCount(1)
  await t.getByRole('button', { name: 'Enviar la pregunta' }).click()
  await expect(t.getByTestId('asistente-aviso')).toContainText('Elegí el proveedor.')
  await t.getByLabel('Boleta de').selectOption({ label: nombre })
  await captura(t, 'foto')
  await t.getByRole('button', { name: 'Enviar la pregunta' }).click()
  const respuesta = t.getByTestId('asistente-respuesta')
  await expect(respuesta).toContainText('Compra a revisar')
  await expect(respuesta).toContainText('Revisala en la PC, en Compras.')
  await expect(t.getByRole('button', { name: /^Datos usados/ })).toHaveCount(0)
  await expect(t.getByText(/consultas y \d+ lecturas? de boleta hoy\.$/)).toBeVisible()
  await expect(t.getByLabel('Boleta de')).toHaveCount(0)
  await captura(t, 'compra')
})

test('celular: sin conexión con el local el asistente avisa y vuelve solo', async ({ page, browser }) => {
  const t = await celularDelDueno(page, browser)
  await t.goto(`${REMOTO}/#/asistente`)
  await expect(t.getByText('¿Qué querés saber?')).toBeVisible()
  await t.getByLabel('Tu pregunta').fill('¿Qué fue lo más vendido?')
  // Se corta justo al preguntar: la pregunta queda escrita.
  await t.route('**/api/asistente/mensajes', (r) => r.abort())
  await t.getByRole('button', { name: 'Enviar la pregunta' }).click()
  await expect(t.getByTestId('asistente-aviso')).toContainText('Sin conexión con el local.')
  await expect(t.getByLabel('Tu pregunta')).toHaveValue('¿Qué fue lo más vendido?')
  await captura(t, 'corte')
  await t.unroute('**/api/asistente/mensajes')
  await t.getByRole('button', { name: 'Probar de nuevo' }).click()
  await expect(t.getByTestId('asistente-respuesta')).toBeVisible()
})
