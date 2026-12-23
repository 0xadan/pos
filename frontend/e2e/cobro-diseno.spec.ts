// T-DIS-03 Tanda 1 (plan «Plan de pruebas»): el cobro en el diseño «Mostrador», marco y dos columnas.
// RF-06, RF-27, RN-15, ADR 0028, @PC-1. Solo presentación: los textos de hoy y los data-testid se conservan.
// Contrato de pantalla que asume la spec (ModalCobro.svelte sobre MarcoCobro, cobro/CobroSelector.svelte,
// cobro/CobroPie.svelte):
//   - Diálogo «Cobrar». Lista fija de medios (data-testid="cobro-selector" con los botones
//     medio-efectivo|transferencia|qr|tarjeta|fiado, aria-pressed) visible en TODOS los pasos; al abrir,
//     ninguno elegido (aria-pressed="false"). Cada medio lleva su atajo en un <kbd> (Alt+1…Alt+5).
//   - Pie: botón verde data-testid="boton-confirmar-cobro" que contiene data-testid="cobro-total" (el monto).
//   - ✕ del marco: data-testid="marco-cobro-cerrar" (= Cancelar, vuelve a la caja).
//   - Los <kbd> están ocultos sin Alt y visibles con Alt mantenido (no tapa F5–F8, J, P, Enter, Esc).
//   - Tamaños (px): botones de la lista ≥ 56, botón de confirmar del pie ≥ 60, el resto de controles ≥ 44.
// Tanda 3 (cobro/PanelTransferencia, PanelQR, PanelTarjeta y cobro/EstadoEspera):
//   - En cada panel de medio digital, el select «Cuenta de cobro» (data-campo="cuenta") mide ≥ 52 px y todo
//     campo o botón visible ≥ 44 px (marca, cuotas, recargo, lote, cupón y últimos 4 en tarjeta Manual).
//   - La espera (esperando-qr) se arma con data-testid="estado-espera-icono" (aria-hidden, data-tono=
//     espera|aviso|error, texto «…», «!» o «✕»), "estado-espera-titulo" y "estado-espera-texto", más la cuenta
//     regresiva (qr-cuenta-regresiva) y botones ≥ 44 px.
// Tanda 4 (cobro/PanelFiado): con el fiado elegido se ven «Debe hoy», «Esta compra» y «Va a deber»
//   (data-testid cobro-fiado-debe-hoy|esta-compra|va-a-deber), la banda «Dentro del límite. Le quedan…»
//   (cobro-fiado-dentro), «Sin tope» o, si supera el límite, cobro-alerta-limite (pide PIN); controles ≥ 44 px.
// Lo que es de tanda posterior va con test.fixme.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  NOMBRE_CONFIRMAR_IMPRIMIR,
  TESTID_CERRAR_COBRO,
  TESTID_CONFIRMAR_COBRO,
  MS_HUMANO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  esperarConectada,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError, LABEL_RECIBIDO, TITULO_COBRO, elegirCuenta, elegirMedio, NOMBRE_SUMAR_MEDIO,
  TITULO_CLIENTE,
} from './ayudas'

const VISTAS = [
  { width: 1366, height: 768 },
  { width: 1920, height: 1080 },
] as const
const MEDIOS = ['efectivo', 'transferencia', 'qr', 'tarjeta', 'fiado'] as const

const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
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
  await elegirMedio(page, 'EFECTIVO')
  await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
  const recibido = d.getByLabel(LABEL_RECIBIDO)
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

// RF-06, ADR 0028, decisión 1 del Dueño (T-DIS-05): la lista de medios está siempre y el cobro abre con Efectivo elegido.
test('cobro: la lista de medios está visible al abrir y Efectivo ya viene elegido', async ({ page }) => {
  const d = await abrirCobro(page)
  await expect(d.getByTestId('cobro-selector')).toBeVisible()
  for (const m of MEDIOS) {
    const b = d.getByTestId(`medio-${m}`)
    await expect(b).toBeVisible()
    await expect(b).toHaveAttribute('aria-pressed', m === 'efectivo' ? 'true' : 'false')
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
  // Aislado: la lista de cuentas llega vacía, sin depender de lo que dejaron otras specs.
  await page.route('**/api/cuentas-cobro', (r) =>
    r.request().method() === 'GET' ? r.fulfill({ json: { cuentas: [] } }) : r.fallback())
  const d = await abrirCobro(page)
  const trans = d.getByTestId('medio-transferencia')
  await expect(trans).toBeDisabled()
  await expect(trans).toContainText('Sin cuenta')
  // T-DIS-11 (propuesta 0059): tocarlo (el botón es aria-disabled, no disabled) o Alt+3 avisan qué falta y dónde se agrega.
  await trans.click({ force: true })
  await expect(d.getByText('No hay una cuenta de Transferencia cargada. Se agrega en Configuración › Cuentas de cobro.')).toBeVisible()
  await page.keyboard.press('Alt+3')
  await expect(d.getByText('No hay una cuenta de QR cargada. Se agrega en Configuración › Cuentas de cobro.')).toBeVisible()
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// RF-06: el total del ticket va en la franja verde (lienzo «Todas las pantallas y flujos», CobroTotal) y el
// botón del pie dice «Cobrar» con el monto en su nombre accesible.
for (const vista of VISTAS) {
  test(`cobro: el total va en la franja verde, el botón lo nombra y el pie se ve sin scroll a ${vista.width}x${vista.height}`, async ({ page }) => {
    const d = await abrirCobro(page, vista)
    await aEfectivo(page, d)
    const total = (await page.getByTestId('ticket-total').textContent())!.trim()
    const boton = d.getByTestId(TESTID_CONFIRMAR_COBRO)
    await expect(boton).toBeVisible()
    await expect(d.getByRole('complementary', { name: 'Total y medio de pago' }).getByTestId('cobro-total')).toHaveText(total)
    await expect(d.getByTestId('cobro-total')).toHaveCount(1)
    await expect(boton).toHaveAccessibleName(`Cobrar ${total}`)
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

// Tanda 2 (PanelEfectivo): billetes 2×3 de 56 px como mínimo, que no sacan el foco de «Recibido en efectivo».
test('cobro: los billetes, Justo y Borrar miden al menos 56 px, el campo es grande y el foco sigue en «Recibido en efectivo» (tanda 2)', async ({ page }) => {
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
  await expect(d.getByTestId('medio-efectivo').locator('kbd')).toHaveText('Alt+1')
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
test('cobro: una lectura del lector se ignora con error y el foco sigue en «Recibido en efectivo»', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await recibido.fill('5000')
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(d).toBeVisible()
  await expect(recibido).toHaveValue('$5.000')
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
    await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
    await expect(d.getByLabel(LABEL_RECIBIDO)).toHaveValue('')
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
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
  await limpiarTicketSiExiste(page)
})

// ---- Tanda 3: transferencia, QR, tarjeta y sus esperas ----

async function cuentaManualTodos(page: Page): Promise<number> {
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
      cuit, tipo: 'MANUAL', nombre: `Cuenta paneles ${Date.now()}`, alias: 'paneles.cobro', cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: true, admite_tarjeta: true, pin: PIN_E2E,
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

// ADR 0028: en los paneles de transferencia, QR y tarjeta, la cuenta (chip o select) mide ≥ 52 px y todo control ≥ 44 px.
for (const vista of VISTAS) {
  test(`cobro: los paneles de transferencia, QR y tarjeta tienen controles táctiles a ${vista.width}x${vista.height} (tanda 3)`, async ({ page }) => {
    await contarTonosError(page)
    await abrirEmparejada(page)
    const cuentaId = await cuentaManualTodos(page)
    try {
      const d = await abrirCobro(page, vista, true)
      for (const medio of ['transferencia', 'qr', 'tarjeta'] as const) {
        await d.getByTestId(`medio-${medio}`).click()
        const panel = d.getByTestId(`cobro-${medio}`)
        await expect(panel).toBeVisible()
        // T-DIS-05 tanda 5: la cuenta va en chips (role=radio) de 52 px, o en un <select> con más de 4.
        const campoCuenta = panel.locator('[data-campo="cuenta"]')
        const cuenta = (await campoCuenta.evaluate((el) => el.tagName)) === 'SELECT' ? campoCuenta : campoCuenta.getByRole('radio').first()
        expect((await caja(cuenta)).height, `cuenta de ${medio}`).toBeGreaterThanOrEqual(52)
        const controles = panel.locator('input:visible, select:visible, button:visible')
        const n = await controles.count()
        for (let i = 0; i < n; i++) {
          const c = await caja(controles.nth(i))
          const id = (await controles.nth(i).getAttribute('id')) ?? (await controles.nth(i).textContent()) ?? ''
          expect(c.height, `control «${id.trim()}» de ${medio}`).toBeGreaterThanOrEqual(44)
        }
        if (medio === 'tarjeta') {
          for (const campo of ['Marca', 'Cuotas', 'Recargo (%)', 'Lote', 'Cupón']) {
            await expect(panel.getByLabel(campo)).toBeVisible()
          }
          await expect(panel.getByTestId('cobro-tarjeta-recargo')).toBeVisible()
          await expect(panel.getByTestId('cobro-tarjeta-total')).toBeVisible()
        }
        // El pie sigue entero en pantalla.
        const b = await caja(d.getByTestId(TESTID_CONFIRMAR_COBRO))
        expect(b.y + b.height).toBeLessThanOrEqual(vista.height)
      }
      await page.keyboard.press('Escape')
      await expect(d).toHaveCount(0)
    } finally {
      await limpiarTicketSiExiste(page)
      await bajaCuenta(page, cuentaId)
    }
  })
}

// La espera del QR (ícono, título, cuenta regresiva, botones ≥ 44 px, vencido = aviso) la cubre
// e2e/cobro-medios-diseno.spec.ts con los textos del lienzo (T-DIS-05, tanda 5).

// Tanda 4: tres cifras del fiado con los valores del cliente, banda de límite / alerta / Sin tope, controles táctiles.
// RF-06, RN-21, CP-34, ADR 0028. Importes en centavos enteros (se parsean del texto, sin float).
const aCentavos = (t: string): number => {
  const m = /(\d[\d.]*)(?:,(\d{2}))?/.exec(t.replace(/\s/g, ''))!
  return Number(m[1].replace(/\./g, '')) * 100 + Number(m[2] ?? '0')
}
const pesos = (c: number): string => `$${Math.floor(c / 100).toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.')}${c % 100 === 0 ? '' : ',' + String(c % 100).padStart(2, '0')}`

async function clienteFiado(page: Page, limite: number, saldo: number, nombre: string): Promise<void> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre, telefono: null, doc_nro: null, limite_centavos: limite, saldo_inicial_centavos: saldo },
  })
  expect(r.status(), await r.text()).toBe(201)
}

async function asignarYAbrir(page: Page, nombre: string): Promise<Locator> {
  await page.waitForTimeout(150)
  await page.keyboard.press('w')
  const w = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(w.getByLabel('Buscar cliente'), nombre)
  await expect(w.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(w).toHaveCount(0)
  await page.waitForTimeout(150)
  await page.keyboard.press(' ')
  const d = dialogo(page)
  await expect(d).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'FIADO')
  await expect(d.getByTestId('cobro-fiado')).toBeVisible()
  return d
}

test('fiado: tres cifras, banda de límite, alerta con PIN y Sin tope, con controles táctiles (tanda 4)', async ({ page }) => {
  const sufijo = Date.now()
  const dentro = `Dentro Diseno ${sufijo}`
  const sobre = `Sobre Diseno ${sufijo}`
  const libre = `Libre Diseno ${sufijo}`
  await contarTonosError(page)
  await abrirEmparejada(page)
  await clienteFiado(page, 1_000_000_000, 1_250_000, dentro)
  await clienteFiado(page, 100, 0, sobre)
  await clienteFiado(page, 0, 777_700, libre)
  try {
    let d = await abrirCobro(page, VISTAS[0], true)
    const total = aCentavos((await page.getByTestId('ticket-total').textContent()) ?? '')
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)

    d = await asignarYAbrir(page, dentro)
    await expect(d.getByTestId('cobro-fiado-debe-hoy')).toHaveText('$12.500')
    await expect(d.getByTestId('cobro-fiado-esta-compra')).toHaveText(`+ ${pesos(total)}`)
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(1_250_000 + total))
    await expect(d.getByTestId('cobro-fiado-dentro')).toContainText(`Dentro del límite. Le quedan ${pesos(1_000_000_000 - 1_250_000 - total)}.`)
    await expect(d.getByTestId('cobro-alerta-limite')).toHaveCount(0)
    // «Cambiar» cliente existe desde T-DIS-05 (decisión 1, como el lienzo): lo cubre cobro-fiado-diseno.spec.ts.
    const controles = d.getByTestId('cobro-fiado').locator('input:visible, select:visible, button:visible')
    for (let i = 0; i < (await controles.count()); i++) {
      expect((await caja(controles.nth(i))).height).toBeGreaterThanOrEqual(44)
    }
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)

    d = await asignarYAbrir(page, sobre)
    await expect(d.getByTestId('cobro-alerta-limite')).toBeVisible()
    await expect(d.getByTestId('cobro-fiado-dentro')).toHaveCount(0)
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(total))
    // En el paso PIN la lista de medios no se toca: la única salida es «Volver».
    await d.getByTestId(TESTID_CONFIRMAR_COBRO).click()
    await expect(d.getByTestId('cobro-pin')).toBeVisible()
    for (const m of MEDIOS) await expect(d.getByTestId(`medio-${m}`)).toBeDisabled()
    await d.getByRole('button', { name: /^Volver/ }).click()
    await expect(d.getByTestId('cobro-pin')).toHaveCount(0)
    await expect(d.getByTestId('cobro-alerta-limite')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)

    d = await asignarYAbrir(page, libre)
    await expect(d.getByTestId('cobro-fiado-sin-tope')).toBeVisible()
    await expect(d.getByTestId('cobro-fiado-cliente')).toContainText('Sin tope')
    await expect(d.getByTestId('cobro-alerta-limite')).toHaveCount(0)
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(777_700 + total))
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
  }
})


// ---- Tanda 5: mixto y estados de las esperas ----

// RF-06, ADR 0028, T-DIS-05 tanda 6 (relevamiento 16.1–16.4): «+ Pagar una parte con otro medio» abre un menú
// flotante que no achica la lista; en mixto se ve un medio por vez (el marcado), la lista bloquea los medios sin
// tramo (punteados), la columna izquierda muestra «Otros medios / Falta», el efectivo tiene teclado numérico y
// todo control mide ≥ 44 px.
for (const vista of VISTAS) {
  test(`cobro mixto: menú flotante, un medio por vez, «Falta» y teclado en efectivo a ${vista.width}x${vista.height} (tanda 6)`, async ({ page }) => {
    await contarTonosError(page)
    await abrirEmparejada(page)
    const cuentaId = await cuentaManualTodos(page)
    try {
      const d = await abrirCobro(page, vista, true)
      await aEfectivo(page, d)
      const total = (await d.getByTestId('cobro-total').textContent())!.trim()
      const totalC = aCentavos(total)
      await expect(d.getByTestId('sumar-medio-qr')).toHaveCount(0)
      await expect(d.getByTestId('cobro-parte')).toHaveCount(0)
      const antes: Array<{ y: number; height: number }> = []
      for (const m of MEDIOS) antes.push(await caja(d.getByTestId(`medio-${m}`)))
      // Lienzo 00f4: Efectivo no lleva «Pagar solo una parte»; el efectivo que no alcanza muestra «Falta» y «resto con…».
      await expect(d.getByRole('button', { name: NOMBRE_SUMAR_MEDIO })).toHaveCount(0)
      await expect(d.getByTestId('cobro-falta-efectivo')).toHaveCount(0)
      await d.getByLabel(LABEL_RECIBIDO).fill('100')
      await expect(d.getByTestId('cobro-falta-efectivo')).toBeVisible()
      for (const m of ['qr', 'transferencia', 'tarjeta', 'fiado']) {
        const b = d.getByTestId(`resto-con-${m}`)
        await expect(b).toBeVisible()
        expect((await caja(b)).height, `resto-con-${m}`).toBeGreaterThanOrEqual(44)
      }
      // 16.4: la lista de medios no cambia de tamaño.
      for (const [i, m] of MEDIOS.entries()) {
        const c = await caja(d.getByTestId(`medio-${m}`))
        expect(c.height, `medio-${m} con «Falta»`).toBeGreaterThanOrEqual(56)
        // La franja verde crece con «Falta» y baja la lista; el alto de cada medio no cambia.
        expect(Math.abs(c.height - antes[i].height), `medio-${m} mantiene su alto`).toBeLessThan(1)
      }
      await d.getByTestId('resto-con-qr').click()
      await expect(d.getByTestId('tramo-cobro')).toHaveCount(2)
      // 16.1/16.3: un medio por vez en el panel y un solo medio marcado.
      await expect(d.locator('[data-testid="tramo-cobro"]:visible')).toHaveCount(1)
      await expect(d.getByTestId('cobro-qr')).toBeVisible()
      await expect(d.getByTestId('cobro-efectivo')).toBeHidden()
      for (const m of MEDIOS) await expect(d.getByTestId(`medio-${m}`)).toHaveAttribute('aria-pressed', m === 'qr' ? 'true' : 'false')
      for (const m of ['transferencia', 'tarjeta', 'fiado'] as const) await expect(d.getByTestId(`medio-${m}`)).toBeDisabled()
      await expect(d.getByTestId('medio-efectivo')).toBeEnabled()
      await expect(d.getByTestId('medio-qr')).toBeEnabled()
      // Con dos medios, «Pagar solo una parte» queda en el pie y abre un menú flotante (no achica la lista).
      const abrir = d.getByRole('button', { name: NOMBRE_SUMAR_MEDIO })
      expect((await caja(abrir)).height).toBeGreaterThanOrEqual(44)
      await expect(abrir).toHaveAttribute('aria-expanded', 'false')
      const yAntesMenu: number[] = []
      for (const m of MEDIOS) yAntesMenu.push((await caja(d.getByTestId(`medio-${m}`))).y)
      await abrir.click()
      await expect(abrir).toHaveAttribute('aria-expanded', 'true')
      await expect(d.getByTestId('menu-sumar-medio')).toBeVisible()
      for (const m of ['transferencia', 'tarjeta', 'fiado']) {
        const b = d.getByTestId(`sumar-medio-${m}`)
        await expect(b).toBeVisible()
        expect((await caja(b)).height, `sumar-medio-${m}`).toBeGreaterThanOrEqual(44)
      }
      // El menú flota: con el menú abierto la lista de medios queda donde estaba.
      for (const [i, m] of MEDIOS.entries()) {
        const c = await caja(d.getByTestId(`medio-${m}`))
        expect(Math.abs(c.y - yAntesMenu[i]), `medio-${m} no se mueve con el menú`).toBeLessThan(1)
      }
      // Tocar fuera cierra el menú sin sumar nada.
      await d.getByRole('heading', { name: TITULO_COBRO }).click()
      await expect(d.getByTestId('menu-sumar-medio')).toHaveCount(0)
      await expect(abrir).toHaveAttribute('aria-expanded', 'false')
      await expect(d.getByTestId('tramo-cobro')).toHaveCount(2)
      // El QR sumado completa el total: el efectivo con lo recibido y el QR con el resto (✓ Completo).
      const tarjeta = d.getByTestId('cobro-total-ticket')
      await expect(tarjeta.getByTestId('cobro-parte')).toHaveText([/^✓ Efectivo/, /^● QR/])
      await expect(d.getByTestId('cobro-total')).toHaveText(total)
      // «Pagar solo una parte» sigue a mano (≥ 44 px) en el pie.
      expect((await caja(d.getByRole('button', { name: NOMBRE_SUMAR_MEDIO }))).height).toBeGreaterThanOrEqual(44)
      const quitar = d.getByRole('button', { name: 'Quitar' })
      await expect(quitar).toHaveCount(1)
      expect((await caja(quitar)).height, 'Quitar').toBeGreaterThanOrEqual(44)
      // Monto del QR: el efectivo se completa solo y la tarjeta queda «✓ Completo» (QR a mano, sin espera).
      await d.getByLabel('Monto QR').fill('100')
      await expect(tarjeta.getByTestId('cobro-parte')).toHaveText([`✓ Efectivo${pesos(totalC - 10_000)}`, '● QR$100'])
      await expect(tarjeta.getByTestId('cobro-estado-total')).toHaveText('✓ Completo')
      // Tocar Efectivo en la lista muestra su tramo, con el teclado numérico como el efectivo simple.
      await d.getByTestId('medio-efectivo').click()
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
      await expect(d.getByTestId('cobro-qr')).toBeHidden()
      await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'true')
      await expect(d.getByTestId('medio-qr')).toHaveAttribute('aria-pressed', 'false')
      await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
      await expect(d.getByLabel('Monto efectivo')).toHaveValue(String((totalC - 10_000) / 100))
      await expect(tarjeta.getByTestId('cobro-parte')).toHaveText([`● Efectivo${pesos(totalC - 10_000)}`, '✓ QR$100'])
      const teclado = d.getByTestId('teclado-numerico')
      await expect(teclado).toBeVisible()
      await d.getByLabel(LABEL_RECIBIDO).fill('')
      await teclado.locator('[data-tecla="5"]').click()
      await teclado.locator('[data-tecla="00"]').click()
      await teclado.locator('[data-tecla="00"]').click()
      await expect(d.getByLabel(LABEL_RECIBIDO)).toHaveValue('$50.000')
      await expect(d.getByTestId('cobro-vuelto')).toHaveText(pesos(5_000_000 - (totalC - 10_000)))
      // ↓ con el foco en Recibido pasa al tramo siguiente (el QR, sumado después); ↑ vuelve; en el borde no se mueve.
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowDown')
      await expect(d.getByTestId('cobro-qr')).toBeVisible()
      await expect(d.getByLabel('Monto QR')).toBeFocused()
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowUp')
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowUp')
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
      const controles = d.getByTestId('tramos-cobro').locator('input:visible, select:visible, button:visible')
      const n = await controles.count()
      for (let i = 0; i < n; i++) {
        expect((await caja(controles.nth(i))).height, `control ${i} del mixto`).toBeGreaterThanOrEqual(44)
      }
      // La lista no se aplastó con el mixto armado.
      for (const m of MEDIOS) expect((await caja(d.getByTestId(`medio-${m}`))).height, `medio-${m}`).toBeGreaterThanOrEqual(56)
      await quitar.click()
      await expect(d.getByTestId('tramo-cobro')).toHaveCount(1)
      await expect(d.getByTestId('cobro-parte')).toHaveCount(0)
      await page.keyboard.press('Escape')
      await expect(d).toHaveCount(0)
    } finally {
      await limpiarTicketSiExiste(page)
      await bajaCuenta(page, cuentaId)
    }
  })
}

// RF-53, RN-14: Point caído = aviso ámbar «!»; Point rechazado = error rojo «✕» (ícono + título, no solo color).
const EAN_POINT = '7798001023069'
async function esperaPointCon(page: Page, token: string): Promise<{ id: number; limpiar: () => Promise<void> }> {
  const CUIT = '20123456786'
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  const flags = async (valores: Record<string, unknown>) => {
    const r = await page.request.get('/api/configuracion')
    const { flags: f } = (await r.json()) as { flags: { huella: string; valores: object } }
    const g = await page.request.put('/api/configuracion/flags', con({ huella: f.huella, valores: { ...f.valores, ...valores }, pin: PIN_E2E }))
    expect(g.status(), await g.text()).toBe(200)
  }
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await flags({ mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] })
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  const r = await page.request.post('/api/cuentas-cobro', con({
    cuit: CUIT, tipo: 'MANUAL', nombre: `Point diseño ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
    admite_transferencia: false, admite_qr: false, admite_tarjeta: true, pin: PIN_E2E,
  }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))).status()).toBe(200)
  expect((await page.request.put(`/api/cuentas-cobro/${id}/mp/terminal`, con({ terminal_id: 'TERM-1', pin: PIN_E2E }))).status()).toBe(200)
  await asegurarProducto(page, { nombre: 'Aceite Bidón Point', precioCentavos: 1_000_000, codigos: [{ codigo: EAN_POINT }] })
  await page.setViewportSize(VISTAS[0])
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await escanearConLector(page, EAN_POINT)
  await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  const d = dialogo(page)
  await expect(d).toBeVisible()
  await d.getByTestId('medio-tarjeta').click()
  await elegirCuenta(d.getByTestId('cobro-tarjeta'), id)
  await d.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  return {
    id,
    limpiar: async () => {
      await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-point-ok-liberar', pin: PIN_E2E }))
      await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
      await page.request.post('/api/caja/ticket/cobro-qr/manual', con({}))
      await limpiarTicketSiExiste(page)
      await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
      await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
      await flags({ mp_integracion_enabled: false, terminales: ['manual'] })
    },
  }
}

test('espera Point: sin conexión = «!» ámbar con «Mercado Pago no responde» (tanda 5)', async ({ page }) => {
  test.setTimeout(90_000)
  const { limpiar } = await esperaPointCon(page, 'TEST-point-caido-diseno')
  try {
    const espera = page.getByTestId('esperando-point')
    await expect(espera).toBeVisible()
    await expect(espera.getByTestId('point-mensaje')).toContainText('Mercado Pago no responde', { timeout: 40_000 })
    const icono = espera.getByTestId('estado-espera-icono')
    await expect(icono).toHaveText('!')
    await expect(icono).toHaveAttribute('data-tono', 'aviso')
    await expect(icono).toHaveAttribute('aria-hidden', 'true')
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Mercado Pago no responde')
    expect((await caja(espera.getByRole('button', { name: 'Cargar a mano' }))).height).toBeGreaterThanOrEqual(44)
  } finally {
    await limpiar()
  }
})

// El rechazo del Point («✕» rojo, título y botones) lo cubre e2e/cobro-medios-diseno.spec.ts (tanda 5 de T-DIS-05).

// ---- T-DIS-05, tanda 4: cobro como el lienzo (efectivo al abrir, teclado numérico, monto con formato) ----

// Decisión 1: abre en «Cobrar» con Efectivo elegido, el foco en «Recibido en efectivo», el pie del lienzo y el ✓ en el verde.
test('cobro (lienzo): abre con Efectivo elegido, el foco en Recibido y el pie «Cobrar e imprimir» + «Cobrar ✓»', async ({ page }) => {
  const d = await abrirCobro(page)
  await expect(d.getByRole('heading', { name: 'Cobrar', exact: true })).toBeVisible()
  await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
  await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
  await expect(d.getByText('Recibido en efectivo', { exact: true })).toBeVisible()
  await expect(d.getByRole('button', { name: /^Cobrar e imprimir\b/ })).toBeVisible()
  await expect(d.getByRole('button', { name: /Cambiar medio/ })).toHaveCount(0)
  await expect(d).not.toContainText('Enter cobra sin imprimir')
  const total = (await d.getByTestId('cobro-total').textContent())!.trim()
  expect(total).toMatch(/^\$[\d.]+(,\d\d)?$/)
  const verde = d.getByTestId(TESTID_CONFIRMAR_COBRO)
  await expect(verde).toHaveAccessibleName(`Cobrar ${total}`)
  await expect(verde.locator('svg')).toHaveCount(1)
  await expect(verde).toBeEnabled()
  // Texto del botón final como el lienzo 00f4: «Cobrar» sin el monto, que está grande en la franja verde.
  expect(((await verde.innerText()) ?? '').replace(/\s+/g, ' ').trim()).toBe('Cobrar')
  // G1 (ADR 0076): el modal (portal fuera de la caja) usa Inter, y los importes van en 800.
  const letra = async (l: Locator) => l.evaluate((e) => ({ f: getComputedStyle(e).fontFamily, w: getComputedStyle(e).fontWeight }))
  expect((await letra(d)).f).toContain('Inter')
  expect((await letra(d.getByLabel(LABEL_RECIBIDO))).f).toContain('Inter')
  expect((await letra(d.getByLabel(LABEL_RECIBIDO))).w).toBe('800')
  expect((await letra(d.getByTestId('cobro-vuelto'))).w).toBe('800')
  expect((await letra(verde)).f).toContain('Inter')
  expect((await letra(verde)).w).toBe('800')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// Decisión 10 + montoEntrada: lo que se escribe se ve «$20.000» y viaja en centavos enteros.
test('cobro (lienzo): el monto recibido se ve con formato y se envía en centavos', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await recibido.fill('20000')
  await expect(recibido).toHaveValue('$20.000')
  await recibido.fill('1250,5')
  await expect(recibido).toHaveValue('$1.250,5')
  await recibido.fill('13.000')
  await expect(recibido).toHaveValue('$13.000')
  await recibido.fill('')
  await recibido.pressSequentially('0', { delay: 120 })
  await recibido.press('.') // el punto del teclado numérico es la coma decimal
  await page.waitForTimeout(150)
  await recibido.pressSequentially('5', { delay: 120 })
  await expect(recibido).toHaveValue('$0,5')
  await recibido.fill('25000')
  await expect(recibido).toHaveValue('$25.000')
  const total = (await d.getByTestId('cobro-total').textContent())!.trim()
  const pedido = page.waitForRequest((r) => r.url().endsWith('/api/caja/ticket/cobrar'))
  await page.keyboard.press('Enter')
  const cuerpo = (await pedido).postDataJSON() as { pagos: Array<{ medio: string; efectivo_recibido_centavos: number }> }
  expect(cuerpo.pagos[0].medio).toBe('EFECTIVO')
  expect(cuerpo.pagos[0].efectivo_recibido_centavos).toBe(2_500_000)
  expect(total).not.toBe('')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// Teclado numérico en pantalla: 12 teclas ≥ 44 px, no roban el foco y escriben/borran en «Recibido».
test('cobro (lienzo): el teclado numérico mide al menos 44 px, no roba el foco y escribe y borra', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  const teclado = d.getByTestId('teclado-numerico')
  await expect(teclado.getByRole('button')).toHaveCount(12)
  for (const t of ['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0']) {
    const b = teclado.getByRole('button', { name: t, exact: true })
    const c = await caja(b)
    expect(c.height, `tecla ${t}`).toBeGreaterThanOrEqual(44)
    expect(c.width, `tecla ${t}`).toBeGreaterThanOrEqual(44)
  }
  const borrar = teclado.getByRole('button', { name: 'Retroceso' })
  expect((await caja(borrar)).height).toBeGreaterThanOrEqual(44)
  await teclado.getByRole('button', { name: '2', exact: true }).click()
  await expect(recibido).toBeFocused()
  await teclado.getByRole('button', { name: '5', exact: true }).click()
  await teclado.getByRole('button', { name: '00', exact: true }).click()
  await teclado.getByRole('button', { name: '0', exact: true }).click()
  await expect(recibido).toHaveValue('$25.000')
  await expect(recibido).toBeFocused()
  await borrar.click()
  await expect(recibido).toHaveValue('$2.500')
  await expect(recibido).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// Decisión 13 (reemplaza la 7): los dígitos siempre escriben el monto; el medio se cambia con Alt+1…Alt+5 o ↑/↓.
test('cobro (lienzo): los dígitos escriben el monto; Alt+1…Alt+5 y ↑/↓ cambian de medio', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const cuentaId = await cuentaTransferenciaManual(page)
  try {
    const d = await abrirCobro(page, VISTAS[0], true)
    const recibido = await aEfectivo(page, d)
    // Con «Recibido» vacío, el 5 es un dígito (antes elegía Fiado).
    await expect(recibido).toHaveValue('')
    await page.keyboard.press('5')
    await page.keyboard.press('2')
    await expect(recibido).toHaveValue('$52')
    await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
    await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'true')
    // Alt+2 elige Transferencia aunque haya un monto escrito.
    await page.keyboard.press('Alt+2')
    await expect(d.getByTestId('cobro-transferencia')).toBeVisible()
    await expect(d.getByTestId('medio-transferencia')).toHaveAttribute('aria-pressed', 'true')
    // ↑ vuelve a Efectivo; ↓ a Transferencia (los medios sin cuenta se saltean).
    await page.keyboard.press('ArrowUp')
    await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
    await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
    await page.keyboard.press('ArrowDown')
    await expect(d.getByTestId('cobro-transferencia')).toBeVisible()
    // Alt+1 vuelve a Efectivo.
    await page.keyboard.press('Alt+1')
    await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
    await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
    // Alt+3 (último Alt+N del cobro) tampoco cambia la pestaña del panel de la caja.
    await page.keyboard.press('Alt+3')
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
    await expect(page.getByRole('tab', { name: /Más usados/ })).toHaveAttribute('aria-selected', 'true')
  } finally {
    await limpiarTicketSiExiste(page)
    await bajaCuenta(page, cuentaId)
  }
})

// Decisión 13: Alt+5 sin cliente intenta elegir Fiado: avisa y el cobro sigue en Efectivo.
test('cobro (lienzo): Alt+5 sin cliente avisa y el cobro sigue en Efectivo', async ({ page }) => {
  const d = await abrirCobro(page)
  await aEfectivo(page, d)
  await page.keyboard.press('Alt+5')
  await expect(d.getByTestId('medio-fiado')).toHaveAttribute('aria-pressed', 'false')
  await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
  await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'true')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})
