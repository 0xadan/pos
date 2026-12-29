// Detalles de pantalla de la simulación del 2026-12-29 (FIX-20261229-simulacion-3, L6, L7 y L8). RF-06, RF-12, RF-40, RN-15.
import { expect, test } from '@playwright/test'
import { abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, escanearConLector, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const YERBA = '7798003000935'

test('RN-15, L7: en «Descuento o recargo» Tab y Shift+Tab no salen de la ventana', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Yerba detalles', precioCentavos: 300_000, codigos: [{ codigo: YERBA }] })
  await escanearConLector(page, YERBA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await page.getByTestId('boton-ajuste').click()
  const ventana = page.getByTestId('modal-ajuste')
  // El recargo no pide PIN: el último control es el redondo sin elegir, al que Tab no llega.
  await ventana.getByRole('tab', { name: 'Recargo' }).click()
  await ventana.getByTestId('ajuste-alcance-TOTAL').check()
  await expect(ventana.getByTestId('ajuste-pin')).toHaveCount(0)
  const adentro = (): Promise<boolean> => ventana.evaluate((v) => v.contains(document.activeElement))
  const visitados = new Set<string>()
  for (const tecla of ['Tab', 'Shift+Tab']) {
    for (let i = 0; i < 8; i++) {
      await page.keyboard.press(tecla)
      expect(await adentro(), `${tecla} ${i + 1}`).toBe(true)
      visitados.add(await page.evaluate(() => `${document.activeElement?.tagName}:${(document.activeElement as HTMLInputElement | null)?.type}`))
    }
  }
  expect([...visitados]).toEqual(expect.arrayContaining(['INPUT:radio']))
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

test('L8: «Ver más productos» lleva un solo espacio', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, { nombre: 'Yerba detalles', precioCentavos: 300_000, codigos: [{ codigo: YERBA }] })
  // Una página llena (500): se repite el primer producto con otro id.
  await page.route(/\/api\/productos(\?.*)?$/, async (r) => {
    if (r.request().method() !== 'GET') return r.fallback()
    const resp = await r.fetch()
    const lista = (await resp.json()) as Array<Record<string, unknown>>
    const llena = Array.from({ length: 500 }, (_, i) => lista[i] ?? { ...lista[0], id: 900_000 + i, nombre: `Relleno ${i}` })
    return r.fulfill({ response: resp, json: llena })
  })
  await page.goto('/#/productos')
  const boton = page.getByRole('button', { name: /^Ver más/ })
  await expect(boton).toBeVisible()
  // El hueco real entre las dos palabras, contra el de un espacio de la misma letra.
  const { hueco, espacio } = await boton.evaluate((b) => {
    const caminar = document.createTreeWalker(b, NodeFilter.SHOW_TEXT)
    const cajas: DOMRect[] = []
    for (let n = caminar.nextNode(); n !== null; n = caminar.nextNode()) {
      for (const m of (n.textContent ?? '').matchAll(/[^\s\u00a0]+/g)) {
        const r = document.createRange()
        r.setStart(n, m.index)
        r.setEnd(n, m.index + m[0].length)
        cajas.push(r.getBoundingClientRect())
      }
    }
    const lienzo = document.createElement('canvas').getContext('2d')!
    lienzo.font = getComputedStyle(b).font
    return { hueco: cajas[2].left - cajas[1].right, espacio: lienzo.measureText(' ').width }
  })
  expect(hueco).toBeLessThan(espacio * 1.5)
})
