// RNF-03 y offline primero (CLAUDE.md; S5: la PC no tiene internet garantizada) y CSP
// (plan T-PC1-08 a, "Frontend servido por el backend"): todas las peticiones
// van al propio backend (127.0.0.1:7171), sin CDN ni fuentes web; ninguna
// violación de CSP ni error de consola. T-PC1-08 (a).
import { expect, test } from '@playwright/test'
import { ORIGEN, TXT_CONECTADO, abrirEmparejada } from './ayudas'

test('offline: solo mismo origen', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith('ws://127.0.0.1:7171/') && !u.startsWith('data:')) ajenas.push(u)
  })
  page.on('websocket', (ws) => {
    if (!ws.url().startsWith('ws://127.0.0.1:7171/')) ajenas.push(ws.url())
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
  await page.route(/^(?!http:\/\/127\.0\.0\.1:7171\/).*/, (r) => r.abort('internetdisconnected'))

  await abrirEmparejada(page)
  await page.reload()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()

  const resp = await page.request.get('/')
  expect(resp.headers()['content-security-policy']).toContain("default-src 'self'")
  expect(resp.headers()['content-security-policy']).toContain('connect-src \'self\' ws://127.0.0.1:7171')

  expect(ajenas).toEqual([])
  expect(await page.evaluate(() => (window as unknown as { __violacionesCSP: string[] }).__violacionesCSP)).toEqual([])
  // Sin errores de consola (incluye 404 de recursos, p. ej. un favicon que falte).
  expect(erroresConsola).toEqual([])

  // Fuentes del sistema: ninguna @font-face (ni remota ni empaquetada).
  expect(await page.evaluate(() => [...document.fonts].map((f) => f.family))).toEqual([])
})

// T-PC1-22 (RF-64, RF-47, CP-42): el informe y la consulta andan sin internet.
test('offline: informe de ventas (Alt+Z) y consultar ventas (Alt+T)', async ({ page }) => {
  await page.route(/^(?!http:\/\/127\.0\.0\.1:7171\/).*/, (r) => r.abort('internetdisconnected'))
  await abrirEmparejada(page)
  await expect(page.getByLabel('Código')).toBeFocused()

  await page.keyboard.press('Alt+z')
  const informe = page.getByRole('dialog', { name: 'Informe de ventas' })
  await expect(informe.getByTestId('informe-neto')).toBeVisible()
  await expect(informe.getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(informe).toHaveCount(0)

  await page.keyboard.press('Alt+t')
  const ventas = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(ventas.getByLabel('Desde')).toBeVisible()
  await expect(ventas.getByRole('alert')).toHaveCount(0)
})
