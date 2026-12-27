// Escala de la interfaz (RNF-10, ADR 0028; app.css, lib/densidad.ts).
//   - La letra base mira ancho y alto: el dibujo de 1366 × 768 a 16 px siempre entra.
//   - La caja y el cobro llegan a 18 px en pantallas grandes; Gestión se queda en 15: entra más.
//   - No se elige por equipo (F-038): un tamaño que haya quedado guardado no hace nada y se borra al arrancar.
import { expect, test, type Page } from '@playwright/test'
import { RUTA_GESTION, abrirEmparejada, barraGestion, irAConfiguracion } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

async function letraBase(page: Page, selector: string): Promise<number> {
  return page.locator(selector).first().evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
}

async function sinDesplazamiento(page: Page, testid: string): Promise<boolean> {
  return page.getByTestId(testid).evaluate((el) => el.scrollHeight <= el.clientHeight + 1 && el.scrollWidth <= el.clientWidth + 1)
}

test.describe('las medidas del lienzo', () => {
  // La caja mide en rem: 16 px a 1366 × 768 y 1280 × 720, y 20 px a 1920 × 1080 (lámina × 1,25).
  test('la letra base sigue al ancho y al alto de la pantalla', async ({ page }) => {
    await abrirEmparejada(page)
    expect(await letraBase(page, 'html')).toBe(16)

    await page.setViewportSize({ width: 1280, height: 720 })
    await expect.poll(() => letraBase(page, 'html')).toBeCloseTo(16, 1)

    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect.poll(() => letraBase(page, 'html')).toBeCloseTo(20, 1)
  })

  test('Gestión no se corta en 1280 × 720 ni en 1600 × 900', async ({ page }) => {
    await abrirEmparejada(page)
    await page.goto(`/${RUTA_GESTION.productos}`)
    await expect(barraGestion(page)).toBeVisible()

    for (const vista of [
      { width: 1280, height: 720 },
      { width: 1600, height: 900 },
    ]) {
      await page.setViewportSize(vista)
      // La barra lateral entra entera (antes «Configuración» quedaba escondida) y el contenido no se pasa de ancho.
      await expect.poll(() => sinDesplazamiento(page, 'lista-gestion')).toBe(true)
      await expect.poll(() => sinDesplazamiento(page, 'contenido-gestion')).toBe(true)
      await expect(page.getByTestId('nav-gestion-configuracion')).toBeInViewport()
    }
  })
})

test.describe('Gestión se compacta y la caja no', () => {
  test('un tamaño guardado en el equipo no hace nada y se borra', async ({ page }) => {
    await abrirEmparejada(page)
    await expect(page.locator('html')).toHaveAttribute('data-zona', 'caja')
    expect(await letraBase(page, 'html')).toBe(16)

    await irAConfiguracion(page)
    await expect(page.locator('html')).toHaveAttribute('data-zona', 'gestion')
    expect(await letraBase(page, '[data-testid="marco-gestion"]')).toBe(15)

    await page.evaluate(() => localStorage.setItem('pos.densidad', 'grande'))
    await page.reload()
    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect.poll(() => letraBase(page, '[data-testid="marco-gestion"]')).toBe(15)
    expect(await page.evaluate(() => localStorage.getItem('pos.densidad'))).toBeNull()
  })
})
