// RF-20, FIX-20261228 R-3: en «Cómo va el turno», la cantidad y el lote («1 venta · lote 10») van en un renglón, sin
// pisar el importe. El Cierre X es el del backend real; solo se le cambia el detalle de ventas (una tarjeta con lote).
import { expect, test } from '@playwright/test'
import { TITULO_CIERRE_X, abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000 })

for (const [width, height] of [[1366, 768], [1920, 1080]]) {
  test(`cierre X a ${width}×${height}: «1 venta · lote 10» en un renglón y sin pisar el importe`, async ({ page }) => {
    await page.setViewportSize({ width, height })
    await page.route('**/api/caja/turno/cierre-x', async (ruta) => {
      const r = await ruta.fetch()
      const cuerpo = (await r.json()) as { resumen: Record<string, unknown> }
      cuerpo.resumen.ventas_por_medio = [{ medio: 'TARJETA', monto_centavos: 1_250_000 }]
      cuerpo.resumen.ventas_detalle = [{ medio: 'TARJETA', cuenta_nombre: 'Mercado Pago del local', cantidad_ventas: 1, monto_centavos: 1_250_000, lotes: ['10'] }]
      await ruta.fulfill({ response: r, json: cuerpo })
    })
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    await limpiarTicketSiExiste(page)
    await page.keyboard.press('x')
    const ventana = page.getByRole('dialog', { name: TITULO_CIERRE_X })
    const fila = ventana.getByTestId('cierre-medio-Tarjeta')
    const cuantas = fila.getByText('1 venta · lote 10', { exact: true })
    await expect(cuantas).toBeVisible()
    await page.evaluate(async () => document.fonts.ready)
    const m = await cuantas.evaluate((el) => {
      const rango = document.createRange()
      rango.selectNodeContents(el)
      const renglones = new Set([...rango.getClientRects()].map((r) => Math.round(r.top))).size
      const importe = el.nextElementSibling!.getBoundingClientRect()
      return { renglones, finTexto: rango.getBoundingClientRect().right, inicioImporte: importe.left, sobra: el.scrollWidth - el.clientWidth }
    })
    expect(m.renglones, 'renglones').toBe(1)
    expect(m.sobra, 'no se corta ni se sale de su columna').toBeLessThanOrEqual(0)
    expect(m.finTexto).toBeLessThanOrEqual(m.inicioImporte)
  })
}
