// HU-06 CP-72 RF-91 @PC-4 (T-PC4-08, tanda 2): capturas de los 16 estados con dibujo en ../pos-rediseno/almacen/project/ (CajaNota,
// CajaNotasVarias, CajaNotasVarias1920, CajaNotaLarga, CajaNotaMarcada, CajaNotasConAviso, CajaAvisoTrasNotas, CajaNotasConCliente,
// CajaCierresNotas, Notas, NotasHechas, NotasVacia, NotasError, NotaNueva, NotaNuevaTope, NotaNuevaError), con el nombre del artboard.
// Solo corre con CAPTURAS_DIR=<carpeta>. No ensucia las notas del backend compartido: las listas, la apertura del turno y el operador
// (Ana, Cajera) se simulan con page.route, y la hora se fija en las 8:15 de Buenos Aires (11:15 UTC) para que salgan «ayer 21:05» y
// «hoy 8:12». Los nombres accesibles son los de notas-turno.spec.ts.
// Diferencias conocidas contra los dibujos: CajaAvisoTrasNotas y CajaNotasConCliente no llevan el aviso de salud (T-PC4-04) ni
// «! $3.000 vencidos» (T-PC4-07), que todavía no están programados; CajaNotasConAviso queda igual a CajaNotasVarias.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import {
  NOMBRE_CERRAR_MODAL,
  ORIGEN,
  TITULO_CLIENTE,
  abrirEmparejada,
  asegurarTurnoAbierto,
  limpiarTicketSiExiste,
} from './ayudas'

const CARPETA = process.env.CAPTURAS_DIR ?? ''
test.skip(!CARPETA, 'sin CAPTURAS_DIR')
test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const AHORA = new Date('2026-12-17T11:15:00Z') // hoy 8:15 en Buenos Aires
const APERTURA = '2026-12-17T11:00:00Z' // 8:00: todas las notas de abajo son anteriores
const ANA = { usuario_id: 2, nombre: 'Ana', rol: 'CAJERO' }

interface NotaJSON {
  id: number
  texto: string
  creada_por: string
  creada_en: string
  hecha: boolean
  hecha_por: string | null
  hecha_en: string | null
}
const nota = (id: number, texto: string, por: string, creada: string, hecha?: { por: string; en: string }): NotaJSON => ({
  id,
  texto,
  creada_por: por,
  creada_en: creada,
  hecha: hecha !== undefined,
  hecha_por: hecha?.por ?? null,
  hecha_en: hecha?.en ?? null,
})

const TEXTO_LARGO =
  'Hoy llega el pedido de la distribuidora: controlar que vengan las 6 cajas de aceite y las 4 de yerba, comparar los precios con la boleta anterior y avisarme si cambió algo antes de pagar'
const LACTEOS = nota(1, 'Controlar vencimiento de lácteos', 'Dueño', '2026-12-17T00:05:00Z') // ayer 21:05
const SODERO = nota(2, 'Viene el sodero a las 10. La plata está en el sobre del cajón', 'Ana', '2026-12-17T00:10:00Z') // ayer 21:10
const LARGA = nota(3, TEXTO_LARGO, 'Dueño', '2026-12-17T10:50:00Z') // hoy 7:50
const TRES = [LACTEOS, SODERO, LARGA]
const HECHAS = [
  nota(1, LACTEOS.texto, 'Dueño', LACTEOS.creada_en, { por: 'Ana', en: '2026-12-17T11:12:00Z' }), // ✓ Ana · hoy 8:12
  nota(4, 'Reponer bolsas de la verdulería', 'Ana', '2026-12-12T23:55:00Z', { por: 'Dueño', en: '2026-12-13T11:05:00Z' }), // 12/12 20:55 → ✓ Dueño · 13/12 8:05
  nota(5, 'Cambiar el rollo de la impresora', 'Dueño', '2026-12-12T00:00:00Z', { por: 'Ana', en: '2026-12-12T11:10:00Z' }), // 11/12 21:00 → ✓ Ana · 12/12 8:10
]

const json = (r: Route, status: number, cuerpo: unknown) => r.fulfill({ status, contentType: 'application/json', body: JSON.stringify(cuerpo) })

interface Escena {
  pendientes: NotaJSON[]
  hechas?: NotaJSON[]
  /** 'error' = GET pendientes falla (después de cargar la caja, ver `fallaDesdeElMenu`). */
  fallaPendientes?: boolean
}

/** Mocks de notas, turno (apertura fija) y operador; deja la caja con Ana, turno abierto y sin ticket. */
async function preparar(page: Page, e: Escena): Promise<{ fallar: { valor: boolean } }> {
  const fallar = { valor: false }
  await page.clock.setFixedTime(AHORA)
  await page.route(
    (u) => u.pathname === '/api/operador',
    (r) => (r.request().method() === 'GET' ? json(r, 200, { operador: { ...ANA, dueno_verificado: false } }) : r.fallback()),
  )
  await page.route(
    (u) => u.pathname === '/api/caja/turno',
    async (r) => {
      if (r.request().method() !== 'GET') return r.fallback()
      const real = await r.fetch()
      const cuerpo = (await real.json()) as { turno: { apertura: string } | null }
      if (cuerpo.turno) cuerpo.turno.apertura = APERTURA
      return json(r, real.status(), cuerpo)
    },
  )
  await page.route(
    (u) => u.pathname === '/api/notas-turno',
    (r) => {
      if (r.request().method() !== 'GET') return r.fallback()
      if (new URL(r.request().url()).searchParams.get('estado') === 'hechas') return json(r, 200, { notas: e.hechas ?? [] })
      if (fallar.valor) return json(r, 500, { error: { codigo: 'error_interno', mensaje: 'Falló.' } })
      return json(r, 200, { notas: e.pendientes })
    },
  )
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText('Ana')
  await page.evaluate(async () => {
    for (const k of Object.keys(localStorage)) if (k.startsWith('pos.notas.cerradas.turno=')) localStorage.removeItem(k)
    await document.fonts.ready
  })
  return { fallar }
}

async function cap(page: Page, nombre: string): Promise<void> {
  await page.mouse.move(0, 0)
  await page.waitForTimeout(250)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

const banda = (page: Page): Locator => page.getByRole('region', { name: 'Nota para el turno' })
const modalNotas = (page: Page): Locator => page.getByRole('dialog', { name: 'Notas', exact: true })
const modalNueva = (page: Page): Locator => page.getByRole('dialog', { name: 'Nueva nota', exact: true })

async function recargar(page: Page): Promise<void> {
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText('Ana')
  await page.evaluate(async () => document.fonts.ready)
}

async function abrirNotas(page: Page): Promise<Locator> {
  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  await page.getByTestId('menu-item-notas').click()
  const m = modalNotas(page)
  await expect(m).toBeVisible()
  return m
}

test('capturas: la banda con una nota, con varias y con una larga', async ({ page }) => {
  const { fallar } = await preparar(page, { pendientes: [LACTEOS] })
  void fallar
  await recargar(page)
  await expect(banda(page)).toContainText('Controlar vencimiento de lácteos')
  await expect(banda(page)).toContainText('Dueño · ayer 21:05')
  await cap(page, 'CajaNota')

  await page.unroute((u) => u.pathname === '/api/notas-turno')
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => (r.request().method() === 'GET' ? json(r, 200, { notas: TRES }) : r.fallback()))
  await recargar(page)
  await expect(banda(page).getByRole('button', { name: 'Ver las 3' })).toBeVisible()
  await cap(page, 'CajaNotasVarias')
  await cap(page, 'CajaNotasConAviso') // igual a CajaNotasVarias: el aviso de salud (T-PC4-04) todavía no existe
  await page.setViewportSize({ width: 1920, height: 1080 })
  await cap(page, 'CajaNotasVarias1920')
  await page.setViewportSize({ width: 1366, height: 768 })

  await page.unroute((u) => u.pathname === '/api/notas-turno')
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => (r.request().method() === 'GET' ? json(r, 200, { notas: [LARGA, SODERO] }) : r.fallback()))
  await recargar(page)
  await expect(banda(page)).toContainText('Hoy llega el pedido')
  await expect(banda(page)).toContainText('Dueño · hoy 7:50')
  await expect(banda(page).getByRole('button', { name: 'Ver las 2' })).toBeVisible()
  await cap(page, 'CajaNotaLarga')
})

test('capturas: recién marcada la primera, y notas cerradas con ✕', async ({ page }) => {
  let quedan = TRES
  await preparar(page, { pendientes: TRES })
  await page.unroute((u) => u.pathname === '/api/notas-turno')
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => (r.request().method() === 'GET' ? json(r, 200, { notas: quedan }) : r.fallback()))
  await page.route(/\/api\/notas-turno\/\d+\/hecha$/, (r) => {
    quedan = quedan.slice(1)
    return json(r, 200, { ...HECHAS[0] })
  })
  await recargar(page)
  await expect(banda(page)).toContainText(LACTEOS.texto)
  await banda(page).getByRole('button', { name: 'Hecha' }).click()
  await expect(banda(page)).toContainText(SODERO.texto)
  await expect(banda(page)).toContainText('Ana · ayer 21:10')
  await cap(page, 'CajaNotaMarcada')

  quedan = TRES
  await recargar(page)
  await expect(banda(page)).toContainText(LACTEOS.texto)
  await banda(page).getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(page.getByRole('button', { name: /^3 notas pendientes\. Ver notas$/ })).toBeVisible()
  await cap(page, 'CajaAvisoTrasNotas')
})

test('capturas: cliente asignado y el menú «Caja y cierres» con «Notas»', async ({ page }) => {
  await preparar(page, { pendientes: TRES })
  const nombre = 'Marta Gómez'
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre: `${nombre} ${Date.now()}`, telefono: null, doc_nro: null, limite_centavos: 2_000_000, saldo_inicial_centavos: 0 },
  })
  expect(r.status(), await r.text()).toBe(201)
  const creado = ((await r.json()) as { cliente: { nombre: string } }).cliente.nombre

  await expect(banda(page)).toContainText(LACTEOS.texto)
  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  await expect(page.getByTestId('menu-item-notas')).toContainText('3 pendientes')
  await cap(page, 'CajaCierresNotas')
  await page.keyboard.press('Escape')

  await page.getByTestId('boton-asignar-cliente').click()
  const w = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await w.getByLabel('Buscar cliente').fill(creado)
  await w.getByTestId('cliente-opcion').first().click()
  await expect(w).toHaveCount(0)
  await expect(banda(page)).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^3 notas pendientes\. Ver notas$/ })).toBeVisible()
  await cap(page, 'CajaNotasConCliente')
  await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
})

test('capturas: el modal «Notas» (pendientes, hechas, vacía y con error)', async ({ page }) => {
  const { fallar } = await preparar(page, { pendientes: TRES, hechas: HECHAS })
  let m = await abrirNotas(page)
  await expect(m.getByTestId('nota-tarjeta')).toHaveCount(3)
  await expect(m.getByText('Dueño · ayer 21:05')).toBeVisible()
  await cap(page, 'Notas')
  await m.getByRole('button', { name: NOMBRE_CERRAR_MODAL }).click()

  // Hechas con la recién marcada arriba; la cuenta de «Pendientes» queda en 2.
  await page.unroute((u) => u.pathname === '/api/notas-turno')
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => {
    if (r.request().method() !== 'GET') return r.fallback()
    return new URL(r.request().url()).searchParams.get('estado') === 'hechas' ? json(r, 200, { notas: HECHAS }) : json(r, 200, { notas: [SODERO, LARGA] })
  })
  m = await abrirNotas(page)
  await m.getByRole('tab', { name: 'Hechas' }).click()
  await expect(m.getByText('✓ Ana · hoy 8:12')).toBeVisible()
  await expect(m.getByText('✓ Dueño · 13/12 8:05')).toBeVisible()
  await expect(m.getByText('✓ Ana · 12/12 8:10')).toBeVisible()
  await cap(page, 'NotasHechas')
  await m.getByRole('button', { name: NOMBRE_CERRAR_MODAL }).click()

  await page.unroute((u) => u.pathname === '/api/notas-turno')
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => (r.request().method() === 'GET' ? json(r, 200, { notas: [] }) : r.fallback()))
  m = await abrirNotas(page)
  await expect(m.getByText('No hay notas pendientes.')).toBeVisible()
  await cap(page, 'NotasVacia')
  await m.getByRole('button', { name: NOMBRE_CERRAR_MODAL }).click()

  await page.unroute((u) => u.pathname === '/api/notas-turno')
  void fallar
  await page.route((u) => u.pathname === '/api/notas-turno', (r) => (r.request().method() === 'GET' ? json(r, 500, { error: { codigo: 'error_interno', mensaje: 'Falló.' } }) : r.fallback()))
  m = await abrirNotas(page)
  await expect(m.getByText('No se pudieron cargar las notas.')).toBeVisible()
  await expect(m.getByRole('button', { name: 'Reintentar' })).toBeVisible()
  await cap(page, 'NotasError')
})

test('capturas: «Nueva nota» (vacía, cerca del tope y con error)', async ({ page }) => {
  await preparar(page, { pendientes: TRES })
  const m = await abrirNotas(page)
  await m.getByRole('button', { name: '+ Nueva nota' }).click()
  const n = modalNueva(page)
  const campo = n.getByLabel('Nota', { exact: true })
  await expect(campo).toBeFocused()
  await expect(n.getByTestId('nota-contador')).toHaveText('0 / 200')
  await expect(n.getByRole('button', { name: 'Dejar nota' })).toBeDisabled()
  await cap(page, 'NotaNueva')

  await campo.fill(`${TEXTO_LARGO}. Gracias`)
  await expect(n.getByTestId('nota-contador')).toHaveText('195 / 200')
  await cap(page, 'NotaNuevaTope')

  await page.route('**/api/notas-turno', (r) => (r.request().method() === 'POST' ? json(r, 500, { error: { codigo: 'error_interno', mensaje: 'Falló.' } }) : r.fallback()))
  await campo.fill('Controlar vencimiento de lácteos')
  await expect(n.getByTestId('nota-contador')).toHaveText('32 / 200')
  await n.getByRole('button', { name: 'Dejar nota' }).click()
  await expect(n.getByRole('alert')).toContainText('No se pudo guardar la nota.')
  await cap(page, 'NotaNuevaError')
})
