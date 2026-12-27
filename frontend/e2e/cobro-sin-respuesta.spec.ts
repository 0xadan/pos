// RF-06 RF-31 @PC-1 (auditoría 2026-12-26, F-006 / U-060): si la respuesta de un cobro no vuelve, la caja no queda
// trabada. A los 20 segundos «Registrando el cobro…» ofrece «Salir y revisar en Ventas»: el pedido no se corta, la caja
// relee el ticket, avisa y abre Ventas. El cobro no se repite solo; si la respuesta llega después, la venta se anuncia.
// Backend con adaptadores falsos; la respuesta del cobro se retiene en la página.
import { expect, test } from '@playwright/test'
import {
  TESTID_CONFIRMAR_COBRO, TITULO_COBRO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, elegirMedio, escanearConLector,
  limpiarTicketSiExiste,
} from './ayudas'

test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const EAN = '7798003000614'

test('F-006: un cobro sin respuesta deja salir a Ventas sin cobrar dos veces, y se anuncia si la respuesta llega', async ({ page }) => {
  test.setTimeout(120_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Fideos sin respuesta', precioCentavos: 430_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()

  // El pedido llega al backend y se cobra; la respuesta queda retenida hasta que la prueba la suelta.
  let pedidos = 0
  let soltar!: () => void
  const retenida = new Promise<void>((ok) => (soltar = ok))
  await page.route('**/api/caja/ticket/cobrar', async (ruta) => {
    pedidos++
    const respuesta = await ruta.fetch()
    await retenida
    await ruta.fulfill({ response: respuesta })
  })

  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.300')
  await page.waitForTimeout(200)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  await page.waitForTimeout(200)
  await page.keyboard.press('j')
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()

  // Mientras está en el plazo, no hay salida: es lo normal de un cobro lento.
  await expect(modal.getByTestId('cobro-registrando')).toBeVisible()
  await expect(modal.getByTestId('cobro-soltar')).toHaveCount(0)
  await expect(modal.getByTestId('cobro-tarda')).toHaveCount(0)

  // Pasado el plazo dice qué hacer y ofrece salir.
  const salir = modal.getByTestId('cobro-soltar')
  await expect(salir).toBeVisible({ timeout: 30_000 })
  await expect(modal.getByTestId('cobro-tarda')).toContainText('mirá en Ventas si esta venta ya quedó cobrada')
  // Se llega con el teclado: el botón toma el foco al aparecer.
  await expect(salir).toBeFocused()
  await page.keyboard.press('Enter')

  // La caja queda libre, avisa y abre Ventas, donde la venta ya figura. No salió un segundo cobro.
  await expect(modal).toHaveCount(0)
  const ventas = page.getByRole('dialog', { name: 'Ventas' })
  await expect(ventas).toBeVisible()
  await expect(ventas).toContainText('$4.300')
  await expect(page.getByText('No llegó la respuesta del cobro.')).toBeVisible()
  expect(pedidos).toBe(1)
  const t = (await (await page.request.get('/api/caja/ticket')).json()) as { venta: { items: unknown[] } | null }
  expect(t.venta === null || t.venta.items.length === 0).toBe(true)

  // La respuesta llega tarde: la venta se anuncia como cobrada y el aviso de duda se va.
  soltar()
  await page.keyboard.press('Escape')
  await expect(ventas).toHaveCount(0)
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$4.300', { timeout: 15_000 })
  await expect(page.getByText('No llegó la respuesta del cobro.')).toHaveCount(0)
  expect(pedidos).toBe(1)
  await limpiarTicketSiExiste(page)
})
