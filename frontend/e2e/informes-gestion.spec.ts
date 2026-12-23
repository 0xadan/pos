// T-DIS-09 (propuestas 0053, 0054 y 0056): «Informes» (#/informes/<pestaña>) y «Asistente» (#/asistente) en Gestión;
// el menú «Caja y cierres» en tres grupos; «Alt+Z» sigue abriendo el informe de ventas como modal en la caja (CP-42).
import { expect, test } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ locale: 'es-AR', viewport: { width: 1366, height: 768 } })

test('informes: cuatro pestañas para el Dueño, con ruta propia, y «Esc» vuelve a la caja', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('#/informes')
  await expect(page.getByRole('heading', { name: 'Informes', level: 1 })).toBeVisible()
  await expect(page.getByTestId('nav-gestion-informes')).toHaveAttribute('aria-current', 'page')
  // Lienzo 00f4 (InformesTabs): siete pestañas en una sola fila.
  for (const [id, ruta, nombre] of [['ventas', 'ventas', 'Informe de ventas'], ['movimientos', 'control', 'Informe de control'], ['ganancia', 'rentabilidad', 'Rentabilidad'], ['mermas', 'mermas', 'Mermas y consumo']] as const) {
    await page.getByTestId(`pestana-informes-${id}`).click()
    await expect(page).toHaveURL(new RegExp(`#/informes/${ruta}$`))
    await expect(page.getByRole('region', { name: nombre })).toBeVisible()
  }
  await page.getByRole('heading', { name: 'Informes', level: 1 }).click()
  await page.keyboard.press('Escape')
  await expect(page).toHaveURL(/#\/$/)
})

test('asistente: pantalla propia de Gestión', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('#/asistente')
  await expect(page.getByRole('heading', { name: 'Asistente', level: 1 })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Asistente', exact: true })).toBeVisible()
})

test('Alt+Z sigue abriendo el informe de ventas como modal en la caja', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.keyboard.press('Alt+z')
  await expect(page.getByRole('dialog', { name: 'Informe de ventas' })).toBeVisible()
})

test('menú «Caja y cierres» en tres grupos y «Gestión» con Informes y Control', async ({ page }) => {
  await abrirEmparejada(page)
  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  const menu = page.getByTestId('menu-caja-y-cierres')
  await expect(menu).not.toContainText('Otros')
  await expect(page.getByTestId('menu-item-reimprimir-cierres')).toHaveText(/Cierres anteriores/)
  await expect(page.getByTestId('menu-item-ayuda')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Gestión' }).click()
  const gestion = page.getByTestId('barra-gestion')
  for (const n of ['Informes', 'Asistente']) await expect(gestion.getByRole('link', { name: n })).toBeVisible()
})
