// T-DIS-15: la caja no depende del cursor (RN-15). Con el foco en el fondo de la pantalla (no en Código):
//   - lo que se escribe a mano entra igual: el multiplicador «4*», los dígitos de un código y Enter;
//   - una lectura sigue sumando; «M» + nombre abre la Búsqueda y escribe en el buscador;
//   - un campo de otro panel no pierde su foco (no se roba).
// Sin correr en la tanda (se corre con make test-e2e SPEC=e2e/caja-foco.spec.ts).
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  PRODUCTO_YERBA_PLAYADITO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
} from './ayudas'

/** Clic en el fondo de la caja (una zona sin función) para sacar el foco de Código. */
async function clicEnElFondo(page: Page): Promise<void> {
  await page.mouse.click(2, 400)
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  expect(await page.evaluate(() => document.activeElement?.tagName)).toBe('BODY')
}

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
})

test.afterEach(async ({ page }) => {
  await limpiarTicketSiExiste(page)
})

test('foco: un clic en el fondo devuelve el foco a Código', async ({ page }) => {
  await page.mouse.click(2, 400)
  await expect(page.getByLabel('Código')).toBeFocused()
})

test('foco: con el foco en el fondo, «4*» + código + Enter suma 4', async ({ page }) => {
  await clicEnElFondo(page)
  // Persona: más lento que lector_umbral_ms; los caracteres tienen que llegar a Código sin foco previo.
  await page.keyboard.type('4*', { delay: 120 })
  await expect(page.getByLabel('Código')).toBeFocused()
  await teclearHumano(page.getByLabel('Código'), EAN_COCA)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('4')
})

test('foco: dígitos, Enter y lectura con el foco en el fondo suman sin duplicar teclas', async ({ page }) => {
  await clicEnElFondo(page)
  await page.keyboard.type('2*', { delay: 120 })
  await expect(page.getByLabel('Código')).toBeFocused()
  await clicEnElFondo(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('2')
})

test('foco: «M» + nombre con el foco en el fondo abre la Búsqueda y escribe en el buscador', async ({ page }) => {
  await asegurarProducto(page, PRODUCTO_YERBA_PLAYADITO)
  await clicEnElFondo(page)
  await page.keyboard.press('m')
  const buscador = page.getByTestId('panel-busqueda').getByLabel('Buscar')
  await expect(buscador).toBeFocused()
  await clicEnElFondo(page)
  await page.keyboard.type('playadito', { delay: 120 })
  await expect(buscador).toHaveValue('playadito')
  await expect(page.getByTestId('resultado-busqueda')).toHaveCount(1)
})

test('foco: el foco vuelve a Código al volver a la ventana', async ({ page }) => {
  await clicEnElFondo(page)
  await page.evaluate(() => window.dispatchEvent(new Event('focus')))
  await expect(page.getByLabel('Código')).toBeFocused()
})

test('foco: con un modal abierto no se roba el foco (RN-15)', async ({ page }) => {
  await page.keyboard.press('v')
  const modal = page.getByRole('dialog')
  await expect(modal).toBeVisible()
  await page.mouse.click(2, 400)
  await page.keyboard.type('12', { delay: 120 })
  await expect(modal.getByLabel('Código')).toHaveValue('12')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})
