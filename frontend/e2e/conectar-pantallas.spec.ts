// Correcciones del backend (T-NUE-96 a 99) conectadas a las pantallas, y foco del teclado en la caja (RN-15).
// RF-06 RF-20 RF-38 RF-80 RN-21. Backend con POS_ARCA, POS_MP y POS_IMPRESORA en falso: nada real.
// `POS_CAPTURAS=<carpeta>` guarda capturas de lo nuevo.
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  duenoSinVerificar,
  escanearConLector,
  esperarConectada,
  esperarFacturasConCae,
  filaUltimo,
  limpiarTicketSiExiste,
  pagarRestoCon,
  prepararCuitFacturable,
  TESTID_CONFIRMAR_COBRO,
  abrirVentasConTecla,
} from './ayudas'
import { buscarVenta } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const EAN = '7798001099016'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (dir) await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

async function cuentaManual(page: Page): Promise<number> {
  await prepararCuitFacturable(page)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre: `Conectar ${Date.now()}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function integracionMP(page: Page, prendida: boolean): Promise<void> {
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, mp_integracion_enabled: prendida }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function producto(page: Page): Promise<void> {
  await asegurarProducto(page, { nombre: 'Fideos Conectar', precioCentavos: 250_000, codigos: [{ codigo: EAN }] })
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 })
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// RF-38, ADR 0109, RN-21: «Facturar de nuevo» tras anular la «C»; un PIN mal deja el foco en el PIN.
test('ventas: «Facturar de nuevo» una venta cuya factura C se anuló', async ({ page }) => {
  await prepararCuitFacturable(page)
  await producto(page)
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  expect((await page.request.put('/api/caja/ticket/factura', con({ facturar: true }))).status()).toBe(200)
  const c = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 250_000, efectivo_recibido_centavos: 250_000 }], imprimir: false, cuit_factura: CUIT_FACTURABLE }),
  )
  expect(c.status(), await c.text()).toBe(200)
  const venta = ((await c.json()) as { venta: { id: number } }).venta.id
  await esperarFacturasConCae(page, venta, 1)
  const lista = (await (await page.request.get(`/api/fiscal/comprobantes?venta_id=${venta}`)).json()) as Array<{ id: number }>

  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await buscarVenta(page, '')
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${venta}"]`).click()
  await expect(modal.getByTestId('comprobantes-venta')).toBeVisible()
  await expect(modal.getByTestId('btn-facturar-de-nuevo')).toHaveCount(0)

  // La nota de crédito sin devolución, con un PIN mal primero.
  await modal.getByTestId('btn-deshacer-venta').click()
  await page.getByTestId('deshacer-corregir').click()
  await page.getByTestId('btn-seguir-deshacer').click()
  const nc = page.getByTestId('ventana-nota-credito-venta')
  await nc.getByLabel('Motivo').fill('Factura mal hecha')
  // La preparación usó el PIN por la API (ADR 0133): el Dueño sale para que el PIN mal se pruebe de verdad.
  await duenoSinVerificar(page)
  await nc.getByLabel('PIN del Dueño').fill('0000')
  await nc.getByTestId('nc-venta-confirmar').click()
  await expect(nc.getByRole('alert')).toBeVisible()
  await expect(nc.getByLabel('PIN del Dueño')).toBeFocused()
  await nc.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(nc).toHaveCount(0)
  await expect
    .poll(async () => ((await (await page.request.get(`/api/fiscal/comprobantes?venta_id=${venta}`)).json()) as Array<{ id: number; estado: string }>).find((x) => x.id === lista[0].id)?.estado, { timeout: 20_000 })
    .toBe('AnuladaConNC')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  // El PIN de la nota de crédito dejó al Dueño verificado: sale, para ver que esta ventana también lo pide.
  await duenoSinVerificar(page)
  await page.reload()
  await esperarConectada(page)
  await abrirVentasConTecla(page)
  await buscarVenta(page, '')
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${venta}"]`).click()
  await modal.getByTestId('btn-facturar-de-nuevo').click()
  const v = page.getByTestId('ventana-factura-de-nuevo')
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  // Se ve a nombre de quién y con qué CUIT sale, y se puede corregir el documento (I31).
  await expect(v.getByText('Consumidor final, sin documento')).toBeVisible()
  await expect(v.getByTestId('de-nuevo-cuit')).toHaveValue(CUIT_FACTURABLE)
  await v.getByTestId('de-nuevo-quien-OTRO').check()
  await v.getByLabel('Número de documento').fill('12')
  await v.getByTestId('factura-de-nuevo-confirmar').click()
  await expect(v.getByLabel('Número de documento')).toBeFocused()
  await v.getByLabel('Número de documento').fill('27.999.888')
  await v.getByLabel('PIN del Dueño').fill('0000')
  await page.keyboard.press('Enter')
  await expect(v.getByRole('alert')).toBeVisible()
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  await v.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await captura(page, 'factura-de-nuevo')
  await page.keyboard.press('Enter')
  await expect(modal.getByRole('status').filter({ hasText: 'Factura pedida por $2.500.' })).toBeVisible()
  await expect(modal.getByTestId('btn-facturar-de-nuevo')).toHaveCount(0)
  await esperarFacturasConCae(page, venta, 2)
})

// RF-38, ADR 0109: la Nota de Crédito de la factura de un cobro de cuenta, desde la cuenta del cliente.
test('clientes: nota de crédito de la factura de un cobro de cuenta', async ({ page }) => {
  const cuenta = await cuentaManual(page)
  const nombre = `Cuenta NC ${Date.now()}`
  const r = await page.request.post('/api/clientes', con({ nombre, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: 0 }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cliente: { id: number } }).cliente.id
  // La deuda sale de una venta fiada: es lo que se factura al cobrarla (el saldo inicial no).
  await producto(page)
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  const fiado = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: 250_000 }], imprimir: false }))
  expect(fiado.status(), await fiado.text()).toBe(200)
  const p = await page.request.post(`/api/clientes/${id}/pagos`, con({ medio: 'TRANSFERENCIA', monto_centavos: 250_000, cuenta_cobro_id: cuenta, clave_solicitud: crypto.randomUUID() }))
  expect(p.status(), await p.text()).toBe(201)
  await expect
    .poll(
      async () => {
        const j = (await (await page.request.get(`/api/clientes/${id}/movimientos`)).json()) as { movimientos: Array<{ factura: { estado: string } | null }> }
        return j.movimientos.find((m) => m.factura)?.factura?.estado
      },
      { timeout: 20_000 },
    )
    .toBe('emitida')

  await duenoSinVerificar(page)
  await page.goto(`/#/clientes/${id}`)
  await page.getByTestId('nc-cobro-cuenta').click()
  const nc = page.getByTestId('ventana-nota-credito-venta')
  await expect(nc.getByLabel('Motivo')).toBeFocused()
  await nc.getByLabel('Motivo').fill('Cobro mal facturado')
  await nc.getByLabel('PIN del Dueño').fill('0000')
  await page.keyboard.press('Enter')
  await expect(nc.getByRole('alert')).toBeVisible()
  await expect(nc.getByLabel('PIN del Dueño')).toBeFocused()
  await nc.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await captura(page, 'nota-credito-cobro-cuenta')
  await page.keyboard.press('Enter')
  await expect(nc).toHaveCount(0)
  await expect(page.getByRole('status').filter({ hasText: 'Nota de crédito pedida por $2.500.' })).toBeVisible()
  await captura(page, 'cuenta-del-cliente')
})

// RF-20: «Efectivo en el cajón» no se pide solo (cada consulta queda auditada).
test('hoy: el efectivo en el cajón se pide recién al tocar «Ver»', async ({ page }) => {
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (/efectivo-en-cajon|cierre-z\/previa/.test(r.url())) pedidos.push(new URL(r.url()).pathname)
  })
  await page.goto('/#/hoy')
  const tarjeta = page.getByTestId('hoy-cajon')
  await expect(tarjeta.getByTestId('hoy-cajon-ver')).toBeVisible()
  await expect(page.getByTestId('hoy-actualizar')).toBeEnabled()
  expect(pedidos).toHaveLength(0)
  await captura(page, 'hoy-sin-ver')
  await tarjeta.getByTestId('hoy-cajon-ver').click()
  const pin = page.getByTestId('ventana-hoy-cajon')
  await expect(pin.or(tarjeta.getByTestId('hoy-cajon-cifra').filter({ hasText: '$' })).first()).toBeVisible()
  if ((await pin.count()) > 0) {
    await pin.getByLabel('PIN del Dueño').fill(PIN_E2E)
    await page.keyboard.press('Enter')
  }
  await expect(tarjeta.getByTestId('hoy-cajon-cifra')).toContainText('$')
  expect(pedidos).toEqual(['/api/caja/turno/efectivo-en-cajon'])
  await captura(page, 'hoy-visto')
  // Se recuerda mientras dure la pantalla.
  await page.getByTestId('hoy-actualizar').click()
  await expect(page.getByTestId('hoy-actualizar')).toBeEnabled()
  expect(pedidos).toHaveLength(1)
})

// RF-11, RN-02 (D10): lo que falta cargar para el tope se ve en «Hoy», y «No facturé nada afuera» lo apaga con PIN.
test('hoy: avisa lo que falta para el tope y se apaga con «No facturé nada afuera»', async ({ page }) => {
  const cuit = '20123456786'
  let marcado = false
  const cuerpos: unknown[] = []
  await page.route('**/api/salud/avisos', (r) =>
    r.fulfill({
      json: {
        avisos: [
          ...(marcado ? [] : [{ codigo: 'FACTURADO_AFUERA_SIN_CARGAR', nivel: 'advertencia', texto: 'Falta cargar lo que Almacén facturó afuera en los últimos 12 meses.', datos: { cuit } }]),
          { codigo: 'TOPE_SIN_CARGAR', nivel: 'advertencia', texto: 'A Almacén le falta el tope anual.', datos: { cuit } },
        ],
      },
    }),
  )
  await page.route(`**/api/fiscal/cuits/${cuit}/facturado-externo/nada`, (r) => {
    cuerpos.push(r.request().postDataJSON())
    marcado = true
    return r.fulfill({ json: { ok: true } })
  })
  await page.goto('/#/hoy')
  // Lo de la puesta en marcha va en un renglón; «Ver» abre «Cómo está el sistema» (propuesta 0160, punto 1).
  const puesta = page.getByTestId('hoy-aviso-puesta')
  await expect(puesta).toContainText('Faltan 2 cosas de la puesta en marcha')
  await captura(page, 'hoy-falta-tope')
  await puesta.getByRole('button', { name: 'Ver', exact: true }).click()
  const sistema = page.getByTestId('modal-avisos')
  const tope = sistema.getByTestId('linea-aviso').filter({ hasText: 'A Almacén le falta el tope anual.' })
  await expect(tope.getByRole('button', { name: 'Ir a Facturación' })).toBeVisible()
  const afuera = sistema.getByTestId('linea-aviso').filter({ hasText: 'facturó afuera' })
  await expect(afuera.getByRole('button', { name: 'Ir a Facturación' })).toBeVisible()
  await afuera.getByRole('button', { name: 'No facturé nada afuera' }).click()
  const v = page.getByTestId('ventana-nada-afuera')
  const campo = v.getByLabel('PIN del Dueño')
  await expect(v).toBeVisible()
  if ((await campo.count()) > 0) await campo.fill(PIN_E2E)
  await v.getByRole('button', { name: 'Confirmar' }).click()
  await expect(v).toHaveCount(0)
  await expect(puesta).toContainText('Falta 1 cosa de la puesta en marcha')
  expect(cuerpos).toHaveLength(1)
})

// ADR 0094, RN-21: «Confirmé en Mercado Pago que no salió» (el estado pendiente y la respuesta, simulados).
test('caja: una devolución que no salió pasa a «devolver a mano» con PIN', async ({ page }) => {
  const parte = { id: 41, venta_numero_ticket: 12, medio: 'QR', cuenta_nombre: 'Mercado Pago Local', monto_centavos: 450_000 }
  await page.route('**/api/caja/devoluciones-tramo', (r) => r.fulfill({ json: { devoluciones: [{ ...parte, estado: 'PENDIENTE' }] } }))
  const cuerpos: unknown[] = []
  await page.route('**/api/caja/devoluciones-tramo/41/no-salio', (r) => {
    const cuerpo = r.request().postDataJSON() as { pin: string }
    cuerpos.push(cuerpo)
    if (cuerpo.pin !== PIN_E2E) return r.fulfill({ status: 403, json: { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } } })
    return r.fulfill({ json: { ...parte, estado: 'A_MANO' } })
  })
  await page.reload()
  await page.getByRole('button', { name: 'Ver', exact: true }).click()
  const v = page.getByTestId('ventana-devoluciones')
  await v.getByTestId('no-salio').click()
  const campo = v.getByLabel('PIN del Dueño')
  await expect(campo).toBeFocused()
  await campo.fill('0000')
  await page.keyboard.press('Enter')
  await expect(v.getByRole('alert')).toContainText('PIN incorrecto.')
  await expect(campo).toBeFocused()
  await campo.fill(PIN_E2E)
  await captura(page, 'devolucion-no-salio')
  await page.keyboard.press('Enter')
  await expect(v.getByRole('button', { name: 'Ya se la devolví' })).toBeVisible()
  expect(cuerpos).toEqual([{ pin: '0000' }, { pin: PIN_E2E }])
})

// RN-15: un cobro que tarda y falla, y quitar una parte, no dejan el foco en la nada.
test('cobro: el foco vuelve a un campo tras «Registrando…» y al quitar una parte', async ({ page }) => {
  await asegurarCocaCola(page)
  await producto(page)
  await escanearConLector(page, EAN)
  await expect(filaUltimo(page)).toBeVisible()
  await page.route('**/api/caja/ticket/cobrar', async (r) => {
    await new Promise((s) => setTimeout(s, 1200))
    await r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'No se pudo cobrar.' } } })
  })
  await page.keyboard.press('Space')
  const cobro = page.getByRole('dialog', { name: /^Cobrar/ })
  await expect(cobro).toBeVisible()
  await cobro.locator('[data-campo="recibido"]').fill('2500')
  await cobro.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  // U-100: ante un error del servidor la caja relee el ticket; sigue abierto y sin nada cobrado.
  await expect(cobro.getByRole('alert').filter({ hasText: 'No se cobró nada.' })).toBeVisible()
  const foco = () => page.evaluate(() => (document.activeElement === document.body ? 'body' : (document.activeElement?.getAttribute('data-campo') ?? document.activeElement?.tagName)))
  await expect.poll(foco).toBe('recibido')

  await cobro.locator('[data-campo="recibido"]').fill('1000')
  await pagarRestoCon(cobro, 'transferencia')
  await cobro.getByTestId('cobro-quitar-pago').click()
  await expect.poll(foco).not.toBe('body')
  expect(await cobro.evaluate((el) => el.contains(document.activeElement) && document.activeElement !== el)).toBe(true)
})

// ADR 0028: la búsqueda se cierra también con el mouse.
test('caja: la búsqueda tiene un botón para cerrarla', async ({ page }) => {
  await page.keyboard.press('m')
  await expect(page.getByTestId('panel-busqueda')).toBeVisible()
  await page.getByTestId('cerrar-busqueda').click()
  await expect(page.getByTestId('panel-busqueda')).toHaveCount(0)
  await expect(page.getByLabel('Código')).toBeFocused()
})

// RN-15: en la caja el Tab no sale del informe de ventas.
test('caja: el Tab no sale de la ventana del informe', async ({ page }) => {
  await page.keyboard.press('Alt+z')
  const v = page.getByRole('dialog', { name: 'Informe de ventas' })
  await expect(v).toBeVisible()
  for (let i = 0; i < 25; i++) {
    await page.keyboard.press('Tab')
    expect(await v.evaluate((el) => el.contains(document.activeElement))).toBe(true)
  }
})

// RF-21, RN-15: al entrar y salir de «Esperar transferencia» el foco queda dentro de la ventana.
test('clientes: el foco no se pierde al esperar la transferencia de un cobro de cuenta', async ({ page }) => {
  await integracionMP(page, true)
  const cuenta = await cuentaManual(page)
  const mp = await page.request.post(`/api/cuentas-cobro/${cuenta}/mp`, con({ token: `TEST-usuario-${Date.now()}-inicial`, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const r = await page.request.post('/api/clientes', con({ nombre: `Espera ${Date.now()}`, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: 120_000 }))
  const id = ((await r.json()) as { cliente: { id: number } }).cliente.id
  try {
    await page.goto(`/#/clientes/${id}`)
    await page.getByTestId('cobrar-cuenta').click()
    const v = page.getByTestId('ventana-cobro-cc')
    await v.getByTestId('cc-medio-TRANSFERENCIA').click()
    await v.getByTestId('cc-cuenta').selectOption(String(cuenta))
    await v.getByRole('button', { name: 'Esperar transferencia' }).click()
    await expect(v.getByTestId('cc-espera-cancelar')).toBeVisible()
    const dentro = () => v.evaluate((el) => el === document.activeElement || el.contains(document.activeElement))
    await expect.poll(dentro).toBe(true)
    await page.keyboard.press('Tab')
    expect(await dentro()).toBe(true)
    await captura(page, 'cc-espera-transferencia')
    // SIM-20261228 M1: recargada durante la espera, «cargar a mano» sigue con ese importe, ese medio y esa cuenta.
    await v.getByTestId('cc-espera-cancelar').click()
    await v.getByTestId('cc-espera-cancelar').click()
    await v.locator('#cc-monto').fill('500')
    await v.getByRole('button', { name: 'Esperar transferencia' }).click()
    await expect(v.getByTestId('cc-espera-cancelar')).toBeVisible()
    await page.reload()
    await page.getByTestId('cobrar-cuenta').click()
    await v.getByRole('button', { name: 'Ya pagó: cargar a mano' }).click()
    await expect(v.locator('#cc-monto')).toHaveValue('500')
    await expect(v.getByTestId('cc-medio-TRANSFERENCIA')).toHaveAttribute('aria-pressed', 'true')
    await expect(v.getByTestId('cc-cuenta')).toHaveValue(String(cuenta))
    await page.reload()
    await page.getByTestId('cobrar-cuenta').click()
    await v.getByTestId('cc-espera-cancelar').click()
    await expect(v.getByTestId('cc-espera-aviso-cancelar')).toBeVisible()
    await v.getByTestId('cc-espera-cancelar').click()
    await expect(v.getByTestId('cobro-cc-confirmar')).toBeVisible()
    await expect.poll(dentro).toBe(true)
  } finally {
    await page.request.post(`/api/cuentas-cobro/${cuenta}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
    await integracionMP(page, false)
  }
})

// ADR 0028: a 1366×768 y con historial, «Dar de baja el producto» se alcanza entero.
test('productos: a 1366×768 la baja de la ficha se alcanza', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  const id = await asegurarProducto(page, { nombre: 'Yerba Ficha Larga', precioCentavos: 300_000, codigos: [{ codigo: '7798001099023' }] })
  // Historial largo (simulado): es lo que estira la ficha.
  await page.route(`**/api/productos/${id}/historial`, (r) =>
    r.fulfill({
      json: Array.from({ length: 8 }, (_, i) => ({ id: i + 1, producto_id: id, usuario_id: 1, campo: 'PRECIO', valor_anterior_centavos: 290_000 + i * 1000, valor_nuevo_centavos: 291_000 + i * 1000, origen: 'MANUAL', fecha_hora: `2026-12-${10 + i}T12:00:00Z` })),
    }),
  )
  await page.goto(`/#/productos/${id}`)
  const baja = page.getByTestId('ficha-baja')
  await expect(page.getByTestId('historial-fila').first()).toBeAttached()
  // Sin desplazar nada ya se ve entero.
  await expect(baja).toBeInViewport({ ratio: 1 })
  await captura(page, 'ficha-1366')
  const caja = await baja.evaluate((el) => {
    const r = el.getBoundingClientRect()
    const arriba = document.elementFromPoint(r.left + r.width / 2, r.bottom - 2)
    return { abajo: r.bottom, alto: window.innerHeight, encima: el.contains(arriba) }
  })
  expect(caja.abajo).toBeLessThanOrEqual(caja.alto)
  expect(caja.encima).toBe(true)
})
