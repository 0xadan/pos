// T-AND2-03 tanda 4. RF-78 RF-41 RN-27 CP-108 @AND-2: la compra encargada, vista desde la PC (láminas
// propuestas-2026-12-30-compra-encargada). El celular de quien compra es otro contexto; la IA se intercepta: nunca Gemini.
import { readFileSync } from 'node:fs'
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, asegurarProducto, bajarCajeros } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const PIN_CAJERO = '4321'
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64')
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const abiertos: BrowserContext[] = []

test.afterEach(async ({ page }) => {
  for (const c of abiertos.splice(0)) await c.close()
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  const r = await page.request.get('/api/dispositivos').catch(() => null)
  if (r?.ok()) for (const d of ((await r.json()) as { dispositivos: { id: number }[] }).dispositivos) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
  await bajarCajeros(page).catch(() => undefined)
  await page.request.post('/api/operador/salir', con({})).catch(() => undefined)
})

const boton = (t: Page, nombre: string) => t.getByRole('button', { name: nombre, exact: true })
const cifras = (n: number) => Array.from(String(n), (d) => 'abcdefghij'[Number(d)]).join('')
/** Para comparar con las láminas, a 1920 y a 1366: `POS_E2E_CAPTURAS=<carpeta>`. */
const captura = async (t: Page, nombre: string): Promise<void> => {
  if (!process.env.POS_E2E_CAPTURAS) return
  await t.screenshot({ path: `${process.env.POS_E2E_CAPTURAS}/${nombre}-1920.png` })
  await t.setViewportSize({ width: 1366, height: 768 })
  await t.screenshot({ path: `${process.env.POS_E2E_CAPTURAS}/${nombre}-1366.png` })
  await t.setViewportSize({ width: 1024, height: 768 })
  await t.screenshot({ path: `${process.env.POS_E2E_CAPTURAS}/${nombre}-1024.png` })
  await t.setViewportSize({ width: 1920, height: 1080 })
}

async function crear(page: Page, ruta: string, data: object): Promise<number> {
  const r = await page.request.post(ruta, con(data))
  expect(r.status(), `${ruta}: ${await r.text()}`).toBe(201)
  const j = (await r.json()) as Record<string, unknown>
  return (j.id ?? Object.values(j).map((x) => (x as { id?: number } | null)?.id).find((x) => x !== undefined)) as number
}

async function entrarEnElCelular(page: Page, browser: Browser, quien: string): Promise<Page> {
  const context = await browser.newContext({ baseURL: REMOTO, viewport: { width: 360, height: 800 }, hasTouch: true, isMobile: true })
  abiertos.push(context)
  const t = await context.newPage()
  const codigo = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
  await t.goto(((await codigo.json()) as { enlace: string }).enlace)
  await t.getByLabel('Nombre de este celular').fill('Celular e2e')
  await boton(t, 'Vincular').click()
  await boton(t, 'Seguir sin instalar').click()
  await t.getByRole('radio').filter({ hasText: quien }).first().click()
  await t.getByLabel(/^PIN de /).fill(PIN_CAJERO)
  await t.keyboard.press('Enter')
  await expect(t.locator('.franja')).toHaveText(/^Al día · datos de /)
  return t
}

test('CP-108: se da el permiso, se manda la compra, se la sigue y se lee la boleta contra lo que anotó', async ({ page, browser }) => {
  test.setTimeout(180_000)
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const n = Math.floor(Math.random() * 1_000_000)
  const [aceite, sal] = [`Aceite Natura ${n}`, `Sal fina ${n}`]
  // El costo queda en la mitad del precio: $2.410 y $500.
  const ids = [await asegurarProducto(page, { nombre: aceite, precioCentavos: 482_000 }), await asegurarProducto(page, { nombre: sal, precioCentavos: 100_000 })]
  const cajero = `Marta${cifras(n)}`
  await crear(page, '/api/usuarios', { nombre: cajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E })
  const proveedor = `Maxiconsumo ${n}`
  const proveedorId = await crear(page, '/api/proveedores', { nombre: proveedor, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })
  const pedido = await crear(page, '/api/pedidos', {
    proveedor_id: proveedorId,
    incluye_costos: false,
    items: [
      { producto_id: ids[0], cantidad_milesimas: 24_000, unidades_por_pack: 12, motivo: 'SE_ACABO' },
      { producto_id: ids[1], cantidad_milesimas: 6_000, unidades_por_pack: 6, motivo: 'QUEDA_POCO' },
    ],
  })

  // El permiso (RN-21) se da en Usuarios; sin él, no aparece para mandarle la compra.
  await page.goto(`/#/compras/reposicion/pedidos/${pedido}`)
  await expect(page.getByTestId('pedido-item')).toHaveCount(2)
  await expect(page.getByTestId('pedido-item').first()).toContainText('Se acabó')
  await captura(page, 'borrador')
  await page.getByTestId('pedido-mandar-celular').click()
  const modal = page.getByTestId('modal-mandar-compra')
  await expect(modal.getByTestId('mandar-sin-nadie')).toBeVisible()
  await expect(modal).not.toContainText(cajero)
  await captura(page, 'mandar-sin-nadie')
  await modal.getByRole('link', { name: 'Ir a Usuarios' }).click()
  await boton(page, 'Poner el PIN').click()
  await page.getByRole('dialog').locator('input').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await page.getByTestId('usuario-fila').filter({ hasText: cajero }).click()
  await page.getByRole('switch', { name: 'Hacer las compras' }).click()
  await captura(page, 'permiso')
  await page.getByTestId('usuario-permisos-guardar').click()
  // Hasta que la pantalla lo confirma hay cambios sin guardar, y salir de Usuarios se frena a preguntar.
  await expect(page.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  await expect
    .poll(async () => ((await (await page.request.get('/api/pedidos/encargo/opciones')).text()).includes(cajero)))
    .toBe(true)

  await page.goto(`/#/compras/reposicion/pedidos/${pedido}`)
  // El efectivo que se le da no sale de la caja (RN-27, CP-108): se anota cuánto hay antes de mandarla.
  const turno = (await (await page.request.get('/api/caja/turno')).json()) as { turno: unknown }
  if (!turno.turno) expect((await page.request.post('/api/caja/turno/apertura', con({ fondo_fijo_centavos: 2_000_000 }))).ok()).toBe(true)
  const enCajon = async (): Promise<number> => ((await (await page.request.post('/api/caja/turno/efectivo-en-cajon', con({ pin: PIN_E2E }))).json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
  const antes = await enCajon()
  expect(antes).toBeGreaterThanOrEqual(0)

  await page.getByTestId('pedido-mandar-celular').click()
  await expect(modal.getByTestId('mandar-tope')).toBeFocused()
  await modal.getByRole('button', { name: cajero }).or(modal.getByRole('radio', { name: cajero })).click()
  await modal.getByTestId('mandar-tope').fill('100000')
  await modal.getByTestId('mandar-efectivo').fill('80000')
  await modal.getByTestId('mandar-consultar').fill('10')
  await captura(page, 'mandar')
  await modal.getByTestId('mandar-confirmar').click()

  await expect(page.getByTestId('pedido-insignia-estado')).toHaveText(new RegExp(`^Lo tiene ${cajero} en el celular desde hoy \\d\\d:\\d\\d\\.$`))
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Respondió 0 de 2.')

  // Lo que responde en el celular aparece solo en la PC.
  const t = await entrarEnElCelular(page, browser, cajero)
  await boton(t, 'Empezar la compra').click()
  await t.getByRole('button', { name: new RegExp(aceite) }).click()
  const hoja = t.getByRole('dialog')
  await hoja.getByLabel('¿Cuánto sale hoy el bulto?').fill('34200')
  await hoja.getByRole('button', { name: 'Lo llevo igual' }).click()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Respondió 1 de 2.', { timeout: 40_000 })
  await expect(page.getByTestId('encargo-lleva')).toHaveText('$68.400')
  const filaAceite = page.getByTestId('encargo-renglon').filter({ hasText: aceite })
  await expect(filaAceite).toContainText('$34.200')
  await expect(page.getByTestId('encargo-renglon').filter({ hasText: sal })).toContainText('Sin responder')
  await captura(page, 'en-el-celular')

  // La foto llega después del cierre: la primera vez que la PC ve la compra terminada, todavía sin fotos.
  let sinFotos = 0
  await page.route('**/api/pedidos/*/encargo', async (r) => {
    const res = await r.fetch()
    const j = (await res.json()) as { cierre: unknown; fotos: unknown[] }
    if (j.cierre !== null && sinFotos === 0) {
      sinFotos++
      j.fotos = []
    }
    await r.fulfill({ response: res, json: j })
  })

  await boton(t, 'Terminar').click()
  await boton(t, 'Marcar como «No había»').click()
  await t.getByTestId('foto-boleta').setInputFiles({ name: 'boleta.png', mimeType: 'image/png', buffer: PNG })
  await expect(t.getByText('1 foto sacada')).toBeVisible()
  await boton(t, 'Terminé la compra').click()

  // Terminada: rendición sin caja y la foto (RN-27, RF-41).
  await expect(page.getByTestId('pedido-insignia-estado')).toHaveText(new RegExp(`^${cajero} terminó la compra hoy \\d\\d:\\d\\d\\.$`), { timeout: 40_000 })
  await expect(page.getByTestId('encargo-gastado')).toHaveText('$68.400')
  await expect(page.getByTestId('encargo-vuelto')).toHaveText('$11.600')
  await expect(page.getByTestId('encargo-panel')).toContainText('No mueve la caja.')
  await expect(filaAceite).toContainText('$28.920')
  await expect(filaAceite).toContainText('18 %')
  // La foto aparece sola, sin volver a entrar.
  await expect(page.getByTestId('encargo-hoja')).toHaveCount(1, { timeout: 45_000 })
  expect(sinFotos).toBe(1)
  await page.unroute('**/api/pedidos/*/encargo')
  await expect(page.getByTestId('encargo-leer-boleta')).toHaveText('Leer la boleta')
  expect(await enCajon()).toBe(antes)
  // En la pantalla más chica con tres columnas el nombre del producto se sigue leyendo.
  await page.setViewportSize({ width: 1366, height: 768 })
  expect((await filaAceite.getByText(aceite).boundingBox())!.width).toBeGreaterThan(110)
  await page.setViewportSize({ width: 1920, height: 1080 })
  await captura(page, 'terminada')
  await page.getByTestId('encargo-ver-hoja').click()
  await expect(page.getByTestId('encargo-hoja-grande').getByRole('img')).toBeVisible()
  await boton(page, 'Volver').click()

  // «Leer la boleta» deja todo puesto y no manda nada hasta que se aprieta ahí.
  let lecturas = 0
  const base = (JSON.parse(readFileSync('src/lib/fixtures/boletaLectura.json', 'utf8')) as { lectura: Record<string, unknown> & { lineas: Record<string, unknown>[] } }).lectura
  const linea = base.lineas[0]!
  await page.route('**/api/compras/boleta/leer*', async (r) => {
    lecturas++
    await r.fulfill({
      json: {
        ...base,
        proveedor_id: proveedorId,
        lineas: [
          {
            ...linea,
            descripcion: 'ACEITE NATURA',
            cantidad_milesimas: 24_000,
            precio_costo_centavos: 290_000,
            producto: { ...(linea.producto as object), id: ids[0], nombre: aceite },
            propuesta: { ...(linea.propuesta as object), cantidad_milesimas: 24_000, costo_unitario_centavos: 290_000 },
            revision: { ...(linea.revision as object), producto_id: ids[0], costo_nuevo_centavos: 290_000 },
          },
        ],
      },
    })
  })
  await page.route('**/api/ia/uso*', (r) => r.continue())
  await crearClave(page)
  try {
    await page.getByTestId('encargo-leer-boleta').click()
    await expect(page.getByRole('heading', { name: 'Leer una boleta con IA' })).toBeVisible()
    await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
    await expect(page.getByLabel('Proveedor', { exact: true }).locator('option:checked')).toHaveText(proveedor)
    expect(lecturas).toBe(0)
    await page.getByTestId('leer-boleta').click()
    await page.getByTestId('pasar-compra').click()
    const diferencias = page.getByTestId('encargo-diferencias')
    await expect(diferencias).toContainText(`1 diferencia con lo que anotó ${cajero}`)
    await expect(diferencias.getByRole('listitem')).toHaveText([`${aceite}: anotó $2.850 cada uno y la boleta dice $2.900.`])
    expect(lecturas).toBe(1)
    await captura(page, 'contra-lo-respondido')

    // Recalcular los impuestos no vuelve a pedir lo que anotó.
    let pedidas = 0
    page.on('request', (r) => {
      if (new URL(r.url()).pathname === `/api/pedidos/${pedido}/encargo`) pedidas++
    })
    const calculo = page.waitForResponse((r) => r.request().method() === 'POST' && /impuestos|costo/.test(new URL(r.url()).pathname))
    await page.getByTestId('costo-modo').selectOption('SUMAR')
    await calculo
    await expect(diferencias).toBeVisible()
    // Lo que se pidiera de nuevo saldría enseguida.
    await page.waitForTimeout(1_000)
    expect(pedidas).toBe(0)
  } finally {
    await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E }))
  }

  // Con esa boleta sin terminar, leer de nuevo no la pisa.
  await page.goto(`/#/compras/reposicion/pedidos/${pedido}`)
  await page.getByTestId('encargo-leer-boleta').click()
  await expect(page.getByTestId('encargo-error-boleta')).toContainText('Hay otra boleta sin terminar.')
  expect(lecturas).toBe(1)

  // «Llegó» vuelve a consultar antes de cargar: acá la pantalla se quedó con la compra sin responder.
  let viejas = 0
  await page.route('**/api/pedidos/*/encargo', async (r) => {
    const res = await r.fetch()
    const j = (await res.json()) as { respondidos: number; cierre: unknown; renglones: { respuesta: unknown }[] }
    if (viejas === 0) {
      viejas++
      Object.assign(j, { respondidos: 0, cierre: null, renglones: j.renglones.map((x) => ({ ...x, respuesta: null })) })
    }
    await r.fulfill({ response: res, json: j })
  })
  await page.reload()
  await expect(page.getByTestId('pedido-enviado-estado')).toContainText('Respondió 0 de 2.')
  await page.getByTestId('pedido-llego').click()
  // Solo el aceite: la sal no había.
  await expect(page.getByText(`Es lo que anotó ${cajero}`)).toBeVisible()
  await expect(page.getByText(sal)).toHaveCount(0)
})

async function crearClave(page: Page): Promise<void> {
  const r = await page.request.put('/api/ia/clave', con({ clave: 'clave-falsa-de-prueba-e2e', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(204)
}
