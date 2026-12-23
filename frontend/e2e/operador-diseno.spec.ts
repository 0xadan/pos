// T-PC4-02 (RN-21, RF-32, HU-03 @PC-4), plan de pantalla §10: capturas de cada estado que tiene dibujo en
// ../pos-rediseno/almacen/project/ (CajaOperador*, Operador*, PinDueno*, CajaSinPermiso, Usuarios*, ConfigCajero),
// con el nombre del artboard. Solo corre con CAPTURAS_DIR=<carpeta>. No toca el estado del backend compartido:
// el operador, la lista de usuarios y los errores 403/429/409 se simulan con page.route (nunca se le erra el PIN al
// Dueño real) y la hora se fija en las 15:00 de Buenos Aires (18:00 UTC) para que «Bloqueado hasta 15:05» sea estable.
import { expect, test, type Page, type Route } from '@playwright/test'
import { EAN_COCA, ORIGEN, PIN_E2E, TITULO_COBRO, abrirEmparejada, asegurarCocaCola, asegurarProducto, asegurarTurnoAbierto, elegirCuenta, elegirMedio, escanearConLector, irAConfiguracion, limpiarTicketSiExiste, ventanaPin } from './ayudas'

const CARPETA = process.env.CAPTURAS_DIR ?? ''
test.skip(!CARPETA, 'sin CAPTURAS_DIR')
test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const AHORA = new Date('2026-12-17T18:00:00Z')
type Rol = 'DUENO' | 'CAJERO'
const DUENO = { usuario_id: 1, nombre: 'Dueño', rol: 'DUENO' as Rol }
const ANA = { usuario_id: 2, nombre: 'Ana', rol: 'CAJERO' as Rol }

const LISTA = {
  usuarios: [
    { id: 1, nombre: 'Dueño', rol: 'DUENO', bloqueado_hasta: null },
    { id: 2, nombre: 'Ana', rol: 'CAJERO', bloqueado_hasta: null },
    { id: 3, nombre: 'Lucas', rol: 'CAJERO', bloqueado_hasta: null },
    { id: 4, nombre: 'Marta', rol: 'CAJERO', bloqueado_hasta: '2026-12-17T18:05:00Z' },
  ],
}
const SOLO_DUENO = { usuarios: [LISTA.usuarios[0]] }

const json = (r: Route, status: number, body: unknown, headers: Record<string, string> = {}) =>
  r.fulfill({ status, contentType: 'application/json', headers, body: JSON.stringify(body) })
const err = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })

interface Escena {
  op: typeof DUENO
  verificado?: boolean
  lista?: unknown
  /** 'error' = GET /api/usuarios falla. */
  listaError?: boolean
}

/** Instala los mocks y la hora, y deja la caja emparejada con esa escena. */
async function preparar(page: Page, e: Escena): Promise<void> {
  await page.clock.setFixedTime(AHORA)
  await page.route(
    (u) => u.pathname === '/api/operador',
    (r) => (r.request().method() === 'GET' ? json(r, 200, { operador: { ...e.op, dueno_verificado: e.verificado === true } }) : r.fallback()),
  )
  await page.route(
    (u) => u.pathname === '/api/usuarios',
    (r) => {
      if (r.request().method() !== 'GET') return r.fallback()
      if (e.listaError) return json(r, 500, err('error_interno', 'Falló.'))
      return json(r, 200, e.lista ?? LISTA)
    },
  )
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText(e.op.nombre)
  await page.evaluate(async () => document.fonts.ready)
}

async function cap(page: Page, nombre: string): Promise<void> {
  await page.waitForTimeout(250)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

async function abrirU(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('u')
  const m = page.getByRole('dialog', { name: 'Cambiar operador' })
  await expect(m).toBeVisible()
  await expect(m.getByTestId('operador-fila').first()).toBeVisible()
}

const respuestaPinMalo = (r: Route) => json(r, 403, err('pin_incorrecto', 'PIN incorrecto.'))
const respuestaBloqueo = (r: Route) => json(r, 429, err('pin_bloqueado', 'Demasiados intentos.'), { 'Retry-After': '300' })

async function pinPantalla(page: Page, pin: string): Promise<void> {
  const v = page.getByRole('dialog').last()
  // La ventana del PIN tiene un solo campo; la de operador todavía tiene teclado en pantalla.
  if (await v.getByTestId('ventana-pin-campo').count()) await v.getByTestId('ventana-pin-campo').fill(pin)
  else for (const d of pin) await v.locator(`[data-tecla="${d}"]`).click()
}

test('capturas: la cabecera de la caja según el operador', async ({ page }) => {
  await preparar(page, { op: ANA })
  await cap(page, 'CajaOperadorCajero')
  await page.setViewportSize({ width: 1920, height: 1080 })
  await cap(page, 'CajaOperadorCajero1920')
})

test('capturas: Dueño sin verificar', async ({ page }) => {
  await preparar(page, { op: DUENO })
  await cap(page, 'CajaOperadorDueno')
})

test('capturas: Dueño verificado', async ({ page }) => {
  await preparar(page, { op: DUENO, verificado: true })
  await cap(page, 'CajaOperadorDuenoVerificado')
  await page.setViewportSize({ width: 1920, height: 1080 })
  await cap(page, 'CajaOperadorDuenoVerificado1920')
})

test('capturas: Cambiar operador (lista, PIN, PIN malo, bloqueado)', async ({ page }) => {
  await preparar(page, { op: ANA })
  await abrirU(page)
  await cap(page, 'OperadorLista')
  const m = page.getByRole('dialog', { name: 'Cambiar operador' })
  await m.getByTestId('operador-fila').filter({ hasText: 'Lucas' }).click()
  await expect(m.getByLabel('PIN de Lucas')).toBeFocused()
  await cap(page, 'OperadorPin')

  await page.route((u) => u.pathname === '/api/operador', (r) => (r.request().method() === 'POST' ? respuestaPinMalo(r) : r.fallback()))
  await m.getByLabel('PIN de Lucas').fill('9999')
  await page.keyboard.press('Enter')
  await expect(m.getByRole('alert')).toContainText('PIN incorrecto')
  await cap(page, 'OperadorPinMalo')

  await page.unroute((u) => u.pathname === '/api/operador')
  await page.route((u) => u.pathname === '/api/operador', (r) => (r.request().method() === 'POST' ? respuestaBloqueo(r) : json(r, 200, { operador: { ...ANA, dueno_verificado: false } })))
  await m.getByLabel('PIN de Lucas').fill('9999')
  await page.keyboard.press('Enter')
  await expect(m.getByText('Demasiados intentos.')).toBeVisible()
  await cap(page, 'OperadorBloqueado')
})

test('capturas: PIN del Dueño con un Cajero operando', async ({ page }) => {
  await preparar(page, { op: ANA })
  await asegurarCocaCola(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)

  const abrirDescuento = async () => {
    await page.waitForTimeout(150)
    await page.keyboard.press('d')
    const modal = page.getByRole('dialog', { name: 'Descuento o recargo' }).or(page.getByRole('dialog').first())
    await expect(modal).toBeVisible()
    await modal.getByRole('radio', { name: 'Porcentaje' }).click()
    await modal.getByLabel(/^(Cuánto|Porcentaje|Importe)/i).fill('10')
    await modal.getByRole('button', { name: /^(Aplicar|Descontar)/ }).click()
    await expect(ventanaPin(page)).toBeVisible()
  }
  await abrirDescuento()
  await cap(page, 'PinDuenoCajero')

  await page.route('**/api/caja/ticket/ajustes', respuestaPinMalo)
  await pinPantalla(page, '9999')
  await page.getByRole('dialog').last().getByRole('button', { name: 'Aceptar' }).click()
  await expect(ventanaPin(page).getByRole('alert')).toBeVisible()
  await cap(page, 'PinDuenoMalo')

  await page.unroute('**/api/caja/ticket/ajustes')
  await page.route('**/api/caja/ticket/ajustes', respuestaBloqueo)
  await pinPantalla(page, '9999')
  await page.getByRole('dialog').last().getByRole('button', { name: 'Aceptar' }).click()
  await expect(ventanaPin(page).getByText('Demasiados intentos.')).toBeVisible()
  await cap(page, 'PinDuenoBloqueado')
})

test('capturas: cobro a mano con un Cajero', async ({ page }) => {
  await preparar(page, { op: ANA })
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  const cuit = await page.request.put(
    '/api/fiscal/cuits/20300000011',
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(cuit.status(), await cuit.text()).toBe(200)
  const alta = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit: '20300000011', tipo: 'MANUAL', nombre: `Captura ${Date.now()}`, alias: null, cvu: null, terminal_id: 'TERM-CAP', admite_transferencia: false, admite_qr: false, admite_tarjeta: true, pin: PIN_E2E }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const cuenta = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    const ean = '7798001023998'
    await asegurarProducto(page, { nombre: 'Queso Horma Captura', precioCentavos: 125_050, codigos: [{ codigo: ean }] })
    await escanearConLector(page, ean)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await page.route('**/api/caja/ticket/cobrar', (r) => json(r, 409, err('pin_requerido', 'Hace falta el PIN del Dueño.')))
    await page.waitForTimeout(150)
    await page.keyboard.press(' ')
    const modal = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(modal).toBeVisible()
    await elegirMedio(page, 'TARJETA')
    const sub = modal.getByTestId('cobro-tarjeta')
    await elegirCuenta(sub, cuenta)
    await sub.getByLabel('Marca').fill('Prex')
    await sub.getByLabel('Lote').fill('L001')
    await sub.getByLabel('Cupón').fill(`CUP-${Date.now()}`)
    await page.keyboard.press('Enter')
    await expect(ventanaPin(page)).toBeVisible()
    await expect(ventanaPin(page).getByTestId('ventana-pin-linea')).toHaveText('Cobro a mano de $1.250,50')
    await cap(page, 'PinDuenoCobroManual')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
  }
})

test('capturas: sin permiso', async ({ page }) => {
  await preparar(page, { op: ANA })
  await asegurarCocaCola(page)
  await page.route('**/api/caja/ticket/escanear', (r) => json(r, 403, err('sin_permiso', 'Esto lo puede hacer solo el Dueño.')), { times: 1 })
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-sin-permiso')).toBeVisible()
  await cap(page, 'CajaSinPermiso')
})

test('capturas: Usuarios en Configuración', async ({ page }) => {
  await preparar(page, { op: DUENO, verificado: true })
  await irAConfiguracion(page, 'usuarios')
  const reg = page.getByRole('region', { name: 'Usuarios', exact: true })
  await expect(reg.getByTestId('usuario-fila').first()).toBeVisible()
  await cap(page, 'Usuarios')

  // Alta, alta con error, cambio de PIN y baja.
  await reg.getByRole('button', { name: '+ Nuevo cajero', exact: true }).click()
  const alta = page.getByRole('dialog', { name: 'Nuevo cajero', exact: true })
  await expect(alta).toBeVisible()
  await alta.getByLabel('Nombre', { exact: true }).fill('Lucía')
  await alta.getByLabel('PIN del cajero', { exact: true }).fill('4321')
  await alta.getByLabel('Repetí el PIN', { exact: true }).fill('4321')
  await cap(page, 'UsuariosAlta')
  await page.route((u) => u.pathname === '/api/usuarios', (r) => (r.request().method() === 'POST' ? json(r, 409, err('nombre_repetido', 'Ya hay un cajero con ese nombre.')) : r.fallback()))
  await alta.getByLabel('Nombre', { exact: true }).fill('Ana')
  await alta.getByRole('button', { name: 'Crear cajero', exact: true }).click()
  await expect(alta.getByRole('alert')).toContainText('Ya hay un cajero con ese nombre.')
  await cap(page, 'UsuariosAltaError')
  await alta.getByRole('button', { name: 'Cerrar', exact: true }).click()
  await expect(alta).toHaveCount(0)

  const fila = (n: string) => reg.getByTestId('usuario-fila').filter({ hasText: n })
  await fila('Marta').getByRole('button', { name: 'Cambiar PIN', exact: true }).click()
  const cambio = page.getByRole('dialog', { name: 'Cambiar el PIN de Marta', exact: true })
  await expect(cambio).toBeVisible()
  await cambio.getByLabel('PIN nuevo', { exact: true }).fill('5678')
  await cambio.getByLabel('Repetí el PIN nuevo', { exact: true }).fill('5678')
  await cap(page, 'UsuariosCambioPin')
  await cambio.getByRole('button', { name: 'Cerrar', exact: true }).click()
  await expect(cambio).toHaveCount(0)

  await fila('Lucas').getByRole('button', { name: 'Dar de baja', exact: true }).click()
  const baja = page.getByRole('dialog', { name: '¿Dar de baja a Lucas?', exact: true })
  await expect(baja).toBeVisible()
  await cap(page, 'UsuariosBaja')
})

test('capturas: Usuarios sin cajeros', async ({ page }) => {
  await preparar(page, { op: DUENO, verificado: true, lista: SOLO_DUENO })
  await irAConfiguracion(page, 'usuarios')
  await expect(page.getByText('Todavía no hay cajeros.')).toBeVisible()
  await cap(page, 'UsuariosVacia')
})

test('capturas: Usuarios con error', async ({ page }) => {
  await preparar(page, { op: DUENO, verificado: true, listaError: true })
  await irAConfiguracion(page, 'usuarios')
  await expect(page.getByText('No se pudieron cargar los usuarios.')).toBeVisible()
  await cap(page, 'UsuariosError')
})

test('capturas: Configuración con un Cajero', async ({ page }) => {
  await preparar(page, { op: ANA })
  await irAConfiguracion(page)
  await expect(page.getByTestId('barra-gestion')).toContainText('Ana · Cajero')
  await cap(page, 'ConfigCajero')
})
