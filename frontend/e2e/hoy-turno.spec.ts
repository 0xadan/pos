// RF-20 RN-15 (auditoría 2026-12-26, U-080): Hoy › «Ver el turno» abre «Cómo va el turno»; antes llevaba a la caja sin
// abrir nada. Una lectura del lector no imprime el Cierre X.
import { expect, test } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, escanearConLector } from './ayudas'

test.use({ actionTimeout: 15_000 })

test('U-080: «Ver el turno» abre «Cómo va el turno» sin salir de Hoy', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const impresiones: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && /\/api\/caja\/turno\/cierre-x$/.test(r.url()) && r.postDataJSON()?.imprimir === true) impresiones.push(r.url())
  })
  await page.goto('/#/hoy')
  await page.reload()
  const ver = page.getByTestId('hoy-turno')
  await ver.click()
  const ventana = page.getByRole('dialog', { name: /Cómo va el turno/ })
  await expect(ventana.getByTestId('cierre-x-imprimir')).toBeEnabled()

  await escanearConLector(page, '7790001234567')
  await expect(page.getByText('En esta pantalla no se puede escanear.')).toBeVisible()
  await page.waitForTimeout(400)
  expect(impresiones).toEqual([])

  await page.keyboard.press('Escape')
  await expect(ventana).toHaveCount(0)
  await expect(page).toHaveURL(/#\/hoy$/)
})
