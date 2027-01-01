// T-NUE-133 (propuesta 0132, ADR 0130): Cobros › «Lotes de tarjeta». RN-22, RF-75, RN-21, RN-15, HU-12 @PC-5, CP-93. Backend
// real con adaptadores falsos: los lotes salen de ventas con tarjeta a mano y de Cierres Z hechos por API.
//
// Contrato de pantalla: pestana-lotes-tarjeta; lotes-vista-{por-controlar|controlados}, tabla-lotes, lote-fila; ficha-lote con
// lote-cierre, lote-esperado, lote-total, lote-diferencia, lote-nota, lote-guardar, lote-cerrar-diferencia; lotes-aviso.
import { mkdirSync } from 'node:fs'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros, cerrarTurnoPorAPI, contarTonosError, escanearConLector, limpiarTicketSiExiste, tituloCaja, tonosError } from './ayudas'
import { crearCuentaMedios, limpiarMedios } from './ayudas-medios'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 10_000 })

const SUF = Date.now().toString(36).slice(-5)
const EAN = '7798001099337'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const DIR = 'test-results/T-NUE-133'
async function captura(page: Page, nombre: string): Promise<void> {
  mkdirSync(DIR, { recursive: true })
  await page.screenshot({ path: `${DIR}/${nombre}.png`, animations: 'disabled' })
}

let cupon = 0
async function vender(page: Page, cuenta: number, lote: string, montoCentavos: number): Promise<void> {
  const id = await asegurarProducto(page, { nombre: 'Queso lote T133', precioCentavos: 1_000_000, codigos: [{ codigo: EAN }] })
  expect(id).toBeGreaterThan(0)
  const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN, origen: 'teclado', multiplicador: montoCentavos / 1_000_000, importe_centavos: null }))
  expect(e.status(), await e.text()).toBe(200)
  const pago = { medio: 'TARJETA', monto_centavos: montoCentavos, cuenta_cobro_id: cuenta, marca_tarjeta: 'Visa', cuotas: 1, recargo_pb: 0, lote, cupon: `${SUF}-${++cupon}` }
  const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [pago], imprimir: false }))
  expect(c.status(), await c.text()).toBe(200)
}

const fila = (page: Page, lote: string) => page.getByTestId('lote-fila').filter({ hasText: lote })

test('cuando llega la liquidación: un renglón con la suma, coincide y sale; con diferencia se cierra con nota', async ({ page }) => {
  test.slow()
  const caja = `Posnet Caja ${SUF}`
  await contarTonosError(page)
  await abrirEmparejada(page)
  const cuenta = await crearCuentaMedios(page, { nombre: caja, medio: 'TARJETA' })
  try {
    // Lunes: lote 12 por $50.000. Martes: el mismo lote por $30.000 y el lote 13 por $20.000.
    await asegurarTurnoAbierto(page)
    await limpiarTicketSiExiste(page)
    await cerrarTurnoPorAPI(page)
    await page.reload()
    await asegurarTurnoAbierto(page)
    await vender(page, cuenta, `12${SUF}`, 5_000_000)
    await cerrarTurnoPorAPI(page)
    await page.reload()
    await asegurarTurnoAbierto(page)
    await vender(page, cuenta, `12${SUF}`, 3_000_000)
    await vender(page, cuenta, `13${SUF}`, 2_000_000)
    await cerrarTurnoPorAPI(page)

    // El aviso de «Hoy» lleva a la lista (los 3 días los prueba el backend).
    await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos: [{ codigo: 'LOTES_SIN_CONTROLAR', nivel: 'advertencia', texto: '2 lotes de tarjeta sin controlar.', datos: { cantidad: 2 } }] } }))
    await page.goto('/#/hoy')
    const aviso = page.getByTestId('hoy-aviso-info').filter({ hasText: '2 lotes de tarjeta sin controlar.' })
    await expect(aviso).toBeVisible()
    await captura(page, '1-hoy')
    await aviso.getByRole('link', { name: 'Ir a Lotes' }).click()
    await expect(page.getByTestId('pestana-lotes-tarjeta')).toHaveAttribute('aria-current', 'page')

    // U-149: al entrar, el cursor ya está en el total.
    await expect(page.getByTestId('lote-total')).toBeFocused()
    const doce = fila(page, `12${SUF}`)
    await expect(doce).toHaveCount(1)
    await expect(doce).toContainText('$80.000')
    await doce.click()
    const ficha = page.getByTestId('ficha-lote')
    await expect(ficha.getByTestId('lote-cierre')).toHaveCount(2)
    await expect(ficha.getByTestId('lote-esperado')).toHaveText('$80.000')
    const total = ficha.getByTestId('lote-total')
    await expect(total).toBeFocused()
    await captura(page, '2-por-controlar')

    // RN-15: una lectura del lector no escribe en el campo.
    await total.fill('7')
    await escanearConLector(page, EAN)
    await expect(page.getByText('En esta pantalla no se puede escanear.')).toBeVisible()
    expect(await tonosError(page)).toBeGreaterThan(0)
    await expect(total).toHaveValue('7')
    await expect(total).toBeFocused()

    // Coincide: con Enter sale de la lista y el cursor queda en el próximo.
    await total.fill('80000')
    await expect(ficha.getByTestId('lote-diferencia')).toHaveText('Coincide')
    await expect(ficha.getByTestId('lote-nota')).toHaveCount(0)
    await page.waitForTimeout(300)
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('lotes-aviso')).toContainText(`Lote 12${SUF} controlado: coincide.`)
    await expect(doce).toHaveCount(0)

    // No coincide: queda con la diferencia; sin nota no se cierra.
    const trece = fila(page, `13${SUF}`)
    await trece.click()
    await expect(total).toBeFocused()
    await total.fill('15000')
    await expect(ficha.getByTestId('lote-diferencia')).toHaveText('Faltan $5.000')
    await ficha.getByTestId('lote-guardar').click()
    await expect(page.getByTestId('lotes-aviso')).toContainText('Faltan $5.000: queda en la lista.')
    await expect(trece).toContainText('Faltan $5.000')
    await ficha.getByTestId('lote-cerrar-diferencia').click()
    await expect(ficha.getByText('Escribí por qué no coincide.')).toBeVisible()
    await expect(ficha.getByTestId('lote-nota')).toBeFocused()
    await captura(page, '3-diferencia')
    await ficha.getByTestId('lote-nota').fill('Devolución hecha en la terminal')
    await ficha.getByTestId('lote-cerrar-diferencia').click()
    await expect(page.getByTestId('lotes-aviso')).toContainText(`Lote 13${SUF} cerrado con diferencia.`)
    await expect(trece).toHaveCount(0)

    // Controlados: con la nota, y se puede volver a controlar si cambia el total.
    await page.getByTestId('lotes-vista-controlados').click()
    await trece.click()
    await expect(ficha.getByTestId('lote-nota')).toHaveValue('Devolución hecha en la terminal')
    await expect(ficha.getByTestId('lote-ultimo-control')).toContainText('Lo controló')
    await expect(ficha.getByTestId('lote-guardar')).toBeDisabled()
    await captura(page, '4-controlados')
    // Corregido y ya no coincide: vuelve a «Por controlar» y se sigue mirando ese lote, no el de al lado.
    await total.fill('18000')
    await ficha.getByTestId('lote-guardar').click()
    await expect(page.getByTestId('lotes-aviso')).toContainText(`Lote 13${SUF} guardado. Faltan $2.000: queda en la lista.`)
    await expect(page.getByTestId('lotes-vista-por-controlar')).toHaveAttribute('aria-selected', 'true')
    await expect(trece).toHaveAttribute('aria-selected', 'true')
    await expect(ficha).toContainText(`Lote 13${SUF}`)
    await expect(total).toBeFocused()
    await expect(total).toHaveValue('18.000')
    await total.fill('20000')
    await ficha.getByTestId('lote-guardar').click()
    await expect(page.getByTestId('lotes-aviso')).toContainText('controlado: coincide.')
    await expect(trece).toHaveCount(0)
    await page.getByTestId('lotes-vista-controlados').click()
    await trece.click()
    await expect(trece).toContainText('$20.000')

    // Entró otro cierre mientras se miraba: se avisa y se vuelve a leer la suma.
    await page.route('**/api/lotes-tarjeta/controlar', (r) => r.fulfill({ status: 409, json: { error: { codigo: 'lote_cambio', mensaje: 'Ese lote cambió mientras lo controlabas. Revisá la suma de nuevo.' } } }))
    await total.fill('19000')
    const relectura = page.waitForRequest((r) => r.url().endsWith('/api/lotes-tarjeta') && r.method() === 'GET')
    await ficha.getByTestId('lote-guardar').click()
    await relectura
    await expect(ficha.getByTestId('lote-error')).toContainText('Ese lote cambió mientras lo controlabas.')
    await expect(total).toHaveValue('19.000')
  } finally {
    await limpiarMedios(page, [cuenta])
  }
})

test('los importes de más de un millón con centavos se leen enteros; mientras carga lo dice', async ({ page }) => {
  // Los cierres simulados son de diciembre de 2026: con otro año real la fecha lo lleva escrito y no entra.
  await page.clock.setFixedTime(new Date('2026-12-23T15:00:00Z'))
  await abrirEmparejada(page)
  const cierre = (id: number, fecha: string, esperado: number, declarado: number | null) => ({
    conciliacion_id: id, turno_id: id, cierre: fecha, cantidad_pagos: 128, esperado_centavos: esperado, declarado_centavos: declarado, diferencia_centavos: declarado === null ? null : declarado - esperado,
  })
  const lote = (n: string, cierres: ReturnType<typeof cierre>[], declarado: number) => {
    const esperado = cierres.reduce((t, c) => t + c.esperado_centavos, 0)
    return { cuenta_cobro_id: 1, cuenta_nombre: 'Posnet Caja', lote: n, cantidad_pagos: 256, esperado_centavos: esperado, declarado_centavos: declarado, diferencia_centavos: declarado - esperado, anulado_otro_turno_centavos: 0, por_controlar: true, cierres, control: null }
  }
  const por_controlar = [
    lote('0012', [cierre(1, '2026-12-21T23:30:00Z', 123_456_750, 123_456_750), cierre(2, '2026-12-22T23:30:00Z', 223_456_750, 200_000_025)], 323_456_775),
    // Con un cobro anulado en otro turno (ADR 0130, punto 8).
    { ...lote('0013', [cierre(3, '2026-12-22T23:30:00Z', 246_911_875, null)], 123_455_125), esperado_centavos: 146_911_875, anulado_otro_turno_centavos: -100_000_000 },
  ]
  let soltar = (): void => {}
  const demora = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/lotes-tarjeta', async (r) => {
    await demora
    await r.fulfill({ json: { hubo_lotes: true, por_controlar, controlados: [] } })
  })
  await page.goto('/#/lotes-tarjeta')
  await expect(page.getByTestId('lotes-cargando')).toHaveText('Cargando…')
  soltar()
  await expect(page.getByTestId('lote-fila')).toHaveCount(2)
  await expect(page.getByTestId('lotes-cargando')).toHaveCount(0)
  for (const [width, height] of [[1366, 768], [1280, 720], [1920, 1080]]) {
    await page.setViewportSize({ width, height })
    for (const n of [0, 1]) {
      await page.getByTestId('lote-fila').nth(n).click()
      await expect(page.getByTestId('lote-anulado-otro-turno')).toHaveText(n === 0 ? [] : [/Anulado o devuelto en otro turno\s*−\$1\.000\.000/])
      // El nombre de la cuenta (segunda columna) se puede cortar: está entero en la ficha.
      const cortadas = await page.locator('[data-testid="lote-fila"] td:not(:nth-child(2)), [data-testid="lote-cierre"] td, [data-testid="ficha-lote"] th, [data-testid="tabla-lotes"] th').evaluateAll((celdas) =>
        celdas.filter((c) => [c, ...c.querySelectorAll('*')].some((x) => x.scrollWidth > x.clientWidth && getComputedStyle(x).overflow !== 'visible')).map((c) => c.textContent),
      )
      expect.soft(cortadas, `${width}×${height}, renglón ${n + 1}`).toEqual([])
    }
    await captura(page, `7-importes-${width}`)
  }
})

test('las terminales a mano: la indicación al cargar la cuenta y al sumarle la tarjeta', async ({ page }) => {
  await abrirEmparejada(page)
  const cuenta = await crearCuentaMedios(page, { nombre: `Banco ${SUF}`, medio: 'TRANSFERENCIA' })
  try {
    await page.goto('/#/configuracion/cuentas-de-cobro')
    await page.getByRole('button', { name: 'Cuenta nueva' }).click()
    const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
    await expect(alta.getByTestId('ayuda-terminales')).toHaveCount(0)
    await alta.getByText('Tarjeta', { exact: true }).click()
    await expect(alta.getByTestId('ayuda-terminales')).toHaveText('Si tenés más de una terminal, cargá cada una como una cuenta propia. En la misma cuenta se mezclan los lotes.')
    await captura(page, '5-cuenta-nueva')
    await alta.getByRole('button', { name: 'Volver', exact: true }).click()

    await page.getByTestId(`cuenta-cobro-${cuenta}`).getByRole('button').click()
    await page.getByTestId('cuenta-ficha').getByText('Tarjeta a mano', { exact: true }).click()
    await expect(page.getByTestId('cuenta-ficha').getByTestId('ayuda-terminales')).toBeVisible()
    await captura(page, '6-ficha-cuenta')
  } finally {
    await limpiarMedios(page, [cuenta])
  }
})

test('RN-21: el Cajero no entra a los lotes', async ({ page }) => {
  await abrirEmparejada(page)
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre: `Lotes${SUF.replace(/[0-9]/g, 'x')}`, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  const { usuarios } = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = usuarios.find((u) => u.rol === 'DUENO')!.id
  try {
    const o = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))
    expect(o.status(), await o.text()).toBe(200)
    await page.goto('/#/cobros-recibidos')
    await page.reload()
    await expect(page.getByTestId('nav-gestion-cobros-recibidos')).toBeVisible()
    await expect(page.getByTestId('pestana-lotes-tarjeta')).toHaveCount(0)
    await page.goto('/#/lotes-tarjeta')
    await expect(page).toHaveURL(/\/#\/$/)
    await expect(tituloCaja(page)).toBeVisible()
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})
