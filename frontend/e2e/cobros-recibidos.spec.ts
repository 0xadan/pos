// T-PC2-09 tanda 3: cobros recibidos en Caja (panel), Configuración y pantalla completa.
// RF-80 RN-23 RN-15 RNF-03 RNF-04 CP-51 @PC-2 Acepta.
// Backend con POS_MP=falso (servidor.sh):
//   - "TEST-usuario-<id>-inicial": sin cobros al conectar.
//   - "TEST-usuario-<id>-recibidos-<n>": 3 entrantes ($3.500 CVU Recibido, $1.200 MP->MP Recibido,
//     $800 Otro ARevisar) y 1 salida ($500, se descarta).
//   - "TEST-usuario-<id>-corte": falla con ErrMPSinConexion y conserva cobros + ultima_consulta_en.
//
// Contrato de pantalla esperado:
//   - Configuración -> Cuentas de cobro: cada cuenta activa conectada a MP tiene checkboxes
//     «Ver cobros» y «Sonido», y botón «Guardar cobros» (pide «PIN del Dueño», RN-21).
//   - Caja -> PanelCobrosRecibidos: data-testid="panel-cobros-recibidos", select
//     data-testid="filtro-cuenta-cobros", enlace/botón data-testid="ver-todos-cobros",
//     aviso data-testid="aviso-cobros-offline", ítems data-testid="cobro-recibido-item"
//     (con data-testid="cobro-cuenta", data-testid="cobro-monto" y data-resaltado="true" si es nuevo).
//   - Pantalla #/cobros-recibidos: heading «Cobros recibidos», enlace «Volver a la caja»,
//     filtros data-testid="filtro-cuenta-cobros" y data-testid="filtro-estado-cobros",
//     botón «Actualizar», data-testid="aviso-cobros-offline", filas data-testid="fila-cobro-recibido",
//     aviso lector data-testid="aviso-lector".
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  contarTonosOk,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
  tonosOk,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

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
  await d.getByLabel('PIN', { exact: true }).fill(pin)
  await d.getByRole('button', { name: 'Confirmar' }).click()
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
    await page.getByRole('link', { name: 'Configuración' }).click()
    const region = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })

    const filaA = region.getByRole('listitem').filter({ hasText: nombreA })
    await filaA.getByLabel('Ver cobros').check()
    await filaA.getByLabel('Sonido').check()
    await filaA.getByRole('button', { name: 'Guardar cobros' }).click()
    await confirmarPin(page)

    const filaB = region.getByRole('listitem').filter({ hasText: nombreB })
    await filaB.getByLabel('Ver cobros').check()
    await filaB.getByLabel('Sonido').uncheck()
    await filaB.getByRole('button', { name: 'Guardar cobros' }).click()
    await confirmarPin(page)

    await page.getByRole('link', { name: 'Volver a la caja' }).click()
    const panel = page.getByTestId('panel-cobros-recibidos')
    await expect(panel).toBeVisible()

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
    await expect(panel.locator('[data-testid="cobro-recibido-item"][data-resaltado="true"]')).toHaveCount(3)
    await page.waitForTimeout(300)
    expect(await tonosOk(page)).toBe(okAntesB)

    // 4. Filtro por cuenta en el panel.
    const filtro = panel.getByTestId('filtro-cuenta-cobros')
    await filtro.selectOption(String(idA))
    await expect(items).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreA })).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreB })).toHaveCount(0)

    await filtro.selectOption(String(idB))
    await expect(items).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreB })).toHaveCount(3)
    await expect(panel.getByTestId('cobro-cuenta').filter({ hasText: nombreA })).toHaveCount(0)

    await filtro.selectOption('')
    await expect(items).toHaveCount(6)

    // 5. Con el modal de cobro abierto: no suena ni interrumpe, pero entra al panel.
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    await page.getByTestId('boton-cobrar').click()
    const modalCobro = page.getByRole('dialog', { name: 'Cobrar venta' })
    await expect(modalCobro).toBeVisible()

    const okConModal = await tonosOk(page)
    await conectarTokenMP(page, idA, `TEST-usuario-${uidA}-recibidos-2`)
    await actualizarCobros(page)

    await expect(items).toHaveCount(9)
    await expect(modalCobro).toBeVisible()
    await page.waitForTimeout(300)
    expect(await tonosOk(page)).toBe(okConModal)

    await page.keyboard.press('Escape')
    await expect(modalCobro).toHaveCount(0)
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
    const panel = page.getByTestId('panel-cobros-recibidos')
    await expect(panel).toBeVisible()
    await panel.getByTestId('ver-todos-cobros').click()

    await expect(page).toHaveURL(/#\/cobros-recibidos$/)
    await expect(page.getByRole('heading', { name: 'Cobros recibidos' })).toBeVisible()

    const filas = page.getByTestId('fila-cobro-recibido')
    await expect(filas).toHaveCount(3)
    const textoTabla = await page.locator('main').innerText()
    expect(textoTabla).toContain('$3.500')
    expect(textoTabla).toContain('$1.200')
    expect(textoTabla).toContain('$800')
    expect(textoTabla).toContain(nombre)
    expect(textoTabla).toContain('Recibido')
    expect(textoTabla).toContain('A revisar')
    expect(textoTabla).not.toContain('$500')
    expect(textoTabla).not.toMatch(/payer|pagador/i)
    await expect(filas.first()).toContainText(/\d{2}\/\d{2}\/\d{4}/)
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
    await page.getByRole('link', { name: 'Volver a la caja' }).click()
    await expect(panel.getByTestId('aviso-cobros-offline')).toBeVisible()
    await expect(panel.getByTestId('cobro-recibido-item')).toHaveCount(3)
  } finally {
    await borrarCuenta(page, id)
  }
})
