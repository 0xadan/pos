// RN-21 (emparejar con el PIN del Dueño) y RNF-04 (token por dispositivo en
// cookie HttpOnly: JS no lo ve). Plan T-PC1-08 (a), Playwright "emparejar":
// sin cookie muestra Emparejar; PIN equivocado → mensaje y sigue ahí; PIN
// correcto → Inicio con "Conectado"; recargar no pide PIN. T-PC1-08 (a).
// Desde T-PC1-09 el inicio es la vista de caja (título «Caja», decisión 11).
import { expect, test } from '@playwright/test'
import { PIN_E2E, emparejar, tituloCaja, esperarConectada } from './ayudas'

const TXT_SIN_CONEXION_EMPAREJAR = 'No se puede conectar con el sistema. Fijate que el programa esté abierto.'

test('emparejar: primera vez, PIN malo y bueno', async ({ page, context }) => {
  await page.goto('/')

  // Sin cookie: pantalla de emparejar, campo de PIN sin eco y numérico.
  const pin = page.getByLabel('PIN')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await expect(pin).toHaveAttribute('type', 'password')
  await expect(pin).toHaveAttribute('inputmode', 'numeric')
  await expect(tituloCaja(page)).toHaveCount(0)

  // PIN equivocado: mensaje y sigue en Emparejar, sin cookie.
  const malo = PIN_E2E === '0000' ? '1111' : '0000'
  await emparejar(page, malo)
  await expect(page.getByText('Ese PIN no es el del Dueño.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  expect((await context.cookies()).some((c) => c.name === 'pos_sesion')).toBe(false)

  // PIN con formato malo: mensaje y sigue ahí.
  await emparejar(page, '12')
  await expect(page.getByText('El PIN tiene que tener de 4 a 8 números.')).toBeVisible()

  // PIN correcto: Inicio conectado.
  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)

  // Cookie con los atributos del plan; JS no la ve (HttpOnly).
  const cookie = (await context.cookies()).find((c) => c.name === 'pos_sesion')
  expect(cookie).toBeDefined()
  expect(cookie?.httpOnly).toBe(true)
  expect(cookie?.sameSite).toBe('Strict')
  expect(cookie?.secure).toBe(false)
  expect(cookie?.path).toBe('/')
  expect(cookie?.expires ?? 0).toBeGreaterThan(Date.now() / 1000 + 300 * 24 * 3600)
  expect(await page.evaluate(() => document.cookie)).not.toContain('pos_sesion')
  // El token tampoco queda en el almacenamiento de la página.
  const almacenado = await page.evaluate(() => JSON.stringify({ ...localStorage }) + JSON.stringify({ ...sessionStorage }))
  expect(almacenado).not.toContain(cookie?.value ?? '¬')

  // Recargar no vuelve a pedir el PIN.
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByRole('button', { name: 'Emparejar' })).toHaveCount(0)
})

test('emparejar: otra pantalla que se empareja deja a la anterior sin sesión', async ({ browser }) => {
  const a = await browser.newContext()
  const b = await browser.newContext()
  const pa = await a.newPage()
  const pb = await b.newPage()
  await pa.goto('/')
  await emparejar(pa)
  await esperarConectada(pa)

  await pb.goto('/')
  await emparejar(pb)
  await esperarConectada(pb)

  // La primera pierde el WS (CerrarDispositivo) y, al reconectar, GET
  // /api/sesion dice emparejado=false → vuelve a Emparejar.
  await expect(pa.getByRole('button', { name: 'Emparejar' })).toBeVisible({ timeout: 45_000 })
  await a.close()
  await b.close()
})

// Revisión ronda 1, ítem 4: si el pedido de emparejar no llega al backend,
// Emparejar avisa que no se puede conectar y sigue en la pantalla.
test('emparejar: sin conexión con el sistema', async ({ page, context }) => {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await page.route('**/api/sesion/emparejar', (r) => r.abort('connectionrefused'))
  await emparejar(page)
  await expect(page.getByRole('alert')).toHaveText(TXT_SIN_CONEXION_EMPAREJAR)
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await expect(page.getByLabel('PIN')).toHaveValue('')
  expect((await context.cookies()).some((c) => c.name === 'pos_sesion')).toBe(false)

  // Vuelve la conexión: empareja normalmente.
  await page.unroute('**/api/sesion/emparejar')
  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
})

// M172 (ADR 0087): la guía de primeros pasos sale al entrar mientras no se terminó. Si la pantalla se recarga en
// medio, terminarla lleva a la caja y no vuelve a empezar, aunque el sistema tarde en anotarlo.
test('emparejar: la guía de primeros pasos sale y al terminarla no vuelve', async ({ page }) => {
  let terminado = false
  await page.route('**/api/primer-uso', (r) => r.fulfill({ json: { terminado, starpos: null, saltados: [] } }))
  await page.route('**/api/primer-uso/terminado', async (r) => {
    await new Promise((listo) => setTimeout(listo, 500))
    terminado = true
    await r.fulfill({ status: 204 })
  })
  await page.goto('/')
  await emparejar(page)
  await expect(page.getByTestId('primer-uso')).toHaveAttribute('data-paso', '1')

  await page.goto('/#/primer-uso/4')
  await page.reload()
  await page.getByTestId('primer-escanear').click()
  await expect(tituloCaja(page)).toBeVisible()
  await page.waitForTimeout(1000)
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByTestId('primer-uso')).toHaveCount(0)
})
