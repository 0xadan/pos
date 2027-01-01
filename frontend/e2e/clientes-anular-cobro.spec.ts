// T-NUE-123 (propuesta 0122, ADR 0126): anular un cobro de cuenta mal cargado desde la ficha del cliente. RF-21, RF-89,
// RN-15, RN-21, RN-22, CP-80, HU-07 @PC-1 @PC-3. El PIN se escribe siempre bien: el backend se comparte entre specs.
//
// Contrato de pantalla: «Anular» (anular-cobro) en cada cobro de «Movimientos»; ventana modal-anular-cobro con
// resumen-anulacion, anular-motivo, anular-aviso, el PIN del Dueño y, con factura, anular-bloqueo y anular-hacer-nota; al
// terminar, cobrar-de-nuevo y cobrar-a-otro.
import { expect, test, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  LABEL_PAGA_AHORA,
  LABEL_PIN,
  ORIGEN,
  PIN_E2E,
  RUTA_GESTION,
  TESTID_COBRAR_CC,
  TITULO_CIERRE_X,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  cerrarTurnoPorAPI,
  dialogoCobroCC,
  duenoSinVerificar,
  elegirClienteCC,
  escanearConLector,
  esperadoDelTurno,
  filaUltimo,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
} from './ayudas'
import { crearClienteFiado } from './ayudas-fiado'

test.describe.configure({ mode: 'serial' })

const SUF = Date.now().toString(36).slice(-5)
const EAN = '7798001099122'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const captura = (page: Page, nombre: string) => page.screenshot({ path: `test-results/T-NUE-123/${nombre}.png`, animations: 'disabled' })
const ventana = (page: Page) => page.getByTestId('modal-anular-cobro')
const movimientos = (page: Page) => page.getByTestId('movimiento-fila')

async function pagar(page: Page, id: number, montoCentavos: number, extra: object = {}): Promise<void> {
  const r = await page.request.post(`/api/clientes/${id}/pagos`, con({ clave_solicitud: crypto.randomUUID(), monto_centavos: montoCentavos, medio: 'EFECTIVO', ...extra }))
  expect(r.status(), await r.text()).toBe(201)
}

async function cuentaManual(page: Page): Promise<number> {
  await prepararCuitFacturable(page)
  const r = await page.request.post('/api/cuentas-cobro', con({ cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre: `Anular ${SUF} ${Math.random().toString(36).slice(-4)}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function abrirAnular(page: Page, id: number) {
  await page.goto(`/${RUTA_GESTION.cliente(id)}`)
  await page.getByTestId('anular-cobro').first().click()
  await expect(ventana(page)).toBeVisible()
  return ventana(page)
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
})

test('cliente equivocado: se anula con PIN, la deuda y la caja vuelven, y se cobra bien a otro', async ({ page }) => {
  const perez = `Juan Pérez ${SUF}`
  const gomez = `Juan Gómez ${SUF}`
  const id = await crearClienteFiado(page, perez, 0, 2_000_000)
  const otro = await crearClienteFiado(page, gomez, 0, 1_000_000)
  const antes = (await esperadoDelTurno(page)).esperado_efectivo_centavos
  await pagar(page, id, 800_000)

  await page.goto(`/${RUTA_GESTION.cliente(id)}`)
  await expect(movimientos(page).first()).toContainText('Pagó · efectivo')
  await captura(page, 'ficha')
  const w = await abrirAnular(page, id)
  await expect(w.getByTestId('resumen-anulacion')).toContainText(/Debe ahora\s*\$12\.000\s*Va a deber\s*\$20\.000/)
  await expect(w.getByTestId('anular-aviso')).toHaveText(['La caja va a esperar $8.000 menos.'])
  await expect(w.getByTestId('anular-motivo-cliente')).toBeFocused()

  // RN-15: el lector no elige el motivo ni confirma.
  let pedidos = 0
  page.on('request', (r) => {
    if (r.url().endsWith('/anular')) pedidos++
  })
  await escanearConLector(page, '7790895000997')
  await expect(w.getByTestId('anular-motivo-cliente')).not.toBeChecked()

  // Sin motivo o sin PIN no sale nada y el foco va a lo que falta.
  await w.getByTestId('anular-confirmar').click()
  await expect(w.getByRole('alert')).toContainText('Elegí el motivo.')
  await expect(w.getByTestId('anular-motivo-cliente')).toBeFocused()
  await page.keyboard.press('Space')
  await expect(w.getByTestId('anular-motivo-cliente')).toBeChecked()
  await page.keyboard.press('Tab')
  await expect(w.getByLabel(LABEL_PIN)).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toContainText('Escribí el PIN del Dueño.')
  expect(pedidos).toBe(0)
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await captura(page, 'ventana-efectivo')
  await page.keyboard.press('Enter')

  await expect(w.getByTestId('cobro-anulado-listo')).toContainText(`Se anuló el cobro de $8.000. ${perez} debe $20.000.`)
  await expect(w.getByTestId('cobrar-a-otro')).toBeFocused()
  await captura(page, 'anulado')
  expect((await esperadoDelTurno(page)).esperado_efectivo_centavos).toBe(antes)

  // «Cobrarle a otro cliente»: el cobro de siempre, eligiendo a quién y con el monto anterior.
  await page.keyboard.press('Enter')
  const cc = dialogoCobroCC(page)
  await expect(cc).toBeVisible()
  await expect(w).toHaveCount(0)
  await elegirClienteCC(cc, otro)
  await expect(cc.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('8.000')
  await captura(page, 'cobrar-a-otro')
  await cc.getByTestId(TESTID_COBRAR_CC).click()
  await expect(cc.getByText('Cobro registrado')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(cc).toHaveCount(0)
  expect((await esperadoDelTurno(page)).esperado_efectivo_centavos).toBe(antes + 800_000)

  // El cobro sigue a la vista, tachado, y arriba quién lo anuló y por qué.
  await expect(movimientos(page)).toHaveCount(3)
  await expect(movimientos(page).first()).toContainText(/Se anuló el cobro del \d{2}\/\d{2} · Cliente equivocado · /)
  await expect(movimientos(page).first()).toContainText('+$8.000')
  await expect(movimientos(page).nth(1)).toContainText('Anulado')
  await expect(movimientos(page).nth(1).locator('s')).toHaveText('Pagó · efectivo')
  await expect(page.getByTestId('anular-cobro')).toHaveCount(0)
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText(/Debe\s*\$20\.000/)
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText('todavía no pagó')
  await captura(page, 'ficha-anulado')
  // U-105: a 1366 la fecha del movimiento entra entera.
  const antesDeAchicar = page.viewportSize()!
  await page.setViewportSize({ width: 1366, height: 768 })
  expect(await page.getByTestId('movimiento-fecha').evaluateAll((c) => c.filter((x) => x.scrollWidth > x.clientWidth).length)).toBe(0)
  await page.setViewportSize(antesDeAchicar)

  await page.goto('/#/informes/control/auditoria')
  const fila = page.getByTestId(/^auditoria-fila-/).filter({ hasText: perez })
  await expect(fila.filter({ hasText: 'Cobro de cuenta anulado' })).toHaveCount(1)
  await captura(page, 'auditoria')

  // Cómo va el turno: un renglón propio.
  await page.goto('/')
  await page.waitForTimeout(150)
  await page.keyboard.press('x')
  const x = page.getByRole('dialog', { name: TITULO_CIERRE_X })
  await expect(x.getByTestId('cierre-anulados-efectivo')).toHaveText(/^−\s?\$/)
  await expect(x).toContainText('Cobros de cuenta anulados')
  await captura(page, 'cierre-x')
})

test('monto equivocado: un envío sin respuesta se repite sin duplicar y se cobra de nuevo al mismo', async ({ page }) => {
  const nombre = `Rosa Monto ${SUF}`
  const id = await crearClienteFiado(page, nombre, 0, 5_000_000)
  await pagar(page, id, 5_000_000)
  const w = await abrirAnular(page, id)
  await w.getByTestId('anular-motivo-otro').click()
  await expect(w.getByLabel('Motivo')).toBeFocused()
  await w.getByLabel('Motivo').fill('Se cargó un cero de más')
  await escanearConLector(page, '7790895000997')
  await expect(w.getByLabel('Motivo')).toHaveValue('Se cargó un cero de más')
  await captura(page, 'ventana-otro-motivo')
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await page.route('**/anular', async (r) => {
    await r.fetch()
    await r.abort()
  }, { times: 1 })
  await w.getByTestId('anular-confirmar').click()
  await expect(w.getByRole('alert')).toContainText('Sin conexión')
  await w.getByTestId('anular-confirmar').click()
  await expect(w.getByTestId('cobro-anulado-listo')).toContainText(`${nombre} debe $50.000.`)
  await expect(movimientos(page)).toHaveCount(3)

  await expect(w.getByTestId('cobrar-de-nuevo')).toBeFocused()
  await captura(page, 'anulado-monto')
  await w.getByTestId('cobrar-de-nuevo').click()
  const cc = dialogoCobroCC(page)
  const paga = cc.getByLabel(LABEL_PAGA_AHORA)
  await expect(paga).toHaveValue('50.000')
  await expect(paga).toBeFocused()
  await page.keyboard.type('5000', { delay: 120 })
  await expect(paga).toHaveValue('5.000')
  await cc.getByTestId(TESTID_COBRAR_CC).click()
  await expect(cc.getByText('Cobro registrado')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText(/Debe\s*\$45\.000/)
  await expect(page.getByTestId('anular-cobro')).toHaveCount(1)
})

test('con factura pide antes la nota de crédito y después se puede anular', async ({ page }) => {
  const cuenta = await cuentaManual(page)
  const nombre = `Ana Factura ${SUF}`
  const id = await crearClienteFiado(page, nombre, 0, 0)
  // La deuda sale de una venta fiada: es lo que se factura al cobrarla.
  await asegurarProducto(page, { nombre: 'Fideos Anular', precioCentavos: 250_000, codigos: [{ codigo: EAN }] })
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  const fiado = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: 250_000 }], imprimir: false }))
  expect(fiado.status(), await fiado.text()).toBe(200)
  await pagar(page, id, 250_000, { medio: 'TRANSFERENCIA', cuenta_cobro_id: cuenta })
  const bloqueo = async () => {
    const j = (await (await page.request.get(`/api/clientes/${id}/movimientos`)).json()) as { movimientos: Array<{ tipo: string; bloqueo_anulacion: string | null }> }
    return j.movimientos.find((m) => m.tipo === 'PAGO')?.bloqueo_anulacion
  }
  await expect.poll(bloqueo, { timeout: 20_000 }).toBe('requiere_nota_credito')

  const w = await abrirAnular(page, id)
  await expect(w.getByTestId('anular-bloqueo')).toHaveText(/Ese cobro tiene factura\.\s*Primero hacé la nota de crédito por el total\./)
  await expect(w.getByTestId('anular-confirmar')).toHaveCount(0)
  await expect(w.getByLabel(LABEL_PIN)).toHaveCount(0)
  await captura(page, 'ventana-con-factura')
  await w.getByTestId('anular-hacer-nota').click()
  const nc = page.getByTestId('ventana-nota-credito-venta')
  await expect(w).toHaveCount(0)
  await nc.getByLabel('Motivo').fill('Cliente equivocado')
  await nc.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(nc).toHaveCount(0)
  await expect.poll(bloqueo, { timeout: 20_000 }).toBeNull()

  // El PIN de la nota de crédito dejó al Dueño verificado (ADR 0133): para ver que anular lo pide, sale.
  await duenoSinVerificar(page)
  await page.reload()
  await abrirAnular(page, id)
  await expect(w.getByTestId('anular-aviso')).toHaveText([/Esto no devuelve la plata\.\s*Si entró, cargala de nuevo al cliente correcto\./])
  await w.getByTestId('anular-motivo-cliente').click()
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await captura(page, 'ventana-transferencia')
  await page.keyboard.press('Enter')
  await expect(w.getByTestId('cobro-anulado-listo')).toContainText(`${nombre} debe $2.500.`)
  await w.getByTestId('anular-cerrar').click()
  await expect(movimientos(page).filter({ hasText: 'Anulado' })).toHaveCount(1)
  await expect(page.getByTestId('nc-cobro-cuenta')).toHaveCount(0)

  // En el turno, lo que no es efectivo va con su cuenta.
  await page.goto('/')
  await page.waitForTimeout(150)
  await page.keyboard.press('x')
  const x = page.getByRole('dialog', { name: TITULO_CIERRE_X })
  await expect(x.getByTestId('cierre-anulados')).toContainText(/Transferencia · Anular .*−\s?\$2\.500/)
  // RF-20: la deuda cobrada por transferencia se ve en su bloque, aparte de lo vendido.
  await expect(x.getByTestId('cierre-deudas-cobradas')).toContainText(/Transferencia · Anular .*\$2\.500/)
  await captura(page, 'cierre-x-transferencia')
})

test('de otro turno avisa que se descuenta de hoy; sin turno o de baja no se anula', async ({ page }) => {
  const id = await crearClienteFiado(page, `Lucía Ayer ${SUF}`, 0, 300_000)
  await pagar(page, id, 300_000)
  await limpiarTicketSiExiste(page)
  await cerrarTurnoPorAPI(page)
  await page.goto(`/${RUTA_GESTION.cliente(id)}`)
  await page.getByTestId('anular-cobro').click()
  await expect(page.getByTestId('aviso-sin-turno')).toContainText('Abrí el turno para anular el cobro.')
  await expect(ventana(page)).toHaveCount(0)
  await captura(page, 'sin-turno')

  await page.goto('/')
  const ap = await page.request.post('/api/caja/turno/apertura', con({ fondo_fijo_centavos: 2_000_000 }))
  expect(ap.status(), await ap.text()).toBe(201)
  const w = await abrirAnular(page, id)
  await expect(w.getByTestId('anular-aviso')).toHaveText([/Ese cobro es de un turno cerrado\.\s*El descuento va a la caja de hoy\./, 'La caja va a esperar $3.000 menos.'])
  await captura(page, 'ventana-turno-cerrado')
  await w.getByRole('button', { name: 'Volver', exact: true }).click()
  await expect(w).toHaveCount(0)
  await expect(page.getByTestId('anular-cobro')).toBeFocused()

  const baja = await page.request.post(`/api/clientes/${id}/baja`, con({}))
  expect(baja.ok(), await baja.text()).toBe(true)
  await page.reload()
  await expect(page.getByTestId('aviso-de-baja')).toBeVisible()
  await expect(page.getByTestId('anular-cobro')).toHaveCount(0)
})

test('conciliación: el cobro anulado cuya plata entró va aparte, solo si hubo', async ({ page }) => {
  const cuerpo = (anulados: object[]) => ({
    mes: '2026-12', cuit: '', aclaracion_tope: '', cuits: [], inconsistencias: [], facturado_en_otro_mes: [], notas_credito: [], devoluciones: [], ultima_consulta_cuentas: [], medios: [],
    cobros_anulados: anulados,
  })
  const anulado = { pago_id: 31, cliente_id: 7, cliente_nombre: 'Juan Pérez', cuit: CUIT_FACTURABLE, cuenta_nombre: 'Mercado Pago', medio: 'TRANSFERENCIA', monto_centavos: 800_000, cobro_fecha_hora: '2026-12-24T15:00:00.000Z', anulado_fecha_hora: '2026-12-25T15:00:00.000Z' }
  await page.route('**/api/fiscal/conciliacion?*', (r) => r.fulfill({ json: cuerpo(r.request().url().includes('2026-12') ? [anulado] : []) }))
  // La pantalla omite el año solo si es el de hoy: el reloj queda en el año de los datos.
  await page.clock.setFixedTime(new Date('2026-12-28T15:00:00Z'))
  await page.goto('/#/conciliacion/2026-11')
  await expect(page.getByTestId('pestana-cuentas')).toBeVisible()
  await expect(page.getByTestId('pestana-anulados')).toHaveCount(0)
  await page.goto('/#/conciliacion/2026-12')
  await expect(page.getByTestId('pestana-anulados')).toHaveText('Cobros anulados · 1')
  await page.getByTestId('pestana-anulados').click()
  const fila = page.getByTestId('fila-cobro-anulado')
  await expect(fila.getByRole('cell')).toHaveText(['25/12 12:00', 'Juan Pérez', 'Transferencia · Mercado Pago', CUIT_FACTURABLE.replace(/^(..)(.*)(.)$/, '$1-$2-$3'), '$8.000', 'Cobro anulado: la plata entró', 'Ver la cuenta'])
  await expect(fila.getByRole('link', { name: 'Ver la cuenta' })).toHaveAttribute('href', '#/clientes/7')
  await captura(page, 'conciliacion')
  // Otro mes sin anulados: la pestaña se va y queda «Para revisar».
  await page.goto('/#/conciliacion/2026-11')
  await expect(page.getByTestId('pestana-anulados')).toHaveCount(0)
  await expect(page.getByTestId('pestana-revisar')).toHaveAttribute('aria-selected', 'true')
})
