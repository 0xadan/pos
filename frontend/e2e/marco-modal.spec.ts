// T-DIS-04 tanda 0: marco común de los modales y ventanita del PIN del Dueño (decisión 3; lienzo PIN 440 × 640).
// RF-39, RN-21, RN-15, ADR 0006, ADR 0028, @PC-1. Contrato de pantalla que asume la spec:
//   - G abre directo la ventanita (dialog «PIN del Dueño», 440 × 640 a 1366 × 768, encima de todo) con «Para» /
//     «abrir el cajón», puntos de progreso (4 de guía, uno por dígito hasta 8), teclado 1 2 3 / 4 5 6 / 7 8 9 /
//     (vacía) 0 ⌫ y «Aceptar» a todo el ancho; ✕ «Volver a la caja».
//   - El PIN no se ve en ningún lado: el campo real es type=password, invisible y con el foco.
//   - Nada se envía solo al llegar a 4 dígitos. PIN incorrecto: error (role=alert), se borra lo escrito y sigue abierta.
//   - Esc / Alt+V / ✕ cierran solo la ventanita; una lectura del lector se ignora con sonido de error y no escribe.
//   - Mismo pedido que antes (POST /api/caja/cajon/abrir; la auditoría CAJON_ABIERTO la cubren las pruebas de Go);
//     el pulso sale por la impresora falsa.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  NOMBRE_ACEPTAR_PIN,
  NOMBRE_CERRAR_MODAL,
  PIN_E2E,
  PIN_PARA_CAJON,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  ingresarPin,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tonosError,
  ventanaPin,
} from './ayudas'

test.use({ actionTimeout: 15_000 })
test.describe.configure({ mode: 'serial' })

const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00])
const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'

async function abrirG(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.waitForTimeout(150)
  await page.keyboard.press('g')
  await expect(ventanaPin(page)).toBeVisible()
}

test('ventanita de PIN 1366: como el lienzo (440 × 640, textos, puntos, teclado, Aceptar, ✕)', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirG(page)
  const v = ventanaPin(page)
  const caja = (await v.boundingBox())!
  expect(Math.abs(caja.width - 440)).toBeLessThanOrEqual(2)
  expect(Math.abs(caja.height - 640)).toBeLessThanOrEqual(2)
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')

  await expect(v.getByText(PIN_PARA_CAJON.para, { exact: true })).toBeVisible()
  await expect(v.getByTestId('ventana-pin-que')).toHaveText(PIN_PARA_CAJON.que)
  await expect(v.getByRole('button', { name: NOMBRE_CERRAR_MODAL })).toBeVisible()

  // Teclado: 11 teclas (la vacía no es botón), en el orden del lienzo; cada una ≥ 44 px.
  const teclas = v.getByTestId('ventana-pin-teclado').getByRole('button')
  await expect(teclas).toHaveCount(11)
  expect(await teclas.evaluateAll((bs) => bs.map((b) => b.getAttribute('data-tecla')))).toEqual(['1', '2', '3', '4', '5', '6', '7', '8', '9', '0', '⌫'])
  for (const b of await teclas.all()) expect((await b.boundingBox())!.height).toBeGreaterThanOrEqual(44)

  // «Aceptar» a todo el ancho del pie (440 − 2 × 24).
  const aceptar = v.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true })
  const ba = (await aceptar.boundingBox())!
  expect(Math.abs(ba.width - 392)).toBeLessThanOrEqual(2)
  expect(Math.abs(ba.height - 60)).toBeLessThanOrEqual(2)

  // Sin eco: el campo real es password, invisible y con el foco; el PIN no aparece como texto.
  const campo = v.getByLabel('PIN del Dueño')
  await expect(campo).toBeFocused()
  await expect(campo).toHaveAttribute('type', 'password')
  await expect(campo).toHaveAttribute('autocomplete', 'off')

  // Puntos: 4 de guía; uno lleno por dígito; con 6 dígitos hay 6.
  const puntos = v.locator('[data-lleno]')
  await expect(puntos).toHaveCount(4)
  await v.locator('[data-tecla="1"]').click()
  await v.locator('[data-tecla="2"]').click()
  await expect(v.locator('[data-lleno="true"]')).toHaveCount(2)
  await expect(campo).toBeFocused()
  for (const d of '3456') await v.locator(`[data-tecla="${d}"]`).click()
  await expect(puntos).toHaveCount(6)
  await v.getByLabel('Retroceso').click()
  await expect(puntos).toHaveCount(5)
  expect(await v.innerText()).not.toContain('12345')

  // Esc cierra solo la ventanita y el foco vuelve a Código.
  await page.keyboard.press('Escape')
  await expect(v).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
  await expect.poll(() => page.evaluate(() => document.activeElement?.id)).toBe('campo-codigo')
})

test('ventanita de PIN: 4 dígitos no se envían solos; incorrecto avisa y sigue abierta; correcto abre el cajón', async ({ page }) => {
  await abrirG(page)
  const v = ventanaPin(page)
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (r.url().includes('/api/caja/cajon/abrir')) pedidos.push(r.method())
  })

  await v.getByLabel('PIN del Dueño').fill('0000')
  await page.waitForTimeout(300)
  expect(pedidos).toEqual([])
  await expect(v).toBeVisible()

  // Incorrecto por la pantalla: error, se borra y queda abierta.
  await v.getByLabel('PIN del Dueño').fill('')
  await ingresarPin(page, '0000', 'pantalla')
  await expect(v.getByRole('alert')).toBeVisible()
  await expect(v.getByLabel('PIN del Dueño')).toHaveValue('')
  await expect(v.locator('[data-lleno="true"]')).toHaveCount(0)
  await expect(v.getByLabel('PIN del Dueño')).toBeFocused()
  expect(pedidos).toEqual(['POST'])

  // Correcto por el teclado físico: abre el cajón, pulso y aviso.
  const desde = leerImpresoraFalsa().length
  await ingresarPin(page, PIN_E2E)
  await expect(v).toHaveCount(0)
  await expect(page.getByTestId('aviso-caja')).toContainText(/caj[oó]n/i)
  await expect.poll(() => leerImpresoraFalsa().subarray(desde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
})

test('ventanita de PIN: la lectura del lector se ignora con error y no escribe; ✕ y Alt+V cierran', async ({ page }) => {
  await abrirG(page)
  const v = ventanaPin(page)
  await v.locator('[data-tecla="7"]').click()
  await page.waitForTimeout(150)
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect(v.getByLabel('PIN del Dueño')).toHaveValue('7')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  // T-DIS-04 F4 (RN-15): con un PIN válido ya escrito, la lectura no lo envía (su Enter no es «Aceptar»).
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (r.url().includes('/api/caja/cajon/abrir')) pedidos.push(r.method())
  })
  await v.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.waitForTimeout(150)
  const antes2 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes2)
  await page.waitForTimeout(300)
  expect(pedidos).toEqual([])
  await expect(v).toBeVisible()
  await expect(v.getByLabel('PIN del Dueño')).toHaveValue(PIN_E2E)

  await v.getByRole('button', { name: 'Volver a la caja' }).click()
  await expect(v).toHaveCount(0)

  await page.waitForTimeout(150)
  await page.keyboard.press('g')
  await expect(v).toBeVisible()
  await page.keyboard.press('Alt+v')
  await expect(v).toHaveCount(0)
})
