// M6 (simulación 2026-12-29) RN-22 @PC-1: si el ticket cambió en otra pestaña, cobrar no cobra: la caja relee el ticket,
// avisa y espera que se confirme de nuevo con el total que se ve. Backend con adaptadores falsos.
import { expect, test, type Page } from '@playwright/test'
import {
  TESTID_CONFIRMAR_COBRO, TITULO_COBRO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, elegirMedio, escanearConLector,
  esperarConectada, limpiarTicketSiExiste,
} from './ayudas'

test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const ACEITE = '7798003000911'
const FIDEOS = '7798003000928'

async function conDosPestanas(page: Page): Promise<Page> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Aceite dos pestañas', precioCentavos: 1_280_000, codigos: [{ codigo: ACEITE }] })
  await asegurarProducto(page, { nombre: 'Fideos dos pestañas', precioCentavos: 400_000, codigos: [{ codigo: FIDEOS }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await escanearConLector(page, ACEITE)
  await expect(page.getByTestId('ticket-total')).toHaveText('$12.800')
  const otra = await page.context().newPage()
  await otra.goto('/')
  await esperarConectada(otra)
  await expect(otra.getByTestId('ticket-total')).toHaveText('$12.800')
  return otra
}

async function abrirCobroEnEfectivo(page: Page) {
  await page.bringToFront()
  await page.waitForTimeout(200)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  await page.waitForTimeout(200)
  await page.keyboard.press('j')
  return modal
}

test('M6: con otro producto cargado en otra pestaña, avisa, muestra el total nuevo y no cobra solo', async ({ page }) => {
  const otra = await conDosPestanas(page)
  await escanearConLector(otra, FIDEOS)
  await expect(otra.getByTestId('ticket-total')).toHaveText('$16.800')

  let cobros = 0
  page.on('request', (r) => {
    if (r.url().endsWith('/api/caja/ticket/cobrar')) cobros++
  })
  const modal = await abrirCobroEnEfectivo(page)
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modal).toContainText('El ticket cambió. Revisá el total y cobrá de nuevo.')
  await expect(modal).toContainText('$16.800')
  await page.waitForTimeout(500)
  expect(cobros).toBe(1)

  // Se sale, se ve el ticket entero y se cobra con el total nuevo.
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$16.800')
  await abrirCobroEnEfectivo(page)
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modal).toHaveCount(0)
  expect(cobros).toBe(2)
})

test('M6: si en la otra pestaña ya se cobró, cierra el cobro, avisa y la caja queda libre', async ({ page }) => {
  const otra = await conDosPestanas(page)
  const modalOtra = await abrirCobroEnEfectivo(otra)
  await otra.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modalOtra).toHaveCount(0)

  const modal = await abrirCobroEnEfectivo(page)
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByText('Ese ticket ya no está abierto', { exact: false })).toBeVisible()
  await escanearConLector(page, FIDEOS)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.000')
  await limpiarTicketSiExiste(page)
})

test('M6: si la otra pestaña ya cobró y empezó otro ticket, cierra el cobro: no sigue con los datos del cliente anterior', async ({ page }) => {
  const otra = await conDosPestanas(page)
  const modalOtra = await abrirCobroEnEfectivo(otra)
  await otra.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modalOtra).toHaveCount(0)
  await escanearConLector(otra, FIDEOS)
  await expect(otra.getByTestId('ticket-total')).toHaveText('$4.000')

  const modal = await abrirCobroEnEfectivo(page)
  await page.getByTestId(TESTID_CONFIRMAR_COBRO).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByText('Ese ticket ya no está abierto', { exact: false })).toBeVisible()
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.000')
  await limpiarTicketSiExiste(page)
})
