// T-DIS-17, RF-87: la lista de Gestión › Productos busca como la caja (tolerante a errores de tipeo).
// Producto propio con nombre al azar (se da de baja al final). Sin correr todavía.
import { expect, test } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const SUFIJO = Math.random().toString(36).slice(2, 7)
const NOMBRE = `Yerba Tolerante ${SUFIJO}`

test('la lista encuentra «Yerba» tecleando «yrba» (error de tipeo)', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 450_000 })
  try {
    await page.goto('/#/productos')
    await page.getByLabel('Buscar productos').fill(`yrba tolerante ${SUFIJO}`)
    const fila = page.getByTestId('producto-fila').filter({ hasText: NOMBRE })
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText('$4.500')
  } finally {
    await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
  }
})
