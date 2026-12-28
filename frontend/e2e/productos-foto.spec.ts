// T-PC5-04, plan de pantalla (tanda 1), RF-56: la tarjeta «Foto» de la ficha del producto, de punta a punta con el
// backend real (POS_LLM=falso, el «quitar fondo» del falso deja transparente el borde de 1 px). Las specs comparten
// el backend: el producto es propio (nombre al azar, se da de baja al final), la clave de IA se carga por API con el
// PIN y se borra al final, y el Cajero tiene nombre al azar y se da de baja. Los errores 503, 429 y 403 se simulan con
// page.route (un solo pedido): nunca se llama a Gemini. Con CAPTURAS_DIR=<carpeta> guarda las capturas 1366×768 de
// cada estado con el nombre del dibujo Almacén (../pos-rediseno/almacen/project/ProductoFoto*.dc.html).
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'
import { bajarCajeros } from './ayudas'
import { pngJamon, webpFalso } from './fotos-prueba'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const CARPETA = process.env.CAPTURAS_DIR ?? ''
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const err = (codigo: string, mensaje: string) => ({ error: { codigo, mensaje } })
const NOMBRE = `Jamón e2e ${Math.random().toString(36).slice(2, 8)}`
let productoId = 0
let cajeroId = 0

async function cap(page: Page, nombre: string): Promise<void> {
  if (CARPETA === '') return
  await page.mouse.move(0, 0)
  await page.evaluate(async () => document.fonts.ready)
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

async function entrar(page: Page, antes?: () => Promise<void>): Promise<void> {
  await abrirEmparejada(page)
  await antes?.()
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByTestId('foto-producto')).toBeVisible()
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
}

async function ponerClave(page: Page): Promise<void> {
  const r = await page.request.put('/api/ia/clave', con({ clave: 'clave-e2e-falsa', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(204)
}

async function subirPorApi(page: Page): Promise<void> {
  const r = await page.request.post(`/api/productos/${productoId}/foto`, { headers: { Origin: ORIGEN, 'Content-Type': 'image/png' }, data: pngJamon(320, 240) })
  expect(r.status(), await r.text()).toBe(200)
}

async function quitarFotoPorApi(page: Page): Promise<void> {
  const r = await page.request.delete(`/api/productos/${productoId}/foto`, { headers: { Origin: ORIGEN } })
  expect(r.status()).toBe(204)
}

const aviso = (page: Page) => page.getByTestId('foto-aviso')
const miniatura = (page: Page) => page.getByTestId('foto-miniatura')
const archivo = (page: Page, buffer: Buffer, name: string, mimeType: string) => ({ name, mimeType, buffer })

test('crear el producto de la spec', async ({ page }) => {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 120_000 })
  expect(productoId).toBeGreaterThan(0)
})

// Guardado parcial (lámina P-Guardado-parcial): se dice una sola vez qué quedó y qué no; no además «✓ Guardado».
test('productos-foto: si la foto del alta no se guarda, avisa el guardado parcial y no «✓ Guardado»', async ({ page }) => {
  await abrirEmparejada(page)
  await page.route('**/api/productos/*/foto', (r) =>
    r.request().method() === 'POST' ? r.fulfill({ status: 500, json: err('interno', 'No se pudo guardar la foto.') }) : r.fallback(),
  )
  await page.goto('/#/productos/nuevo')
  const nombre = `${NOMBRE} parcial`
  await page.getByLabel('Nombre', { exact: true }).fill(nombre)
  await page.getByLabel('Categoría', { exact: true }).selectOption({ label: 'General' })
  await page.getByLabel('Precio de venta', { exact: true }).fill('800')
  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, pngJamon(), 'jamon.png', 'image/png'))
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()
  await expect(page.getByText('pero no la foto')).toBeVisible()
  await expect(page.getByText('Probá subir la foto de nuevo.')).toBeVisible()
  await expect(page.getByTestId('producto-guardado')).toHaveCount(0)
})

// RF-56: sin foto solo se ven «Subir foto» y «Sacar con la webcam»; subir un PNG la muestra.
test('productos-foto: sin foto, subir un PNG por archivo', async ({ page }) => {
  await entrar(page)
  const tarjeta = page.getByTestId('foto-producto')
  await expect(page.getByTestId('foto-vacia')).toContainText('Sin foto')
  await expect(page.getByTestId('foto-subir')).toBeEnabled()
  await expect(page.getByTestId('foto-webcam')).toBeEnabled()
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveCount(0)
  await expect(page.getByTestId('foto-quitar')).toHaveCount(0)
  await expect(page.getByTestId('foto-archivo')).toHaveAttribute('accept', '.jpg,.png')
  await cap(page, 'ProductoFotoVacia')

  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, pngJamon(), 'jamon.png', 'image/png'))
  await expect(miniatura(page)).toBeVisible()
  await expect(miniatura(page)).toHaveAttribute('src', new RegExp(`^/api/productos/${productoId}/foto\\?v=[0-9a-f]+$`))
  await expect.poll(() => miniatura(page).evaluate((i: HTMLImageElement) => i.naturalWidth)).toBe(640)
  await expect(page.getByTestId('foto-vacia')).toHaveCount(0)
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveText('Quitar fondo')
  await expect(page.getByTestId('foto-quitar')).toHaveText('Quitar la foto')
  // T-DIS-23: el aviso ya no es un texto fijo; es la ayuda (title) del botón «Quitar fondo».
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveAttribute('title', 'Quitar fondo manda la foto a Google.')
  for (const t of ['foto-cambiar', 'foto-quitar-fondo', 'foto-quitar']) await expect(tarjeta.getByTestId(t)).toBeEnabled()
  await expect(aviso(page)).toHaveCount(0)
  await cap(page, 'ProductoFoto')

  const api = (await (await page.request.get(`/api/productos/${productoId}`)).json()) as { foto_url: string | null }
  expect(api.foto_url).toMatch(new RegExp(`^/api/productos/${productoId}/foto\\?v=`))
})

// RF-56: «Quitar fondo» (con la clave cargada): espera azul con los cuatro botones apagados, antes/después y «✓ Sin fondo».
test('productos-foto: quitar fondo, antes y después, y «✓ Sin fondo»', async ({ page }) => {
  await entrar(page)
  await ponerClave(page)
  const urlAntes = await miniatura(page).getAttribute('src')
  await page.route('**/api/productos/*/foto/quitar-fondo', async (r) => {
    await new Promise((f) => setTimeout(f, 1500))
    await r.fallback()
  })
  await page.getByTestId('foto-quitar-fondo').click()
  const espera = page.getByTestId('foto-esperando')
  await expect(espera).toContainText('Quitando el fondo…')
  await expect(espera).toContainText('Puede tardar 45 segundos.')
  for (const t of ['foto-cambiar', 'foto-quitar-fondo', 'foto-quitar']) await expect(page.getByTestId(t)).toBeDisabled()
  await cap(page, 'ProductoFotoQuitandoFondo')

  const modal = page.getByTestId('modal-antes-despues')
  await expect(modal).toBeVisible()
  await expect(modal.getByRole('heading', { name: 'Fondo quitado' })).toBeVisible()
  await expect(page.getByTestId('foto-antes')).toHaveAttribute('src', /^data:image\/png;base64,/)
  await expect(page.getByTestId('foto-despues')).toHaveAttribute('src', new RegExp(`^/api/productos/${productoId}/foto\\?v=`))
  await expect.poll(() => page.getByTestId('foto-despues').evaluate((i: HTMLImageElement) => i.naturalWidth)).toBe(640)
  expect(await page.getByTestId('foto-despues').getAttribute('src')).not.toBe(urlAntes)
  await cap(page, 'ProductoFotoAntesDespues')
  // «Volver a la anterior»: queda la foto con fondo y se puede volver a quitar.
  await page.getByTestId('foto-volver-anterior').click()
  await expect(modal).toHaveCount(0)
  await expect(miniatura(page)).toHaveAttribute('src', urlAntes!)
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveText('Quitar fondo')
  await page.getByTestId('foto-quitar-fondo').click()
  await expect(modal).toBeVisible()
  await modal.getByRole('button', { name: 'Listo' }).click()
  await expect(modal).toHaveCount(0)

  await expect(page.getByTestId('foto-esperando')).toHaveCount(0)
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveText('✓ Sin fondo')
  await expect(page.getByTestId('foto-quitar-fondo')).toBeDisabled()
  await expect(page.getByTestId('foto-quitar')).toBeEnabled()
  const urlDespues = await miniatura(page).getAttribute('src')
  expect(urlDespues).toMatch(new RegExp(`^/api/productos/${productoId}/foto\\?v=`))
  expect(urlDespues).not.toBe(urlAntes)
  await cap(page, 'ProductoFotoSinFondo')
})

// RF-56 (restricción d): la API no dice si la foto ya no tiene fondo; tras recargar, el 409 lo marca.
test('productos-foto: recargar y el 409 ya_sin_fondo (azul)', async ({ page }) => {
  await entrar(page)
  await expect(page.getByTestId('foto-quitar-fondo')).toBeEnabled()
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveText('Quitar fondo')
  await page.getByTestId('foto-quitar-fondo').click()
  await expect(aviso(page)).toHaveText(/Esta foto ya no tiene fondo\./)
  await expect(aviso(page)).toHaveAttribute('data-tono', 'info')
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveText('✓ Sin fondo')
  await expect(page.getByTestId('foto-quitar-fondo')).toBeDisabled()
  await expect(page.getByTestId('modal-antes-despues')).toHaveCount(0)
  await cap(page, 'ProductoFotoYaSinFondo')
  await aviso(page).getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(aviso(page)).toHaveCount(0)
})

// RF-56: «Quitar foto» pide confirmación mostrando la foto; Esc cancela y el botón rojo la quita.
test('productos-foto: quitar la foto (cancelar y confirmar)', async ({ page }) => {
  await entrar(page)
  await page.getByTestId('foto-quitar').click()
  const modal = page.getByTestId('modal-quitar-foto')
  await expect(modal.getByRole('heading', { name: '¿Quitar la foto?' })).toBeVisible()
  await expect(modal.locator('img')).toHaveAttribute('src', new RegExp(`^/api/productos/${productoId}/foto`))
  await cap(page, 'ProductoFotoQuitar')
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(miniatura(page)).toBeVisible()
  expect((await page.request.get(`/api/productos/${productoId}/foto`)).status()).toBe(200)

  await page.getByTestId('foto-quitar').click()
  await modal.getByRole('button', { name: 'Quitar foto', exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  await expect(page.getByTestId('foto-quitar')).toHaveCount(0)
  const r = await page.request.get(`/api/productos/${productoId}/foto`)
  expect(r.status()).toBe(404)
  expect(((await r.json()) as { error: { codigo: string } }).error.codigo).toBe('sin_foto')
})

// RF-56: errores reales del backend al subir (413 con 5 MiB + 1 y WebP) en el aviso rojo con ✕.
test('productos-foto: 413 y WebP reales', async ({ page }) => {
  await entrar(page)
  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, Buffer.alloc(5 * 1024 * 1024 + 1, 1), 'enorme.png', 'image/png'))
  await expect(aviso(page)).toHaveText(/La foto pesa más de 5 MB\. Elegí una más liviana\./)
  await expect(aviso(page)).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  await cap(page, 'ProductoFotoErrorSubir')
  await page.getByRole('button', { name: 'Cerrar aviso' }).click()
  await expect(aviso(page)).toHaveCount(0)

  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, webpFalso(), 'foto.webp', 'image/webp'))
  await expect(aviso(page)).toHaveText(/La imagen no se pudo leer\. Usá una foto JPG o PNG\./)
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  expect((await page.request.get(`/api/productos/${productoId}/foto`)).status()).toBe(404)
})

// RF-56: 503 y 429 (un solo pedido) y 403, simulados; el tope queda ámbar y sin reintentar solo.
test('productos-foto: 503, 429 y 403 simulados', async ({ page }) => {
  await entrar(page, () => subirPorApi(page))

  await page.route('**/api/productos/*/foto/quitar-fondo', (r) =>
    r.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify(err('ia_no_disponible', 'No se pudo conectar con la IA. Probá más tarde.')) }),
  )
  await page.getByTestId('foto-quitar-fondo').click()
  await expect(aviso(page)).toHaveText(/No se pudo conectar con la IA\. Probá más tarde\./)
  await expect(aviso(page)).toHaveAttribute('data-tono', 'error')
  await expect(page.getByTestId('foto-quitar-fondo')).toBeEnabled()
  await expect(page.getByTestId('modal-antes-despues')).toHaveCount(0)
  await cap(page, 'ProductoFotoErrorFondo')
  await page.unroute('**/api/productos/*/foto/quitar-fondo')

  let pedidos = 0
  await page.route('**/api/productos/*/foto/quitar-fondo', (r) => {
    pedidos++
    return r.fulfill({ status: 429, contentType: 'application/json', body: JSON.stringify(err('tope_quitar_fondo', 'Llegaste al tope de fondos quitados de hoy. Probá mañana.')) })
  })
  await page.getByTestId('foto-quitar-fondo').click()
  const tope = page.getByTestId('foto-tope')
  await expect(tope).toContainText('Llegaste al tope de fondos quitados de hoy.')
  await expect(tope).toContainText('Probá mañana.')
  await expect(page.getByTestId('foto-quitar-fondo')).toBeDisabled()
  await expect(aviso(page)).toHaveCount(0)
  await cap(page, 'ProductoFotoTope')
  await page.waitForTimeout(2500)
  expect(pedidos).toBe(1)
  await page.unroute('**/api/productos/*/foto/quitar-fondo')

  await page.reload()

  await expect(page.getByTestId('foto-quitar-fondo')).toBeEnabled()
  await expect(page.getByTestId('foto-tope')).toHaveCount(0)
  await page.route('**/api/productos/*/foto/quitar-fondo', (r) =>
    r.fulfill({ status: 403, contentType: 'application/json', body: JSON.stringify(err('sin_permiso', 'Esto lo puede hacer solo el Dueño.')) }),
  )
  await page.getByTestId('foto-quitar-fondo').click()
  await expect(aviso(page)).toHaveText(/Esto lo puede hacer solo el Dueño\./)
  await expect(aviso(page)).toHaveAttribute('data-tono', 'error')
})

// RF-56: buscar las fotos que faltan se ofrece solo al elegir «Sin foto». U-103: el encabezado no baja de renglón a 1366.
test('productos-foto: «Buscar las fotos en internet» aparece con el filtro «Sin foto» y abre la revisión', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  const sinFoto = page.getByTestId('para-revisar-sin_foto')
  await expect(sinFoto).toBeVisible()
  const fotos = page.getByTestId('ir-fotos')
  await expect(fotos).toHaveCount(0)
  const cajaNuevo = (await page.getByRole('link', { name: 'Producto nuevo' }).boundingBox())!
  const cajaTitulo = (await page.getByTestId('cabecera-gestion').getByRole('heading', { name: 'Productos' }).boundingBox())!
  await sinFoto.click()
  await expect(fotos).toHaveText('Buscar las fotos en internet')
  await fotos.click()
  await expect(page.getByTestId('fotos-internet')).toBeVisible()
  expect(cajaNuevo.y).toBeLessThan(cajaTitulo.y + cajaTitulo.height + 8)
})

// U-055: el producto recién dado de alta queda marcado en la lista.
test('productos: el recién dado de alta queda marcado en la lista', async ({ page }) => {
  const nombre = `Alta marcada ${Date.now()}`
  await abrirEmparejada(page)
  await page.goto('/#/productos/nuevo')
  const alta = page.getByTestId('ficha-panel')
  await page.locator('#prod-nombre').fill(nombre)
  await page.locator('#prod-categoria').selectOption({ index: 1 })
  await page.locator('#prod-precio').fill('1234')
  await alta.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByTestId('producto-fila').filter({ hasText: nombre })).toHaveAttribute('aria-current', 'true')
})

// RN-21 (T-PC4-02): el Cajero puede subir y quitar la foto, pero no ve «Quitar fondo» ni la línea de Google.
test('productos-foto: el Cajero sube la foto y no ve «Quitar fondo»', async ({ page }) => {
  await abrirEmparejada(page)
  await quitarFotoPorApi(page)
  const nombre = `Cajero${Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 8) || 'abcdefgh'}`
  await bajarCajeros(page)
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  cajeroId = ((await c.json()) as { usuario: { id: number } }).usuario.id
  const o = await page.request.post('/api/operador', con({ usuario_id: cajeroId, pin: PIN_CAJERO }))
  expect(o.status(), await o.text()).toBe(200)
  await page.goto(`/#/productos/${productoId}`)
  await page.reload()
  await expect(page.getByTestId('foto-producto')).toBeVisible()
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  // El Cajero ve el historial del precio de venta, sin el costo (RN-24).
  await expect(page.getByTestId('historial-modo-costo')).toBeDisabled()

  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, pngJamon(), 'jamon.png', 'image/png'))
  await expect(miniatura(page)).toBeVisible()
  await expect(page.getByTestId('foto-quitar-fondo')).toHaveCount(0)
  await expect(page.getByTestId('foto-quitar')).toBeEnabled()
  await expect(page.getByTestId('foto-cambiar')).toBeEnabled()
  await cap(page, 'ProductoFotoCajero')

  await page.route('**/api/productos/*/foto', (r) =>
    r.request().method() === 'POST'
      ? r.fulfill({ status: 403, contentType: 'application/json', body: JSON.stringify(err('sin_permiso', 'Esto lo puede hacer solo el Dueño.')) })
      : r.fallback(),
  )
  await page.getByTestId('foto-archivo').setInputFiles(archivo(page, pngJamon(), 'otra.png', 'image/png'))
  await expect(aviso(page)).toHaveText(/Esto lo puede hacer solo el Dueño\./)
  await cap(page, 'ProductoFotoSinPermiso')
})

// RF-56, RF-12, FIX-20261228 R-4: en la ficha, los tres botones de la foto van en un renglón.
test('productos-foto: a 1920×1080 «Subir», «Cámara» y «Buscar en internet» quedan en el mismo renglón', async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 })
  await abrirEmparejada(page)
  // La prueba anterior deja operando al Cajero: vuelve el Dueño (solo él ve «Buscar en internet»).
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!.id
  expect((await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))).status()).toBe(200)
  // Sin foto (si no tenía, el borrado no hace nada).
  await page.request.delete(`/api/productos/${productoId}/foto`, { headers: { Origin: ORIGEN } })
  await page.goto(`/#/productos/${productoId}`)
  await page.reload()
  await expect(page.getByRole('heading', { name: NOMBRE })).toBeVisible()
  const botones = ['foto-subir', 'foto-webcam', 'foto-pedir-sugerida'].map((t) => page.getByTestId('foto-producto').getByTestId(t))
  for (const b of botones) await expect(b).toBeVisible()
  await page.evaluate(async () => document.fonts.ready)
  const cajas = await Promise.all(botones.map(async (b) => (await b.boundingBox())!))
  expect(cajas.map((c) => Math.round(c.y)), 'mismo renglón').toEqual(Array(3).fill(Math.round(cajas[0].y)))
  await page.request.post('/api/operador/salir', con({}))
})

// Limpieza: la foto, la clave de IA, el cajero y el producto de la spec (corre aunque falle una prueba).
test.afterAll(async ({ browser }: { browser: Browser }) => {
  const ctx = await browser.newContext({ baseURL: ORIGEN })
  try {
    const page = await ctx.newPage()
    await page.goto('/')
    await emparejar(page)
    await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
    const r = ctx.request
    const h = { Origin: ORIGEN }
    const lista = (await (await r.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')
    if (dueno) await r.post('/api/operador', { headers: h, data: { usuario_id: dueno.id, pin: PIN_E2E } })
    await r.post('/api/operador/salir', { headers: h, data: {} })
    if (productoId > 0) {
      await r.delete(`/api/productos/${productoId}/foto`, { headers: h })
      await r.post(`/api/productos/${productoId}/baja`, { headers: h })
    }
    if (cajeroId > 0) await r.post(`/api/usuarios/${cajeroId}/baja`, { headers: h, data: { pin: PIN_E2E } })
    await r.post('/api/ia/clave/borrar', { headers: h, data: { pin: PIN_E2E } })
  } finally {
    await ctx.close()
  }
})
