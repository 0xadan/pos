// HU-06 CP-72 RF-91 @PC-4 (T-PC4-08, tanda 2): notas para el turno siguiente. Plan: docs/tareas/T-PC4-08/02b-plan-pantalla.md.
// Todo con mouse (ADR 0028) salvo F (abrir turno) y el lector. El backend se comparte entre specs: al empezar se marcan hechas las
// notas pendientes que haya (por API) y al terminar se deja la caja con el Dueño y sin notas pendientes.
//
// CONTRATO DE NOMBRES ACCESIBLES (lo que asume esta spec; el programador de la pantalla lo respeta):
//   - Banda de la nota: role="region" con nombre «Nota para el turno» (data-testid="aviso-nota"). Adentro: el texto de la nota
//     (negrita, cortado con «…»), la línea «Dueño · ayer 21:05» (autor · cuándo) y los botones «Hecha», «Ver las N» (solo si N > 1,
//     N = pendientes anteriores a la apertura) y «Cerrar aviso» (✕). Ningún botón toma el foco.
//   - Error al marcar: dentro de la banda, role="alert" con «No se pudo marcar la nota.»
//   - Botón de la cabecera: role="button" con aria-label «N notas pendientes. Ver notas» («1 nota pendiente. Ver notas» con una),
//     texto visible «N notas» / «1 nota». Nunca está junto con la banda.
//   - Encabezado: data-testid="boton-notas", «Notas» y, con pendientes, «Notas · N» (total de pendientes).
//   - Ventana «Notas del turno»: role="dialog"; arriba el campo «Nota nueva (hasta 200 letras)» con su contador
//     (data-testid="nota-contador") y «Agregar» (apagado con el texto vacío o de espacios; Enter = «Agregar»; no entran más de
//     200; un salto pegado pasa a espacio; error role="alert" «No se pudo guardar la nota.» con el texto intacto); una sola
//     lista (data-testid="nota-tarjeta"), pendientes primero, con la casilla «Marcar como hecha» (las hechas, «Hecha»
//     marcada); vacío «No hay notas pendientes.»; pie «Cerrar».
//   - Con «Notas» abierto una lectura del lector se ignora con tono de error (data-testid="aviso-lector").
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import {
  BOTON_CERRAR_AVISO,
  EAN_COCA,
  LABEL_FONDO_FIJO,
  NOMBRE_ABRIR_TURNO_CON,
  ORIGEN,
  PIN_E2E,
  RE_CODIGO_INEXISTENTE,
  TITULO_ABRIR_TURNO,
  TITULO_CLIENTE,
  TITULO_COBRO,
  TXT_PLACEHOLDER_CODIGO,
  abrirEmparejada,
  asegurarCocaCola,
  cerrarTurnoPorAPI,
  contarTonosError,
  elegirMedio,
  esperarConectada,
  esperarLetra,
  escanearConLector,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
  turnoAbiertoId,
} from './ayudas'
import { bajarCajeros, sinRecordatorioTope } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })
test.beforeEach(({ page }) => sinRecordatorioTope(page))

const TEXTO_A = 'Controlar vencimiento de lácteos'
const TEXTO_B = 'Viene el sodero a las 10. La plata está en el sobre del cajón'
const EAN_INEXISTENTE = '7799999000777'
const PIN_CAJERO = '4321'
const RE_HOY = /Hoy \d{2}:\d{2}/
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** Forma de la API (snake_case), igual a la de `notasTurnoApi.ts` antes de mapearla. */
interface NotaJSON {
  id: number
  texto: string
  creada_por: string
  creada_en: string
  hecha: boolean
  hecha_por: string | null
  hecha_en: string | null
}
const json = (r: Route, status: number, cuerpo: unknown) => r.fulfill({ status, contentType: 'application/json', body: JSON.stringify(cuerpo) })
const errorApi = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })

// --- API ---

async function listar(page: Page, estado: 'pendientes' | 'hechas'): Promise<NotaJSON[]> {
  const r = await page.request.get(`/api/notas-turno?estado=${estado}`)
  expect(r.status(), await r.text()).toBe(200)
  return ((await r.json()) as { notas: NotaJSON[] }).notas
}

async function limpiarNotas(page: Page): Promise<void> {
  for (const n of await listar(page, 'pendientes')) {
    const r = await page.request.post(`/api/notas-turno/${n.id}/hecha`, con({}))
    expect([200, 409]).toContain(r.status())
  }
}

async function crearNotaPorAPI(page: Page, texto: string): Promise<NotaJSON> {
  const r = await page.request.post('/api/notas-turno', con({ texto }))
  expect(r.status(), await r.text()).toBe(201)
  const cuerpo = (await r.json()) as { nota?: NotaJSON } & NotaJSON
  return cuerpo.nota ?? cuerpo
}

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

async function crearCajero(page: Page): Promise<Cajero> {
  const nombre = `Cajero${letrasAlAzar(8)}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number; nombre: string } }
  return { id: usuario.id, nombre: usuario.nombre }
}

async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}

async function restaurarDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  await operarComo(page, lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
  const s = await page.request.post('/api/operador/salir', con({}))
  expect(s.status()).toBe(200)
}

async function crearClienteAPI(page: Page, nombre: string): Promise<void> {
  const r = await page.request.post('/api/clientes', con({ nombre, telefono: null, doc_nro: null, limite_centavos: 1_000_000, saldo_inicial_centavos: 0, pin: PIN_E2E })) // opera el Cajero: el límite pide PIN (RN-21)
  expect(r.status(), await r.text()).toBe(201)
}

// --- Pantalla ---

const banda = (page: Page): Locator => page.getByRole('region', { name: 'Nota para el turno' })
const botonCabecera = (page: Page): Locator => page.getByRole('button', { name: /^\d+ notas? pendientes?\. Ver notas$/ })
const modalNotas = (page: Page): Locator => page.getByRole('dialog', { name: /^Notas del turno/ })
const campoNota = (m: Locator): Locator => m.getByLabel('Nota nueva (hasta 200 letras)')
const agregar = (m: Locator): Locator => m.getByRole('button', { name: 'Agregar', exact: true })
const cerrar = (m: Locator): Locator => m.getByRole('button', { name: 'Cerrar', exact: true }).last()
const pendientes_ = (m: Locator, n: number): Locator => m.getByRole('heading', { name: new RegExp(`${n} pendientes?$`) })
const campoCodigo = (page: Page): Locator => page.getByPlaceholder(TXT_PLACEHOLDER_CODIGO)

async function cargarCaja(page: Page): Promise<void> {
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

async function abrirMenuNotas(page: Page): Promise<Locator> {
  await page.getByTestId('boton-notas').click()
  const m = modalNotas(page)
  await expect(m).toBeVisible()
  return m
}

async function dejarNota(page: Page, m: Locator, texto: string): Promise<void> {
  const campo = campoNota(m)
  await expect(campo).toBeFocused()
  await campo.fill(texto)
  await agregar(m).click()
  await expect(campo).toHaveValue('')
}

/** F abre el modal de apertura; el resto con mouse. */
async function abrirTurnoConF(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('f')
  const m = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(m).toBeVisible()
  await m.getByRole('button', { name: '$20.000' }).click()
  await m.getByRole('button', { name: NOMBRE_ABRIR_TURNO_CON }).click()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function abrirTurnoDesdeMenu(page: Page): Promise<void> {
  await page.getByTestId('caja-sin-turno').getByRole('button', { name: 'Abrir turno', exact: true }).click()
  const m = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(m.getByLabel(LABEL_FONDO_FIJO)).toBeVisible()
  await m.getByRole('button', { name: '$20.000' }).click()
  await m.getByRole('button', { name: NOMBRE_ABRIR_TURNO_CON }).click()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

let cajero: Cajero

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage({ baseURL: `${ORIGEN}` })
  await abrirEmparejada(page)
  await restaurarDueno(page)
  await limpiarTicketSiExiste(page).catch(() => undefined)
  await cerrarTurnoPorAPI(page)
  await limpiarNotas(page)
  cajero = await crearCajero(page)
  await page.close()
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage({ baseURL: `${ORIGEN}` })
  await abrirEmparejada(page)
  await restaurarDueno(page)
  await limpiarNotas(page)
  await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  await page.close()
})

// 1. Sin turno y con el Dueño: «Caja y cierres» → «Notas» → escribir y «Agregar».
test('notas: sin turno el Dueño deja una nota desde el menú (HU-06 CP-72)', async ({ page }) => {
  await abrirEmparejada(page)
  await expect(tituloCaja(page)).toBeVisible()
  expect(await turnoAbiertoId(page)).toBeNull()
  await expect(banda(page)).toHaveCount(0)
  await expect(botonCabecera(page)).toHaveCount(0)

  await expect(page.getByTestId('boton-notas')).toBeEnabled() // la nota se deja al cerrar, con o sin turno
  await expect(page.getByTestId('boton-notas')).toHaveText('Notas')
  await page.getByTestId('boton-notas').click()
  const m = modalNotas(page)
  await expect(m.getByText('No hay notas pendientes.')).toBeVisible()
  await dejarNota(page, m, TEXTO_A)

  await expect(pendientes_(m, 1)).toBeVisible()
  await expect(m.getByRole('checkbox', { name: 'Marcar como hecha' })).toHaveCount(1)
  await expect(m.getByTestId('nota-tarjeta').first()).toContainText(TEXTO_A)
  await expect(m.getByTestId('nota-tarjeta').first()).toContainText(new RegExp(`Dueño · ${RE_HOY.source}`))
  await cerrar(m).click()
  await expect(m).toHaveCount(0)

  await expect(page.getByTestId('boton-notas')).toContainText('Notas · 1')
})

// 2. Un Cajero abre el turno con F: aparece la banda y el foco sigue en Código.
test('notas: al abrir el turno con F aparece la banda y el foco sigue en Código (RF-91)', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarCocaCola(page)
  await operarComo(page, cajero.id, PIN_CAJERO)
  await cargarCaja(page)
  await expect(page.getByTestId('indicador-operador')).toContainText(cajero.nombre)
  await expect(banda(page)).toHaveCount(0) // sin turno no hay banda

  await abrirTurnoConF(page)
  await expect(banda(page)).toBeVisible()
  await expect(banda(page)).toContainText(TEXTO_A)
  await expect(banda(page)).toContainText(new RegExp(`Dueño · ${RE_HOY.source}`))
  await expect(banda(page).getByRole('button', { name: 'Ver las 2' })).toHaveCount(0)
  await expect(botonCabecera(page)).toBeVisible() // «Notas · N» está siempre en el encabezado
  await expect(campoCodigo(page)).toBeFocused()
})

// 3. La banda no bloquea: se escanea, se cobra con mouse y la banda sigue.
test('notas: con la banda a la vista se escanea y se cobra, y la banda sigue (CP-72)', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await limpiarTicketSiExiste(page)
  await expect(banda(page)).toBeVisible()
  await expect(campoCodigo(page)).toBeFocused()

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(banda(page)).toHaveCount(0) // con productos en el ticket la nota espera; «Notas · 1» sigue arriba

  await page.getByTestId('boton-cobrar').click()
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(cobro).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  await cobro.getByTestId('boton-confirmar-cobro').click()
  await expect(cobro).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(banda(page)).toBeVisible()
  await expect(banda(page)).toContainText(TEXTO_A)
})

// 4. Un aviso de la caja tapa la nota; al cerrarlo, vuelve.
test('notas: un código inexistente tapa la nota y al cerrar el aviso vuelve (prioridad)', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await expect(banda(page)).toBeVisible()

  await escanearConLector(page, EAN_INEXISTENTE)
  const aviso = page.getByTestId('aviso-codigo-inexistente')
  await expect(aviso).toContainText(RE_CODIGO_INEXISTENTE)
  await expect(banda(page)).toHaveCount(0)

  await aviso.getByRole('button', { name: BOTON_CERRAR_AVISO }).click()
  await expect(aviso).toHaveCount(0)
  await expect(banda(page)).toBeVisible()
  await expect(banda(page)).toContainText(TEXTO_A)
})

// 5. «Hecha» saca la nota; en «Hechas» se ve quién y cuándo; la API guarda hecha_por y hecha_en.
test('notas: «Hecha» desaparece la banda y queda «✓ cajero · hoy H:MM» (CP-72)', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  const idA = (await listar(page, 'pendientes')).find((n) => n.texto === TEXTO_A)!.id
  await banda(page).getByRole('button', { name: 'Hecha' }).click()
  await expect(banda(page)).toHaveCount(0)
  await expect(botonCabecera(page)).toHaveCount(0)
  await expect(campoCodigo(page)).toBeFocused()

  const m = await abrirMenuNotas(page)
  await expect(m.getByRole('heading')).toContainText('0 pendientes')
  const tarjeta = m.getByTestId('nota-tarjeta').filter({ hasText: TEXTO_A }).first()
  await expect(tarjeta).toBeVisible()
  await expect(tarjeta).toContainText(new RegExp(`✓ ${cajero.nombre} · ${RE_HOY.source}`))
  await expect(tarjeta.getByRole('checkbox', { name: 'Hecha' })).toBeDisabled()
  await cerrar(m).click()

  const hecha = (await listar(page, 'hechas')).find((n) => n.id === idA)!
  expect(hecha.hecha).toBe(true)
  expect(hecha.hecha_por).toBe(cajero.nombre)
  expect(hecha.hecha_en).not.toBeNull()
})

// 6. Una nota sin marcar vuelve en el turno siguiente; la ✕ la esconde y deja el botón; recargar no la trae de vuelta.
test('notas: la no marcada vuelve en el turno siguiente y la ✕ la deja en el botón (CP-72)', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await crearNotaPorAPI(page, TEXTO_B) // dejada durante el turno: es para el siguiente
  await expect(banda(page)).toHaveCount(0) // no aparece en el turno en curso (decisión del Dueño delegado)
  await cerrarTurnoPorAPI(page)
  await cargarCaja(page)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  await expect(banda(page)).toHaveCount(0)

  await abrirTurnoDesdeMenu(page)
  await expect(banda(page)).toBeVisible()
  await expect(banda(page)).toContainText(TEXTO_B)
  await expect(banda(page)).not.toContainText(TEXTO_A) // la hecha no vuelve
  await expect(banda(page).getByRole('button', { name: /^Ver las/ })).toHaveCount(0)

  await banda(page).getByRole('button', { name: BOTON_CERRAR_AVISO }).click()
  await expect(banda(page)).toHaveCount(0)
  await expect(botonCabecera(page)).toBeVisible()
  await expect(botonCabecera(page)).toContainText('Notas · 1')
  await botonCabecera(page).click()
  const m = modalNotas(page)
  await expect(m.getByRole('checkbox', { name: 'Marcar como hecha' })).toHaveCount(1)
  await expect(m.getByTestId('nota-tarjeta').first()).toContainText(TEXTO_B)
  await cerrar(m).click()

  await cargarCaja(page)
  await expect(banda(page)).toHaveCount(0)
  await expect(botonCabecera(page)).toBeVisible()
})

// 7. Con cliente asignado la nota pasa al botón; sin cliente (y sin ✕) vuelve la banda.
test('notas: con cliente asignado la nota pasa al botón de la cabecera (RF-91)', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  const nombre = `Cliente Notas ${letrasAlAzar(6)}`
  await crearClienteAPI(page, nombre)
  await page.evaluate(() => {
    for (const k of Object.keys(localStorage)) if (k.startsWith('pos.notas.cerradas.turno=')) localStorage.removeItem(k)
  })
  await cargarCaja(page)
  await expect(banda(page)).toBeVisible() // sin ✕ guardada, vuelve

  await page.getByTestId('boton-asignar-cliente').click()
  const w = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await w.getByLabel('Buscar cliente').fill(nombre)
  await w.getByTestId('cliente-opcion').filter({ hasText: nombre }).first().click()
  await expect(w).toHaveCount(0)
  await expect(page.getByTestId('cliente-ticket')).toContainText(nombre)
  await expect(banda(page)).toHaveCount(0)
  await expect(botonCabecera(page)).toBeVisible()

  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
  await limpiarTicketSiExiste(page)
  await cargarCaja(page)
  await expect(banda(page)).toBeVisible()
  await expect(botonCabecera(page)).toBeVisible()
})

// 8. Con «Notas» abierto una lectura se ignora (RN-15), también en el campo de la nota.
test('notas: el lector con «Notas» abierto se ignora con tono de error y no cambia el ticket (RN-15)', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await cargarCaja(page)
  await limpiarTicketSiExiste(page)
  const antes = await tonosError(page)

  const m = await abrirMenuNotas(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(page.getByTestId('aviso-lector')).toBeVisible()
  await expect(m).toBeVisible()

  // En el campo de la nota, la ráfaga del lector (a 5 ms por tecla, con Enter) no deja ninguna nota.
  const pendientesAntes = (await listar(page, 'pendientes')).length
  await expect(campoNota(m)).toBeFocused()
  const antesNueva = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antesNueva)
  await expect(m).toBeVisible()
  await expect(campoNota(m)).not.toHaveValue(EAN_COCA)
  expect((await listar(page, 'pendientes')).length).toBe(pendientesAntes)

  await page.keyboard.press('Escape')
  await expect(m).toHaveCount(0)
  await expect(campoCodigo(page)).toBeFocused()
  const t = await page.request.get('/api/caja/ticket')
  // Puede quedar la venta vacía de un cliente asignado antes (limpiarTicketSiExiste no la borra): lo que cuenta es que no hay ítems.
  expect(((await t.json()) as { venta: { items: unknown[] } | null }).venta?.items ?? []).toHaveLength(0)
})

// 9. Errores simulados sobre la respuesta de la API.
test('notas: error al marcar → «No se pudo marcar la nota.»', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await expect(banda(page)).toBeVisible()
  await page.route(/\/api\/notas-turno\/\d+\/hecha$/, (r) => json(r, 500, errorApi('error_interno', 'Falló.')))
  await banda(page).getByRole('button', { name: 'Hecha' }).click()
  await expect(banda(page).getByRole('alert')).toContainText('No se pudo marcar la nota.')
  await expect((await listar(page, 'pendientes')).map((n) => n.texto)).toContain(TEXTO_B)
})

test('notas: error al guardar → «No se pudo guardar la nota.» y el texto sigue; se reintenta con el mismo botón', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  const m = await abrirMenuNotas(page)
  const campo = campoNota(m)
  let fallar = true
  await page.route('**/api/notas-turno', (r) => {
    if (r.request().method() !== 'POST') return r.fallback()
    return fallar ? json(r, 500, errorApi('error_interno', 'Falló.')) : r.fallback()
  })
  await campo.fill('Llamar al técnico del freezer')
  await agregar(m).click()
  await expect(m.getByRole('alert')).toContainText('No se pudo guardar la nota.')
  await expect(campo).toHaveValue('Llamar al técnico del freezer')

  fallar = false
  await agregar(m).click()
  await expect(campo).toHaveValue('')
  await expect(pendientes_(m, 2)).toBeVisible()
  await expect(m.getByTestId('nota-tarjeta').filter({ hasText: 'Llamar al técnico del freezer' })).toHaveCount(1)
})

test('notas: error al listar → «No se pudieron cargar las notas.» y «Reintentar» la carga', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  let fallar = true
  await page.route(/\/api\/notas-turno\?estado=pendientes$/, (r) => (fallar ? json(r, 500, errorApi('error_interno', 'Falló.')) : r.fallback()))
  await page.getByTestId('boton-notas').click()
  const m = modalNotas(page)
  await expect(m.getByRole('alert')).toContainText('No se pudieron cargar las notas.')
  fallar = false
  await m.getByRole('button', { name: 'Reintentar' }).click()
  await expect(m.getByRole('alert')).toHaveCount(0)
  await expect(m.getByTestId('nota-tarjeta').filter({ hasText: TEXTO_B })).toHaveCount(1)
})

test('notas: 409 nota_ya_hecha (la marcó otra pantalla) → sale sin error', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await limpiarNotas(page)
  const vieja = await crearNotaPorAPI(page, 'Nota que marca otra pantalla')
  await cerrarTurnoPorAPI(page)
  await cargarCaja(page)
  await abrirTurnoDesdeMenu(page)
  await expect(banda(page)).toContainText(vieja.texto)
  // La otra pantalla la marcó de verdad (el pedido llega al backend) y a esta le toca el 409.
  await page.route(/\/api\/notas-turno\/\d+\/hecha$/, async (r) => {
    await r.fetch()
    return json(r, 409, errorApi('nota_ya_hecha', 'Ya estaba hecha.'))
  })
  await banda(page).getByRole('button', { name: 'Hecha' }).click()
  await expect(banda(page)).toHaveCount(0)
  await expect(page.getByRole('alert').filter({ hasText: 'No se pudo marcar' })).toHaveCount(0)
})

// 10. Tope de 200 caracteres y saltos de línea pegados.
test('notas: con 205 letras pegadas quedan 200 y el contador dice «200 / 200»', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  const m = await abrirMenuNotas(page)
  const campo = campoNota(m)
  await expect(m.getByTestId('nota-contador')).toHaveText('0 / 200')
  await expect(agregar(m)).toBeDisabled()

  await campo.fill('   ')
  await expect(agregar(m)).toBeDisabled() // solo espacios

  await campo.fill('a'.repeat(205))
  await expect(campo).toHaveValue('a'.repeat(200))
  await expect(m.getByTestId('nota-contador')).toHaveText('200 / 200')
  await expect(agregar(m)).toBeEnabled()
})

test('notas: un texto pegado con saltos de línea queda en una línea (con espacios) y Enter deja la nota', async ({ page }) => {
  await abrirEmparejada(page)
  await cargarCaja(page)
  await limpiarNotas(page)
  const m = await abrirMenuNotas(page)
  const campo = campoNota(m)
  await campo.fill('Primera línea\nsegunda línea\r\ntercera') // un pegado llega al campo como un solo cambio de texto
  await expect(campo).toHaveValue(/^Primera línea\s+segunda línea\s+tercera$/)
  expect(await campo.inputValue()).not.toMatch(/[\r\n]/)

  await campo.press('Enter') // Enter = «Agregar»; no inserta un salto
  await expect(campo).toHaveValue('')
  const pendientes = await listar(page, 'pendientes')
  expect(pendientes).toHaveLength(1)
  expect(pendientes[0].texto).toMatch(/^Primera línea\s+segunda línea\s+tercera$/)
  expect(pendientes[0].texto).not.toMatch(/[\r\n]/)
})
