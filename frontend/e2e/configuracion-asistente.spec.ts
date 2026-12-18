// RF-82 RN-21 RNF-04 T-DIS-16 (ADR 0079): Configuración › Asistente e IA. Con mouse (ADR 0028):
//   - la clave de la IA se carga, se cambia y se borra desde la pantalla con el PIN del Dueño, contra el backend real
//     (POS_LLM=falso; la clave es un literal falso y se borra al final, para no dejársela a otras specs). La pantalla
//     nunca muestra la clave, el campo es tipo password y queda vacío después de enviar.
//   - la casilla «Asistente de consultas» se guarda con PIN. El backend compartido arranca con asistente_enabled en true
//     (servidor.sh) y es AplicaReinicio: GET y PUT de /api/configuracion se simulan con page.route para no tocar su
//     features.json; el guardado de verdad lo prueba Go (shared/flags).
//   - las llaves de «Lector y búsqueda» y «Cobro con Mercado Pago» quedan debajo del título de su sección.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, irAConfiguracion, ventanaPin } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const CLAVE_A = 'clave-e2e-dis16-uno'
const CLAVE_B = 'clave-e2e-dis16-dos'

const seccion = (page: Page): Locator => page.getByRole('region', { name: 'Asistente e IA', exact: true })
const tarjeta = (page: Page): Locator => page.getByTestId('ia-clave')

async function pinConMouse(page: Page, pin = PIN_E2E): Promise<void> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  for (const d of pin) await v.getByTestId('ventana-pin-teclado').locator(`[data-tecla="${d}"]`).click()
  await v.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function abrirSeccion(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'asistente-e-ia')
  await expect(seccion(page)).toBeVisible()
}

async function cargar(page: Page, boton: 'Cargar clave' | 'Cambiar clave', clave: string): Promise<void> {
  await tarjeta(page).getByRole('button', { name: boton, exact: true }).click()
  const campo = tarjeta(page).getByLabel('Clave de la IA (no se muestra)')
  await expect(campo).toHaveAttribute('type', 'password')
  await campo.fill(clave)
  await tarjeta(page).getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await pinConMouse(page)
  await expect(ventanaPin(page)).toBeHidden()
}

test.afterAll(async ({ request }) => {
  // Que no quede la clave de esta spec para otras.
  await request.post('/api/ia/clave/borrar', { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
})

test('clave de la IA: @PC-5 RF-82 RN-21 RNF-04 se carga, se cambia y se borra con PIN, y nunca se muestra', async ({ page }) => {
  await page.request.post('/api/ia/clave/borrar', { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
  const pedidos: string[] = []
  page.on('request', (r) => {
    if (r.url().includes('/api/ia/')) pedidos.push(r.url())
  })
  await abrirSeccion(page)
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toHaveText('✕ Sin clave')
  await expect(tarjeta(page).getByRole('button', { name: 'Borrar clave' })).toHaveCount(0)

  // PIN mal: la ventanita avisa y la clave no queda.
  await tarjeta(page).getByRole('button', { name: 'Cargar clave', exact: true }).click()
  await tarjeta(page).getByLabel('Clave de la IA (no se muestra)').fill(CLAVE_A)
  await tarjeta(page).getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(tarjeta(page).getByLabel('Clave de la IA (no se muestra)')).toHaveValue('')
  await pinConMouse(page, '0000')
  await expect(ventanaPin(page).getByRole('alert')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventanaPin(page)).toBeHidden()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toHaveText('✕ Sin clave')

  // Carga.
  await tarjeta(page).getByRole('button', { name: 'Cancelar', exact: true }).click()
  await cargar(page, 'Cargar clave', CLAVE_A)
  await expect(tarjeta(page).getByText('Clave guardada.')).toBeVisible()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toHaveText('✓ Clave cargada')

  // Cambio.
  await cargar(page, 'Cambiar clave', CLAVE_B)
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toHaveText('✓ Clave cargada')

  // RNF-04: ninguna de las dos claves en la pantalla ni en una URL.
  const texto = (await page.locator('body').innerText()) + (await page.content())
  expect(texto).not.toContain(CLAVE_A)
  expect(texto).not.toContain(CLAVE_B)
  expect(pedidos.join(' ')).not.toMatch(/dis16/)
  const almacenado = await page.evaluate(() => JSON.stringify({ ...localStorage }) + JSON.stringify({ ...sessionStorage }))
  expect(almacenado).not.toMatch(/dis16/)

  // Borrado.
  await tarjeta(page).getByRole('button', { name: 'Borrar clave', exact: true }).click()
  await pinConMouse(page)
  await expect(tarjeta(page).getByText('Clave borrada.')).toBeVisible()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toHaveText('✕ Sin clave')

  // Las tres quedaron auditadas (CONFIGURACION_CAMBIADA, ajuste ia_clave) — lo verifica Go; acá, el estado del backend.
  const r = await page.request.get('/api/ia/estado', { headers: { Origin: ORIGEN } })
  expect((await r.json()).clave).toBe('falta')
})

test('asistente: @PC-5 RF-82 RN-21 la casilla «Asistente de consultas» se prende con PIN y avisa el reinicio', async ({ page }) => {
  let guardado: Record<string, unknown> | null = null
  await page.route('**/api/configuracion', async (route: Route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const real = await route.fetch()
    const json = await real.json()
    json.flags.valores.asistente_enabled = guardado === null ? false : guardado.asistente_enabled
    json.flags.pendiente_reinicio = guardado !== null
    return route.fulfill({ response: real, json })
  })
  await page.route('**/api/configuracion/flags', async (route: Route) => {
    const cuerpo = route.request().postDataJSON() as { valores: Record<string, unknown> }
    guardado = cuerpo.valores
    return route.fulfill({ status: 200, json: { huella: 'e2e-dis16', sin_cambios: false, pendiente_reinicio: true } })
  })
  await abrirSeccion(page)
  const casilla = seccion(page).getByTestId('flag-asistente_enabled').getByRole('checkbox')
  await expect(casilla).not.toBeChecked()

  // Con la IA apagada, la nota.
  const ia = seccion(page).getByTestId('flag-ia_module_enabled').getByRole('checkbox')
  if (await ia.isChecked()) {
    await ia.uncheck()
    await expect(seccion(page).getByTestId('nota-asistente-sin-ia')).toBeVisible()
    await ia.check()
  }
  await expect(seccion(page).getByTestId('nota-asistente-sin-ia')).toHaveCount(0)

  await casilla.check()
  await seccion(page).getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await pinConMouse(page)
  await expect(seccion(page).getByText('Guardado.')).toBeVisible()
  await expect(seccion(page).getByText('Se aplica al reiniciar el programa.')).toBeVisible()
  expect(guardado).toMatchObject({ asistente_enabled: true, ia_module_enabled: true })
  await expect(casilla).toBeChecked()
})

test('orden: T-DIS-16 el título de «Caja y teclas» y de «Cuentas de cobro» va arriba de sus llaves', async ({ page }) => {
  await abrirEmparejada(page)
  const arriba = async (titulo: string, tarjetaId: string) => {
    const h = await page.getByRole('heading', { name: titulo, exact: true, level: 2 }).boundingBox()
    const t = await page.getByTestId(tarjetaId).boundingBox()
    expect(h && t && h.y < t.y, `${titulo} arriba de ${tarjetaId}`).toBe(true)
  }
  await irAConfiguracion(page, 'caja-y-teclas')
  await expect(page.getByRole('region', { name: 'Lector y búsqueda', exact: true })).toBeAttached()
  await arriba('Caja y teclas', 'flags-caja')
  await irAConfiguracion(page, 'cuentas-de-cobro')
  await expect(page.getByRole('region', { name: 'Cobro con Mercado Pago', exact: true })).toBeAttached()
  await arriba('Cuentas de cobro', 'flags-cobros')
})
