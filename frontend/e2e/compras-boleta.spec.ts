// «Leer boleta» (RF-72, RF-41, CU-03, HU-12; T-PC5-09, tanda 1: entrada, subir, leer y errores). @PC-5.
// Backend real con POS_LLM=falso. Nunca Gemini real.
//
// Reglas de la spec:
//   - La clave de la IA es un literal falso: se carga en beforeAll (PUT /api/ia/clave con PIN) y se borra en afterAll
//     (POST /api/ia/clave/borrar), para que no quede clave para otras specs.
//   - Tope diario de lecturas: el de siempre (30). Esta spec hace como máximo 10 lecturas reales; en la tanda 1 hace 1
//     (la de «lectura real 1», más abajo). Todo lo demás va con page.route + route.fulfill, sin route.fetch.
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
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'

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
  expect(r.status(), await r.text()).toBe(201)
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

// Lectura real 1 (de 10): el Blob crudo llega al backend real (POS_LLM=falso) y la pantalla lo recibe.
test('RF-72: lectura real con el backend (POS_LLM=falso) manda la foto cruda y recibe la lectura', async ({ page }) => {
  await abrirEmparejada(page)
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
  // Provisorio de la tanda 1: la revisión llega en la tanda 2.
  await expect(page.getByTestId('boleta-leida')).toContainText('Boleta leída')
})
