// T-PC2-07 tanda 3: cobro mixto con medios digitales (QR + Efectivo, QR A + QR B, QR + Point).
// RF-06 RF-08 RF-53 RN-04 RN-15 RN-22 CU-01 CP-36 @PC-2 Acepta 2.
// Backend con POS_MP=falso (servidor.sh): TEST-qr-paga-* y TEST-point-ok-* aprueban a los 10 s.
//
// Contrato de pantalla nuevo (ModalCobro / CajaPC):
//   - Cada tramo del cobro va en data-testid="tramo-cobro" (también con un solo tramo; dentro siguen
//     cobro-efectivo, cobro-qr, cobro-tarjeta, con sus etiquetas de siempre). Lista: data-testid="tramos-cobro".
//   - «Sumar otro medio»: sumar-medio-{efectivo,qr,transferencia,tarjeta,fiado}. Los digitales siguen
//     disponibles aunque ya haya un tramo del mismo medio (otra cuenta); efectivo y fiado una sola vez.
//   - Botones del modal: boton-confirmar-cobro (el principal) y boton-confirmar-a-mano.
//   - Con pagos parciales la franja verde muestra «✓ QR $X» (ya aprobado) y la parte que sigue por el restante.
//     T-DIS-05 tanda 6 (16.2, como el lienzo): cobro-total es lo que falta cobrar, no el total de la venta.
//   - T-DIS-05 tanda 6 (16.1): en mixto se ve un tramo por vez (el último sumado); con dos tramos, el monto
//     de uno completa el otro, así que se carga el que se ve.
//   - Se cobra de a un tramo integrado, en el orden de la lista. Al aprobarse uno que no cierra la venta
//     (WS cobro_qr con parcial) se cierra la espera y se reabre ModalCobro en el selector, por el restante,
//     sin borradores. Sin aviso de «Venta cobrada» ni sonido de venta.
//   - Caja: con pagos parciales, ticket-restante muestra lo que falta; boton-cobrar y Espacio quedan
//     habilitados cuando no hay un cobro abierto (se lee de GET /api/caja/ticket, no del WS).
//   - F11 con un tramo aprobado no abre el modal de cancelar: aviso-caja con el texto de MENSAJE_PARCIAL.
import { expect, test, type Page } from '@playwright/test'
import {
  NOMBRE_SUMAR_MEDIO,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tonosError,
  esperarConectada, LABEL_RECIBIDO, TITULO_COBRO, elegirCuenta, elegirMedio,
  TITULO_CANCELAR_TICKET,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20123456786'
const EAN = '7798001023076'
const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])
const MENSAJE_PARCIAL =
  'Ya se cobró una parte de esta venta. Cobrá el resto (efectivo, a mano u otro medio); si el cliente no sigue, cerrala y hacé la devolución desde Consultar ventas.'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

type Tipo = 'qr' | 'point'

// Cada cuenta lleva un usuario de Mercado Pago propio (TEST-usuario-<n>-…): el falso, con el mismo
// usuario, rechaza la segunda con 400 "ya está conectada". El resto del token conserva "paga"/"ok".
const creadas: number[] = []
let secuencia = 0
async function crearCuenta(page: Page, tipo: Tipo, tokenBase: string): Promise<number> {
  const token = `TEST-usuario-${700_000 + (Date.now() % 100_000) * 10 + ++secuencia}-${tokenBase.replace('TEST-', '')}`
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Mixto ${tipo} ${token.replace('TEST-', '')} ${Date.now()}`, alias: null, cvu: null,
      terminal_id: null, admite_transferencia: false, admite_qr: tipo === 'qr', admite_tarjeta: tipo === 'point', pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  creadas.push(id)
  expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))).status()).toBe(200)
  const extra =
    tipo === 'qr'
      ? await page.request.put(`/api/cuentas-cobro/${id}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
      : await page.request.put(`/api/cuentas-cobro/${id}/mp/terminal`, con({ terminal_id: 'TERM-1', pin: PIN_E2E }))
  expect(extra.status(), await extra.text()).toBe(200)
  return id
}

async function preparar(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] })
  await asegurarProducto(page, { nombre: 'Aceite Bidón Mixto', precioCentavos: 1_300_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
}

// Una venta con un tramo aprobado no se puede cancelar: se cierra el resto en efectivo por la API.
async function limpiar(page: Page, ids: number[]): Promise<void> {
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  const t = await page.request.get('/api/caja/ticket')
  const { restante_centavos: resto } = (await t.json()) as { restante_centavos?: number }
  if (resto && resto > 0) {
    await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: resto, efectivo_recibido_centavos: resto }], imprimir: false }),
    )
  }
  await limpiarTicketSiExiste(page)
  for (const id of ids) {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
  await guardarFlags(page, { mp_integracion_enabled: false, terminales: ['manual'] })
}

// Red de seguridad: aunque falle a mitad de crearCuenta, no quedan cuentas conectadas para otros specs.
test.afterEach(async ({ page }) => {
  for (const id of creadas.splice(0)) {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
})

const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const tramo = (page: Page, i: number) => dialogo(page).getByTestId('tramo-cobro').nth(i)
const esperaQR = (page: Page) => page.getByTestId('esperando-qr')
const esperaPoint = (page: Page) => page.getByTestId('esperando-point')

async function escanearYAbrirCobro(page: Page): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
  await page.getByTestId('boton-cobrar').click()
  await expect(dialogo(page)).toBeVisible()
}

// Espera que el tramo aprobado deje la venta con resto: modal reabierto en el selector, por el restante.
async function esperarReapertura(page: Page, cobrado: string, restante: string): Promise<void> {
  // K-Mixto: «QR · ya cobrado $6.000» y la parte que sigue por el restante; el botón cobra el restante.
  const partes = dialogo(page).getByTestId('cobro-parte')
  await expect(partes.first()).toHaveText(new RegExp(`^QR · ya cobrado\\s*${cobrado.replace(/[.$]/g, '\\$&')}$`), { timeout: 25_000 })
  await expect(partes.nth(1)).toHaveText(new RegExp(`^[^$]+${restante.replace(/[.$]/g, '\\$&')}$`))
  await expect(dialogo(page).getByTestId('boton-confirmar-cobro')).toHaveAccessibleName(`Cobrar ${restante}`)
  await expect(dialogo(page).getByTestId('cobro-selector')).toBeVisible()
  await expect(esperaQR(page)).toHaveCount(0)
  await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(0)
}

async function ultimaVenta(page: Page) {
  const lv = await page.request.get('/api/ventas?limite=1')
  const { ventas } = (await lv.json()) as { ventas: Array<{ id: number }> }
  const det = await page.request.get(`/api/ventas/${ventas[0].id}`)
  return (await det.json()) as {
    venta: { estado: string; total_final_centavos: number }
    pagos: Array<{ medio: string; monto_centavos: number; estado: string }>
  }
}

function pulsos(desde: number): number {
  const b = leerImpresoraFalsa().subarray(desde)
  let n = 0
  for (let i = b.indexOf(PULSO_PIN2); i >= 0; i = b.indexOf(PULSO_PIN2, i + 1)) n++
  return n
}

// Con mouse: QR $6.000 + Efectivo $7.000 (RF-06, RF-08, RN-04, RN-22, Acepta 2).
test('mixtoDigital_QREfectivo: espera del QR, reapertura por el restante y cierre en efectivo con un pulso', async ({ page }) => {
  test.setTimeout(90_000)
  await preparar(page)
  const cuentaQR = await crearCuenta(page, 'qr', 'TEST-qr-paga-mixto1')
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    const cajonAntes = leerImpresoraFalsa().length
    await escanearYAbrirCobro(page)
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(tramo(page, 0), cuentaQR)
    await dialogo(page).getByRole('button', { name: NOMBRE_SUMAR_MEDIO }).click()
    await dialogo(page).getByTestId('sumar-medio-efectivo').click()
    await expect(dialogo(page).getByTestId('tramo-cobro')).toHaveCount(2)
    // Lámina K-Mixto: en partes «cargar a mano» no se ofrece hasta que hace falta (sin internet o tras un error).
    await expect(dialogo(page).getByTestId('boton-confirmar-a-mano')).toHaveCount(0)
    await tramo(page, 1).getByLabel('Monto de esta parte · Efectivo').fill('7000')
    await expect(tramo(page, 0).getByLabel('Monto de esta parte · QR')).toHaveValue('6.000')
    await tramo(page, 1).getByLabel(LABEL_RECIBIDO).fill('7000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()

    await expect(esperaQR(page)).toBeVisible()
    await expect(esperaQR(page).getByTestId('qr-monto')).toHaveText('$6.000')
    await esperarReapertura(page, '$6.000', '$7.000')

    await dialogo(page).getByTestId('medio-efectivo').click()
    await dialogo(page).getByLabel(LABEL_RECIBIDO).fill('7000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 15_000 })
    await expect(dialogo(page)).toHaveCount(0)

    const det = await ultimaVenta(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_300_000 })
    expect(det.pagos).toHaveLength(2)
    expect(det.pagos).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ medio: 'QR', monto_centavos: 600_000, estado: 'APROBADO' }),
        expect.objectContaining({ medio: 'EFECTIVO', monto_centavos: 700_000 }),
      ]),
    )
    await expect.poll(() => pulsos(cajonAntes), { timeout: 10_000 }).toBe(1)
  } finally {
    await limpiar(page, [cuentaQR])
  }
})

// Con teclado: F5 con el parcial aprobado. Cobrar sale del GET del ticket, no del WS (RF-06, RN-15).
test('mixtoDigital_F5: recargar con un parcial aprobado deja cobrar el restante con Espacio', async ({ page }) => {
  test.setTimeout(90_000)
  await preparar(page)
  const cuentaQR = await crearCuenta(page, 'qr', 'TEST-qr-paga-mixto2')
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await escanearYAbrirCobro(page)
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(tramo(page, 0), cuentaQR)
    await dialogo(page).getByRole('button', { name: NOMBRE_SUMAR_MEDIO }).click()
    await dialogo(page).getByTestId('sumar-medio-efectivo').click()
    await tramo(page, 1).getByLabel('Monto de esta parte · Efectivo').fill('7000')
    await expect(tramo(page, 0).getByLabel('Monto de esta parte · QR')).toHaveValue('6.000')
    await tramo(page, 1).getByLabel(LABEL_RECIBIDO).fill('7000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await esperarReapertura(page, '$6.000', '$7.000')

    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press('Escape')
    await expect(dialogo(page)).toHaveCount(0)
    await page.reload()
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    await expect(page.getByTestId('ticket-restante')).toHaveText('$7.000')
    await expect(page.getByTestId('boton-cobrar')).toBeEnabled()

    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(' ')
    await expect(dialogo(page)).toBeVisible()
    await expect(dialogo(page).getByTestId('cobro-parte')).toHaveText([/^QR · ya cobrado\s*\$6\.000$/, /^Efectivo\s*\$7\.000$/])
    await page.waitForTimeout(MS_HUMANO)
    await elegirMedio(page, 'EFECTIVO')
    const recibido = dialogo(page).getByLabel(LABEL_RECIBIDO)
    await expect(recibido).toBeVisible()
    await recibido.fill('7000')
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 15_000 })

    const det = await ultimaVenta(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_300_000 })
    expect(det.pagos.map((p) => `${p.medio}:${p.monto_centavos}`).sort()).toEqual(['EFECTIVO:700000', 'QR:600000'])
  } finally {
    await limpiar(page, [cuentaQR])
  }
})

// QR A + QR B: lector ignorado en la espera y en el modal reabierto; F11 con un tramo aprobado (RN-15, CP-36).
test('mixtoDigital_DosQR: dos cuentas, lector ignorado y F11 explica cómo seguir', async ({ page }) => {
  test.setTimeout(120_000)
  await preparar(page)
  const cuentaA = await crearCuenta(page, 'qr', 'TEST-qr-paga-mixto3a')
  const cuentaB = await crearCuenta(page, 'qr', 'TEST-qr-paga-mixto3b')
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await escanearYAbrirCobro(page)
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(tramo(page, 0), cuentaA)
    await dialogo(page).getByRole('button', { name: NOMBRE_SUMAR_MEDIO }).click()
    await dialogo(page).getByTestId('sumar-medio-qr').click()
    await expect(dialogo(page).getByTestId('tramo-cobro')).toHaveCount(2)
    await elegirCuenta(tramo(page, 1), cuentaB)
    await expect(dialogo(page).getByTestId('boton-confirmar-a-mano')).toHaveCount(0)
    await tramo(page, 1).getByLabel('Monto de esta parte · QR').fill('7000')
    await expect(tramo(page, 0).getByLabel('Monto de esta parte · QR')).toHaveValue('6.000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()

    await expect(esperaQR(page).getByTestId('qr-monto')).toHaveText('$6.000')
    const antes = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')

    await esperarReapertura(page, '$6.000', '$7.000')
    const antes2 = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes2)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')

    // F11 con una parte cobrada: no cancela y dice cómo seguir.
    await page.keyboard.press('Escape')
    await expect(dialogo(page)).toHaveCount(0)
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press('F11')
    await expect(page.getByTestId('aviso-caja')).toContainText(MENSAJE_PARCIAL)
    await expect(page.getByRole('dialog', { name: TITULO_CANCELAR_TICKET })).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')

    // Resto con el segundo QR, por el restante: dos pagos QR.
    await page.keyboard.press('Escape')
    await page.getByTestId('boton-cobrar').click()
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(tramo(page, 0), cuentaB)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(esperaQR(page).getByTestId('qr-monto')).toHaveText('$7.000')
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 25_000 })

    const det = await ultimaVenta(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_300_000 })
    expect(det.pagos.map((p) => `${p.medio}:${p.monto_centavos}`).sort()).toEqual(['QR:600000', 'QR:700000'])
  } finally {
    await limpiar(page, [cuentaA, cuentaB])
  }
})

// QR + Point (RF-53): el segundo tramo es la tarjeta con terminal.
test('mixtoDigital_QRPoint: QR y después Point cierran la venta con dos pagos', async ({ page }) => {
  test.setTimeout(120_000)
  await preparar(page)
  const cuentaQR = await crearCuenta(page, 'qr', 'TEST-qr-paga-mixto4')
  const cuentaPoint = await crearCuenta(page, 'point', 'TEST-point-ok-mixto4')
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await escanearYAbrirCobro(page)
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(tramo(page, 0), cuentaQR)
    await dialogo(page).getByRole('button', { name: NOMBRE_SUMAR_MEDIO }).click()
    await dialogo(page).getByTestId('sumar-medio-tarjeta').click()
    await expect(dialogo(page).getByTestId('tramo-cobro')).toHaveCount(2)
    // Con una sola cuenta de tarjeta, el cobro en partes no muestra el selector: queda elegida sola.
    await expect(tramo(page, 1).getByTestId('cobro-tarjeta')).toBeVisible()
    await expect(tramo(page, 1).getByTestId('cobro-cuenta')).toHaveCount(0)
    await tramo(page, 1).getByLabel('Monto de esta parte · Tarjeta').fill('7000')
    await expect(tramo(page, 0).getByLabel('Monto de esta parte · QR')).toHaveValue('6.000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(esperaQR(page).getByTestId('qr-monto')).toHaveText('$6.000')
    await esperarReapertura(page, '$6.000', '$7.000')

    await dialogo(page).getByTestId('medio-tarjeta').click()
    await expect(dialogo(page).getByTestId('cobro-tarjeta')).toBeVisible()
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(esperaPoint(page)).toBeVisible()
    await expect(esperaPoint(page).getByTestId('point-monto')).toHaveText('$7.000')
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$13.000', { timeout: 25_000 })

    const det = await ultimaVenta(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_300_000 })
    expect(det.pagos.map((p) => `${p.medio}:${p.monto_centavos}`).sort()).toEqual(['QR:600000', 'TARJETA:700000'])
  } finally {
    await limpiar(page, [cuentaQR, cuentaPoint])
  }
})
