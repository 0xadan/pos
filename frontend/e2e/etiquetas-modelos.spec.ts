// T-PC6-21 tanda 4 (RF-15, RN-15, CP-76, @PC-6): modelos de etiqueta del Dueño desde Alt+E. «Modelos» → subir un SVG
// válido (Qué trae y vista previa ANTES de guardar, prueba impresa sin guardar) → guardar; sin {{precio}} y con
// href el servidor dice por qué; la clásica no se elimina; con un fiambre tildado el selector vuelve a la clásica;
// imprimir con un modelo vacía la cola y la impresora falsa recibe una imagen (GS v 0); «Volver a las etiquetas»;
// el Cajero ve el selector sin «Modelos» e imprime con un modelo. Backend real con adaptadores falsos; el SVG se
// rasteriza en Chromium con la CSP del backend (si no se pudiera, el servidor igual imprimiría la clásica: la
// prueba lo notaría porque busca el `GS v 0`).
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const SUFIJO = Math.random().toString(36).slice(2, 7)
const NOMBRE_MODELO = `Góndola ${SUFIJO}`
const FIDEOS = { nombre: `Fideos Modelo ${SUFIJO}`, precioCentavos: 130_000, codigos: [{ codigo: '7790580000332' }] }
const QUESO = { nombre: `Queso Modelo ${SUFIJO}`, tipo: 'PESABLE' as const, categoria: 'Fiambrería', plu: 187, precioKgCentavos: 900_000 }
const GS_V_0 = Buffer.from([0x1d, 0x76, 0x30])

const SVG_VALIDO = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200"><rect x="0" y="0" width="576" height="200" fill="#fff"/><text x="20" y="60" font-family="sans-serif" font-size="40" font-weight="bold" fill="#000">{{nombre}}</text><rect id="codigo_barras" x="20" y="90" width="240" height="90" fill="none"/><text x="556" y="170" font-family="sans-serif" font-size="90" font-weight="bold" text-anchor="end" fill="#000">{{precio}}</text></svg>`
const SVG_SIN_PRECIO = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200"><text x="20" y="60" font-size="40" fill="#000">{{nombre}}</text></svg>`
const SVG_CON_HREF = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200"><a href="https://ejemplo.com"><text x="20" y="60" font-size="40" fill="#000">{{nombre}}</text></a><text x="20" y="150" font-size="60" fill="#000">{{precio}}</text></svg>`

const archivo = (nombre: string, svg: string) => ({ name: nombre, mimeType: 'image/svg+xml', buffer: Buffer.from(svg) })
const modal = (page: Page): Locator => page.getByRole('dialog', { name: /^Etiquetas y carteles$|^Etiquetas pendientes$/ })
const modelos = (page: Page): Locator => page.getByRole('dialog', { name: 'Modelos de etiqueta' })
const subir = (page: Page): Locator => page.getByRole('dialog', { name: 'Subir un modelo de etiqueta' })

async function vaciarCola(page: Page): Promise<void> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  for (const e of (await r.json()) as Array<{ id: number }>) await page.request.post(`/api/etiquetas/${e.id}/descartar`, con({}))
}

async function encolar(page: Page, productoId: number): Promise<void> {
  const r = await page.request.post('/api/etiquetas', con({ producto_id: productoId }))
  expect([200, 201], await r.text()).toContain(r.status())
}

async function listaAPI(page: Page): Promise<Array<{ id: number; nombre: string; clasica: boolean; predeterminado: boolean }>> {
  const r = await page.request.get('/api/etiquetas/modelos')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { modelos: Array<{ id: number; nombre: string; clasica: boolean; predeterminado: boolean }> }).modelos
}

async function abrirCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

async function abrirAltE(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('Alt+e')
  await expect(modal(page)).toBeVisible()
}

async function elegirModelo(page: Page, nombre: string): Promise<void> {
  await modal(page).getByTestId('modelo-etiqueta-combo').click()
  await page.getByRole('option', { name: new RegExp(nombre) }).click()
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    for (const m of await listaAPI(page)) if (!m.clasica && m.nombre === NOMBRE_MODELO) await page.request.post(`/api/etiquetas/modelos/${m.id}/baja`, con({}))
  } catch {
    // limpieza: si falla, la base es temporal
  }
  await page.close()
})

test('CP-76 Dueño: Modelos → subir (Qué trae, vista previa y prueba sin guardar) → guardar; errores del servidor', async ({ page }) => {
  await contarTonosError(page)
  await abrirCaja(page)
  const idFideos = await asegurarProducto(page, FIDEOS)
  await vaciarCola(page)
  await encolar(page, idFideos)
  await abrirAltE(page)
  await expect(modal(page).getByRole('heading', { name: 'Etiquetas y carteles' })).toBeVisible()
  await expect(modal(page).getByTestId('selector-modelo-etiqueta')).toBeVisible()

  // «Modelos»: solo la clásica, sin «Eliminar».
  await modal(page).getByTestId('modelos-etiqueta-abrir').click()
  await expect(modelos(page)).toBeVisible()
  await expect(modelos(page).getByTestId('modelo-tarjeta')).toHaveCount(1)
  await expect(modelos(page).getByTestId('modelo-tarjeta')).toContainText('Sirve para fiambres')
  await expect(modelos(page).getByRole('button', { name: /^Eliminar / })).toHaveCount(0)
  await expect(modelos(page).getByTestId('modelos-vacio')).toBeVisible()

  // RN-15: con «Modelos» abierto la lectura se ignora con sonido de error y no suma etiquetas.
  const antes = await tonosError(page)
  await escanearConLector(page, FIDEOS.codigos[0].codigo)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)

  // Subir un modelo.
  await modelos(page).getByTestId('modelos-subir').click()
  await expect(subir(page)).toBeVisible()
  await expect(subir(page).getByText('Elegí un archivo para ver cómo sale.')).toBeVisible()
  await expect(subir(page).getByTestId('subir-modelo-guardar')).toBeDisabled()

  // Sin {{precio}}: el motivo del contrato y no se puede guardar.
  await subir(page).getByTestId('subir-modelo-archivo').setInputFiles(archivo('sin-precio.svg', SVG_SIN_PRECIO))
  await expect(subir(page).getByTestId('subir-modelo-error')).toContainText('A este modelo le falta el precio. Tiene que decir {{precio}} donde va el precio.')
  await expect(subir(page).getByTestId('subir-modelo-guardar')).toBeDisabled()

  // Con un enlace de afuera.
  await subir(page).getByTestId('subir-modelo-archivo').setInputFiles(archivo('con-enlace.svg', SVG_CON_HREF))
  await expect(subir(page).getByTestId('subir-modelo-error')).toContainText('El modelo trae un enlace o una imagen de afuera.')
  await expect(subir(page).getByTestId('subir-modelo-guardar')).toBeDisabled()

  // El válido: Qué trae y vista previa ANTES de guardar; el SVG nunca está en el DOM.
  const bytesAntes = leerImpresoraFalsa().length
  await subir(page).getByTestId('subir-modelo-archivo').setInputFiles(archivo('gondola-e2e.svg', SVG_VALIDO))
  await expect(subir(page).getByTestId('que-trae')).toContainText('Precio')
  await expect(subir(page).getByTestId('que-trae')).toContainText('Código de barras')
  await expect(subir(page).getByTestId('que-trae')).toContainText('Por kilo y cada 100 g: no tiene')
  await expect(subir(page).getByTestId('subir-modelo-vista')).toBeVisible()
  await expect(subir(page).getByTestId('subir-modelo-vista')).toHaveJSProperty('tagName', 'IMG')
  expect(await page.locator('svg text').count()).toBe(0)
  await expect(subir(page).getByTestId('subir-modelo-error')).toHaveCount(0)
  expect((await listaAPI(page)).filter((m) => !m.clasica)).toHaveLength(0)

  // Prueba impresa sin guardar: sale la imagen y todavía no hay modelo guardado.
  await subir(page).getByLabel('Nombre', { exact: true }).fill(NOMBRE_MODELO)
  await subir(page).getByTestId('subir-modelo-probar').click()
  await expect(subir(page).getByTestId('aviso-subir-modelo')).toContainText('Salió la etiqueta de prueba.')
  await expect.poll(() => leerImpresoraFalsa().subarray(bytesAntes).includes(GS_V_0)).toBe(true)
  expect((await listaAPI(page)).filter((m) => !m.clasica)).toHaveLength(0)

  // Guardar: vuelve a la lista con el modelo nuevo.
  await subir(page).getByTestId('subir-modelo-guardar').click()
  await expect(subir(page)).toHaveCount(0)
  await expect(modelos(page).getByTestId('modelo-tarjeta').filter({ hasText: NOMBRE_MODELO })).toBeVisible()
  expect((await listaAPI(page)).some((m) => m.nombre === NOMBRE_MODELO)).toBe(true)

  // El mismo nombre otra vez: «Ya hay un modelo que se llama…».
  await modelos(page).getByTestId('modelos-subir').click()
  await subir(page).getByTestId('subir-modelo-archivo').setInputFiles(archivo('gondola-e2e.svg', SVG_VALIDO))
  await subir(page).getByLabel('Nombre', { exact: true }).fill(NOMBRE_MODELO)
  await expect(subir(page).getByTestId('subir-modelo-guardar')).toBeEnabled()
  await subir(page).getByTestId('subir-modelo-guardar').click()
  await expect(subir(page).getByTestId('subir-modelo-error-nombre')).toContainText('Ya hay un modelo que se llama')
  await page.keyboard.press('Escape')
  await expect(subir(page)).toHaveCount(0)
  await expect(modelos(page)).toBeVisible()

  // La clásica no se elimina; el nuevo sí tiene «Eliminar».
  await expect(modelos(page).getByRole('button', { name: `Eliminar ${NOMBRE_MODELO}` })).toBeVisible()
  await expect(modelos(page).getByRole('button', { name: /^Eliminar (Etiqueta )?[Cc]lásica/ })).toHaveCount(0)

  // «Volver a las etiquetas»: la cola de siempre, con el modelo en el selector.
  await modelos(page).getByTestId('modelos-volver').click()
  await expect(modelos(page)).toHaveCount(0)
  await expect(modal(page)).toBeVisible()
  await modal(page).getByTestId('modelo-etiqueta-combo').click()
  await expect(page.getByRole('option', { name: new RegExp(NOMBRE_MODELO) })).toBeVisible()
  await modal(page).getByTestId('modelo-etiqueta-combo').click()
})

test('CP-76 Dueño: en la elección de producto Enter elige la primera fila (no imprime) y Esc solo la cancela', async ({ page }) => {
  await abrirCaja(page)
  await asegurarProducto(page, FIDEOS)
  await abrirAltE(page)
  await modal(page).getByTestId('modelos-etiqueta-abrir').click()
  const tarjeta = modelos(page).getByTestId('modelo-tarjeta').filter({ hasText: NOMBRE_MODELO })
  await tarjeta.getByTestId('modelo-probar').click()
  const probar = page.getByRole('dialog', { name: new RegExp(`Probar «${NOMBRE_MODELO}»`) })
  await expect(probar.getByTestId('probar-modelo-producto')).toBeVisible()
  const bytesAntes = leerImpresoraFalsa().length

  await probar.getByRole('button', { name: 'Cambiar' }).click()
  const buscador = probar.getByRole('textbox', { name: 'Producto' })
  await expect(buscador).toBeFocused()
  await buscador.fill(FIDEOS.nombre)
  await expect(probar.getByTestId('elegir-producto-fila')).toHaveCount(1)
  await page.keyboard.press('Enter')
  // Eligió la fila: volvió al detalle y no se imprimió nada.
  await expect(probar.getByTestId('elegir-producto-modelo')).toHaveCount(0)
  await expect(probar.getByTestId('probar-modelo-producto')).toContainText(FIDEOS.nombre)
  await expect(probar.getByTestId('aviso-probar-modelo')).toHaveCount(0)
  expect(leerImpresoraFalsa().length).toBe(bytesAntes)

  // Esc en la elección: cancela solo la elección; el modal de probar sigue abierto.
  await probar.getByRole('button', { name: 'Cambiar' }).click()
  await expect(probar.getByTestId('elegir-producto-modelo')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(probar.getByTestId('elegir-producto-modelo')).toHaveCount(0)
  await expect(probar).toBeVisible()
})

test('CP-76 Dueño: con un fiambre tildado el selector vuelve a la clásica; imprimir con modelo vacía la cola', async ({ page }) => {
  await abrirCaja(page)
  const idFideos = await asegurarProducto(page, FIDEOS)
  const idQueso = await asegurarProducto(page, QUESO)
  await vaciarCola(page)
  await encolar(page, idFideos)
  await encolar(page, idQueso)
  await abrirAltE(page)
  const cola = modal(page).getByRole('list', { name: 'Etiquetas pendientes' })
  await expect(cola.getByRole('listitem').filter({ has: page.getByRole('checkbox') })).toHaveCount(2)
  const queso = cola.getByRole('listitem').filter({ hasText: new RegExp(QUESO.nombre, 'i') }).getByRole('checkbox')

  // El modelo del Dueño no sirve para fiambres: con el queso tildado no se puede elegir y se ve el motivo.
  await modal(page).getByTestId('modelo-etiqueta-combo').click()
  await expect(page.getByRole('option', { name: new RegExp(NOMBRE_MODELO) })).toHaveAttribute('aria-disabled', 'true')
  await expect(page.getByRole('option', { name: new RegExp(NOMBRE_MODELO) })).toContainText('No sirve para fiambres')
  await modal(page).getByTestId('modelo-etiqueta-combo').click()

  // Sin el queso se puede elegir; al tildarlo de nuevo el selector vuelve a la clásica con aviso.
  await queso.uncheck()
  await elegirModelo(page, NOMBRE_MODELO)
  await expect(modal(page).getByTestId('modelo-etiqueta-combo')).toContainText(NOMBRE_MODELO)
  await queso.check()
  await expect(modal(page).getByTestId('modelo-etiqueta-combo')).not.toContainText(NOMBRE_MODELO)
  await expect(modal(page).getByTestId('aviso-modelo-etiqueta')).toContainText('no sirve para fiambres')

  // Imprimir con el modelo (sin el queso): la cola queda con el queso y la impresora recibe una imagen.
  await queso.uncheck()
  await elegirModelo(page, NOMBRE_MODELO)
  const bytesAntes = leerImpresoraFalsa().length
  await modal(page).getByRole('button', { name: /^Imprimir 1 etiqueta$/ }).click()
  await expect(cola.getByRole('listitem').filter({ has: page.getByRole('checkbox') })).toHaveCount(1)
  await expect(cola).not.toContainText(new RegExp(FIDEOS.nombre, 'i'))
  await expect.poll(() => leerImpresoraFalsa().subarray(bytesAntes).includes(GS_V_0)).toBe(true)
  await expect(modal(page).getByTestId('aviso-modelo-etiqueta')).toHaveCount(0)
  await vaciarCola(page)
})

test('CP-76 Cajero: ve el selector sin «Modelos» e imprime con un modelo; no puede subir', async ({ page }) => {
  await abrirCaja(page)
  const idFideos = await asegurarProducto(page, FIDEOS)
  const nombre = `Cajero${SUFIJO}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  try {
    await vaciarCola(page)
    await encolar(page, idFideos)
    const op = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: PIN_CAJERO }))
    expect(op.status(), await op.text()).toBe(200)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)
    await abrirAltE(page)
    await expect(modal(page).getByRole('heading', { name: 'Etiquetas pendientes' })).toBeVisible()
    await expect(modal(page).getByTestId('selector-modelo-etiqueta')).toBeVisible()
    await expect(modal(page).getByTestId('modelos-etiqueta-abrir')).toHaveCount(0)
    expect((await page.request.post('/api/etiquetas/modelos/validar', con({ svg: SVG_VALIDO }))).status()).toBe(403)

    await elegirModelo(page, NOMBRE_MODELO)
    const bytesAntes = leerImpresoraFalsa().length
    await modal(page).getByRole('button', { name: /^Imprimir 1 etiqueta$/ }).click()
    await expect(modal(page).getByRole('list', { name: 'Etiquetas pendientes' })).toContainText('No hay etiquetas pendientes.')
    await expect.poll(() => leerImpresoraFalsa().subarray(bytesAntes).includes(GS_V_0)).toBe(true)
  } finally {
    const d = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    await page.request.post('/api/operador', con({ usuario_id: d.usuarios.find((u) => u.rol === 'DUENO')!.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})
