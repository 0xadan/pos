// T-PC6-05 pantalla, tandas 1 y 3. RF-45, HU-15 @PC-6 (parte de precio), RN-21: el panel Control del Dueño con la
// pestaña «Precios desactualizados». La lista se simula con page.route (el backend de e2e no tiene reloj falso: la
// prueba con 45 y 10 días reales ya está en Go, TestDesactualizados_HU15_Arroz45Dias); el vacío, el Cajero sin Control
// y el cambio de X con PIN van contra el backend real. Auditoría (la otra pestaña, la que abre) tiene su spec: auditoria.spec.ts.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const PIN_CAJERO = '4321'

const fila = (id: number, nombre: string, dias: number, extra: object = {}) => ({
  producto_id: id, nombre, marca: null, referencia: null, tipo: 'NORMAL', categoria_id: 3, categoria_nombre: 'Almacén', rubro_nombre: 'Almacén',
  precio_venta_centavos: 190000, precio_kg_centavos: null, precio_actualizado_en: '2026-11-03T12:00:00Z', dias_sin_cambio: dias, ...extra,
})
const cuerpo = (dias: number, total: number, productos: object[]) => ({ dias, actualizado_antes_de: '2026-11-18T12:00:00Z', total, productos })

/** Simula la lista; devuelve las URLs pedidas. */
async function simular(page: Page, responder: (desde: number) => object | 500): Promise<string[]> {
  const pedidos: string[] = []
  await page.route('**/api/productos/desactualizados*', (r) => {
    const u = new URL(r.request().url())
    pedidos.push(u.search)
    const c = responder(Number(u.searchParams.get('desde') ?? '0'))
    return c === 500
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Algo falló. Probá de nuevo."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(c) })
  })
  return pedidos
}

async function abrirControl(page: Page): Promise<void> {
  await page.goto('/#/control') // T-DIS-19: redirige a #/informes/control
  await expect(page.getByRole('heading', { name: 'Informes', exact: true })).toBeVisible()
  await page.getByTestId('pestana-informes-precios').click() // abre en «Auditoría» (T-PC6-06)
}

test('HU-15: Arroz con 45 días sale en la lista, el total va en la pestaña y «Cambiar precio» abre la ficha', async ({ page }) => {
  await simular(page, () => cuerpo(30, 1, [fila(7, 'Arroz Gallo Oro 1 kg', 45)]))
  await abrirEmparejada(page)
  await abrirControl(page)
  await expect(page.getByTestId('pestana-informes-precios')).toContainText('1')
  await expect(page.getByTestId('precios-sobre-tabla')).toHaveText('Más de 30 días sin cambio')
  const filas = page.getByTestId('fila-precio')
  await expect(filas).toHaveCount(1)
  await expect(filas.first()).toContainText('Arroz Gallo Oro 1 kg')
  await expect(filas.first().getByTestId('precio-fila')).toHaveText('$1.900')
  await expect(filas.first().getByTestId('dias-fila')).toHaveText('45 días')
  await expect(page.getByText('10 días')).toHaveCount(0)
  await filas.first().getByTestId('cambiar-precio').click()
  await expect(page).toHaveURL(/#\/productos\/7$/)
})

test('HU-15: «Cambiar días» lleva a Configuración › Precios y stock', async ({ page }) => {
  await simular(page, () => cuerpo(30, 1, [fila(7, 'Arroz Gallo Oro 1 kg', 45)]))
  await abrirEmparejada(page)
  await abrirControl(page)
  await page.getByTestId('cambiar-dias').click()
  await expect(page).toHaveURL(/#\/configuracion\/precios-y-stock$/)
})

test('«Ver más» trae las que faltan con desde y suma sin repetir', async ({ page }) => {
  const todas = Array.from({ length: 120 }, (_, i) => fila(100 + i, `Producto ${String(i + 1).padStart(3, '0')}`, 200 - i))
  const pedidos = await simular(page, (desde) => cuerpo(30, 120, todas.slice(desde, desde + 100)))
  await abrirEmparejada(page)
  await abrirControl(page)
  await expect(page.getByTestId('fila-precio')).toHaveCount(100)
  await expect(page.getByTestId('pestana-informes-precios')).toContainText('120')
  await page.getByTestId('precios-ver-mas').click()
  await expect(page.getByTestId('fila-precio')).toHaveCount(120)
  await expect(page.getByTestId('precios-ver-mas')).toHaveCount(0)
  // (la barra de Informes pide aparte `limite=1` para el número de la pestaña «Precios sin cambiar»)
  expect(pedidos.filter((p) => p !== '?desde=0&limite=1')).toEqual(['?desde=0&limite=100', '?desde=100&limite=100'])
})

test('si no carga: aviso con «Reintentar», que vuelve a pedir', async ({ page }) => {
  let falla = true
  await simular(page, () => (falla ? 500 : cuerpo(30, 1, [fila(7, 'Arroz Gallo Oro 1 kg', 45)])))
  await abrirEmparejada(page)
  await abrirControl(page)
  await expect(page.getByTestId('control-error')).toContainText('No se pudieron cargar los precios.')
  await expect(page.getByTestId('fila-precio')).toHaveCount(0)
  falla = false
  await page.getByTestId('control-reintentar').click()
  await expect(page.getByTestId('control-error')).toHaveCount(0)
  await expect(page.getByTestId('fila-precio')).toHaveCount(1)
})

test('sin productos viejos (backend real): el vacío dice los días de la configuración', async ({ page }) => {
  await abrirEmparejada(page)
  await abrirControl(page)
  const vacio = page.getByTestId('precios-vacio')
  await expect(vacio).toContainText(/No hay productos con el precio sin tocar hace más de \d+ días?\./)
  await expect(page.getByTestId('pestana-informes-precios')).toHaveText('Precios sin cambiar')
})

// RF-45, HU-15: X se cambia en Precios y stock con PIN y Control muestra el X nuevo (backend real).
test('HU-15: tras guardar X=7 con PIN en Precios y stock, Control dice 7 días', async ({ page }) => {
  await abrirEmparejada(page)
  const leer = async () => {
    const r = await page.request.get('/api/configuracion')
    return ((await r.json()) as { flags: { huella: string; valores: Record<string, unknown> } }).flags
  }
  const original = (await leer()).valores.precio_desactualizado_dias
  try {
    await page.goto('/#/configuracion/precios-y-stock')
    const op = page.getByRole('region', { name: 'Precios y stock', exact: true })
    const campo = op.getByLabel('Días sin cambiar el precio')
    await campo.fill('0')
    await op.getByRole('button', { name: 'Guardar' }).click()
    await expect(op.getByRole('alert')).toContainText('Tiene que estar entre 1 y 365 días.')
    await campo.fill('7')
    await op.getByRole('button', { name: 'Guardar' }).click()
    const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
    await d.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
    await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
    await expect(op.getByRole('status')).toContainText('Guardado.')
    await abrirControl(page)
    await expect(page.getByTestId('precios-vacio')).toContainText('más de 7 días')
  } finally {
    const f = await leer()
    await page.request.put('/api/configuracion/flags', {
      headers: { Origin: ORIGEN },
      data: { huella: f.huella, pin: PIN_E2E, valores: { ...f.valores, precio_desactualizado_dias: original } },
    })
  }
})

// --- El Cajero no ve Control (RN-21) ---

async function crearCajero(page: Page): Promise<{ id: number; nombre: string }> {
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/[0-9]/g, 'x')}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  return { id: usuario.id, nombre }
}

test('RN-21: el Cajero no ve «Control» en la barra y su ruta vuelve a la caja', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await crearCajero(page)
  try {
    const op = await page.request.post('/api/operador', con({ usuario_id: c.id, pin: PIN_CAJERO }))
    expect(op.status(), await op.text()).toBe(200)
    await page.goto('/#/productos')
    await page.reload()
    await expect(page.getByTestId('nav-gestion-productos')).toBeVisible()
    await expect(page.getByTestId('nav-gestion-control')).toHaveCount(0)
    // T-DIS-19: #/control lleva a Informes; el Cajero solo ve «Ventas» (RN-21), sin la pestaña «Control».
    await page.goto('/#/control')
    await expect(page.getByRole('heading', { name: 'Informes', exact: true })).toBeVisible()
    await expect(page.getByTestId('pestana-informes-control')).toHaveCount(0)
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!
    await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${c.id}/baja`, con({ pin: PIN_E2E }))
  }
})
