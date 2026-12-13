// T-DIS-03 Tanda 1 (plan «Plan de pruebas»): el cobro en el diseño «Mostrador», marco y dos columnas.
// RF-06, RF-27, RN-15, ADR 0028, @PC-1. Solo presentación: los textos de hoy y los data-testid se conservan.
// Contrato de pantalla que asume la spec (ModalCobro.svelte sobre MarcoCobro, cobro/CobroSelector.svelte,
// cobro/CobroPie.svelte):
//   - Diálogo «Cobrar venta». Lista fija de medios (data-testid="cobro-selector" con los botones
//     medio-efectivo|transferencia|qr|tarjeta|fiado, aria-pressed) visible en TODOS los pasos; al abrir,
//     ninguno elegido (aria-pressed="false"). Cada medio lleva su atajo en un <kbd> (1–5).
//   - Pie: botón verde data-testid="boton-confirmar-cobro" que contiene data-testid="cobro-total" (el monto).
//   - ✕ del marco: data-testid="marco-cobro-cerrar" (= Cancelar, vuelve a la caja).
//   - Los <kbd> están ocultos sin Alt y visibles con Alt mantenido (no tapa F5–F8, J, P, Enter, Esc).
//   - Tamaños (px): botones de la lista ≥ 56, botón de confirmar del pie ≥ 60, el resto de controles ≥ 44.
// Lo que es de tanda posterior va con test.fixme.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  NOMBRE_CONFIRMAR_IMPRIMIR,
  TESTID_CERRAR_COBRO,
  TESTID_CONFIRMAR_COBRO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
} from './ayudas'

const VISTAS = [
  { width: 1366, height: 768 },
  { width: 1920, height: 1080 },
] as const
const MEDIOS = ['efectivo', 'transferencia', 'qr', 'tarjeta', 'fiado'] as const

const dialogo = (page: Page) => page.getByRole('dialog', { name: 'Cobrar venta' })
const caja = async (loc: Locator) => (await loc.boundingBox())!

async function abrirCobro(page: Page, vista: { width: number; height: number } = VISTAS[0], yaEmparejada = false): Promise<Locator> {
  await page.setViewportSize(vista)
  if (!yaEmparejada) await contarTonosError(page)
  if (!yaEmparejada) await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(150) // pausa de persona: el Espacio no es parte de una ráfaga
  await page.keyboard.press(' ')
  const d = dialogo(page)
  await expect(d).toBeVisible()
  return d
}

async function aEfectivo(page: Page, d: Locator): Promise<Locator> {
  await page.waitForTimeout(150)
  await page.keyboard.press('1')
  await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
  const recibido = d.getByLabel('Efectivo recibido')
  await expect(recibido).toBeFocused()
  return recibido
}

async function cuentaTransferenciaManual(page: Page): Promise<number> {
  const cuit = '20123456786'
  const cu = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await cu.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const c = cuits.find((x) => x.cuit === cuit)
  if (!c) {
    const r = await page.request.post('/api/cuits', { headers: { Origin: ORIGEN }, data: { cuit, razon_social: 'Almacén Don José', pin: PIN_E2E } })
    expect(r.status(), await r.text()).toBe(201)
  } else if (!c.activo) {
    const r = await page.request.post(`/api/cuits/${cuit}/reactivar`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
    expect(r.status(), await r.text()).toBe(200)
  }
  const r = await page.request.post('/api/cuentas-cobro', {
    headers: { Origin: ORIGEN },
    data: {
      cuit,
      tipo: 'MANUAL',
      nombre: `Cuenta diseño cobro ${Date.now()}`,
      alias: 'diseno.cobro',
      cvu: null,
      terminal_id: null,
      admite_transferencia: true,
      admite_qr: false,
      admite_tarjeta: false,
      pin: PIN_E2E,
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function bajaCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
}

// RF-06, ADR 0028, decisión 1 del Dueño: la lista de medios está siempre y no hay ninguno elegido al abrir.
test('cobro: la lista de medios está visible al abrir y ningún medio está elegido', async ({ page }) => {
  const d = await abrirCobro(page)
  await expect(d.getByTestId('cobro-selector')).toBeVisible()
  for (const m of MEDIOS) {
    const b = d.getByTestId(`medio-${m}`)
    await expect(b).toBeVisible()
    await expect(b).toHaveAttribute('aria-pressed', 'false')
  }
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-06: con el detalle del medio abierto la lista sigue a la vista y marca el medio elegido (con aria-pressed, no solo color).
test('cobro: la lista sigue visible en el detalle de efectivo y marca Efectivo como elegido', async ({ page }) => {
  const d = await abrirCobro(page)
  await aEfectivo(page, d)
  await expect(d.getByTestId('cobro-selector')).toBeVisible()
  await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'true')
  for (const m of ['transferencia', 'qr', 'tarjeta', 'fiado'] as const) {
    await expect(d.getByTestId(`medio-${m}`)).toBeVisible()
    await expect(d.getByTestId(`medio-${m}`)).toHaveAttribute('aria-pressed', 'false')
  }
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// ADR 0028: un medio sin cuenta se ve deshabilitado y con el texto «Sin cuenta» (no solo color).
test('cobro: un medio sin cuenta queda deshabilitado con su nota escrita', async ({ page }) => {
  const d = await abrirCobro(page)
  const trans = d.getByTestId('medio-transferencia')
  if (await trans.isEnabled()) test.skip(true, 'otra spec dejó una cuenta de transferencia: este caso no aplica')
  await expect(trans).toBeDisabled()
  await expect(trans).toContainText('Sin cuenta')
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// RF-06: el botón verde del pie lleva el monto (cobro-total adentro) en el selector y en el detalle.
for (const vista of VISTAS) {
  test(`cobro: el botón de confirmar contiene el monto y el pie se ve sin scroll a ${vista.width}x${vista.height}`, async ({ page }) => {
    const d = await abrirCobro(page, vista)
    await aEfectivo(page, d)
    const total = (await page.getByTestId('ticket-total').textContent())!.trim()
    const boton = d.getByTestId(TESTID_CONFIRMAR_COBRO)
    await expect(boton).toBeVisible()
    await expect(boton.getByTestId('cobro-total')).toHaveText(total)
    await expect(d.getByTestId('cobro-total')).toHaveCount(1)
    // Pie visible sin scroll de página: el botón y el diálogo entran en el viewport.
    const b = await caja(boton)
    expect(b.y).toBeGreaterThanOrEqual(0)
    expect(b.y + b.height).toBeLessThanOrEqual(vista.height)
    const dlg = await caja(d)
    expect(dlg.y).toBeGreaterThanOrEqual(0)
    expect(dlg.y + dlg.height).toBeLessThanOrEqual(vista.height)
    expect(await page.evaluate(() => document.documentElement.scrollHeight <= window.innerHeight + 1)).toBe(true)
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
    await limpiarTicketSiExiste(page)
  })
}

// ADR 0028, plan: controles ≥ 44 px; lista de medios ≥ 56; botón principal del pie ≥ 60.
test('cobro: controles táctiles de al menos 44 px, la lista 56 y el pie 60', async ({ page }) => {
  const d = await abrirCobro(page)
  for (const m of MEDIOS) expect((await caja(d.getByTestId(`medio-${m}`))).height).toBeGreaterThanOrEqual(56)
  await aEfectivo(page, d)
  expect((await caja(d.getByTestId(TESTID_CONFIRMAR_COBRO))).height).toBeGreaterThanOrEqual(60)
  const imprimir = d.getByRole('button', { name: NOMBRE_CONFIRMAR_IMPRIMIR })
  if ((await imprimir.count()) > 0) expect((await caja(imprimir.first())).height).toBeGreaterThanOrEqual(60)
  expect((await caja(d.getByTestId(TESTID_CERRAR_COBRO))).height).toBeGreaterThanOrEqual(44)
  // Todos los botones visibles del cobro (menos los de tandas posteriores: «+ sumar medio» y «Cambiar medio»).
  const botones = d.locator('button:visible')
  const n = await botones.count()
  for (let i = 0; i < n; i++) {
    const b = botones.nth(i)
    const id = (await b.getAttribute('data-testid')) ?? ''
    const texto = ((await b.textContent()) ?? '').trim()
    if (id.startsWith('sumar-medio-') || texto.startsWith('Cambiar medio')) continue
    const c = await caja(b)
    expect(c.height, `botón «${id || texto}»`).toBeGreaterThanOrEqual(44)
    expect(c.width, `botón «${id || texto}»`).toBeGreaterThanOrEqual(44)
  }
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// Tanda 2 (PanelEfectivo): billetes 2×3 de 56 px como mínimo, que no sacan el foco de «Efectivo recibido».
test('cobro: los billetes, Justo y Borrar miden al menos 56 px, el campo es grande y el foco sigue en «Efectivo recibido» (tanda 2)', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  expect((await caja(recibido)).height).toBeGreaterThanOrEqual(60)
  await expect(d.getByTestId('cobro-vuelto')).toBeVisible()
  for (const nombre of [/\$1\.000/, /\$2\.000/, /\$10\.000/, /\$20\.000/, /Justo/, /Borrar/]) {
    const b = d.getByRole('button', { name: nombre })
    expect((await caja(b)).height).toBeGreaterThanOrEqual(56)
    await b.click()
    await expect(recibido).toBeFocused()
  }
})

// RF-27, RN-15, decisión 3 del Dueño: los atajos son <kbd> ocultos sin Alt y visibles con Alt mantenido.
test('cobro: los atajos kbd se ocultan sin Alt y se ven con Alt mantenido', async ({ page }) => {
  const d = await abrirCobro(page)
  const kbdLista = d.getByTestId('cobro-selector').locator('kbd')
  await expect(kbdLista.first()).toBeHidden()
  await page.keyboard.down('Alt')
  await expect(kbdLista.first()).toBeVisible()
  for (const m of MEDIOS) await expect(d.getByTestId(`medio-${m}`).locator('kbd')).toBeVisible()
  await expect(d.getByTestId('medio-efectivo').locator('kbd')).toHaveText('1')
  await page.keyboard.up('Alt')
  await expect(kbdLista.first()).toBeHidden()

  // También en el detalle: Alt muestra Esc/Enter del pie y el foco no se mueve.
  const recibido = await aEfectivo(page, d)
  const kbdPie = d.getByTestId(TESTID_CONFIRMAR_COBRO).locator('kbd')
  await page.keyboard.down('Alt')
  await expect(kbdPie.first()).toBeVisible()
  await expect(recibido).toBeFocused()
  await page.keyboard.up('Alt')
  await expect(kbdPie.first()).toBeHidden()
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RN-15: en el cobro la lectura del lector (ráfaga + Enter) se ignora con sonido de error; el foco y el valor no cambian.
test('cobro: una lectura del lector se ignora con error y el foco sigue en «Efectivo recibido»', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await recibido.fill('5000')
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(d).toBeVisible()
  await expect(recibido).toHaveValue('5000')
  await expect(recibido).toBeFocused()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-06: tocar otro medio en el detalle = «Cambiar medio» + elegir el nuevo (vuelve a la lista y abre ese detalle).
test('cobro: tocar otro medio en el detalle cambia de medio', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const cuentaId = await cuentaTransferenciaManual(page)
  try {
    const d = await abrirCobro(page, VISTAS[0], true)
    await expect(d.getByTestId('medio-transferencia')).toBeEnabled()
    const recibido = await aEfectivo(page, d)
    await recibido.fill('5000')
    await d.getByTestId('medio-transferencia').click()
    await expect(d.getByTestId('cobro-transferencia')).toBeVisible()
    await expect(d.getByTestId('cobro-efectivo')).toHaveCount(0)
    await expect(d.getByTestId('medio-transferencia')).toHaveAttribute('aria-pressed', 'true')
    await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'false')
    // Y de vuelta a efectivo: el campo arranca vacío (los tramos se rehacen) y con el foco.
    await d.getByTestId('medio-efectivo').click()
    await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
    await expect(d.getByLabel('Efectivo recibido')).toBeFocused()
    await expect(d.getByLabel('Efectivo recibido')).toHaveValue('')
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaId)
  }
})

// RF-06: la ✕ del marco es Cancelar: cierra el cobro y vuelve a la caja con el ticket intacto.
test('cobro: la ✕ cierra el cobro y vuelve a la caja', async ({ page }) => {
  const d = await abrirCobro(page)
  const total = (await page.getByTestId('ticket-total').textContent())!.trim()
  await d.getByTestId(TESTID_CERRAR_COBRO).click()
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
  await limpiarTicketSiExiste(page)
})
