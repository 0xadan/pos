// T-PC2-06 tanda 3: cobro con Mercado Pago Point (Espacio -> 4), operado con teclado y mouse (ADR 0028).
// RF-53 RF-06 RF-07 RN-03 RN-08 RN-12 RN-14 RN-15 CP-22 CP-37 @PC-2.
// Backend con POS_MP=falso (servidor.sh), por prefijo del token TEST-point-*:
//   - TEST-point-ok-...         -> aprueba a los 10 s.
//   - TEST-point-timeout-ok-... -> primer Cobrar falla por timeout pero crea la orden; Consultar la recupera (CP-22).
//   - TEST-point-caido-...      -> sin conexión; habilita Pasar a Manual (RN-14).
//   - TEST-point-cuotas-N-...  -> aprueba e informa N cuotas, sin importar las elegidas (T-NUE-131).
//   - TEST-point-action-...     -> action_required; habilita Pasar a Manual (RN-14) sin aprobar solo.
//
// Contrato de pantalla:
//   - Configuración: cuenta MP con admite_tarjeta=true, terminal_id='TERM-1' y flags
//     mp_integracion_enabled=true + terminales=['manual','mp_point'].
//   - ModalCobro (Espacio -> 4): panel cobro-tarjeta con título «Tarjeta con Mercado Pago Point»,
//     «Cuenta de cobro», «Cuotas», «Recargo (%)», botones «Cobrar con Point (Enter)» (o
//     «Cobrar con Point e imprimir (Enter)») y «Ya pagó: cargar a mano».
//   - Espera (T-DIS-05, como el lienzo): data-testid="esperando-point" con point-monto (en la franja), point-mensaje
//     y botones «Cancelar el cobro», «Revisar ahora», «Ya pagó: cargar a mano» (cuando
//     sinConexion o requiereAccion), «Cobrar de nuevo con el Point» / «Volver al ticket» y los medios.
//   - Tras Pasar a Manual: panel cobro-tarjeta en modo Manual con aviso-point-manual,
//     monto completo sin recargo Point, campos Marca/Lote/Cupón y «Confirmar (Enter)».
import { expect, test, type Page } from '@playwright/test'
import {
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
  esperarConectada, TITULO_COBRO, elegirMedio, irAConfiguracion, duenoSinVerificar, ingresarPin, LABEL_RECIBIDO, pagarRestoCon,} from './ayudas'
import { elegirCuenta } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20123456786'
const EAN = '7798001023069'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const todos = { ...flags.valores, ...valores }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: todos, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function crearCuentaPoint(page: Page, token: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const sufijo = `${token.replace('TEST-', '')}-${Date.now()}`
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT,
      tipo: 'MANUAL',
      nombre: `Point e2e ${sufijo}`,
      alias: null,
      cvu: null,
      terminal_id: null,
      admite_transferencia: false,
      admite_qr: false,
      admite_tarjeta: true,
      pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const term = await page.request.put(
    `/api/cuentas-cobro/${id}/mp/terminal`,
    con({ terminal_id: 'TERM-1', pin: PIN_E2E }),
  )
  expect(term.status(), await term.text()).toBe(200)
  return id
}

/** Los campos de la cuenta que acepta el PUT, tal como vinieron. */
function cuentaEditable(c: object | undefined): Record<string, unknown> {
  const campos = ['cuit', 'tipo', 'nombre', 'alias', 'cvu', 'terminal_id', 'admite_transferencia', 'admite_qr']
  return Object.fromEntries(Object.entries(c ?? {}).filter(([k]) => campos.includes(k)))
}

async function dejarSoloPoint(page: Page, id: number): Promise<void> {
  const { cuentas } = (await (await page.request.get('/api/cuentas-cobro')).json()) as { cuentas: Array<{ id: number }> }
  const r = await page.request.put(
    `/api/cuentas-cobro/${id}`,
    con({ ...cuentaEditable(cuentas.find((c) => c.id === id)), admite_tarjeta: true, admite_tarjeta_manual: false, admite_point: true, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(200)
}

async function preparar(page: Page, token: string): Promise<number> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] })
  const id = await crearCuentaPoint(page, token)
  await asegurarProducto(page, { nombre: 'Aceite Bidón Point', precioCentavos: 1_000_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  return id
}

async function limpiar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-point-ok-liberar', pin: PIN_E2E }))
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await page.request.post('/api/caja/ticket/cobro-qr/manual', con({}))
  await limpiarTicketSiExiste(page)
  // Con un cobro sin resolver la cuenta no se desconecta ni se da de baja (B-025): un Point pasado a mano con Mercado
  // Pago caído queda abierto hasta que la consulta contesta, ya con el token que anda.
  await expect
    .poll(async () => (await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))).status(), { timeout: 20_000 })
    .toBe(200)
  const baja = await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  expect(baja.status(), await baja.text()).toBe(200)
  await guardarFlags(page, { mp_integracion_enabled: false, terminales: ['manual'] })
}

const espera = (page: Page) => page.getByTestId('esperando-point')
const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

async function abrirPointPorTeclado(page: Page, id: number): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  await expect(dialogo(page)).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await elegirMedio(page, 'TARJETA')
  const panel = dialogo(page).getByTestId('cobro-tarjeta')
  await expect(panel).toBeVisible()
  await elegirCuenta(panel, id)
}

async function ultimaVentaDetalle(page: Page) {
  const lv = await page.request.get('/api/ventas?limite=1')
  expect(lv.status()).toBe(200)
  const { ventas } = (await lv.json()) as { ventas: Array<{ id: number; total_final_centavos: number }> }
  expect(ventas.length).toBeGreaterThan(0)
  const det = await page.request.get(`/api/ventas/${ventas[0].id}`)
  expect(det.status()).toBe(200)
  return (await det.json()) as {
    venta: { id: number; total_final_centavos: number; estado: string }
    pagos: Array<{ medio: string; monto_centavos: number; cuotas?: number | null; estado: string }>
  }
}

// RF-53 RF-06 RN-08 RN-12 @PC-2: Espacio -> 4 con cuotas/recargo, espera Point y confirmación con PAGO TARJETA.
test('cobroPoint_flujoNormal: Espacio -> 4 con cuotas y recargo confirma PAGO TARJETA sin cajón', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-ok-flujo')
  try {
    const cajonAntes = leerImpresoraFalsa().length
    await abrirPointPorTeclado(page, id)
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await expect(dialogo(page).getByTestId('cobro-subtitulo')).toHaveText('Tarjeta con Mercado Pago Point')
    await panel.getByRole('radio', { name: '3', exact: true }).click()
    await panel.getByLabel('Recargo (%)').fill('15')
    await expect(panel.getByTestId('cobro-tarjeta-recargo')).toHaveText('$1.500')
    await expect(panel.getByTestId('cobro-tarjeta-total')).toHaveText('$11.500')
    // Lámina K-Tarjeta-Point: en el cobro no va «cargar a mano», está «A mano» arriba.
    await expect(dialogo(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)

    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()
    await expect(espera(page).getByTestId('point-monto')).toHaveText('$11.500')
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toHaveCount(0)

    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$11.500', { timeout: 25_000 })
    await expect(espera(page)).toHaveCount(0)
    await expect(dialogo(page)).toHaveCount(0)
    expect(leerImpresoraFalsa().length).toBe(cajonAntes)

    const det = await ultimaVentaDetalle(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_150_000 })
    expect(det.pagos).toHaveLength(1)
    expect(det.pagos[0]).toMatchObject({ medio: 'TARJETA', monto_centavos: 1_150_000, cuotas: 3, estado: 'APROBADO' })
  } finally {
    await limpiar(page, id)
  }
})

// T-NUE-131 RF-53 RN-08 RN-15 RN-21 CP-85: se eligen 3 cuotas y se paga en 1. La venta se cierra igual, el aviso queda
// hasta cerrarlo (también al recargar), no frena la venta siguiente y lleva a la venta. Láminas 0127-1 y 0127-2.
test('cobroPoint_cuotasDistintas: avisa, no frena la caja y «Ver la venta» la abre', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-point-cuotas-1-e2e')
  try {
    await abrirPointPorTeclado(page, id)
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await panel.getByRole('radio', { name: '3', exact: true }).click()
    await panel.getByLabel('Recargo (%)').fill('12')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page).getByTestId('point-cuotas')).toHaveText(/En la terminal\s*Tiene que ser en 3 cuotas/)
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/0127-1.png` })

    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$11.200', { timeout: 25_000 })
    const aviso = page.getByTestId('aviso-cuotas-distintas')
    await expect(aviso).toContainText(/^\s*Ticket [\d.]+: se eligieron 3 cuotas y se pagó en 1\. Se cobró un recargo de \$1\.200\./)
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/0127-2.png` })
    const det = await ultimaVentaDetalle(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_120_000 })

    await page.reload()
    await esperarConectada(page)
    await expect(aviso).toHaveCount(1)
    await aviso.getByRole('button', { name: 'Ver la venta' }).click()
    const ventas = page.getByRole('dialog')
    await expect(ventas).toContainText('$11.200')
    await expect(ventas.locator(`[data-venta-id="${det.venta.id}"]`)).toHaveAttribute('aria-current', 'true')
    if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/0127-ver.png` })
    await page.keyboard.press('Escape')
    await expect(ventas).toHaveCount(0)

    // La venta siguiente se carga con el aviso a la vista; cerrarlo no toca el ticket ni le saca el foco al lector.
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')
    await expect(aviso).toBeVisible()
    await aviso.getByRole('button', { name: 'Cerrar aviso' }).click()
    await expect(aviso).toHaveCount(0)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$20.000')
    await page.reload()
    await expect(page.getByTestId('ticket-total')).toHaveText('$20.000')
    await expect(aviso).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// T-NUE-131 RF-06 RF-53 CP-85 ADR 0094: en un cobro en partes el aviso sale sin «Ver la venta» (falta cobrar) y, al
// devolver la parte, se va: ese recargo ya no está cobrado.
test('cobroPoint_cuotasEnPartes: sin «Ver la venta» mientras falta cobrar y sin aviso al devolver', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-point-cuotas-1-partes')
  try {
    await abrirPointPorTeclado(page, id)
    const tarjeta = dialogo(page).getByTestId('cobro-tarjeta')
    await tarjeta.getByRole('radio', { name: '3', exact: true }).click()
    await tarjeta.getByLabel('Recargo (%)').fill('15')
    await dialogo(page).getByLabel('Monto · Tarjeta').fill('4000')
    await pagarRestoCon(dialogo(page), 'efectivo')
    await dialogo(page).getByLabel(LABEL_RECIBIDO).fill('6000')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page).getByTestId('point-monto')).toHaveText('$4.600')
    // Propuesta 0142: con el efectivo anotado la venta se cerraría sola; al recargar en la espera se pierde lo
    // anotado (vive en memoria) y queda la parte cobrada sin cerrar.
    await page.reload()

    await expect(dialogo(page).getByTestId('devolver-partes')).toBeVisible({ timeout: 25_000 })
    const aviso = page.getByTestId('aviso-cuotas-distintas')
    await expect(aviso).toContainText('Se cobró un recargo de $600.')
    await expect(aviso.getByRole('button', { name: 'Ver la venta' })).toHaveCount(0)

    // ADR 0133: el Dueño quedó verificado; se sale para comprobar que devolver la parte pide su PIN.
    await duenoSinVerificar(page)
    await dialogo(page).getByTestId('devolver-partes').click()
    await dialogo(page).getByRole('button', { name: 'Devolver $4.600', exact: true }).click() // pregunta antes de devolver
    await ingresarPin(page)
    await expect(dialogo(page)).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')
    await expect(aviso).toHaveCount(0)
  } finally {
    await limpiar(page, id)
  }
})

// T-NUE-131 RF-53: donde se cargan los recargos dice quién paga las cuotas con el Point.
test('cobroPoint_configuracion: el recargo tiene que cubrir el costo de las cuotas', async ({ page }) => {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'cobros-recibidos')
  const panel = page.getByTestId('recargos-cuotas')
  await panel.scrollIntoViewIfNeeded()
  await expect(panel).toContainText('Con el Point, el costo de las cuotas lo paga el local. El recargo tiene que cubrirlo.')
  if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/0127-config.png` })
})

// CP-22 RF-53 RN-12 @PC-2: timeout en Cobrar recuperado por Consultar sin segundo cobro.
test('cobroPoint_CP22: timeout recuperado por Consultar sin segundo cobro', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-timeout-ok-cp22')
  let enviosPoint = 0
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/caja/ticket/cobro-point') enviosPoint++
  })
  try {
    await abrirPointPorTeclado(page, id)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()
    await expect(espera(page).getByTestId('point-monto')).toHaveText('$10.000')
    await espera(page).getByRole('button', { name: 'Revisar ahora' }).click()

    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000', { timeout: 25_000 })
    await expect(espera(page)).toHaveCount(0)
    expect(enviosPoint).toBe(1)

    const det = await ultimaVentaDetalle(page)
    expect(det.venta).toMatchObject({ estado: 'Confirmada', total_final_centavos: 1_000_000 })
    expect(det.pagos).toHaveLength(1)
    expect(det.pagos[0]).toMatchObject({ medio: 'TARJETA', monto_centavos: 1_000_000, estado: 'APROBADO' })
  } finally {
    await limpiar(page, id)
  }
})

// RN-14 RF-53 @PC-2: caída de MP -> Pasar a Manual abre tarjeta manual por el monto completo sin recargo huérfano.
test('cobroPoint_RN14_caido: Pasar a Manual cobra tarjeta manual por el monto completo', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-caido-rn14')
  try {
    await abrirPointPorTeclado(page, id)
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await panel.getByRole('radio', { name: '3', exact: true }).click()
    await panel.getByLabel('Recargo (%)').fill('15')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()

    await expect(espera(page)).toBeVisible()
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click({ timeout: 20_000 })
    await expect(espera(page)).toHaveCount(0)

    await expect(dialogo(page)).toBeVisible()
    await expect(dialogo(page).getByTestId('cobro-total')).toHaveText('$10.000')
    await expect(dialogo(page).getByTestId('aviso-point-manual')).toContainText('Cobro Point pasado a carga manual.')
    await panel.getByLabel('Marca').fill('Visa')
    await panel.getByLabel('Lote').fill('10')
    await panel.getByLabel('Cupón').fill('205')
    // Al fallar el Point se vuelve al cobro con todo como estaba (CHANGELOG, T-NUE-145): siguen las cuotas y el recargo.
    await expect(panel.getByRole('radio', { name: '3', exact: true })).toBeChecked()
    await expect(panel.getByLabel('Recargo (%)')).toHaveValue('15')
    await expect(panel.getByTestId('cobro-tarjeta-total')).toHaveText('$11.500')
    // N-22: el botón dice lo mismo que se anota, con el recargo.
    await expect(dialogo(page).getByTestId('boton-confirmar-cobro')).toHaveAccessibleName('Cobrar $11.500')

    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const cobro = await resp
    expect(cobro.status()).toBe(200)
    expect(cobro.request().postDataJSON()).toMatchObject({
      pagos: [{ medio: 'TARJETA', monto_centavos: 1_000_000, cuenta_cobro_id: id, marca_tarjeta: 'Visa', cuotas: 3, recargo_pb: 1500, lote: '10', cupon: '205' }],
    })
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$11.500')
  } finally {
    await limpiar(page, id)
  }
})

// RF-53 RF-77 (auditoría 2026-12-26, U-113; ADR 0130): al pasar a «A mano» se propone la última terminal a mano usada,
// no la del Point.
test('cobroPoint_U113: «A mano» propone la última terminal a mano usada', async ({ page }) => {
  test.setTimeout(90_000)
  const id = await preparar(page, 'TEST-point-ok-u113')
  const alta = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Posnet e2e ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: false, admite_tarjeta: true, pin: PIN_E2E,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const posnet = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  const panel = dialogo(page).getByTestId('cobro-tarjeta')
  const elegida = (cuenta: number) => panel.locator(`[data-testid="cobro-cuenta"][data-cuenta="${cuenta}"]`)
  const cargarAMano = async (cupon: string): Promise<void> => {
    await panel.getByLabel('Marca').fill('Visa')
    if ((await panel.getByLabel('Lote').count()) > 0) {
      await panel.getByLabel('Lote').fill('11')
      await panel.getByLabel('Cupón').fill(cupon)
    }
    const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const cobro = await resp
    expect(cobro.status()).toBe(200)
    expect(cobro.request().postDataJSON()).toMatchObject({
      pagos: [{ medio: 'TARJETA', monto_centavos: 1_000_000, cuenta_cobro_id: posnet }],
    })
    await expect(dialogo(page)).toHaveCount(0)
  }
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)
    await abrirPointPorTeclado(page, id)
    await panel.getByRole('radio', { name: 'A mano' }).click()
    await expect(elegida(id)).toHaveCount(0)
    await elegirCuenta(panel, posnet)
    await cargarAMano('301')

    await abrirPointPorTeclado(page, id)
    await panel.getByRole('radio', { name: 'A mano' }).click()
    await expect(elegida(posnet)).toBeVisible()
    // Se puede volver al Point con la misma cuenta de antes.
    await panel.getByRole('radio', { name: 'Con el Point' }).click()
    await expect(elegida(id)).toBeVisible()
    await panel.getByRole('radio', { name: 'A mano' }).click()
    await cargarAMano('302')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${posnet}/baja`, con({ pin: PIN_E2E }))
    await limpiar(page, id)
  }
})

// RF-77 RN-14 @PC-2 (T-NUE-108, I59): una cuenta «solo Point» se termina a mano, también al volver a abrir el cobro.
test('cobroPoint_soloPoint: pasado a manual se cobra a mano con la misma cuenta', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-caido-solo')
  try {
    await dejarSoloPoint(page, id)

    await abrirPointPorTeclado(page, id)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click({ timeout: 20_000 })
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await expect(panel.getByTestId('aviso-point-manual')).toBeVisible()
    await expect(panel.locator(`[data-testid="cobro-cuenta"][data-cuenta="${id}"]`)).toBeVisible()

    // Se cierra el cobro y se vuelve a abrir: «A mano» sigue disponible con esa cuenta.
    await dialogo(page).getByTestId('marco-cobro-cerrar').click()
    await expect(dialogo(page)).toHaveCount(0)
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(' ')
    await expect(dialogo(page)).toBeVisible()
    await page.waitForTimeout(MS_HUMANO)
    await elegirMedio(page, 'TARJETA')
    await elegirCuenta(panel, id)
    await panel.getByRole('radio', { name: 'A mano' }).click()
    await panel.getByLabel('Marca').fill('Visa')
    await panel.getByLabel('Lote').fill('12')
    await panel.getByLabel('Cupón').fill('207')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000')
  } finally {
    await limpiar(page, id)
  }
})

// RN-14 @PC-2 (auditoría I59): al pasar a mano, Mercado Pago contesta que la orden ya se cerró: con una cuenta «solo
// Point» no se abre el cobro a mano (el backend lo rechazaría); se avisa y se puede mandar otra vez al Point.
test('cobroPoint_soloPoint: con la orden ya cerrada no ofrece cobrar a mano', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-caido-cerrada')
  try {
    await dejarSoloPoint(page, id)
    // Vuelve la red justo antes del pedido: la terminal falsa no conoce la orden y la da por vencida.
    await page.route('**/api/caja/ticket/cobro-qr/manual', async (ruta) => {
      const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-point-ok-volvio', pin: PIN_E2E }))
      expect(mp.status(), await mp.text()).toBe(200)
      await ruta.continue()
    })
    await abrirPointPorTeclado(page, id)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click({ timeout: 20_000 })

    await expect(espera(page)).toContainText('El cobro venció.')
    await expect(espera(page).getByRole('button', { name: 'Cobrar de nuevo con el Point' })).toBeVisible()
    await expect(page.getByTestId('aviso-point-manual')).toHaveCount(0)
    await espera(page).getByRole('button', { name: 'Volver al ticket' }).click()
    await expect(espera(page)).toHaveCount(0)
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(' ')
    await expect(dialogo(page)).toBeVisible()
    await page.waitForTimeout(MS_HUMANO)
    await elegirMedio(page, 'TARJETA')
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await elegirCuenta(panel, id)
    await expect(panel.getByRole('radio', { name: 'Con el Point' })).toBeChecked()
    await expect(panel.getByRole('radio', { name: 'A mano' })).toBeDisabled()
    await page.keyboard.press('Escape')
    await expect(dialogo(page)).toHaveCount(0)
  } finally {
    await page.unroute('**/api/caja/ticket/cobro-qr/manual')
    await limpiar(page, id)
  }
})

// RN-14 @PC-2: action_required en la terminal habilita Pasar a Manual aun con conexión.
test('cobroPoint_RN14_actionRequired: habilita Pasar a Manual y muestra el aviso de terminal', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-action-rn14')
  try {
    await abrirPointPorTeclado(page, id)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()
    await expect(espera(page).getByTestId('point-mensaje')).toContainText('La terminal espera una acción')
    await expect(espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' })).toBeEnabled()
    await espera(page).getByRole('button', { name: 'Ya pagó: cargar a mano' }).click()
    await expect(dialogo(page).getByTestId('aviso-point-manual')).toBeVisible()
    // Como en la vida real, el cajero termina la venta con la tarjeta a mano: un Timeout pasado a mano
    // deja el ticket abierto y bloquearía a los casos siguientes («tiene un cobro pasado a mano…»).
    const panel = dialogo(page).getByTestId('cobro-tarjeta')
    await panel.getByLabel('Marca').fill('Visa')
    await panel.getByLabel('Lote').fill('11')
    await panel.getByLabel('Cupón').fill('206')
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000')
  } finally {
    await limpiar(page, id)
  }
})

// CP-37 RN-15 @PC-2: ráfaga del lector durante la espera Point se ignora sin agregar ítems al ticket.
test('cobroPoint_CP37: el lector se ignora durante la espera Point sin modificar el ticket', async ({ page }) => {
  test.setTimeout(60_000)
  const id = await preparar(page, 'TEST-point-action-cp37')
  try {
    await abrirPointPorTeclado(page, id)
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    await expect(espera(page)).toBeVisible()

    const antes = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')
    await expect(espera(page)).toBeVisible()

    await espera(page).getByRole('button', { name: 'Cancelar el cobro' }).click()
    await expect(espera(page)).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')
    const tRes = await page.request.get('/api/caja/ticket')
    expect(tRes.status()).toBe(200)
    const tJson = (await tRes.json()) as { venta: { items: Array<{ cantidad_milesimas: number }> } }
    expect(tJson.venta.items).toHaveLength(1)
    expect(tJson.venta.items[0].cantidad_milesimas).toBe(1000)
  } finally {
    await limpiar(page, id)
  }
})
