// RF-20 RN-15 @PC-1 (auditoría 2026-12-26, N-29): recién abierta la caja, Alt+T no hacía nada (ni sonaba) hasta que se
// sabía si había turno. Con la PC lenta la tecla se perdía. Ahora espera y abre Ventas apenas la caja termina de cargar.
// Solo esperan las teclas que andan con o sin turno y no tocan el ticket.
import { expect, test } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000 })

test('N-29: Alt+T apretada antes de saber el turno abre Ventas al terminar de cargar; Espacio no cobra solo', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)

  // La respuesta del turno queda retenida: la caja no sabe todavía si hay turno.
  let soltar!: () => void
  let retenida = new Promise<void>((ok) => (soltar = ok))
  let pedidos = 0
  await page.route('**/api/caja/turno', async (ruta) => {
    if (ruta.request().method() !== 'GET') return ruta.fallback()
    pedidos++
    await retenida
    await ruta.fallback()
  })
  const ventas = page.getByRole('dialog', { name: 'Ventas' })

  await page.reload()
  await expect.poll(() => pedidos).toBeGreaterThan(0)
  await page.waitForTimeout(400)
  await page.keyboard.press('Alt+t')
  await page.waitForTimeout(300)
  await expect(ventas).toHaveCount(0)
  soltar()
  await expect(ventas).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventas).toHaveCount(0)

  // Una tecla que toca el ticket no espera: Espacio antes de saber el turno no abre el cobro después.
  retenida = new Promise<void>((ok) => (soltar = ok))
  pedidos = 0
  await page.reload()
  await expect.poll(() => pedidos).toBeGreaterThan(0)
  await page.waitForTimeout(400)
  await page.keyboard.press(' ')
  await page.waitForTimeout(300)
  soltar()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.waitForTimeout(500)
  await expect(page.getByRole('dialog')).toHaveCount(0)
})
