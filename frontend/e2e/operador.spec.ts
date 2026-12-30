// T-PC4-02 tanda 1 (RF-32, RN-21, RN-15, HU-03 @PC-4): cambiar de operador con U sin perder el ticket, indicador
// de la cabecera con «Salir» (solo con el Dueño verificado), PIN malo con «Elegir otro», bloqueo con la hora y
// lector ignorado mientras el modal está abierto. El backend se comparte entre specs: NUNCA se le erra el PIN al
// Dueño; todo lo de PIN malo y bloqueo se hace con cajeros de nombre al azar que se dan de baja al final, y cada
// prueba deja el operador en el Dueño sin verificar.
//
// Contrato de pantalla que asume la spec (ModalOperador, IndicadorOperador y VentanaPin de T-PC4-02):
//   - Indicador de la cabecera: [data-testid="indicador-operador"], con el nombre y «Cajero» / «sin verificar» /
//     «Dueño ✓». Con el Dueño verificado trae el botón «Salir» (sin PIN); con otro estado, no.
//   - U (o tocar el indicador) abre role="dialog" «Cambiar operador» (aria-labelledby="titulo-operador"). Paso 1: la
//     lista, filas [data-testid="operador-fila"] con la inicial y el nombre; la del operador actual dice «Operando
//     ahora»; una bloqueada, «Bloqueado hasta HH:MM». Paso 2 (mismo dialog): campo con etiqueta «PIN de <nombre>»,
//     botón «Elegir otro» y errores en role="alert": «✕ PIN incorrecto.» (403), «Demasiados intentos.» (429, con
//     el botón deshabilitado «Bloqueado hasta HH:MM», hora de Buenos Aires).
//   - Al aceptar: se cierra, el foco vuelve a #campo-codigo y el modo vuelve a ESCANEO. Esc cierra.
//   - Lector (RN-15): modo MODAL, tono de error y [data-testid="aviso-lector"] = «Cerrá esta ventana antes de escanear.».
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  PRODUCTO_REXONA,
  PRODUCTO_YERBA_MANANITA,
  PRODUCTO_YERBA_PLAYADITO,
  PRODUCTO_YERBA_ROSAMONTE,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
} from './ayudas'
import { bajarCajeros } from './ayudas'

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
const TITULO_OPERADOR = 'Cambiar de usuario'
const PIN_CAJERO = '4321'
const HORA = /\d{2}:\d{2}/

function letrasAlAzar(n: number): string {
  const abc = 'abcdefghijklmnopqrstuvwxyz'
  let s = ''
  for (let i = 0; i < n; i++) s += abc[Math.floor(Math.random() * abc.length)]
  return s
}

interface Cajero {
  id: number
  nombre: string
}

/** Crea un cajero por API (PIN del Dueño, el correcto) con nombre al azar. */
async function crearCajero(page: Page): Promise<Cajero> {
  const nombre = `Cajero${letrasAlAzar(8)}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', { headers: { Origin: ORIGEN }, data: { nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E } })
  expect(r.status()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number; nombre: string } }
  return { id: usuario.id, nombre: usuario.nombre }
}

async function bajaCajero(page: Page, c: Cajero): Promise<void> {
  await page.request.post(`/api/usuarios/${c.id}/baja`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
}

interface OperadorApi {
  operador: { usuario_id: number; nombre: string; rol: string; dueno_verificado: boolean }
}

/** Deja la caja con el Dueño sin verificar (PIN correcto, nunca uno malo) para no ensuciar otras specs. */
async function restaurarDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!
  const r = await page.request.post('/api/operador', { headers: { Origin: ORIGEN }, data: { usuario_id: dueno.id, pin: PIN_E2E } })
  expect(r.status()).toBe(200)
  const s = await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN } })
  expect(((await s.json()) as OperadorApi).operador).toMatchObject({ rol: 'DUENO', dueno_verificado: false })
}

async function limpiarEsperaYTicket(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  for (;;) {
    const r = await page.request.get('/api/caja/espera')
    if (r.status() !== 200) return
    const data = (await r.json()) as { tickets: Array<{ id: number }> }
    if (data.tickets.length === 0) return
    const ret = await page.request.post(`/api/caja/espera/${data.tickets[0].id}/retomar`, { headers: { Origin: ORIGEN } })
    expect(ret.status()).toBe(200)
    await limpiarTicketSiExiste(page)
  }
}

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await restaurarDueno(page)
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
  await limpiarEsperaYTicket(page)
}

const indicador = (page: Page): Locator => page.getByTestId('indicador-operador')
const modalOperador = (page: Page): Locator => page.getByRole('dialog', { name: TITULO_OPERADOR })
const filaOperador = (modal: Locator, nombre: string): Locator => modal.getByTestId('operador-fila').filter({ hasText: nombre })

/** U (la tecla del mapa) y espera el modal con la lista cargada. */
async function abrirConU(page: Page): Promise<Locator> {
  await page.waitForTimeout(150)
  await page.keyboard.press('u')
  const modal = modalOperador(page)
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(modal.getByTestId('operador-fila').first()).toBeVisible()
  return modal
}

/** Escribe el PIN del elegido (campo «PIN de <nombre>») y lo acepta con Enter. */
async function escribirPinOperador(page: Page, modal: Locator, nombre: string, pin: string): Promise<void> {
  const campo = modal.getByLabel(`PIN de ${nombre}`)
  await expect(campo).toBeFocused()
  await campo.fill(pin)
  await page.keyboard.press('Enter')
}

/** Elige a `nombre` en la lista y le pone el PIN. */
async function cambiarA(page: Page, nombre: string, pin: string): Promise<Locator> {
  const modal = await abrirConU(page)
  await filaOperador(modal, nombre).click()
  await expect(modal.getByText(`PIN de ${nombre}`).first()).toBeVisible()
  await escribirPinOperador(page, modal, nombre, pin)
  return modal
}

/** HH:MM de Buenos Aires de una hora UTC ISO (para comparar con lo que pinta la pantalla). */
function horaBA(iso: string): string {
  return new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false }).format(new Date(iso))
}

/** Ese HH:MM, o el minuto anterior o el siguiente (la pantalla suma Retry-After a su propio reloj). */
function horasAceptables(iso: string): RegExp {
  const base = new Date(iso).getTime()
  const hs = [-60_000, 0, 60_000].map((d) => horaBA(new Date(base + d).toISOString()))
  return new RegExp(`(${hs.join('|')})`)
}

test.afterEach(async ({ page }) => {
  // Aunque una prueba falle, la caja no queda con un cajero: sin eso las otras specs verían otro operador.
  await restaurarDueno(page).catch(() => undefined)
})

// @PC-4 HU-03 «Cambiar operador sin perder el ticket», RF-32, RN-21, RN-15.
test('operador: @PC-4 HU-03 U con un ticket de 4 ítems en espera, PIN de Cajero y Q lo muestra al nuevo operador', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  for (const p of [PRODUCTO_REXONA, PRODUCTO_YERBA_MANANITA, PRODUCTO_YERBA_PLAYADITO, PRODUCTO_YERBA_ROSAMONTE]) await asegurarProducto(page, p)
  const cajero = await crearCajero(page)
  try {
    for (const ean of [EAN_COCA, PRODUCTO_REXONA.codigos![0].codigo, PRODUCTO_YERBA_MANANITA.codigos![0].codigo, PRODUCTO_YERBA_PLAYADITO.codigos![0].codigo]) {
      await escanearConLector(page, ean)
    }
    await expect(page.getByTestId('ticket-item')).toHaveCount(4)
    const total = await page.getByTestId('ticket-total').textContent()
    await page.keyboard.press('F3')
    await expect(page.getByTestId('ticket-item')).toHaveCount(0)
    await expect(page.getByTestId('indicador-espera')).toHaveText(/1$/)

    // Indicador del Dueño sin verificar: «Dueño · sin verificar», sin «Salir».
    await expect(indicador(page)).toContainText('Dueño')
    await expect(indicador(page)).toContainText('sin verificar')
    await expect(indicador(page).getByRole('button', { name: 'Salir' })).toHaveCount(0)

    // U: la lista marca al operador actual y trae al cajero con su rol.
    const modal = await abrirConU(page)
    await expect(filaOperador(modal, 'Dueño')).toContainText('Operando ahora')
    await expect(filaOperador(modal, cajero.nombre)).toContainText('Cajero')
    await expect(filaOperador(modal, cajero.nombre)).not.toContainText('Operando ahora')
    await filaOperador(modal, cajero.nombre).click()
    await expect(modal.getByText(`PIN de ${cajero.nombre}`).first()).toBeVisible()
    await expect(modal.getByRole('button', { name: `Entrar como ${cajero.nombre}` })).toBeVisible()
    await escribirPinOperador(page, modal, cajero.nombre, PIN_CAJERO)

    // Se cierra, el foco vuelve a Código y la cabecera dice quién opera.
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
    await expect(page.locator('#campo-codigo')).toBeFocused()
    await expect(indicador(page)).toContainText(cajero.nombre)
    await expect(indicador(page)).toContainText('Cajero')
    await expect(indicador(page).getByRole('button', { name: 'Salir' })).toHaveCount(0)
    const op = (await (await page.request.get('/api/operador')).json()) as OperadorApi
    expect(op.operador).toMatchObject({ nombre: cajero.nombre, rol: 'CAJERO' })

    // El ticket en espera sigue ahí: el nuevo operador lo ve con Q, con sus 4 ítems.
    await expect(page.getByTestId('indicador-espera')).toHaveText(/1$/)
    await page.keyboard.press('q')
    const espera = page.getByRole('dialog', { name: 'Tickets en espera' })
    await expect(espera).toBeVisible()
    const fila = espera.getByTestId('espera-fila').first()
    await expect(fila).toContainText('4 artículos')
    await expect(fila).toContainText(total!.trim())
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('ticket-item')).toHaveCount(4)
    await expect(page.getByTestId('ticket-total')).toHaveText(total!.trim())
  } finally {
    await restaurarDueno(page)
    await bajaCajero(page, cajero)
  }
})

// RN-21, HU-03: PIN malo del cajero → «PIN incorrecto.», el campo se vacía y no cambia el operador.
test('operador: RN-21 PIN incorrecto del Cajero no cambia de operador', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  try {
    const modal = await abrirConU(page)
    await filaOperador(modal, cajero.nombre).click()
    await escribirPinOperador(page, modal, cajero.nombre, '9999')
    await expect(modal.getByRole('alert')).toHaveText('PIN incorrecto.')
    await expect(modal.getByLabel(`PIN de ${cajero.nombre}`)).toHaveValue('')
    await expect(modal).toBeVisible()

    await expect(filaOperador(modal, cajero.nombre)).toBeVisible()
    await expect(filaOperador(modal, 'Dueño')).toContainText('Operando ahora')

    // Esc cierra y sigue operando el Dueño.
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
    await expect(indicador(page)).toContainText('Dueño')
    await expect(page.locator('#campo-codigo')).toBeFocused()
  } finally {
    await bajaCajero(page, cajero)
  }
})

// RN-21, RF-32: el indicador y «Salir» (solo con el Dueño verificado, sin PIN).
test('operador: RN-21 Dueño verificado con U muestra «Dueño ✓» y «Salir» lo baja sin pedir PIN', async ({ page }) => {
  await prepararCaja(page)
  await expect(indicador(page)).toContainText('sin verificar')
  await expect(indicador(page).getByRole('button', { name: 'Salir' })).toHaveCount(0)

  // El Dueño se verifica con su PIN correcto desde la lista.
  const modal = await cambiarA(page, 'Dueño', PIN_E2E)
  await expect(modal).toHaveCount(0)
  await expect(indicador(page)).toContainText('Dueño ✓')
  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await expect(page.getByRole('button', { name: 'Salir del modo Dueño' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('#campo-codigo')).toBeFocused()
  const verificado = (await (await page.request.get('/api/operador')).json()) as OperadorApi
  expect(verificado.operador).toMatchObject({ rol: 'DUENO', dueno_verificado: true })

  // «Salir»: sin ventana de PIN, vuelve a «sin verificar» y el foco queda en Código.
  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await page.getByRole('button', { name: 'Salir del modo Dueño' }).click()
  await expect(indicador(page)).toContainText('sin verificar')
  // Auditoría U-054: se tiene que ver, no solo estar para lectores de pantalla.
  await expect(page.getByTestId('sesion-menu')).toContainText('Dueño · sin verificar')
  await expect(indicador(page).getByRole('button', { name: 'Salir' })).toHaveCount(0)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.locator('#campo-codigo')).toBeFocused()
  const sinVerificar = (await (await page.request.get('/api/operador')).json()) as OperadorApi
  expect(sinVerificar.operador).toMatchObject({ rol: 'DUENO', dueno_verificado: false })
})

// RN-21 (supuesto 3: 5 intentos, 5 minutos): 429 con la hora y la fila bloqueada en la lista. Siempre con un cajero.
test('operador: RN-21 bloqueo con la espera: «Demasiados intentos.» y «Bloqueado hasta HH:MM» (hora de Buenos Aires)', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  try {
    // 5 PIN malos de ese cajero (el quinto lo bloquea): los primeros 4 por API, el 5.º y el 6.º por la pantalla.
    for (let i = 0; i < 4; i++) {
      const r = await page.request.post('/api/operador', { headers: { Origin: ORIGEN }, data: { usuario_id: cajero.id, pin: '0000' } })
      expect(r.status()).toBe(403)
    }
    const modal = await abrirConU(page)
    await filaOperador(modal, cajero.nombre).click()
    await escribirPinOperador(page, modal, cajero.nombre, '0000')
    await expect(modal.getByRole('alert')).toHaveText('PIN incorrecto.')

    // El sexto intento (ya bloqueado, aunque el PIN fuera el bueno) da 429.
    const respuesta = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/operador' && r.request().method() === 'POST')
    await escribirPinOperador(page, modal, cajero.nombre, PIN_CAJERO)
    expect((await respuesta).status()).toBe(429)
    await expect(modal.getByText('Demasiados intentos.')).toBeVisible()
    const boton = modal.getByRole('button', { name: `Entrar como ${cajero.nombre}` })
    await expect(boton).toBeDisabled()
    await expect(modal.getByLabel(`PIN de ${cajero.nombre}`)).not.toBeEditable()

    // La hora sale de lo que dice el backend (bloqueado_hasta), en Buenos Aires.
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; bloqueado_hasta: string | null }> }
    const hasta = lista.usuarios.find((u) => u.id === cajero.id)!.bloqueado_hasta
    expect(hasta).not.toBeNull()
    await expect(filaOperador(modal, cajero.nombre)).toContainText(new RegExp(`Bloqueado hasta las ${horasAceptables(hasta!).source}`))
    expect(await filaOperador(modal, cajero.nombre).textContent()).toMatch(HORA)
    // Sigue operando el Dueño: el 429 no cambia a nadie.
    await expect(filaOperador(modal, 'Dueño')).toContainText('Operando ahora')
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(indicador(page)).toContainText('Dueño')
  } finally {
    await bajaCajero(page, cajero)
  }
})

// RN-15: con el modal abierto la lectura del lector se ignora con error y no entra al ticket ni al campo PIN.
test('operador: RN-15 el lector se ignora con error en la lista y en el paso del PIN', async ({ page }) => {
  await contarTonosError(page)
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  try {
    await asegurarCocaCola(page)
    const modal = await abrirConU(page)

    const antes = await tonosError(page)
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
    await expect(page.getByTestId('ticket-item')).toHaveCount(0)
    await expect(modal).toBeVisible()
    await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

    // Paso 2: la ráfaga no escribe en el campo PIN ni lo envía.
    await filaOperador(modal, cajero.nombre).click()
    const campo = modal.getByLabel(`PIN de ${cajero.nombre}`)
    await expect(campo).toBeFocused()
    const pedidos: string[] = []
    page.on('request', (r) => {
      if (new URL(r.url()).pathname === '/api/operador' && r.method() === 'POST') pedidos.push(r.method())
    })
    await campo.fill(PIN_CAJERO)
    await page.waitForTimeout(150)
    const antes2 = await tonosError(page)
    await escanearConLector(page, EAN_COCA)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes2)
    await page.waitForTimeout(300)
    expect(pedidos).toEqual([])
    await expect(campo).toHaveValue(PIN_CAJERO)
    await expect(modal).toBeVisible()
    await expect(page.getByTestId('ticket-item')).toHaveCount(0)

    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(indicador(page)).toContainText('Dueño')
  } finally {
    await bajaCajero(page, cajero)
  }
})

// @AND-1 CP-127, RF-26, RN-30 (T-AND1-04): el Encargado usa solo el celular.
test('operador: @AND-1 CP-127 el encargado no figura en el cambio de operador ni entra por la API', async ({ page }) => {
  await prepararCaja(page)
  await bajarCajeros(page)
  const nombre = `Enc${letrasAlAzar(8)}`
  const pin = '6183'
  const r = await page.request.post('/api/usuarios', { headers: { Origin: ORIGEN }, data: { nombre, rol: 'ENCARGADO', pin_cajero: pin, pin: PIN_E2E } })
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: Cajero }
  try {
    const modal = await abrirConU(page)
    await expect(filaOperador(modal, 'Dueño')).toBeVisible()
    await expect(filaOperador(modal, nombre)).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    const entrar = await page.request.post('/api/operador', { headers: { Origin: ORIGEN }, data: { usuario_id: usuario.id, pin } })
    expect(entrar.status()).toBe(403)
    expect(((await entrar.json()) as { error: { codigo: string } }).error.codigo).toBe('pin_incorrecto')
  } finally {
    await bajaCajero(page, usuario)
  }
})
