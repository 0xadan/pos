// T-DIS-05, tanda 5: transferencia, QR, tarjeta y sus esperas como el lienzo (CobroTransferencia, CobroQR,
// CobroQRVencido, CobroTarjeta, CobroRechazado, CobroSinRed). RF-07, RF-08, RF-53, RF-77, RN-14, RN-15, ADR 0028.
// Backend con POS_MP=falso (servidor.sh): nunca Mercado Pago real.
//
// Contrato de pantalla:
//   - Panel del medio: la cuenta se elige con chips role="radio" (aria-checked, ≥ 44 px, «✓» en la elegida)
//     dentro de un role="radiogroup" con data-campo="cuenta" y nombre «Cuenta que recibe» (transferencia),
//     «Cuenta que cobra» (QR, y tarjeta sin Point) o «Terminal» (tarjeta con Point); con más de 4 cuentas, un <select> con ese mismo nombre.
//   - Espera (esperando-qr / -transferencia / -point): diálogo «Cobrar» de 65 em con la lista de medios
//     (el del cobro marcado con aria-current, todos deshabilitados) y el panel de estado: ícono de 64 px,
//     título y texto del lienzo, botones en una fila; «Revisar ahora» y la cuenta regresiva como línea chica
//     aparte (decisión 9). Pie: «Cobrar e imprimir» y el gris «Esperando $X…» / «No cobrado».
//   - Sin «La factura se hace sola» ni «Sin internet» (decisión 1; sin red el título dice «Mercado Pago no responde»).
//   - «Elegir otro medio» cierra la espera y vuelve a abrir el cobro.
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

/** Lo común a toda espera: marco «Cobrar», lista de medios bloqueada con el medio marcado, ícono de 64 px y pie gris. */
async function verificarMarcoEspera(espera: Locator, medio: 'transferencia' | 'qr' | 'tarjeta', pie: RegExp): Promise<void> {
  await expect(espera).toHaveAttribute('role', 'dialog')
  await expect(espera.getByRole('heading', { name: TITULO_COBRO })).toBeVisible()
  const marco = await caja(espera)
  expect(Math.round(marco.width)).toBe(1040)
  expect(Math.round(marco.height)).toBe(688)
  const lista = espera.getByTestId('espera-medios')
  await expect(lista.locator('[data-testid^="espera-medio-"]')).toHaveCount(5)
  await expect(lista.getByTestId(`espera-medio-${medio}`)).toHaveAttribute('aria-current', 'true')
  for (const b of await lista.getByRole('button').all()) await expect(b).toBeDisabled()
  // El ícono es decorativo: el estado lo dicen el título y el texto (no solo el color).
  await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('aria-hidden', 'true')
  const icono = await caja(espera.getByTestId('estado-espera-icono'))
  expect(Math.round(icono.width)).toBe(64)
  expect(Math.round(icono.height)).toBe(64)
  await expect(espera.getByTestId('espera-pie')).toHaveText(pie)
  // Lienzo 00f4: el pie de la espera solo tiene la píldora gris; el total va en la franja verde.
  await expect(espera.getByTestId('cobro-total')).toHaveText(/^\$[\d.]+$/)
  await expect(espera).not.toContainText(SIN_PROMESAS)
}

async function botonesEnFila(espera: Locator, nombres: (string | RegExp)[]): Promise<void> {
  const ys: number[] = []
  for (const n of nombres) {
    const b = await caja(espera.getByRole('button', { name: n, exact: typeof n === 'string' }))
    expect(b.height, String(n)).toBeGreaterThanOrEqual(44)
    ys.push(Math.round(b.y))
  }
  expect(new Set(ys).size, 'botones en una fila').toBe(1)
}

// RF-07, ADR 0028: chips por cuenta con ≤ 4; con más, el <select>. El nombre del grupo es el del lienzo.
test('cuenta en chips (≤ 4) con su rótulo por medio, y <select> con más de 4', async ({ page }) => {
  test.setTimeout(120_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: false }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'QR chips A', medio: 'QR' }))
    ids.push(await crearCuentaMedios(page, { nombre: 'QR chips B', medio: 'QR' }))
    let panel = await abrirCobroCon(page, 'qr')
    const grupo = panel.getByRole('radiogroup', { name: 'Cuenta que cobra' })
    await expect(grupo).toBeVisible()
    await expect(grupo).toHaveAttribute('data-campo', 'cuenta')
    const chips = grupo.getByRole('radio')
    await expect(chips).toHaveCount(2)
    for (const c of await chips.all()) expect((await caja(c)).height).toBeGreaterThanOrEqual(44)
    const b = grupo.getByRole('radio', { name: /QR chips B/ })
    await b.click()
    await expect(b).toHaveAttribute('aria-checked', 'true')
    await expect(b).toContainText('✓')
    await expect(grupo.getByRole('radio', { name: /QR chips A/ })).toHaveAttribute('aria-checked', 'false')
    // El foco sigue en el cobro (RN-15): no queda en el chip tocado.
    await expect(b).not.toBeFocused()
    // ← → cambian de chip; el foco del grupo se ve en el chip elegido (halo), no como un recuadro alrededor de la fila.
    await grupo.focus()
    await page.keyboard.press('ArrowLeft')
    const a = grupo.getByRole('radio', { name: /QR chips A/ })
    await expect(a).toHaveAttribute('aria-checked', 'true')
    await expect(grupo).toBeFocused()
    await expect(grupo).toHaveCSS('outline-style', 'none')
    await expect(a).toHaveCSS('box-shadow', /rgb\(201, 216, 242\)/)
    await expect(b).toHaveCSS('box-shadow', 'none')

    // Transferencia y tarjeta: su rótulo.
    const d = dialogo(page)
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
    await limpiarTicketSiExiste(page)
    ids.push(await crearCuentaMedios(page, { nombre: 'Transf chips', medio: 'TRANSFERENCIA', alias: 'chips.transf.mp' }))
    ids.push(await crearCuentaMedios(page, { nombre: 'Tarjeta chips', medio: 'TARJETA' }))
    panel = await abrirCobroCon(page, 'transferencia')
    await expect(panel.getByRole('radiogroup', { name: 'Cuenta que recibe' })).toBeVisible()
    await dialogo(page).getByTestId('medio-tarjeta').click()
    // Relevamiento completo: sin Point (cuenta Manual) el rótulo no dice «Terminal».
    await expect(dialogo(page).getByTestId('cobro-tarjeta').getByRole('radiogroup', { name: 'Cuenta que cobra' })).toBeVisible()
    await page.keyboard.press('Escape')
    await limpiarTicketSiExiste(page)

    // Más de 4 cuentas QR: <select> con el mismo nombre.
    for (const n of ['C', 'D', 'E']) ids.push(await crearCuentaMedios(page, { nombre: `QR chips ${n}`, medio: 'QR' }))
    panel = await abrirCobroCon(page, 'qr')
    const select = panel.getByRole('combobox', { name: 'Cuenta que cobra' })
    await expect(select).toBeVisible()
    expect((await caja(select)).height).toBeGreaterThanOrEqual(44)
    await elegirCuenta(panel, ids[1])
    await expect(select).toHaveValue(String(ids[1]))
    await page.keyboard.press('Escape')
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
  }
})

// RF-08, RN-03, RF-77: espera de la transferencia dentro del cobro, como el lienzo.
test('espera de transferencia: marco del cobro, «Esperando la transferencia», alias y botones del lienzo', async ({ page }) => {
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
    await verificarMarcoEspera(espera, 'transferencia', /^Esperando \$[\d.]+…$/)
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Esperando la transferencia')
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('Por el monto exacto, al alias local.lienzo.mp')
    await expect(espera.getByTestId('transf-cuenta')).toHaveText('local.lienzo.mp')
    await botonesEnFila(espera, ['Cancelar', 'Ya llegó: cargar a mano'])
    expect((await caja(espera.getByRole('button', { name: 'Revisar ahora' }))).height).toBeGreaterThanOrEqual(44)
    await expect(espera.getByTestId('transf-ventana')).toContainText(/hasta \d{2}:\d{2}/)
    await espera.getByRole('button', { name: 'Cancelar', exact: true }).click()
    await expect(espera).toHaveCount(0)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
  }
})

// RF-08, RF-77: espera del QR con la cuenta en chips bloqueados, cuenta regresiva chica y, al vencer,
// «El QR venció sin pago» con «Elegir otro medio» (vuelve al cobro) y «Generar otro QR».
test('espera de QR y QR vencido como el lienzo; «Elegir otro medio» vuelve al cobro', async ({ page }) => {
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
    await verificarMarcoEspera(espera, 'qr', /^Esperando \$[\d.]+…$/)
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Esperando el pago')
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('Que escanee el QR de la caja')
    const chip = espera.getByRole('radio', { name: /QR lienzo/ })
    await expect(chip).toHaveAttribute('aria-checked', 'true')
    await expect(chip).toBeDisabled()
    await expect(espera.getByTestId('espera-vence')).toHaveText(/^Vence en \d+:\d\d$/)
    await expect(espera.getByTestId('qr-cuenta-regresiva')).toHaveText(/^\d+:\d\d$/)
    expect((await caja(espera.getByRole('button', { name: 'Cancelar el QR' }))).height).toBeGreaterThanOrEqual(44)
    expect((await caja(espera.getByRole('button', { name: 'Revisar ahora' }))).height).toBeGreaterThanOrEqual(44)

    // Al vencer.
    await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('El QR venció sin pago', { timeout: 60_000 })
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('No se cobró nada. Podés generar otro o elegir otro medio.')
    await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('data-tono', 'aviso')
    await botonesEnFila(espera, ['Elegir otro medio', 'Generar otro QR'])
    await expect(espera.getByTestId('espera-pie')).toHaveText('No cobrado')
    await expect(espera.getByTestId('espera-vence')).toHaveCount(0)

    await espera.getByRole('button', { name: 'Elegir otro medio' }).click()
    await expect(espera).toHaveCount(0)
    await expect(dialogo(page).getByTestId('cobro-selector')).toBeVisible()
    await page.keyboard.press('Escape')
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false, mp_qr_vencimiento: 'PT10M' })
  }
})

// RF-53, RN-14: Point esperando y rechazado como el lienzo; el texto del rechazo en gris neutro (17.4).
test('espera de Point y rechazo: «Pasá la tarjeta por el Point» y «El Point rechazó la tarjeta»', async ({ page }) => {
  test.setTimeout(120_000)
  const ids: number[] = []
  await prepararCaja(page, { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] }, ids)
  try {
    ids.push(await crearCuentaMedios(page, { nombre: 'Point lienzo', medio: 'TARJETA', token: `TEST-point-rechaza-lienzo${Date.now()}` }))
    const panel = await abrirCobroCon(page, 'tarjeta')
    await elegirCuenta(panel, ids[0])
    await expect(panel.getByRole('radiogroup', { name: 'Terminal' })).toBeVisible()
    await dialogo(page).getByTestId('boton-confirmar-cobro').click()
    const espera = page.getByTestId('esperando-point')
    await expect(espera).toBeVisible()
    await verificarMarcoEspera(espera, 'tarjeta', /^Esperando \$[\d.]+…$|^No cobrado$/)
    const titulo = espera.getByTestId('estado-espera-titulo')
    await expect(titulo).toHaveText('El Point rechazó la tarjeta', { timeout: 40_000 })
    const texto = espera.getByTestId('estado-espera-texto')
    await expect(texto).toHaveText('No se cobró nada. Probá con otra tarjeta u otro medio.')
    await expect(texto).toHaveCSS('color', 'rgb(59, 65, 57)')
    const icono = espera.getByTestId('estado-espera-icono')
    await expect(icono).toHaveText('✕')
    await expect(icono).toHaveAttribute('data-tono', 'error')
    await botonesEnFila(espera, ['Elegir otro medio', 'Probar otra tarjeta'])
    await expect(espera.getByTestId('espera-pie')).toHaveText('No cobrado')
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false, terminales: ['manual'] })
  }
})

// RF-08, RN-14: sin respuesta de Mercado Pago el título dice el problema, con «Reintentar» y cargar a mano.
test('espera sin respuesta de Mercado Pago: «Mercado Pago no responde», «Reintentar» y «Ya pagó: cargar a mano»', async ({ page }) => {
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
    await expect(espera.getByTestId('estado-espera-texto')).toHaveText('No se puede ver si pagó. Si lo ves en el celular, cargalo a mano.')
    await expect(espera.getByTestId('qr-mensaje')).toContainText('Mercado Pago no responde')
    await expect(espera.getByTestId('estado-espera-icono')).toHaveAttribute('data-tono', 'aviso')
    await botonesEnFila(espera, ['Reintentar', 'Ya pagó: cargar a mano', 'Cancelar el QR'])
    await verificarMarcoEspera(espera, 'qr', /^Esperando \$[\d.]+…$/)
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
  }
})
