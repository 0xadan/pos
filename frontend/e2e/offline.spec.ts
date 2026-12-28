// RNF-03 y offline primero (CLAUDE.md; S5: la PC no tiene internet garantizada) y CSP
// (plan T-PC1-08 a, "Frontend servido por el backend"): todas las peticiones
// van al propio backend (127.0.0.1, puerto de ayudas.ts), sin CDN ni fuentes web; ninguna
// violación de CSP ni error de consola. T-PC1-08 (a).
import { expect, test } from '@playwright/test'
import { ORIGEN, ORIGEN_WS, abrirEmparejada, asegurarTurnoAbierto, esperarConectada, EAN_COCA, asegurarCocaCola, escanearConLector, limpiarTicketSiExiste } from './ayudas'

test('offline: solo mismo origen', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })
  page.on('websocket', (ws) => {
    if (!ws.url().startsWith(ORIGEN_WS + '/')) ajenas.push(ws.url())
  })
  const erroresConsola: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') erroresConsola.push(m.text())
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  await page.addInitScript(() => {
    const w = window as unknown as { __violacionesCSP: string[] }
    w.__violacionesCSP = []
    document.addEventListener('securitypolicyviolation', (e) => {
      w.__violacionesCSP.push(`${e.violatedDirective} ${e.blockedURI}`)
    })
  })

  // Sin internet: cualquier pedido fuera del backend falla.
  await page.route((url) => !url.href.startsWith(ORIGEN + '/'), (r) => r.abort('internetdisconnected'))

  await abrirEmparejada(page)
  await page.reload()
  await esperarConectada(page)

  const resp = await page.request.get('/')
  expect(resp.headers()['content-security-policy']).toContain("default-src 'self'")
  expect(resp.headers()['content-security-policy']).toContain(`connect-src 'self' ${ORIGEN_WS}`)

  expect(ajenas).toEqual([])
  expect(await page.evaluate(() => (window as unknown as { __violacionesCSP: string[] }).__violacionesCSP)).toEqual([])
  // Sin errores de consola (incluye 404 de recursos, p. ej. un favicon que falte).
  expect(erroresConsola).toEqual([])

  // T-DIS-07 (ADR 0076): la única @font-face es Inter, empaquetada (mismo origen: los pedidos ajenos ya se controlan arriba).
  expect(await page.evaluate(() => [...document.fonts].map((f) => f.family))).toEqual(['Inter'])
})

// T-PC1-22 (RF-64, RF-47, CP-42): el informe y la consulta andan sin internet.
test('offline: informe de ventas (Alt+Z) y consultar ventas (Alt+T)', async ({ page }) => {
  await page.route((url) => !url.href.startsWith(ORIGEN + '/'), (r) => r.abort('internetdisconnected'))
  await abrirEmparejada(page)
  // Corrida sola (make test-e2e SPEC=…) no hay turno abierto por otra spec.
  await asegurarTurnoAbierto(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()

  await page.keyboard.press('Alt+z')
  const informe = page.getByRole('dialog', { name: 'Informe de ventas' })
  await expect(informe.getByTestId('informe-vendido')).toBeVisible() // lienzo 64be: la tarjeta ya no tiene «Neto»
  await expect(informe.getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(informe).toHaveCount(0)

  await page.keyboard.press('Alt+t')
  const ventas = page.getByRole('dialog', { name: 'Ventas' })
  // T-DIS-04: Ventas pasa a píldoras de período (carril D); alcanza con que abra sin error.
  await expect(ventas).toBeVisible()
  await expect(ventas.getByRole('alert')).toHaveCount(0)
})

// Sin internet la caja lo dice una sola vez en el encabezado.
test('offline: un solo cartel de «Sin internet» en la caja', async ({ page }) => {
  await abrirEmparejada(page)
  await esperarConectada(page)
  await page.evaluate(() => {
    Object.defineProperty(navigator, 'onLine', { get: () => false, configurable: true })
    window.dispatchEvent(new Event('offline'))
  })
  await expect(page.getByTestId('aviso-sin-internet')).toBeVisible()
  await expect(page.locator('header').getByText(/Sin internet/)).toHaveCount(1)
  await expect(page.getByTestId('indicador-conexion').first()).toHaveAttribute('data-estado', 'sin-internet')
  // Lienzo K-Sin-internet: con el cobro abierto lo dice la ventana, no también el encabezado.
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, EAN_COCA)
  await page.getByTestId('boton-cobrar').click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByTestId('aviso-sin-internet')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('aviso-sin-internet')).toBeVisible()
  await limpiarTicketSiExiste(page)
})
