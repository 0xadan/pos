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
//   - Leyendo: se ve «Leyendo la boleta…» (boleta-leyendo) y no hay botón para leer de nuevo.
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
// Los ids del fixture (11 a 17) se corren lejos de los reales: el backend es compartido con otras specs y un producto
// recién creado puede tomar el 11 y chocar como «repetido» con la línea 7 del dibujo.
const DESPLAZAMIENTO_IDS = 9_000_000
const LECTURA_FIJA = (() => {
  const lectura = JSON.parse(readFileSync('src/lib/fixtures/boletaLectura.json', 'utf8')).lectura as { lineas: Array<{ producto: { id: number } | null }> }
  for (const l of lectura.lineas) if (l.producto !== null) l.producto.id += DESPLAZAMIENTO_IDS
  return lectura as unknown as Record<string, unknown>
})()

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
  await expect(page.getByRole('heading', { name: 'Leer una boleta con IA' })).toBeVisible()
}

async function elegirProveedor(page: Page, nombre: string): Promise<void> {
  await page.getByLabel('Proveedor', { exact: true }).selectOption({ label: nombre })
}

const PROVEEDOR = 'Distribuidora Boleta E2E'
test.use({
  permissions: ['camera'],
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] },
})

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

  await expect(page.getByTestId('leer-boleta-desde-lista')).toHaveAttribute('href', '#/compras/boleta')
  await page.getByTestId('leer-boleta-desde-lista').click()

  await expect(page.getByRole('heading', { name: 'Leer una boleta con IA' })).toBeVisible()
  await expect(page.getByText('La foto se manda a Gemini para leerla.')).toBeVisible()
  // BoletaSubir: sin foto no hay proveedor ni «Leer la boleta».
  await expect(page.getByTestId('boleta-sin-foto')).toContainText('Arrastrá la foto de la boleta')
  await expect(leer(page)).toHaveCount(0)
  await expect(page.getByTestId('boleta-aviso')).toHaveCount(0)
  await captura(page, 'BoletaSubir')

  // Solo foto: falta el proveedor.
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await expect(leer(page)).toBeDisabled()

  // BoletaLista: con proveedor y foto.
  await elegirProveedor(page, PROVEEDOR)
  await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
  expect(await page.getByTestId('boleta-foto-vista').getAttribute('src')).toMatch(/^data:image\/png;base64,/)
  await expect(page.getByTestId('boleta-sin-foto')).toHaveCount(0)
  await expect(leer(page)).toBeEnabled()
  await captura(page, 'BoletaLista')

  await expect(page.getByTestId('boleta-webcam')).toHaveText('Sacar con la cámara')
  // «Subir foto» abre el selector de archivos.
  const selector = page.waitForEvent('filechooser')
  await page.getByTestId('boleta-subir-foto').click()
  expect((await selector).isMultiple()).toBe(false)

  // «Cancelar» vuelve a la lista.
  await page.getByTestId('cancelar-boleta').click()
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
})

// Tanda 6: «Sacar con la webcam» (cámara falsa de Chromium; no lee: no gasta lecturas).
test('RF-72, RF-56: «Sacar con la webcam» deja la foto lista y habilita «Leer boleta»; sin cámara, el modal ofrece «Subir foto»', async ({ page }) => {
  await page.addInitScript(() => {
    const original = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices)
    ;(window as unknown as { __sinCamara: boolean }).__sinCamara = false
    navigator.mediaDevices.getUserMedia = (c?: MediaStreamConstraints) =>
      (window as unknown as { __sinCamara: boolean }).__sinCamara ? Promise.reject(new DOMException('no hay', 'NotFoundError')) : original(c)
  })
  await abrirEmparejada(page)
  await page.goto('/#/compras/boleta')
  await expect(leer(page)).toHaveCount(0)
  await page.getByTestId('boleta-webcam').click()
  const modal = page.getByTestId('modal-webcam')
  await expect.poll(() => modal.locator('video').evaluate((v: HTMLVideoElement) => v.videoWidth)).toBeGreaterThan(0)
  await page.getByTestId('webcam-sacar').click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('boleta-foto-vista')).toBeVisible()
  expect(await page.getByTestId('boleta-foto-vista').getAttribute('src')).toMatch(/^data:image\/jpeg;base64,/)
  await elegirProveedor(page, PROVEEDOR)
  await expect(leer(page)).toBeEnabled()

  // Sin cámara: el panel de T-PC5-04 y «Subir foto» abre el selector.
  await page.evaluate(() => {
    ;(window as unknown as { __sinCamara: boolean }).__sinCamara = true
  })
  await page.getByTestId('boleta-webcam').click()
  const panel = page.getByTestId('webcam-sin-camara')
  await expect(panel).toContainText('No se encontró la cámara')
  const elegir = page.waitForEvent('filechooser')
  await panel.getByRole('button', { name: 'Subir foto' }).click()
  await elegir
  await expect(modal).toHaveCount(0)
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
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await elegirProveedor(page, PROVEEDOR)
  await leer(page).click()

  await expect(page.getByTestId('boleta-leyendo')).toContainText('Leyendo la boleta…')
  await expect(page.getByTestId('boleta-leyendo')).toContainText('Puede tardar hasta 45 segundos.')
  await captura(page, 'BoletaLeyendo')
  await expect(leer(page)).toHaveCount(0)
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
    await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
    await elegirProveedor(page, PROVEEDOR)
    await leer(page).click()

    const aviso = page.getByTestId('boleta-aviso')
    await expect(aviso).toContainText(e.mensaje)
    await expect(aviso).toHaveAttribute('data-tono', e.tono)
    await expect(page.getByTestId('boleta-cargar-a-mano')).toHaveCount(e.aMano ? 1 : 0)
    if (e.codigo === 'boleta_invalida') {
      // BoletaErrorFoto: se limpia la foto, así que «Leer boleta» queda deshabilitado hasta subir otra.
      await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
      await expect(leer(page)).toHaveCount(0)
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
      await expect(page.getByRole('heading', { name: 'Cargar una compra' })).toBeVisible()
    }
  })
}

test('RF-72: sin conexión conserva la foto, avisa en rojo y no ofrece «Cargar a mano»', async ({ page }) => {
  await abrirEmparejada(page)
  await page.route('**/api/compras/boleta/leer*', (route) => route.abort())
  await irALeerBoleta(page)
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await elegirProveedor(page, PROVEEDOR)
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
  await page.getByTestId('boleta-foto-input').setInputFiles({ name: 'boleta.gif', mimeType: 'image/gif', buffer: Buffer.from('GIF89a\x01\x00\x01\x00') })
  await expect(page.getByTestId('boleta-aviso')).toContainText(MENSAJE_FOTO)
  await expect(page.getByTestId('boleta-aviso')).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
  await expect(leer(page)).toHaveCount(0)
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
  await page.getByTestId('boleta-foto-input').setInputFiles({ name: 'grande.png', mimeType: 'image/png', buffer: Buffer.alloc(10 * 1024 * 1024 + 1) })
  await expect(page.getByTestId('boleta-aviso')).toContainText('La foto es muy pesada (hasta 10 MB).')
  await expect(leer(page)).toHaveCount(0)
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
  const foto = fotoNueva()
  await page.getByTestId('boleta-foto-input').setInputFiles(foto)
  await elegirProveedor(page, PROVEEDOR)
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
  await expect(page.getByRole('heading', { name: 'Revisá lo que se leyó' })).toBeVisible()
  const filas = page.getByTestId('boleta-linea')
  await expect(filas).toHaveCount(3)
  const jamon = filas.filter({ hasText: 'Jamón cocido' })
  await expect(jamon).toHaveAttribute('data-estado', 'dudosa')
  await expect(jamon).toHaveAttribute('data-tildada', 'no')
  for (const fila of await filas.all()) {
    if ((await fila.getAttribute('data-estado')) !== 'buena') await expect(fila).toHaveAttribute('data-tildada', 'no')
  }
  await page.getByTestId('pasar-compra').click()
  await expect(jamon.getByTestId('boleta-sumar')).toBeVisible()
  await expect(page.getByTestId('boleta-restantes')).toContainText('lecturas hoy.')
  // Leer no cambia ningún costo.
  expect(await costos()).toBe(costosAntes)
})

// Pantalla de la revisión con la lectura fija del dibujo (sin lectura real: route.fulfill).
const LECTURA_DIBUJO = (cambios: Record<string, unknown> = {}): Record<string, unknown> => ({ ...LECTURA_FIJA, ...cambios })

async function leerConRoute(page: Page, lectura: Record<string, unknown>): Promise<void> {
  await page.route('**/api/compras/boleta/leer*', (route) => route.fulfill({ json: { ...lectura, proveedor_id: Number(new URL(route.request().url()).searchParams.get('proveedor_id')) } }))
  await irALeerBoleta(page)
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await elegirProveedor(page, PROVEEDOR)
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

const CAPTURAS = process.env.POS_CAPTURAS_T3 ?? process.env.POS_CAPTURAS_T2 ?? ''
async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS === '') return
  await page.setViewportSize({ width: 1366, height: 768 })
  await page.mouse.move(0, 0)
  await page.screenshot({ path: `${CAPTURAS}/${nombre}.png`, animations: 'disabled' })
}

// 6. BoletaRevision y BoletaDescartadas.
test('RF-72, CP-17: la revisión muestra los 7 estados del dibujo, sus motivos y los totales', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO({ descartadas: 2, lecturas_restantes_hoy: 27 }))
  const filas = page.getByTestId('boleta-linea')
  await expect(filas).toHaveCount(7)
  await expect(filas.evaluateAll((els) => els.map((e) => e.getAttribute('data-estado')))).resolves.toEqual(['buena', 'buena', 'dudosa', 'dudosa', 'dudosa', 'bloqueada', 'bloqueada'])
  await expect(filas.evaluateAll((els) => els.map((e) => e.getAttribute('data-tildada')))).resolves.toEqual(['si', 'si', 'no', 'no', 'no', 'no', 'no'])

  await expect(filas.nth(3).getByTestId('boleta-motivo')).toHaveText('No se leyó el costo.')
  await expect(filas.nth(4).getByTestId('boleta-motivo')).toHaveText('2 productos parecidos')
  await expect(filas.nth(4).getByTestId('boleta-elegir-producto')).toBeVisible()
  await expect(filas.nth(5).getByTestId('boleta-motivo')).toHaveText('Un pesable no va por pack.')
  await expect(filas.nth(6).getByTestId('boleta-motivo')).toHaveText('Ya está en otra línea.')
  await expect(filas.nth(1).getByTestId('boleta-cantidad')).toHaveText('2 packs · 16 u.')
  await expect(filas.nth(1).getByTestId('boleta-costo')).toHaveText('$1.200')
  await expect(filas.nth(5).getByTestId('boleta-cantidad')).toHaveText('5 kg')
  await expect(page.getByTestId('boleta-descartadas')).toContainText('2 renglones no se pudieron leer.')
  await expect(page.getByTestId('boleta-descartadas')).toHaveAttribute('data-tono', 'aviso')
  await captura(page, 'BoletaDescartadas')
  await page.getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(page.getByTestId('boleta-descartadas')).toHaveCount(0)
  await captura(page, 'BoletaRevision')

  // En la compra: las bloqueadas no se pueden tildar; la variación sale de la revisión, no de un cálculo en pantalla.
  await pasar(page)
  await expect(filas.nth(5).getByTestId('boleta-sumar')).toBeDisabled()
  await expect(filas.nth(6).getByTestId('boleta-sumar')).toBeDisabled()
  await expect(filas.nth(2).getByTestId('boleta-variacion')).toHaveText('Subió 15 %')
  await expect(filas.nth(2).getByTestId('boleta-antes')).toHaveText('Antes $1.000')
  await expect(filas.nth(0).getByTestId('boleta-variacion')).toHaveCount(0)
  await expect(filas.nth(1).getByTestId('boleta-subtotal')).toHaveText('$19.200')
  await expect(filas.nth(3).getByTestId('boleta-subtotal')).toHaveText('—')
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 5')
  await expect(page.getByTestId('boleta-restantes')).toHaveText('Quedan 27 lecturas hoy.')
  await expect(page.getByTestId('boleta-total')).toHaveText('$58.800')
  await expect(page.getByTestId('guardar-boleta')).toHaveText('Guardar la compra')
  // Tildar una dudosa a mano suma al total y al contador; destildarla lo saca.
  await filas.nth(2).getByTestId('boleta-sumar').click()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 4')
  await expect(page.getByTestId('boleta-total')).toHaveText('$65.700')
  await filas.nth(2).getByTestId('boleta-quitar').click()
  await expect(page.getByTestId('boleta-total')).toHaveText('$58.800')
  // La compra no vuelve a la revisión: «Descartar» (lámina Q-Cargar-compra) tira la lectura.

  // «Leer otra» vuelve a subir, con el mismo proveedor.
  await page.getByTestId('leer-otra').click()
  // Se confirma: tira la revisión y gasta otra lectura. El foco arranca en «Volver».
  await expect(page.getByTestId('leer-otra-confirmar').getByRole('button', { name: 'Volver', exact: true })).toBeFocused()
  await page.getByTestId('leer-otra-aceptar').click()
  await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
  // Lámina Q-Boleta-subir: el proveedor se ve con la foto ya elegida; se conserva el de antes.
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await expect(page.getByLabel('Proveedor', { exact: true }).locator('option:checked')).toHaveText(PROVEEDOR)
})

test('RF-72: con ya_cargada y un solo renglón sin leer se ven los avisos de BoletaYaCargada', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO({ descartadas: 1, ya_cargada: { compra_id: 41 }, lecturas_restantes_hoy: 1 }))
  await expect(page.getByTestId('boleta-descartadas')).toContainText('1 renglón no se pudo leer.')
  await expect(page.getByTestId('boleta-ya-cargada')).toContainText('Esta foto ya se cargó como compra.')
  await page.getByTestId('boleta-descartadas').getByRole('button', { name: 'Cerrar aviso' }).click()
  await captura(page, 'BoletaYaCargada')
  await expect(page.getByTestId('boleta-ver-compra')).toHaveAttribute('href', '#/compras/41')
  await pasar(page)
  await expect(page.getByTestId('boleta-restantes')).toHaveText('Queda 1 lectura hoy.')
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
  await pasar(page)
  await expect(fila.getByTestId('boleta-sumar')).toBeEnabled()
  await fila.getByTestId('boleta-sumar').click()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 4')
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
  await alta.getByLabel('Precio de venta', { exact: true }).fill('900')
  await alta.getByRole('button', { name: 'Guardar' }).click()
  await expect(alta).toHaveCount(0)
  await expect(page.getByTestId('modal-elegir-producto')).toHaveCount(0)
  await expect(fila.getByTestId('boleta-producto')).toHaveText('Galletitas Nuevas Boleta E2E')
  await pasar(page)
  await expect(fila.getByTestId('boleta-sumar')).toBeEnabled()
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
  expect(cuerpo.lineas).toEqual([{ producto_id: 12 + DESPLAZAMIENTO_IDS, costo_unitario_centavos: 125000 }])
  await expect(modal).toHaveCount(0)
  await expect(filas.nth(1).getByTestId('boleta-costo')).toHaveText('$1.250')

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
  await pasar(page)
  await expect(filas.nth(1).getByTestId('boleta-subtotal')).toHaveText('$20.000')
  await expect(filas.nth(1).getByTestId('boleta-sumar')).toBeEnabled()
  await expect(filas.nth(5).getByTestId('boleta-subtotal')).toHaveText('$31.000')
  await expect(filas.nth(5).getByTestId('boleta-sumar')).toBeEnabled()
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
  await expect(page.getByTestId('revision-boleta').locator('img')).toHaveCount(0)
  // Tampoco en «Editar línea».
  await fila.getByTestId('boleta-editar').click()
  await expect(page.getByTestId('editar-leido')).toHaveText(HOSTIL)
  await expect(page.getByTestId('editar-textos')).toContainText(`«${HOSTIL}»`)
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
  await pasar(page)
  await expect(fila.getByTestId('boleta-sumar')).toBeDisabled()
  await expect(fila.getByTestId('boleta-sumar')).toBeVisible()
  await captura(page, 'BoletaRevisionFallo')
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 6')

  // Sin la ruta que falla, «Reintentar» pide de nuevo y habilita la casilla.
  await page.unroute('**/api/compras/revisar-costos')
  await revisionSimulada(page)
  await fila.getByTestId('boleta-revision-reintentar').click()
  await expect(fila.getByTestId('boleta-revision-fallo')).toHaveCount(0)
  await expect(fila.getByTestId('boleta-sumar')).toBeEnabled()
  await fila.getByTestId('boleta-sumar').click()
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 5')
})

// Lámina Q-Cargar-compra: en la compra se puede sumar un producto que no vino en el papel.
test('RF-72: en la compra de la boleta se suma un producto buscándolo y entra con su costo', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Galletitas Sumadas ${Date.now()}`
  await asegurarProducto(page, { nombre, precioCentavos: 300_000 })
  await revisionSimulada(page)
  await leerConRoute(page, LECTURA_DIBUJO({}))
  await pasar(page)
  const filas = page.getByTestId('boleta-linea')
  await expect(filas).toHaveCount(7)
  await page.getByTestId('buscar-producto-compra').fill(nombre)
  await page.getByTestId('buscar-producto-compra').press('Enter')
  await page.getByTestId('resultado-opcion').filter({ hasText: nombre }).click()
  await page.getByTestId('editar-cantidad').fill('2')
  await page.getByTestId('editar-costo-unitario').fill('500')
  await page.getByTestId('editar-listo').click()
  const nueva = filas.filter({ hasText: nombre })
  await expect(nueva.getByTestId('boleta-subtotal')).toHaveText('$1.000')
  await expect(nueva.getByTestId('boleta-quitar')).toBeVisible()
  await expect(filas).toHaveCount(8)
})

// ───────────────────────────── Parte 3: guardar y alertas (tanda 3) ─────────────────────────────
// Lecturas reales de esta parte: 11 (1), 12 (1), 13 (2), 14 (1) y 15 (1). Con la 1 de arriba son 7 de las 10 permitidas.
// Confirmar es real. La lectura se reescribe con route.fetch para que apunte a productos propios de la spec («… Boleta E2E»),
// con costos conocidos, y no toque el catálogo de otras specs.

interface Propio {
  id: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE'
  categoria_id: number
}
interface PropiosBoleta {
  yerba: Propio
  fideos: Propio
  jamon: Propio
}

/** Crea un producto con costo conocido (o reusa el que ya tiene ese nombre). */
async function productoPropio(page: Page, nombre: string, tipo: 'NORMAL' | 'PESABLE', precio: number, costo: number, plu: number | null): Promise<Propio> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  const r = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre,
      marca: null,
      categoria_id: cat.id,
      proveedor_id: null,
      tipo,
      codigo_generico: null,
      plu,
      costo_centavos: costo,
      precio_venta_centavos: tipo === 'NORMAL' ? precio : null,
      precio_kg_centavos: tipo === 'PESABLE' ? precio : null,
      margen_estimado_pb: null,
    },
  })
  if (r.status() === 201) return { id: ((await r.json()) as { id: number }).id, nombre, tipo, categoria_id: cat.id }
  const lista = (await (await page.request.get(`/api/productos?tipo=${tipo}`)).json()) as Array<{ id: number; nombre: string }>
  const ya = lista.find((x) => x.nombre === nombre)
  if (!ya) throw new Error(`no se pudo crear ${nombre}: ${r.status()} ${await r.text()}`)
  return { id: ya.id, nombre, tipo, categoria_id: cat.id }
}

/** Los tres productos de la lectura fija del falso, con los costos de TestAPIBoleta: yerba $260 (margen bajo con el pack nuevo), fideos $1.000 (+15,05 %), jamón $8.000/kg. */
async function propiosDeBoleta(page: Page, tag: number): Promise<PropiosBoleta> {
  return {
    yerba: await productoPropio(page, `Yerba Playadito 1 kg Boleta E2E ${tag}`, 'NORMAL', 30_000, 26_000, null),
    fideos: await productoPropio(page, `Fideos Matarazzo 500 g Boleta E2E ${tag}`, 'NORMAL', 200_000, 100_000, null),
    jamon: await productoPropio(page, `Jamón cocido Boleta E2E ${tag}`, 'PESABLE', 1_200_000, 800_000, 360 + tag),
  }
}

async function crearProveedor(page: Page, nombre: string): Promise<number> {
  await crearProveedorAPI(page, nombre)
  const lista = (await (await page.request.get('/api/proveedores')).json()) as Array<{ id: number; nombre: string }>
  const p = lista.find((x) => x.nombre === nombre)
  if (!p) throw new Error(`falta el proveedor ${nombre}`)
  return p.id
}

async function comprasDe(page: Page, proveedorId: number): Promise<Array<{ id: number; total_centavos: number }>> {
  const r = await page.request.get(`/api/compras?proveedor_id=${proveedorId}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as Array<{ id: number; total_centavos: number }>
}

async function productoAPI(page: Page, id: number): Promise<{ costo_centavos: number; precio_venta_centavos: number | null; precio_kg_centavos: number | null }> {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as { costo_centavos: number; precio_venta_centavos: number | null; precio_kg_centavos: number | null }
}

async function revisionReal(page: Page, productoId: number, costo: number): Promise<Record<string, unknown>> {
  const r = await page.request.post('/api/compras/revisar-costos', { headers: { Origin: ORIGEN }, data: { lineas: [{ producto_id: productoId, costo_unitario_centavos: costo }] } })
  expect(r.status(), await r.text()).toBe(200)
  return ((await r.json()) as { revisiones: Array<Record<string, unknown>> }).revisiones[0]
}

/**
 * Lectura real (POS_LLM=falso) reescrita para que apunte a los productos propios: el token, la foto y el conteo del tope son
 * los del backend; el cruce, la propuesta y la revisión se arman acá con los productos y costos de la spec.
 */
async function leerRealConPropios(page: Page, propios: PropiosBoleta, proveedor: string, foto = fotoNueva()): Promise<void> {
  const { yerba, fideos, jamon } = propios
  await page.route('**/api/compras/boleta/leer*', async (route: Route) => {
    const real = await route.fetch()
    const j = (await real.json()) as { lineas: Array<Record<string, unknown>> }
    const armado: Array<[Propio, Record<string, unknown>]> = [
      [yerba, { modo: 'PACK', cantidad_milesimas: 288_000, costo_unitario_centavos: 26_667, packs: 24, unidades_por_pack: 12, costo_pack_centavos: 320_000 }],
      [fideos, { modo: 'UNIDAD', cantidad_milesimas: 12_000, costo_unitario_centavos: 115_050, packs: 0, unidades_por_pack: 1, costo_pack_centavos: 0 }],
      [jamon, { modo: 'UNIDAD', cantidad_milesimas: 2_350, costo_unitario_centavos: 800_000, packs: 0, unidades_por_pack: 1, costo_pack_centavos: 0 }],
    ]
    for (let i = 0; i < 3; i++) {
      const [p, propuesta] = armado[i]
      const l = j.lineas[i]
      const revision = await revisionReal(page, p.id, propuesta.costo_unitario_centavos as number)
      const motivos = [
        ...(((l.confianza as number | null) ?? 100) < 70 ? ['confianza_baja'] : []),
        ...(revision.variacion_grande === true ? ['variacion_grande'] : []),
      ]
      Object.assign(l, {
        producto: { id: p.id, nombre: p.nombre, tipo: p.tipo, categoria_id: p.categoria_id },
        candidatos: [],
        propuesta,
        revision,
        motivos,
        dudosa: motivos.length > 0,
        tildable: true,
      })
    }
    await route.fulfill({ response: real, json: j })
  })
  await irALeerBoleta(page)
  await page.getByTestId('boleta-foto-input').setInputFiles(foto)
  await elegirProveedor(page, proveedor)
  await leer(page).click()
  await expect(page.getByTestId('revision-boleta')).toBeVisible()
  await expect(page.getByTestId('boleta-linea')).toHaveCount(3)
  await pasar(page)
}

/** «Pasar a la compra»: de la revisión a la compra, donde se tilda, se paga y se guarda. */
async function pasar(page: Page): Promise<void> {
  await page.getByTestId('pasar-compra').click()
  await expect(page.getByTestId('compra-de-boleta')).toBeVisible()
}

const fila = (page: Page, texto: string) => page.getByTestId('boleta-linea').filter({ hasText: texto })
const tildarFila = (page: Page, texto: string) => fila(page, texto).getByTestId('boleta-sumar').click()
const guardarBoleta = (page: Page) => page.getByTestId('guardar-boleta')
const esConfirmar = (r: { url(): string; method(): string }) => r.url().includes('/api/compras/boleta/confirmar') && r.method() === 'POST'

// 11. HU-12, RF-72: BoletaGuardada.
test('HU-12, RF-72: guarda las tildadas, muestra las alertas y las conserva al volver de «Cambiar precio»', async ({ page }) => {
  await abrirEmparejada(page)
  const prov = await crearProveedor(page, 'Distribuidora Boleta Guardar E2E')
  const propios = await propiosDeBoleta(page, 1)
  await leerRealConPropios(page, propios, 'Distribuidora Boleta Guardar E2E')

  // Las buenas arrancan tildadas, las dudosas no; se tilda una dudosa (los fideos) y el jamón queda afuera.
  await expect(fila(page, 'Yerba').getByTestId('boleta-quitar')).toBeVisible()
  await expect(fila(page, 'Jamón').getByTestId('boleta-sumar')).toBeVisible()
  await tildarFila(page, 'FIDEOS')
  await captura(page, 'BoletaRevisionGuardar')

  const pedido = page.waitForRequest(esConfirmar)
  await guardarBoleta(page).click()
  const cuerpo = (await pedido).postDataJSON() as Record<string, unknown>
  const lineas = cuerpo.lineas as Array<{ producto_id: number }>
  expect(lineas.map((l) => l.producto_id).sort()).toEqual([propios.yerba.id, propios.fideos.id].sort())
  expect(cuerpo.clave_solicitud).toMatch(/^[0-9a-f-]{36}$/)
  expect(typeof cuerpo.boleta_token).toBe('string')
  expect(cuerpo.pedido_id ?? null).toBeNull()

  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await expect(page.getByTestId('compra-guardada-aviso')).toContainText('Compra guardada.')
  const compras = await comprasDe(page, prov)
  expect(compras).toHaveLength(1)
  const detalle = page.url().split('/').pop()
  expect(detalle).toBe(String(compras[0].id))

  // Alertas: los fideos subieron 15,05 % y la yerba quedó con margen bajo.
  const alertas = page.getByTestId('alerta-costo')
  await expect(alertas).toHaveCount(2)
  const fideos = alertas.filter({ hasText: 'Fideos' })
  await expect(fideos.getByTestId('alerta-detalle')).toContainText('$1.000 → $1.150,50')
  await captura(page, 'BoletaGuardada')

  // HU-12: los costos cambiaron y el precio de venta, no.
  expect(await productoAPI(page, propios.yerba.id)).toMatchObject({ costo_centavos: 26_667, precio_venta_centavos: 30_000 })
  expect(await productoAPI(page, propios.fideos.id)).toMatchObject({ costo_centavos: 115_050, precio_venta_centavos: 200_000 })
  expect((await productoAPI(page, propios.jamon.id)).costo_centavos).toBe(800_000)

  // Lienzo 64be: la tarjeta trae el precio editable y «Aplicar N precios». Las tarjetas se conservan al ir a la ficha
  // del producto y volver con «Atrás».
  await expect(fideos.getByTestId('alerta-precio')).not.toHaveValue('')
  await page.evaluate((id) => (location.hash = `#/productos/${id}`), propios.fideos.id)
  await expect(page).toHaveURL(new RegExp(`#/productos/${propios.fideos.id}$`))
  await page.goBack()
  await expect(page).toHaveURL(new RegExp(`#/compras/${compras[0].id}$`))
  await expect(page.getByTestId('alerta-costo')).toHaveCount(2)

  // «Volver a la lista» las pierde: al entrar de nuevo a la compra, no están.
  await page.getByTestId('pestanas-compras-compras').click()
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
  await page.getByTestId('compra-fila').filter({ hasText: 'Distribuidora Boleta Guardar E2E' }).first().click()
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
  await expect(page.getByTestId('alertas-costo')).toHaveCount(0)
  await expect(page.getByTestId('compra-guardada-aviso')).toHaveCount(0)
})


// --- CP-60 (tanda 5): una oferta por API que cumple el piso con el costo de hoy y deja de cumplirlo con el de la compra ---
function diaBA(offsetDias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offsetDias * 86_400_000))
}
function instanteBA(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}
/** «2 a $2.500» de un producto de costo $1.000 (piso 15 % sobre el costo: $2.300). Con costo $1.150,50 el piso pasa de $2.500. */
async function ofertaDosPor(page: Page, titulo: string, productoId: number): Promise<number> {
  const r = await page.request.post('/api/ofertas', {
    headers: { Origin: ORIGEN },
    data: {
      titulo,
      tipo: 'CANTIDAD',
      cantidad_minima: 2,
      precio_centavos: 250_000,
      vigencia_desde: instanteBA(-1, false),
      vigencia_hasta: instanteBA(30, true),
      items: [{ producto_id: productoId, cantidad_milesimas: 1000, rol: 'ITEM' }],
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number } }).oferta.id
}
async function terminarOferta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, { headers: { Origin: ORIGEN }, data: {} })
}
async function cantidadBajoPiso(page: Page): Promise<number> {
  const r = await page.request.get('/api/ofertas/alertas')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { alertas: unknown[] }).alertas.length
}
function textoBajoPiso(n: number): string {
  return n === 1 ? 'queda bajo tu margen mínimo.' : `${n} ofertas quedan bajo tu margen mínimo.`
}

// 11b. CP-60, RN-25: la compra sube el costo de los fideos y una oferta que cumplía el piso queda bajo el piso (aviso «está»).
test('CP-60, RN-25: tras guardar la boleta se avisa que una oferta está bajo el piso, con «Ver ofertas»', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Boleta Piso E2E')
  const propios = await propiosDeBoleta(page, 3)
  const titulo = `2 Fideos a $2.500 Boleta Piso ${Date.now()}`
  const oferta = await ofertaDosPor(page, titulo, propios.fideos.id)
  try {
    await leerRealConPropios(page, propios, 'Distribuidora Boleta Piso E2E')
    await tildarFila(page, 'FIDEOS')
    await guardarBoleta(page).click()
    await expect(page).toHaveURL(/#\/compras\/\d+$/)
    const aviso = page.getByTestId('aviso-ofertas-bajo-piso')
    await expect(aviso).toBeVisible()
    await expect(aviso).toHaveAttribute('data-tono', 'aviso')
    await expect(aviso).toContainText(textoBajoPiso(await cantidadBajoPiso(page)))
    await expect(aviso.getByTestId('aviso-ofertas-ver')).toHaveText(/Ver (la oferta|ofertas)/)
    await expect(aviso.getByTestId('aviso-ofertas-ver')).toHaveAttribute('href', '#/ofertas')
    await captura(page, 'BoletaGuardadaConAviso')
    await aviso.getByTestId('aviso-ofertas-ver').click()
    await expect(page).toHaveURL(/#\/ofertas$/)
    await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
  } finally {
    await terminarOferta(page, oferta)
  }
})

// CP-60: si falla el pedido de alertas, el aviso no se muestra y la compra guardada se ve igual.
test('CP-60: si falla el pedido de alertas de ofertas, no hay aviso y el detalle sigue igual', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Boleta PisoFalla E2E')
  const propios = await propiosDeBoleta(page, 4)
  await page.route('**/api/ofertas/alertas', (r) => r.fulfill({ status: 500, json: { error: 'x' } }))
  await leerRealConPropios(page, propios, 'Distribuidora Boleta PisoFalla E2E')
  await guardarBoleta(page).click()
  await expect(page.getByTestId('compra-guardada-aviso')).toBeVisible()
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
  await expect(page.getByTestId('aviso-ofertas-bajo-piso')).toHaveCount(0)
})

// 12. BoletaGuardadaSinAlertas.
test('HU-12: una compra sin alertas no muestra «Alertas de costo» y el pesable lleva «kg»', async ({ page }) => {
  await abrirEmparejada(page)
  await crearProveedor(page, 'Distribuidora Boleta SinAlertas E2E')
  const propios = await propiosDeBoleta(page, 2)
  await leerRealConPropios(page, propios, 'Distribuidora Boleta SinAlertas E2E')
  // Solo el jamón (dudosa por confianza): mismo costo, margen sano, sin alerta.
  await fila(page, 'Yerba').getByTestId('boleta-quitar').click()
  await tildarFila(page, 'Jamón')
  await expect(page.getByTestId('boleta-tildadas')).toHaveText('Faltan revisar 2')
  await guardarBoleta(page).click()

  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await expect(page.getByTestId('compra-guardada-aviso')).toBeVisible()
  await expect(page.getByTestId('alertas-costo')).toHaveCount(0)
  await expect(page.getByTestId('alertas-no-disponibles')).toHaveCount(0)
  await expect(page.getByTestId('compra-detalle-linea')).toContainText('kg')
  await captura(page, 'BoletaGuardadaSinAlertas')
})

// 13. BoletaYaCargada y BoletaRepetida: la misma foto otra vez (lecturas reales 4 y 5).
test('RF-72: la misma foto avisa «ya se cargó», el 409 abre «Foto repetida» y «Guardar igual» manda la aceptación con la misma clave', async ({ page }) => {
  await abrirEmparejada(page)
  const prov = await crearProveedor(page, 'Distribuidora Boleta Repetida E2E')
  const propios = await propiosDeBoleta(page, 3)
  const foto = fotoNueva()
  await leerRealConPropios(page, propios, 'Distribuidora Boleta Repetida E2E', foto)
  await tildarFila(page, 'Jamón')
  await guardarBoleta(page).click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  expect(await comprasDe(page, prov)).toHaveLength(1)
  const compraId = Number(page.url().split('/').pop())

  // La misma foto otra vez (la excepción a «un PNG por prueba»).
  await page.unroute('**/api/compras/boleta/leer*')
  await leerRealConPropios(page, propios, 'Distribuidora Boleta Repetida E2E', foto)
  await expect(page.getByTestId('boleta-ya-cargada')).toContainText('Esta foto ya se cargó como compra.')
  await expect(page.getByTestId('boleta-ver-compra')).toHaveAttribute('href', `#/compras/${compraId}`)
  await tildarFila(page, 'Jamón')

  const pedidos: Array<Record<string, unknown>> = []
  page.on('request', (r) => {
    if (esConfirmar(r)) pedidos.push(r.postDataJSON() as Record<string, unknown>)
  })
  await guardarBoleta(page).click()
  const modal = page.getByRole('dialog', { name: 'Foto repetida' })
  await expect(modal).toContainText('Esa misma foto ya se cargó como compra. Confirmá si es otra compra.')
  await expect(modal.getByRole('button', { name: 'Volver', exact: true })).toBeFocused()
  await captura(page, 'BoletaRepetida')
  expect(pedidos).toHaveLength(1)
  expect(pedidos[0].aceptar_boleta_repetida).toBe(false)

  // «Volver» no manda nada y la revisión sigue.
  await modal.getByRole('button', { name: 'Volver', exact: true }).click()
  await expect(modal).toHaveCount(0)
  await page.waitForTimeout(150)
  expect(pedidos).toHaveLength(1)
  await expect(page.getByTestId('compra-de-boleta')).toBeVisible()
  expect(await comprasDe(page, prov)).toHaveLength(1)

  // «Guardar igual»: misma clave, con aceptar_boleta_repetida.
  await guardarBoleta(page).click()
  await modal.getByRole('button', { name: 'Guardar igual' }).click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  expect(pedidos).toHaveLength(3)
  expect(pedidos[2].aceptar_boleta_repetida).toBe(true)
  expect(pedidos[2].clave_solicitud).toBe(pedidos[0].clave_solicitud)
  expect(pedidos[2].boleta_token).toBe(pedidos[0].boleta_token)
  expect(await comprasDe(page, prov)).toHaveLength(2)
})

// 14. Doble envío (lectura real 6).
test('RF-72: un doble clic en «Guardar compra» manda un solo pedido y deja una sola compra', async ({ page }) => {
  await abrirEmparejada(page)
  const prov = await crearProveedor(page, 'Distribuidora Boleta Doble E2E')
  const propios = await propiosDeBoleta(page, 4)
  await leerRealConPropios(page, propios, 'Distribuidora Boleta Doble E2E')
  await tildarFila(page, 'Jamón')
  let pedidos = 0
  page.on('request', (r) => {
    if (esConfirmar(r)) pedidos++
  })
  await guardarBoleta(page).dblclick()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await page.waitForTimeout(200)
  expect(pedidos).toBe(1)
  expect(await comprasDe(page, prov)).toHaveLength(1)
})

// 15. Reintento tras perder la respuesta (lectura real 7): misma clave y alertas desde las revisiones del store (AdD 2).
test('RF-72, AdD 2: si la respuesta se pierde, el reintento usa la misma clave y se ve la tarjeta de los fideos', async ({ page }) => {
  await abrirEmparejada(page)
  const prov = await crearProveedor(page, 'Distribuidora Boleta Reintento E2E')
  const propios = await propiosDeBoleta(page, 5)
  await leerRealConPropios(page, propios, 'Distribuidora Boleta Reintento E2E')
  await tildarFila(page, 'FIDEOS')

  const claves: string[] = []
  let perdida = false
  await page.route('**/api/compras/boleta/confirmar', async (route) => {
    claves.push((route.request().postDataJSON() as { clave_solicitud: string }).clave_solicitud)
    if (perdida) return route.fallback()
    perdida = true
    await route.fetch() // el backend la guarda
    await route.abort() // y la respuesta no llega
  })
  await guardarBoleta(page).click()
  await expect(page.getByTestId('boleta-aviso-guardar')).toContainText('Sin conexión con el sistema.')
  await expect(page.getByTestId('compra-de-boleta')).toBeVisible()
  await expect(guardarBoleta(page)).toBeEnabled()
  expect(await comprasDe(page, prov)).toHaveLength(1)

  await guardarBoleta(page).click()
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  expect(claves).toHaveLength(2)
  expect(claves[1]).toBe(claves[0])
  expect(await comprasDe(page, prov)).toHaveLength(1)
  // El 200 de repetición no trae alertas: las tarjetas salen de las revisiones del store.
  const fideos = page.getByTestId('alerta-costo').filter({ hasText: 'Fideos' })
  await expect(fideos.getByTestId('alerta-detalle')).toContainText('→ $1.150,50')
  await expect(page.getByTestId('alertas-no-disponibles')).toHaveCount(0)
})

// 16. BoletaVencida y BoletaErrorYaCargada (sin lectura real: route.fulfill).
test('RF-72: una boleta vencida avisa con «Leer de nuevo» y deja «Guardar» deshabilitado', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO())
  await pasar(page)
  await page.route('**/api/compras/boleta/confirmar', (route) =>
    route.fulfill(errorJSON(410, 'boleta_vencida', 'Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.')),
  )
  await guardarBoleta(page).click()
  const aviso = page.getByTestId('boleta-aviso-guardar')
  await expect(aviso).toContainText('Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.')
  await expect(aviso).toHaveAttribute('data-tono', 'error')
  await expect(guardarBoleta(page)).toBeDisabled()
  await captura(page, 'BoletaVencida')
  await page.getByTestId('boleta-leer-de-nuevo').click()
  await expect(page.getByTestId('boleta-sin-foto')).toBeVisible()
  await page.getByTestId('boleta-foto-input').setInputFiles(fotoNueva())
  await expect(page.getByLabel('Proveedor', { exact: true })).toBeVisible()
})

test('RF-72: una boleta que ya se cargó avisa con «Ir a Compras» y deja «Guardar» deshabilitado', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO())
  await pasar(page)
  await page.route('**/api/compras/boleta/confirmar', (route) => route.fulfill(errorJSON(409, 'boleta_ya_cargada', 'Esa boleta ya se cargó como compra.')))
  await guardarBoleta(page).click()
  const aviso = page.getByTestId('boleta-aviso-guardar')
  await expect(aviso).toContainText('Esa boleta ya se cargó como compra.')
  await expect(aviso).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('boleta-ir-a-compras')).toHaveAttribute('href', '#/compras')
  await expect(guardarBoleta(page)).toBeDisabled()
  await captura(page, 'BoletaErrorYaCargada')
})

// 17. BoletaGuardadaAvisoFoto (sin lectura real: la compra y su respuesta se arman acá).
test('RF-72: si la foto no se pudo archivar, se ve el aviso ámbar en lugar del de éxito (y «Subió 15%» de HU-20)', async ({ page }) => {
  await abrirEmparejada(page)
  await leerConRoute(page, LECTURA_DIBUJO())
  await pasar(page)
  await tildarFila(page, 'ACEITE')
  const AVISO = 'La compra quedó guardada, pero la foto no se pudo archivar.'
  let compra: Record<string, unknown> | null = null
  await page.route('**/api/compras/boleta/confirmar', (route) => {
    const p = route.request().postDataJSON() as { proveedor_id: number; fecha: string; lineas: Array<Record<string, number | string>> }
    const nombres: Record<number, string> = { [11 + DESPLAZAMIENTO_IDS]: 'Yerba Mate Playadito 1 kg', [12 + DESPLAZAMIENTO_IDS]: 'Coca-Cola 2,25 L', [13 + DESPLAZAMIENTO_IDS]: 'Aceite Natura 1,5 L' }
    const items = p.lineas.map((l) => {
      const pack = l.modo === 'PACK'
      const u = pack ? (l.unidades_por_pack as number) : 1
      return {
        producto_id: l.producto_id,
        descripcion: nombres[l.producto_id as number],
        cantidad_milesimas: pack ? (l.packs as number) * u * 1000 : l.cantidad_milesimas,
        unidades_por_pack: u,
        costo_unitario_centavos: pack ? Math.round((l.costo_pack_centavos as number) / u) : l.costo_unitario_centavos,
      }
    })
    const aceite = (LECTURA_FIJA.lineas as Array<{ revision: unknown }>)[2].revision
    compra = { id: 9001, proveedor_id: p.proveedor_id, fecha: p.fecha, numero_comprobante: null, total_centavos: 8_970_000, items, origen: 'BOLETA_IA', alertas_costo: [aceite], aviso_foto: AVISO }
    return route.fulfill({ status: 201, json: compra })
  })
  await page.route('**/api/compras/9001', (route) => (compra === null ? route.fallback() : route.fulfill({ json: compra })))
  await guardarBoleta(page).click()
  await expect(page).toHaveURL(/#\/compras\/9001$/)
  await expect(page.getByTestId('aviso-foto')).toContainText(AVISO)
  await expect(page.getByTestId('aviso-foto')).toHaveAttribute('data-tono', 'aviso')
  await expect(page.getByTestId('compra-guardada-aviso')).toHaveCount(0)
  await expect(page.getByTestId('alerta-costo').getByTestId('alerta-detalle')).toContainText('→')
  await expect(page.getByTestId('leer-otra-boleta')).toBeVisible()
  await captura(page, 'BoletaGuardadaAvisoFoto')
})
