// T-DIS-03 Tanda 6: el cobro de cuenta (Alt+W) en el diseño «Mostrador». RF-21, RF-44, RN-15, ADR 0028, @PC-1.
// Solo presentación: se conservan campos, desplegables (cc-medio, cc-cuenta), cobro-cc-vuelto y cobro-cc-resultado.
// Contrato de pantalla que asume la spec (ModalCobroCC.svelte sobre MarcoCobro):
//   - ✕ del marco (data-testid="marco-cobro-cerrar") vuelve a la caja.
//   - Tarjeta del cliente (data-testid="cc-cliente-tarjeta") con iniciales, nombre y «Debe $…» (cc-cliente-debe).
//   - «Monto a cobrar» grande (≥ 56 px de alto, letra ≥ 32 px).
//   - Pie: botón verde data-testid="cobro-cc-confirmar" con el monto (cobro-cc-total) adentro.
//   - Los <kbd> están ocultos sin Alt y visibles con Alt mantenido.
//   - Controles visibles ≥ 44 px.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, contarTonosError, escanearConLector, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000 })
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function clienteConDeuda(page: Page): Promise<number> {
  const total = 123_450
  await asegurarProducto(page, { nombre: 'Fiado diseño CC', precioCentavos: total, codigos: [{ codigo: '7798012345001' }] })
  const alta = await page.request.post('/api/clientes', con({ nombre: `Diseño CC ${Date.now()}`, limite_centavos: 2_000_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await escanearConLector(page, '7798012345001')
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: total }], imprimir: false }))
  expect(f.status(), await f.text()).toBe(200)
  return id
}

async function abrir(page: Page, vista: { width: number; height: number }) {
  await page.setViewportSize(vista)
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const id = await clienteConDeuda(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('Alt+w')
  const d = page.getByRole('dialog', { name: 'Cobro de cuenta corriente' })
  await expect(d).toBeVisible()
  await d.getByLabel('Cliente').selectOption(String(id))
  return d
}

for (const vista of [{ width: 1366, height: 768 }, { width: 1920, height: 1080 }]) {
  test(`cobro-cc-diseno ${vista.width}: marco, tarjeta del cliente, monto grande y botón verde con el monto`, async ({ page }) => {
    const d = await abrir(page, vista)
    await expect(d.getByTestId('marco-cobro-cerrar')).toBeVisible()
    const tarjeta = d.getByTestId('cc-cliente-tarjeta')
    await expect(tarjeta).toBeVisible()
    await expect(d.getByTestId('cc-cliente-debe')).toHaveText('Debe $1.234,50')
    await expect(d.getByText(/Saldo pendiente/)).toBeVisible()
    const monto = d.getByLabel('Monto a cobrar')
    const bm = (await monto.boundingBox())!
    expect(bm.height).toBeGreaterThanOrEqual(56)
    expect(await monto.evaluate((e) => parseFloat(getComputedStyle(e).fontSize))).toBeGreaterThanOrEqual(32)
    const boton = d.getByTestId('cobro-cc-confirmar')
    await expect(boton).toBeVisible()
    expect((await boton.boundingBox())!.height).toBeGreaterThanOrEqual(60)
    await expect(d.getByTestId('cobro-cc-total')).toHaveText('$1.234,50')
    await expect(boton).toHaveCSS('background-color', 'rgb(15, 127, 92)')
    // controles ≥ 44 px
    for (const loc of [d.locator('#cc-cliente'), d.getByTestId('cc-medio'), d.locator('#cc-nota'), d.getByTestId('marco-cobro-cerrar')]) {
      expect((await loc.boundingBox())!.height).toBeGreaterThanOrEqual(44)
    }
    const dentro = (await d.boundingBox())!
    expect(dentro.y + dentro.height).toBeLessThanOrEqual(vista.height)
    await d.getByTestId('marco-cobro-cerrar').click()
    await expect(d).toHaveCount(0)
  })
}

test('cobro-cc-diseno: atajos ocultos sin Alt, visibles con Alt y el cobro sigue por Enter', async ({ page }) => {
  const d = await abrir(page, { width: 1366, height: 768 })
  const kbd = d.getByTestId('cobro-cc-confirmar').locator('kbd')
  await expect(kbd).toBeHidden()
  await page.keyboard.down('Alt')
  await expect(kbd).toBeVisible()
  await page.keyboard.up('Alt')
  await expect(kbd).toBeHidden()
  // Efectivo recibido mayor que el monto: vuelto = 2.000 − 1.234,50 = 765,50.
  await d.getByLabel('Efectivo recibido').fill('2000')
  await expect(d.getByTestId('cobro-cc-vuelto')).toHaveText('$765,50')
  await page.keyboard.press('Enter')
  const res = d.getByTestId('cobro-cc-resultado')
  await expect(res).toBeVisible()
  await expect(res).toContainText('Cobro registrado')
  await expect(res).toContainText('Monto cobrado $1.234,50')
  await expect(res).toContainText('Efectivo recibido $2.000')
  await expect(res).toContainText('Vuelto $765,50')
  await expect(res).toContainText('Nuevo saldo $0')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})
