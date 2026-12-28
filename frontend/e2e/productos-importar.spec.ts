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

// RF-49 (M175): lo que en StarPOS pedía el precio y lo que viene en $0 se avisa antes de importar y en el resumen, con
// enlace a la ficha; al volver de la ficha el resumen sigue ahí.
test('importar: lo que hay que revisar se ve en «Revisar» y en el resumen, con enlace a cada ficha', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByRole('link', { name: 'Balanza e importar' }).or(page.getByRole('tab', { name: 'Balanza e importar' })).click()
  const s = String(Date.now()).slice(-9)
  const comunes = Array.from({ length: 100 }, (_, i) => `;Comun ${i} ${s};;900;NORMAL`)
  const csv = ['referencia;nombre;barra;precio;tipo', ...comunes, `;Alimento Gato ${s};;250;PRECIO-LIBRE`, `;Sin Precio ${s};;0;NORMAL`].join('\n')
  await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from(csv, 'utf-8') })
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByRole('button', { name: 'Seguir' }).click()
  // Van primero, aunque estén al final de un archivo largo.
  const filas = page.getByTestId('importar-filas').locator('tbody tr')
  await expect(filas.nth(0)).toContainText('En StarPOS pedía el precio al vender: acá queda con precio fijo')
  await expect(filas.nth(1)).toContainText('Está en $0: cargale el precio')
  await expect(page.getByTestId('importar-cuenta-revisar')).toHaveText('2')
  await test.info().attach('revisar', { body: await page.screenshot({ path: 'test-results/importar-para-revisar.png' }), contentType: 'image/png' })

  await page.getByTestId('importar-confirmar').click()
  const panel = page.getByTestId('importar-para-revisar')
  await expect(panel).toContainText('Para revisar · 2')
  await expect(panel).toContainText('Está en $0: cargale el precio')
  await test.info().attach('resumen', { body: await page.screenshot({ path: 'test-results/importar-resumen-revisar.png' }), contentType: 'image/png' })
  await panel.getByRole('link', { name: `Alimento Gato ${s}` }).click()
  await expect(page).toHaveURL(/#\/productos\/\d+$/)
  await expect(page.getByLabel('Nombre', { exact: true })).toHaveValue(`Alimento Gato ${s}`)
  await page.goBack()
  await expect(panel).toContainText(`Sin Precio ${s}`)
})

// RF-49 (M177): lo que no entra va primero en «Revisar» y el resumen dice cuáles son y por qué; «Revisar los N» de los
// primeros pasos vuelve a ese resumen y, si ya no está, dice cómo verlos.
test('importar: las filas que no entran se ven con su motivo, también desde los primeros pasos', async ({ page }) => {
  await page.route('**/api/primer-uso/terminado', (r) => r.fulfill({ status: 204 }))
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByRole('link', { name: 'Balanza e importar' }).or(page.getByRole('tab', { name: 'Balanza e importar' })).click()
  const s = String(Date.now()).slice(-9)
  const comunes = Array.from({ length: 100 }, (_, i) => `;Bueno ${i} ${s};;900;NORMAL`)
  const csv = ['referencia;nombre;barra;precio;tipo', ...comunes, `;En Cero ${s};;0;NORMAL`, `;Tipo Raro ${s};;500;RARO`].join('\n')
  await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from(csv, 'utf-8') })
  await page.getByRole('button', { name: 'Seguir' }).click()
  await page.getByRole('button', { name: 'Seguir' }).click()
  const filas = page.getByTestId('importar-filas').locator('tbody tr')
  await expect(filas.nth(0)).toContainText(`Tipo Raro ${s}`)
  await expect(filas.nth(1)).toContainText(`En Cero ${s}`)

  await page.getByTestId('importar-confirmar').click()
  const panel = page.getByTestId('importar-no-entraron')
  await expect(panel).toContainText('No entraron · 1')
  await expect(panel.locator('tbody tr')).toHaveText(/^103\s*Tipo Raro \d+\s*Tipo de producto desconocido/)
  await test.info().attach('resumen', { body: await page.screenshot({ path: 'test-results/importar-no-entraron.png' }), contentType: 'image/png' })

  await page.getByRole('button', { name: 'Terminar' }).click()
  await page.goto('/#/primer-uso/4')
  const aviso = page.getByTestId('primer-starpos-resultado')
  await aviso.getByRole('button', { name: 'Revisar los 2' }).click()
  await expect(panel).toContainText(`Tipo Raro ${s}`)

  // Al reabrir el programa el resumen ya no está: no se ofrece un botón que abre el importador vacío.
  await page.goto('/#/primer-uso/4')
  await page.reload()
  await expect(aviso).toContainText('Para verlos, elegí de nuevo el archivo')
  await expect(aviso.getByRole('button', { name: /Revisar los/ })).toHaveCount(0)
})

// Propuesta 0160, punto 11 (U-033): la IA se pregunta solo en la llave del paso 2, y lo que viaja al importar es lo mismo
// con la llave prendida o apagada.
test('importar: la llave de la IA no cambia lo que se manda al importar', async ({ page }) => {
  const resumen = { formato: {}, totales: { leidos: 1, nuevos: 1, existentes: 0, descartados: 0, con_error: 0 }, detalle: [] }
  const enviados: string[] = []
  await page.route('**/api/catalogo/importar/starpos/previsualizar', (r) => r.fulfill({ json: resumen }))
  await page.route('**/api/catalogo/importar/starpos', (r) => {
    enviados.push(/name="opciones"\r\n\r\n([^\r]*)/.exec(r.request().postData() ?? '')?.[1] ?? '')
    return r.fulfill({ json: resumen })
  })
  await page.route('**/api/ia/categorizacion/sugerir', (r) => r.fulfill({ json: { sugerencias: [], sin_sugerencia: [], siguiente_desde_id: null } }))
  await abrirEmparejada(page)
  for (const apagar of [false, true]) {
    await page.goto('/#/productos')
    await page.reload()
    await page.getByRole('link', { name: 'Balanza e importar' }).or(page.getByRole('tab', { name: 'Balanza e importar' })).click()
    await page.getByTestId('importar-archivo').setInputFiles({ name: 'productos.csv', mimeType: 'text/csv', buffer: Buffer.from('nombre;precio\nBolsa de hielo;1500', 'utf-8') })
    await page.getByRole('button', { name: 'Seguir' }).click()
    await expect(page.getByText('Manda solo los nombres a Gemini.')).toBeVisible()
    if (apagar) await page.getByTestId('importar-llave-ia').click()
    await page.getByRole('button', { name: 'Seguir' }).click()
    await expect(page.getByTestId('importar-ia')).toHaveCount(0)
    await page.getByTestId('importar-confirmar').click()
    await expect.poll(() => enviados.length).toBe(apagar ? 2 : 1)
  }
  expect(enviados[0]).toContain('"actualizar_existentes":false')
  expect(enviados[1]).toBe(enviados[0])
})
