// T-PC2-09 tanda 3: cobros recibidos en Caja (panel), Configuración y pantalla completa.
// RF-80 RN-23 RN-15 RNF-03 RNF-04 CP-51 @PC-2 Acepta.
// Backend con POS_MP=falso (servidor.sh):
//   - "TEST-usuario-<id>-inicial": sin cobros al conectar.
//   - "TEST-usuario-<id>-recibidos-<n>": 3 entrantes ($3.500 CVU Recibido, $1.200 MP->MP Recibido,
//     $800 Otro ARevisar) y 1 salida ($500, se descarta).
//   - "TEST-usuario-<id>-corte": falla con ErrMPSinConexion y conserva cobros + ultima_consulta_en.
//
// Contrato de pantalla esperado:
//   - Configuración -> Cuentas de cobro: la ficha de la cuenta tiene las llaves data-testid="llave-ver-cobros" y
//     "llave-sonido" y «Guardar» de la sección (pide «PIN del Dueño», RN-21).
//   - Caja -> botón boton-cobros-recibidos -> columna con PanelCobrosRecibidos (no es modal): data-testid="panel-cobros-recibidos", filtro
//     data-testid="filtro-cuenta-cobros", enlace/botón data-testid="ver-todos-cobros",
//     aviso data-testid="aviso-cobros-offline", ítems data-testid="cobro-recibido-item"
//     (con data-testid="cobro-cuenta", data-testid="cobro-monto" y data-resaltado="true" si es nuevo).
//   - Pantalla #/cobros-recibidos: heading «Cobros» (pestaña «Cobros recibidos»),
//     filtros data-testid="filtro-cuenta-cobros" (lista desplegable) y data-testid="filtro-estado-cobros",
//     botón «Actualizar», data-testid="aviso-cobros-offline", filas data-testid="fila-cobro-recibido",
//     aviso lector data-testid="aviso-lector".
// T-PC2-07 tanda 3 (RF-77 RF-80 RN-23 CU-01 CP-06 Acepta 1): un cobro vinculado a una venta NO se oculta ni suena.
//   - Cada cobro vinculado (pago_id) lleva data-testid="cobro-vinculo" dentro de su ítem del panel
//     (cobro-recibido-item) y de su fila (fila-cobro-recibido), con el texto de etiquetaVinculoCobro:
//     «vinculado a la venta N» (caja) o «De la venta N» (pantalla), sea vínculo manual (ARevisar) o transferencia
//     integrada (Recibido): unido a una venta ya no pide revisión (ADR 0113). N sale de `venta_numero_ticket`. No se resalta
//     (data-resaltado distinto de "true") y no cuenta para el sonido.
//   - Caja: boton-confirmar-cobro (principal del modal de cobro) y medio-transferencia.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  duenoSinVerificar,
  contarTonosError,
  contarTonosOk,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
  tonosOk,
  irAGestion, irASeccionConfiguracion, TITULO_COBRO,} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

/** El panel es la columna de la derecha que abre el botón de la caja. */
async function abrirPanelCobros(page: Page) {
  await page.getByTestId('boton-cobros-recibidos').click()
  const panel = page.getByTestId('panel-cobros-recibidos')
  await expect(panel).toBeVisible()
  return panel
}

const CUIT = '20123456786'
const opciones = (data: object) => ({ headers: { Origin: ORIGEN }, data })

let secuencia = Date.now()
const nuevoUsuario = () => String(++secuencia)

async function crearCuentaMP(page: Page, nombre: string, token: string): Promise<number> {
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
      cuit: CUIT,
      tipo: 'MANUAL',
      nombre,
      alias: null,
      cvu: null,
      terminal_id: null,
      admite_transferencia: true,
      admite_qr: false,
      admite_tarjeta: false,
      pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  await conectarTokenMP(page, id, token)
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

async function confirmarPin(page: Page, pin = PIN_E2E): Promise<void> {
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
  await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

// RF-80 RN-23 CP-51 @PC-2 Acepta:
// 2 cuentas marcadas en Configuración (una con sonido y otra sin sonido); los cobros
// entrantes aparecen 1 sola vez con su cuenta, las salidas se descartan, el filtro
// funciona, el sonido respeta la configuración y con modal de cobro abierto no suena.
test('cobrosRecibidos_CP51: panel en Caja, filtro, sonido por cuenta y modal de cobro abierto', async ({ page }) => {
  test.setTimeout(60_000)
  await contarTonosOk(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarCocaCola(page)

  const uidA = nuevoUsuario()
  const uidB = nuevoUsuario()
  const nombreA = `MP Sonora ${uidA}`
  const nombreB = `MP Silenciosa ${uidB}`
  const idA = await crearCuentaMP(page, nombreA, `TEST-usuario-${uidA}-inicial`)
  const idB = await crearCuentaMP(page, nombreB, `TEST-usuario-${uidB}-inicial`)

  try {
    // 1. Configurar desde UI ambas cuentas con ver_cobros=true, A con sonido y B sin sonido (PIN RN-21).
    await irAGestion(page, 'Configuración')
    await irASeccionConfiguracion(page, 'cuentas-de-cobro')
    const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })

    // Las llaves «Ver los cobros que entran sin venta» y «Sonar cuando entra un cobro» están en la ficha de la cuenta.
    for (const [nombre, suena] of [[nombreA, true], [nombreB, false]] as const) {
      await region.getByRole('listitem').filter({ hasText: nombre }).getByRole('button').click()
      const ver = region.getByTestId('llave-ver-cobros').getByRole('switch')
      const sonido = region.getByTestId('llave-sonido').getByRole('switch')
      if ((await ver.getAttribute('aria-checked')) !== 'true') await ver.click()
      if (((await sonido.getAttribute('aria-checked')) === 'true') !== suena) await sonido.click()
      // Cada cuenta se guarda con PIN: el Dueño sale para que la segunda también lo pida (ADR 0133).
      await duenoSinVerificar(page)
      await region.getByTestId('cuenta-guardar').click()
      await confirmarPin(page)
      await expect(region.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
      await expect(ver).toHaveAttribute('aria-checked', 'true')
    }

    await page.getByTestId('volver-a-la-caja').click()
    const panel = await abrirPanelCobros(page)

    // 2. Entra cobro nuevo en cuenta con sonido (sin modal abierto) -> aparece 1 vez, resalta y suena.
    const okAntesA = await tonosOk(page)
    await conectarTokenMP(page, idA, `TEST-usuario-${uidA}-recibidos-1`)
    await actualizarCobros(page)

    const items = panel.getByTestId('cobro-recibido-item')
    await expect(items).toHaveCount(3)
    await expect(panel).not.toContainText('$500') // salida descartada (RN-23)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreA })).toHaveCount(3)
    await expect(panel.locator('[data-testid="cobro-recibido-item"][data-resaltado="true"]')).toHaveCount(3)
    await expect.poll(() => tonosOk(page)).toBeGreaterThan(okAntesA)

    // 3. Entra cobro nuevo en cuenta SIN sonido -> se resalta sin sonar (CP-51).
    const okAntesB = await tonosOk(page)
    await conectarTokenMP(page, idB, `TEST-usuario-${uidB}-recibidos-1`)
    await actualizarCobros(page)

    await expect(items).toHaveCount(6)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreB })).toHaveCount(3)
    // «Nuevo» son los que todavía no se miraron: los seis, mientras la columna no se cerró.
    await expect(panel.locator('[data-testid="cobro-recibido-item"][data-resaltado="true"]')).toHaveCount(6)
    await page.waitForTimeout(300)
    expect(await tonosOk(page)).toBe(okAntesB)

    // 4. Filtro por cuenta en el panel.
    await panel.getByTestId(`filtro-cuenta-cobros-${idA}`).click()
    await expect(items).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreA })).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreB })).toHaveCount(0)

    await panel.getByTestId(`filtro-cuenta-cobros-${idB}`).click()
    await expect(items).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreB })).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreA })).toHaveCount(0)

    await panel.getByTestId('filtro-cuenta-cobros-todas').click()
    await expect(items).toHaveCount(6)

    // 5. Con el modal de cobro abierto: no suena ni interrumpe, pero entra al panel.
    await page.keyboard.press('Escape')
    await expect(panel).toHaveCount(0)
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    await page.getByTestId('boton-cobrar').click()
    const modalCobro = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(modalCobro).toBeVisible()

    const okConModal = await tonosOk(page)
    await conectarTokenMP(page, idA, `TEST-usuario-${uidA}-recibidos-2`)
    await actualizarCobros(page)

    await expect(page.getByTestId('contador-cobros-recibidos')).toHaveText('3 nuevos')
    await expect(modalCobro).toBeVisible()
    await page.waitForTimeout(300)
    expect(await tonosOk(page)).toBe(okConModal)

    await page.keyboard.press('Escape')
    await expect(modalCobro).toHaveCount(0)
    await abrirPanelCobros(page)
    await expect(items).toHaveCount(9)
  } finally {
    await limpiarTicketSiExiste(page)
    await borrarCuenta(page, idA)
    await borrarCuenta(page, idB)
  }
})

// RF-80 RN-23 RN-15 RNF-03 RNF-04 @PC-2 Acepta:
// Navegación desde el panel a #/cobros-recibidos, datos sin payer, lector ignorado (RN-15)
// y modo offline (-corte) conservando lo ya traído + hora de última consulta.
test('cobrosRecibidos_offline_y_pantallaCompleta: tabla completa sin payer, lector ignorado y modo offline', async ({ page }) => {
  test.setTimeout(60_000)
  await contarTonosError(page)
  await abrirEmparejada(page)

  const uid = nuevoUsuario()
  const nombre = `MP Completa ${uid}`
  const id = await crearCuentaMP(page, nombre, `TEST-usuario-${uid}-recibidos-full`)

  try {
    const cfg = await page.request.put(
      `/api/cuentas-cobro/${id}/cobros`,
      opciones({ ver_cobros: true, sonido_cobros: true, pin: PIN_E2E }),
    )
    expect(cfg.status(), await cfg.text()).toBe(200)
    await actualizarCobros(page)

    await page.reload()
    const panel = await abrirPanelCobros(page)
    await panel.getByTestId('ver-todos-cobros').click()

    await expect(page).toHaveURL(/#\/cobros-recibidos$/)
    // La URL cambia antes de que se desmonte la caja: por un instante conviven los dos h2 «Cobros recibidos»
    // (ventana y panel) y el modo estricto falla sin reintentar. Se espera el h1 de la pantalla de gestión.
    await expect(page.getByRole('heading', { name: 'Cobros', exact: true, level: 1 })).toBeVisible()

    const filas = page.getByTestId('fila-cobro-recibido')
    await expect(filas).toHaveCount(3)
    const textoTabla = await page.locator('main').innerText()
    expect(textoTabla).toContain('$3.500')
    expect(textoTabla).toContain('$1.200')
    expect(textoTabla).toContain('$800')
    expect(textoTabla).toContain(nombre)
    expect(textoTabla).toContain('Para revisar: no coincide con ninguna venta')
    expect(textoTabla).not.toContain('$500')
    expect(textoTabla).not.toMatch(/payer|pagador/i)
    await expect(filas.first()).toContainText(/Hoy|Ayer|\d{2}\/\d{2}/) // I-Cobros-recibidos: «Hoy 18:10»
    await expect(filas.first()).toContainText(/\d{2}:\d{2}/)
    await expect(filas.first()).toContainText(/\d{5,}/)

    // RN-15: el lector se ignora con sonido de error en #/cobros-recibidos.
    const errAntes = await tonosError(page)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
    await expect(page).toHaveURL(/#\/cobros-recibidos$/)
    await expect(page.getByTestId('aviso-lector')).toBeVisible()

    // Caída de internet (-corte): conserva lo ya traído y muestra aviso offline + hora última consulta.
    await conectarTokenMP(page, id, `TEST-usuario-${uid}-corte`)
    await page.getByRole('button', { name: 'Actualizar' }).click()

    const avisoOffline = page.getByTestId('aviso-cobros-offline')
    await expect(avisoOffline).toBeVisible()
    await expect(avisoOffline).toContainText(/sin conexión/i)
    await expect(avisoOffline).toContainText(/\d{2}:\d{2}/)
    await expect(filas).toHaveCount(3)

    // Volver a Caja: el panel también conserva cobros y muestra aviso offline.
    await page.getByTestId('volver-a-la-caja').click()
    await abrirPanelCobros(page)
    await expect(panel.getByTestId('aviso-cobros-offline')).toBeVisible()
    await expect(panel.getByTestId('cobro-recibido-item')).toHaveCount(3)
  } finally {
    await borrarCuenta(page, id)
  }
})

// RF-80 RN-23 CU-01 CP-06 @PC-2 Acepta 1: la transferencia se confirma a mano y después MP la detecta.
// 1 candidato exacto → el cobro queda «A revisar · vinculado a la venta N», visible, sin resaltar ni sonar.
// Con el servidor e2e el vínculo real no es determinista: la ventana RN-03 corre en 0 antes / 1 min después
// (servidor.sh) y el falso fecha el cobro un minuto antes de la consulta, así que haría falta esperar ~1 min
// entre la venta y la consulta. El listado se simula con page.route; el vínculo en la base lo prueban
// TestConsultarCobrosCuenta_VinculoARevisar y TestTransfManual_OrdenInvertido (Go).
test('cobrosRecibidos_vinculoManual: el unido a una venta no pide revisión, a la venta, en el panel y en la pantalla completa', async ({ page }) => {
  test.setTimeout(60_000)
  await contarTonosOk(page)
  const ahora = new Date().toISOString()
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) =>
    r.request().method() !== 'GET'
      ? r.continue()
      : r.fulfill({
          json: {
            cobros: [
              {
                id: 9003, cuenta_cobro_id: 7002, cuenta_nombre: 'MP Vinculo', operacion_id: '898877000003',
                monto_centavos: 80_000, fecha_pago: ahora, tipo: 'OTRO_INGRESO', estado: 'ARevisar',
                pago_id: null, venta_numero_ticket: null, e2e_fin: null,
              },
              {
                id: 9002, cuenta_cobro_id: 7002, cuenta_nombre: 'MP Vinculo', operacion_id: '898877000002',
                monto_centavos: 120_000, fecha_pago: ahora, tipo: 'ENVIO_MP', estado: 'Recibido',
                pago_id: null, venta_numero_ticket: null, e2e_fin: null,
              },
              {
                id: 9001, cuenta_cobro_id: 7002, cuenta_nombre: 'MP Vinculo', operacion_id: '898877000001',
                monto_centavos: 350_000, fecha_pago: ahora, tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar',
                pago_id: 56, venta_numero_ticket: 22, e2e_fin: '487587',
              },
            ],
            cuentas: [
              {
                cuenta_cobro_id: 7002, cuenta_nombre: 'MP Vinculo', ver_cobros: true, sonido_cobros: true,
                ultima_consulta_en: ahora, ultimo_intento_en: ahora, estado_consulta: 'OK',
              },
            ],
          },
        }),
  )
  await abrirEmparejada(page)
  const texto = 'vinculado a la venta 22'
  const panel = await abrirPanelCobros(page)
  const items = panel.getByTestId('cobro-recibido-item')
  await expect(items).toHaveCount(3)
  const item = items.filter({ hasText: '$3.500' })
  await expect(item.getByTestId('cobro-vinculo')).toHaveText(texto)
  await expect(item).not.toHaveAttribute('data-resaltado', 'true')
  // Solo el cobro vinculado lleva la etiqueta; los otros no.
  await expect(panel.getByTestId('cobro-vinculo')).toHaveCount(1)

  await panel.getByTestId('ver-todos-cobros').click()
  await expect(page).toHaveURL(/#\/cobros-recibidos$/)
  const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
  await expect(fila.getByTestId('cobro-vinculo')).toHaveText('De la venta 22 · —')
  await expect(fila).not.toContainText('Para revisar')
  await expect(page.getByTestId('fila-cobro-recibido').filter({ hasText: '$1.200' }).getByTestId('cobro-vinculo')).toHaveCount(0)
})

// RF-80 RN-23 @PC-2 (I17): el cobro se usó en una venta sin que la caja se enterara; al abrir la columna se ve unido.
test('cobrosRecibidos_columnaAlDia: al abrirla no ofrece «Facturar» un cobro ya usado', async ({ page }) => {
  let usado = false
  const ahora = new Date().toISOString()
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) =>
    r.fulfill({
      json: {
        cobros: [
          {
            id: 9011, cuenta_cobro_id: 7003, cuenta_nombre: 'MP Al día', operacion_id: '898877000011',
            monto_centavos: 400_000, fecha_pago: ahora, tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar',
            pago_id: usado ? 57 : null, venta_numero_ticket: usado ? 23 : null, e2e_fin: null,
          },
        ],
        cuentas: [
          {
            cuenta_cobro_id: 7003, cuenta_nombre: 'MP Al día', ver_cobros: true, sonido_cobros: false,
            ultima_consulta_en: ahora, ultimo_intento_en: ahora, estado_consulta: 'OK',
          },
        ],
      },
    }),
  )
  await abrirEmparejada(page)
  await expect(page.getByTestId('contador-cobros-recibidos')).toBeVisible()
  usado = true
  const panel = await abrirPanelCobros(page)
  const item = panel.getByTestId('cobro-recibido-item').filter({ hasText: '$4.000' })
  await expect(item.getByTestId('cobro-vinculo')).toHaveText('vinculado a la venta 23')
  await expect(item.getByTestId('boton-facturar-cobro')).toHaveCount(0)
})

// RF-80 RN-23 @PC-2 (I21): cada cambio de la lista pregunta qué sale con el cierre; nunca más de un pedido a la vez.
test('cobrosRecibidos_marcaSinApilar: con la vista previa lenta hay un solo pedido en vuelo, en la columna y en la pantalla', async ({ page }) => {
  let enVuelo = 0
  let maximo = 0
  let pedidos = 0
  const ahora = new Date().toISOString()
  const cuenta = {
    cuenta_cobro_id: 7004, cuenta_nombre: 'MP Lenta', ver_cobros: true, sonido_cobros: false,
    ultima_consulta_en: ahora, ultimo_intento_en: ahora, estado_consulta: 'OK',
  }
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) => r.fulfill({ json: { cobros: [], cuentas: [cuenta] } }))
  await page.route('**/api/cobros-recibidos/cierre-z', async (r) => {
    pedidos++
    maximo = Math.max(maximo, ++enVuelo)
    await new Promise((listo) => setTimeout(listo, 2_000))
    enVuelo--
    const vacio = { ids: [], cantidad: 0, monto_centavos: 0, cuentas: [] }
    await r.fulfill({ json: { se_facturan: vacio, a_revisar: vacio, sin_facturar: vacio, tope: [] } }).catch(() => {})
  })
  await abrirEmparejada(page)
  await abrirPanelCobros(page)
  await expect.poll(() => pedidos, { timeout: 10_000 }).toBeGreaterThanOrEqual(1)
  await page.goto('/#/cobros-recibidos')
  const actualizar = page.getByRole('button', { name: 'Actualizar', exact: true })
  for (let i = 0; i < 4; i++) {
    const lista = page.waitForResponse((r) => r.request().method() === 'GET' && /\/api\/cobros-recibidos(\?.*)?$/.test(r.url()))
    await actualizar.click()
    await lista
  }
  // El último cambio también se pregunta, cuando termina el anterior.
  await expect.poll(() => pedidos, { timeout: 15_000 }).toBeGreaterThanOrEqual(2)
  expect(maximo).toBe(1)
})

// RF-80 RN-23 RN-12 @PC-2: transferencia integrada cuyo cobro ya estaba recibido → «vinculado a la venta N»,
// en Recibido, sin pedir revisión ni sonar. El adaptador falso no genera el mismo id de MP en el cobro recibido y
// en la transferencia integrada (los dos ids salen de hashes distintos), así que la respuesta del listado se
// simula con page.route; el vínculo en la base lo prueba TestTransferenciaIntegradaParcial (Go).
test('cobrosRecibidos_vinculoIntegrado: vinculado a la venta N, en Recibido y sin sonido', async ({ page }) => {
  test.setTimeout(60_000)
  await contarTonosOk(page)
  const ahora = new Date().toISOString()
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) =>
    r.request().method() !== 'GET'
      ? r.continue()
      : r.fulfill({
          json: {
            cobros: [
              {
                id: 9001, cuenta_cobro_id: 7001, cuenta_nombre: 'MP Integrada', operacion_id: 'mp:777001',
                monto_centavos: 350_000, fecha_pago: ahora, tipo: 'TRANSFERENCIA_CVU', estado: 'Recibido',
                pago_id: 55, venta_numero_ticket: 21, e2e_fin: null,
              },
            ],
            cuentas: [
              {
                cuenta_cobro_id: 7001, cuenta_nombre: 'MP Integrada', ver_cobros: true, sonido_cobros: true,
                ultima_consulta_en: ahora, ultimo_intento_en: ahora, estado_consulta: 'OK',
              },
            ],
          },
        }),
  )
  await abrirEmparejada(page)
  const panel = await abrirPanelCobros(page)
  const item = panel.getByTestId('cobro-recibido-item')
  await expect(item).toHaveCount(1)
  await expect(item.getByTestId('cobro-vinculo')).toHaveText('vinculado a la venta 21')
  await expect(item).not.toHaveAttribute('data-resaltado', 'true')
  expect(await tonosOk(page)).toBe(0)

  await panel.getByTestId('ver-todos-cobros').click()
  const fila = page.getByTestId('fila-cobro-recibido')
  await expect(fila).toHaveCount(1)
  await expect(fila.getByTestId('cobro-vinculo')).toHaveText('De la venta 21 · —')
  await expect(fila).not.toContainText('Para revisar')
  expect(await tonosOk(page)).toBe(0)
})
