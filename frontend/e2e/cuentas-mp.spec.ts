// T-PC2-02 tanda 4: Configuración → Cuentas de cobro → Mercado Pago, solo con
// mouse. RF-07, RNF-04, RN-15, RN-21, RF-77, CP-39, @PC-2 HU-16.
// Backend con POS_MP=falso (servidor.sh): el prefijo del token decide la
// respuesta. Solo tokens TEST-.
//
// Contrato de pantalla:
//   - Lista «Con qué se cobra»: fila de la cuenta con data-testid="insignia-cuenta" («Conectada», «Revisar»,
//     «A mano», «Dada de baja») y "detalle-cuenta". Elegirla abre su ficha (data-testid="cuenta-ficha").
//   - Ventana «Conectar con Mercado Pago»: «Clave de Mercado Pago (Access Token)», PIN en la misma ventana y
//     «Conectar · PIN». Ventana «Elegir la caja del QR»: radios, «Usar esta caja» (pide «PIN del Dueño»).
//   - Ficha conectada: «Probar la conexión», «Cambiar la clave», «Desconectar», «Terminal Point»; «Guardar» del
//     encabezado (data-testid="cuenta-guardar").
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  PIN_E2E,
  abrirEmparejada,
  duenoSinVerificar,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
  esperarConectada,
  irAGestion, irASeccionConfiguracion, volverALaCaja, TITULO_COBRO, elegirCuenta, elegirMedio,} from './ayudas'

const CUIT = '20123456786'
const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'
const opciones = (data: object) => ({ headers: { Origin: ORIGEN }, data })

// Cada prueba usa su propio usuario de MP: no puede repetirse entre cuentas activas.
let secuencia = Date.now()
const nuevoUsuario = () => String(++secuencia)
const tokenDe = (usuario: string, cola = 'a') => `TEST-usuario-${usuario}-${cola}`

async function crearCuenta(page: Page, nombre: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const cuit = cuits.find((c) => c.cuit === CUIT)
  if (!cuit) {
    const r = await page.request.post('/api/cuits', opciones({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(201)
  } else if (!cuit.activo) {
    await page.request.post(`/api/cuits/${CUIT}/reactivar`, opciones({ pin: PIN_E2E }))
  }
  const r = await page.request.post(
    '/api/cuentas-cobro',
    opciones({
      cuit: CUIT, tipo: 'MANUAL', nombre, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function borrarCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, opciones({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, opciones({ pin: PIN_E2E }))
}

async function cuentaApi(page: Page, id: number): Promise<Record<string, unknown>> {
  const r = await page.request.get('/api/cuentas-cobro?incluir_bajas=1')
  const texto = await r.text()
  expect(texto).not.toContain('TEST-')
  return (JSON.parse(texto) as { cuentas: Array<Record<string, unknown>> }).cuentas.find((c) => c.id === id)!
}

async function confirmarPin(page: Page, pin = PIN_E2E): Promise<void> {
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
  await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

/** Elige la cuenta en la lista y toca el botón de la ficha que abre Mercado Pago; devuelve ese botón. */
async function abrirMP(page: Page, nombre: string, boton: 'Conectar con Mercado Pago' | 'Cambiar la clave') {
  const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
  await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
  const abrir = region.getByTestId('cuenta-ficha').getByRole('button', { name: boton })
  await abrir.click()
  return abrir
}

async function irAConfiguracion(page: Page) {
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'cuentas-de-cobro')
  return page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
}

const ventanaMP = (page: Page) => page.getByRole('dialog', { name: 'Conectar con Mercado Pago' })
const CLAVE = 'Clave de Mercado Pago (Access Token)'

/** Escribe la clave y el PIN en la ventana y toca «Conectar». Con `pin` null no hay campo de PIN (Dueño verificado). */
async function conectar(page: Page, token: string, pin: string | null = PIN_E2E): Promise<void> {
  const m = ventanaMP(page)
  await m.getByLabel(CLAVE).fill(token)
  if (pin !== null) await m.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
  await m.getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
}

// RF-07 RN-21 RNF-04: recorrido completo con mouse.
test('mercado pago: conectar, elegir caja, probar, cambiar la clave y desconectar', async ({ page }) => {
  test.setTimeout(60_000)
  const ajenas: string[] = []
  page.on('request', (r) => {
    if (!r.url().startsWith(ORIGEN + '/') && !r.url().startsWith('data:') && !r.url().startsWith(ORIGEN_WS + '/')) {
      ajenas.push(r.url())
    }
  })
  await abrirEmparejada(page)
  const usuario = nuevoUsuario()
  const nombre = `MP e2e ${usuario}`
  const id = await crearCuenta(page, nombre)
  try {
    const region = await irAConfiguracion(page)
    const fila = region.getByRole('listitem').filter({ hasText: nombre })
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('A mano')
    await abrirMP(page, nombre, 'Conectar con Mercado Pago')

    const modal = ventanaMP(page)
    const campo = modal.getByLabel(CLAVE)
    await expect(campo).toHaveAttribute('type', 'password')

    // Cerrar borra lo escrito.
    await campo.fill(tokenDe(usuario))
    await modal.getByRole('button', { name: 'Volver', exact: true }).click()
    await expect(modal).toHaveCount(0)
    await abrirMP(page, nombre, 'Conectar con Mercado Pago')
    await expect(campo).toHaveValue('')

    // Errores cortos; la clave queda en el campo para reintentar.
    const campoPin = modal.getByLabel('PIN del Dueño', { exact: true })
    await conectar(page, 'TEST-rechazado-e2e')
    await expect(modal.getByRole('alert')).toContainText('Mercado Pago rechazó el token.')
    await expect(campo).toHaveValue('TEST-rechazado-e2e')
    // Auditoría N-25 (ADR 0133): Mercado Pago rechazó la clave, pero el PIN fue bueno y el Dueño quedó verificado: la
    // ventana deja de pedirlo, y el foco no se pierde.
    await expect(campoPin).toHaveCount(0)
    await expect(campo).toBeFocused()
    await conectar(page, 'TEST-sinconexion-e2e', null)
    await expect(modal.getByRole('alert')).toContainText('No pudimos conectar con Mercado Pago. Probá de nuevo.')
    await expect(campo).toHaveValue('TEST-sinconexion-e2e')

    // PIN malo no conecta; con el bueno sí y pasa a elegir la caja.
    await duenoSinVerificar(page) // ADR 0133: el PIN bueno de los intentos de arriba lo había dejado verificado.
    // La pantalla lo creía verificado: el primer intento vuelve pidiendo el PIN y el campo aparece.
    await conectar(page, tokenDe(usuario), null)
    await expect(campoPin).toBeVisible()
    await conectar(page, tokenDe(usuario), PIN_MALO)
    await expect(modal.getByRole('alert')).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MANUAL' })
    await conectar(page, tokenDe(usuario))
    const caja = page.getByRole('dialog', { name: 'Elegir la caja del QR' })
    await expect(caja).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MP', mp_user_id: usuario, tiene_token: true })

    await caja.getByRole('radio', { name: /^Caja 2/ }).check()
    await duenoSinVerificar(page) // ADR 0133: conectar lo había dejado verificado.
    await caja.getByRole('button', { name: 'Usar esta caja' }).click()
    await confirmarPin(page)
    await expect(caja).toHaveCount(0)
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Conectada')
    expect((await cuentaApi(page, id)).mp_external_pos_id).toBeTruthy()

    const ficha = region.getByTestId('cuenta-ficha')
    await ficha.getByRole('button', { name: 'Probar la conexión' }).click()
    await expect(region.getByRole('status').filter({ hasText: 'conexión verificada' })).toBeVisible()
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)

    // Otra cuenta de MP: se limpia la caja.
    const otro = nuevoUsuario()
    await ficha.getByRole('button', { name: 'Cambiar la clave' }).click()
    await expect(campo).toHaveValue('')
    // ADR 0133: con el Dueño verificado, la ventana ya no trae el campo del PIN y conecta igual.
    await expect(ventanaMP(page).getByLabel('PIN del Dueño', { exact: true })).toHaveCount(0)
    await campo.fill(tokenDe(otro))
    await ventanaMP(page).getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
    await expect(caja).toBeVisible()
    await caja.getByRole('button', { name: 'Volver', exact: true }).click()
    expect(await cuentaApi(page, id)).toMatchObject({ mp_user_id: otro, mp_external_pos_id: null })

    await duenoSinVerificar(page)
    await ficha.getByRole('button', { name: 'Desconectar' }).click()
    await page.getByTestId('confirmar-accion-aceptar').click() // La pantalla creía verificado: primero pregunta.
    await confirmarPin(page)
    await expect(region.getByRole('status').filter({ hasText: 'Mercado Pago quitado.' })).toBeVisible()
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('A mano')
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MANUAL', tiene_token: false })
    expect(ajenas).toEqual([])
  } finally {
    await borrarCuenta(page, id)
  }
})

// RN-15: una lectura no llena la clave, no envía y suena el error.
test('mercado pago: el lector se ignora en la ventana', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const nombre = `MP lector ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  try {
    await irAConfiguracion(page)
    await abrirMP(page, nombre, 'Conectar con Mercado Pago')
    const modal = ventanaMP(page)
    const campo = modal.getByLabel(CLAVE)
    await campo.click()
    const antes = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, '7790895000997')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(campo).toHaveValue('')
    await expect(modal.getByRole('alert')).toContainText('Cerrá esta ventana antes de escanear.')
    await expect(modal).toBeVisible()
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-77 CP-39 @PC-2 HU-16: la cuenta conectada se sigue cobrando a mano.
test('mercado pago: transferencia y QR a mano con la cuenta conectada', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const usuario = nuevoUsuario()
  const id = await crearCuenta(page, `MP cobro ${usuario}`)
  try {
    const r = await page.request.post(`/api/cuentas-cobro/${id}/mp`, opciones({ token: tokenDe(usuario), pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
    const ean = '7798001023045'
    await asegurarProducto(page, { nombre: 'Aceite Bidón MP', precioCentavos: 1_300_000, codigos: [{ codigo: ean }] })
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)

    for (const [medio, panel] of [
      ['TRANSFERENCIA', 'cobro-transferencia'],
      ['QR', 'cobro-qr'],
    ] as const) {
      await escanearConLector(page, ean)
      await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press(' ')
      const modal = page.getByRole('dialog', { name: TITULO_COBRO })
      await expect(modal).toBeVisible()
      await page.waitForTimeout(MS_HUMANO)
      await elegirMedio(page, medio) // T-DIS-05, decisión 13: Alt+2 / Alt+3
      await elegirCuenta(modal.getByTestId(panel), id)
      const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('Enter')
      const cobro = await resp
      expect(cobro.status()).toBe(200)
      expect(cobro.request().postDataJSON()).toMatchObject({ pagos: [{ medio, cuenta_cobro_id: id }] })
      await expect(modal).toHaveCount(0)
    }
  } finally {
    await limpiarTicketSiExiste(page)
    await borrarCuenta(page, id)
  }
})

async function conectarPorApi(page: Page, id: number): Promise<void> {
  const r = await page.request.post(`/api/cuentas-cobro/${id}/mp`, opciones({ token: tokenDe(nuevoUsuario()), pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
}

// RF-07 RNF-16: foco adentro, fondo inerte, cierra con la tecla volver y devuelve el foco.
test('mercado pago: foco, fondo inerte y cierre con Alt+V', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP foco ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  try {
    for (const tecla of ['Alt+v', 'Escape']) {
      await irAConfiguracion(page)
      const abrir = await abrirMP(page, nombre, 'Conectar con Mercado Pago')
      const modal = ventanaMP(page)
      await expect(modal.getByLabel(CLAVE)).toBeFocused()
      await page.keyboard.press(tecla)
      await expect(modal).toHaveCount(0)
      await expect(abrir).toBeFocused()
      await volverALaCaja(page)
    }
    // Tras un error el foco queda en la ventana (Esc la sigue cerrando).
    await irAConfiguracion(page)
    await abrirMP(page, nombre, 'Conectar con Mercado Pago')
    await conectar(page, 'TEST-rechazado-e2e')
    await expect(ventanaMP(page).getByRole('alert')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(ventanaMP(page)).toHaveCount(0)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-07: sin cajas en Mercado Pago no se puede elegir.
test('mercado pago: sin cajas, «Usar esta caja» queda inactivo', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP listas ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  try {
    await conectarPorApi(page, id)
    await page.route('**/mp/sucursales', (r) => r.fulfill({ json: { sucursales: [] } }))
    await page.route('**/mp/cajas', (r) => r.fulfill({ json: { cajas: [] } }))
    const region = await irAConfiguracion(page)
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    await region.getByTestId('cuenta-ficha').getByRole('button', { name: 'Elegir', exact: true }).click()
    const caja = page.getByRole('dialog', { name: 'Elegir la caja del QR' })
    await expect(caja.getByRole('button', { name: 'Usar esta caja' })).toBeDisabled()
    await expect(caja.getByRole('button', { name: 'Actualizar' })).toBeVisible()
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-46 RN-21: una cuenta dada de baja puede soltar su token.
test('mercado pago: quitar en una cuenta dada de baja', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP baja ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  try {
    await conectarPorApi(page, id)
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, opciones({ pin: PIN_E2E }))
    const region = await irAConfiguracion(page)
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    await region.getByTestId(`cuenta-quitar-mp-${id}`).click()
    await confirmarPin(page)
    await expect(region.getByTestId(`cuenta-quitar-mp-${id}`)).toHaveCount(0)
    expect(await cuentaApi(page, id)).toMatchObject({ activo: false, tiene_token: false })
  } finally {
    await borrarCuenta(page, id)
  }
})

// T-PC2-06 tanda 3: RF-07 RF-53 RN-21 @PC-2 — seleccionar terminal Point y activar "mp_point".
test('mercado pago: elegir terminal Point con PIN y habilitar mp_point en Cuentas de cobro', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP Point ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  const restaurarFlags = async () => {
    const r = await page.request.get('/api/configuracion')
    if (!r.ok()) return
    const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
    await page.request.put(
      '/api/configuracion/flags',
      opciones({ huella: flags.huella, valores: { ...flags.valores, terminales: ['manual'] }, pin: PIN_E2E }),
    )
  }
  try {
    await conectarPorApi(page, id)
    const region = await irAConfiguracion(page)
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    const ficha = region.getByTestId('cuenta-ficha')
    const terminal = ficha.getByLabel('Terminal Point')
    await expect(terminal).toBeEnabled()
    await terminal.selectOption('TERM-1')
    await ficha.getByRole('checkbox', { name: 'Tarjeta con Point' }).check()
    await duenoSinVerificar(page) // ADR 0133: conectar por API (con PIN) lo había dejado verificado.
    await region.getByTestId('cuenta-guardar').click()

    await confirmarPin(page, PIN_MALO)
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' }).getByRole('alert')).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: null })
    await confirmarPin(page)
    await expect(region.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: 'TERM-1' })

    await region.getByTestId('ir-cobros-recibidos').click()
    const flags = region.getByTestId('flags-cobros')
    const point = flags.getByTestId('flag-terminales').getByLabel('Cobrar con tarjeta en el Point')
    if ((await point.getAttribute('aria-checked')) !== 'true') await point.click()
    // Con las opciones sin guardar, ir a una cuenta pregunta antes de perderlas.
    await region.getByTestId(`cuenta-cobro-${id}`).getByRole('button').click()
    const salida = page.getByRole('dialog', { name: 'Hay cambios sin guardar' })
    await expect(salida).toContainText('en las opciones')
    await salida.getByRole('button', { name: 'Seguir editando' }).click()
    await expect(point).toBeChecked()
    // Propuesta 0149: un solo «Guardar» por sección, arriba.
    await region.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
    await expect(region.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0) // ADR 0133: ya verificado.
    const feat = (await (await page.request.get('/api/caja/features')).json()) as { terminales: string[] }
    expect(feat.terminales).toEqual(expect.arrayContaining(['manual', 'mp_point']))
  } finally {
    await restaurarFlags()
    await borrarCuenta(page, id)
  }
})

// I15 (RF-07, RF-53, RN-21, ADR 0029): conectar no prende el cobro con Mercado Pago; la ficha lo avisa y lo prende con PIN.
test('mercado pago: la ficha avisa que la caja cobra a mano y lo prende con PIN', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP Aviso ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  const ponerFlags = async (cambios: object) => {
    const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
    const r = await page.request.put('/api/configuracion/flags', opciones({ huella: flags.huella, valores: { ...flags.valores, ...cambios }, pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
  }
  const features = async () => (await (await page.request.get('/api/caja/features')).json()) as { mp_integracion_enabled: boolean; terminales: string[] }
  try {
    await ponerFlags({ mp_integracion_enabled: false, terminales: ['manual'] })
    await conectarPorApi(page, id)
    const region = await irAConfiguracion(page)
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    const ficha = region.getByTestId('cuenta-ficha')
    const aviso = ficha.getByTestId('mp-apagado')
    await expect(aviso).toContainText('La caja todavía cobra a mano.')
    await aviso.getByRole('button', { name: 'Prender' }).click()
    await confirmarPin(page)
    await expect(aviso).toHaveCount(0)
    expect(await features()).toMatchObject({ mp_integracion_enabled: true, terminales: ['manual'] })

    // Con la terminal elegida, falta el Point.
    await expect(ficha.getByLabel('Terminal Point')).toBeEnabled()
    await ficha.getByLabel('Terminal Point').selectOption('TERM-1')
    await ficha.getByRole('checkbox', { name: 'Tarjeta con Point' }).check()
    // ADR 0133: con el PIN de recién, lo que sigue se guarda sin volver a pedirlo.
    await region.getByTestId('cuenta-guardar').click()
    await expect(aviso).toContainText('El Point todavía se cobra a mano.')
    await aviso.getByRole('button', { name: 'Prender' }).click()
    await expect(aviso).toHaveCount(0)
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)
    expect((await features()).terminales).toEqual(['manual', 'mp_point'])
  } finally {
    await ponerFlags({ mp_integracion_enabled: false, terminales: ['manual'] })
    await borrarCuenta(page, id)
  }
})

// M101 (RF-07, RF-53, RN-21, RN-26): vaciar la terminal la saca de verdad; la comisión no se borra (se pone 0) y la
// caja del QR elegida se cambia por otra. Nunca «Guardado.» sin haber guardado.
test('mercado pago: vaciar terminal, comisión o caja no dice «Guardado.» en falso', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP Vaciar ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  const comisionTarjeta = async () => {
    const r = await page.request.get(`/api/cuentas-cobro/${id}/comisiones`)
    const { vigentes } = (await r.json()) as { vigentes: Array<{ medio: string; comision_pb: number }> }
    return vigentes.find((v) => v.medio === 'TARJETA')?.comision_pb
  }
  try {
    await conectarPorApi(page, id)
    const region = await irAConfiguracion(page)
    await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
    const ficha = region.getByTestId('cuenta-ficha')
    const guardar = region.getByTestId('cuenta-guardar')
    const guardado = region.getByRole('status').filter({ hasText: 'Guardado.' })
    const pin = page.getByRole('dialog', { name: 'PIN del Dueño' })
    const terminal = ficha.getByLabel('Terminal Point')
    const caja = ficha.getByLabel('Caja del QR')
    const comision = ficha.getByLabel('Comisión de tarjeta a mano')
    await expect(terminal).toBeEnabled()
    await terminal.selectOption('TERM-1')
    await caja.selectOption({ index: 1 })
    await comision.fill('1,5')
    await guardar.click()
    await confirmarPin(page)
    await expect(guardado).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: 'TERM-1', mp_external_pos_id: expect.any(String) })
    expect(await comisionTarjeta()).toBe(150)

    // Terminal: el vacío se guarda.
    await terminal.selectOption('')
    await guardar.click()
    await expect(guardado).toBeVisible()
    await expect(pin).toHaveCount(0) // ADR 0133: ya verificado.
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: null })

    // Comisión: vacía no se guarda ni pide el PIN; con 0 sí.
    await comision.fill('')
    await duenoSinVerificar(page) // Así, si intentara guardar, saldría la ventana del PIN.
    await guardar.click()
    await expect(region.getByRole('alert').filter({ hasText: 'Poné 0 si no cobra comisión.' })).toBeVisible()
    await expect(pin).toHaveCount(0)
    await expect(guardado).toHaveCount(0)
    await comision.fill('0')
    await guardar.click()
    await confirmarPin(page)
    await expect(guardado).toBeVisible()
    expect(await comisionTarjeta()).toBe(0)

    // Caja del QR: con una elegida ya no se ofrece «Sin elegir».
    await expect(caja.getByRole('option', { name: 'Sin elegir' })).toHaveCount(0)
  } finally {
    await borrarCuenta(page, id)
  }
})
