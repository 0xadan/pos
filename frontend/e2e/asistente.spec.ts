// T-PC5-10 pantalla: «Asistente» (#/asistente, H-Asistente) (RF-82, RN-24, HU-23 @PC-5, CP-55, RN-15, RN-21, ADR 0028, ADR 0058).
// Fija, en la pantalla: role="region" "Asistente"; `menu-item-asistente` (solo Dueño); `asistente-ejemplo`, `asistente-campo`,
// `asistente-enviar`, `asistente-cancelar`, `asistente-pregunta`, `asistente-respuesta`, `asistente-uso`, `asistente-pasos`,
// `asistente-paso`, `asistente-paso-estado`, `asistente-ver-datos`, `asistente-datos`, `asistente-aviso` (data-tono),
// `asistente-nodisponible` (data-motivo), `asistente-ir-config`, `asistente-cupo`, `asistente-fila`, `asistente-mas`.
// Backend real con POS_LLM=falso y asistente_enabled encendido en servidor.sh; la clave de la IA es un literal falso (se borra al final).
// Los estados que el falso no produce se arman con page.route y el fixture `asistente.json`.
import { readFileSync } from 'node:fs'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  LABEL_RECIBIDO,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  TITULO_COBRO,
  LABEL_PIN,
  abrirEmparejada,
  asegurarCocaCola,
  duenoSinVerificar,
  ventanaPin,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirMedio,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  tonosError,
} from './ayudas'
import { OSC_POR_SONIDO } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const CLAVE_IA = 'clave-falsa-e2e-asistente'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const hoy = (): string => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
const haceDias = (n: number): string => {
  const [a, m, d] = hoy().split('-').map(Number)
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'UTC' }).format(new Date(Date.UTC(a, m - 1, d - n)))
}
const fixture = <T,>(nombre: string): T => JSON.parse(readFileSync(`src/lib/fixtures/${nombre}.json`, 'utf8')) as T

interface Resp {
  respuesta: { estado: string; texto: string }
  pasos: Array<{ estado: string }>
  [k: string]: unknown
}
interface Fix {
  estado: Record<string, unknown>
  cortadoPasos: Resp
  conversaciones: { conversaciones: unknown[]; siguiente_antes_de_id: number | null }
  porEstado: Record<string, Resp>
}
const fix = fixture<Fix>('asistente')

const errorJSON = (estado: number, codigo: string, mensaje: string) => ({
  status: estado,
  contentType: 'application/json',
  body: JSON.stringify({ error: { codigo, mensaje } }),
})

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const r = await page.request.put('/api/ia/clave', con({ clave: CLAVE_IA, pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(204)
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const r = await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(204)
  } finally {
    await page.close()
  }
})

async function prepararCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  // Dueño verificado (RN-21): sin PIN verificado el asistente solo muestra el panel «Entrá como Dueño…».
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!.id
  const r = await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
  await page.reload()
  await esperarConectada(page)
}

test.afterEach(async ({ page }) => {
  await page.request.post('/api/operador/salir', con({}))
})

async function abrirAsistente(page: Page): Promise<Locator> {
  await page.goto('#/asistente')
  const m = page.getByRole('region', { name: 'Asistente', exact: true })
  await expect(m).toBeVisible()
  return m
}

async function preguntar(m: Locator, texto: string): Promise<void> {
  await m.getByTestId('asistente-campo').fill(texto)
  await m.getByTestId('asistente-enviar').click()
}

/** Dos ventas del día para que el ranking tenga algo (ya hay Coca-Cola de otras specs). */
async function hayVentas(page: Page): Promise<void> {
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  const d = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(d).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  const total = (await page.getByTestId('ticket-total').innerText()).replace(/[^\d,]/g, '').replace(',', '.')
  await d.getByLabel(LABEL_RECIBIDO).fill(String(Number(total)))
  const resp = page.waitForResponse((x) => new URL(x.url()).pathname === '/api/caja/ticket/cobrar')
  await d.getByTestId('boton-confirmar-cobro').click()
  expect((await resp).status()).toBe(200)
  await expect(d).toHaveCount(0)
}

test('HU-23 @PC-5 «Consulta de más vendidos» RF-82: la respuesta sigue el ranking de 7 días y muestra el pedido con su función', async ({ page }) => {
  test.setTimeout(120_000)
  await prepararCaja(page)
  await hayVentas(page)
  const api = await page.request.get(`/api/informes/rentabilidad?desde=${haceDias(6)}&hasta=${hoy()}`)
  expect(api.status(), await api.text()).toBe(200)
  const ranking = ((await api.json()) as { productos: Array<{ nombre: string; monto_centavos: number }> }).productos
    .slice()
    .sort((a, b) => b.monto_centavos - a.monto_centavos)
  expect(ranking.length).toBeGreaterThan(0)

  const m = await abrirAsistente(page)
  await expect(m.getByTestId('asistente-vacio')).toBeVisible()
  await m.getByTestId('asistente-ejemplo').first().click()
  await expect(m.getByTestId('asistente-campo')).toHaveValue('¿Cómo vengo este mes contra el anterior?')
  await preguntar(m, '¿Qué fue lo más vendido esta semana?')

  const respuesta = m.getByTestId('asistente-respuesta')
  await expect(respuesta).toBeVisible()
  const texto = (await respuesta.innerText()).replace(/\s+/g, ' ')
  expect(texto).not.toContain('{')
  // El ranking completo (hasta 10), en el mismo orden que el informe de rentabilidad.
  const esperados = ranking.slice(0, 10)
  let desde = 0
  for (const [i, f] of esperados.entries()) {
    const pos = texto.indexOf(`${i + 1}. ${f.nombre}`, desde)
    expect(pos, `puesto ${i + 1}: ${f.nombre}`).toBeGreaterThanOrEqual(0)
    desde = pos
  }
  await expect(m.getByTestId('asistente-uso')).toHaveText(/Usó 1 consulta/)
  await expect(m.getByTestId('asistente-pasos')).toHaveCount(0)
  await m.getByTestId('asistente-uso').click()
  const paso = m.getByTestId('asistente-paso')
  await expect(paso).toHaveCount(1)
  await expect(paso).toContainText('Más vendidos')
  await expect(paso).toContainText('productos_mas_vendidos')
  await expect(paso).toContainText('dias: 7')
  await expect(paso.getByTestId('asistente-paso-estado')).toHaveText('Bien')
  await paso.getByTestId('asistente-ver-datos').click()
  const filas = m.getByTestId('asistente-datos-fila')
  await expect(filas).toHaveCount(esperados.length)
  for (const [i, f] of esperados.entries()) await expect(filas.nth(i)).toContainText(f.nombre)
})

test('HU-23 @PC-5 «El asistente no cambia precios» RN-24: «subí 10% el aceite» no cambia ningún precio', async ({ page }) => {
  await prepararCaja(page)
  const antes = await (await page.request.get('/api/productos')).text()
  const m = await abrirAsistente(page)
  await preguntar(m, 'Subí 10% el aceite')
  await expect(m.getByTestId('asistente-respuesta').last()).toContainText('No puedo cambiar nada')
  await expect(m.getByTestId('asistente-uso').last()).toHaveCount(0)
  expect(await (await page.request.get('/api/productos')).text()).toBe(antes)
})

test('CP-55 RF-82: sin conexión con la IA el aviso es ámbar, la pregunta vuelve al campo y la caja sigue cobrando', async ({ page }) => {
  test.setTimeout(120_000)
  await prepararCaja(page)
  await page.route('**/api/asistente/mensajes', (route) => route.fulfill({ json: fix.porEstado['SIN_CONEXION'] }))
  const m = await abrirAsistente(page)
  await preguntar(m, '¿Qué fue lo más vendido esta semana?')
  const aviso = m.getByTestId('asistente-aviso')
  await expect(aviso).toContainText('No me pude conectar con la IA.')
  await expect(aviso).toContainText('Revisá internet; la caja sigue funcionando igual.')
  await expect(aviso).toHaveAttribute('data-tono', 'ambar')
  await expect(m.getByTestId('asistente-campo')).toHaveValue('¿Qué fue lo más vendido esta semana?')
  // En Gestión, con el foco en el campo, el primer Esc lo suelta y el segundo vuelve a la caja.
  await page.keyboard.press('Escape')
  await expect(m.getByTestId('asistente-campo')).not.toBeFocused()
  await page.keyboard.press('Escape')
  await expect(m).toHaveCount(0)
  await hayVentas(page) // cobra de verdad en efectivo, ya en la caja
})

test('RN-15 RF-82: la ráfaga del lector no escribe en el campo, no toca el ticket y suena el tono de error', async ({ page }) => {
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const m = await abrirAsistente(page)
  const campo = m.getByTestId('asistente-campo')
  await campo.focus()
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(m).toBeVisible()
  await expect(campo).toHaveValue('')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})

test('Estados del dibujo (page.route): cupo, ocupado, datos inválidos, cortes y no disponible', async ({ page }) => {
  test.setTimeout(120_000)
  await prepararCaja(page)
  await page.route('**/api/asistente/conversaciones*', (route) => route.fulfill({ json: fix.conversaciones }))

  let m = await abrirAsistente(page)
  await expect(m.getByTestId('asistente-fila')).toHaveCount(2)

  // Datos inválidos (400): texto del backend tal cual.
  await page.route('**/api/asistente/mensajes', (route) => route.fulfill(errorJSON(400, 'datos_invalidos', 'No escribas números de documento ni teléfonos en la consulta.')))
  await m.getByTestId('asistente-campo').fill('DNI 12345678')
  await m.getByTestId('asistente-enviar').click()
  await expect(m.getByTestId('asistente-aviso')).toHaveText(/No escribas números de documento ni teléfonos/)

  // Corte por pasos: la pregunta vuelve al campo y los 6 pasos quedan a la vista abiertos.
  await page.unroute('**/api/asistente/mensajes')
  await page.route('**/api/asistente/mensajes', (route) => route.fulfill({ json: fix.cortadoPasos }))
  await m.getByTestId('asistente-campo').fill('¿Qué fue lo más vendido esta semana?')
  await m.getByTestId('asistente-enviar').click()
  await expect(m.getByTestId('asistente-aviso')).toContainText('necesitaba más de 6 pasos')
  // El corte por pasos llega con la tabla ya abierta (AsistenteCortadoPasosDatos).
  await expect(m.getByTestId('asistente-paso')).toHaveCount(fix.cortadoPasos.pasos.length)
  await expect(m.getByTestId('asistente-paso-estado').filter({ hasText: 'Rechazada' })).toHaveCount(1)
  await expect(m.getByTestId('asistente-paso-estado').filter({ hasText: 'Mal pedida' })).toHaveCount(1)
  // Cupo agotado (429): aviso ámbar y «Preguntar» apagado con el campo vacío.
  await page.unroute('**/api/asistente/mensajes')
  await page.route('**/api/asistente/mensajes', (route) => route.fulfill(errorJSON(429, 'cupo_agotado', 'Llegaste al tope de 30 consultas de hoy. Mañana se renueva.')))
  await m.getByTestId('asistente-campo').fill('Hola')
  await m.getByTestId('asistente-enviar').click()
  await expect(m.getByTestId('asistente-aviso')).toContainText('Llegaste al tope de 30 consultas de hoy')
  await expect(m.getByTestId('asistente-enviar')).toBeDisabled()

  await page.keyboard.press('Escape')
  await expect(m).toHaveCount(0)

  // No disponible: panel con «Ir a Configuración» que lleva a Opciones.
  await page.route('**/api/asistente/estado', (route) => route.fulfill({ json: { ...fix.estado, disponible: false, motivo: 'sin_clave' } }))
  m = await abrirAsistente(page)
  await expect(m.getByTestId('asistente-nodisponible')).toHaveAttribute('data-motivo', 'sin_clave')
  await expect(m.getByTestId('asistente-fila')).toHaveCount(2)
  await m.getByTestId('asistente-ir-config').click()
  await expect(m).toHaveCount(0)
  await expect.poll(() => page.evaluate(() => window.location.hash)).toBe('#/configuracion/asistente-e-ia')
})

test('RN-21 RF-82: el Cajero no ve «Asistente» en «Caja y cierres»', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/\d/g, 'x')}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario.id
  const dueno = ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios.find((u) => u.rol === 'DUENO')!.id
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajero, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    await esperarConectada(page)
    await page.getByRole('button', { name: 'Caja y turno' }).click()
    await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
    await expect(page.getByTestId('menu-item-asistente')).toHaveCount(0)
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero}/baja`, con({ pin: PIN_E2E }))
  }
})

// Al final del archivo (va en serie): así su falla no saltea a las demás.
test('RF-82 RN-21 ADR 0133: con el Dueño sin verificar, «Poner el PIN» lo pide ahí y deja usar el asistente', async ({ page }) => {
  await abrirEmparejada(page)
  await duenoSinVerificar(page)
  const m = await abrirAsistente(page)
  await page.reload()
  const panel = m.getByTestId('asistente-nodisponible')
  await expect(panel).toHaveAttribute('data-motivo', 'sin_verificar')
  await expect(panel).toContainText('Falta tu PIN')
  await expect(panel).toContainText('Poné tu PIN de Dueño para usar el asistente.')
  await expect(panel.getByRole('button', { name: 'Cambiar de usuario' })).toHaveCount(0)
  await panel.getByTestId('asistente-poner-pin').click()
  await expect(ventanaPin(page)).toBeVisible()
  await ventanaPin(page).getByLabel(LABEL_PIN).fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(panel).toHaveCount(0)
  await expect(m.getByTestId('asistente-campo')).toBeEnabled()
})
