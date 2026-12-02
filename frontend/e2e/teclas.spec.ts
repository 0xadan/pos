// CP-46 "Atajos capturados" (parte automatizable) y RNF-16: en #/prueba-teclas
// cada tecla de teclado/teclasVerificar.ts llega a la página y queda tildada;
// F5 y Ctrl+R no recargan; el clic derecho y Ctrl+rueda quedan cancelados.
// Plan T-PC1-08 (b), "teclas: llegan a la página". NO prueba los atajos del
// navegador en kiosco ni los del escritorio (Cinnamon): las teclas que manda
// Playwright no pasan por los atajos del navegador. Eso es [Persona] (P-2/P-3,
// ADR 0001). T-PC1-08 (b).
//
// Contrato de la pantalla (views/PruebaTeclas.svelte) que asume la spec:
//   - Título "Verificación de teclas".
//   - Una fila por tecla de TECLAS con data-tecla="<id>" y
//     data-estado="pendiente" | "recibida" (tilda al recibir el keydown).
//   - Una fila por gesto de GESTOS con data-gesto="<id>" (se tildan a mano).
//   - data-testid="ultima-tecla": muestra key, code y modificadores de la última.
//   - Indicador de conexión ("Conectado") en el encabezado.
import { expect, test, type Page } from '@playwright/test'
import { GESTOS, TECLAS, type TeclaVerificar } from '../src/teclado/teclasVerificar'
import { TXT_CONECTADO, abrirEmparejada } from './ayudas'

// Tecla de Playwright para cada key (las que no son un nombre válido tal cual).
const NOMBRE_PW: Record<string, string> = { ' ': 'Space', '+': 'NumpadAdd', '-': 'Minus', '*': 'NumpadMultiply', ',': 'Comma', '.': 'Period' }

function combinacion(t: TeclaVerificar): string {
  if (t.tecla === 'Alt') return 'Alt'
  const mods = [t.ctrl ? 'Control' : '', t.alt ? 'Alt' : '', t.shift ? 'Shift' : ''].filter(Boolean)
  return [...mods, NOMBRE_PW[t.tecla] ?? t.tecla].join('+')
}

function fila(page: Page, id: string) {
  return page.locator(`[data-tecla="${id.replace(/["\\]/g, '\\$&')}"]`)
}

async function abrirPrueba(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto('/#/prueba-teclas')
  await expect(page.getByRole('heading', { name: 'Verificación de teclas' })).toBeVisible()
  // Revisión ronda 1, ítem 4: indicador de conexión en el encabezado.
  await expect(page.locator('header').getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
}

test('teclas: llegan a la página', async ({ page }) => {
  await abrirPrueba(page)
  await expect(page.locator('[data-tecla]')).toHaveCount(TECLAS.length)
  for (const g of GESTOS) await expect(page.locator(`[data-gesto="${g.id}"]`)).toHaveCount(1)
  for (const t of TECLAS) await expect(fila(page, t.id), t.id).toHaveAttribute('data-estado', 'pendiente')

  // Marca en window: si la página se recarga, desaparece.
  await page.evaluate(() => {
    ;(window as unknown as { __marcaT08?: number }).__marcaT08 = 8
  })
  let recargas = 0
  page.on('load', () => recargas++)

  for (const t of TECLAS) {
    await page.keyboard.press(combinacion(t))
    await expect(fila(page, t.id), `${t.id} (${combinacion(t)})`).toHaveAttribute('data-estado', 'recibida')
  }

  expect(await page.evaluate(() => (window as unknown as { __marcaT08?: number }).__marcaT08)).toBe(8)
  expect(recargas).toBe(0)
  await expect(page.getByRole('heading', { name: 'Verificación de teclas' })).toBeVisible()
})

test('teclas: muestra la última tecla con key, code y modificadores', async ({ page }) => {
  await abrirPrueba(page)
  const ultima = page.getByTestId('ultima-tecla')
  await page.keyboard.press('F3')
  await expect(ultima).toContainText('F3')
  await page.keyboard.press('Alt+e')
  await expect(ultima).toContainText('KeyE')
  await expect(ultima).toContainText('Alt')
})

test('teclas: F5 y Ctrl+R cancelados, letras no; la página no se recarga', async ({ page }) => {
  await abrirPrueba(page)
  // Oyente en burbuja agregado después del bloqueo (que está en captura): ve
  // si el evento ya llegó cancelado.
  await page.evaluate(() => {
    const w = window as unknown as { __cancelada: Record<string, boolean> }
    w.__cancelada = {}
    window.addEventListener('keydown', (e) => {
      if (e.key === 'Control' || e.key === 'Shift') return // keydown de la modificadora sola
      w.__cancelada[`${e.ctrlKey ? 'Ctrl+' : ''}${e.key}`] = e.defaultPrevented
    })
    ;(window as unknown as { __marcaT08?: number }).__marcaT08 = 8
  })
  await page.keyboard.press('F5')
  await page.keyboard.press('Control+r')
  await page.keyboard.press('F12')
  await page.keyboard.press('a')
  // Revisión ronda 1, ítems 2 y 3.
  await page.keyboard.press('Control+Shift+Delete')
  await page.keyboard.press('Control+Tab')
  await page.keyboard.press('Control+l')
  const cancelada = await page.evaluate(() => (window as unknown as { __cancelada: Record<string, boolean> }).__cancelada)
  expect(cancelada).toEqual({ F5: true, 'Ctrl+r': true, F12: true, a: false, 'Ctrl+Delete': true, 'Ctrl+Tab': true, 'Ctrl+l': true })
  expect(await page.evaluate(() => (window as unknown as { __marcaT08?: number }).__marcaT08)).toBe(8)
})

test('teclas: clic derecho y Ctrl+rueda cancelados', async ({ page }) => {
  await abrirPrueba(page)
  await page.evaluate(() => {
    const w = window as unknown as { __ctx?: boolean; __rueda?: boolean }
    window.addEventListener('contextmenu', (e) => {
      w.__ctx = e.defaultPrevented
    })
    window.addEventListener('wheel', (e) => {
      if (e.ctrlKey) w.__rueda = e.defaultPrevented
    })
  })
  const titulo = page.getByRole('heading', { name: 'Verificación de teclas' })
  await titulo.click({ button: 'right' })
  await titulo.hover()
  await page.keyboard.down('Control')
  await page.mouse.wheel(0, -200)
  await page.keyboard.up('Control')
  await expect.poll(() => page.evaluate(() => (window as unknown as { __ctx?: boolean }).__ctx)).toBe(true)
  await expect.poll(() => page.evaluate(() => (window as unknown as { __rueda?: boolean }).__rueda)).toBe(true)
})
