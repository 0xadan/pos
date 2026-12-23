// T-PC5-02 tanda B (Publicar una oferta, RF-57, RF-73). HU-11 «Publicar una oferta desde la PC» y HU-22 «Oferta en formato
// Estado» @PC-5; RN-21 (el Cajero no ve Ofertas). Dibujos Almacén: Publicar, PublicarEstado, PublicarCopiado, PublicarCombo,
// PublicarFinalizada, PublicarBorrador, PublicarSinPortapapeles, PublicarSinInternet, PublicarNoCarga. Plan:
// docs/tareas/T-PC5-02/02-plan.md «Tanda B». Las ofertas y las fotos se arman por API con el Dueño; ningún pedido sale a
// internet (WhatsApp Web se atiende con un stub). Los productos llevan el sufijo SUF para no chocar con otras specs.
import { deflateSync, crc32 } from 'node:zlib'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, contarTonosError, escanearConLector, esperarConectada, esperarLetra, irAGestion, tituloCaja, tonosError } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

function diaBA(offsetDias: number): string {
  const f = new Date(Date.now() + offsetDias * 86_400_000)
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(f)
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}

/** PNG rojo de 8×8 (RGBA), armado a mano para no depender de archivos. */
function pngRojo(): Buffer {
  const trozo = (tipo: string, datos: Buffer): Buffer => {
    const cuerpo = Buffer.concat([Buffer.from(tipo, 'latin1'), datos])
    const largo = Buffer.alloc(4)
    largo.writeUInt32BE(datos.length)
    const sello = Buffer.alloc(4)
    sello.writeUInt32BE(crc32(cuerpo))
    return Buffer.concat([largo, cuerpo, sello])
  }
  const cab = Buffer.alloc(13)
  cab.writeUInt32BE(8, 0)
  cab.writeUInt32BE(8, 4)
  cab[8] = 8
  cab[9] = 6
  const fila = Buffer.concat([Buffer.from([0]), Buffer.from(Array.from({ length: 8 }, () => [200, 30, 30, 255]).flat())])
  const crudo = Buffer.concat(Array.from({ length: 8 }, () => fila))
  return Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), trozo('IHDR', cab), trozo('IDAT', deflateSync(crudo)), trozo('IEND', Buffer.alloc(0))])
}

interface Prod {
  id: number
  nombre: string
}
async function producto(page: Page, nombre: string, precio: number, costo: number, conFoto: boolean): Promise<Prod> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General')
  if (!cat) throw new Error('falta la categoría General')
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({ referencia: null, nombre: nom, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: costo, precio_venta_centavos: precio, precio_kg_centavos: null, margen_estimado_pb: null }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { id: number }).id
  if (conFoto) {
    const f = await page.request.post(`/api/productos/${id}/foto`, { headers: { Origin: ORIGEN, 'Content-Type': 'image/png' }, data: pngRojo() })
    expect(f.status(), await f.text()).toBe(200)
  }
  return { id, nombre: nom }
}
async function crearOferta(page: Page, cuerpo: Record<string, unknown>): Promise<{ id: number; titulo: string }> {
  const r = await page.request.post('/api/ofertas', con({ vigencia_desde: instante(-1, false), vigencia_hasta: instante(5, true), ...cuerpo }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number; titulo: string } }).oferta
}
async function terminar(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
}
async function yogures(page: Page, etiqueta: string): Promise<{ id: number; titulo: string; yogur: Prod }> {
  const yogur = await producto(page, `Tregar Yogur ${etiqueta}`, 190_000, 110_000, true)
  const titulo = `2 Yogures ${etiqueta} ${SUF}`
  const o = await crearOferta(page, { titulo, tipo: 'CANTIDAD', cantidad_minima: 2, precio_centavos: 350_000, items: [{ producto_id: yogur.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
  return { ...o, yogur }
}

async function irALista(page: Page): Promise<void> {
  await irAGestion(page, 'Ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}
function filaDe(page: Page, titulo: string) {
  return page.locator('[data-testid="oferta-fila"]', { hasText: titulo })
}
async function abrirModal(page: Page, titulo: string): Promise<void> {
  // «Publicar» sale del panel «ofertas elegidas» (con la lista tal como estaba: puede estar vieja).
  if (await page.getByTestId('elegidas-quitar').isVisible()) await page.getByTestId('elegidas-quitar').click()
  await filaDe(page, titulo).getByTestId('oferta-casilla').check()
  await page.getByTestId('elegidas-publicar').click()
  await expect(page.getByTestId('publicar-pagina')).toBeVisible()
}
// Lienzo 00f4: «Publicar» ya no es un modal: es la pestaña WhatsApp de «Difundir ofertas». «Cerrar» = volver a la lista de Ofertas.
async function volverALista(page: Page): Promise<void> {
  await page.goto('/#/ofertas')
  await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
}
async function esperarLienzo(page: Page): Promise<void> {
  await expect(page.getByTestId('publicar-canvas')).toBeVisible()
  await expect(page.getByTestId('publicar-copiar-imagen')).toBeEnabled()
}
async function captura(nombre: string, page: Page): Promise<void> {
  await test.info().attach(nombre, { body: await page.screenshot(), contentType: 'image/png' })
}
/** Registra qué tipos se escriben en el portapapeles y, con `__rechazarImagen`, hace fallar la imagen. */
async function espiarPortapapeles(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __clip: string[]; __rechazarImagen: boolean }
    w.__clip = []
    w.__rechazarImagen = false
    const proto = Clipboard.prototype
    const escribir = proto.write
    const texto = proto.writeText
    proto.write = async function (this: Clipboard, items: ClipboardItems) {
      if (w.__rechazarImagen) throw new DOMException('no', 'NotAllowedError')
      w.__clip.push(...items.map((i) => i.types[0]))
      return escribir.call(this, items)
    }
    proto.writeText = async function (this: Clipboard, t: string) {
      w.__clip.push('text/plain')
      return texto.call(this, t)
    }
  })
}
async function dimensionesDelPortapapeles(page: Page): Promise<{ ancho: number; alto: number }> {
  return page.evaluate(async () => {
    const items = await navigator.clipboard.read()
    const blob = await items[0].getType('image/png')
    const bmp = await createImageBitmap(blob)
    return { ancho: bmp.width, alto: bmp.height }
  })
}

test.beforeEach(async ({ context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await context.route('https://web.whatsapp.com/**', (r) => r.fulfill({ status: 200, contentType: 'text/html', body: '<title>stub</title>' }))
})

// HU-11 @PC-5 «Publicar una oferta desde la PC» (RF-57, RF-73; dibujos Publicar y PublicarCopiado).
test('publicar: HU-11 copia imagen y texto, abre WhatsApp Web y marca la oferta como publicada', async ({ page, context }) => {
  await espiarPortapapeles(page)
  await abrirEmparejada(page)
  const o = await yogures(page, 'Posteo')
  try {
    await irALista(page)
    await abrirModal(page, o.titulo)
    await esperarLienzo(page)
    await expect(page.getByTestId('publicar-canvas')).toHaveJSProperty('width', 1080)
    await expect(page.getByTestId('publicar-canvas')).toHaveJSProperty('height', 1350)
    await expect(page.getByTestId('publicar-texto')).toHaveValue(new RegExp(`^¡Oferta! ${o.titulo}\\nVálido`))
    await captura('Publicar', page)

    await page.getByTestId('publicar-copiar-imagen').click()
    await expect(page.getByTestId('publicar-copiar-imagen')).toHaveText('✓ Imagen copiada')
    expect(await dimensionesDelPortapapeles(page)).toEqual({ ancho: 1080, alto: 1350 })

    const pedido = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith(`/api/ofertas/${o.id}/publicada`)).catch(() => null)
    await page.getByTestId('publicar-copiar-texto').click()
    await expect(page.getByTestId('publicar-copiar-texto')).toHaveText('✓ Texto copiado')
    const texto = await page.getByTestId('publicar-texto').inputValue()
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(texto)

    const [wa] = await Promise.all([context.waitForEvent('page'), page.getByTestId('publicar-whatsapp').click()])
    await expect(wa).toHaveURL(/^https:\/\/web\.whatsapp\.com\//)
    expect(await pedido).not.toBeNull()
    await expect(page.getByTestId('publicar-publicada')).toContainText(/^✓ Publicada el \d{2}\/\d{2} \d{2}:\d{2}$/)
    expect(await page.evaluate(() => (window as unknown as { __clip: string[] }).__clip)).toEqual(['image/png', 'text/plain'])
    await captura('PublicarCopiado', page)

    const g = await page.request.get(`/api/ofertas/${o.id}/publicacion`)
    expect(((await g.json()) as { publicada_en: string | null }).publicada_en).not.toBeNull()
  } finally {
    await terminar(page, o.id)
  }
})

// HU-22 @PC-5 «Oferta en formato Estado» (dibujo PublicarEstado).
test('publicar: HU-22 formato Estado dibuja 1080×1920, pide la foto y la copia con esa medida', async ({ page }) => {
  await espiarPortapapeles(page)
  await abrirEmparejada(page)
  // La caja ya baja las fotos de los productos nuevos antes de abrir el modal (y el navegador las reutiliza): se mira todo el recorrido.
  const fotos: string[] = []
  page.on('request', (r) => {
    if (/^\/api\/productos\/\d+\/foto$/.test(new URL(r.url()).pathname)) fotos.push(r.url())
  })
  const o = await yogures(page, 'Estado')
  try {
    await irALista(page)
    await abrirModal(page, o.titulo)
    await esperarLienzo(page)
    await page.getByTestId('publicar-formato-estado').click()
    await expect(page.getByTestId('publicar-canvas')).toHaveJSProperty('height', 1920)
    await expect(page.getByTestId('publicar-canvas')).toHaveJSProperty('width', 1080)
    await expect.poll(() => fotos.length).toBeGreaterThan(0)
    await page.getByTestId('publicar-copiar-imagen').click()
    await expect(page.getByTestId('publicar-copiar-imagen')).toHaveText('✓ Imagen copiada')
    expect(await dimensionesDelPortapapeles(page)).toEqual({ ancho: 1080, alto: 1920 })
    await captura('PublicarEstado', page)
  } finally {
    await terminar(page, o.id)
  }
})

// Combo de dos productos, uno sin foto (dibujo PublicarCombo).
test('publicar: un combo de 2 productos elige «Combo», deshabilita «Oferta única» y dibuja las otras plantillas', async ({ page }) => {
  await abrirEmparejada(page)
  const a = await producto(page, 'Yerba Combo', 300_000, 200_000, true)
  const b = await producto(page, 'Azúcar Combo', 150_000, 100_000, false)
  const titulo = `Combo mate ${SUF}`
  const o = await crearOferta(page, {
    titulo,
    tipo: 'COMBO',
    precio_centavos: 400_000,
    items: [
      { producto_id: a.id, cantidad_milesimas: 1000, rol: 'ITEM' },
      { producto_id: b.id, cantidad_milesimas: 1000, rol: 'ITEM' },
    ],
  })
  try {
    await irALista(page)
    await abrirModal(page, titulo)
    await esperarLienzo(page)
    await expect(page.getByTestId('publicar-plantilla-combo')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.getByTestId('publicar-plantilla-unica')).toBeDisabled()
    await captura('PublicarCombo', page)
    for (const id of ['grilla', 'finde', 'combo']) {
      await page.getByTestId(`publicar-plantilla-${id}`).click()
      await expect(page.getByTestId('publicar-canvas')).toBeVisible()
      await expect(page.getByTestId('publicar-copiar-imagen')).toBeEnabled()
      await expect(page.getByTestId('publicar-aviso')).toHaveCount(0)
    }
  } finally {
    await terminar(page, o.id)
  }
})

// Avisos del modal (dibujos PublicarFinalizada, PublicarBorrador, PublicarSinPortapapeles, PublicarSinInternet, PublicarNoCarga).
test('publicar: avisos de oferta terminada, no vigente, sin portapapeles, sin internet y sin carga', async ({ page }) => {
  await espiarPortapapeles(page)
  await abrirEmparejada(page)
  const o1 = await yogures(page, 'Aviso1')
  const o2 = await yogures(page, 'Aviso2')
  try {
    await irALista(page)
    // Terminada antes de abrir: la lista quedó vieja.
    await terminar(page, o1.id)
    await abrirModal(page, o1.titulo)
    await expect(page.getByTestId('publicar-aviso')).toContainText('Esta oferta ya terminó.')
    await esperarLienzo(page)
    await page.getByTestId('publicar-copiar-imagen').click()
    await expect(page.getByTestId('publicar-copiar-imagen')).toHaveText('✓ Imagen copiada')
    await page.getByTestId('publicar-copiar-texto').click()
    await expect(page.getByTestId('publicar-copiar-texto')).toHaveText('✓ Texto copiado')
    await expect(page.getByTestId('publicar-publicada')).toHaveCount(0)
    await captura('PublicarFinalizada', page)
    await volverALista(page)

    // Terminada con el modal abierto: el POST da 409 y sale el mismo aviso.
    await abrirModal(page, o2.titulo)
    await esperarLienzo(page)
    await expect(page.getByTestId('publicar-aviso')).toHaveCount(0)
    await terminar(page, o2.id)
    await page.getByTestId('publicar-copiar-texto').click()
    await expect(page.getByTestId('publicar-aviso')).toContainText('Esta oferta ya terminó.')
    await expect(page.getByTestId('publicar-publicada')).toHaveCount(0)
    await volverALista(page)

    // No vigente (la respuesta dice vigente: false).
    const o3 = await yogures(page, 'Aviso3')
    try {
      await page.reload()
      await expect(page.getByRole('heading', { name: 'Ofertas', level: 1 })).toBeVisible()
      await page.route(`**/api/ofertas/${o3.id}/publicacion`, async (r) => {
        const j = (await (await r.fetch()).json()) as Record<string, unknown>
        await r.fulfill({ json: { ...j, vigente: false } })
      })
      await abrirModal(page, o3.titulo)
      await expect(page.getByTestId('publicar-aviso')).toContainText('Esta oferta no está vigente.')
      await captura('PublicarBorrador', page)
      await page.unroute(`**/api/ofertas/${o3.id}/publicacion`)
      await volverALista(page)

      // El portapapeles rechaza la imagen: aviso y ningún POST.
      let posts = 0
      await page.route(`**/api/ofertas/${o3.id}/publicada`, (r) => {
        posts += 1
        return r.fallback()
      })
      await abrirModal(page, o3.titulo)
      await esperarLienzo(page)
      await page.evaluate(() => ((window as unknown as { __rechazarImagen: boolean }).__rechazarImagen = true))
      await page.getByTestId('publicar-copiar-imagen').click()
      await expect(page.getByTestId('publicar-aviso')).toContainText('No se pudo copiar la imagen.')
      expect(posts).toBe(0)
      await captura('PublicarSinPortapapeles', page)
      await page.evaluate(() => ((window as unknown as { __rechazarImagen: boolean }).__rechazarImagen = false))
      await volverALista(page)
      await abrirModal(page, o3.titulo)
      await esperarLienzo(page)

      // Sin internet (el aviso de error de copia manda hasta que se cierra el modal): aviso, botón deshabilitado y copiar sigue andando.
      await page.evaluate(() => {
        Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => false })
        window.dispatchEvent(new Event('offline'))
      })
      await expect(page.getByTestId('publicar-aviso')).toContainText('WhatsApp Web no abre sin internet.')
      await expect(page.getByTestId('publicar-whatsapp')).toHaveAttribute('aria-disabled', 'true')
      await page.getByTestId('publicar-copiar-imagen').click()
      await expect(page.getByTestId('publicar-copiar-imagen')).toHaveText('✓ Imagen copiada')
      await captura('PublicarSinInternet', page)
      await page.evaluate(() => {
        Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true })
        window.dispatchEvent(new Event('online'))
      })
      await volverALista(page)

      // Falla la carga (500): aviso con «Reintentar», que la carga.
      let fallar = true
      await page.route(`**/api/ofertas/${o3.id}/publicacion`, (r) => (fallar ? r.fulfill({ status: 500, json: { error: 'x' } }) : r.fallback()))
      await abrirModal(page, o3.titulo)
      await expect(page.getByTestId('publicar-aviso')).toContainText('No se pudo cargar la oferta.')
      await expect(page.getByTestId('publicar-copiar-imagen')).toBeDisabled()
      await captura('PublicarNoCarga', page)
      fallar = false
      await page.getByTestId('publicar-reintentar').click()
      await esperarLienzo(page)
      await expect(page.getByTestId('publicar-aviso')).toHaveCount(0)
    } finally {
      await terminar(page, o3.id)
    }
  } finally {
    await terminar(page, o1.id)
    await terminar(page, o2.id)
  }
})

// Se abre desde la cabecera de la ficha y, con el modal abierto, el lector se ignora con sonido de error (RN-15), tanto en la ficha como en la lista.
test('publicar: abre desde la ficha y el lector se ignora con error en la ficha y en la lista (RN-15)', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  const o = await yogures(page, 'Lector')
  try {
    await irALista(page)
    await abrirModal(page, o.titulo)
    await esperarLienzo(page)
    const antesLista = await tonosError(page)
    await escanearConLector(page, '7791234567890')
    expect(await tonosError(page)).toBe(antesLista + 2) // un tono de error = 2 osciladores
    await expect(page.getByTestId('publicar-pagina')).toBeVisible()
    await volverALista(page)
    await page.getByTestId('elegidas-quitar').click()

    await page.evaluate((id) => (location.hash = `#/ofertas/${id}`), o.id)
    await page.getByTestId('oferta-publicar-ficha').click()
    await page.getByTestId('pestanas-difundir-whatsapp').click()
    await expect(page.getByTestId('publicar-pagina')).toBeVisible()
    await esperarLienzo(page)
    const antesFicha = await tonosError(page)
    await escanearConLector(page, '7791234567890')
    expect(await tonosError(page)).toBe(antesFicha + 2)
    await expect(page.getByTestId('publicar-pagina')).toBeVisible()
  } finally {
    await terminar(page, o.id)
  }
})

// RN-21: el Cajero no ve Ofertas ni, por lo tanto, «Publicar».
test('publicar: RN-21 el Cajero no ve Publicar', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await yogures(page, 'Cajero')
  const nombre = `CajeroPub${SUF}${Math.floor(Math.random() * 1e4)}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario
  const operar = async (id: number, pin: string) => expect((await page.request.post('/api/operador', con({ usuario_id: id, pin }))).status()).toBe(200)
  try {
    await operar(cajero.id, PIN_CAJERO)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)
    for (const ruta of ['#/ofertas', `#/ofertas/${o.id}`]) {
      await page.goto(`/${ruta}`)
      await expect(tituloCaja(page)).toBeVisible()
      await expect(page.getByTestId('oferta-publicar')).toHaveCount(0)
      await expect(page.getByTestId('oferta-publicar-ficha')).toHaveCount(0)
      await expect(page.getByTestId('publicar-pagina')).toHaveCount(0)
    }
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    await operar(lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
    await terminar(page, o.id)
  }
})
