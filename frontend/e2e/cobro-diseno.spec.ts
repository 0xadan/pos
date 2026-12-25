// El cobro según el lienzo «POS desde cero» (K-*, T-CERO-03). RF-06, RF-27, RN-15, ADR 0028, @PC-1.
// Contrato de pantalla que asume la spec (ModalCobro.svelte sobre base/Ventana):
//   - Diálogo «Cobrar el ticket». Franja amarilla con data-testid="cobro-total". Medios en una fila
//     (data-testid="cobro-selector" con medio-efectivo|transferencia|qr|tarjeta|fiado, aria-pressed), con su tecla en
//     un <kbd> (1…5, de Alt+1…Alt+5) que se ve con Alt.
//   - Pie: casilla «Imprimir el ticket», «Volver al ticket» y el único botón principal boton-confirmar-cobro.
//   - ✕ de la ventana: data-testid="marco-cobro-cerrar" (= Cancelar, vuelve a la caja).
//   - Alturas (px): medios ≥ 36, botón principal ≥ 48, resto de controles ≥ 28.
// Tanda 3 (cobro/PanelTransferencia, PanelQR, PanelTarjeta y cobro/EstadoEspera):
//   - En cada panel de medio digital, el select «Cuenta de cobro» (data-campo="cuenta") mide ≥ 52 px y todo
//     campo o botón visible ≥ 44 px (marca, cuotas, recargo, lote, cupón y últimos 4 en tarjeta Manual).
//   - La espera (esperando-qr) se arma con data-testid="estado-espera-icono" (aria-hidden, data-tono=
//     espera|aviso|error; el ícono es un dibujo), "estado-espera-titulo" y "estado-espera-texto", más la cuenta
//     regresiva (qr-cuenta-regresiva) y botones de 32 px de lámina.
// Tanda 4 (cobro/PanelFiado): con el fiado elegido se ven «Debe hoy», «Esta compra» y «Va a deber»
//   (data-testid cobro-fiado-debe-hoy|esta-compra|va-a-deber), la banda «Dentro del límite. Le quedan…»
//   (cobro-fiado-dentro), «Sin tope» o, si supera el límite, cobro-alerta-limite (pide PIN); controles ≥ 44 px.
// Lo que es de tanda posterior va con test.fixme.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  NOMBRE_IMPRIMIR,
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
  tonosError, LABEL_RECIBIDO, pagarRestoCon, TITULO_COBRO, elegirCuenta, elegirMedio, NOMBRE_SUMAR_MEDIO,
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
  test(`cobro: el total va en la franja amarilla, el botón lo nombra y el pie se ve sin scroll a ${vista.width}x${vista.height}`, async ({ page }) => {
    const d = await abrirCobro(page, vista)
    await aEfectivo(page, d)
    const total = (await page.getByTestId('ticket-total').textContent())!.trim()
    const boton = d.getByTestId(TESTID_CONFIRMAR_COBRO)
    await expect(boton).toBeVisible()
    await expect(d.getByTestId('cobro-total')).toHaveText(total)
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

// ADR 0028: operable con mouse; el botón principal es el más grande.
test('cobro: los medios, el botón principal y el resto de los controles tienen su alto', async ({ page }) => {
  const d = await abrirCobro(page)
  for (const m of MEDIOS) expect((await caja(d.getByTestId(`medio-${m}`))).height).toBeGreaterThanOrEqual(36)
  await aEfectivo(page, d)
  expect((await caja(d.getByTestId(TESTID_CONFIRMAR_COBRO))).height).toBeGreaterThanOrEqual(48)
  await expect(d.getByRole('checkbox', { name: NOMBRE_IMPRIMIR })).toBeVisible()
  const botones = d.locator('button:visible')
  const n = await botones.count()
  for (let i = 0; i < n; i++) {
    const b = botones.nth(i)
    const id = (await b.getAttribute('data-testid')) ?? (await b.textContent()) ?? ''
    expect((await caja(b)).height, `botón «${id.trim()}»`).toBeGreaterThanOrEqual(28)
  }
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// Billetes rápidos, «Justo» y «Borrar» (RF-67): con el mouse, sin sacar el foco de «Recibió».
test('cobro: los billetes, Justo y Borrar no sacan el foco de «Recibió»', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await expect(d.getByTestId('cobro-vuelto')).toBeVisible()
  for (const nombre of [/^\$1\.000/, /^\$2\.000/, /^\$10\.000/, /^\$20\.000/, /^Justo/, /^Borrar/]) {
    const b = d.getByRole('button', { name: nombre })
    expect((await caja(b)).height).toBeGreaterThanOrEqual(30)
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
test('cobro: una lectura del lector se ignora con error y el foco sigue en «Recibido en efectivo»', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await recibido.fill('5000')
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(d).toBeVisible()
  await expect(recibido).toHaveValue('5.000')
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
        const cuenta = panel.locator('[data-testid="cobro-cuenta"]')
        expect((await caja(cuenta)).height, `cuenta de ${medio}`).toBeGreaterThanOrEqual(40)
        const controles = panel.locator('input:visible, select:visible, button:visible')
        const n = await controles.count()
        for (let i = 0; i < n; i++) {
          // Lienzo desde cero: el input va sin borde dentro de su recuadro (`Campo`); lo que se ve y se toca es el recuadro.
          const esInput = await controles.nth(i).evaluate((el) => el.tagName === 'INPUT')
          const c = await caja(esInput ? controles.nth(i).locator('xpath=..') : controles.nth(i))
          const id = (await controles.nth(i).getAttribute('id')) ?? (await controles.nth(i).textContent()) ?? ''
          expect(c.height, `control «${id.trim()}» de ${medio}`).toBeGreaterThanOrEqual(28)
        }
        if (medio === 'tarjeta') {
          for (const campo of ['Marca', 'Cuotas', 'Recargo (%)', 'Lote', 'Cupón'] as const) {
            await expect(panel.getByLabel(campo, { exact: true })).toBeVisible()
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
    await expect(d.getByTestId('cobro-fiado-esta-compra')).toHaveText(pesos(total))
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(1_250_000 + total))
    await expect(d.getByTestId('cobro-fiado-dentro')).toContainText(`Dentro del límite. Le quedan ${pesos(1_000_000_000 - 1_250_000 - total)}.`)
    await expect(d.getByTestId('cobro-alerta-limite')).toHaveCount(0)
    // «Cambiar» cliente existe desde T-DIS-05 (decisión 1, como el lienzo): lo cubre cobro-fiado-diseno.spec.ts.
    const controles = d.getByTestId('cobro-fiado').locator('input:visible, select:visible, button:visible')
    for (let i = 0; i < (await controles.count()); i++) {
      expect((await caja(controles.nth(i))).height).toBeGreaterThanOrEqual(28)
    }
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)

    d = await asignarYAbrir(page, sobre)
    await expect(d.getByTestId('cobro-alerta-limite')).toBeVisible()
    await expect(d.getByTestId('cobro-fiado-dentro')).toHaveCount(0)
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(total))
    // Paso del PIN (lámina K-Fiado): los medios se pueden tocar (salen del PIN) y «Volver al ticket» cierra.
    // El PIN se ve apenas pasa el límite, con «Anotar» apagado (lienzo K-Fiado).
    await expect(d.getByTestId('cobro-pin')).toBeVisible()
    await expect(d.getByTestId(TESTID_CONFIRMAR_COBRO)).toBeDisabled()
    await expect(d.getByTestId('cobro-falta-pin')).toHaveText('Falta el PIN del Dueño')
    // Ninguno queda trabado por el PIN (el medio sin cuenta se ve punteado, `aria-disabled`, pero se puede tocar).
    for (const m of MEDIOS) await expect(d.getByTestId(`medio-${m}`)).not.toHaveAttribute('disabled')
    await d.getByTestId('medio-efectivo').click()
    await expect(d.getByTestId('cobro-pin')).toHaveCount(0)
    await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
    await d.getByTestId('medio-fiado').click()
    await expect(d.getByTestId('cobro-pin')).toBeVisible()
    await expect(d.getByLabel('PIN del Dueño', { exact: true })).toBeFocused()
    await d.getByRole('button', { name: 'Volver al ticket', exact: true }).last().click()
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

// RF-06, ADR 0028 (K-Mixto): el efectivo que no alcanza ofrece pagar el resto; en partes se ve una por vez, con la
// lista de partes a la izquierda, el total a la derecha y «Agregar otro pago».
for (const vista of VISTAS) {
  test(`cobro mixto: partes, «Agregar otro pago» y «Falta» a ${vista.width}x${vista.height}`, async ({ page }) => {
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
      await expect(d.getByRole('button', { name: NOMBRE_SUMAR_MEDIO })).toHaveCount(0)
      await expect(d.getByTestId('cobro-falta-efectivo')).toHaveCount(0)
      await d.getByLabel(LABEL_RECIBIDO).fill('100')
      await expect(d.getByTestId('cobro-falta-efectivo')).toBeVisible()
      await pagarRestoCon(d, 'qr')
      await expect(d.getByTestId('tramo-cobro')).toHaveCount(2)
      await expect(d.locator('[data-testid="tramo-cobro"]:visible')).toHaveCount(1)
      await expect(d.getByTestId('cobro-qr')).toBeVisible()
      await expect(d.getByTestId('cobro-efectivo')).toBeHidden()
      for (const m of MEDIOS) await expect(d.getByTestId(`medio-${m}`)).toHaveAttribute('aria-pressed', m === 'qr' ? 'true' : 'false')
      await expect(d.getByTestId('cobro-fila-parte')).toHaveCount(2)
      const abrir = d.getByRole('button', { name: NOMBRE_SUMAR_MEDIO })
      await expect(abrir).toHaveAttribute('aria-expanded', 'false')
      await abrir.click()
      await expect(abrir).toHaveAttribute('aria-expanded', 'true')
      await expect(d.getByTestId('menu-sumar-medio')).toBeVisible()
      for (const m of ['transferencia', 'tarjeta']) await expect(d.getByTestId(`sumar-medio-${m}`)).toBeVisible()
      // Tocar fuera cierra el menú sin sumar nada.
      await d.getByRole('heading', { name: TITULO_COBRO }).click()
      await expect(d.getByTestId('menu-sumar-medio')).toHaveCount(0)
      await expect(d.getByTestId('tramo-cobro')).toHaveCount(2)
      const tarjeta = d.getByTestId('cobro-total-ticket')
      await expect(tarjeta.getByTestId('cobro-parte')).toHaveText([/^Efectivo/, /^QR/])
      await expect(d.getByTestId('cobro-total')).toHaveText(total)
      const quitar = d.getByRole('button', { name: 'Quitar esta parte' })
      await expect(quitar).toHaveCount(1)
      await d.getByLabel('Monto de esta parte · QR').fill('100')
      await expect(tarjeta.getByTestId('cobro-parte')).toHaveText([new RegExp(`^Efectivo\\s*\\${pesos(totalC - 10_000).replace(/\./g, '\\.')}$`), /^QR\s*\$100$/])
      await expect(tarjeta.getByTestId('cobro-estado-total')).toHaveAttribute('data-estado', 'completo')
      // Tocar la parte en efectivo la muestra.
      await d.getByTestId('cobro-fila-parte').first().click()
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
      await expect(d.getByTestId('cobro-qr')).toBeHidden()
      await expect(d.getByTestId('medio-efectivo')).toHaveAttribute('aria-pressed', 'true')
      await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
      await expect(d.getByLabel('Monto de esta parte · Efectivo')).toHaveValue(pesos(totalC - 10_000).slice(1))
      await d.getByLabel(LABEL_RECIBIDO).fill('50000')
      await expect(d.getByLabel(LABEL_RECIBIDO)).toHaveValue('50.000')
      await expect(d.getByTestId('cobro-vuelto')).toHaveText(pesos(5_000_000 - (totalC - 10_000)))
      // ↓ con el foco en «Recibió» pasa a la parte siguiente; ↑ vuelve; en el borde no se mueve.
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowDown')
      await expect(d.getByTestId('cobro-qr')).toBeVisible()
      await expect(d.getByLabel('Monto de esta parte · QR')).toBeFocused()
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowUp')
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowUp')
      await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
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

test('espera Point: sin conexión = aviso ámbar con «Mercado Pago no responde» (tanda 5)', async ({ page }) => {
  test.setTimeout(90_000)
  const { limpiar } = await esperaPointCon(page, 'TEST-point-caido-diseno')
  try {
    const espera = page.getByTestId('esperando-point')
    await expect(espera).toBeVisible()
    await expect(espera.getByTestId('point-mensaje')).toContainText('Mercado Pago no responde', { timeout: 40_000 })
    const icono = espera.getByTestId('estado-espera-icono')
    await expect(icono).toHaveAttribute('data-tono', 'aviso')
    await expect(icono).toHaveAttribute('aria-hidden', 'true')
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Mercado Pago no responde')
    expect((await caja(espera.getByRole('button', { name: 'Ya pagó: cargar a mano' }))).height).toBeGreaterThanOrEqual(30)
  } finally {
    await limpiar()
  }
})

// El rechazo del Point («✕» rojo, título y botones) lo cubre e2e/cobro-medios-diseno.spec.ts (tanda 5 de T-DIS-05).

// ---- T-DIS-05, tanda 4: cobro como el lienzo (efectivo al abrir, teclado numérico, monto con formato) ----

// Decisión 1: abre en «Cobrar» con Efectivo elegido, el foco en «Recibido en efectivo», el pie del lienzo y el ✓ en el verde.
test('cobro (lienzo): abre con Efectivo elegido, el foco en Recibido y el pie «Imprimir el ticket» + «Cobrar»', async ({ page }) => {
  const d = await abrirCobro(page)
  await expect(d.getByRole('heading', { name: TITULO_COBRO })).toBeVisible()
  await expect(d.getByTestId('cobro-efectivo')).toBeVisible()
  await expect(d.getByLabel(LABEL_RECIBIDO)).toBeFocused()
  await expect(d.getByText(LABEL_RECIBIDO, { exact: true })).toBeVisible()
  await expect(d.getByRole('checkbox', { name: NOMBRE_IMPRIMIR })).toBeVisible()
  await expect(d.getByRole('button', { name: /Cambiar medio/ })).toHaveCount(0)
  await expect(d).not.toContainText('Enter cobra sin imprimir')
  const total = (await d.getByTestId('cobro-total').textContent())!.trim()
  expect(total).toMatch(/^\$[\d.]+(,\d\d)?$/)
  const verde = d.getByTestId(TESTID_CONFIRMAR_COBRO)
  await expect(verde).toHaveAccessibleName(`Cobrar ${total}`)
  await expect(verde.locator('svg')).toHaveCount(0)
  await expect(verde).toBeEnabled()
  // Texto del botón final como el lienzo 00f4: «Cobrar» sin el monto, que está grande en la franja verde.
  expect(((await verde.innerText()) ?? '').replace(/\s+/g, ' ').trim()).toBe('Cobrar')
  // G1 (ADR 0076): el modal (portal fuera de la caja) usa Inter, y los importes van en 800.
  const letra = async (l: Locator) => l.evaluate((e) => ({ f: getComputedStyle(e).fontFamily, w: getComputedStyle(e).fontWeight }))
  expect((await letra(d)).f).toContain('Inter')
  expect((await letra(d.getByLabel(LABEL_RECIBIDO))).f).toContain('Inter')
  expect((await letra(d.getByTestId('cobro-vuelto'))).f).toContain('Inter')
  expect((await letra(verde)).f).toContain('Inter')
  expect(Number((await letra(verde)).w)).toBeGreaterThanOrEqual(700)
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// Decisión 10 + montoEntrada: lo que se escribe se ve «$20.000» y viaja en centavos enteros.
test('cobro (lienzo): el monto recibido se ve con formato y se envía en centavos', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await recibido.fill('20000')
  await expect(recibido).toHaveValue('20.000')
  await recibido.fill('1250,5')
  await expect(recibido).toHaveValue('1.250,5')
  await recibido.fill('13.000')
  await expect(recibido).toHaveValue('13.000')
  await recibido.fill('')
  await recibido.pressSequentially('0', { delay: 120 })
  await recibido.press('Shift+NumpadDecimal') // el punto del teclado numérico es la coma decimal
  await page.waitForTimeout(150)
  await recibido.pressSequentially('5', { delay: 120 })
  await expect(recibido).toHaveValue('0,5')
  await recibido.fill('25000')
  await expect(recibido).toHaveValue('25.000')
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

// Auditoría 2026-12-25, I1: en «Monto de esta parte» el punto principal separa miles; el del numérico es coma y avisa.
test('cobro mixto: «1.250» en el monto de una parte son $1.250; con el punto del numérico avisa', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const cuentaId = await cuentaManualTodos(page)
  try {
    const d = await abrirCobro(page, VISTAS[0], true)
    await (await aEfectivo(page, d)).fill('100')
    await pagarRestoCon(d, 'qr')
    const monto = d.getByLabel('Monto de esta parte · QR')
    await monto.fill('')
    await teclearHumano(monto, '1.250')
    await expect(monto).toHaveValue('1.250')
    await monto.fill('')
    for (const c of ['1', 'Shift+NumpadDecimal', '2', '5', '0']) await monto.press(c, { delay: MS_HUMANO })
    await expect(monto).toHaveValue('1,25')
    const aviso = d.getByTestId('aviso-punto-decimal')
    await expect(aviso).toHaveText('Quedó en $1,25. Para poner miles, escribilo sin punto.')
    await monto.fill('1250')
    await expect(aviso).toHaveCount(0)
    await page.keyboard.press('Escape')
    await limpiarTicketSiExiste(page)
  } finally {
    await bajaCuenta(page, cuentaId)
  }
})

// K-Efectivo: sin teclado numérico en pantalla; con el mouse se arma el monto con los billetes, sin robar el foco.
test('cobro (lienzo): los billetes suman a lo recibido y Borrar lo quita, sin robar el foco', async ({ page }) => {
  const d = await abrirCobro(page)
  const recibido = await aEfectivo(page, d)
  await expect(d.getByTestId('teclado-numerico')).toHaveCount(0)
  await d.getByRole('button', { name: /^\$20\.000/ }).click()
  await d.getByRole('button', { name: /^\$2\.000/ }).click()
  await expect(recibido).toHaveValue('22.000')
  await expect(recibido).toBeFocused()
  await d.getByRole('button', { name: /^Borrar/ }).click()
  await expect(recibido).not.toHaveValue('22.000')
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
    await expect(recibido).toHaveValue('52')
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
