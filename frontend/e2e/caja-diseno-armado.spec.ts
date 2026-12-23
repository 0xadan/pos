// Armado de la caja y píldoras por rubro: código, ticket y Cobrar a la izquierda, productos a la derecha; Alt+1 Más
// usados y Alt+2..5 por orden. RF-27 RF-63 HU-02 RN-15 @PC-1.
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

const codigo = (page: Page) => page.locator('#campo-codigo')

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await codigo(page).focus()
}

for (const vista of [
  { ancho: 1366, alto: 768 },
  { ancho: 1920, alto: 1080 },
]) {
  test(`armado ${vista.ancho}×${vista.alto}: código, ticket y Cobrar a la izquierda, productos a la derecha`, async ({ page }) => {
    await page.setViewportSize({ width: vista.ancho, height: vista.alto })
    await prepararCaja(page)
    const panel = (await page.getByTestId('panel-lateral').boundingBox())!
    const ticket = (await page.getByTestId('ticket-lista').boundingBox())!
    const cod = (await codigo(page).boundingBox())!
    const cobrar = (await page.getByTestId('boton-cobrar').boundingBox())!
    // C-Venta: código y ticket a la izquierda; los productos a la derecha y más angostos que el ticket.
    expect(ticket.x + ticket.width).toBeLessThanOrEqual(panel.x + 1)
    expect(cod.x + cod.width).toBeLessThanOrEqual(panel.x + 1)
    expect(ticket.width).toBeGreaterThan(panel.width)
    // Cobrar queda en la columna del ticket.
    expect(cobrar.x).toBeGreaterThanOrEqual(ticket.x - 1)
    expect(cobrar.x + cobrar.width).toBeLessThanOrEqual(ticket.x + ticket.width + 1)
  })
}

test('píldoras: una por rubro y Alt+N por orden de píldora', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)
  const panel = page.getByTestId('panel-lateral')
  const tabs = panel.getByRole('tab')
  await expect(tabs.nth(0)).toContainText('Más usados')
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
  // Una píldora por rubro: los nombres no se repiten.
  const nombres = (await tabs.allInnerTexts()).map((t) => t.replace(/\s*Alt\+\d\s*$/, '').trim())
  expect(new Set(nombres).size).toBe(nombres.length)
  // Alt+2..Alt+5 eligen las píldoras 2..5 por orden; el foco vuelve a Código (RN-15).
  for (const [tecla, i] of [['Alt+2', 1], ['Alt+3', 2], ['Alt+4', 3], ['Alt+5', 4], ['Alt+1', 0]] as const) {
    await page.keyboard.press(tecla)
    await expect(tabs.nth(i)).toHaveAttribute('aria-selected', 'true')
    await expect(codigo(page)).toBeFocused()
  }
  // Clic con el mouse: elige sin sacar el foco de Código (RN-15).
  await tabs.nth(2).click()
  await expect(tabs.nth(2)).toHaveAttribute('aria-selected', 'true')
  await expect(codigo(page)).toBeFocused()
})
