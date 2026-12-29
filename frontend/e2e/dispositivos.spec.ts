// T-AND1-01 tanda 3. RF-23 RN-21 CP-103 CP-104 @AND-1: Configuración › Dispositivos en la PC (láminas H-Dispositivos*).
// El celular es un cliente HTTP contra la entrada remota de e2e/servidor.sh (puerto de la caja + 100), sin Tailscale.
// El backend se comparte entre specs: NUNCA se le erra el PIN al Dueño, y al terminar no queda ningún celular.
//
// Contrato de pantalla que asume la spec:
//   - Sección «Dispositivos» (#/configuracion/dispositivos, región «Dispositivos»). Tabla con una fila (role="row") por
//     dispositivo; la de «Caja PC · esta computadora» dice «No se da de baja». Botón «Vincular un celular».
//   - El código pide siempre el PIN en la ventana del PIN. Diálogo «Vincular un celular»: QR (role="img" «Código QR para
//     vincular»), código (nombre accesible «Código 482 913»), «Vence en 9:42», «Cancelar el código» y la cruz.
//   - Diálogo «Dar de baja «<nombre>»» con el campo «PIN del Dueño», «Volver» y «Dar de baja el celular».
//   - Vence: «El código venció», «Cerrar» y «Pedir otro código».
import { expect, request as peticiones, test, type APIRequestContext, type Locator, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, PUERTO_E2E, abrirEmparejada, contarTonosError, escanearConLector, ingresarPin, irAConfiguracion, tonosError, ventanaPin, type OpcionesEmparejar } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const REMOTO = `http://127.0.0.1:${PUERTO_E2E + 100}`
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

const region = (page: Page): Locator => page.getByRole('region', { name: 'Dispositivos', exact: true })
const fila = (page: Page, nombre: string): Locator => region(page).getByRole('row').filter({ hasText: nombre })
const vincular = (page: Page): Locator => region(page).getByRole('button', { name: 'Vincular un celular', exact: true })
const dialogoCodigo = (page: Page): Locator => page.getByRole('dialog', { name: 'Vincular un celular', exact: true })
const nombreNuevo = (): string => `Celular e2e ${Math.floor(Math.random() * 1_000_000)}`
const agrupado = (codigo: string): string => `${codigo.slice(0, 3)} ${codigo.slice(3)}`

interface Lista {
  codigo_vence_en: string | null
  dispositivos: Array<{ id: number; nombre: string }>
}
const lista = async (page: Page): Promise<Lista> => (await (await page.request.get('/api/dispositivos')).json()) as Lista

async function abrir(page: Page, opciones: OpcionesEmparejar = {}): Promise<void> {
  await abrirEmparejada(page, opciones)
  await irAConfiguracion(page, 'dispositivos')
  await expect(region(page)).toBeVisible()
}

/** Pide el código desde la pantalla y devuelve el que contestó el servidor. */
async function pedirCodigo(page: Page, boton: Locator = vincular(page)): Promise<string> {
  const respuesta = page.waitForResponse((r) => r.url().endsWith('/api/dispositivos/codigo') && r.status() === 201)
  await boton.click()
  await ingresarPin(page)
  return ((await (await respuesta).json()) as { codigo: string }).codigo
}

/** Un celular aparte, con sus propias cookies (las cookies no distinguen puertos). */
async function celular(): Promise<APIRequestContext> {
  return peticiones.newContext({ baseURL: REMOTO, extraHTTPHeaders: { Origin: REMOTO } })
}

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await page.request.post('/api/dispositivos/codigo/anular', con({})).catch(() => undefined)
  const l = await lista(page).catch(() => undefined)
  for (const d of l?.dispositivos ?? []) await page.request.post(`/api/dispositivos/${d.id}/baja`, con({ pin: PIN_E2E }))
})

// RF-23 CP-103 RN-21.
test('dispositivos: el código pide el PIN aunque el Dueño ya esté verificado; QR, cuenta y la cruz lo anula', async ({ page }) => {
  await abrir(page, { verificado: true })
  await expect(fila(page, 'Caja PC · esta computadora')).toContainText('No se da de baja')
  await expect(fila(page, 'Caja PC').getByRole('button', { name: 'Dar de baja' })).toHaveCount(0)
  await expect(region(page)).toContainText('Los celulares pueden entrar.')

  const codigo = await pedirCodigo(page)
  const d = dialogoCodigo(page)
  await expect(d.getByRole('img', { name: 'Código QR para vincular', exact: true })).toBeVisible()
  await expect(d.getByLabel(`Código ${agrupado(codigo)}`, { exact: true })).toBeVisible()
  await expect(d).toContainText(/Vence en (10:00|9:\d\d)/)
  await expect(d).toContainText('Apuntá la cámara al QR.')
  await expect(d).toContainText('Esperando al celular…')
  await d.getByRole('button', { name: 'Cerrar', exact: true }).click()
  await expect(d).toHaveCount(0)
  await expect.poll(async () => (await lista(page)).codigo_vence_en).toBeNull()
})

test('dispositivos: con teclado, se pide con Enter y Escape anula el código', async ({ page }) => {
  await abrir(page)
  await vincular(page).focus()
  await page.keyboard.press('Enter')
  await ingresarPin(page)
  await expect(dialogoCodigo(page)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(dialogoCodigo(page)).toHaveCount(0)
  await expect.poll(async () => (await lista(page)).codigo_vence_en).toBeNull()
})

// Escape en la ventana del PIN devuelve el foco al botón que la abrió, también si estaba en otra ventana.
test('dispositivos: cancelar el PIN no pierde el foco', async ({ page }) => {
  await page.clock.install()
  await abrir(page)
  await vincular(page).focus()
  await page.keyboard.press('Enter')
  await expect(ventanaPin(page)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(vincular(page)).toBeFocused()

  await pedirCodigo(page)
  await page.clock.fastForward('10:01')
  const vencido = page.getByRole('dialog', { name: 'El código venció', exact: true })
  const otro = vencido.getByRole('button', { name: 'Pedir otro código', exact: true })
  await otro.click()
  await expect(ventanaPin(page)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(otro).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(vencido).toHaveCount(0)
})

// La ventana del vencido pasa a mostrar la falla: el teclado sigue andando.
test('dispositivos: si no se puede armar otro código, Escape cierra la ventana', async ({ page }) => {
  await page.clock.install()
  await abrir(page)
  await pedirCodigo(page)
  await page.clock.fastForward('10:01')
  await page.route('**/api/dispositivos/codigo', (r) => r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'x' } } }))
  await page.getByRole('dialog', { name: 'El código venció', exact: true }).getByRole('button', { name: 'Pedir otro código', exact: true }).click()
  await ingresarPin(page)
  const falla = dialogoCodigo(page)
  await expect(falla).toContainText('No se pudo armar el código. Probá de nuevo.')
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect.poll(() => falla.evaluate((d) => d.contains(document.activeElement))).toBe(true)
  await page.keyboard.press('Escape')
  await expect(falla).toHaveCount(0)
})

// RN-15: el error de la baja no tapa el aviso del lector.
test('dispositivos: con la baja fallida, escanear también avisa', async ({ page }) => {
  await simular(page, 'listo', [UNO])
  await page.route('**/api/dispositivos/*/baja', (r) => r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'x' } } }))
  await abrir(page)
  await fila(page, UNO.nombre).getByRole('button', { name: 'Dar de baja', exact: true }).click()
  const baja = page.getByRole('dialog', { name: `Dar de baja «${UNO.nombre}»`, exact: true })
  await baja.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(baja).toContainText('No se pudo dar de baja. Probá de nuevo.')
  await escanearConLector(page, '7790895000997')
  await expect(baja).toContainText('Cerrá esta ventana antes de escanear.')
})

// RN-15 CP-37 CP-38: con una ventana abierta, la lectura se ignora, suena a error y se avisa ahí mismo.
test('dispositivos: el lector no escribe en las ventanas y avisa', async ({ page }) => {
  await contarTonosError(page)
  await abrir(page)
  const codigo = await pedirCodigo(page)
  const tel = await celular()
  const nombre = nombreNuevo()
  const leer = async (d: Locator): Promise<void> => {
    await expect(d).toBeVisible()
    await expect(d).not.toContainText('Cerrá esta ventana antes de escanear.')
    const antes = await tonosError(page)
    await escanearConLector(page, '7790895000997')
    await expect(d).toContainText('Cerrá esta ventana antes de escanear.')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  }
  await leer(dialogoCodigo(page))
  expect((await tel.post('/api/celular/vincular', { data: { codigo, nombre } })).status()).toBe(201)
  await tel.dispose()
  const listo = page.getByRole('dialog', { name: 'Listo, quedó vinculado', exact: true })
  await leer(listo)
  await listo.getByRole('button', { name: 'Listo', exact: true }).click()
  await fila(page, nombre).getByRole('button', { name: 'Dar de baja' }).click()
  const baja = page.getByRole('dialog', { name: `Dar de baja «${nombre}»`, exact: true })
  await leer(baja)
  await expect(baja.getByLabel('PIN del Dueño', { exact: true })).toHaveValue('')
})

// La cuenta sale de vence_en: al saltar el reloj (un contador daría un solo paso) muestra lo que falta de verdad.
test('dispositivos: la cuenta sigue a vence_en y a los 10 minutos el código vence', async ({ page }) => {
  await page.clock.install()
  await abrir(page)
  await pedirCodigo(page)
  await page.clock.fastForward('03:00')
  await expect(dialogoCodigo(page)).toContainText(/Vence en (7:00|6:\d\d)/)
  await page.clock.fastForward('07:01')
  const vencido = page.getByRole('dialog', { name: 'El código venció', exact: true })
  await expect(vencido).toContainText('Pasaron 10 minutos y ningún celular lo usó.')
  // El servidor no adelantó su reloj: se vuelve a la hora real para el código nuevo.
  await page.clock.setSystemTime(new Date())
  await vencido.getByRole('button', { name: 'Pedir otro código', exact: true }).click()
  await ingresarPin(page)
  await expect(dialogoCodigo(page)).toContainText(/Vence en/)
})

// CP-103: la ventana y la lista se enteran solas (aviso dispositivos_cambio). CP-104: baja con PIN.
test('dispositivos: un celular se vincula, aparece en la lista y se da de baja', async ({ page }) => {
  await abrir(page)
  const nombre = nombreNuevo()
  const tel = await celular()
  try {
    const codigo = await pedirCodigo(page)
    const alta = await tel.post('/api/celular/vincular', { data: { codigo, nombre } })
    expect(alta.status(), await alta.text()).toBe(201)
    const listo = page.getByRole('dialog', { name: 'Listo, quedó vinculado', exact: true })
    await expect(listo).toContainText(`«${nombre}» ya está en la lista.`)
    await expect(listo.getByRole('button', { name: 'Vincular otro celular', exact: true })).toBeVisible()
    await listo.getByRole('button', { name: 'Listo', exact: true }).click()
    await expect(listo).toHaveCount(0)
    await expect(fila(page, nombre)).toBeVisible()

    const boton = fila(page, nombre).getByRole('button', { name: 'Dar de baja', exact: true })
    const baja = page.getByRole('dialog', { name: `Dar de baja «${nombre}»`, exact: true })
    await boton.click()
    await expect(baja).toContainText('Se corta en el momento y no se reactiva: se vincula de nuevo.')
    await expect(baja).toContainText('Pide el PIN del Dueño y queda registrado.')
    await baja.getByRole('button', { name: 'Volver', exact: true }).click()
    await expect(baja).toHaveCount(0)
    expect((await tel.get('/api/celular/sesion')).status()).toBe(200)

    await boton.click()
    await baja.getByLabel('PIN del Dueño').fill(PIN_E2E)
    await baja.getByRole('button', { name: 'Dar de baja el celular', exact: true }).click()
    await expect(baja).toHaveCount(0)
    await expect(fila(page, nombre)).toHaveCount(0)
    await expect(page.getByText(`${nombre} se dio de baja.`)).toBeVisible()
    expect((await tel.get('/api/celular/sesion')).status()).toBe(401)
  } finally {
    await tel.dispose()
  }
})

test('dispositivos: la lista se recarga sola cuando otro lado cambia los celulares', async ({ page }) => {
  await abrir(page)
  const nombre = nombreNuevo()
  const tel = await celular()
  try {
    const r = await page.request.post('/api/dispositivos/codigo', con({ pin: PIN_E2E }))
    const { codigo } = (await r.json()) as { codigo: string }
    expect((await tel.post('/api/celular/vincular', { data: { codigo, nombre } })).status()).toBe(201)
    await expect(fila(page, nombre)).toBeVisible()
    const id = (await lista(page)).dispositivos.find((d) => d.nombre === nombre)!.id
    expect((await page.request.post(`/api/dispositivos/${id}/baja`, con({ pin: PIN_E2E }))).status()).toBe(204)
    await expect(fila(page, nombre)).toHaveCount(0)
  } finally {
    await tel.dispose()
  }
})

test('dispositivos: 5 errores desde el celular anulan el código y la PC lo dice', async ({ page }) => {
  await abrir(page)
  const tel = await celular()
  try {
    const codigo = await pedirCodigo(page)
    const malo = codigo === '000000' ? '111111' : '000000'
    for (let i = 0; i < 5; i++) expect((await tel.post('/api/celular/vincular', { data: { codigo: malo, nombre: nombreNuevo() } })).status()).toBe(403)
    await expect(page.getByRole('dialog').filter({ hasText: 'Ese código se anuló: lo escribieron mal 5 veces.' })).toBeVisible()
  } finally {
    await tel.dispose()
  }
})

// Estados que este servidor no puede producir: se simula solo la lectura de la lista.
async function simular(page: Page, estado: string, dispositivos: object[] = []): Promise<void> {
  const json = { acceso: { estado, direccion: 'https://caja.elmolino.ts.net' }, codigo_vence_en: null, dispositivos }
  await page.route(/\/api\/dispositivos$/, (r) => r.fulfill({ json }))
}
const UNO = { id: 999_999, nombre: 'Celular de Ana', vinculado_en: '2026-12-20T13:00:00Z', ultimo_uso: null }

test('dispositivos: sin celulares y con el acceso listo', async ({ page }) => {
  await simular(page, 'listo')
  await abrir(page)
  await expect(region(page)).toContainText('Dirección:')
  await expect(region(page)).toContainText('caja.elmolino.ts.net')
  await expect(region(page)).toContainText('Todavía no hay celulares vinculados')
  await expect(vincular(page)).toBeEnabled()
})

test('dispositivos: falta configurar el acceso, no se puede vincular', async ({ page }) => {
  await simular(page, 'sin_configurar')
  await abrir(page)
  await expect(region(page)).toContainText('Falta configurar el acceso desde celulares. Hasta entonces no se puede vincular ninguno.')
  await expect(region(page)).toContainText('Instalá Tailscale en esta PC y entrá con la cuenta del local.')
  await expect(region(page)).toContainText('Corré el preparador que indica la guía de instalación.')
  await expect(region(page)).toContainText('Volvé acá: el aviso se va solo.')
  await expect(vincular(page)).toBeDisabled()
})

test('dispositivos: acceso con problema, dar de baja sigue andando', async ({ page }) => {
  await simular(page, 'con_problema', [UNO])
  await abrir(page)
  await expect(region(page)).toContainText('El acceso desde celulares no está andando. La caja sigue vendiendo igual.')
  await expect(region(page).getByRole('link', { name: 'Ir a Diagnóstico', exact: true })).toBeVisible()
  await expect(vincular(page)).toBeDisabled()
  await expect(fila(page, UNO.nombre).getByRole('button', { name: 'Dar de baja', exact: true })).toBeEnabled()
})

test('dispositivos: si la baja rechaza el PIN, la ventana queda abierta con el error', async ({ page }) => {
  await simular(page, 'listo', [UNO])
  await page.route('**/api/dispositivos/*/baja', (r) => r.fulfill({ status: 403, json: { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } } }))
  await abrir(page)
  await fila(page, UNO.nombre).getByRole('button', { name: 'Dar de baja', exact: true }).click()
  const baja = page.getByRole('dialog', { name: `Dar de baja «${UNO.nombre}»`, exact: true })
  await baja.getByLabel('PIN del Dueño').fill('0000')
  await page.keyboard.press('Enter')
  await expect(baja.getByRole('alert')).toBeVisible()
  await expect(ventanaPin(page)).toHaveCount(0)
})
