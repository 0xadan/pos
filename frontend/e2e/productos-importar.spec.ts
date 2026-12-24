// RF-49: importador de StarPOS, paso «Revisar». No importa nada: solo previsualiza.
import { expect, test } from '@playwright/test'
import { abrirEmparejada } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

test('importar: sin código interno no cuenta como «Renumerado» y la explicación de cada fila se lee entera', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByRole('link', { name: 'Balanza e importar' }).or(page.getByRole('tab', { name: 'Balanza e importar' })).click()
  // Otras specs comparten el backend: código y nombre propios.
  const sufijo = String(Date.now()).slice(-9)
  const csv = ['referencia;nombre;barra;precio;categoria_nombre', `;Sin Codigo Interno ${sufijo};2999${sufijo};1500;General`, `CODIGO-LARGO-CON-LETRAS;Con Letras ${sufijo};;900;General`].join('\n')
  await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from(csv, 'utf-8') })
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByRole('button', { name: 'Seguir' }).click()
  const filas = page.getByTestId('importar-filas')
  await expect(filas.locator('tbody tr')).toHaveCount(2)
  // Sin código interno no hay código que haya cambiado; el que tenía letras, sí.
  await expect(filas.locator('tbody tr').first()).toContainText('Nuevo')
  await expect(filas.locator('tbody tr').nth(1)).toContainText(/Código nuevo: \d+/)
  // La explicación larga baja de renglón en vez de cortarse.
  for (const celda of await filas.locator('tbody td:last-child').all()) {
    expect(await celda.evaluate((td) => [td, ...td.querySelectorAll('span')].every((e) => e.scrollWidth <= e.clientWidth + 1))).toBe(true)
  }
  await test.info().attach('revisar', { body: await page.screenshot({ path: 'test-results/importar-revisar.png' }), contentType: 'image/png' })
})

// RF-49, RF-62 (F-Importar-resumen): los que la IA no supo van en la tabla sin marcar y la frase final dice cuántos.
test('importar: el resumen muestra la fila «No supo» y la frase de las sugerencias', async ({ page }) => {
  const resumen = { formato: {}, totales: { leidos: 1, nuevos: 1, existentes: 0, descartados: 0, con_error: 0 }, detalle: [] }
  await page.route('**/api/catalogo/importar/starpos/previsualizar', (r) => r.fulfill({ json: resumen }))
  await page.route('**/api/catalogo/importar/starpos', (r) => r.fulfill({ json: resumen }))
  await page.route('**/api/ia/categorizacion/sugerir', (r) =>
    r.fulfill({
      json: {
        sugerencias: [],
        sin_sugerencia: [{ producto_id: 1, nombre: 'BOLSA DE HIELO', motivo: 'sin_respuesta' }],
        siguiente_desde_id: null,
      },
    }),
  )
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByRole('link', { name: 'Balanza e importar' }).or(page.getByRole('tab', { name: 'Balanza e importar' })).click()
  const csv = 'nombre;precio\nBolsa de hielo;1500'
  await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from(csv, 'utf-8') })
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByTestId('importar-confirmar').click()
  const fila = page.getByTestId('importar-sin-sugerencia')
  await expect(fila).toContainText('BOLSA DE HIELO')
  await expect(fila).toContainText('No supo')
  await expect(fila.getByRole('checkbox')).not.toBeChecked()
  await expect(page.getByTestId('importar-frase-ia')).toHaveText(
    'La IA sugirió rubro, categoría y marca para 0 productos; 1 quedó sin sugerencia y va a «General».',
  )
})
