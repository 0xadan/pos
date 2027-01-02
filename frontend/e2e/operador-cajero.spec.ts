// T-PC4-02 tandas 2 y 3 (RN-21, CP-20, HU-03 @PC-4, RF-77, RF-32): el Cajero en la caja y en Gestión. El backend se
// comparte entre specs: NUNCA se le erra el PIN al Dueño (solo se escribe el correcto) y cada prueba deja la caja
// con el Dueño sin verificar; los cajeros tienen nombre al azar y se dan de baja al final. Como la spec es serial,
// los cajeros se cambian por API (el flujo con U ya lo cubre operador.spec.ts) salvo en el caso del Dueño verificado.
//
// Contrato de pantalla que asume (tandas 2 y 3 de T-PC4-02):
//   - Ventanas del PIN de la caja con UNA línea, que es el título: «Descuento al ticket»,
//     «Abrir el cajón», «Devolver $X» o «Cobro a mano de $X»; esas ventanas no pintan ventana-pin-que ni «Para…».
//   - Con el Dueño verificado la ventana no se pinta (se manda pin vacío); si el backend contesta pin_requerido
//     (p. ej. tras «Salir») aparece.
//   - 403 sin_permiso en la caja: aviso rojo [data-testid="aviso-sin-permiso"] = «Solo el Dueño puede hacer esto.» con
//     el botón «Cambiar operador» (abre la lista de U) y ✕ (nombre accesible «Cerrar aviso»).
//   - Gestión con un Cajero: el menú «Gestión» de la caja y la barra [data-testid="nav-gestion-*"] sin «Compras»;
//     Productos sin «Aumentar precios» ni «+ Nuevo producto»; la ficha (#/productos/<id>) de solo lectura: sin
//     Costo, Margen, «Margen %» y «Calcular», «Historial de precios» ni «Guardar».
//   - Alta rápida (modal «Producto nuevo») del Cajero: sin el campo «Costo»; manda costo_centavos 0.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ALCANCES_AJUSTE,
  BOTON_APLICAR_DESCUENTO,
  BOTON_CREAR_PRODUCTO,
  BOTON_CREAR_Y_AGREGAR,
  EAN_COCA,
  LABEL_CUANTO,
  LABEL_PAGA_AHORA,
  LABEL_PRECIO,
  MS_HUMANO,
  NOMBRE_COBRAR_CC,
  ORIGEN,
  PIN_E2E,
  RE_CODIGO_INEXISTENTE,
  TITULO_AJUSTE,
  TITULO_COBRO,
  TITULO_PRODUCTO_NUEVO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  elegirClienteCC,
  elegirCuenta,
  elegirCuentaCC,
  elegirMedio,
  elegirMedioCC,
  esperarConectada,
  esperarLetra,
  escanearConLector,
  ingresarPin,
  irAGestion,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tituloCaja,
  ventanaPin,
  dialogoCobroCC,
  LABEL_PIN,
} from './ayudas'
import { abrirVentasConTecla, bajarCajeros } from './ayudas'
import { abrirDevolucion, elegirMotivo } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])
const TEXTO_SIN_PERMISO = 'Solo el Dueño puede hacer esto.'
const CUIT_FACTURABLE = '20300000011' // sembrado por e2e-semilla con certificado vigente
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const linea = (page: Page): Locator => ventanaPin(page).getByRole('heading')

function letrasAlAzar(n: number): string {
  const abc = 'abcdefghijklmnopqrstuvwxyz'
  let s = ''
  for (let i = 0; i < n; i++) s += abc[Math.floor(Math.random() * abc.length)]
  return s
}

interface Cajero {
  id: number
  nombre: string
}

async function crearCajero(page: Page): Promise<Cajero> {
  const nombre = `Cajero${letrasAlAzar(8)}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number; nombre: string } }
  return { id: usuario.id, nombre: usuario.nombre }
}

async function bajaCajero(page: Page, c: Cajero): Promise<void> {
  await page.request.post(`/api/usuarios/${c.id}/baja`, con({ pin: PIN_E2E }))
}

async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}

async function idDueno(page: Page): Promise<number> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  return lista.usuarios.find((u) => u.rol === 'DUENO')!.id
}

/** Deja la caja con el Dueño sin verificar (PIN correcto) para no ensuciar otras specs. */
async function restaurarDueno(page: Page): Promise<void> {
  await operarComo(page, await idDueno(page), PIN_E2E)
  const s = await page.request.post('/api/operador/salir', con({}))
  expect(((await s.json()) as { operador: { dueno_verificado: boolean } }).operador.dueno_verificado).toBe(false)
}

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await restaurarDueno(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

/** Con el cajero ya elegido por API, recarga para que la pantalla lo lea. */
async function recargarComo(page: Page, c: Cajero): Promise<void> {
  await operarComo(page, c.id, PIN_CAJERO)
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
  await expect(page.getByTestId('indicador-operador')).toContainText(c.nombre)
}

async function totalTicketAPI(page: Page): Promise<number> {
  const r = await page.request.get('/api/caja/ticket')
  expect(r.status()).toBe(200)
  const { venta } = (await r.json()) as { venta: { total_final_centavos: number } | null }
  return venta?.total_final_centavos ?? 0
}

async function abrirDescuento(page: Page): Promise<Locator> {
  await page.waitForTimeout(150)
  await page.keyboard.press('d')
  const modal = page.getByRole('dialog', { name: TITULO_AJUSTE })
  await expect(modal).toBeVisible()
  await modal.getByRole('radio', { name: ALCANCES_AJUSTE[0] }).check()
  await modal.getByRole('radio', { name: '%', exact: true }).click()
  await modal.getByLabel(LABEL_CUANTO).fill('10')
  return modal
}

test.afterEach(async ({ page }) => {
  await restaurarDueno(page).catch(() => undefined)
})

// @PC-4 HU-03 «Acción sensible bloqueada para Cajero», CP-20, RN-21: D, G y anulación piden el PIN del Dueño con
// una sola línea y la acción se completa con él (se verifica por API y por lo visible).
test('operador-cajero: @PC-4 HU-03 CP-20 D, G y la anulación con un Cajero piden el PIN del Dueño y se completan', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)

    // D: descuento del 10 % sobre el ticket con la Coca.
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => totalTicketAPI(page)).toBeGreaterThan(0)
    const totalAntes = await totalTicketAPI(page)
    const modalAjuste = await abrirDescuento(page)
    await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
    await modalAjuste.getByTestId('ajuste-pin').fill(PIN_E2E)
    await modalAjuste.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
    await expect(modalAjuste).toHaveCount(0)
    await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(1)
    expect(await totalTicketAPI(page)).toBe(totalAntes - Math.round(totalAntes / 10))

    // G: abre el cajón (pulso a la impresora falsa) con el PIN del Dueño.
    const impresoraDesde = leerImpresoraFalsa().length
    await page.keyboard.press('g')
    await expect(linea(page)).toHaveText('Abrir el cajón')
    await ingresarPin(page, PIN_E2E)
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
    await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)

    // Anulación de una venta en efectivo desde Alt+T.
    await limpiarTicketSiExiste(page)
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => totalTicketAPI(page)).toBeGreaterThan(0)
    const totalVenta = await totalTicketAPI(page)
    const cobro = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: totalVenta, efectivo_recibido_centavos: totalVenta }], imprimir: false }))
    expect(cobro.status(), await cobro.text()).toBe(200)
    await page.reload()
    await esperarConectada(page)
    await esperarLetra(page)
    const ventas = await abrirVentasConTecla(page)
    await ventas.getByTestId('venta-fila').first().click()
    const detalle = ventas.getByTestId('venta-detalle')
    await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')
    const dev = await abrirDevolucion(page, 'anular')
    await elegirMotivo(dev, 'Otro', 'Error de carga')
    // C-Devolucion: el PIN va en la misma ventana.
    await dev.getByLabel(LABEL_PIN).fill(PIN_E2E)
    await dev.getByTestId('btn-confirmar-devolucion').click()
    await expect(dev).toHaveCount(0)
    await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Anulada')
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// RN-21, ADR 0087: un Cajero con permiso hace D y G sin el PIN del Dueño. Si el Dueño se lo saca con la caja abierta,
// el servidor no hace la acción y la pantalla vuelve a pedir el PIN ahí mismo.
test('operador-cajero: RN-21 un Cajero con permiso hace D y G sin PIN; si se lo sacan, el PIN vuelve', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const cajero = await crearCajero(page)
  const permitir = async (puede: boolean): Promise<void> => {
    const r = await page.request.put(`/api/usuarios/${cajero.id}/permisos`, con({ descuentos: puede, abrir_cajon: puede, devoluciones: false, pin: PIN_E2E }))
    expect(r.ok(), await r.text()).toBe(true)
  }
  const ajustes = page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')
  const pulsoDesde = (desde: number): number => leerImpresoraFalsa().subarray(desde).indexOf(PULSO_PIN2)
  try {
    await permitir(true)
    await recargarComo(page, cajero)
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => totalTicketAPI(page)).toBeGreaterThan(0)
    const total = await totalTicketAPI(page)

    const conPermiso = await abrirDescuento(page)
    await expect(conPermiso.getByTestId('ajuste-pin')).toHaveCount(0)
    await conPermiso.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
    await expect(conPermiso).toHaveCount(0)
    await expect(ajustes).toHaveCount(1)
    expect(await totalTicketAPI(page)).toBe(total - Math.round(total / 10))

    let desde = leerImpresoraFalsa().length
    await page.keyboard.press('g')
    await expect.poll(() => pulsoDesde(desde), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
    await expect(ventanaPin(page)).toHaveCount(0)

    // Se lo sacan con la caja abierta: G muestra la ventana del PIN y no abre el cajón hasta que se pone.
    await permitir(false)
    desde = leerImpresoraFalsa().length
    // Dos teclas a menos de 50 ms son una ráfaga del lector (RN-15) y la segunda G no se ejecuta.
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press('g')
    await expect(linea(page)).toHaveText('Abrir el cajón')
    expect(pulsoDesde(desde)).toBe(-1)
    await ingresarPin(page, PIN_E2E)
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect.poll(() => pulsoDesde(desde), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)

    // Lo mismo con D: aparece el campo, con el foco puesto, y el descuento no se aplicó.
    await permitir(true)
    await recargarComo(page, cajero)
    const antes = await totalTicketAPI(page)
    await escanearConLector(page, EAN_COCA) // deja un renglón elegido: la ventana ofrece «Todo el ticket»
    await expect.poll(() => totalTicketAPI(page)).toBeGreaterThan(antes)
    const sinPermiso = await abrirDescuento(page)
    await expect(sinPermiso.getByTestId('ajuste-pin')).toHaveCount(0)
    await permitir(false)
    await sinPermiso.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
    await expect(sinPermiso.getByTestId('ajuste-pin')).toBeFocused()
    await expect(ajustes).toHaveCount(1)
    await sinPermiso.getByTestId('ajuste-pin').fill(PIN_E2E)
    await sinPermiso.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
    await expect(sinPermiso).toHaveCount(0)
    await expect(ajustes).toHaveCount(2)
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// RN-21 (supuesto 10): con el Dueño verificado no aparece la ventana del PIN; con «Salir» vuelve a pedirse.
test('operador-cajero: RN-21 Dueño verificado hace D y G sin ventana del PIN; tras «Salir» la ventana vuelve', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  await operarComo(page, await idDueno(page), PIN_E2E)
  await page.reload()
  await esperarConectada(page)
  await esperarLetra(page)
  await expect(page.getByTestId('indicador-operador')).toContainText('Dueño ✓')

  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => totalTicketAPI(page)).toBeGreaterThan(0)
  const totalAntes = await totalTicketAPI(page)
  const modalAjuste = await abrirDescuento(page)
  await expect(modalAjuste.getByTestId('ajuste-pin')).toHaveCount(0)
  await modalAjuste.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
  await expect(modalAjuste).toHaveCount(0)
  await expect(ventanaPin(page)).toHaveCount(0)
  expect(await totalTicketAPI(page)).toBe(totalAntes - Math.round(totalAntes / 10))

  const impresoraDesde = leerImpresoraFalsa().length
  await page.keyboard.press('g')
  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
  await expect(ventanaPin(page)).toHaveCount(0)

  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await page.getByRole('button', { name: 'Salir del modo Dueño' }).click()
  await expect(page.getByTestId('indicador-operador')).toContainText('sin verificar')
  await page.keyboard.press('g')
  await expect(linea(page)).toHaveText('Abrir el cajón')
  await page.keyboard.press('Escape')
  await expect(ventanaPin(page)).toHaveCount(0)
})

async function cuentaManual(page: Page, d: { admiteQr: boolean; admiteTarjeta: boolean }): Promise<number> {
  const cuit = await page.request.put(
    `/api/fiscal/cuits/${CUIT_FACTURABLE}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(cuit.status(), await cuit.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre: `Cajero ${letrasAlAzar(6)}`, alias: null, cvu: null, terminal_id: d.admiteTarjeta ? 'TERM-CAJ' : null, admite_transferencia: false, admite_qr: d.admiteQr, admite_tarjeta: d.admiteTarjeta, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function bajarCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
}

// RF-77, RN-21, CP-20: tarjeta en modo Manual con un Cajero: 409 pin_requerido, ventana «Cobro a mano de $X» y el
// mismo cobro se reenvía con el PIN del Dueño (200).
test('operador-cajero: RF-77 cobro a mano con tarjeta del Cajero pide el PIN del Dueño y se cobra', async ({ page }) => {
  await prepararCaja(page)
  const cuenta = await cuentaManual(page, { admiteQr: false, admiteTarjeta: true })
  const ean = '7798001023999'
  await asegurarProducto(page, { nombre: 'Queso Horma Cajero', precioCentavos: 1_000_000, codigos: [{ codigo: ean }] })
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)
    await escanearConLector(page, ean)
    await page.waitForTimeout(150)
    await page.keyboard.press(' ')
    const modal = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(modal).toBeVisible()
    await elegirMedio(page, 'TARJETA')
    const sub = modal.getByTestId('cobro-tarjeta')
    await elegirCuenta(sub, cuenta)
    await sub.getByLabel('Marca').fill('Prex')
    await sub.getByLabel('Lote').fill('L001')
    await sub.getByLabel('Cupón').fill(`CUP-${Date.now()}`)

    const cobrar = (r: { url(): string; request(): { method(): string } }) => r.url().endsWith('/api/caja/ticket/cobrar') && r.request().method() === 'POST'
    const primera = page.waitForResponse(cobrar)
    await page.keyboard.press('Enter')
    const r1 = await primera
    expect(r1.status()).toBe(409)
    expect(((await r1.json()) as { error: { codigo: string } }).error.codigo).toBe('pin_requerido')
    await expect(linea(page)).toHaveText('Cobro a mano de $10.000')

    const segunda = page.waitForResponse(cobrar)
    await ingresarPin(page, PIN_E2E)
    expect((await segunda).status()).toBe(200)
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$10.000')
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
    await bajarCuenta(page, cuenta)
  }
})

// RF-77, RF-21, RN-21: cobro de cuenta (Alt+W) por QR manual con un Cajero: misma ventana y el pago se imputa.
test('operador-cajero: RF-77 cobro de cuenta Alt+W por QR manual del Cajero pide el PIN del Dueño', async ({ page }) => {
  await prepararCaja(page)
  const cuenta = await cuentaManual(page, { admiteQr: true, admiteTarjeta: false })
  const alta = await page.request.post('/api/clientes', con({ nombre: `Cliente Cajero ${letrasAlAzar(6)}`, limite_centavos: 100_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const cliente = ((await alta.json()) as { cliente: { id: number } }).cliente
  await asegurarProducto(page, { nombre: 'Fiado Cajero 2000', precioCentavos: 200_000, codigos: [{ codigo: '7798001024001' }] })
  await escanearConLector(page, '7798001024001')
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: cliente.id }))).status()).toBe(200)
  const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: 200_000 }], imprimir: false }))
  expect(f.status(), await f.text()).toBe(200)
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)
    await page.keyboard.press('Alt+w')
    const dialogo = dialogoCobroCC(page)
    await expect(dialogo).toBeVisible()
    await elegirClienteCC(dialogo, cliente.id)
    await elegirMedioCC(dialogo, 'QR')
    await elegirCuentaCC(dialogo, cuenta)
    await dialogo.getByLabel(LABEL_PAGA_AHORA).fill('1250,50')
    const pagos = (r: { url(): string; request(): { method(): string } }) => r.url().endsWith(`/api/clientes/${cliente.id}/pagos`) && r.request().method() === 'POST'
    const primera = page.waitForResponse(pagos)
    await dialogo.getByRole('button', { name: NOMBRE_COBRAR_CC }).click()
    const r1 = await primera
    expect(r1.status()).toBe(409)
    expect(((await r1.json()) as { error: { codigo: string } }).error.codigo).toBe('pin_requerido')
    await expect(linea(page)).toHaveText('Cobro a mano de $1.250,50')
    const segunda = page.waitForResponse(pagos)
    await ingresarPin(page, PIN_E2E)
    expect((await segunda).status()).toBe(201)
    const cli = (await (await page.request.get(`/api/clientes/${cliente.id}`)).json()) as { cliente: { saldo_centavos: number } }
    expect(cli.cliente.saldo_centavos).toBe(200_000 - 125_050)
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
    await bajarCuenta(page, cuenta)
  }
})

// RN-21: 403 sin_permiso en la caja → aviso rojo de una línea con «Cambiar operador». La ruta vedada se fuerza con
// page.route (la caja no tiene botones a rutas vedadas): el contrato del aviso es el mismo.
test('operador-cajero: RN-21 403 sin_permiso muestra el aviso de una línea y «Cambiar operador» abre la lista', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)
    await page.route('**/api/caja/ticket/escanear', (r) =>
      r.fulfill({ status: 403, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'sin_permiso', mensaje: 'Esto lo puede hacer solo el Dueño.' } }) }),
    { times: 1 })
    await escanearConLector(page, EAN_COCA)
    const aviso = page.getByTestId('aviso-sin-permiso')
    await expect(aviso).toHaveText(new RegExp(`^\\s*${TEXTO_SIN_PERMISO}`))
    await expect(aviso).not.toContainText('Esto lo puede hacer solo el Dueño.')
    await aviso.getByRole('button', { name: 'Cambiar operador' }).click()
    await expect(page.getByRole('dialog', { name: 'Cambiar de usuario' })).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog', { name: 'Cambiar de usuario' })).toHaveCount(0)
    await expect(aviso.getByRole('button', { name: 'Cerrar aviso' })).toBeVisible()
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// --- Tanda 3: Gestión con un Cajero (RN-21; decisión 4 del Dueño delegado: ficha de solo lectura) ---

// RN-21: «Gestión» de la caja y la barra de Gestión sin «Compras»; Productos sin «Aumentar precios» ni «+ Nuevo producto».
test('operador-cajero: RN-21 Gestión del Cajero sin Compras ni Informe de control, sin Aumentar precios y sin Nuevo producto', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)
    const menu = page.getByTestId('barra-gestion')
    await expect(menu.getByRole('link', { name: 'Productos' })).toBeVisible()
    await expect(menu.getByRole('link', { name: 'Clientes' })).toBeVisible()
    await expect(menu.getByRole('link', { name: 'Configuración' })).toHaveCount(0)
    await expect(menu.getByRole('link', { name: 'Compras' })).toHaveCount(0)
    await expect(menu.getByRole('link', { name: 'Informes' })).toBeVisible()
    await expect(menu.getByRole('link', { name: 'Asistente' })).toHaveCount(0)
    await page.getByTestId('volver-a-la-caja').click()
    await expect(tituloCaja(page)).toBeVisible()
    // T-PC4-05 (RF-76, RN-21): «Informe de control» es solo del Dueño.
    await page.getByRole('button', { name: 'Caja y turno' }).click()
    await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
    await expect(page.getByTestId('menu-item-informe-control')).toHaveCount(0)
    await expect(page.getByTestId('menu-item-mermas')).toHaveCount(0)
    await page.keyboard.press('Escape')

    await page.goto('/#/productos')
    await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
    const barra = page.getByTestId('barra-gestion')
    await expect(barra.getByTestId('nav-gestion-productos')).toBeVisible()
    await expect(barra.getByTestId('nav-gestion-clientes')).toBeVisible()
    await expect(barra.getByTestId('nav-gestion-configuracion')).toHaveCount(0)
    await expect(barra.getByTestId('nav-gestion-compras')).toHaveCount(0)
    // T-PC6-02 (RN-21): Reposición y pedidos son solo del Dueño; la API da 403 sin_permiso.
    for (const ruta of ['/api/reposicion', '/api/pedidos', '/api/pagos-pendientes', '/api/pagos-pendientes/avisos']) {
      const r = await page.request.get(ruta)
      expect(r.status(), ruta).toBe(403)
      expect(((await r.json()) as { error: { codigo: string } }).error.codigo).toBe('sin_permiso')
    }
    // T-PC6-03 (RF-43, RN-21): sin «Compras» no hay contador de pagos; la API de avisos da 403 (arriba).
    await expect(barra.getByTestId('contador-nav-compras')).toHaveCount(0)
    await expect(page.getByTestId('pestana-aumento')).toHaveCount(0)
    await expect(page.getByRole('link', { name: 'Producto nuevo' })).toHaveCount(0)
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// RN-21: la ficha del Cajero es de solo lectura, sin costo, margen, historial ni «Guardar» (el Dueño sí los ve).
test('operador-cajero: RN-21 ficha de producto del Cajero sin Costo, Margen, Historial ni Guardar', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Ficha Cajero ${letrasAlAzar(5)}`
  const id = await asegurarProducto(page, { nombre, precioCentavos: 250_000, codigos: [{ codigo: '7798001024111' }] })
  const cajero = await crearCajero(page)
  try {
    // Control: el Dueño ve los campos.
    await page.goto(`/#/productos/${id}`)
    await expect(page.getByRole('heading', { name: nombre })).toBeVisible()
    await expect(page.getByLabel('Costo', { exact: true })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Guardar' }).first()).toBeVisible()

    await page.goto('/#/')
    await recargarComo(page, cajero)
    await page.goto(`/#/productos/${id}`)
    await expect(page.getByRole('heading', { name: nombre })).toBeVisible()
    await expect(page.getByLabel('Costo', { exact: true })).toHaveCount(0)
    await expect(page.getByText('Margen', { exact: false })).toHaveCount(0)
    await expect(page.getByTestId('calcular-desde-costo')).toHaveCount(0)
    await expect(page.getByText('Historial de precios')).toHaveCount(0)
    // Propuesta 0143: el Cajero sí guarda el vencimiento, con su botón; el «Guardar» de la ficha no está.
    await expect(page.getByRole('button', { name: /^Guardar(?! la fecha)/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Guardar la fecha', exact: true })).toBeDisabled()
    // Recargar parado en la ficha no pide el historial (sería 403) ni muestra un error.
    const historial: string[] = []
    page.on('request', (r) => { if (/\/historial($|\?)/.test(r.url())) historial.push(r.url()) })
    await page.reload()
    await expect(page.getByRole('heading', { name: nombre })).toBeVisible()
    await esperarConectada(page)
    await expect(page.getByLabel('Costo', { exact: true })).toHaveCount(0)
    await expect(page.getByText('Algo falló. Probá de nuevo.')).toHaveCount(0)
    expect(historial).toEqual([])
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// CP-02, RN-21: el alta rápida del Cajero no tiene campo de costo y manda costo_centavos 0.
test('operador-cajero: CP-02 alta rápida del Cajero sin campo de costo y con costo 0', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  const ean = `77900${String(Date.now()).slice(-8)}`
  try {
    await recargarComo(page, cajero)
    await escanearConLector(page, ean)
    await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
    await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
    const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
    await expect(modal).toBeVisible()
    await expect(modal.getByLabel('Costo', { exact: true })).toHaveCount(0)
    await modal.getByLabel('Nombre', { exact: true }).fill(`Alta Cajero ${letrasAlAzar(5)}`)
    await modal.getByLabel(LABEL_PRECIO, { exact: true }).fill('1850')
    const pedido = page.waitForRequest((r) => r.url().endsWith('/api/caja/ticket/producto-rapido') && r.method() === 'POST')
    await modal.getByRole('button', { name: BOTON_CREAR_Y_AGREGAR, exact: true }).click()
    const cuerpo = (await pedido).postDataJSON() as { costo_centavos: number }
    expect(cuerpo.costo_centavos).toBe(0)
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.850')
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})


// RN-21, RF-21 (H16 de la auditoría de PC-4): un Cajero que fija el límite de fiado desde el modal de cliente
// tiene que escribir el PIN del Dueño (en el mismo modal, L-Alta-edicion-y-baja) y el cliente se crea con ese PIN.
test('operador-cajero: H16 alta de cliente con límite de fiado del Cajero pide el PIN del Dueño en pantalla', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  const nombre = `Cliente Limite ${letrasAlAzar(6)}`
  try {
    await recargarComo(page, cajero)
    await irAGestion(page, 'Clientes')
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Cliente nuevo' }).click()
    const alta = page.getByRole('dialog', { name: 'Cliente nuevo' })
    await alta.getByLabel('Nombre').fill(nombre)
    await alta.getByLabel('Límite de fiado').fill('5000')
    const crear = (r: { url(): string; request(): { method(): string } }) => r.url().endsWith('/api/clientes') && r.request().method() === 'POST'
    const primera = page.waitForResponse(crear)
    await alta.getByRole('button', { name: 'Guardar' }).click()
    expect((await primera).status()).toBe(409)
    await expect(alta).toContainText('Escribí el PIN del Dueño.')
    await alta.getByTestId('cli-pin').fill(PIN_E2E)
    const segunda = page.waitForResponse(crear)
    await alta.getByRole('button', { name: 'Guardar' }).click()
    expect((await segunda).status()).toBe(201)
    await expect(alta).toHaveCount(0)
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toBeVisible()
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// Lienzo L-Sin-turno: la baja de un cliente es solo del Dueño; el Cajero no ve el botón y el backend la rechaza.
test('operador-cajero: el Cajero no puede dar de baja un cliente', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Cliente Baja ${letrasAlAzar(6)}`
  const alta = await page.request.post('/api/clientes', con({ nombre, limite_centavos: 0 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { cliente } = (await alta.json()) as { cliente: { id: number } }
  const cajero = await crearCajero(page)
  try {
    await recargarComo(page, cajero)
    const r = await page.request.post(`/api/clientes/${cliente.id}/baja`, con({}))
    expect(r.status(), await r.text()).toBe(403)
    await irAGestion(page, 'Clientes')
    await page.getByText(nombre).first().click()
    await expect(page.getByTestId('datos-cliente')).toBeVisible()
    await expect(page.getByTestId('cliente-dar-de-baja')).toHaveCount(0)
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})
