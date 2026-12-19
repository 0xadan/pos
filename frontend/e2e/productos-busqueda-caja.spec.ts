// T-DIS-17 y T-DIS-20, RF-87: la lista de Gestión › Productos busca como la caja (tolerante a errores de tipeo),
// también con «Filtros» y con «Dados de baja», y trae la fila completa («Precio cambiado»).
// Producto propio con nombre al azar (se da de baja al final). Sin correr todavía.
import { expect, test } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const SUFIJO = Math.random().toString(36).slice(2, 7)
const NOMBRE = `Yerba Tolerante ${SUFIJO}`

test('la lista encuentra «Yerba» tecleando «yrba», con filtros y entre los dados de baja', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 450_000 })
  let deBaja = false
  try {
    await page.goto('/#/productos')
    await page.getByLabel('Buscar productos').fill(`yrba tolerante ${SUFIJO}`)
    const fila = page.getByTestId('producto-fila').filter({ hasText: NOMBRE })
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText('$4.500')
    // T-DIS-20: la fila que entra solo por tolerancia trae su fecha de precio, y el contador vuelve.
    await expect(fila).toContainText('hoy')
    await expect(page.getByTestId('subtitulo-gestion')).toHaveText(/^1 producto( · \d+ grupos? de precio)?$/) // T-DIS-23: con grupos el subtítulo los suma

    // Con un filtro de «Filtros» sigue encontrando; con el rubro equivocado, no.
    await page.getByRole('button', { name: 'Filtros' }).click()
    const filtros = page.getByTestId('filtros-productos')
    await filtros.getByLabel('Rubro').selectOption({ label: 'Almacén' })
    await expect(fila).toHaveCount(1)
    await filtros.getByLabel('Rubro').selectOption({ label: 'Fiambrería' })
    await expect(fila).toHaveCount(0)
    await filtros.getByRole('button', { name: 'Limpiar' }).click()
    await expect(fila).toHaveCount(1)

    // Dado de baja: sale de «Todos» y aparece, con el mismo texto mal tipeado, en «Dados de baja».
    expect((await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
    deBaja = true
    await page.getByRole('radio', { name: 'Dados de baja' }).click()
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText('De baja')
    await page.getByRole('radio', { name: 'Todos' }).click()
    await expect(fila).toHaveCount(0)
  } finally {
    if (!deBaja) await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
  }
})
