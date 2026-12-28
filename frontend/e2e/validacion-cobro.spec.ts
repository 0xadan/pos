// T-PC3-05 tanda 3: validaciones fiscales al abrir el cobro, operadas con mouse (ADR 0028).
// RF-54 RN-09 RN-11 RN-15 RN-16 RN-21 CP-08 CP-28 @PC-3 HU-08. Backend con POS_ARCA=falso y POS_MP=falso.
//
// Contrato de pantalla (dev-frontend lo implementa; ninguna acción depende de atajos):
//   - ModalCobro, Transferencia (Manual): la cuenta (chips, T-DIS-05) llega preseleccionada con la
//     primera cuenta APTA (GET /api/caja/ticket/aptitud-cobro); sin cuenta apta queda en «Elegí una cuenta…».
//   - (T-CERO-03: es un paso de la ventana; botón principal data-testid="rubro-seguir" y «Volver al cobro»).
//   - Elegir una cuenta no apta muestra data-testid="aviso-rubro" (role="alert") con el nombre de los
//     rubros que faltan y los botones «Cobrar igual» y «Elegir otra cuenta». «Cobrar igual» lo cierra y
//     deja confirmar con confirmo_rubro; «Elegir otra cuenta» devuelve la selección a «Elegí una cuenta…».
//   - Si el monto del comprobante alcanza el tope (RN-09, «igual o superior»): data-testid="bloque-receptor"
//     con «Tipo de documento» (segmentado DNI / CUIT / CUIL), «Número de documento» (input) y «Condición frente
//     al IVA» (select, 5 = Consumidor Final por defecto). data-testid="boton-confirmar-cobro" queda
//     deshabilitado hasta que el documento valide. Bajo el tope el bloque no existe (count 0).
//   - Configuración → CUITs: cada fila suma el botón «Rubros habilitados»; abre el diálogo
//     «Rubros habilitados: <cuit>» con un checkbox por rubro (name = nombre del rubro), el aviso
//     data-testid="aviso-sin-rubros" «Sin rubros cargados: se pueden facturar todos los rubros» cuando no
//     hay ninguno marcado de origen, «Guardar rubros» (pide «PIN del Dueño») y «Cerrar». Sin ninguno
//     marcado «Guardar rubros» queda deshabilitado y role="alert" explica que hace falta al menos uno.
//   - RN-15: con el modal de cobro abierto, una lectura del lector se ignora con sonido de error y
//     aviso-lector «Terminá el cobro antes de escanear».
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
  irAGestion, irASeccionConfiguracion, TITULO_COBRO, elegirCuenta, cuentaElegida, ventanaPin } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT_A = '20333333334' // solo Almacén
const CUIT_B = '20222222223' // sin filas en cuit_rubro: todos los rubros
const CUIT_SIN_RUBROS = '20555555556'
const EAN_QUESO = '7798002000011'
const EAN_TOPE = '7798002000028'
const EAN_BAJO_TOPE = '7798002000035'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })

async function alto(l: Locator): Promise<number> {
  const caja = await l.boundingBox()
  expect(caja).not.toBeNull()
  return caja!.height
}

async function rubroId(page: Page, nombre: string): Promise<number> {
  const r = await page.request.get('/api/rubros')
  const lista = (await r.json()) as Array<{ id: number; nombre: string }>
  const x = lista.find((y) => y.nombre === nombre)
  if (!x) throw new Error(`rubro no encontrado: ${nombre}`)
  return x.id
}

async function asegurarCuit(page: Page, cuit: string, razon: string): Promise<void> {
  const r = await page.request.post('/api/cuits', con({ cuit, razon_social: razon, pin: PIN_E2E }))
  const t = await r.text(); expect([201, 409], t).toContain(r.status())
}

async function crearCuentaTransferencia(page: Page, cuit: string, nombre: string): Promise<number> {
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit, tipo: 'MANUAL', nombre: `${nombre} ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function bajaCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
}

async function preparar(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  // Las cuentas que dejaron otras specs se dan de baja: el orden de preselección tiene que ser el de estas pruebas.
  const previas = await page.request.get('/api/cuentas-cobro')
  for (const c of ((await previas.json()) as { cuentas: Array<{ id: number }> }).cuentas) await bajaCuenta(page, c.id)
  await asegurarCuit(page, CUIT_A, 'Almacén A e2e')
  await asegurarCuit(page, CUIT_B, 'Almacén B e2e')
  const almacen = await rubroId(page, 'Almacén')
  const r = await page.request.put(`/api/fiscal/cuits/${CUIT_A}/rubros`, con({ rubro_ids: [almacen], pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
  await asegurarProducto(page, { nombre: 'Queso e2e validación', categoria: 'Fiambrería', precioCentavos: 100_000, codigos: [{ codigo: EAN_QUESO }] })
  await asegurarProducto(page, { nombre: 'Lingote e2e', precioCentavos: 1_000_000_000, codigos: [{ codigo: EAN_TOPE }] })
  await asegurarProducto(page, { nombre: 'Casi tope e2e', precioCentavos: 999_999_999, codigos: [{ codigo: EAN_BAJO_TOPE }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function abrirTransferencia(page: Page, ean: string, total: string): Promise<Locator> {
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-transferencia').click()
  return dialogo(page).getByTestId('cobro-transferencia')
}

// CP-28 RF-54 RN-16: la cuenta del CUIT sin el rubro no se preselecciona; elegirla avisa y «Cobrar igual» sigue.
test('validacionCobro_CP28: sin cuenta apta no preselecciona; la no apta avisa y «Cobrar igual» confirma', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaA = await crearCuentaTransferencia(page, CUIT_A, 'Cuenta A rubros')
  try {
    const panel = await abrirTransferencia(page, EAN_QUESO, '$1.000')
    // T-DIS-05 tanda 5: la cuenta va en chips; «ninguna elegida» = ningún chip marcado.
    await expect.poll(() => cuentaElegida(panel)).toBe('') // CP-28: ninguna apta, ninguna preseleccionada
    await expect(page.getByTestId('aviso-rubro')).toHaveCount(0)

    await elegirCuenta(panel, cuentaA)
    const aviso = page.getByTestId('aviso-rubro')
    await expect(aviso).toBeVisible()
    // C3: el foco pasa solo al botón del paso, así Enter lo activa.
    // Sin otra cuenta que ofrecer, el botón nombra la cuenta.
    const igual = dialogo(page).getByRole('button', { name: /^Cobrar igual con Cuenta A rubros/ })
    await expect(igual).toBeFocused()
    await expect(aviso).toContainText('Fiambrería')
    const otra = dialogo(page).getByRole('button', { name: 'Volver al cobro' })
    expect(await alto(igual)).toBeGreaterThanOrEqual(44) // ADR 0028
    expect(await alto(otra)).toBeGreaterThanOrEqual(44)

    await otra.click()
    await expect(aviso).toHaveCount(0)
    await expect.poll(() => cuentaElegida(panel)).toBe('')

    await elegirCuenta(panel, cuentaA)
    await page.getByTestId('rubro-seguir').click()
    await expect(page.getByTestId('aviso-rubro')).toHaveCount(0)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$1.000', { timeout: 20_000 })
    await expect(dialogo(page)).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaA)
  }
})

// CP-28 C3: Enter con el foco en el aviso acciona «Cobrar igual» (no queda en un error sin salida).
test('validacionCobro_C3: Enter en el aviso de rubro equivale a «Cobrar igual»', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaA = await crearCuentaTransferencia(page, CUIT_A, 'Cuenta A enter')
  try {
    const panel = await abrirTransferencia(page, EAN_QUESO, '$1.000')
    await elegirCuenta(panel, cuentaA)
    const aviso = page.getByTestId('aviso-rubro')
    await expect(page.getByTestId('rubro-seguir')).toBeFocused()
    await page.keyboard.press('Enter')
    await expect(aviso).toHaveCount(0)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$1.000', { timeout: 20_000 })
    await expect(dialogo(page)).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaA)
  }
})

// CP-28: con una cuenta apta ofrecida antes, se preselecciona esa y no hay aviso.
test('validacionCobro_CP28: preselecciona la primera cuenta apta del medio', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaA = await crearCuentaTransferencia(page, CUIT_A, 'Cuenta A orden')
  const cuentaB = await crearCuentaTransferencia(page, CUIT_B, 'Cuenta B orden')
  try {
    const panel = await abrirTransferencia(page, EAN_QUESO, '$1.000')
    await expect.poll(() => cuentaElegida(panel)).toBe(String(cuentaB))
    await expect(page.getByTestId('aviso-rubro')).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaA)
    await bajaCuenta(page, cuentaB)
  }
})

// CP-08 RN-09 RN-11: $10.000.000 (igual al tope) pide documento y condición; $9.999.999,99 no.
test('validacionCobro_CP08: el tope exige documento y condición; debajo no los pide', async ({ page }) => {
  test.setTimeout(90_000)
  await preparar(page)
  const cuentaB = await crearCuentaTransferencia(page, CUIT_B, 'Cuenta B tope')
  try {
    // Debajo del tope: sin bloque, se cobra normal.
    let panel = await abrirTransferencia(page, EAN_BAJO_TOPE, '$9.999.999,99')
    await expect.poll(() => cuentaElegida(panel)).toBe(String(cuentaB))
    await expect(dialogo(page).getByTestId('bloque-receptor')).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(dialogo(page)).toHaveCount(0)
    await limpiarTicketSiExiste(page)

    // Igual al tope.
    panel = await abrirTransferencia(page, EAN_TOPE, '$10.000.000')
    const bloque = dialogo(page).getByTestId('bloque-receptor')
    await expect(bloque).toBeVisible()
    // Los datos del cliente son un paso del cobro (K-Receptor): no se sigue sin documento.
    const confirmar = page.getByTestId('receptor-seguir')
    await expect(confirmar).toBeDisabled()
    await expect(bloque.getByTestId('receptor-condicion')).toHaveValue('5') // Consumidor Final
    await bloque.getByRole('radio', { name: 'DNI' }).click()
    await bloque.getByLabel('Número de documento').fill('123')
    await expect(confirmar).toBeDisabled()
    await expect(bloque.getByRole('alert')).toBeVisible()

    await bloque.getByLabel('Número de documento').fill('12345678')
    await expect(confirmar).toBeEnabled()
    expect(await alto(confirmar)).toBeGreaterThanOrEqual(44)
    await confirmar.click()
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000.000', { timeout: 20_000 })
    await expect(dialogo(page)).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaB)
  }
})

// RN-09 CP-37 C1: una ráfaga del lector con el cursor en «Número de documento» no carga un EAN como DNI.
test('validacionCobro_C1: el lector no carga un código de barras en el documento', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaB = await crearCuentaTransferencia(page, CUIT_B, 'Cuenta B doc lector')
  try {
    await abrirTransferencia(page, EAN_TOPE, '$10.000.000')
    const doc = dialogo(page).getByTestId('bloque-receptor').getByLabel('Número de documento')
    await doc.focus()
    const antes = await tonosError(page)
    await page.waitForTimeout(120)
    await escanearConLector(page, EAN_QUESO)
    await expect(doc).not.toHaveValue(EAN_QUESO)
    await expect(doc).toHaveValue('')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaB)
  }
})

// RN-09 C2: sin aptitud (offline o falla) el backend manda `falta_receptor` y el bloque aparece igual; el cobro sigue.
test('validacionCobro_C2: sin aptitud, falta_receptor muestra el bloque del receptor y deja cobrar', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaB = await crearCuentaTransferencia(page, CUIT_B, 'Cuenta B sin aptitud')
  try {
    await page.route('**/api/caja/ticket/aptitud-cobro', (r) => r.fulfill({ status: 500, body: '{}' }))
    await abrirTransferencia(page, EAN_TOPE, '$10.000.000')
    await expect.poll(() => cuentaElegida(dialogo(page))).toBe(String(cuentaB))
    await expect(dialogo(page).getByTestId('bloque-receptor')).toHaveCount(0)
    await page.getByTestId('boton-confirmar-cobro').click()
    const bloque = dialogo(page).getByTestId('bloque-receptor')
    await expect(bloque).toBeVisible()
    await bloque.getByLabel('Número de documento').fill('12345678')
    await page.getByTestId('receptor-seguir').click()
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000.000', { timeout: 20_000 })
  } finally {
    await page.unroute('**/api/caja/ticket/aptitud-cobro')
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaB)
  }
})

// RN-15: con el modal de cobro abierto la lectura se ignora con sonido y el ticket no cambia.
test('validacionCobro_RN15: el lector se ignora con sonido en el modal de cobro', async ({ page }) => {
  test.setTimeout(60_000)
  await preparar(page)
  const cuentaB = await crearCuentaTransferencia(page, CUIT_B, 'Cuenta B lector')
  try {
    await abrirTransferencia(page, EAN_QUESO, '$1.000')
    const antes = await tonosError(page)
    await page.waitForTimeout(120)
    await escanearConLector(page, EAN_QUESO)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaB)
  }
})

async function confirmarPin(page: Page): Promise<void> {
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
  await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

// Auditoría 2026-12-26, F-005: «Cobrar de nuevo» repite la confirmación del rubro del primer pedido. Antes el segundo
// pedido iba sin ella, el backend contestaba 409 y la espera quedaba con «Esa cuenta no puede facturar algún rubro del
// ticket», sin forma de confirmar desde ahí.
test('validacionCobro_F005: tras «Cobrar igual», un QR vencido se cobra de nuevo sin volver al ticket', async ({ page }) => {
  test.setTimeout(150_000)
  await preparar(page)
  await guardarFlags(page, { mp_integracion_enabled: true, mp_qr_vencimiento: 'PT30S' })
  const alta = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT_A, tipo: 'MANUAL', nombre: `Cuenta A QR ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const cuentaQR = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    const mp = await page.request.post(`/api/cuentas-cobro/${cuentaQR}/mp`, con({ token: 'TEST-qr-vence-f005', pin: PIN_E2E }))
    expect(mp.status(), await mp.text()).toBe(200)
    const caja = await page.request.put(`/api/cuentas-cobro/${cuentaQR}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
    expect(caja.status(), await caja.text()).toBe(200)
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()

    await escanearConLector(page, EAN_QUESO)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')
    await page.getByTestId('boton-cobrar').click()
    await dialogo(page).getByTestId('medio-qr').click()
    await elegirCuenta(dialogo(page).getByTestId('cobro-qr'), cuentaQR)
    await expect(page.getByTestId('aviso-rubro')).toContainText('Fiambrería')
    await page.getByTestId('rubro-seguir').click()
    const primero = page.waitForRequest((x) => x.method() === 'POST' && x.url().endsWith('/cobro-qr'))
    await page.getByTestId('boton-confirmar-cobro').click()
    expect((await primero).postDataJSON()).toMatchObject({ rubros_confirmados: [cuentaQR] })
    const espera = page.getByTestId('esperando-qr')
    await expect(espera).toBeVisible()

    const deNuevo = espera.getByRole('button', { name: 'Cobrar de nuevo con QR' })
    await expect(deNuevo).toBeVisible({ timeout: 45_000 })
    const segundo = page.waitForResponse((x) => x.request().method() === 'POST' && x.url().endsWith('/cobro-qr'))
    await deNuevo.click()
    const r2 = await segundo
    expect(r2.request().postDataJSON()).toMatchObject({ rubros_confirmados: [cuentaQR] })
    expect(r2.ok(), `${r2.status()} ${await r2.text()}`).toBe(true)
    await expect(page.getByText('Esa cuenta no puede facturar algún rubro del ticket')).toHaveCount(0)
    await expect(espera.getByRole('button', { name: 'Cancelar el cobro' })).toBeVisible()
  } finally {
    await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
    await limpiarTicketSiExiste(page)
    await page.request.post(`/api/cuentas-cobro/${cuentaQR}/mp/quitar`, con({ pin: PIN_E2E }))
    await bajaCuenta(page, cuentaQR)
    await guardarFlags(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
  }
})

// RF-54 RN-21: rubros por CUIT desde Configuración, con PIN; vacío = todos; no se guarda sin ninguno.
test('validacionCobro_Configuracion: rubros del CUIT con PIN y aviso «Sin rubros cargados»', async ({ page }) => {
  test.setTimeout(60_000)
  await abrirEmparejada(page)
  await asegurarCuit(page, CUIT_SIN_RUBROS, 'Sin rubros e2e')
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'facturacion')
  const region = page.getByRole('region', { name: 'Facturación y tope', exact: true })
  await region.getByTestId(`cuit-fila-${CUIT_SIN_RUBROS}`).click()
  // Los rubros son un bloque de la ficha del CUIT y se guardan con «Guardar datos · PIN».
  const rubros = region.getByTestId('lista-rubros')
  await expect(region.getByTestId('aviso-sin-rubros')).toContainText('Sin rubros cargados')
  const guardar = region.getByTestId('cuit-guardar')
  await expect(guardar).toBeDisabled() // sin cambios no se guarda
  await rubros.getByRole('checkbox', { name: 'Almacén' }).check()
  await expect(guardar).toBeEnabled()
  await guardar.click()
  await confirmarPin(page)
  await expect(region.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  await expect(region.getByTestId('aviso-sin-rubros')).toHaveCount(0)

  const almacen = await rubroId(page, 'Almacén')
  const r = await page.request.get(`/api/fiscal/cuits/${CUIT_SIN_RUBROS}/rubros`)
  expect(r.status()).toBe(200)
  expect(JSON.stringify(await r.json())).toContain(String(almacen))

  // Desmarcar todos con rubros ya cargados no se puede guardar vacío.
  await rubros.getByRole('checkbox', { name: 'Almacén' }).uncheck()
  await expect(region.getByRole('alert')).toContainText('Marcá al menos un rubro.')
  await guardar.click()
  await expect(ventanaPin(page)).toHaveCount(0)
  expect(JSON.stringify(await (await page.request.get(`/api/fiscal/cuits/${CUIT_SIN_RUBROS}/rubros`)).json())).toContain(String(almacen))
})
