// RNF-02 (medir RAM con un ticket de 50 ítems y la conexión en vivo abierta)
// y RNF-01 solo como dato orientativo (tiempo hasta pintar al agregar con +;
// no se asierta el valor). Hueco 1a: ticket simulado. Plan T-PC1-08 (b),
// "prueba-ram: 50 ítems y WS". T-PC1-08 (b).
//
// Contrato de la pantalla (views/PruebaRam.svelte) que asume la spec:
//   - Una fila por ítem con data-item="<n>"; la destacada con data-destacado="true".
//   - data-testid="total" con el total ya formateado de ticketSimulado.ts.
//   - Indicador de conexión ("Conectado") visible: el WS queda abierto.
//   - Tecla "+" agrega un ítem y muestra data-testid="tiempo-pintado" con "<número> ms".
import { expect, test } from '@playwright/test'
import { ticketInicial } from '../src/lib/ticketSimulado'
import { TXT_CONECTADO, abrirEmparejada } from './ayudas'

test('prueba-ram: 50 ítems y WS', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/prueba-ram')

  const inicial = ticketInicial()
  const filas = page.locator('[data-item]')
  await expect(filas).toHaveCount(50)
  await expect(page.locator('[data-item="1"]')).toContainText(inicial.items[0].descripcion)
  await expect(page.locator('[data-item="50"]')).toContainText(inicial.items[49].importe)
  await expect(page.getByTestId('total')).toHaveText(inicial.total)
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()

  // El último ítem es el destacado (y solo ese).
  await expect(page.locator('[data-destacado="true"]')).toHaveCount(1)
  await expect(page.locator('[data-item="50"]')).toHaveAttribute('data-destacado', 'true')

  // + agrega la fila 51, la destaca y muestra el tiempo hasta pintar.
  await page.keyboard.press('NumpadAdd')
  await expect(filas).toHaveCount(51)
  await expect(page.locator('[data-item="51"]')).toHaveAttribute('data-destacado', 'true')
  await expect(page.locator('[data-destacado="true"]')).toHaveCount(1)
  await expect(page.getByTestId('tiempo-pintado')).toHaveText(/\d+([.,]\d+)? ms/)

  // El + del teclado principal (key "+" con Shift en teclado de EE. UU.) también.
  await page.keyboard.press('Shift+Equal')
  await expect(filas).toHaveCount(52)
})
