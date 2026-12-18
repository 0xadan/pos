// T-PC6-18, plan de pantalla (tanda 2), RF-16, RN-15, RN-21; T-DIS-18: «Etiquetas y carteles» (Alt+E lleva a #/etiquetas) con la
// cola de carteles pendientes arriba de la pestaña «Carteles de oferta» del Dueño (visible con pendientes o con error). Dibujos: EtiquetasCartelesEtiquetas, EtiquetasCarteles, …SinImpresora, …Desactualizado, …NoImprimible,
// …Vacia, …Error, …Impresos, …Descartados. La cola de carteles del backend e2e no puede quedar PENDIENTE (la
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
const ayer = () => new Date(Date.now() - 86_400_000).toISOString()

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
  await expect(modal(page).getByRole('heading', { name: 'Etiquetas y carteles', level: 1 })).toBeVisible()
}
const pestana = (page: Page, n: 'etiquetas' | 'carteles') => page.getByTestId(`pestanas-etiquetas-${n}`)
async function irACarteles(page: Page): Promise<void> {
  await pestana(page, 'carteles').click()
  await expect(page.getByTestId('cola-carteles')).toBeVisible()
}
const filas = (page: Page) => page.getByTestId('cartel-fila')

test('Etiquetas: el Dueño ve el título nuevo, las tres pestañas y la cola de siempre', async ({ page }) => {
  await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2), cartel(2, 'Lista de ofertas', 1), cartel(3, 'Yogures', 1)], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await abrirAltE(page)
  await expect(modal(page).getByRole('heading', { name: 'Etiquetas y carteles' })).toBeVisible()
  await expect(pestana(page, 'etiquetas')).toHaveAttribute('aria-selected', 'true')
  await expect(pestana(page, 'carteles')).toHaveText('Carteles de oferta · 3')
  await expect(pestana(page, 'etiquetas')).toHaveText(/^Etiquetas de góndola( · \d+)?$/)
  await expect(modal(page)).not.toContainText('Elegí cuáles imprimir para la góndola.')
  await expect(modal(page).getByRole('button', { name: /^Imprimir \d+ etiquetas?$|^Imprimir etiquetas$/ })).toBeVisible()
  await cap(page, 'EtiquetasCartelesEtiquetas')
})

test('Carteles: pendientes con copias, hora y la línea ámbar; Reintentar pasa a Impresos; Descartar pasa a Descartados', async ({ page }) => {
  const colas: Colas = {
    PENDIENTE: [
      cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2),
      cartel(2, '2 Yogures Tregar 900ml a $3.500', 1, { puede_haber_salido: true }),
      cartel(3, 'Lista de ofertas', 1, { oferta_id: null }),
    ],
    IMPRESA: [cartel(9, 'Combo mate: yerba + azúcar a $5.500', 1, { estado: 'IMPRESA', impresa_en: ahora() }), cartel(8, 'Coca-Cola 2,25 L a $1.350', 3, { estado: 'IMPRESA', impresa_en: ayer() })],
    DESCARTADA: [cartel(7, '3 Alfajores Jorgito a $2.000', 1, { estado: 'DESCARTADA', created_at: '2026-12-07T15:20:00Z' })],
  }
  const { llamadas } = await simular(page, colas)
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await expect(pestana(page, 'carteles')).toHaveAttribute('aria-selected', 'true')
  await expect(filas(page)).toHaveCount(3)
  await expect(filas(page).nth(0)).toContainText('Fideos Matarazzo 500 g a $1.100')
  await expect(filas(page).nth(0)).toContainText(/2 copias · hoy \d\d:\d\d/)
  await expect(filas(page).nth(1)).toContainText(/1 copia · hoy \d\d:\d\d/)
  await expect(filas(page).nth(1).getByTestId('cartel-pudo-salir')).toHaveText('! Puede haber salido: revisá la impresora.')
  await expect(filas(page).nth(0).getByTestId('cartel-pudo-salir')).toHaveCount(0)
  await expect(page.getByRole('radio', { name: 'Pendientes · 3' })).toBeChecked()
  // Táctil: botones de 56 de alto; sin casillas ni pie.
  expect((await filas(page).nth(0).getByTestId('cartel-reintentar').boundingBox())!.height).toBeGreaterThanOrEqual(55)
  const pend = page.getByTestId('carteles-pendientes')
  await expect(pend.getByRole('checkbox')).toHaveCount(0)
  await expect(pend.getByRole('button', { name: /^Imprimir/ })).toHaveCount(0)
  await cap(page, 'EtiquetasCarteles')

  await filas(page).nth(0).getByTestId('cartel-reintentar').click()
  await expect(filas(page)).toHaveCount(2)
  await expect(pestana(page, 'carteles')).toHaveText('Carteles de oferta · 2')
  await filas(page).nth(0).getByTestId('cartel-descartar').click()
  await expect(filas(page)).toHaveCount(1)
  expect(llamadas).toEqual(['imprimir:1', 'descartar:2'])

  // Impresos: «✓ Impreso», hoy y ayer; sin botones.
  await page.getByRole('radio', { name: 'Impresos' }).click()
  await expect(filas(page)).toHaveCount(3)
  await expect(filas(page).first()).toContainText('✓ Impreso')
  await expect(filas(page).nth(2)).toContainText(/3 copias · ayer \d\d:\d\d/)
  await expect(page.getByTestId('cartel-reintentar')).toHaveCount(0)
  await expect(page.getByRole('radio', { name: 'Pendientes · 1' })).toBeVisible()
  await cap(page, 'EtiquetasCartelesImpresos')

  await page.getByRole('radio', { name: 'Descartados' }).click()
  await expect(filas(page)).toHaveCount(2)
  await expect(filas(page).first()).toContainText('Descartado')
  await expect(filas(page).last()).toContainText('07/12 12:20')
  await cap(page, 'EtiquetasCartelesDescartados')
})

test('SinImpresora: el mensaje del cartel queda arriba y el cartel sigue pendiente', async ({ page }) => {
  const c = cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2)
  await simular(page, { PENDIENTE: [c, cartel(2, '2 Yogures', 1, { puede_haber_salido: true })], IMPRESA: [], DESCARTADA: [] }, {
    imprimir: () => ({ status: 200, json: { ...c, estado: 'PENDIENTE', puede_haber_salido: true, mensaje: 'La impresora no responde. El cartel quedó en la cola.' } }),
  })
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await filas(page).first().getByTestId('cartel-reintentar').click()
  await expect(page.getByTestId('carteles-aviso')).toContainText('La impresora no responde. El cartel quedó en la cola.')
  await expect(filas(page)).toHaveCount(2)
  await cap(page, 'EtiquetasCartelesSinImpresora')
  await page.getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(page.getByTestId('carteles-aviso')).toHaveCount(0)
})

test('Desactualizado: el 409 deja la fila solo con Descartar y dice «La oferta cambió. Revisá el cartel.»', async ({ page }) => {
  await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2), cartel(2, '2 Yogures', 1)], IMPRESA: [], DESCARTADA: [] }, {
    imprimir: (id) => (id === 1 ? { status: 409, json: errorApi('cartel_desactualizado', 'La oferta cambió. Armá el cartel de nuevo.') } : { status: 200 }),
  })
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await filas(page).first().getByTestId('cartel-reintentar').click()
  await expect(filas(page).first().getByTestId('cartel-error')).toHaveText('✕ La oferta cambió. Revisá el cartel.')
  await expect(filas(page).first().getByTestId('cartel-reintentar')).toHaveCount(0)
  await expect(filas(page).first().getByTestId('cartel-descartar')).toBeVisible()
  await expect(filas(page).nth(1).getByTestId('cartel-reintentar')).toBeVisible()
  await cap(page, 'EtiquetasCartelesDesactualizado')
})

test('NoImprimible: el 409 muestra el mensaje del contrato y queda solo Descartar', async ({ page }) => {
  await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo 500 g a $1.100', 2), cartel(2, '2 Yogures', 1)], IMPRESA: [], DESCARTADA: [] }, {
    imprimir: (id) => (id === 1 ? { status: 409, json: errorApi('oferta_no_imprimible', 'Esa oferta no está activa o ya venció.') } : { status: 200 }),
  })
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await filas(page).first().getByTestId('cartel-reintentar').click()
  await expect(filas(page).first().getByTestId('cartel-error')).toHaveText('✕ Esa oferta no está activa o ya venció.')
  await expect(filas(page).first().getByTestId('cartel-reintentar')).toHaveCount(0)
  await expect(filas(page).first().getByTestId('cartel-descartar')).toBeVisible()
  await cap(page, 'EtiquetasCartelesNoImprimible')
  await filas(page).first().getByTestId('cartel-descartar').click()
  await expect(filas(page)).toHaveCount(1)
})

test('cartel_no_pendiente: muestra el mensaje del contrato y recarga la lista', async ({ page }) => {
  const colas: Colas = { PENDIENTE: [cartel(1, 'Fideos Matarazzo', 2), cartel(2, '2 Yogures', 1)], IMPRESA: [], DESCARTADA: [] }
  await simular(page, colas, {
    imprimir: (id) => {
      // Otro puesto ya lo imprimió: desaparece de la cola.
      colas.PENDIENTE = colas.PENDIENTE.filter((c) => c.id !== id)
      return { status: 409, json: errorApi('cartel_no_pendiente', 'Ese cartel ya no está en la cola.') }
    },
  })
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await expect(filas(page)).toHaveCount(2)
  await filas(page).first().getByTestId('cartel-reintentar').click()
  await expect(filas(page)).toHaveCount(1)
  await expect(pestana(page, 'carteles')).toHaveText('Carteles de oferta · 1')
})

test('Vacia y Error: sin pendientes la cola no se ve; «No se pudieron cargar los carteles.» con Reintentar', async ({ page }) => {
  const { fallaLista } = await simular(page, { PENDIENTE: [], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await abrirAltE(page)
  await expect(pestana(page, 'carteles')).toHaveText('Carteles de oferta')
  await pestana(page, 'carteles').click()
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
  await expect(page.getByTestId('carteles-pendientes')).toBeHidden()
  await cap(page, 'EtiquetasCartelesVacia')

  // Con la lista caída la cola aparece con su error y «Reintentar».
  fallaLista.valor = true
  await page.reload()
  await expect(page.getByTestId('contenido-gestion').getByRole('heading', { name: 'Etiquetas y carteles', level: 1 })).toBeVisible()
  await pestana(page, 'carteles').click()
  await expect(page.getByTestId('carteles-error')).toContainText('No se pudieron cargar los carteles.')
  await cap(page, 'EtiquetasCartelesError')
  fallaLista.valor = false
  await page.getByTestId('carteles-error').getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByTestId('carteles-error')).toHaveCount(0)
  await expect(page.getByTestId('carteles-pendientes')).toBeHidden()
})

// RN-15: con «Carteles de oferta» abierto una lectura se ignora con sonido de error y no suma etiquetas.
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
  const tonos = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  expect(await pendientes()).toBe(antes)
  await page.keyboard.press('Delete')
  await page.keyboard.press('Enter')
  await page.waitForTimeout(300)
  expect(await pendientes()).toBe(antes)
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
  // En Etiquetas de góndola la lectura vale (suma una etiqueta).
  await pestana(page, 'etiquetas').click()
  await escanearConLector(page, EAN_COCA)
  await expect.poll(pendientes).toBe(antes + 1)
  for (const e of (await (await page.request.get('/api/etiquetas?estado=PENDIENTE')).json()) as Array<{ id: number }>) await page.request.post(`/api/etiquetas/${e.id}/descartar`, con({}))
})

// RF-16: con el foco en un botón de «Carteles», Enter lo activa como el espacio.
test('Enter sobre «Descartar» de un cartel lo descarta', async ({ page }) => {
  const { llamadas } = await simular(page, { PENDIENTE: [cartel(1, 'Fideos Matarazzo', 2)], IMPRESA: [], DESCARTADA: [] })
  await abrirCaja(page)
  await abrirAltE(page)
  await irACarteles(page)
  await filas(page).nth(0).getByTestId('cartel-descartar').focus()
  await page.keyboard.press('Enter')
  await expect.poll(() => llamadas).toEqual(['descartar:1'])
})

// RN-21: el Cajero ve solo «Etiquetas de góndola», sin pestañas; GET /api/carteles le da 403.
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
    await expect(page.getByTestId('cola-carteles')).toHaveCount(0)
    await expect(page.getByTestId('etiquetas-imprimir')).toBeVisible()
    await page.goto('/#/etiquetas/carteles')
    await expect(page.getByTestId('pestana-etiquetas')).toBeVisible()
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
