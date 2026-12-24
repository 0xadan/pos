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
  await expect(filas.locator('tbody tr').nth(1)).toContainText('Renumerado: CODIGO-LARGO-CON-LETRAS')
  // La explicación larga baja de renglón en vez de cortarse.
  for (const celda of await filas.locator('tbody td:last-child').all()) {
    expect(await celda.evaluate((td) => [td, ...td.querySelectorAll('span')].every((e) => e.scrollWidth <= e.clientWidth + 1))).toBe(true)
  }
  await test.info().attach('revisar', { body: await page.screenshot({ path: 'test-results/importar-revisar.png' }), contentType: 'image/png' })
})
