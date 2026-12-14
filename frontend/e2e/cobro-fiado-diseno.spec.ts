// T-DIS-05, tanda 6 (parte fiado): el panel de fiado como el lienzo (CobroFiado), relevamiento 15.1–15.3.
// RF-06, RF-21, RN-15, ADR 0028, @PC-1. Solo presentación: cifras de lib/cifrasFiado; el backend valida igual.
// Contrato de pantalla (cobro/PanelFiado.svelte):
//   - Rótulo «Cliente» (13 px, mayúsculas por CSS) en lugar del título «Fiado».
//   - Tarjeta del cliente (cobro-fiado-cliente): iniciales 48×48, nombre 20 px, «Límite $X» (14 px) o «Sin tope»,
//     y botón «Cambiar» de 48 px de alto (fuera del mixto).
//   - «Cambiar» abre «Asignar cliente» (el modal de W, sin backend nuevo); al elegir otro cliente o al salir con
//     Esc vuelve al cobro con Fiado elegido y las cifras del cliente que quedó asignado.
//   - Tres cifras de 26 px y banda verde de 15 px «✓ Dentro del límite. Le quedan $X.».
import { expect, test, type Locator, type Page } from '@playwright/test'
import { EAN_COCA, abrirEmparejada, asegurarCocaCola, asegurarTurnoAbierto, escanearConLector, limpiarTicketSiExiste } from './ayudas'
import { abrirCobroFiado, crearClienteFiado, dialogoCliente, dialogoCobro, elegirEnAsignar } from './ayudas-fiado'

const pesos = (c: number): string =>
  `$${Math.floor(c / 100).toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.')}${c % 100 === 0 ? '' : ',' + String(c % 100).padStart(2, '0')}`
const aCentavos = (t: string): number => {
  const m = /(\d[\d.]*)(?:,(\d{2}))?/.exec(t.replace(/\s/g, ''))!
  return Number(m[1].replace(/\./g, '')) * 100 + Number(m[2] ?? '0')
}
const px = (loc: Locator, prop: string) => loc.evaluate((el, p) => getComputedStyle(el).getPropertyValue(p), prop)

async function ticketConCoca(page: Page): Promise<number> {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  return aCentavos((await page.getByTestId('ticket-total').textContent()) ?? '')
}

test('fiado (lienzo): rótulo Cliente, Límite, botón Cambiar y medidas del lienzo', async ({ page }) => {
  const nombre = `Maria Lienzo ${Date.now()}`
  try {
    const total = await ticketConCoca(page)
    await crearClienteFiado(page, nombre, 5_000_000, 1_250_000)
    const d = await abrirCobroFiado(page, nombre)
    const panel = d.getByTestId('cobro-fiado')

    // 15.1: rótulo «Cliente», sin título «Fiado».
    const rotulo = panel.getByText('Cliente', { exact: true })
    await expect(rotulo).toBeVisible()
    expect(await px(rotulo, 'font-size')).toBe('13px')
    expect(await px(rotulo, 'text-transform')).toBe('uppercase')
    await expect(panel.getByRole('heading', { name: 'Fiado' })).toHaveCount(0)

    // 15.3: «Límite $50.000» (sin «de fiado:»).
    const tarjeta = d.getByTestId('cobro-fiado-cliente')
    await expect(tarjeta.getByText('Límite $50.000', { exact: true })).toBeVisible()
    await expect(tarjeta).not.toContainText('Límite de fiado')
    // 2.5 px del lienzo: Chromium lo dibuja de 2 px con DPR 1 (igual que el lienzo).
    expect(await px(tarjeta, 'border-top-width')).toMatch(/^2(\.5)?px$/)
    expect(await px(tarjeta.getByText(nombre, { exact: true }), 'font-size')).toBe('20px')
    expect(await px(tarjeta.getByText('Límite $50.000', { exact: true }), 'font-size')).toBe('14px')

    // 15.2: botón «Cambiar» de 48 px.
    const cambiar = tarjeta.getByRole('button', { name: 'Cambiar', exact: true })
    await expect(cambiar).toBeVisible()
    expect((await cambiar.boundingBox())!.height).toBe(48)

    // 15.4: cifras de 26 px y banda verde de 15 px.
    await expect(d.getByTestId('cobro-fiado-debe-hoy')).toHaveText('$12.500')
    await expect(d.getByTestId('cobro-fiado-esta-compra')).toHaveText(`+ ${pesos(total)}`)
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(1_250_000 + total))
    expect(await px(d.getByTestId('cobro-fiado-va-a-deber'), 'font-size')).toBe('26px')
    const banda = d.getByTestId('cobro-fiado-dentro')
    await expect(banda).toContainText(`Dentro del límite. Le quedan ${pesos(5_000_000 - 1_250_000 - total)}.`)
    expect(await px(banda, 'font-size')).toBe('15px')
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
  }
})

test('fiado (lienzo): «Cambiar» abre Asignar cliente y vuelve al fiado con el nuevo cliente', async ({ page }) => {
  const sufijo = Date.now()
  const primero = `Primero Cambiar ${sufijo}`
  const segundo = `Segundo Cambiar ${sufijo}`
  try {
    const total = await ticketConCoca(page)
    await crearClienteFiado(page, primero, 5_000_000, 1_250_000)
    await crearClienteFiado(page, segundo, 0, 300_000)
    let d = await abrirCobroFiado(page, primero)

    // Esc en Asignar cliente vuelve al fiado con el mismo cliente.
    await d.getByRole('button', { name: 'Cambiar', exact: true }).click()
    await expect(dialogoCliente(page)).toBeVisible()
    await expect(dialogoCobro(page)).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(dialogoCliente(page)).toHaveCount(0)
    d = dialogoCobro(page)
    await expect(d.getByTestId('cobro-fiado-cliente')).toContainText(primero)
    await expect(d.getByTestId('medio-fiado')).toHaveAttribute('aria-pressed', 'true')

    // Elegir otro cliente vuelve al fiado con sus cifras.
    await d.getByRole('button', { name: 'Cambiar', exact: true }).click()
    await elegirEnAsignar(page, segundo)
    d = dialogoCobro(page)
    await expect(d.getByTestId('cobro-fiado-cliente')).toContainText(segundo)
    await expect(d.getByTestId('cobro-fiado-cliente')).toContainText('Sin tope')
    await expect(d.getByTestId('medio-fiado')).toHaveAttribute('aria-pressed', 'true')
    await expect(d.getByTestId('cobro-fiado-debe-hoy')).toHaveText('$3.000')
    await expect(d.getByTestId('cobro-fiado-va-a-deber')).toHaveText(pesos(300_000 + total))
    await page.keyboard.press('Escape')
    await expect(d).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
  }
})
