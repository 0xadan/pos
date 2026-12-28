// T-PC5-08 tanda 1: la conciliación del mes contra el backend real (POS_MP=falso, POS_ARCA=falso). RF-89, HU-12 @PC-5,
// CP-68, CP-69, RN-21. Un cobro de la cuenta MP falsa se factura por API (CAE falso) y otro queda sin factura; la
// pantalla muestra lo que da GET /api/fiscal/conciliacion y las descargas son las del contador.
// Pendiente de las tandas 2 y 3: la fila resaltada de Cobros recibidos y Alt+T con la venta.
import { readFileSync } from 'node:fs'
import { expect, test, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, ORIGEN, PIN_E2E, abrirEmparejada, tituloCaja } from './ayudas'
import { bajarCajeros } from './ayudas'
import { actualizarCobros, borrarCuentaMP, crearCuentaMPConCobros, elegirRubroAlmacen, facturarCobroPorApi, leerZip, mesActualBA } from './ayudas-conciliacion'
import { formatearPantalla } from '../src/lib/dinero'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface CuitApi {
  cuit: string
  facturado_centavos: number
  cobrado_digital_centavos: number
}
interface ConciliacionApi {
  cuits: CuitApi[]
  inconsistencias: Array<{ tipo: string; cuit: string; cobro_recibido_id: number | null; monto_centavos: number; acciones: string[] }>
}

async function leerConciliacion(page: Page, mes: string): Promise<ConciliacionApi> {
  const r = await page.request.get(`/api/fiscal/conciliacion?mes=${mes}`)
  expect(r.status(), await r.text()).toBe(200)
  return (await r.json()) as ConciliacionApi
}

const nuevoUid = () => String(Date.now())

test('HU-12 con datos reales, CP-69 y Esc', async ({ page }) => {
  test.setTimeout(120_000)
  // F-053: el mes se calcula al correr la prueba, no al cargar el archivo (la corrida puede cruzar de mes).
  const MES = mesActualBA()
  await abrirEmparejada(page)
  const uid = nuevoUid()
  const id = await crearCuentaMPConCobros(page, `MP Conc ${uid}`, `TEST-usuario-${uid}-recibidos-1`)
  try {
    await elegirRubroAlmacen(page, id)
    await actualizarCobros(page)
    const lista = await page.request.get('/api/cobros-recibidos')
    const { cobros } = (await lista.json()) as { cobros: Array<{ id: number; cuenta_cobro_id: number; monto_centavos: number; estado: string }> }
    const mios = cobros.filter((c) => c.cuenta_cobro_id === id)
    expect(mios.length).toBeGreaterThan(1)
    const aFacturar = mios.find((c) => c.monto_centavos === 350_000)
    expect(aFacturar, JSON.stringify(mios)).toBeTruthy()
    await facturarCobroPorApi(page, aFacturar!.id)
    // El worker fiscal emite después: se espera a que el facturado del CUIT incluya el cobro.
    await expect(async () => {
      const c = (await leerConciliacion(page, MES)).cuits.find((x) => x.cuit === CUIT_FACTURABLE)
      expect(c?.facturado_centavos ?? 0).toBeGreaterThanOrEqual(350_000)
    }).toPass({ timeout: 25_000 })
    // Otras specs del mismo backend pueden seguir emitiendo: se espera a que la conciliación deje de moverse.
    let previa = ''
    await expect(async () => {
      const ahora = JSON.stringify(await leerConciliacion(page, MES))
      const quieta = ahora === previa
      previa = ahora
      await page.waitForTimeout(800)
      expect(quieta).toBe(true)
    }).toPass({ timeout: 25_000, intervals: [0] })
    const api = await leerConciliacion(page, MES)
    const cuitApi = api.cuits.find((x) => x.cuit === CUIT_FACTURABLE)!
    const sinFactura = api.inconsistencias.find((i) => i.cuit === CUIT_FACTURABLE && i.tipo === 'cobro_sin_factura' && mios.some((m) => m.id === i.cobro_recibido_id))
    expect(sinFactura, JSON.stringify(api.inconsistencias)).toBeTruthy()

    // HU-12: la tarjeta muestra lo que calcula el backend.
    await page.goto(`/#/conciliacion/${MES}`)
    await expect(page.getByRole('heading', { name: 'Cobros', exact: true, level: 1 })).toBeVisible()
    const tarjeta = page.locator(`[data-testid="tarjeta-cuit"][data-cuit="${CUIT_FACTURABLE}"]`)
    await expect(tarjeta).toBeVisible()
    await expect(tarjeta.getByTestId('cuit-facturado')).toHaveText(formatearPantalla(cuitApi.facturado_centavos))
    await expect(tarjeta.getByTestId('cuit-cobrado')).toHaveText(formatearPantalla(cuitApi.cobrado_digital_centavos))
    // Por el id del cobro: con la suite entera otras specs dejan cobros del mismo monto en el mismo CUIT.
    const fila = page.locator(`[data-testid="fila-inconsistencia"][data-cobro="${sinFactura!.cobro_recibido_id}"]`).filter({ has: page.locator('[data-testid="accion-facturar"]') })
    await expect(fila).toContainText(`Cobro en MP Conc ${uid}`)
    await expect(fila.getByTestId('accion-facturar')).toBeVisible()
    await expect(fila.getByRole('button')).toHaveText('Ir a Cobros')

    // CP-69: el CSV del CUIT con lo facturado («Planilla», con el CUIT elegido arriba).
    await page.getByTestId('conciliacion-cuits').selectOption(CUIT_FACTURABLE)
    await expect(page.getByTestId('tarjeta-cuit')).toHaveCount(1)
    const [csv] = await Promise.all([page.waitForEvent('download'), page.getByTestId('cuit-csv').click()])
    expect(csv.suggestedFilename()).toBe(`comprobantes-${CUIT_FACTURABLE}-${MES}.csv`)
    const textoCsv = readFileSync((await csv.path())!, 'utf8')
    expect(textoCsv).toContain('3500')
    await expect(page.getByTestId('cuit-csv')).toHaveText('✓ Descargado')
    await page.getByTestId('conciliacion-cuits').selectOption('')
    await expect(page).toHaveURL(new RegExp(`#/conciliacion/${MES}$`))

    // CP-69: el paquete del mes, dos veces, con los mismos bytes.
    const bajar = async (): Promise<{ nombre: string; datos: Buffer }> => {
      const [d] = await Promise.all([page.waitForEvent('download'), page.getByTestId('boton-paquete').click()])
      return { nombre: d.suggestedFilename(), datos: readFileSync((await d.path())!) }
    }
    const p1 = await bajar()
    await expect(page.getByTestId('boton-paquete')).toHaveText('✓ Descargado')
    await expect(page.getByTestId('boton-paquete')).toHaveText('Descargar el paquete para el contador', { timeout: 10_000 })
    const p2 = await bajar()
    expect(p1.nombre).toBe(`paquete-contador-${MES}.zip`)
    expect(p2.nombre).toBe(p1.nombre)
    expect(p2.datos.equals(p1.datos)).toBe(true)
    const entradas = leerZip(p1.datos)
    const nombres = entradas.map((e) => e.nombre)
    expect(nombres).toContain(`comprobantes-${CUIT_FACTURABLE}-${MES}.csv`)
    expect(nombres).toContain(`resumen-${MES}.csv`)
    expect(nombres).toContain(`inconsistencias-${MES}.csv`)
    const resumen = entradas.find((e) => e.nombre === `resumen-${MES}.csv`)!.datos.toString('utf8')
    const lineaCuit = resumen.split(/\r?\n/).find((l) => l.includes(CUIT_FACTURABLE))
    expect(lineaCuit, resumen).toBeTruthy()
    expect(lineaCuit).toContain(String(cuitApi.facturado_centavos / 100))

    // HU-12 (tanda 2): «Facturar ›» abre Cobros recibidos en ese cobro, resaltado y sin ejecutar nada.
    const antes = await (await page.request.get('/api/cobros-recibidos')).json()
    // La lista de la pantalla puede ir filtrada por CUIT u ordenada distinto a la de la API: se ubica la fila por el id del cobro.
    const propia = fila
    await propia.getByTestId('accion-facturar').click()
    await expect(page).toHaveURL(/\/#\/cobros-recibidos\/\d+$/)
    expect(page.url().endsWith(`/#/cobros-recibidos/${sinFactura!.cobro_recibido_id}`)).toBe(true)
    const elegida = page.locator('[data-testid="fila-cobro-recibido"][data-elegida="true"]')
    await expect(elegida).toHaveCount(1)
    await expect(elegida).toContainText(formatearPantalla(sinFactura!.monto_centavos))
    await expect(elegida).toBeInViewport()
    expect(await (await page.request.get('/api/cobros-recibidos')).json()).toEqual(antes)
    await page.getByRole('heading', { level: 1 }).click() // fuera de todo campo: en un campo el primer Esc solo suelta el foco
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/#\/cobros-recibidos$/)
    await expect(page.locator('[data-elegida="true"]')).toHaveCount(0)
    await page.goto(`/#/conciliacion/${MES}`)

    // Esc desde la pantalla vuelve a la caja.
    await page.getByRole('heading', { level: 1 }).click() // fuera de todo campo: en un campo el primer Esc solo suelta el foco
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/#\/$/)
    await expect(tituloCaja(page)).toBeVisible()
  } finally {
    await borrarCuentaMP(page, id)
  }
})

test('Permisos: el Cajero no ve la pestaña «Conciliación del mes» y #/conciliacion lo devuelve a la caja', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/[0-9]/g, 'x')}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  const duenos = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = duenos.usuarios.find((u) => u.rol === 'DUENO')!.id
  try {
    const o = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))
    expect(o.status(), await o.text()).toBe(200)
    await page.goto('/#/cobros-recibidos')
    await page.reload()
    await expect(page.getByTestId('nav-gestion-cobros-recibidos')).toBeVisible()
    await expect(page.getByTestId('pestana-conciliacion')).toHaveCount(0)
    await page.goto('/#/conciliacion')
    await expect(page).toHaveURL(/\/#\/$/)
    await expect(tituloCaja(page)).toBeVisible()
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})

test('El Dueño ve la pestaña «Conciliación del mes» y entra con el mes por defecto', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/cobros-recibidos')
  await page.getByTestId('pestana-conciliacion').click()
  await expect(page.getByRole('heading', { name: 'Cobros', exact: true, level: 1 })).toBeVisible()
  await expect(page).toHaveURL(/#\/conciliacion\/\d{4}-\d{2}$/)
  await expect(page.getByTestId('conciliacion-mes')).toHaveValue(/^\d{4}-\d{2}$/)
})
