// T-DIS-05, tanda 5: transferencia, QR, tarjeta y sus esperas como el lienzo (CobroTransferencia, CobroQR,
// CobroQRVencido, CobroTarjeta, CobroRechazado, CobroSinRed). RF-07, RF-08, RF-53, RF-77, RN-14, RN-15, ADR 0028.
// Backend con POS_MP=falso (servidor.sh): nunca Mercado Pago real.
//
// Contrato de pantalla:
//   - Panel del medio: la cuenta se elige con chips role="radio" (aria-checked, ≥ 44 px, «✓» en la elegida)
//     (T-CERO-03: recuadro role="group") con data-campo="cuenta" y nombre «Cuenta que recibe» (transferencia),
//     «Cuenta que cobra» (QR, y tarjeta sin Point) o «Terminal» (tarjeta con Point); con más de 4 cuentas, un <select> con ese mismo nombre.
//   - Espera (esperando-qr / -transferencia / -point), láminas K-Espera-* (T-CERO-03): ventana «Cobrar el ticket» de
//     780 px de lámina con la franja amarilla (cobro-total), la tarjeta o el aviso del estado y el pie («Cancelar el
//     cobro» (el importe va en la franja); terminada sin pago, «Falta $X», «Volver al ticket» y «Cobrar de nuevo…»).
//   - Sin «La factura se hace sola» ni «Sin internet» (sin red el título dice «Mercado Pago no responde»).
//   - Terminada sin pago, elegir un medio cierra la espera y vuelve a abrir el cobro.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  TITULO_COBRO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'
import { elegirCuenta } from './ayudas'
import { crearCuentaMedios, guardarFlagsMedios, limpiarMedios } from './ayudas-medios'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const caja = async (loc: Locator) => (await loc.boundingBox())!
const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const SIN_PROMESAS = /factura se hace sola|sin internet/i

/**
 * El backend es compartido con otras specs, que dejan cuentas activas: la caja ve solo las de esta prueba
 * (`propias`, que se van sumando), así los chips no dependen del orden. Solo filtra el listado
 * GET /api/cuentas-cobro de la página; el backend valida igual.
 */
async function prepararCaja(page: Page, flags: Record<string, unknown>, propias: number[]): Promise<void> {
  await page.route(/\/api\/cuentas-cobro(\?.*)?$/, async (route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const real = await route.fetch()
    const cuerpo = (await real.json()) as { cuentas?: Array<{ id: number }> | null }
    cuerpo.cuentas = (cuerpo.cuentas ?? []).filter((c) => propias.includes(c.id))
    await route.fulfill({ response: real, json: cuerpo })
  })
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlagsMedios(page, flags)
  await asegurarCocaCola(page)
}

async function abrirCobroCon(page: Page, medio: 'transferencia' | 'qr' | 'tarjeta'): Promise<Locator> {
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  const d = dialogo(page)
  await expect(d).toBeVisible()
  await d.getByTestId(`medio-${medio}`).click()
  const panel = d.getByTestId(`cobro-${medio}`)
  await expect(panel).toBeVisible()
  return panel
}

/** Lo común a toda espera: ventana «Cobrar el ticket», franja con el importe, ícono decorativo y pie (null: sin texto en el pie). */
async function verificarMarcoEspera(espera: Locator, pie: RegExp | null): Promise<void> {
  await expect(espera).toHaveAttribute('role', 'dialog')
  await expect(espera.getByRole('heading', { name: /^Cobrar el ticket/ })).toBeVisible()
  // El ícono es decorativo: el estado lo dicen el título y el texto (no solo el color).
  await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('aria-hidden', 'true')
  if (pie === null) await expect(espera.getByTestId('espera-pie')).toHaveCount(0)
  else await expect(espera.getByTestId('espera-pie')).toHaveText(pie)
  await expect(espera.getByTestId('cobro-total')).toHaveText(/^\$[\d.]+$/)
  await expect(espera).not.toContainText(SIN_PROMESAS)
}

async function botonesEnFila(espera: Locator, nombres: (string | RegExp)[]): Promise<void> {
  const ys: number[] = []
  for (const n of nombres) {
    const b = await caja(espera.getByRole('button', { name: n, exact: typeof n === 'string' }))
    expect(b.height, String(n)).toBeGreaterThanOrEqual(30)
    ys.push(Math.round(b.y))
  }
  expect(new Set(ys).size, 'botones en una fila').toBe(1)
}

// RF-07, ADR 0028 (K-Transferencia y K-Negocio): la cuenta en un recuadro con su rótulo y «Cambiar la cuenta», que
// abre la lista en la misma ventana; ← → cambian sin abrirla.
test('cuenta del cobro: recuadro con rótulo, lista para cambiarla y flechas', async ({ page }) => {
  test.setTimeout(120_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: false }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'QR lista A', medio: 'QR' }))
    ids.push(await crearCuentaMedios(page, { nombre: 'QR lista B', medio: 'QR' }))
    const panel = await abrirCobroCon(page, 'qr')
    const d = dialogo(page)
    const cuenta = panel.getByRole('group', { name: 'Cuenta que cobra' })
    await expect(cuenta).toBeVisible()
    const cambiar = cuenta.getByRole('button', { name: 'Cambiar la cuenta' })
    expect((await caja(cambiar)).height).toBeGreaterThanOrEqual(30)
    await cambiar.click()
    const opciones = d.getByRole('radiogroup', { name: 'Cuenta que cobra' })
    await expect(opciones.getByRole('radio')).toHaveCount(2)
    await opciones.getByRole('radio', { name: /QR lista B/ }).check()
    await d.getByTestId('cuenta-usar').click()
    await expect(cuenta).toContainText('QR lista B')
    // Esc en la lista vuelve al cobro sin cambiar nada (no lo cierra).
    await cambiar.click()
    await page.keyboard.press('Escape')
    await expect(cuenta).toContainText('QR lista B')
    // FIX-20261231: sin mouse, Espacio sobre el botón abre la lista, ↑ ↓ eligen y Enter usa la cuenta.
    await cambiar.focus()
    await page.keyboard.press(' ')
    await expect(opciones.getByRole('radio', { name: /QR lista B/ })).toBeFocused()
    await page.keyboard.press('ArrowUp')
    await page.keyboard.press('Enter')
    await expect(cuenta).toContainText('QR lista A')
    await expect(cambiar).toBeFocused()
    // ← → sobre el botón ya no cambian de cuenta: cambian de medio.
    await page.keyboard.press('ArrowRight')
    await expect(cuenta).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
  }
})

// RF-08, RN-03, RF-77: espera de la transferencia dentro del cobro, como el lienzo.
test('espera de transferencia: «Todavía no llegó», alias y botones del lienzo', async ({ page }) => {
  test.setTimeout(90_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: true }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'Transf lienzo', medio: 'TRANSFERENCIA', alias: 'local.lienzo.mp', token: `TEST-transf-nada-lienzo${Date.now()}` }))
    const panel = await abrirCobroCon(page, 'transferencia')
    await elegirCuenta(panel, ids[0])
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-transferencia')
    await expect(espera).toBeVisible()
    // Lámina 0128-1: a la derecha del pie va «Atender a otro mientras llega» y no «Esperando $X».
    await verificarMarcoEspera(espera, null)
    await expect(espera.getByTestId('transf-atender-otro')).toBeVisible()
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Todavía no llegó')
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('Que transfiera el monto exacto a local.lienzo.mp.')
    await expect(espera.getByTestId('transf-cuenta')).toHaveText('local.lienzo.mp')
    await botonesEnFila(espera, ['Revisar ahora', 'Ya pagó: cargar a mano'])
    expect((await caja(espera.getByRole('button', { name: 'Revisar ahora' }))).height).toBeGreaterThanOrEqual(30)
    await expect(espera.getByTestId('transf-ventana')).toContainText(/hasta las \d{2}:\d{2}/)
    await espera.getByRole('button', { name: 'Cancelar el cobro', exact: true }).click()
    await expect(espera).toHaveCount(0)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
  }
})

// RF-08, RF-77: espera del QR con la cuenta en la franja, cuenta regresiva y, al vencer,
// «El QR venció sin pago» con los medios (vuelve al cobro) y «Cobrar de nuevo con QR».
test('espera de QR y QR vencido como el lienzo; elegir un medio vuelve al cobro', async ({ page }) => {
  test.setTimeout(150_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: true, mp_qr_vencimiento: 'PT30S' }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'QR lienzo', medio: 'QR', token: `TEST-qr-vence-lienzo${Date.now()}` }))
    const panel = await abrirCobroCon(page, 'qr')
    await elegirCuenta(panel, ids[0])
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-qr')
    await expect(espera).toBeVisible()
    await verificarMarcoEspera(espera, null)
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Que escanee el QR de la caja')
    await expect(espera.getByTestId('estado-espera-texto')).toContainText('Cuando paga, la venta se cierra sola')
    // Lámina K-Espera-QR: la cuenta va escrita en la franja amarilla (no se cambia mientras espera).
    await expect(espera.getByText('QR lienzo', { exact: true })).toBeVisible()
    await expect(espera.getByTestId('espera-medios')).toHaveCount(0)
    await expect(espera.getByTestId('espera-vence')).toHaveText(/^Vence en \d+:\d\d$/)
    await expect(espera.getByTestId('qr-cuenta-regresiva')).toHaveText(/^\d+:\d\d$/)
    expect((await caja(espera.getByRole('button', { name: 'Revisar ahora' }))).height).toBeGreaterThanOrEqual(30)

    // Al vencer.
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('El QR venció sin pago', { timeout: 60_000 })
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('No se cobró nada. Podés cobrar de nuevo o elegir otro medio acá arriba.')
    await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('data-tono', 'error')
    await botonesEnFila(espera, ['Volver al ticket', 'Cobrar de nuevo con QR'])
    await expect(espera.getByTestId('espera-pie')).toHaveText(/^Falta \$[\d.]+$/)
    await expect(espera.getByTestId('espera-vence')).toHaveCount(0)

    await espera.getByTestId('espera-medio-qr').click()
    await expect(espera).toHaveCount(0)
    await expect(dialogo(page).getByTestId('cobro-selector')).toBeVisible()
    await page.keyboard.press('Escape')
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
  }
})

// RF-53, RN-14: Point esperando y rechazado como el lienzo; con los medios arriba.
test('espera de Point y rechazo: «Pasá la tarjeta por el Point» y «El Point rechazó la tarjeta»', async ({ page }) => {
  test.setTimeout(120_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'Point lienzo', medio: 'TARJETA', token: `TEST-point-rechaza-lienzo${Date.now()}` }))
    const panel = await abrirCobroCon(page, 'tarjeta')
    await elegirCuenta(panel, ids[0])
    await expect(panel.getByRole('group', { name: 'Terminal' })).toBeVisible()
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-point')
    await expect(espera).toBeVisible()
    await expect(espera.getByTestId('cobro-total')).toHaveText(/^\$[\d.]+$/)
    const titulo = espera.getByTestId('estado-espera-titulo')
    await expect(titulo).toHaveText('El Point rechazó la tarjeta', { timeout: 40_000 })
    const texto = espera.getByTestId('estado-espera-texto')
    await expect(texto).toHaveText('No se cobró nada. Probá con otra tarjeta u otro medio.')
    const icono = espera.getByTestId('estado-espera-icono')
    await expect(icono).toHaveAttribute('data-tono', 'error')
    await botonesEnFila(espera, ['Volver al ticket', 'Cobrar de nuevo con el Point'])
    await expect(espera.getByTestId('espera-pie')).toHaveText(/^Falta \$[\d.]+$/)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false, terminales: ['manual'] })
  }
})

// RF-08, RN-14: sin respuesta de Mercado Pago el título dice el problema, con «Revisar ahora» y cargar a mano.
test('espera sin respuesta de Mercado Pago: «Mercado Pago no responde», «Revisar ahora» y «Ya pagó: cargar a mano»', async ({ page }) => {
  test.setTimeout(120_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: true }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'QR caído lienzo', medio: 'QR', token: `TEST-qr-caido-lienzo${Date.now()}` }))
    const panel = await abrirCobroCon(page, 'qr')
    await elegirCuenta(panel, ids[0])
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-qr')
    await expect(espera).toBeVisible()
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Mercado Pago no responde', { timeout: 40_000 })
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('No sabemos si pagó. Miralo en el celular del cliente antes de seguir.')
    await expect(espera.getByTestId('qr-mensaje')).toContainText('Mercado Pago no responde')
    await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('data-tono', 'aviso')
    await botonesEnFila(espera, ['Revisar ahora', 'Ya pagó: cargar a mano'])
    await verificarMarcoEspera(espera, null)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
  }
})
