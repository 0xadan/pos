// T-NUE-130 (RF-20, HU-18 @PC-4, CP-96, RN-15, propuesta 0135, lámina 0135-1): «Conviene hacer un retiro.».
// El Dueño elige el monto en Configuración; con su PIN puesto la caja avisa sin cifras, no molesta y se va con el retiro.
// El Cajero no ve ni el aviso ni el monto. Con CAPTURAS=<carpeta> guarda las pantallas.
import { expect, test, type Page } from '@playwright/test'
import {
  LABEL_IMPORTE, ORIGEN, PIN_E2E, TESTID_CONFIRMAR_COBRO, TITULO_COBRO, TITULO_MOVIMIENTO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, bajarCajeros,
  cerrarTurnoPorAPI, escanearConLector, esperadoDelTurno, esperarConectada, irAConfiguracion, limpiarTicketSiExiste, volverALaCaja,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const EAN = '7790135000131'
const PIN_CAJERO = '4321'
const RUTA_AVISO = '/api/caja/turno/aviso-retiro'
const con = (data: unknown) => ({ headers: { Origin: ORIGEN }, data })

async function usuarios(page: Page): Promise<Array<{ id: number; rol: string }>> {
  return ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios
}

async function entrarDueno(page: Page): Promise<void> {
  const d = (await usuarios(page)).find((u) => u.rol === 'DUENO')!
  expect((await page.request.post('/api/operador', con({ usuario_id: d.id, pin: PIN_E2E }))).status()).toBe(200)
}

/** Desde la caja, con la ventana «Cambiar de usuario» (U). */
async function cambiarOperador(page: Page, nombre: string | RegExp, pin: string): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('u')
  const modal = page.getByRole('dialog', { name: 'Cambiar de usuario' })
  await modal.getByTestId('operador-fila').filter({ hasText: nombre }).click()
  await modal.getByLabel(/^PIN de /).fill(pin)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
}

async function fijarMonto(page: Page, centavos: number): Promise<void> {
  await entrarDueno(page)
  const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, efectivo_aviso_retiro_centavos: centavos }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function turnoNuevo(page: Page, fondo: number): Promise<void> {
  await limpiarTicketSiExiste(page)
  await cerrarTurnoPorAPI(page)
  expect((await page.request.post('/api/caja/turno/apertura', con({ fondo_fijo_centavos: fondo }))).status()).toBe(201)
}

async function cobrarEfectivo(page: Page): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(150)
  await page.keyboard.press('Space')
  await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
  await expect(aviso(page)).toHaveCount(0)
  await page.waitForTimeout(150)
  await page.keyboard.press('j')
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toHaveCount(0)
}

const aviso = (page: Page) => page.getByTestId('aviso-retiro')
const codigo = (page: Page) => page.getByLabel('Código', { exact: true })

async function capturar(page: Page, nombre: string): Promise<void> {
  if (process.env.CAPTURAS) await page.screenshot({ path: `${process.env.CAPTURAS}/${nombre}.png`, animations: 'disabled' })
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await fijarMonto(page, 0)
    await bajarCajeros(page)
    await turnoNuevo(page, 2_000_000)
    await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN } })
    await asegurarTurnoAbierto(page)
  } finally {
    await page.close()
  }
})

test('HU-18: el Dueño elige el monto, la caja le avisa al llegar y el aviso se va con el retiro', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, { nombre: 'Repasador del retiro', codigos: [{ codigo: EAN }], precioCentavos: 1_000_000 })
  await turnoNuevo(page, 19_000_000)

  // Sin su PIN el campo no está; al entrar aparece.
  await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN } })
  await page.reload()
  await esperarConectada(page)
  await irAConfiguracion(page, 'caja-y-teclas')
  await expect(page.getByTestId('flags-caja')).toBeVisible()
  await expect(page.getByLabel('Avisarme cuando en el cajón haya')).toHaveCount(0)
  await entrarDueno(page)
  await page.reload()
  const monto = page.getByLabel('Avisarme cuando en el cajón haya')
  await expect(monto).toHaveValue('0')
  const guardar = page.getByRole('region', { name: 'Atajos', exact: true }).getByRole('button', { name: /^Guardar/ })
  // Pasado del máximo: el aviso nombra el dato y el campo queda con el foco y su motivo a la vista.
  await monto.fill('200000000')
  await guardar.click()
  await expect(page.getByText('El máximo es $100.000.000.')).toBeInViewport({ ratio: 1 })
  await expect(page.getByText('Revisá el monto de «Aviso de retiro».')).toBeVisible()
  await expect(monto).toBeFocused()
  await capturar(page, 'configuracion-error')
  await monto.fill('200000')
  await expect(monto).toHaveValue('200.000')
  await capturar(page, 'configuracion')
  const put = page.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/api/configuracion/flags'))
  await guardar.click()
  expect((await put).status()).toBe(200)
  await expect(page.getByText('Guardado.')).toBeVisible()
  await expect(monto).toHaveValue('200.000')

  // $190.000: nada. Otra venta de $10.000: avisa, sin cifras.
  await volverALaCaja(page)
  await expect(codigo(page)).toBeFocused()
  await expect(aviso(page)).toHaveCount(0)
  await cobrarEfectivo(page)
  await expect(aviso(page)).toContainText('Conviene hacer un retiro.')
  expect(await aviso(page).textContent()).not.toMatch(/[$\d]/)

  // Se sigue escaneando sin cerrarlo.
  await expect(codigo(page)).toBeFocused()
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(aviso(page)).toBeVisible()
  await expect(codigo(page)).toBeFocused()
  await capturar(page, 'caja')

  // Con el cobro abierto no aparece; al volver, sí.
  await page.waitForTimeout(150)
  await page.keyboard.press('Space')
  await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
  await expect(aviso(page)).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(aviso(page)).toBeVisible()

  // «Hacer un retiro» abre la ventana de siempre; con $150.000 el aviso se va.
  await aviso(page).getByRole('button', { name: 'Hacer un retiro' }).click()
  const r = page.getByRole('dialog', { name: TITULO_MOVIMIENTO })
  await expect(r).toContainText('Retiro de efectivo')
  await expect(r.getByLabel(LABEL_IMPORTE)).toBeFocused()
  await r.getByLabel(LABEL_IMPORTE).fill('150000')
  await page.keyboard.press('Enter')
  await expect(r).toHaveCount(0)
  await expect(aviso(page)).toHaveCount(0)
  await expect(codigo(page)).toBeFocused()
  expect((await esperadoDelTurno(page)).esperado_efectivo_centavos).toBe(5_000_000)
})

test('HU-18: el Cajero no ve el aviso ni el monto; cuando entra el Dueño aparece, y la X lo saca sin perder el lector', async ({ page }) => {
  await abrirEmparejada(page)
  await fijarMonto(page, 20_000_000)
  await turnoNuevo(page, 25_000_000)
  await bajarCajeros(page)
  expect((await page.request.post('/api/usuarios', con({ nombre: 'Cajera del aviso', pin_cajero: PIN_CAJERO, pin: PIN_E2E }))).status()).toBe(201)
  await page.reload()
  await expect(aviso(page)).toBeVisible()

  const pedidos: string[] = []
  await cambiarOperador(page, 'Cajera del aviso', PIN_CAJERO)
  page.on('request', (q) => void pedidos.push(new URL(q.url()).pathname))
  await expect(aviso(page)).toHaveCount(0)
  await cobrarEfectivo(page)
  await expect(codigo(page)).toBeFocused()
  await expect(aviso(page)).toHaveCount(0)
  await expect(page.getByTestId('aviso-sin-permiso')).toHaveCount(0)
  expect(pedidos).not.toContain(RUTA_AVISO)
  // El menú del Cajero no lleva a Configuración; tampoco está escribiendo la dirección.
  await page.evaluate(() => (location.hash = '#/configuracion/caja-y-teclas'))
  await expect(page.getByTestId('flags-caja')).toBeVisible()
  await expect(page.getByLabel('Avisarme cuando en el cajón haya')).toHaveCount(0)
  await page.evaluate(() => (location.hash = '#/'))
  await expect(codigo(page)).toBeFocused()

  await cambiarOperador(page, /Dueño/, PIN_E2E)
  await expect(aviso(page)).toBeVisible()
  await aviso(page).getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(aviso(page)).toHaveCount(0)
  await expect(codigo(page)).toBeFocused()
  // Otra venta no lo trae de vuelta antes de la hora.
  const otra = page.waitForResponse((q) => q.url().endsWith(RUTA_AVISO))
  await cobrarEfectivo(page)
  expect(await (await otra).json()).toEqual({ avisar: true })
  await expect(aviso(page)).toHaveCount(0)
})
