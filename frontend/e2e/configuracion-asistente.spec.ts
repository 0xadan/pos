// RF-82 RN-21 RNF-04 T-DIS-16 (ADR 0079): Configuración › Asistente e IA. Con mouse (ADR 0028):
//   - la clave de la IA se carga, se cambia y se borra desde la pantalla con el PIN del Dueño, contra el backend real
//     (POS_LLM=falso; la clave es un literal falso y se borra al final, para no dejársela a otras specs). La pantalla
//     nunca muestra la clave, el campo es tipo password y queda vacío después de enviar.
//   - la llave «Asistente de consultas» se guarda con PIN. El backend compartido arranca con asistente_enabled en true
//     (servidor.sh) y es AplicaReinicio: GET y PUT de /api/configuracion se simulan con page.route para no tocar su
//     features.json; el guardado de verdad lo prueba Go (shared/flags).
//   - las llaves de «Lector y búsqueda» y «Cobro con Mercado Pago» quedan debajo del título de su sección.
import { expect, test, type APIRequestContext, type Locator, type Page, type Route } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, duenoSinVerificar, escanearConLector, irAConfiguracion, ventanaPin } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const CLAVE_A = 'clave-e2e-dis16-uno'
const CLAVE_B = 'clave-e2e-dis16-dos'

const seccion = (page: Page): Locator => page.getByRole('region', { name: 'Asistente e IA', exact: true })
const tarjeta = (page: Page): Locator => page.getByTestId('ia-clave')

async function pinConMouse(page: Page, pin = PIN_E2E): Promise<void> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  await v.getByLabel('PIN del Dueño').fill(pin)
  await v.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function abrirSeccion(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'asistente-e-ia')
  await expect(seccion(page)).toBeVisible()
}

async function cargar(page: Page, boton: 'Cargar la clave' | 'Cambiar la clave', clave: string): Promise<void> {
  await tarjeta(page).getByRole('button', { name: boton, exact: true }).click()
  const campo = tarjeta(page).getByLabel('Clave de la IA (no se muestra)')
  await expect(campo).toHaveAttribute('type', 'password')
  await campo.fill(clave)
  await duenoSinVerificar(page) // ADR 0133: para que cada carga vuelva a pedir el PIN.
  await tarjeta(page).getByRole('button', { name: 'Guardar la clave · PIN', exact: true }).click()
  await pinConMouse(page)
  await expect(ventanaPin(page)).toBeHidden()
}

const volverAlModeloOriginal = (request: APIRequestContext) =>
  request.put('/api/ia/modelos', { headers: { Origin: ORIGEN }, data: { modelo_texto: '', modelo_imagen: '', pin: PIN_E2E } })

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
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toContainText('Falta cargar la clave.')
  await expect(tarjeta(page).getByRole('button', { name: 'Borrar la clave' })).toHaveCount(0)

  // PIN mal: la ventanita avisa y la clave no queda.
  await tarjeta(page).getByRole('button', { name: 'Cargar la clave', exact: true }).click()
  await tarjeta(page).getByLabel('Clave de la IA (no se muestra)').fill(CLAVE_A)
  await tarjeta(page).getByRole('button', { name: 'Guardar la clave · PIN', exact: true }).click()
  await expect(tarjeta(page).getByLabel('Clave de la IA (no se muestra)')).toHaveValue('')
  await pinConMouse(page, '0000')
  await expect(ventanaPin(page).getByRole('alert')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventanaPin(page)).toBeHidden()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toContainText('Falta cargar la clave.')

  // Carga.
  await tarjeta(page).getByRole('button', { name: 'Volver', exact: true }).click()
  await cargar(page, 'Cargar la clave', CLAVE_A)
  await expect(tarjeta(page).getByText('Clave guardada.')).toBeVisible()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toContainText('La clave de la IA está cargada.')

  // Cambio.
  await cargar(page, 'Cambiar la clave', CLAVE_B)
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toContainText('La clave de la IA está cargada.')

  // RNF-04: ninguna de las dos claves en la pantalla ni en una URL.
  const texto = (await page.locator('body').innerText()) + (await page.content())
  expect(texto).not.toContain(CLAVE_A)
  expect(texto).not.toContain(CLAVE_B)
  expect(pedidos.join(' ')).not.toMatch(/dis16/)
  const almacenado = await page.evaluate(() => JSON.stringify({ ...localStorage }) + JSON.stringify({ ...sessionStorage }))
  expect(almacenado).not.toMatch(/dis16/)

  // Borrado.
  await duenoSinVerificar(page)
  await tarjeta(page).getByRole('button', { name: 'Borrar la clave', exact: true }).click()
  await page.getByTestId('confirmar-accion-aceptar').click() // La pantalla creía verificado: primero pregunta.
  await pinConMouse(page)
  await expect(tarjeta(page).getByText('Clave borrada.')).toBeVisible()
  await expect(tarjeta(page).getByTestId('ia-clave-estado')).toContainText('Falta cargar la clave.')

  // Las tres quedaron auditadas (CONFIGURACION_CAMBIADA, ajuste ia_clave) — lo verifica Go; acá, el estado del backend.
  const r = await page.request.get('/api/ia/estado', { headers: { Origin: ORIGEN } })
  expect((await r.json()).clave).toBe('falta')
})

test('asistente: @PC-5 RF-82 RN-21 la llave «Asistente de consultas» se prende con PIN, sin reiniciar', async ({ page }) => {
  let guardado: Record<string, unknown> | null = null
  await page.route('**/api/configuracion', async (route: Route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const real = await route.fetch()
    const json = await real.json()
    json.flags.valores.asistente_enabled = guardado === null ? false : guardado.asistente_enabled
    return route.fulfill({ response: real, json })
  })
  await page.route('**/api/configuracion/flags', async (route: Route) => {
    const cuerpo = route.request().postDataJSON() as { valores: Record<string, unknown> }
    guardado = cuerpo.valores
    return route.fulfill({ status: 200, json: { huella: 'e2e-dis16', sin_cambios: false, pendiente_reinicio: false } })
  })
  await abrirSeccion(page)
  const llave = seccion(page).getByTestId('flag-asistente_enabled').getByRole('switch')
  await expect(llave).not.toBeChecked()

  await llave.click()
  await seccion(page).getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await pinConMouse(page)
  await expect(seccion(page).getByText('Guardado.')).toBeVisible()
  await expect(seccion(page).getByText(/reiniciar el programa/i)).toHaveCount(0)
  expect(guardado).toMatchObject({ asistente_enabled: true, ia_module_enabled: true })
  await expect(llave).toBeChecked()
})

// El backend es compartido: pase lo que pase, quedan el modelo original y sin clave (con la sesión de la página).
test.afterEach(async ({ page }) => {
  await volverAlModeloOriginal(page.request)
  await page.request.post('/api/ia/clave/borrar', { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
})

test('modelo de la IA: @PC-5 RF-82 RN-21 T-NUE-156 se elige de la lista, se prueba, se guarda con PIN y vuelve al original', async ({ page }) => {
  await abrirSeccion(page)
  const cargada = await page.request.put('/api/ia/clave', { headers: { Origin: ORIGEN }, data: { clave: CLAVE_A, pin: PIN_E2E } })
  expect(cargada.ok(), `cargar la clave: ${cargada.status()}`).toBeTruthy()
  await volverAlModeloOriginal(page.request)
  const fabrica = (await (await page.request.get('/api/ia/modelos', { headers: { Origin: ORIGEN } })).json()).fabrica
  const listas: string[] = []
  page.on('request', (r) => {
    if (r.url().endsWith('/api/ia/modelos/disponibles')) listas.push(r.url())
  })
  await page.reload()
  await irAConfiguracion(page, 'asistente-e-ia')

  const texto = tarjeta(page).getByRole('combobox', { name: 'Modelo de texto' })
  const imagen = tarjeta(page).getByRole('combobox', { name: 'Modelo de imágenes' })
  const probar = tarjeta(page).getByRole('button', { name: 'Probar y guardar', exact: true })
  const original = tarjeta(page).getByRole('button', { name: 'Volver al original', exact: true })
  const lista = tarjeta(page).getByRole('listbox')
  const ventana = page.getByTestId('ventana-modelo')
  const pin = ventana.getByLabel('PIN del Dueño')
  const aceptar = ventana.getByTestId('ventana-modelo-aceptar')
  await expect(texto).toHaveValue(fabrica.modelo_texto)
  await expect(imagen).toHaveValue(fabrica.modelo_imagen)
  await expect(probar).toBeDisabled()
  await expect(original).toBeDisabled()
  expect(listas).toHaveLength(0) // Nada sale a internet hasta abrir una lista.

  // Lista con la flecha: el que está en uso lo dice; la rueda la recorre sin romper nada.
  await tarjeta(page).getByRole('button', { name: 'Ver la lista de modelos de texto' }).click()
  await expect(lista.getByRole('option')).toHaveCount(3)
  await expect(lista.getByRole('option').filter({ hasText: 'En uso' })).toContainText(fabrica.modelo_texto)
  await lista.hover()
  await page.mouse.wheel(0, 300)
  await page.keyboard.press('Escape')
  await expect(lista).toHaveCount(0)

  // Lector con la lista abierta (RN-15): no elige nada y el campo queda como estaba.
  await texto.press('Alt+ArrowDown')
  await expect(lista).toBeVisible()
  await escanearConLector(page, '7790000000017')
  await expect(texto).toHaveValue(fabrica.modelo_texto)
  await expect(lista).toHaveCount(0)

  // Uno que no pasa la prueba: PIN mal, PIN bien, el mensaje del backend y el borde rojo.
  await texto.press('Alt+ArrowDown')
  await lista.getByRole('option', { name: /gemini-falso-roto/ }).click()
  await expect(texto).toHaveValue('gemini-falso-roto')
  await duenoSinVerificar(page)
  await page.reload()
  await irAConfiguracion(page, 'asistente-e-ia')
  await texto.fill('gemini-falso-roto')
  await probar.click()
  await expect(ventana).toContainText('Modelo de texto: gemini-falso-roto')
  await expect(ventana).not.toContainText('Modelo de imágenes')
  await pin.fill('0000')
  await aceptar.click()
  await expect(ventana.getByRole('alert')).toBeVisible()
  await escanearConLector(page, '7790000000017') // Con la ventana abierta tampoco hace nada.
  await expect(ventana).toBeVisible()
  await expect(pin).toHaveValue('')
  await page.keyboard.press('Escape')
  await expect(ventana).toHaveCount(0)
  await probar.click()
  await pin.fill(PIN_E2E)
  await pin.press('Enter')
  await expect(ventana).toHaveCount(0)
  await expect(tarjeta(page).getByTestId('ia-modelo-error')).toHaveText('Ese modelo de texto no sirve para el sistema. No se cambió nada.')
  await expect(texto).toHaveAttribute('aria-invalid', 'true')
  await expect(texto).toHaveValue('gemini-falso-roto')
  await expect(probar).toBeEnabled() // Queda lo escrito para corregirlo o reintentar.

  // Uno que sí, escribiendo para filtrar y eligiendo con el teclado; y el de imágenes, a mano.
  await texto.fill('')
  await texto.press('Alt+ArrowDown')
  await texto.pressSequentially('nuevo', { delay: 80 })
  await expect(lista.getByRole('option')).toHaveCount(1)
  await texto.press('ArrowDown')
  await texto.press('Enter')
  await expect(texto).toHaveValue('gemini-falso-nuevo')
  await imagen.fill('gemini-falso-imagen')
  await probar.click()
  await expect(ventana).toContainText('Modelo de imágenes: gemini-falso-imagen')
  if (await pin.isVisible()) await pin.fill(PIN_E2E)
  await aceptar.click()
  await expect(tarjeta(page).getByText('Guardado. Ya se usa el modelo nuevo.')).toBeVisible()
  await expect(probar).toBeDisabled()
  await tarjeta(page).getByRole('button', { name: 'Ver la lista de modelos de texto' }).click()
  await expect(lista.getByRole('option').filter({ hasText: 'En uso' })).toContainText('gemini-falso-nuevo')
  await page.keyboard.press('Escape')

  // Volver al original: la misma ventana, con los dos nombres.
  await original.click()
  await expect(ventana).toContainText('Volver al modelo original')
  await expect(ventana).toContainText(`Modelo de texto: ${fabrica.modelo_texto}`)
  await expect(ventana).toContainText(`Modelo de imágenes: ${fabrica.modelo_imagen}`)
  if (await pin.isVisible()) await pin.fill(PIN_E2E)
  await aceptar.click()
  await expect(tarjeta(page).getByText('Listo. Volvió el modelo original.')).toBeVisible()
  await expect(texto).toHaveValue(fabrica.modelo_texto)
  await expect(imagen).toHaveValue(fabrica.modelo_imagen)
  await expect(original).toBeDisabled()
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
  await irAConfiguracion(page, 'cobros-recibidos') // en «Cuentas de cobro», al tocar «Opciones y cuotas»
  await expect(page.getByRole('region', { name: 'Cobro con Mercado Pago', exact: true })).toBeAttached()
  await arriba('Cuentas de cobro', 'flags-cobros')
})
