// RF-26, RNF-04, RN-21 (propuesta 0126, ADR 0121): «¿Olvidaste el PIN?» en «Emparejar esta pantalla» y en
// Configuración › PIN del Dueño. La ventana solo dice cómo se hace: no manda ningún pedido. El comando lo prueba Go
// (cmd/server/restablecerpin_test.go). Capturas a 1366×768 con CAPTURAS_PIN=<carpeta>.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, emparejar, irAConfiguracion, tituloCaja } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const COMANDO = 'sudo /opt/pos/scripts/restablecer-pin.sh'
const CAPTURAS = process.env.CAPTURAS_PIN ?? ''

const boton = (page: Page) => page.getByRole('button', { name: '¿Olvidaste el PIN?', exact: true })
const ventana = (page: Page) => page.getByRole('dialog', { name: '¿Olvidaste el PIN?', exact: true })
const pinDueno = (page: Page) => page.getByLabel('PIN del Dueño', { exact: true })

async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS !== '') await page.screenshot({ path: `${CAPTURAS}/${nombre}.png` })
}

/** «Usuarios y PIN» se ve solo con el Dueño verificado (RN-21). */
async function verificarDueno(page: Page): Promise<void> {
  const { usuarios } = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const r = await page.request.post('/api/operador', { headers: { Origin: ORIGEN }, data: { usuario_id: usuarios.find((u) => u.rol === 'DUENO')!.id, pin: PIN_E2E } })
  expect(r.status(), await r.text()).toBe(200)
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
}

// Las demás specs esperan al Dueño sin verificar.
test.afterEach(async ({ page }) => {
  await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN }, data: {} })
})

test('RF-26: al emparejar, explica cómo poner un PIN nuevo, copia el comando y vuelve al PIN', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: ORIGEN })
  await page.goto('/')
  await expect(pinDueno(page)).toBeFocused()
  await captura(page, 'emparejar')

  const pedidos: string[] = []
  page.on('request', (r) => {
    if (r.method() !== 'GET') pedidos.push(r.url())
  })
  await boton(page).click()
  await expect(ventana(page)).toContainText('Con la contraseña de las copias podés poner un PIN nuevo.')
  await expect(ventana(page).getByRole('textbox')).toHaveValue(COMANDO)
  await captura(page, 'emparejar-ventana')
  // Enter en el comando no empareja ni cierra nada.
  await ventana(page).getByRole('textbox').press('Enter')
  await ventana(page).getByRole('button', { name: 'Copiar el comando', exact: true }).click()
  await expect(ventana(page).getByRole('button', { name: 'Copiado', exact: true })).toBeVisible()
  await expect(ventana(page).getByTestId('pin-olvidado-copiar').locator('svg')).toHaveCount(1)
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(COMANDO)

  await ventana(page).getByTestId('pin-olvidado-cerrar').click()
  await expect(ventana(page)).toHaveCount(0)
  await expect(pinDueno(page)).toBeFocused()

  // Con el teclado: Tab llega al botón, Enter abre y Esc cierra.
  await page.keyboard.press('Tab')
  await expect(boton(page)).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(ventana(page)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventana(page)).toHaveCount(0)
  await expect(pinDueno(page)).toBeFocused()
  expect(pedidos).toEqual([])

  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
})

test('RF-26: en Configuración › PIN del Dueño abre la misma ventana; si no se puede copiar, lo dice', async ({ page }) => {
  await page.addInitScript(() => {
    navigator.clipboard.writeText = () => Promise.reject(new Error('no'))
  })
  await abrirEmparejada(page)
  await verificarDueno(page)
  await irAConfiguracion(page, 'pin')
  await captura(page, 'configuracion-pin')
  await boton(page).click()
  await expect(ventana(page).getByRole('textbox')).toHaveValue(COMANDO)
  await captura(page, 'configuracion-ventana')
  await ventana(page).getByRole('button', { name: 'Copiar el comando', exact: true }).click()
  await expect(ventana(page).getByRole('alert')).toContainText('No se pudo copiar.')
  await captura(page, 'configuracion-sin-copiar')
  await page.keyboard.press('Escape')
  await expect(ventana(page)).toHaveCount(0)
  await expect(boton(page)).toBeFocused()
  await expect(page.getByRole('region', { name: 'PIN del Dueño', exact: true })).toBeVisible()
})
