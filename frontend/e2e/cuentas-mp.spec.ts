// T-PC2-02 tanda 4: Configuración → Cuentas de cobro → Mercado Pago, solo con
// mouse. RF-07, RNF-04, RN-15, RN-21, RF-77, CP-39, @PC-2 HU-16.
// Backend con POS_MP=falso (servidor.sh): el prefijo del token decide la
// respuesta. Solo tokens TEST-.
//
// Contrato de pantalla:
//   - Tarjeta de la cuenta (T-DIS-06, lienzo Configuracion): insignia «✓ Conectada» / «Manual»
//     (data-testid="insignia-cuenta"), segunda línea con CUIT y medios (data-testid="detalle-cuenta"),
//     «Probar» (solo conectada) y «Editar». «Editar» abre «Cuenta: <nombre>» con el botón
//     «Conectar…» (sin conectar) o «Configurar…» (conectada), que abre el de Mercado Pago.
//   - Diálogo «Mercado Pago: <nombre>» con la ✕ «Cerrar». Sin conectar: campo
//     «Token de Mercado Pago» (password) y «Conectar · PIN» en el pie.
//   - Conectada: «Usuario <mp_user_id>», «Verificar de nuevo», «Volver a vincular la cuenta»
//     (muestra el campo y «Guardar token»), «Quitar Mercado Pago», selects
//     «Sucursal», «Caja» y «Terminal Point» (se cargan al abrir), «Guardar caja»
//     y «Guardar terminal» (T-PC2-06).
//   - Configuración → Cuentas de cobro (flag-terminales): checkbox «Mercado Pago Point».
//   - role="status" con el resultado, role="alert" con el error,
//     data-testid="avisos-mp" con los avisos.
//   - Conectar, Guardar token, Guardar caja, Guardar terminal y Quitar piden «PIN del Dueño».
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  PIN_E2E,
  abrirEmparejada,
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

/** T-DIS-06: «Editar» en la tarjeta y, en la cuenta, el botón de Mercado Pago (cierra la cuenta y abre MP). */
async function abrirMP(page: Page, nombre: string, boton: 'Conectar…' | 'Configurar…') {
  const editar = page
    .getByRole('region', { name: 'Cuentas de cobro', exact: true })
    .getByRole('listitem')
    .filter({ hasText: nombre })
    .getByRole('button', { name: 'Editar' })
  await editar.click()
  await page.getByRole('dialog', { name: `Cuenta: ${nombre}` }).getByRole('button', { name: boton, exact: true }).click()
  return editar
}

async function irAConfiguracion(page: Page) {
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'cuentas-de-cobro')
  return page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
}

// RF-07 RN-21 RNF-04: recorrido completo con mouse.
test('mercado pago: conectar, elegir caja, verificar, reemplazar y quitar', async ({ page }) => {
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
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Manual')
    await expect(fila.getByRole('button', { name: 'Probar' })).toHaveCount(0)
    await abrirMP(page, nombre, 'Conectar…')

    const modal = page.getByRole('dialog', { name: `Mercado Pago: ${nombre}` })
    const campo = modal.getByLabel('Token de Mercado Pago')
    await expect(campo).toHaveAttribute('type', 'password')

    // Cerrar borra lo escrito.
    await campo.fill(tokenDe(usuario))
    await modal.getByRole('button', { name: 'Cerrar', exact: true }).click()
    await expect(modal).toHaveCount(0)
    await abrirMP(page, nombre, 'Conectar…')
    await expect(campo).toHaveValue('')

    // Errores cortos; el token queda en el campo para reintentar (revisión F4: se vacía al conectar o al cerrar).
    for (const [token, mensaje] of [
      ['TEST-rechazado-e2e', 'Mercado Pago rechazó el token.'],
      ['TEST-sinconexion-e2e', 'No pudimos conectar con Mercado Pago. Probá de nuevo.'],
    ]) {
      await campo.fill(token)
      await modal.getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
      await confirmarPin(page)
      await expect(modal.getByRole('alert')).toContainText(mensaje)
      await expect(campo).toHaveValue(token)
    }

    // Cancelar el PIN no borra el token; PIN malo no conecta; con el bueno sí.
    await campo.fill(tokenDe(usuario))
    await modal.getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
    await page.getByRole('dialog', { name: 'PIN del Dueño' }).getByTestId('ventana-pin-cerrar').click()
    await expect(campo).toHaveValue(tokenDe(usuario))
    await modal.getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
    await expect(campo).toHaveValue(tokenDe(usuario))
    await confirmarPin(page, PIN_MALO)
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' }).getByRole('alert')).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MANUAL' })
    await confirmarPin(page)
    await expect(modal.getByRole('status')).toContainText('Cuenta conectada.')
    await expect(modal.getByText(`Usuario ${usuario}`)).toBeVisible()
    await expect(modal.getByTestId('avisos-mp')).toContainText('Sin caja elegida: no sirve para cobrar con QR.')
    await expect(campo).toHaveCount(0)
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('✓ Conectada')
    await expect(fila.getByTestId('detalle-cuenta')).toContainText('QR sin caja elegida')
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MP', mp_user_id: usuario, tiene_token: true })

    // Caja de la sucursal elegida; fuera de PDV solo avisa.
    await modal.getByLabel('Sucursal').selectOption('S2')
    await expect(modal.getByLabel('Caja', { exact: true }).locator('option[value="CAJA1"]')).toHaveCount(0)
    await modal.getByLabel('Caja', { exact: true }).selectOption('CAJA2')
    await modal.getByRole('button', { name: 'Guardar caja' }).click()
    await confirmarPin(page)
    await expect(modal.getByRole('status')).toContainText('Caja guardada.')
    await expect(modal.getByTestId('avisos-mp')).toContainText('no está en modo PDV')
    await expect(fila.getByTestId('detalle-cuenta')).toContainText('QR de la caja')
    expect(await cuentaApi(page, id)).toMatchObject({ mp_store_id: 'S2', mp_external_pos_id: 'CAJA2' })

    // Al reabrir muestra la caja guardada.
    await modal.getByRole('button', { name: 'Cerrar', exact: true }).click()
    await abrirMP(page, nombre, 'Configurar…')
    await expect(modal.getByLabel('Sucursal')).toHaveValue('S2')
    await expect(modal.getByLabel('Caja', { exact: true })).toHaveValue('CAJA2')

    await modal.getByRole('button', { name: 'Verificar de nuevo' }).click()
    await expect(modal.getByRole('status')).toContainText('Token verificado.')
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)

    // Otra cuenta de MP: se limpian sucursal y caja.
    const otro = nuevoUsuario()
    await modal.getByRole('button', { name: 'Volver a vincular la cuenta' }).click()
    await expect(campo).toHaveValue('')
    await campo.fill(tokenDe(otro))
    await modal.getByRole('button', { name: 'Guardar token' }).click()
    await confirmarPin(page)
    await expect(modal.getByRole('status')).toContainText('Token reemplazado.')
    await expect(modal.getByText(`Usuario ${otro}`)).toBeVisible()
    await expect(campo).toHaveCount(0)
    await expect(modal.getByLabel('Sucursal')).toHaveValue('')
    await expect(modal.getByLabel('Caja', { exact: true })).toHaveValue('')

    await modal.getByRole('button', { name: 'Quitar Mercado Pago' }).click()
    await confirmarPin(page)
    await expect(modal.getByRole('status')).toContainText('Mercado Pago quitado.')
    await expect(campo).toHaveValue('')
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Manual')
    expect(await cuentaApi(page, id)).toMatchObject({ tipo: 'MANUAL', tiene_token: false })
    expect(ajenas).toEqual([])
  } finally {
    await borrarCuenta(page, id)
  }
})

// RN-15: una lectura no llena el token, no envía y suena el error.
test('mercado pago: el lector se ignora en el diálogo', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const nombre = `MP lector ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  try {
    await irAConfiguracion(page)
    await abrirMP(page, nombre, 'Conectar…')
    const modal = page.getByRole('dialog', { name: `Mercado Pago: ${nombre}` })
    const campo = modal.getByLabel('Token de Mercado Pago')
    await campo.click()
    const antes = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, '7790895000997')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(campo).toHaveValue('')
    await expect(modal.getByRole('alert')).toContainText('Cerrá esta ventana antes de escanear.')
    await expect(modal).toBeVisible()
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)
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

async function abrirDialogo(page: Page, nombre: string, boton: 'Conectar…' | 'Configurar…') {
  await irAConfiguracion(page)
  // Al cerrar Mercado Pago el foco vuelve a «Editar» de la tarjeta.
  const abrir = await abrirMP(page, nombre, boton)
  return { abrir, modal: page.getByRole('dialog', { name: `Mercado Pago: ${nombre}` }) }
}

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
      const { abrir, modal } = await abrirDialogo(page, nombre, 'Conectar…')
      await expect(modal.getByLabel('Token de Mercado Pago')).toBeFocused()
      await expect(page.locator('[inert]').getByRole('heading', { name: 'Configuración', includeHidden: true })).toHaveCount(1)
      await page.keyboard.press(tecla)
      await expect(modal).toHaveCount(0)
      await expect(abrir).toBeFocused()
      await expect(page.locator('[inert]')).toHaveCount(0)
      await volverALaCaja(page)
    }
    // Al cancelar el PIN el foco queda en el diálogo.
    const { modal } = await abrirDialogo(page, nombre, 'Conectar…')
    await modal.getByLabel('Token de Mercado Pago').fill('TEST-rechazado-e2e')
    await modal.getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
    await page.getByRole('dialog', { name: 'PIN del Dueño' }).getByTestId('ventana-pin-cerrar').click()
    await expect.poll(() => modal.evaluate((d) => d.contains(document.activeElement))).toBe(true)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-07: mientras cargan las listas no se puede guardar; listas vacías avisan.
test('mercado pago: cargando, listas vacías y reemplazo cancelado', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `MP listas ${nuevoUsuario()}`
  const id = await crearCuenta(page, nombre)
  let soltar!: () => void
  const espera = new Promise<void>((r) => (soltar = r))
  try {
    await conectarPorApi(page, id)
    await page.route('**/mp/sucursales', async (r) => {
      await espera
      await r.fulfill({ json: { sucursales: [] } })
    })
    await page.route('**/mp/cajas', (r) => r.fulfill({ json: { cajas: [] } }))
    const { modal } = await abrirDialogo(page, nombre, 'Configurar…')
    await expect(modal.getByText('Cargando…')).toBeVisible()
    await expect(modal.getByLabel('Sucursal')).toBeDisabled()
    await expect(modal.getByLabel('Caja', { exact: true })).toBeDisabled()
    await expect(modal.getByRole('button', { name: 'Guardar caja' })).toBeDisabled()
    soltar()
    await expect(modal.getByText('No hay sucursales. Creala en Mercado Pago.')).toBeVisible()
    await expect(modal.getByText('No hay cajas. Creala en Mercado Pago.')).toBeVisible()
    await expect(modal.getByText('Cargando…')).toHaveCount(0)
    await expect(modal.getByRole('button', { name: 'Guardar caja' })).toBeDisabled()
    expect((await modal.getByRole('button', { name: 'Cerrar', exact: true }).boundingBox())!.height).toBeGreaterThanOrEqual(48)

    const reemplazar = modal.getByRole('button', { name: 'Volver a vincular la cuenta' })
    await reemplazar.click()
    await expect(modal.getByLabel('Token de Mercado Pago')).toBeFocused()
    await modal.getByRole('button', { name: 'Cancelar' }).click()
    await expect(modal.getByLabel('Token de Mercado Pago')).toHaveCount(0)
    await expect(reemplazar).toBeFocused()
  } finally {
    soltar()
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
    const fila = region.getByRole('listitem').filter({ hasText: nombre })
    // Lienzo 00f4: en una cuenta dada de baja, «Quitar Mercado Pago» está en el «⋯» de la tarjeta.
    await fila.getByTestId(`cuenta-menu-${id}`).click()
    await page.getByTestId(`cuenta-quitar-mp-${id}`).click()
    await confirmarPin(page)
    await fila.getByTestId(`cuenta-menu-${id}`).click()
    await expect(page.getByTestId(`cuenta-quitar-mp-${id}`)).toHaveCount(0)
    await page.keyboard.press('Escape')
    expect(await cuentaApi(page, id)).toMatchObject({ activo: false, tiene_token: false })
  } finally {
    await borrarCuenta(page, id)
  }
})

// T-PC2-06 tanda 3: RF-07 RF-53 RN-21 @PC-2 — seleccionar terminal Point y activar "mp_point" en Cuentas de cobro.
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
    const { modal } = await abrirDialogo(page, nombre, 'Configurar…')
    const selectTerminal = modal.getByLabel('Terminal Point')
    await expect(selectTerminal).toBeEnabled()
    await selectTerminal.selectOption('TERM-1')
    await modal.getByRole('button', { name: 'Guardar terminal' }).click()

    await confirmarPin(page, PIN_MALO)
    await expect(page.getByRole('dialog', { name: 'PIN del Dueño' }).getByRole('alert')).toBeVisible()
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: null })

    await confirmarPin(page)
    await expect(modal.getByRole('status')).toContainText('Terminal guardada.')
    expect(await cuentaApi(page, id)).toMatchObject({ terminal_id: 'TERM-1' })

    await modal.getByRole('button', { name: 'Cerrar', exact: true }).click()
    // La lista dice «Point» (como el lienzo) y la cuenta muestra el id de la terminal.
    const fila = page.getByRole('region', { name: 'Cuentas de cobro', exact: true }).getByRole('listitem').filter({ hasText: nombre })
    await expect(fila.getByTestId('detalle-cuenta')).toContainText('Point')
    await fila.getByRole('button', { name: 'Editar' }).click()
    await expect(page.getByRole('dialog', { name: `Cuenta: ${nombre}` }).getByTestId('cuenta-mp-detalle')).toContainText('Terminal Point: TERM-1')
    await page.keyboard.press('Escape')
    await abrirMP(page, nombre, 'Configurar…')
    await expect(modal.getByLabel('Terminal Point')).toHaveValue('TERM-1')
    await modal.getByRole('button', { name: 'Cerrar', exact: true }).click()

    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    const regOpciones = page.getByRole('region', { name: 'Cobro con Mercado Pago', exact: true })
    const checkPoint = regOpciones.getByTestId('flag-terminales').getByLabel('Cobrar con tarjeta en el Point')
    await expect(checkPoint).toBeEnabled()
    await checkPoint.check()
    await regOpciones.getByRole('button', { name: 'Guardar' }).click()
    await confirmarPin(page)
    await expect(regOpciones.getByRole('status')).toBeVisible()

    await page.reload()
    await expect(regOpciones.getByTestId('flag-terminales').getByLabel('Cobrar con tarjeta en el Point')).toBeChecked()
    const feat = (await (await page.request.get('/api/caja/features')).json()) as { terminales: string[] }
    expect(feat.terminales).toEqual(expect.arrayContaining(['manual', 'mp_point']))
  } finally {
    await restaurarFlags()
    await borrarCuenta(page, id)
  }
})
