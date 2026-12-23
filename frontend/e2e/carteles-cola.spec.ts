// T-PC6-18, T-DIS-18, propuesta 0068, RF-16, RN-15, RN-21: pestaña «Carteles» de «Etiquetas» (Alt+E lleva a #/etiquetas) con los
// carteles pendientes arriba, elegidos con casilla como las etiquetas. La cola del backend e2e no puede quedar PENDIENTE (la
// impresora falsa no falla), así que las listas y los reintentos se simulan con page.route; el 403 del Cajero y las
// etiquetas son del backend real. Que el reintento real saque `GS v 0` lo cubre `TestColaCartel_*` de Go y
// e2e/carteles.spec.ts (impresión desde la pestaña de carteles).
import { expect, test, type Page } from '@playwright/test'
import { EAN_COCA, ORIGEN, PIN_E2E, abrirEmparejada, asegurarCocaCola, descartarEtiquetasPendientesDe, asegurarTurnoAbierto, contarTonosError, escanearConLector, esperarConectada, esperarLetra, limpiarTicketSiExiste, tituloCaja, tonosError } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const CARPETA = process.env.CAPTURAS_DIR ?? ''
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const ahora = () => new Date().toISOString()

interface CartelMock {
  id: number
  oferta_id: number | null
  version: string
  descripcion: string
  copias: number
  alto_px: number
  estado: 'PENDIENTE' | 'IMPRESA' | 'DESCARTADA'
  puede_haber_salido: boolean
  impresa_en: string | null
  created_at: string
  mensaje?: string
}
const cartel = (id: number, descripcion: string, copias: number, extra: Partial<CartelMock> = {}): CartelMock => ({
  id, oferta_id: id, version: '0123456789abcdef', descripcion, copias, alto_px: 800, estado: 'PENDIENTE', puede_haber_salido: false, impresa_en: null, created_at: ahora(), ...extra,
})
const errorApi = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })

interface Colas {
  PENDIENTE: CartelMock[]
  IMPRESA: CartelMock[]
  DESCARTADA: CartelMock[]
}

async function cap(page: Page, nombre: string): Promise<void> {
  if (CARPETA === '') return
  await page.mouse.move(0, 0)
  await page.evaluate(async () => document.fonts.ready)
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

/** Simula las listas de la cola y deja que cada prueba decida qué contestan «imprimir» y «descartar». */
async function simular(page: Page, colas: Colas, hooks: { imprimir?: (id: number) => { status: number; json?: unknown }; descartar?: (id: number) => { status: number; json?: unknown } } = {}): Promise<{ llamadas: string[]; fallaLista: { valor: boolean } }> {
  const llamadas: string[] = []
  const fallaLista = { valor: false }
  await page.route(/\/api\/carteles\?estado=/, async (r) => {
    const estado = new URL(r.request().url()).searchParams.get('estado') as keyof Colas
    if (fallaLista.valor) return r.fulfill({ status: 500, json: errorApi('error_interno', 'Algo falló. Probá de nuevo.') })
    return r.fulfill({ json: colas[estado] })
  })
  await page.route(/\/api\/carteles\/\d+\/(imprimir|descartar)$/, async (r) => {
    const m = /\/api\/carteles\/(\d+)\/(imprimir|descartar)$/.exec(r.request().url())!
    const id = Number(m[1])
    llamadas.push(`${m[2]}:${id}`)
    const h = m[2] === 'imprimir' ? hooks.imprimir : hooks.descartar
    const res = h?.(id) ?? { status: m[2] === 'imprimir' ? 200 : 204 }
    if (res.status === 200 || res.status === 204) {
      const c = colas.PENDIENTE.find((x) => x.id === id)
      if (c) {
        colas.PENDIENTE = colas.PENDIENTE.filter((x) => x.id !== id)
        if (m[2] === 'imprimir' && !(res.json as { estado?: string } | undefined)?.estado?.startsWith('PEND')) colas.IMPRESA.unshift({ ...c, estado: 'IMPRESA', impresa_en: ahora() })
        else if (m[2] === 'descartar') colas.DESCARTADA.unshift({ ...c, estado: 'DESCARTADA' })
        else colas.PENDIENTE.unshift(c)
      }
    }
    if (res.status === 204) return r.fulfill({ status: 204 })
    return r.fulfill({ status: res.status, json: res.json ?? { ...cartel(id, 'x', 1), estado: 'IMPRESA' } })
  })
  return { llamadas, fallaLista }
}

async function abrirCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
}

const modal = (page: Page) => page.getByTestId('contenido-gestion')

async function abrirAltE(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('Alt+e')
  await expect(page).toHaveURL(/#\/etiquetas$/)
  await expect(modal(page).getByRole('heading', { name: 'Etiquetas', level: 1 })).toBeVisible()
}
// Los carteles son la segunda pestaña de «Etiquetas»; los pendientes van arriba de las ofertas, con casilla (propuesta 0068).
const pestana = (page: Page, n: 'etiquetas' | 'carteles') => page.getByTestId(`pestanas-etiquetas-${n}`)
async function irACarteles(page: Page): Promise<void> {
  await page.goto('/#/etiquetas/carteles')
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
}
const filas = (page: Page) => page.getByTestId('cartel-pendiente')
const imprimir = (page: Page) => page.getByTestId('carteles-imprimir-pendientes')
/** Quita de la lista los elegidos, con la pregunta. */
async function quitar(page: Page): Promise<void> {
  await page.getByTestId('carteles-quitar').click()
  await page.getByTestId('modal-quitar-carteles').getByRole('button', { name: 'Quitar', exact: true }).click()
}

test('Etiquetas: el Dueño ve el título nuevo, las tres pestañas y la cola de siempre', async ({ page }) => {
  await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2), cartel(2, 'Lista de ofertas', 1), cartel(3, 'Yogures', 1)], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await abrirAltE(page)
  await expect(modal(page).getByRole('heading', { name: 'Etiquetas' })).toBeVisible()
  await expect(pestana(page, 'etiquetas')).toHaveAttribute('aria-selected', 'true')
  await expect(pestana(page, 'etiquetas')).toHaveText(/^Etiquetas( · \d+)?$/)
  await expect(modal(page)).not.toContainText('Elegí cuáles imprimir para la góndola.')
  await expect(modal(page).getByTestId('etiquetas-imprimir')).toBeVisible()
  await cap(page, 'EtiquetasCartelesEtiquetas')
})

test('Carteles: los pendientes entran tildados, con copias, hora y la nota ámbar; se imprimen o se quitan los elegidos', async ({ page }) => {
  const colas: Colas = {
    PENDIENTE: [
      cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2),
      cartel(2, '2 Yogures Tregar 900ml a $3.500', 1, { puede_haber_salido: true }),
      cartel(3, 'Lista de ofertas', 1, { oferta_id: null }),
    ],
    IMPRESA: [],
    DESCARTADA: [],
  }
  const { llamadas } = await simular(page, colas)
  await abrirCaja(page)
  await irACarteles(page)
  await expect(pestana(page, 'carteles')).toHaveAttribute('aria-selected', 'true')
  await expect(pestana(page, 'carteles')).toHaveText('Carteles · 3')
  await expect(filas(page)).toHaveCount(3)
  await expect(filas(page).nth(0)).toContainText(/Fideos Matarazzo 500 g a \$1\.100.*2 copias · hoy \d\d:\d\d/)
  await expect(filas(page).nth(1).getByTestId('cartel-nota')).toHaveText('! Puede haber salido: revisá la impresora.')
  await expect(filas(page).nth(0).getByTestId('cartel-nota')).toHaveCount(0)
  await expect(page.getByTestId('carteles-elegidas')).toHaveText('3 elegidas')
  await expect(imprimir(page)).toHaveText('Imprimir 3 carteles')
  await cap(page, 'EtiquetasCarteles')

  // Destildar todas y elegir una.
  await page.getByTestId('carteles-todas').click()
  await expect(page.getByTestId('carteles-elegidas')).toHaveText('0 elegidas')
  await expect(page.getByTestId('carteles-quitar')).toBeDisabled()
  await filas(page).nth(0).getByRole('checkbox').click()
  await imprimir(page).click()
  await expect(filas(page)).toHaveCount(2)
  await expect(page.getByTestId('carteles-aviso')).toHaveText('✓ Se imprimió 1 cartel.')
  await expect(pestana(page, 'carteles')).toHaveText('Carteles · 2')

  await filas(page).nth(0).getByRole('checkbox').click()
  await quitar(page)
  await expect(filas(page)).toHaveCount(1)
  await expect(page.getByTestId('carteles-aviso')).toHaveText('✓ Se quitó 1 cartel.')
  expect(llamadas).toEqual(['imprimir:1', 'descartar:2'])
})

test('SinImpresora: corta en el primero, muestra el mensaje y los carteles siguen pendientes', async ({ page }) => {
  const c = cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2)
  const { llamadas } = await simular(page, { PENDIENTE: [c, cartel(2, '2 Yogures', 1)], IMPRESA: [], DESCARTADA: [] }, {
    imprimir: () => ({ status: 200, json: { ...c, estado: 'PENDIENTE', puede_haber_salido: true, mensaje: 'La impresora no responde. El cartel quedó en la cola.' } }),
  })
  await abrirCaja(page)
  await irACarteles(page)
  await imprimir(page).click()
  await expect(page.getByTestId('carteles-aviso')).toHaveText('! La impresora no responde. El cartel quedó en la cola.')
  await expect(filas(page)).toHaveCount(2)
  expect(llamadas).toEqual(['imprimir:1'])
  await cap(page, 'EtiquetasCartelesSinImpresora')
})

for (const [codigo, mensaje, visto] of [
  ['cartel_desactualizado', 'La oferta cambió. Armá el cartel de nuevo.', 'La oferta cambió. Revisá el cartel.'],
  ['oferta_no_imprimible', 'Esa oferta no está activa o ya venció.', 'Esa oferta no está activa o ya venció.'],
] as const) {
  test(`409 ${codigo}: el motivo queda en la fila, los demás salen y ese solo se puede quitar`, async ({ page }) => {
    const { llamadas } = await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2), cartel(2, '2 Yogures', 1)], IMPRESA: [], DESCARTADA: [] }, {
      imprimir: (id) => (id === 1 ? { status: 409, json: errorApi(codigo, mensaje) } : { status: 200 }),
    })
    await abrirCaja(page)
    await irACarteles(page)
    await imprimir(page).click()
    await expect(filas(page)).toHaveCount(1)
    await expect(filas(page).getByTestId('cartel-nota')).toHaveText(`! ${visto}`)
    await expect(imprimir(page)).toBeDisabled()
    await cap(page, `EtiquetasCarteles-${codigo}`)
    await quitar(page)
    await expect(filas(page)).toHaveCount(0)
    expect(llamadas).toEqual(['imprimir:1', 'imprimir:2', 'descartar:1'])
  })
}

test('cartel_no_pendiente: si ya no está en la cola se recarga la lista', async ({ page }) => {
  const colas: Colas = { PENDIENTE: [cartel(1, 'Fideos Matarazzo', 2)], IMPRESA: [], DESCARTADA: [] }
  await simular(page, colas, {
    imprimir: (id) => {
      // Otro puesto ya lo imprimió: desaparece de la cola.
      colas.PENDIENTE = colas.PENDIENTE.filter((c) => c.id !== id)
      return { status: 409, json: errorApi('cartel_no_pendiente', 'Ese cartel ya no está en la cola.') }
    },
  })
  await abrirCaja(page)
  await irACarteles(page)
  await imprimir(page).click()
  await expect(filas(page)).toHaveCount(0)
  await expect(pestana(page, 'carteles')).toHaveText('Carteles')
})

test('Vacia y Error: sin pendientes no hay lista de pendientes; «No se pudieron cargar los carteles.» con Reintentar', async ({ page }) => {
  const { fallaLista } = await simular(page, { PENDIENTE: [], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await irACarteles(page)
  await expect(pestana(page, 'carteles')).toHaveText('Carteles')
  await expect(page.getByTestId('carteles-pendientes')).toHaveCount(0)

  fallaLista.valor = true
  await page.reload()
  await expect(page.getByTestId('carteles-error')).toContainText('No se pudieron cargar los carteles.')
  await cap(page, 'EtiquetasCartelesError')
  fallaLista.valor = false
  await page.getByTestId('carteles-error').getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByTestId('carteles-error')).toHaveCount(0)
})

// RN-15: con «Carteles» abierto una lectura se ignora con sonido de error y no suma etiquetas.
test('Lector: con la pestaña Carteles la lectura se ignora con error y Enter y Supr no tocan etiquetas', async ({ page }) => {
  await contarTonosError(page)
  await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo', 2)], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await asegurarCocaCola(page)
  await descartarEtiquetasPendientesDe(page, 'Coca-Cola 2.25L') // la del alta
  const pendientes = async () => ((await (await page.request.get('/api/etiquetas?estado=PENDIENTE')).json()) as unknown[]).length
  await abrirAltE(page)
  const antes = await pendientes()
  await irACarteles(page)
  // La ráfaga simulada se corta si cae mientras la pantalla se arma: se espera a que esté dibujada.
  await expect(filas(page)).toHaveCount(1)
  await page.waitForTimeout(500)
  const tonos = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  expect(await pendientes()).toBe(antes)
  await page.keyboard.press('Delete')
  await page.keyboard.press('Enter')
  await page.waitForTimeout(300)
  expect(await pendientes()).toBe(antes)
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
  // En «Etiquetas» la lectura vale (suma una etiqueta).
  await page.goto('/#/etiquetas')
  await expect(page.getByTestId('pestana-etiquetas')).toBeVisible()
  await page.waitForTimeout(500) // que termine de dibujarse: si no, corta la ráfaga simulada
  await escanearConLector(page, EAN_COCA)
  await expect.poll(pendientes).toBe(antes + 1)
  for (const e of (await (await page.request.get('/api/etiquetas?estado=PENDIENTE')).json()) as Array<{ id: number }>) await page.request.post(`/api/etiquetas/${e.id}/descartar`, con({}))
})

// RN-21: el Cajero ve solo «Etiquetas», sin pestañas; GET /api/carteles le da 403.
test('Cajero: sin pestañas, solo las etiquetas de góndola', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `CajeroEti${Math.floor(Math.random() * 1e6)}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario
  const operar = async (id: number, pin: string) => expect((await page.request.post('/api/operador', con({ usuario_id: id, pin }))).status()).toBe(200)
  try {
    expect((await page.request.get('/api/carteles')).status()).toBe(200)
    await operar(cajero.id, '4321')
    expect((await page.request.get('/api/carteles')).status()).toBe(403)
    await asegurarTurnoAbierto(page)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)
    await abrirAlt(page)
    await expect(page).toHaveURL(/#\/etiquetas$/)
    await expect(page.getByTestId('pestana-etiquetas')).toBeVisible()
    await expect(page.getByTestId('pestanas-etiquetas')).toHaveCount(0)
    await expect(page.getByTestId('pestana-carteles')).toHaveCount(0)
    await expect(page.getByTestId('etiquetas-imprimir')).toBeVisible()
    await page.goto('/#/etiquetas/carteles')
    await expect(page.getByTestId('pestana-carteles')).toHaveCount(0)
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    await operar(lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})

async function abrirAlt(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('Alt+e')
}
