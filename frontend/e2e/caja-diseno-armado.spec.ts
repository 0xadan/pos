// T-DIS-07 tanda 1 (ADR 0076, GUIA-ALMACEN §3): armado de la caja en estilo Almacén y panel de productos.
// Cambios de contrato frente a T-DIS-05: productos a la IZQUIERDA (3 columnas), ticket a la DERECHA (34,25 em),
// píldoras por rubro (D1; Alt+1 Más usados, Alt+2..5 por orden), botón de producto ≥ 4,5 em, píldora ≥ 44 px (ADR 0028).
// RF-27 RF-63 HU-02 RN-15 @PC-1. La lógica de color/ícono/precio se prueba en Vitest (lib/rubros, iconoProducto, precioPanel).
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
  test(`armado ${vista.ancho}×${vista.alto}: código y productos a la izquierda, ticket y Cobrar a la derecha`, async ({ page }) => {
    await page.setViewportSize({ width: vista.ancho, height: vista.alto })
    await prepararCaja(page)
    const panel = (await page.getByTestId('panel-lateral').boundingBox())!
    const ticket = (await page.getByTestId('ticket-lista').boundingBox())!
    const cod = (await codigo(page).boundingBox())!
    const cobrar = (await page.getByTestId('boton-cobrar').boundingBox())!
    // Productos y código a la izquierda; el ticket a la derecha y más angosto que los productos.
    expect(panel.x + panel.width).toBeLessThanOrEqual(ticket.x + 1)
    expect(cod.x + cod.width).toBeLessThanOrEqual(ticket.x + 1)
    expect(panel.width).toBeGreaterThan(ticket.width)
    // Cobrar queda en la columna del ticket.
    expect(cobrar.x).toBeGreaterThanOrEqual(ticket.x - 1)
    expect(cobrar.x + cobrar.width).toBeLessThanOrEqual(ticket.x + ticket.width + 1)
    // El panel ya no es una tarjeta envolvente.
    const marco = await page.getByTestId('panel-lateral').evaluate((el) => getComputedStyle(el).borderTopWidth)
    expect(marco).toBe('0px')
  })
}

test('panel: 3 columnas de productos y botones de al menos 4,5 em', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)
  const botones = page.getByTestId('panel-lateral').getByTestId('boton-panel')
  expect(await botones.count()).toBeGreaterThanOrEqual(4)
  const cajas = await Promise.all([0, 1, 2, 3].map((i) => botones.nth(i).boundingBox()))
  const [a, b, c, d] = cajas.map((x) => x!)
  expect(b.x).toBeGreaterThan(a.x + a.width - 1)
  expect(c.x).toBeGreaterThan(b.x + b.width - 1)
  expect(Math.abs(a.y - c.y)).toBeLessThan(2)
  expect(d.y).toBeGreaterThan(a.y + a.height - 1) // el 4.º abre la segunda fila, bajo el primero
  expect(Math.abs(d.x - a.x)).toBeLessThan(2)
  const px = await botones.first().evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
  expect(a.height).toBeGreaterThanOrEqual(4.5 * px - 1)
})

test('píldoras: por rubro, ≥ 44 px, activa en marca y Alt+N por orden de píldora', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)
  const panel = page.getByTestId('panel-lateral')
  const tabs = panel.getByRole('tab')
  await expect(tabs.nth(0)).toContainText('Más usados')
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
  // Una píldora por rubro: los nombres no se repiten.
  const nombres = (await tabs.allInnerTexts()).map((t) => t.replace(/\s*Alt\+\d\s*$/, '').trim())
  expect(new Set(nombres).size).toBe(nombres.length)
  for (const i of [0, 1, 2, 3, 4]) {
    const caja = (await tabs.nth(i).boundingBox())!
    expect(caja.height).toBeGreaterThanOrEqual(44)
  }
  // Activa: fondo `marca` (#123F33) y texto blanco; las demás, claras.
  const estilo = (i: number) => tabs.nth(i).evaluate((el) => ({ fondo: getComputedStyle(el).backgroundColor, color: getComputedStyle(el).color }))
  expect(await estilo(0)).toEqual({ fondo: 'rgb(18, 63, 51)', color: 'rgb(255, 255, 255)' })
  expect((await estilo(1)).fondo).not.toBe('rgb(18, 63, 51)')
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
