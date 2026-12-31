// T-AND3-03. RF-79 CP-105 @AND-3: el tablero del Dueño en el celular y lo que vence para el Cajero (láminas
// docs/diseno/android/04q-pantallas.html). Lo del día se compara con el Cierre X de la PC.
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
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
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const titulo = (t: Page, nombre: string) => t.getByRole('heading', { name: nombre, exact: true, level: 1 })
const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const enlace = (t: Page, nombre: string | RegExp) => t.getByRole('main').getByRole('link', { name: nombre })
const captura = async (t: Page, nombre: string) => {
  if (process.env.CAPTURAS) await t.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png` })
}
const plata = (centavos: number) => `$${(centavos / 100).toLocaleString('es-AR', { minimumFractionDigits: 2 })}`

async function celular(page: Page, browser: Browser, quien: RegExp, pin: string): Promise<{ t: Page; context: BrowserContext }> {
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
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(pin)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return { t, context }
}

/** Una venta en efectivo en la PC. */
async function vender(page: Page, codigo: string, centavos: number): Promise<void> {
  const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo, origen: 'lector', multiplicador: 1 }))
  expect(e.ok(), await e.text()).toBe(true)
  const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: centavos, efectivo_recibido_centavos: centavos }] }))
  expect(c.ok(), await c.text()).toBe(true)
}

async function cierreX(page: Page): Promise<{ total: number; ventas: number; efectivo: number }> {
  const r = await page.request.post('/api/caja/turno/cierre-x', con({ imprimir: false }))
  expect(r.status(), await r.text()).toBe(200)
  const { resumen } = (await r.json()) as { resumen: { cantidad_ventas: number; ventas_por_medio: Array<{ medio: string; monto_centavos: number }> } }
  return {
    total: resumen.ventas_por_medio.reduce((a, m) => a + m.monto_centavos, 0),
    ventas: resumen.cantidad_ventas,
    efectivo: resumen.ventas_por_medio.find((m) => m.medio === 'EFECTIVO')?.monto_centavos ?? 0,
  }
}

test('celular: RF-79 el Dueño ve lo vendido hoy, igual al Cierre X, y lo que hay para resolver', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const codigo = `77${String(Date.now()).slice(-10)}`
  await asegurarProducto(page, { nombre: `Tablero ${sufijo()}`, precioCentavos: 485_050, codigos: [{ codigo }] })
  await vender(page, codigo, 485_050)

  const { t, context } = await celular(page, browser, /Dueño/, PIN_E2E)
  await expect(enlace(t, /^Vendido hoy · \d+ ventas?/)).toBeVisible()
  const antes = await t.locator('.vendido b').innerText()
  await captura(t, 'inicio-dueno')
  await enlace(t, /^Vendido hoy/).click()
  await expect(titulo(t, 'Hoy')).toBeVisible()
  await expect(t.locator('.placa strong')).toHaveText(antes)
  await expect(t.locator('.placa em')).toHaveText(/^Ayer a esta hora, /)
  await expect(t.getByRole('main')).toContainText('Ganancia estimada')

  // Otra venta en la PC: «Actualizar» la suma. Las demás pruebas usan el mismo servidor, así que el día puede tener más de
  // un turno: entonces el del Cierre X es «Este turno».
  await vender(page, codigo, 485_050)
  await boton(t, 'Actualizar').click()
  await expect(t.locator('.placa strong')).not.toHaveText(antes)
  const x = await cierreX(page)
  const turno = t.locator('.dato').filter({ hasText: 'Este turno' })
  const otroTurno = (await turno.count()) > 0
  await expect(otroTurno ? turno.locator('b') : t.locator('.placa strong')).toHaveText(plata(x.total))
  if (!otroTurno) {
    await expect(t.locator('.placa small')).toHaveText(`Vendido hoy · ${x.ventas} ventas`)
    await expect(t.locator('.dato').filter({ hasText: 'Efectivo' }).locator('b')).toHaveText(plata(x.efectivo))
  }
  await captura(t, 'dia')
  // Ni el efectivo del cajón ni nada que se salga de la pantalla.
  await expect(t.getByRole('main')).not.toContainText(/esperado|en la caja/i)
  expect(await t.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)

  // Sin conexión queda lo último, con su hora; no queda guardado en el teléfono.
  const visto = await t.locator('.placa strong').innerText()
  await context.setOffline(true)
  await boton(t, 'Actualizar').click()
  await expect(t.getByText(/^Visto a las \d\d:\d\d$/)).toBeVisible()
  await expect(t.locator('.placa strong')).toHaveText(visto)
  await boton(t, 'Volver').click()
  await expect(enlace(t, /^Vendido hoy · visto a las \d\d:\d\d/)).toBeVisible()
  await captura(t, 'inicio-sin-red')
  await enlace(t, /^Vendido hoy/).click()
  await expect(t.getByRole('main')).toContainText('Ganancia estimada')
  const guardado = await t.evaluate(async () => {
    const filas: unknown[] = [{ ...localStorage }, { ...sessionStorage }]
    for (const { name } of await indexedDB.databases()) {
      const db = await new Promise<IDBDatabase>((ok, mal) => {
        const p = indexedDB.open(name!)
        p.onsuccess = () => ok(p.result)
        p.onerror = () => mal(p.error)
      })
      for (const tabla of Array.from(db.objectStoreNames))
        filas.push(
          await new Promise((ok, mal) => {
            const p = db.transaction(tabla).objectStore(tabla).getAll()
            p.onsuccess = () => ok(p.result)
            p.onerror = () => mal(p.error)
          }),
        )
      db.close()
    }
    return JSON.stringify(filas)
  })
  expect(guardado).not.toMatch(/hoy_centavos|hoyCentavos|sinCosto/)

  // Al volver la conexión, y al volver a la app, se lee solo: acá y en el Inicio.
  const hoy = t.locator('.placa strong')
  const enInicio = t.locator('.vendido b')
  const volverALaApp = () => t.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  await vender(page, codigo, 485_050)
  await context.setOffline(false)
  await expect(hoy).not.toHaveText(visto, { timeout: 40_000 })
  const segundo = await hoy.innerText()
  await vender(page, codigo, 485_050)
  await volverALaApp()
  await expect(hoy).not.toHaveText(segundo)
  const tercero = await hoy.innerText()
  await boton(t, 'Volver').click()
  await expect(enInicio).toHaveText(tercero)
  await vender(page, codigo, 485_050)
  await volverALaApp()
  await expect(enInicio).not.toHaveText(tercero)

  // Al cambiar de persona se olvida: si al entrar no contesta, no queda lo de antes.
  await t.goto('/#/mas')
  await boton(t, 'Cambiar de persona').click()
  await expect(titulo(t, '¿Quién sos?')).toBeVisible()
  await t.route('**/api/celular/tablero', (r) => r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'No se pudo.' } } }))
  await t.getByRole('radio').filter({ hasText: /Dueño/ }).first().click()
  await t.getByLabel(/^PIN de /).fill(PIN_E2E)
  await t.keyboard.press('Enter')
  await t.goto('/#/inicio')
  await expect(boton(t, 'Probar de nuevo')).toBeVisible()
  await expect(t.locator('.vendido')).toHaveCount(0)
})

test('celular: RF-79 CP-105 el Cajero ve lo que vence, sin plata, y no entra al día', async ({ page, browser }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const cajero = 'Cajero' + Array.from({ length: 8 }, () => 'abcdefghij'[sufijo() % 10]).join('')
  const alta = await page.request.post('/api/usuarios', con({ nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const nombre = `Yogur vence ${sufijo()}`
  const id = await asegurarProducto(page, { nombre, precioCentavos: 190_000 })
  const manana = new Date(Date.now() + 86_400_000).toLocaleDateString('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' })
  const v = await page.request.put(`/api/productos/${id}/vencimiento`, con({ vence_el: manana }))
  expect(v.ok(), await v.text()).toBe(true)

  const { t } = await celular(page, browser, new RegExp(cajero), PIN_CAJERO)
  await expect(enlace(t, /por vencer/)).toBeVisible()
  await expect(t.getByRole('main')).not.toContainText('$')
  await expect(t.getByRole('main')).not.toContainText('Vendido hoy')
  await captura(t, 'inicio-cajero')
  await enlace(t, /por vencer/).click()
  await expect(titulo(t, 'Por vencer')).toBeVisible()
  await expect(enlace(t, new RegExp(nombre))).toContainText('Vence mañana')
  await captura(t, 'por-vencer')
  await enlace(t, new RegExp(nombre)).click()
  await expect(titulo(t, 'Producto')).toBeVisible()
  await expect(t.getByRole('main')).toContainText(nombre)
  await boton(t, 'Volver').click()
  await expect(titulo(t, 'Por vencer')).toBeVisible()

  await t.evaluate(() => {
    location.hash = '#/inicio/hoy'
  })
  await expect(titulo(t, 'El Molino')).toBeVisible()
  await expect(t.getByRole('main')).not.toContainText('Vendido hoy')
  await page.request.put(`/api/productos/${id}/vencimiento`, con({ vence_el: null }))
})
