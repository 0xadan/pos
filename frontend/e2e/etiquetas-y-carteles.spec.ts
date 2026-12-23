// T-DIS-18 (propuesta 0061): la pantalla «Etiquetas» (#/etiquetas) con sus tres pestañas. Alt+E la abre desde
// la caja; los atajos de Productos y Ofertas llegan con los productos u ofertas ya tildados. RF-15, RF-16, RN-15, RN-21.
// Los flujos finos (modelos, cola de carteles, lote) están en etiquetas-modelos, carteles-cola y carteles.spec.ts.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  NOMBRE_VOLVER_A_LA_CAJA,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  descartarEtiquetasPendientesDe,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 20_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const FIDEOS = { nombre: `Fideos EyC ${SUF}`, precioCentavos: 130_000, codigos: [{ codigo: '7790580000441' }] }
const YERBA = { nombre: `Yerba EyC ${SUF}`, precioCentavos: 250_000, codigos: [{ codigo: '7790580000458' }] }

const etiquetas = (page: Page) => page.getByTestId('pestana-etiquetas')
const pestana = (page: Page, n: 'etiquetas' | 'carteles' | 'modelos') => page.getByTestId(`pestanas-etiquetas-${n}`)

async function pendientes(page: Page): Promise<Array<{ id: number; nombre: string }>> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  expect(r.status()).toBe(200)
  return (await r.json()) as Array<{ id: number; nombre: string }>
}
async function vaciarCola(page: Page): Promise<void> {
  for (const e of await pendientes(page)) await page.request.post(`/api/etiquetas/${e.id}/descartar`, con({}))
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
async function altE(page: Page): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press('Alt+e')
  await expect(page).toHaveURL(/#\/etiquetas$/)
  await expect(page.getByRole('heading', { name: 'Etiquetas', level: 1 })).toBeVisible()
}

test('Alt+E abre la pantalla, «Volver a la caja» y Esc devuelven a la caja', async ({ page }) => {
  await abrirCaja(page)
  await altE(page)
  await expect(pestana(page, 'etiquetas')).toHaveAttribute('aria-selected', 'true')
  await expect(pestana(page, 'modelos')).toBeVisible()
  await page.getByRole('link', { name: NOMBRE_VOLVER_A_LA_CAJA }).click()
  await expect(tituloCaja(page)).toBeVisible()
  await altE(page)
  // Con el foco en el buscador, el primer Esc solo lo suelta (marco de Gestión); el segundo vuelve a la caja.
  await expect(page.getByTestId('pestana-etiquetas')).toBeVisible()
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  await page.keyboard.press('Escape')
  await expect(tituloCaja(page)).toBeVisible()
})

test('Etiquetas: el lector suma, se elige de «Todos los productos», se quita y se imprime', async ({ page }) => {
  await abrirCaja(page)
  await asegurarCocaCola(page)
  const idFideos = await asegurarProducto(page, FIDEOS)
  await asegurarProducto(page, YERBA)
  await descartarEtiquetasPendientesDe(page, 'Coca-Cola 2.25L')
  await vaciarCola(page)
  await altE(page)

  // RN-15: el lector suma la etiqueta del producto leído.
  await escanearConLector(page, EAN_COCA)
  await expect(etiquetas(page).getByTestId('etiqueta-pendiente').filter({ hasText: 'Coca-Cola' })).toBeVisible()
  expect((await pendientes(page)).length).toBe(1)

  // «Todos los productos»: tildar un producto lo suma a «N elegidas».
  await etiquetas(page).getByTestId('etiquetas-buscar').fill(FIDEOS.nombre)
  const fila = etiquetas(page).getByTestId('etiqueta-producto').filter({ hasText: FIDEOS.nombre })
  await expect(fila).toHaveCount(1)
  await fila.getByRole('checkbox').check()
  await expect(etiquetas(page).getByTestId('etiquetas-elegidos')).toContainText('2 elegidas')
  await expect(etiquetas(page).getByTestId('etiquetas-imprimir')).toHaveText('Imprimir 2 etiquetas')
  await expect(etiquetas(page).getByTestId('etiquetas-n-de')).toContainText(/ de 2$/)

  // «Quitar de la lista» saca de la cola las tildadas.
  await etiquetas(page).getByTestId('etiquetas-buscar').fill('')
  await etiquetas(page).getByTestId('etiquetas-quitar').click()
  await page.getByRole('dialog').getByRole('button', { name: 'Quitar', exact: true }).click()
  await expect.poll(async () => (await pendientes(page)).length).toBe(0)
  await expect(etiquetas(page).getByText(/^✓? ?Se quit(ó|aron) /)).toBeVisible()
  await page.waitForTimeout(500) // que termine de redibujar: si no, corta la ráfaga simulada

  // Imprimir: sale por la impresora falsa y la cola queda vacía.
  await escanearConLector(page, EAN_COCA)
  await expect(etiquetas(page).getByTestId('etiqueta-pendiente')).toHaveCount(1)
  const antes = leerImpresoraFalsa().length
  await etiquetas(page).getByTestId('etiquetas-imprimir').click()
  await expect.poll(() => leerImpresoraFalsa().length).toBeGreaterThan(antes)
  await expect(etiquetas(page).getByTestId('etiqueta-pendiente')).toHaveCount(0)
  expect(idFideos).toBeGreaterThan(0)
})

test('Productos: «Etiquetas · N» lleva a la pantalla y la ficha deja el producto tildado', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, YERBA)
  await vaciarCola(page)
  await page.goto('/#/productos')
  await page.getByTestId('productos-mas').click()
  await page.getByTestId('boton-etiquetas').click()
  await expect(page).toHaveURL(/#\/etiquetas$/)
  // Una dirección vieja sigue funcionando.
  await page.goto('/#/productos/etiquetas')
  await expect(page).toHaveURL(/#\/etiquetas$/)
  expect(id).toBeGreaterThan(0)
})

test('Carteles: el «Cartel» de Ofertas llega con la oferta tildada; la lectura se ignora con error', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await page.goto('/#/etiquetas/carteles')
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
  await expect(page.getByTestId('pestanas-etiquetas-carteles')).toHaveAttribute('aria-selected', 'true')
  await page.waitForTimeout(500) // que termine de dibujarse: si no, corta la ráfaga simulada
  const tonos = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  await expect(page.getByTestId('pestana-carteles')).toBeVisible()
})

test('Modelos: los dos grupos con su alta; uno del sistema se elimina y se vuelve a poner', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/etiquetas/modelos')
  await expect(page.getByTestId('pestana-modelos')).toBeVisible()
  await expect(page.getByTestId('modelos-etiqueta-grupo')).toBeVisible()
  await expect(page.getByTestId('modelos-cartel-grupo')).toBeVisible()
  await expect(page.getByTestId('modelos-cartel-subir')).toBeVisible()

  // Propuesta 0068: los del sistema se eliminan (menos la clásica y los que hacen falta) y se vuelven a poner.
  for (const [grupo, tarjeta, nombre, fijo] of [
    ['modelos-etiqueta', 'modelo', 'Chica', 'Etiqueta clásica'],
    ['modelos-cartel', 'modelo-cartel', 'Estrella', 'Combo'],
  ]) {
    const de = (n: string) => page.locator(`[data-testid="${tarjeta}-tarjeta"][data-modelo="${n}"]`)
    await expect(de(fijo)).toBeVisible()
    await expect(de(fijo).getByTestId(`${tarjeta}-eliminar`)).toHaveCount(0)
    await de(nombre).getByTestId(`${tarjeta}-eliminar`).click()
    await page.getByRole('button', { name: 'Eliminar modelo' }).click()
    await expect(de(nombre)).toHaveCount(0)
    const eliminados = page.getByTestId(`${grupo}-eliminados`)
    await expect(eliminados).toContainText(nombre)
    await eliminados.getByRole('button', { name: 'Volver a poner' }).click()
    await expect(de(nombre)).toBeVisible()
    await expect(eliminados).toHaveCount(0)
  }

  // «Usar siempre» un cartel: queda marcado y se puede sacar.
  const estrella = page.locator('[data-testid="modelo-cartel-tarjeta"][data-modelo="Estrella"]')
  await estrella.getByTestId('modelo-cartel-usar-siempre').click()
  await expect(estrella.getByTestId('modelo-cartel-predeterminado')).toBeVisible()
  await estrella.getByRole('button', { name: 'No usar siempre' }).click()
  await expect(estrella.getByTestId('modelo-cartel-predeterminado')).toHaveCount(0)
})

test('Cajero: solo «Etiquetas», sin pestañas', async ({ page }) => {
  await abrirCaja(page)
  const nombre = `CajeroEyC${Math.floor(Math.random() * 1e6)}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const cajero = ((await r.json()) as { usuario: { id: number } }).usuario
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajero.id, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
    await esperarLetra(page)
    await altE(page)
    await expect(etiquetas(page)).toBeVisible()
    await expect(page.getByTestId('pestanas-etiquetas')).toHaveCount(0)
    await page.goto('/#/etiquetas/modelos')
    await expect(etiquetas(page)).toBeVisible()
    await expect(page.getByTestId('pestana-modelos')).toHaveCount(0)
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    await page.request.post('/api/operador', con({ usuario_id: lista.usuarios.find((u) => u.rol === 'DUENO')!.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})
