// F-052 (auditoría 2026-12-26): la prueba de impresora, «Abrir el cajón» y «Cómo está todo» de punta a punta, contra el
// backend real con la impresora falsa (POS_IMPRESORA=falso). RF-39, RN-21, RNF-05, ADR 0088, ADR 0092, ADR 0133.
import { expect, test } from '@playwright/test'
import { abrirEmparejada, ingresarPin, irAConfiguracion, leerImpresoraFalsa, PIN_E2E, ventanaPin } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

/** ESC p: el pulso del cajón. */
const PULSO = Buffer.from([0x1b, 0x70])
const impreso = (desde: number) => leerImpresoraFalsa().subarray(desde)

test('F-052 «Imprimir una prueba» manda la página de prueba sin abrir el cajón', async ({ page }) => {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'comercio')
  const desde = leerImpresoraFalsa().length
  await page.getByTestId('imprimir-prueba').click()
  await expect(page.getByTestId('local-prueba')).toContainText('Se mandó la prueba a la impresora.')
  await expect.poll(() => impreso(desde).includes('Prueba de impresora'), { timeout: 10_000 }).toBe(true)
  expect(impreso(desde).includes(PULSO)).toBe(false)
})

test('F-052 «Abrir el cajón» pide el PIN del Dueño; con uno malo no sale el pulso', async ({ page }) => {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'comercio')
  const desde = leerImpresoraFalsa().length

  await page.getByTestId('abrir-cajon').click()
  await ingresarPin(page, PIN_E2E === '0000' ? '1111' : '0000')
  await expect(ventanaPin(page).getByRole('alert')).toBeVisible()
  expect(impreso(desde).includes(PULSO)).toBe(false)

  await ingresarPin(page)
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(page.getByTestId('local-prueba')).toContainText('Se abrió el cajón.')
  await expect.poll(() => impreso(desde).includes(PULSO), { timeout: 10_000 }).toBe(true)
})

test('F-052 «Cómo está todo» muestra lo que dice el servidor y se puede imprimir', async ({ page }) => {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'diagnostico')
  const panel = page.getByTestId('diagnostico-estado')
  await expect(panel.getByTestId('diagnostico-impresora')).toContainText('Simulada')
  await expect(panel.getByTestId('diagnostico-arca')).toContainText('Simulado')

  const r = await page.request.get('/api/diagnostico')
  expect(r.status()).toBe(200)
  const { renglones } = (await r.json()) as { renglones: Array<{ que: string }> }
  expect(renglones.map((x) => x.que)).toEqual(expect.arrayContaining(['impresora', 'cajon', 'internet', 'mercado_pago', 'arca', 'drive', 'reloj', 'ultima_copia', 'disco', 'ups', 'version']))
  await expect(panel.locator('tbody tr')).toHaveCount(renglones.length)

  const releido = page.waitForResponse((x) => x.url().endsWith('/api/diagnostico') && x.request().method() === 'GET')
  await panel.getByRole('button', { name: 'Revisar todo de nuevo' }).click()
  expect((await releido).status()).toBe(200)

  const desde = leerImpresoraFalsa().length
  await panel.getByRole('button', { name: 'Imprimir el diagnóstico' }).click()
  await expect(panel).toContainText('Se mandó a la impresora.')
  await expect.poll(() => impreso(desde).includes('Impresora'), { timeout: 10_000 }).toBe(true)
  expect(impreso(desde).includes(PULSO)).toBe(false)
})
