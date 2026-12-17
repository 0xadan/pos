// «Leer boleta» (RF-72, RF-41, CU-03, HU-12; T-PC5-09, tanda 1: entrada, subir, leer y errores). @PC-5.
// Backend real con POS_LLM=falso. Nunca Gemini real.
//
// Reglas de la spec:
//   - La clave de la IA es un literal falso: se carga en beforeAll (PUT /api/ia/clave con PIN) y se borra en afterAll
//     (POST /api/ia/clave/borrar), para que no quede clave para otras specs.
//   - Tope diario de lecturas: el de siempre (30). Esta spec hace como máximo 10 lecturas reales; hasta la tanda 2 hace 1
//     (la de «lectura real 1», más abajo, que también sirve para CP-17). Todo lo demás va con page.route + route.fulfill,
//     sin route.fetch.
//   - Cada prueba usa un PNG distinto (pngUnico): el hash de una foto no da `ya_cargada` en otra prueba.
//
// Contrato de pantalla que asume la spec:
//   - #/compras: botón «Leer boleta» (data-testid="ir-leer-boleta", href #/compras/boleta) entre «Proveedores» y «+ Cargar compra».
//   - #/compras/boleta: h1 «Leer boleta», miga «Compras › Leer boleta», «Volver a la lista», primario «Leer boleta»
//     (data-testid="leer-boleta") deshabilitado sin proveedor o sin foto; «Proveedor» (select, id boleta-proveedor);
//     «Subir foto» (boleta-subir-foto) abre un input de archivo (boleta-foto-input, JPG/PNG); vista previa de la foto
//     (boleta-foto-vista, un data: URL) o «Sin foto» (boleta-sin-foto); la nota «Leer boleta manda la foto a Google.».
//   - Leyendo: el botón dice «Leyendo…», deshabilitado, y se ve «Leyendo la boleta…» (boleta-leyendo).
//   - Errores: aviso de una línea (boleta-aviso, data-tono = aviso | error) con «Cargar a mano» (boleta-cargar-a-mano,
//     #/compras/nueva) según el código.
import { randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { crc32, deflateSync } from 'node:zlib'
import { expect, test, type Page, type Route } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, contarTonosError, escanearConLector, MS_HUMANO, tonosError } from './ayudas'

const CLAVE_IA = 'clave-falsa-e2e-no-es-real'
const MENSAJE_TOPE = 'Llegaste al tope de lecturas de hoy. Cargá la compra a mano.'
const MENSAJE_FOTO = 'Esa imagen no se puede leer. Subí una foto JPG o PNG.'

/** Fixture de las 7 líneas del dibujo (el mismo que usa Vitest). */
const LECTURA_FIJA = JSON.parse(readFileSync('src/lib/fixtures/boletaLectura.json', 'utf8')).lectura as Record<string, unknown>

/** PNG de 1 × 1 que se arma acá; `n` cambia un byte de un chunk auxiliar, así cada foto tiene su propio hash. */
function pngUnico(n: number): Buffer {
  const chunk = (tipo: string, datos: Buffer): Buffer => {
    const largo = Buffer.alloc(4)
    largo.writeUInt32BE(datos.length)
    const cuerpo = Buffer.concat([Buffer.from(tipo, 'ascii'), datos])
    const crc = Buffer.alloc(4)
    crc.writeUInt32BE(crc32(cuerpo))
    return Buffer.concat([largo, cuerpo, crc])
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(1, 0)
  ihdr.writeUInt32BE(1, 4)
  ihdr[8] = 8 // profundidad
  ihdr[9] = 6 // RGBA
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', ihdr),
    chunk('tEXt', Buffer.from(`boleta-e2e\0${n}-${randomUUID()}`, 'latin1')),
    chunk('IDAT', deflateSync(Buffer.from([0, 255, 255, 255, 255]))),
    chunk('IEND', Buffer.alloc(0)),
  ])
}

let semilla = 1
const fotoNueva = (): { name: string; mimeType: string; buffer: Buffer } => ({ name: 'boleta.png', mimeType: 'image/png', buffer: pngUnico(semilla++) })

async function crearProveedorAPI(page: Page, nombre: string): Promise<void> {
  const r = await page.request.post('/api/proveedores', {
    headers: { Origin: ORIGEN },
    data: { nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
  })
  expect([201, 409], await r.text()).toContain(r.status()) // 409: la spec se repite en el mismo backend
}

async function irALeerBoleta(page: Page): Promise<void> {
  await page.goto('/#/compras/boleta')
  await expect(page.getByRole('heading', { name: 'Leer boleta', level: 1 })).toBeVisible()
}

async function elegirProveedor(page: Page, nombre: string): Promise<void> {
  await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: nombre })
}

const PROVEEDOR = 'Distribuidora Boleta E2E'
const leer = (page: Page) => page.getByTestId('leer-boleta')

function errorJSON(estado: number, codigo: string, mensaje: string) {
  return { status: estado, contentType: 'application/json', body: JSON.stringify({ error: { codigo, mensaje } }) }
}

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const r = await page.request.put('/api/ia/clave', { headers: { Origin: ORIGEN }, data: { clave: CLAVE_IA, pin: PIN_E2E } })
    expect(r.status(), await r.text()).toBe(204)
    await crearProveedorAPI(page, PROVEEDOR)
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const r = await page.request.post('/api/ia/clave/borrar', { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
    expect(r.status(), await r.text()).toBe(204)
  } finally {
    await page.close()
  }
})

// 1. ComprasLeerBoleta, BoletaSubir y BoletaLista (sin lectura real).
test('RF-72: el botón «Leer boleta» de la lista abre la pantalla y solo se habilita con proveedor y foto', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/compras')
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()

  const cabecera = page.getByTestId('cabecera-gestion')
  const acciones = await cabecera.getByRole('link').allTextContents()
  expect(acciones.map((t) => t.trim())).toEqual(['Proveedores', 'Leer boleta', '+ Cargar compra'])
  await expect(page.getByTestId('ir-leer-boleta')).toHaveAttribute('href', '#/compras/boleta')
  await page.getByTestId('ir-leer-boleta').click()

  await expect(page.getByRole('heading', { name: 'Leer boleta', level: 1 })).toBeVisible()
  await expect(page.getByTestId('miga-gestion')).toContainText('Compras › Leer boleta')
  await expect(page.getByText('Leer boleta manda la foto a Google.')).toBeVisible()
  // BoletaSubir: sin proveedor ni foto.
  await expect(page.getByTestId('boleta-sin-foto')).toHaveText('Sin foto')
  await expect(leer(page)).toBeDisabled()
  await expect(page.getByTestId('boleta-aviso')).toHaveCount(0)

  // Solo proveedor: sigue deshabilitado.
  await elegirProveedor(page, PROVEEDOR)
  await expect(leer(page)).toBeDisabled()

  // BoletaLista: con proveedor y foto.
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
  expect(await page.getByTestId('boleta-foto-vista').getAttribute('src')).toMatch(/^data:image\/png;base64,/)
  await expect(page.getByTestId('boleta-sin-foto')).toHaveCount(0)
  await expect(leer(page)).toBeEnabled()

  // «Subir foto» abre el selector de archivos.
  const selector = page.waitForEvent('filechooser')
  await page.getByTestId('boleta-subir-foto').click()
  expect((await selector).isMultiple()).toBe(false)

  // «Volver a la lista».
  await page.getByRole('link', { name: 'Volver a la lista' }).click()
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
})

// 2. BoletaLeyendo: la respuesta se demora con page.route (sin lectura real).
test('RF-72: mientras lee, se ve la espera y un segundo clic no manda otro pedido', async ({ page }) => {
  await abrirEmparejada(page)
  let pedidos = 0
  let soltar!: () => void
  const demora = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/compras/boleta/leer*', async (route: Route) => {
    pedidos++
    await demora
    await route.fulfill({ json: LECTURA_FIJA })
  })
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await leer(page).click()

  await expect(page.getByTestId('boleta-leyendo')).toContainText('Leyendo la boleta…')
  await expect(page.getByTestId('boleta-leyendo')).toContainText('Puede tardar 45 segundos.')
  await expect(leer(page)).toHaveText('Leyendo…')
  await expect(leer(page)).toBeDisabled()
  await leer(page).click({ force: true })
  await page.keyboard.press('Enter')
  await page.waitForTimeout(150)
  expect(pedidos).toBe(1)

  soltar()
  await expect(page.getByTestId('boleta-leyendo')).toHaveCount(0)
  expect(pedidos).toBe(1)
})

// 3. Los cinco errores, con page.route (409, 429, 503 y 400).
const ERRORES = [
  { estado: 429, codigo: 'tope_lecturas', mensaje: MENSAJE_TOPE, tono: 'aviso', aMano: true, habilitado: false },
  { estado: 409, codigo: 'ia_desactivada', mensaje: 'La IA está desactivada. Cargá la compra a mano.', tono: 'aviso', aMano: true, habilitado: false },
  { estado: 409, codigo: 'ia_sin_clave', mensaje: 'Falta cargar la clave de la IA.', tono: 'aviso', aMano: true, habilitado: false },
  { estado: 503, codigo: 'ia_no_disponible', mensaje: 'No se pudo conectar con la IA. Probá más tarde o cargala a mano.', tono: 'error', aMano: true, habilitado: true },
  { estado: 400, codigo: 'boleta_invalida', mensaje: MENSAJE_FOTO, tono: 'error', aMano: false, habilitado: false },
] as const

for (const e of ERRORES) {
  test(`RF-72: error ${e.codigo} (${e.estado}): texto exacto, tono ${e.tono}`, async ({ page }) => {
    await abrirEmparejada(page)
    let pedidos = 0
    await page.route('**/api/compras/boleta/leer*', async (route) => {
      pedidos++
      await route.fulfill(errorJSON(e.estado, e.codigo, e.mensaje))
    })
    await irALeerBoleta(page)
    await elegirProveedor(page, PROVEEDOR)
    await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
    await leer(page).click()

    const aviso = page.getByTestId('boleta-aviso')
    await expect(aviso).toContainText(e.mensaje)
    await expect(aviso).toHaveAttribute('data-tono', e.tono)
    await expect(page.getByTestId('boleta-cargar-a-mano')).toHaveCount(e.aMano ? 1 : 0)
    if (e.codigo === 'boleta_invalida') {
      // BoletaErrorFoto: se limpia la foto, así que «Leer boleta» queda deshabilitado hasta subir otra.
      await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
      await expect(leer(page)).toBeDisabled()
    } else if (e.habilitado) {
      await expect(leer(page)).toBeEnabled()
      await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
    } else {
      // Ámbar: «Leer boleta» queda deshabilitado hasta salir de la pantalla; la foto sigue.
      await expect(leer(page)).toBeDisabled()
      await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
    }
    expect(pedidos).toBe(1)
    if (e.aMano) {
      await page.getByTestId('boleta-cargar-a-mano').click()
      await expect(page.getByRole('heading', { name: 'Cargar compra', level: 1 })).toBeVisible()
    }
  })
}

test('RF-72: sin conexión conserva la foto, avisa en rojo y no ofrece «Cargar a mano»', async ({ page }) => {
  await abrirEmparejada(page)
  await page.route('**/api/compras/boleta/leer*', (route) => route.abort())
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await leer(page).click()
  await expect(page.getByTestId('boleta-aviso')).toContainText('Sin conexión con el sistema.')
  await expect(page.getByTestId('boleta-aviso')).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
  await expect(leer(page)).toBeEnabled()
})

// 4. GIF local: se ve el error y no sale ningún POST.
test('RF-72: un GIF se rechaza en el cliente y no sube nada', async ({ page }) => {
  await abrirEmparejada(page)
  let pedidos = 0
  await page.route('**/api/compras/boleta/leer*', async (route) => {
    pedidos++
    await route.fulfill({ json: LECTURA_FIJA })
  })
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  await page.getByTestId('boleta-foto-input').setInputFiles({ name: 'boleta.gif', mimeType: 'image/gif', buffer: Buffer.from('GIF89a\x01\x00\x01\x00') })
  await expect(page.getByTestId('boleta-aviso')).toContainText(MENSAJE_FOTO)
  await expect(page.getByTestId('boleta-aviso')).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
  await expect(leer(page)).toBeDisabled()
  expect(pedidos).toBe(0)
})

test('RF-72: una foto de más de 10 MB se rechaza en el cliente', async ({ page }) => {
  await abrirEmparejada(page)
  let pedidos = 0
  await page.route('**/api/compras/boleta/leer*', async (route) => {
    pedidos++
    await route.fulfill({ json: LECTURA_FIJA })
  })
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  await page.getByTestId('boleta-foto-input').setInputFiles({ name: 'grande.png', mimeType: 'image/png', buffer: Buffer.alloc(10 * 1024 * 1024 + 1) })
  await expect(page.getByTestId('boleta-aviso')).toContainText('La foto es muy pesada (hasta 10 MB).')
  await expect(leer(page)).toBeDisabled()
  expect(pedidos).toBe(0)
})

// Lectura real 1 (de 10): el Blob crudo llega al backend real (POS_LLM=falso), la pantalla lo recibe y pasa a la
// revisión (tanda 2, CP-17: ninguna dudosa arranca tildada y leer no cambia ningún costo).
test('RF-72, CP-17: lectura real con el backend (POS_LLM=falso) manda la foto cruda y las dudosas no arrancan tildadas', async ({ page }) => {
  await abrirEmparejada(page)
  const costos = async (): Promise<string> => {
    const r = await page.request.get('/api/productos')
    expect(r.status()).toBe(200)
    return JSON.stringify(((await r.json()) as Array<{ id: number; costo_centavos: number }>).map((x) => [x.id, x.costo_centavos]))
  }
  const costosAntes = await costos()
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  const foto = fotoNueva()
  await page.getByTestId('boleta-foto-input').setInputFiles(foto)
  const pedido = page.waitForRequest((r) => r.url().includes('/api/compras/boleta/leer') && r.method() === 'POST')
  const respuesta = page.waitForResponse((r) => r.url().includes('/api/compras/boleta/leer'))
  await leer(page).click()
  const p = await pedido
  expect(p.url()).toMatch(/\/api\/compras\/boleta\/leer\?proveedor_id=\d+$/)
  expect(p.headers()['content-type']).toBe('image/png')
  expect(p.postDataBuffer()?.equals(foto.buffer)).toBe(true)
  const r = await respuesta
  expect(r.status(), await r.text()).toBe(200)
  await expect(page.getByTestId('boleta-leyendo')).toHaveCount(0)
  await expect(page.getByTestId('boleta-aviso')).toHaveCount(0)

  // Revisión: la lectura fija del falso trae 3 líneas; «Jamón cocido» (confianza 60) es dudosa y no arranca tildada.
  await expect(page.getByRole('heading', { name: 'Revisar boleta', level: 1 })).toBeVisible()
  const filas = page.getByTestId('boleta-linea')
  await expect(filas).toHaveCount(3)
  const jamon = filas.filter({ hasText: 'Jamón cocido' })
  await expect(jamon).toHaveAttribute('data-estado', 'dudosa')
  await expect(jamon).toHaveAttribute('data-tildada', 'no')
  await expect(jamon.getByTestId('boleta-tildar')).not.toBeChecked()
  expect(await jamon.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe('rgb(252, 239, 217)')
  for (const fila of await filas.all()) {
    if ((await fila.getAttribute('data-estado')) !== 'buena') await expect(fila).toHaveAttribute('data-tildada', 'no')
  }
  await expect(page.getByTestId('boleta-restantes')).toContainText('lecturas hoy.')
  // Leer no cambia ningún costo.
  expect(await costos()).toBe(costosAntes)
})

// Pantalla de la revisión con la lectura fija del dibujo (sin lectura real: route.fulfill).
const LECTURA_DIBUJO = (cambios: Record<string, unknown> = {}): Record<string, unknown> => ({ ...LECTURA_FIJA, ...cambios })

async function leerConRoute(page: Page, lectura: Record<string, unknown>): Promise<void> {
  await page.route('**/api/compras/boleta/leer*', (route) => route.fulfill({ json: lectura }))
  await irALeerBoleta(page)
  await elegirProveedor(page, PROVEEDOR)
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await leer(page).click()
  await expect(page.getByTestId('revision-boleta')).toBeVisible()
}

/** Las líneas del dibujo, con cambios en algunas (por índice). */
function lineasConCambios(cambios: Record<number, Record<string, unknown>>): Record<string, unknown>[] {
  return (LECTURA_FIJA.lineas as Record<string, unknown>[]).map((l, i) => ({ ...l, ...(cambios[i] ?? {}) }))
}

/** Una revisión de costo que devuelve lo que se le pide, sin tocar el backend (los productos del fixture no existen). */
async function revisionSimulada(page: Page, contar?: { pedidos: number }): Promise<void> {
  await page.route('**/api/compras/revisar-costos', (route) => {
    if (contar) contar.pedidos++
    const l = (route.request().postDataJSON() as { lineas: Array<{ producto_id: number; costo_unitario_centavos: number }> }).lineas[0]
    return route.fulfill({
      json: {
        umbral_pb: 1000,
        multiplo_centavos: 100,
        revisiones: [
          {
            producto_id: l.producto_id,
            costo_anterior_centavos: l.costo_unitario_centavos,
            costo_nuevo_centavos: l.costo_unitario_centavos,
            suba_pb: null,
            variacion_pb: 0,
            variacion_grande: false,
            factor_sospechoso: false,
            alerta_costo: false,
            margen_actual_pb: null,
            margen_objetivo_pb: 3000,
            margen_bajo: false,
            precio_vigente_centavos: null,
            precio_sugerido_centavos: null,
          },
        ],
      },
    })
  })
}

const CAPTURAS = process.env.POS_CAPTURAS_T2 ?? ''
async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS === '') return
  await page.setViewportSize({ width: 1366, height: 768 })
  await page.screenshot({ path: `${CAPTURAS}/${nombre}.png` })
}

// 6. BoletaRevision y BoletaDescartadas.
test('RF-72, CP-17: la revisión muestra los 7 estados del dibujo, sus motivos y los totales', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO({ descartadas: 2, lecturas_restantes_hoy: 27 }))
  await captura(page, 'BoletaRevision')

  const filas = page.getByTestId('boleta-linea')
  await expect(filas).toHaveCount(7)
  await expect(filas.evaluateAll((els) => els.map((e) => e.getAttribute('data-estado')))).resolves.toEqual(['buena', 'buena', 'dudosa', 'dudosa', 'dudosa', 'bloqueada', 'bloqueada'])
  await expect(filas.evaluateAll((els) => els.map((e) => e.getAttribute('data-tildada')))).resolves.toEqual(['si', 'si', 'no', 'no', 'no', 'no', 'no'])

  await expect(filas.nth(3).getByTestId('boleta-motivo')).toHaveText('! No se leyó el costo.')
  await expect(filas.nth(4).getByTestId('boleta-motivo')).toHaveText('! Hay varios parecidos.')
  await expect(filas.nth(4).getByTestId('boleta-elegir-producto')).toBeVisible()
  await expect(filas.nth(5).getByTestId('boleta-motivo')).toHaveText('! Un pesable no va por pack.')
  await expect(filas.nth(6).getByTestId('boleta-motivo')).toHaveText('! Ya está en otra línea.')
  // Las bloqueadas no se pueden tildar.
  await expect(filas.nth(5).getByTestId('boleta-tildar')).toBeDisabled()
  await expect(filas.nth(6).getByTestId('boleta-tildar')).toBeDisabled()
  await filas.nth(5).getByTestId('boleta-tildar').click({ force: true })
  await expect(filas.nth(5)).toHaveAttribute('data-tildada', 'no')
  // Subió 15% y Antes $1.000 salen de variacion_pb y de la revisión, no de un cálculo en pantalla.
  await expect(filas.nth(2).getByTestId('boleta-variacion')).toHaveText('Subió 15%')
  await expect(filas.nth(2).getByTestId('boleta-antes')).toHaveText('Antes $1.000')
  await expect(filas.nth(0).getByTestId('boleta-variacion')).toHaveCount(0)
  // Lo leído, entre «».
  await expect(filas.nth(1).getByTestId('boleta-cantidad-texto')).toHaveText('«2 · x8»')
  await expect(filas.nth(1).getByTestId('boleta-cantidad')).toHaveText('16')
  await expect(filas.nth(1).getByTestId('boleta-costo')).toHaveText('$1.200')
  await expect(filas.nth(1).getByTestId('boleta-costo-texto')).toHaveText('«9.600»')
  await expect(filas.nth(1).getByTestId('boleta-subtotal')).toHaveText('$19.200')
  await expect(filas.nth(3).getByTestId('boleta-subtotal')).toHaveText('—')
  await expect(filas.nth(5).getByTestId('boleta-subtotal')).toHaveText('—')
  await expect(filas.nth(5).getByTestId('boleta-cantidad')).toHaveText('5 kg')
  // Pie y cabecera.
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('2 de 7 tildadas')
  await expect(page.getByTestId('boleta-restantes')).toHaveText('Quedan 27 lecturas hoy.')
  await expect(page.getByTestId('boleta-total')).toHaveText('$58.800')
  await expect(page.getByTestId('guardar-boleta')).toHaveText('Guardar compra · $58.800')
  await expect(page.getByTestId('boleta-descartadas')).toContainText('2 renglones no se pudieron leer.')
  await expect(page.getByTestId('boleta-descartadas')).toHaveAttribute('data-tono', 'aviso')
  await captura(page, 'BoletaDescartadas')

  // Tildar una dudosa a mano suma al total y al contador; destildarla lo saca.
  await filas.nth(2).getByTestId('boleta-tildar').check()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('3 de 7 tildadas')
  await expect(page.getByTestId('boleta-total')).toHaveText('$65.700')
  await filas.nth(2).getByTestId('boleta-tildar').uncheck()
  await expect(page.getByTestId('boleta-total')).toHaveText('$58.800')

  // «Leer otra» vuelve a subir, con el mismo proveedor.
  await page.getByTestId('leer-otra').click()
  await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
  await expect(page.getByLabel('Proveedor', { exact: true }).locator('option:checked')).toHaveText(PROVEEDOR)
})

test('RF-72: con ya_cargada y un solo renglón sin leer se ven los avisos de BoletaYaCargada', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO({ descartadas: 1, ya_cargada: { compra_id: 41 }, lecturas_restantes_hoy: 1 }))
  await captura(page, 'BoletaYaCargada')
  await expect(page.getByTestId('boleta-descartadas')).toContainText('1 renglón no se pudo leer.')
  await expect(page.getByTestId('boleta-restantes')).toHaveText('Queda 1 lectura hoy.')
  await expect(page.getByTestId('boleta-ya-cargada')).toContainText('Esta foto ya se cargó como compra.')
  await expect(page.getByTestId('boleta-ver-compra')).toHaveAttribute('href', '#/compras/41')
})

// 7. BoletaElegirProducto (productos propios de la spec: no tocan el catálogo de otras specs).
const OREO = 'Galletitas Oreo Boleta E2E'
const OREO_GOLDEN = 'Galletitas Oreo Golden Boleta E2E'

test('RF-72, RN-15: «Elegir producto» asigna un parecido; la lectura del lector solo llena el buscador del modal', async ({ page }) => {
  await contarTonosError(page) // antes de abrir: el contador se instala al cargar la página
  await abrirEmparejada(page)
  const oreo = await asegurarProducto(page, { nombre: OREO, precioCentavos: 1_872_000 })
  const golden = await asegurarProducto(page, { nombre: OREO_GOLDEN, precioCentavos: 95_000 })
  await leerConRoute(
    page,
    LECTURA_DIBUJO({ lineas: lineasConCambios({ 4: { candidatos: [{ id: oreo, nombre: OREO }, { id: golden, nombre: OREO_GOLDEN }] } }) }),
  )
  const fila = page.getByTestId('boleta-linea').nth(4)

  // Fuera del modal, la lectura se ignora con sonido de error (RN-15).
  await page.waitForTimeout(MS_HUMANO)
  const antes = await tonosError(page)
  await escanearConLector(page, '7798021000123')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes) // audio.error() son 2 osciladores

  await fila.getByTestId('boleta-elegir-producto').click()
  const modal = page.getByTestId('modal-elegir-producto')
  await expect(modal).toBeVisible()
  await expect(modal.getByTestId('elegir-leido')).toHaveText('GALLETITAS OREO 118')
  await expect(modal.getByTestId('candidato-opcion')).toHaveText([OREO, OREO_GOLDEN])
  await captura(page, 'BoletaElegirProducto')

  // Con el modal abierto, la lectura llena el buscador y no suena el error.
  const conModal = await tonosError(page)
  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, '7798021000123')
  await expect(page.getByTestId('buscar-producto-boleta')).toHaveValue('7798021000123')
  await expect(modal.getByTestId('elegir-sin-resultados')).toBeVisible()
  expect(await tonosError(page)).toBe(conModal)

  // Buscar por nombre muestra resultados; limpiar vuelve a los parecidos.
  await page.getByTestId('buscar-producto-boleta').fill('Oreo Golden Boleta')
  await expect(modal.getByTestId('resultado-opcion')).toHaveText([OREO_GOLDEN])
  await page.getByTestId('buscar-producto-boleta').fill('')
  await expect(modal.getByTestId('candidato-opcion')).toHaveCount(2)

  // Elegir un parecido: la línea queda con el producto, se pide la revisión de costo y se puede tildar.
  const revision = page.waitForResponse((r) => r.url().includes('/api/compras/revisar-costos'))
  await modal.getByTestId('candidato-opcion').first().click()
  await expect(modal).toHaveCount(0)
  await expect(fila.getByTestId('boleta-producto')).toHaveText(OREO)
  expect((await revision).status()).toBe(200)
  await expect(fila.getByTestId('boleta-motivo')).toHaveCount(0)
  await expect(fila.getByTestId('boleta-tildar')).toBeEnabled()
  await fila.getByTestId('boleta-tildar').check()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('3 de 7 tildadas')
})

// 8. «+ Nuevo producto».
test('RF-72: «+ Nuevo producto» abre el alta con el código leído y deja el producto asignado', async ({ page }) => {
  await abrirEmparejada(page)
  await revisionSimulada(page)
  const EAN = '7798021000555'
  await leerConRoute(page, LECTURA_DIBUJO({ lineas: lineasConCambios({ 4: { codigo: EAN } }) }))
  const fila = page.getByTestId('boleta-linea').nth(4)
  await fila.getByTestId('boleta-elegir-producto').click()
  await page.getByTestId('boleta-nuevo-producto').click()

  const alta = page.getByRole('dialog', { name: 'Nuevo producto' })
  await expect(alta.getByLabel('Código de barras')).toHaveValue(EAN)
  // Esc cierra solo el alta; «Elegir producto» sigue abierto.
  await page.keyboard.press('Escape')
  await expect(alta).toHaveCount(0)
  await expect(page.getByTestId('modal-elegir-producto')).toBeVisible()

  await page.getByTestId('boleta-nuevo-producto').click()
  await alta.getByLabel('Nombre').fill('Galletitas Nuevas Boleta E2E')
  await alta.getByLabel('Categoría').selectOption({ label: 'General' })
  await alta.getByLabel('Precio', { exact: true }).fill('900')
  await alta.getByRole('button', { name: 'Guardar' }).click()
  await expect(alta).toHaveCount(0)
  await expect(page.getByTestId('modal-elegir-producto')).toHaveCount(0)
  await expect(fila.getByTestId('boleta-producto')).toHaveText('Galletitas Nuevas Boleta E2E')
  await expect(fila.getByTestId('boleta-tildar')).toBeEnabled()
})

// 9. BoletaEditarLinea.
test('RF-72: «Editar línea» pasa el queso a «Por unidad», calcula «Cada unidad» y valida con armarLinea', async ({ page }) => {
  await abrirEmparejada(page)
  const pedidos = { pedidos: 0 }
  await revisionSimulada(page, pedidos)
  await leerConRoute(page, LECTURA_DIBUJO())
  const filas = page.getByTestId('boleta-linea')

  // Coca: 2 packs × 8 a $9.600.
  await filas.nth(1).getByTestId('boleta-editar').click()
  const modal = page.getByTestId('modal-editar-linea')
  await expect(modal).toBeVisible()
  await expect(modal.getByTestId('editar-leido')).toHaveText('COCA COLA 2.25 X8')
  await expect(modal.getByTestId('editar-textos')).toHaveText('«2» · «x8» · «9.600»')
  await expect(modal.getByTestId('editar-producto')).toHaveText('Coca-Cola 2,25 L')
  await expect(modal.getByTestId('modo-linea-boleta-PACK')).toHaveAttribute('aria-selected', 'true')
  await expect(modal.getByLabel('Packs')).toHaveValue('2')
  await expect(modal.getByLabel('Unidades por pack')).toHaveValue('8')
  await expect(modal.getByTestId('editar-costo-unitario')).toHaveValue('9600')
  await expect(modal.getByTestId('editar-cada-unidad')).toHaveText('Cada unidad: $1.200')
  await captura(page, 'BoletaEditarLinea')

  // Un costo inválido muestra el texto de armarLinea y no cierra.
  await modal.getByTestId('editar-costo-unitario').fill('abc')
  await modal.getByTestId('editar-listo').click()
  await expect(modal.getByTestId('editar-error')).toHaveText('Revisá el costo.')
  await expect(modal).toBeVisible()
  expect(pedidos.pedidos).toBe(0)

  // «Listo» válido: cierra, destilda y pide la revisión de esa línea.
  await modal.getByTestId('editar-costo-unitario').fill('10000')
  const revision = page.waitForRequest('**/api/compras/revisar-costos')
  await modal.getByTestId('editar-listo').click()
  const cuerpo = (await revision).postDataJSON() as { lineas: Array<{ producto_id: number; costo_unitario_centavos: number }> }
  expect(cuerpo.lineas).toEqual([{ producto_id: 12, costo_unitario_centavos: 125000 }])
  await expect(modal).toHaveCount(0)
  await expect(filas.nth(1).getByTestId('boleta-costo')).toHaveText('$1.250')
  await expect(filas.nth(1).getByTestId('boleta-subtotal')).toHaveText('$20.000')
  await expect(filas.nth(1).getByTestId('boleta-tildar')).toBeEnabled()

  // Queso: un pesable por pack abre «Por unidad» y vacío; al corregir deja de estar bloqueado.
  await expect(filas.nth(5)).toHaveAttribute('data-estado', 'bloqueada')
  await filas.nth(5).getByTestId('boleta-editar').click()
  await expect(modal.getByTestId('modo-linea-boleta')).toHaveCount(0) // un pesable no tiene «Por pack»
  await expect(modal.getByLabel('Cantidad (kg)')).toHaveValue('')
  await expect(modal.getByTestId('editar-costo-unitario')).toHaveValue('')
  await modal.getByLabel('Cantidad (kg)').fill('5')
  await modal.getByTestId('editar-costo-unitario').fill('6200')
  await modal.getByTestId('editar-listo').click()
  await expect(modal).toHaveCount(0)
  await expect(filas.nth(5)).not.toHaveAttribute('data-estado', 'bloqueada')
  await expect(filas.nth(5).getByTestId('boleta-motivo')).toHaveCount(0)
  await expect(filas.nth(5).getByTestId('boleta-subtotal')).toHaveText('$31.000')
  await expect(filas.nth(5).getByTestId('boleta-tildar')).toBeEnabled()
})

// 10b. Datos hostiles (CP-54, RN-24): todo lo que trae la IA se ve como texto.
test('CP-54, RN-24: lo que trae la IA se ve como texto y no ejecuta nada', async ({ page }) => {
  await abrirEmparejada(page)
  const HOSTIL = '<img src=x onerror=window.__xss=1>'
  await leerConRoute(
    page,
    LECTURA_DIBUJO({ lineas: lineasConCambios({ 0: { descripcion: HOSTIL, precio_texto: HOSTIL, cantidad_texto: HOSTIL, codigo: HOSTIL } }) }),
  )
  const fila = page.getByTestId('boleta-linea').first()
  await expect(fila.getByTestId('boleta-leido')).toContainText(HOSTIL)
  await expect(fila.getByTestId('boleta-costo-texto')).toHaveText(`«${HOSTIL}»`)
  await expect(fila.getByTestId('boleta-cantidad-texto')).toHaveText(`«${HOSTIL}»`)
  await expect(page.getByTestId('revision-boleta').locator('img')).toHaveCount(0)
  // Tampoco en «Editar línea».
  await fila.getByTestId('boleta-editar').click()
  await expect(page.getByTestId('editar-leido')).toHaveText(HOSTIL)
  await expect(page.getByTestId('modal-editar-linea').locator('img')).toHaveCount(0)
  await page.waitForTimeout(200)
  expect(await page.evaluate(() => (window as unknown as { __xss?: number }).__xss)).toBeUndefined()
})

// 10c. Revisión de costo que falla (AdD 3).
test('RF-72: si la revisión de costo falla, la línea no se puede tildar hasta «Reintentar»', async ({ page }) => {
  await abrirEmparejada(page)
  await page.route('**/api/compras/revisar-costos', (route) => route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }) }))
  await leerConRoute(page, LECTURA_DIBUJO())
  const fila = page.getByTestId('boleta-linea').first()
  await fila.getByTestId('boleta-editar').click()
  await page.getByTestId('editar-costo-unitario').fill('3400')
  await page.getByTestId('editar-listo').click()

  await expect(fila.getByTestId('boleta-revision-fallo')).toHaveText('No se pudo comparar el costo. Reintentá.')
  await expect(fila.getByTestId('boleta-tildar')).toBeDisabled()
  await expect(fila).toHaveAttribute('data-tildada', 'no')
  await captura(page, 'BoletaRevisionFallo')
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('1 de 7 tildadas')

  // Sin la ruta que falla, «Reintentar» pide de nuevo y habilita la casilla.
  await page.unroute('**/api/compras/revisar-costos')
  await revisionSimulada(page)
  await fila.getByTestId('boleta-revision-reintentar').click()
  await expect(fila.getByTestId('boleta-revision-fallo')).toHaveCount(0)
  await expect(fila.getByTestId('boleta-tildar')).toBeEnabled()
  await fila.getByTestId('boleta-tildar').check()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('2 de 7 tildadas')
})
