// RN-15 RN-21 (auditoría 2026-12-26, F-011 / U-076 y N-03): una lectura del lector nunca se manda como PIN. Hoy y la
// pantalla de emparejar no tenían instalada la detección del lector: la ráfaga quedaba escrita en el campo del PIN y su
// Enter lo enviaba. Cada lectura contaba como un PIN malo; a las 5, el PIN del Dueño quedaba bloqueado 5 minutos.
import { expect, test } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, duenoSinVerificar, escanearConLector } from './ayudas'

test.use({ actionTimeout: 15_000 })

const CODIGO = '7790001234567'

test('F-011: en Hoy › «Efectivo en el cajón», una lectura del lector no se manda como PIN', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await duenoSinVerificar(page)
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && /efectivo-en-cajon/.test(r.url())) pedidos.push(r.postData() ?? '')
  })
  await page.goto('/#/hoy')
  await page.reload()
  await page.getByTestId('hoy-cajon').getByTestId('hoy-cajon-ver').click()
  const ventana = page.getByTestId('ventana-hoy-cajon')
  const pin = ventana.getByLabel('PIN del Dueño')
  await expect(pin).toBeFocused()

  await escanearConLector(page, CODIGO)
  await expect(page.getByText('En esta pantalla no se puede escanear.')).toBeVisible()
  await expect(pin).toHaveValue('')
  await expect(ventana).toBeVisible()
  await expect(ventana.getByRole('alert')).toHaveCount(0)
  await page.waitForTimeout(400)
  expect(pedidos).toEqual([])
})

test('N-03: en la pantalla de emparejar, una lectura del lector no se manda como PIN', async ({ browser }) => {
  const contexto = await browser.newContext()
  const page = await contexto.newPage()
  try {
    const pedidos: string[] = []
    page.on('request', (r) => {
      if (r.method() === 'POST' && /\/api\/sesion\/emparejar$/.test(r.url())) pedidos.push(r.postData() ?? '')
    })
    await page.goto(`${ORIGEN}/`)
    const pin = page.getByLabel('PIN')
    await expect(pin).toBeFocused()

    await escanearConLector(page, CODIGO)
    await expect(page.getByText('En esta pantalla no se puede escanear.')).toBeVisible()
    await expect(pin).toHaveValue('')
    await page.waitForTimeout(400)
    expect(pedidos).toEqual([])
    await expect(page.getByRole('heading', { name: 'Emparejar esta pantalla' })).toBeVisible()
  } finally {
    await contexto.close()
  }
})

// Revisión de la Tanda 4: Primer uso también pide el PIN del Dueño (cuentas, Mercado Pago, cajero) y no tenía el lector.
test('N-03: en Primer uso, una lectura del lector se ignora con aviso', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/primer-uso/1')
  await page.reload()
  await expect(page.getByRole('heading').first()).toBeVisible()
  await page.waitForTimeout(500)
  await escanearConLector(page, CODIGO)
  await expect(page.getByText('En esta pantalla no se puede escanear.')).toBeVisible()
})
