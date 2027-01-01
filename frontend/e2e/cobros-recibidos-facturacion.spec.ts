// T-PC3-11 tanda 1 (frontend): facturación automática de cobros recibidos.
// RF-81 RN-23 RN-21 CP-48 CP-50 (sin escenario Gherkin @PC-3: hueco 1 del plan). POS_MP=falso y POS_ARCA=falso.
//
// Contrato de pantalla (ver docs/tareas/T-PC3-11/03-pruebas-frontend.md):
//   Configuración -> Cuentas de cobro: la ficha de la cuenta tiene la llave «Facturarlos solos», con el
//     checkbox «Facturar automáticamente», select «Rubro de facturación», botón «Guardar facturación» (PIN del Dueño), y con la opción activa
//     botones «Pausar facturación» / «Reanudar facturación» (PIN). data-testid="facturacion-estado" = Apagada | Activa | Pausada.
//   #/cobros-recibidos, fila data-testid="fila-cobro-recibido": cobro-factura-estado (texto fiscal),
//     boton-facturar-cobro, boton-no-es-venta (pregunta antes), boton-volver-a-revisar, boton-nc-cobro (ventana con PIN),
//     cobro-motivo-revisar. Un botón no permitido no se renderiza.
// Supuesto del arnés falso: los cobros del token «-recibidos-<n>» llevan fecha_pago de «ahora» (>= facturar_desde).
import { expect, test, type Locator, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarTurnoAbierto, duenoSinVerificar, cerrarTurnoPorAPI, CUIT_FACTURABLE, prepararCuitFacturable, irAGestion, irASeccionConfiguracion } from './ayudas'
import { apartarPagosAnotadosAjenos } from './ayudas-conciliacion'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const opciones = (data: object) => ({ headers: { Origin: ORIGEN }, data })
let secuencia = Date.now()
const nuevoUsuario = () => String(++secuencia)

async function crearCuentaMP(page: Page, nombre: string, token: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const cuit = cuits.find((c) => c.cuit === CUIT_FACTURABLE)
  if (!cuit) {
    const r = await page.request.post('/api/cuits', opciones({ cuit: CUIT_FACTURABLE, razon_social: 'Almacén Facturable', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(201)
  } else if (!cuit.activo) {
    await page.request.post(`/api/cuits/${CUIT_FACTURABLE}/reactivar`, opciones({ pin: PIN_E2E }))
  }
  await prepararCuitFacturable(page)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    opciones({
      cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  await conectarTokenMP(page, id, token)
  const cfg = await page.request.put(`/api/cuentas-cobro/${id}/cobros`, opciones({ ver_cobros: true, sonido_cobros: false, pin: PIN_E2E }))
  expect(cfg.status(), await cfg.text()).toBe(200)
  return id
}

async function conectarTokenMP(page: Page, id: number, token: string): Promise<void> {
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, opciones({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
}

async function actualizarCobros(page: Page): Promise<void> {
  const r = await page.request.post('/api/cobros-recibidos/actualizar', opciones({}))
  expect(r.status(), await r.text()).toBe(200)
}

async function borrarCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, opciones({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, opciones({ pin: PIN_E2E }))
}

async function rubroAlmacen(page: Page): Promise<number> {
  const r = await page.request.get('/api/rubros')
  const rubros = (await r.json()) as Array<{ id: number; nombre: string }>
  const a = rubros.find((x) => x.nombre === 'Almacén')
  if (!a) throw new Error('rubro Almacén no encontrado')
  return a.id
}

async function activarPorApi(page: Page, id: number, activo: boolean, rubroId: number): Promise<void> {
  const r = await page.request.put(`/api/cuentas-cobro/${id}/facturacion`, opciones({ activo, rubro_id: rubroId, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
}

async function confirmarPin(page: Page, pin = PIN_E2E): Promise<void> {
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
  await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

/** RF-81 RN-21 (ADR 0111): «Facturar» pide el PIN del Dueño en la misma ventana. */
async function confirmarFacturar(page: Page): Promise<void> {
  const d = page.getByTestId('modal-facturar-cobro')
  await d.getByTestId('ventana-pin-campo').fill(PIN_E2E)
  await page.getByTestId('modal-facturar-cobro-confirmar').click()
}

/** «Hacer la nota de crédito» lleva el PIN dentro de su ventana (I-Nota-de-credito-y-pausa). */
async function confirmarPinNC(page: Page, pin = PIN_E2E): Promise<Locator> {
  const d = page.getByRole('dialog', { name: 'Hacer la nota de crédito' })
  await expect(d).toBeVisible()
  await d.getByTestId('ventana-pin-campo').fill(pin)
  await d.getByTestId('ventana-pin-aceptar').click()
  return d
}

// El worker fiscal emite después de la acción y la lista no se refresca sola: se recarga hasta que se cumpla.
async function recargarHasta(page: Page, cuentaId: number, comprobar: () => Promise<void>): Promise<void> {
  await expect(async () => {
    await page.reload()
    await irACobros(page, cuentaId)
    await comprobar()
  }).toPass({ timeout: 25_000 })
}

async function irACobros(page: Page, cuentaId: number): Promise<void> {
  await page.goto('/#/cobros-recibidos')
  await expect(page.getByRole('heading', { name: 'Cobros', exact: true, level: 1 })).toBeVisible()
  await page.getByTestId('filtro-cuenta-cobros').selectOption(String(cuentaId))
}

const fila = (page: Page, monto: string) => page.getByTestId('fila-cobro-recibido').filter({ hasText: monto })

/** La facturación está en la ficha de la cuenta: llave «Facturarlos solos», rubro y «Guardar» de la sección. */
async function abrirCuenta(page: Page, nombre: string): Promise<{ ficha: Locator; llave: Locator; guardar: Locator }> {
  const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
  await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
  const ficha = region.getByTestId('cuenta-ficha')
  await expect(ficha).toBeVisible()
  return { ficha, llave: ficha.getByTestId('llave-facturar').getByRole('switch'), guardar: region.getByTestId('cuenta-guardar') }
}

// RF-81 RF-20 RN-23.1 RN-21 CP-48 (ADR 0114): activar con PIN desde Configuración; el cobro nuevo no sale al llegar:
// «Se factura con el cierre de caja» y la Factura C sale al cerrar. Un «Otro ingreso» no se factura.
test('cobrosFacturacion_CP48: activar con PIN, llega el cobro y la Factura C sale con el cierre de caja', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const uid = nuevoUsuario()
  const nombre = `MP Auto ${uid}`
  apartarPagosAnotadosAjenos()
  const id = await crearCuentaMP(page, nombre, `TEST-usuario-${uid}-inicial`)
  try {
    // Primera consulta sin cobros: las siguientes miran solo lo reciente (ventana corta), o sea después de activar (RN-23.2).
    await actualizarCobros(page)
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    const f = await abrirCuenta(page, nombre)
    await expect(f.llave).toHaveAttribute('aria-checked', 'false')
    await expect(f.ficha.getByTestId('llave-facturar')).toContainText(
      'Las facturas salen con el cierre de caja, solo de los cobros sin dudas. Los demás quedan para revisar.',
    )

    await f.llave.click()
    await f.ficha.getByLabel('Rubro de la factura').selectOption({ label: 'Almacén' })
    // La cuenta se preparó con PIN por la API (ADR 0133): el Dueño sale para que el PIN equivocado se pruebe de verdad.
    await duenoSinVerificar(page)
    await f.guardar.click()
    await confirmarPin(page, '0000') // PIN equivocado: no activa (RN-21)
    await confirmarPin(page) // la ventana sigue abierta: se reintenta con el PIN bueno
    await expect(page.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await expect(f.llave).toHaveAttribute('aria-checked', 'true')

    await conectarTokenMP(page, id, `TEST-usuario-${uid}-recibidos-1`)
    await actualizarCobros(page)
    await irACobros(page, id)
    await expect(fila(page, '$3.500').getByTestId('cobro-al-cierre')).toHaveText('Se factura con el cierre de caja')
    await expect(fila(page, '$3.500').getByTestId('cobro-factura-estado')).toHaveCount(0)

    await cerrarTurnoPorAPI(page)
    // El worker fiscal emite después del cierre y la lista no se refresca sola: se recarga hasta que aparezca.
    await expect(async () => {
      await page.reload()
      await irACobros(page, id)
      await expect(fila(page, '$3.500').getByTestId('cobro-factura-estado')).toHaveText(/Factura C \d{4}-\d{8}/, { timeout: 1_500 })
    }).toPass({ timeout: 25_000 })
    await expect(fila(page, '$3.500').getByTestId('boton-facturar-cobro')).toHaveCount(0)
    await expect(fila(page, '$3.500').getByTestId('boton-nc-cobro')).toBeVisible()
    // CP-50: otro ingreso (RN-23.1) no se factura y queda a revisar.
    await expect(fila(page, '$800').getByTestId('cobro-factura-estado')).toHaveCount(0)
    await expect(fila(page, '$800').getByTestId('boton-nc-cobro')).toHaveCount(0)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-81 RN-23.2 CP-50: con la cuenta pausada no sale nada; reanudar no recoge lo anterior;
// el cobro queda Recibido y se factura a mano.
test('cobrosFacturacion_CP50: pausar con PIN, no factura y se factura a mano', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  const uid = nuevoUsuario()
  const nombre = `MP Pausa ${uid}`
  const id = await crearCuentaMP(page, nombre, `TEST-usuario-${uid}-inicial`)
  const rubro = await rubroAlmacen(page)
  try {
    await activarPorApi(page, id, true, rubro)
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    const f = await abrirCuenta(page, nombre)
    await expect(f.llave).toHaveAttribute('aria-checked', 'true')
    // «Ver los cobros» y «Facturarlos solos» van atadas, y se avisa antes de guardar (ADR 0047).
    const ver = f.ficha.getByTestId('llave-ver-cobros').getByRole('switch')
    const aviso = f.ficha.getByTestId('aviso-facturar-solos')
    await expect(aviso).toHaveCount(0)
    await ver.click()
    await expect(f.llave).toHaveAttribute('aria-checked', 'false')
    await expect(aviso).toContainText('Esta cuenta deja de facturar sola.')
    await f.llave.click()
    await expect(ver).toHaveAttribute('aria-checked', 'true')
    await expect(aviso).toHaveCount(0)
    await f.llave.click()
    await f.guardar.click()
    await confirmarPin(page)
    await expect(f.ficha.getByTestId('llave-facturar')).toContainText('Pausada')

    await conectarTokenMP(page, id, `TEST-usuario-${uid}-recibidos-2`)
    await actualizarCobros(page)
    await irACobros(page, id)
    const cobro = fila(page, '$3.500')
    await expect(cobro).toBeVisible()
    await expect(cobro.getByTestId('cobro-factura-estado')).toHaveCount(0)

    // Facturar a mano ignora la pausa (hueco 11) y pide el PIN del Dueño (ADR 0111); el de «Pausar» lo dejó
    // verificado (ADR 0133), así que antes sale.
    await duenoSinVerificar(page)
    await page.reload()
    await irACobros(page, id)
    // Pregunta antes: «Volver» no factura nada.
    await cobro.getByTestId('boton-facturar-cobro').click()
    await expect(page.getByRole('dialog', { name: '¿Facturar este cobro?' })).toBeVisible()
    await page.getByTestId('modal-facturar-cobro-volver').click()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    await expect(cobro.getByTestId('boton-facturar-cobro')).toBeFocused()
    await expect(cobro.getByTestId('cobro-factura-estado')).toHaveCount(0)
    await cobro.getByTestId('boton-facturar-cobro').click()
    await confirmarFacturar(page)
    await expect(page.getByTestId('aviso-cobros')).toBeVisible()
    // El worker emite después del clic y la lista no se refresca sola: se recarga hasta que aparezca.
    await expect(async () => {
      await page.reload()
      await irACobros(page, id)
      await expect(fila(page, '$3.500').getByTestId('cobro-factura-estado')).toHaveText(/Factura C \d{4}-\d{8}|Factura pedida: esperando a ARCA/, { timeout: 1_500 })
    }).toPass({ timeout: 25_000 })
    await expect(fila(page, '$3.500').getByTestId('boton-facturar-cobro')).toHaveCount(0)

    // Reanudar (PIN) no factura retroactivo: el $1.200 sigue sin factura.
    await page.goto('/#/configuracion/cuentas-de-cobro')
    const f2 = await abrirCuenta(page, nombre)
    await f2.llave.click()
    await duenoSinVerificar(page)
    await f2.guardar.click()
    await confirmarPin(page)
    await expect(page.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await expect(f2.llave).toHaveAttribute('aria-checked', 'true')
    await irACobros(page, id)
    await expect(fila(page, '$1.200').getByTestId('cobro-factura-estado')).toHaveCount(0)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-81 RN-23.3: «No es venta» y «Volver a revisar» sin PIN; y NC con PIN sobre una factura de cobro.
test('cobrosFacturacion_NoEsVenta_y_NC: marcar, volver a revisar y nota de crédito con PIN', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  const uid = nuevoUsuario()
  const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'
  const nombre = `MP NC ${uid}`
  const id = await crearCuentaMP(page, nombre, `TEST-usuario-${uid}-recibidos-3`)
  const rubro = await rubroAlmacen(page)
  try {
    await actualizarCobros(page)
    await irACobros(page, id)

    const mp = fila(page, '$1.200')
    await mp.getByTestId('boton-no-es-venta').click()
    await page.getByTestId('modal-no-es-venta-confirmar').click()
    await expect(mp.getByTestId('boton-facturar-cobro')).toHaveCount(0)
    await expect(mp.getByTestId('boton-volver-a-revisar')).toBeVisible()
    await expect(mp).toContainText('No es venta')
    await mp.getByTestId('boton-volver-a-revisar').click()
    await expect(mp.getByTestId('boton-volver-a-revisar')).toHaveCount(0)

    // N-37: el backend pide el PIN (cobro que hace esperar a un pago): se pide en la ventana y se reintenta con él.
    const cuerposNoEsVenta: unknown[] = []
    await page.route(/\/api\/cobros-recibidos\/\d+\/no-es-venta$/, async (r) => {
      const cuerpo = r.request().postDataJSON() as { pin?: string } | null
      cuerposNoEsVenta.push(cuerpo)
      if (cuerpo?.pin === PIN_E2E) return r.fulfill({ json: { cobro: {} } })
      return r.fulfill({ status: 409, json: { error: { codigo: 'pin_requerido', mensaje: 'Ingresá el PIN del Dueño para marcar que no es venta.' } } })
    })
    await mp.getByTestId('boton-no-es-venta').click()
    await page.getByTestId('modal-no-es-venta-confirmar').click()
    const conPin = page.getByTestId('modal-no-es-venta-pin')
    await expect(conPin).toContainText('Ingresá el PIN del Dueño para marcar que no es venta.')
    // El Dueño figura verificado para la pantalla: la ventana queda como confirmación y el campo sale al insistir el backend.
    const campo = conPin.getByTestId('ventana-pin-campo')
    if ((await campo.count()) === 0) await page.getByTestId('modal-no-es-venta-pin-confirmar').click()
    await campo.fill(PIN_E2E)
    await page.getByTestId('modal-no-es-venta-pin-confirmar').click()
    await expect(conPin).toHaveCount(0)
    expect(cuerposNoEsVenta.at(-1)).toEqual({ pin: PIN_E2E })
    await page.unroute(/\/api\/cobros-recibidos\/\d+\/no-es-venta$/)

    // Sin rubro de la cuenta no se puede facturar a mano (hueco 13); con rubro, sí.
    await expect(mp.getByTestId('boton-facturar-cobro')).toHaveCount(0)
    const cartel = page.getByTestId('cobro-aviso-rubro')
    await expect(cartel).toContainText(`Falta elegir el rubro de ${nombre}.`)
    // U-081: el botón abre la cuenta que nombra, y el rubro se elige sin prender «Facturarlos solos».
    await cartel.getByRole('link', { name: 'Ir a Cuentas de cobro' }).click()
    const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
    const ficha = region.getByTestId('cuenta-ficha')
    await expect(ficha.getByLabel('Nombre', { exact: true })).toHaveValue(nombre)
    await expect(ficha.getByTestId('llave-facturar').getByRole('switch')).toHaveAttribute('aria-checked', 'false')
    await ficha.getByLabel('Rubro de la factura').selectOption(String(rubro))
    await duenoSinVerificar(page)
    const enviado = page.waitForRequest((r) => r.method() === 'PUT' && r.url().endsWith(`/api/cuentas-cobro/${id}/facturacion`))
    await region.getByTestId('cuenta-guardar').click()
    await confirmarPin(page)
    expect((await enviado).postDataJSON()).toMatchObject({ activo: false, rubro_id: rubro })
    await expect(page.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await duenoSinVerificar(page)
    await irACobros(page, id)
    await page.reload()
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const cvu = fila(page, '$3.500')
    await cvu.getByTestId('boton-facturar-cobro').click()
    await confirmarFacturar(page)
    await expect(page.getByTestId('aviso-cobros')).toBeVisible()
    await recargarHasta(page, id, async () => {
      await expect(fila(page, '$3.500').getByTestId('cobro-factura-estado')).toHaveText(/Factura C \d{4}-\d{8}/, { timeout: 1_500 })
    })

    // NC total con PIN (RN-21): PIN equivocado no la hace. «Facturar» dejó al Dueño verificado (ADR 0133): sale.
    await duenoSinVerificar(page)
    await page.reload()
    await irACobros(page, id)
    await cvu.getByTestId('boton-nc-cobro').click()
    const dialogoPin = await confirmarPinNC(page, PIN_MALO)
    // Esc se ignora mientras se envía: esperar a que vuelva el error (el campo se vacía).
    await expect(dialogoPin.getByRole('alert')).not.toContainText(/nota de crédito/i)
    await page.keyboard.press('Escape')
    await expect(dialogoPin).toHaveCount(0)
    await expect(cvu.getByTestId('cobro-factura-estado')).toHaveText(/Factura C \d{4}-\d{8}$/)
    await cvu.getByTestId('boton-nc-cobro').click()
    await confirmarPinNC(page)
    // Recargar antes de que termine el pedido lo cancelaría: esperar a que se cierre el diálogo.
    await expect(dialogoPin).toHaveCount(0)
    await recargarHasta(page, id, async () => {
      await expect(fila(page, '$3.500').getByTestId('cobro-factura-estado')).toContainText('anulada con nota de crédito', { timeout: 1_500 })
    })
    await expect(fila(page, '$3.500').getByTestId('boton-nc-cobro')).toHaveCount(0)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-81 RN-21 RN-23 (ADR 0111): si puede ser plata ya anotada, se muestran los candidatos; «Facturar igual» repite
// con `confirmar` y el PIN, y «No facturar» no pide nada más. El 409 se simula (el cálculo lo prueba Go).
test('cobrosFacturacion_pagoAnotado: PIN, lista de candidatos, «No facturar» y «Facturar igual»', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  const uid = nuevoUsuario()
  const id = await crearCuentaMP(page, `MP Anotado ${uid}`, `TEST-usuario-${uid}-recibidos-4`)
  const rubro = await rubroAlmacen(page)
  const cuerpos: unknown[] = []
  await page.route(/\/api\/cobros-recibidos\/\d+\/facturar$/, async (r) => {
    const cuerpo = r.request().postDataJSON() as { confirmar?: boolean }
    cuerpos.push(cuerpo)
    if (cuerpo.confirmar === true) return r.fulfill({ json: { ok: true } })
    return r.fulfill({
      status: 409,
      json: {
        error: {
          codigo: 'pago_anotado',
          mensaje: 'Puede ser un pago que ya anotaste.',
          motivos: [
            { motivo: 'pago_anotado', mensaje: 'Puede ser un pago que ya anotaste.' },
            { motivo: 'restaurado', mensaje: 'Puede haberse facturado antes de recuperar la copia.' },
            { motivo: 'cobro_abierto', mensaje: 'La caja está esperando una transferencia por este monto.' },
          ],
          candidatos: [
            {
              pago_id: 1, fecha_hora: new Date().toISOString(), medio: 'TRANSFERENCIA', monto_centavos: 350_000, cuenta_cobro_id: id, cuenta: 'Local',
              venta_numero_ticket: 1284, cobro_de_cuenta: false, cliente: '', factura: { estado: 'FacturadaCAE', numero: 1902, punto_venta: 3 },
            },
            {
              pago_id: 2, fecha_hora: new Date().toISOString(), medio: 'QR', monto_centavos: 340_000, cuenta_cobro_id: id, cuenta: 'Local',
              venta_numero_ticket: null, cobro_de_cuenta: true, cliente: 'Marta Gómez', factura: null,
            },
          ],
        },
      },
    })
  })
  try {
    await activarPorApi(page, id, false, rubro)
    await actualizarCobros(page)
    await irACobros(page, id)
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    await confirmarFacturar(page)
    const lista = page.getByTestId('modal-pago-anotado')
    await expect(lista).toContainText('Revisá antes de facturar')
    await expect(lista.getByTestId('aviso-antes-de-facturar')).toHaveCount(3)
    await expect(lista).toContainText('Puede haberse facturado antes de recuperar la copia.')
    await expect(lista).toContainText('Hay un cobro abierto en la caja por ese monto.')
    if (process.env.CAPTURAS) {
      await page.setViewportSize({ width: 1920, height: 1080 })
      await page.screenshot({ path: `${process.env.CAPTURAS}/f-facturar-varios.png` })
    }
    await expect(lista.getByTestId('pago-posible')).toHaveCount(2)
    await expect(lista.getByTestId('pago-posible').first()).toContainText('Venta 1.284')
    await expect(lista.getByTestId('pago-posible').first()).toContainText('Factura C 0003-00001902')
    await expect(lista.getByTestId('pago-posible').nth(1)).toContainText('Cobro de cuenta de Marta Gómez')
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(lista).toHaveCount(0)
    await expect(fila(page, '$3.500').getByTestId('boton-facturar-cobro')).toBeFocused()
    expect(cuerpos).toEqual([{ pin: PIN_E2E }])

    // Auditoría N-20 (ADR 0133): un pedido con PIN que vuelve con dudas hace releer el operador. La preparación ya
    // había dejado verificado al Dueño por la API, así que desde acá ninguna de las dos ventanas pide el PIN.
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    await expect(page.getByTestId('modal-facturar-cobro').getByTestId('ventana-pin-campo')).toHaveCount(0)
    await page.getByTestId('modal-facturar-cobro-confirmar').click()
    await expect(lista).toBeVisible()
    await expect(lista.getByTestId('ventana-pin-campo')).toHaveCount(0)
    await page.getByTestId('modal-pago-anotado-confirmar').click()
    await expect(page.getByTestId('aviso-cobros')).toContainText('Factura pedida.')
    expect(cuerpos.at(-1)).toEqual({ pin: '', confirmar: true })
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-81 RN-23 (propuesta 0161, punto 12; U-141 y D20): un cobro «A revisar» abre directo la ventana de la duda, con el
// importe que va a salir. Una duda que aparece recién al facturar se muestra antes de confirmar. Las respuestas se simulan.
test('cobrosFacturacion_aRevisar: una sola ventana, y otra vez solo si aparece una duda nueva', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  const uid = nuevoUsuario()
  const id = await crearCuentaMP(page, `MP Una ventana ${uid}`, `TEST-usuario-${uid}-recibidos-6`)
  const rubro = await rubroAlmacen(page)
  const devuelto = { motivo: 'devuelto', mensaje: 'x', monto_devuelto_centavos: 100_000, monto_a_facturar_centavos: 250_000 }
  let alFacturar: unknown[] = [devuelto]
  const cuerpos: unknown[] = []
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, async (r) => {
    const respuesta = await r.fetch()
    const cuerpo = (await respuesta.json()) as { cobros: Array<Record<string, unknown>> }
    for (const c of cuerpo.cobros) {
      if (c.cuenta_cobro_id === id && c.monto_centavos === 350_000) {
        Object.assign(c, { estado: 'ARevisar', motivo_a_revisar: 'devuelto', monto_devuelto_centavos: 100_000, monto_a_facturar_centavos: 250_000 })
      }
    }
    await r.fulfill({ response: respuesta, json: cuerpo })
  })
  await page.route(/\/api\/cobros-recibidos\/\d+\/dudas$/, (r) => r.fulfill({ json: { motivos: [devuelto], candidatos: [] } }))
  await page.route(/\/api\/cobros-recibidos\/\d+\/facturar$/, async (r) => {
    const cuerpo = r.request().postDataJSON() as { confirmar?: boolean }
    cuerpos.push(cuerpo)
    if (cuerpo.confirmar === true) return r.fulfill({ json: { ok: true } })
    return r.fulfill({ status: 409, json: { error: { codigo: 'pago_anotado', mensaje: 'x', motivos: alFacturar, candidatos: [] } } })
  })
  try {
    await activarPorApi(page, id, false, rubro)
    await actualizarCobros(page)
    await irACobros(page, id)
    const revisar = page.getByTestId('modal-pago-anotado')
    const avisos = revisar.getByTestId('aviso-antes-de-facturar')
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    await expect(avisos).toHaveCount(1)
    await expect(revisar).toContainText('Mercado Pago devolvió $1.000 de este cobro.')
    await expect(revisar.getByText('$2.500', { exact: true })).toBeVisible()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    expect(cuerpos).toEqual([])
    if (process.env.CAPTURAS) {
      await page.setViewportSize({ width: 1920, height: 1080 })
      await page.screenshot({ path: `${process.env.CAPTURAS}/f-facturar-a-revisar.png` })
    }

    // Al facturar Mercado Pago no contesta: esa duda no se había mostrado, así que no se confirma sola.
    alFacturar = [devuelto, { motivo: 'sin_comprobar', mensaje: 'x' }]
    await revisar.getByTestId('ventana-pin-campo').fill(PIN_E2E)
    await page.getByTestId('modal-pago-anotado-confirmar').click()
    await expect(avisos).toHaveCount(2)
    await expect(revisar).toContainText('No se pudo preguntar a Mercado Pago si este cobro se devolvió.')
    expect(cuerpos).toEqual([{ pin: PIN_E2E }])
    await page.getByTestId('modal-pago-anotado-volver').click()
    await expect(revisar).toHaveCount(0)

    // Con las mismas dudas que se mostraron, «Facturar igual» alcanza.
    alFacturar = [devuelto]
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    await expect(avisos).toHaveCount(1)
    await page.getByTestId('modal-pago-anotado-confirmar').click()
    await expect(page.getByTestId('aviso-cobros')).toContainText('Factura pedida.')
    expect(cuerpos.slice(1)).toEqual([{ pin: '' }, { pin: '', confirmar: true }])
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-81 RN-23 (ADR 0114): con toda la plata devuelta no hay nada que confirmar. El 409 se simula (el falso no devuelve).
test('cobrosFacturacion_devuelto: toda la plata devuelta, sin «Facturar igual»', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page)
  const uid = nuevoUsuario()
  const id = await crearCuentaMP(page, `MP Devuelto ${uid}`, `TEST-usuario-${uid}-recibidos-5`)
  const rubro = await rubroAlmacen(page)
  await page.route(/\/api\/cobros-recibidos\/\d+\/facturar$/, (r) =>
    r.fulfill({ status: 409, json: { error: { codigo: 'cobro_devuelto', mensaje: 'Mercado Pago devolvió toda la plata de este cobro. No se factura.' } } }),
  )
  try {
    await activarPorApi(page, id, false, rubro)
    await actualizarCobros(page)
    await irACobros(page, id)
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    if (process.env.CAPTURAS) {
      await page.setViewportSize({ width: 1920, height: 1080 })
      await page.screenshot({ path: `${process.env.CAPTURAS}/f-facturar-primera.png` })
    }
    await confirmarFacturar(page)
    await expect(page.getByText('No se puede facturar: la plata se devolvió entera.')).toBeVisible()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    await expect(page.getByTestId('modal-pago-anotado')).toHaveCount(0)

    // Si la lista ya dice que no queda nada por facturar, lo avisa sin abrir una ventana por $0 ni pedir la factura.
    await page.route(/\/api\/cobros-recibidos(\?.*)?$/, async (r) => {
      const respuesta = await r.fetch()
      const cuerpo = (await respuesta.json()) as { cobros: Array<Record<string, unknown>> }
      for (const c of cuerpo.cobros) if (c.cuenta_cobro_id === id) Object.assign(c, { monto_devuelto_centavos: c.monto_centavos, monto_a_facturar_centavos: 0 })
      await r.fulfill({ response: respuesta, json: cuerpo })
    })
    let pedidos = 0
    page.on('request', (r) => {
      if (/\/(facturar|dudas)$/.test(r.url())) pedidos++
    })
    await page.reload()
    await irACobros(page, id)
    await fila(page, '$3.500').getByTestId('boton-facturar-cobro').click()
    await expect(page.getByText('No se puede facturar: la plata se devolvió entera.')).toBeVisible()
    await expect(page.getByTestId('modal-facturar-cobro')).toHaveCount(0)
    expect(pedidos).toBe(0)
  } finally {
    await borrarCuenta(page, id)
  }
})
