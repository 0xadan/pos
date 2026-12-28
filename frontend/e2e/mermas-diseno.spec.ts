// T-PC5-07: estados de Mermas y consumo (RF-51, CP-15), con todo mockeado con page.route.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

interface Baja {
  id: number
  producto_id: number
  producto: string
  pesable: boolean
  tipo: 'MERMA' | 'CONSUMO_INTERNO'
  cantidad_milesimas: number
  costo_unitario_centavos: number
  costo_centavos: number
  costo_real: boolean
  motivo: string
  usuario: string
  fecha_hora: string
}
const baja = (id: number, dia: string, producto: string, tipo: Baja['tipo'], milesimas: number, unit: number, pesable: boolean, motivo: string, real = true): Baja => ({
  id, producto_id: 100 + id, producto, pesable, tipo, cantidad_milesimas: milesimas, costo_unitario_centavos: unit,
  costo_centavos: Math.round((unit * milesimas) / 1000), costo_real: real, motivo, usuario: 'Dueño', fecha_hora: `2026-12-${dia}:00Z`,
})
const BAJAS: Baja[] = [
  baja(7, '16T15:20', 'Jamón cocido', 'MERMA', 350, 840_000, true, 'En mal estado'),
  baja(6, '15T12:40', 'Yogur La Serenísima frutilla 190 g', 'CONSUMO_INTERNO', 3000, 85_000, false, 'Vencido'),
  baja(5, '14T18:05', 'Pan lactal grande', 'MERMA', 2000, 120_000, false, 'Roto'),
  baja(4, '12T09:30', 'Queso cremoso', 'CONSUMO_INTERNO', 500, 950_000, true, 'Uso del local'),
  baja(3, '10T14:10', 'Leche entera 1 L', 'MERMA', 6000, 78_000, false, 'Vencido'),
  baja(2, '05T11:00', 'Salame milán', 'MERMA', 250, 1_800_000, true, 'En mal estado'),
  baja(1, '02T16:45', 'Galletitas surtidas', 'CONSUMO_INTERNO', 4000, 45_000, false, 'Otro'),
]
function resumen(bajas: Baja[], estimado = false) {
  const m = bajas.filter((b) => b.tipo === 'MERMA').reduce((a, b) => a + b.costo_centavos, 0)
  const c = bajas.filter((b) => b.tipo === 'CONSUMO_INTERNO').reduce((a, b) => a + b.costo_centavos, 0)
  const porProducto = [...bajas]
    .sort((a, b) => b.costo_centavos - a.costo_centavos)
    .map((b) => ({ producto_id: b.producto_id, producto: b.producto, pesable: b.pesable, tipo: b.tipo, cantidad_milesimas: b.cantidad_milesimas, costo_centavos: b.costo_centavos }))
  return {
    desde: '2026-12-01', hasta: '2026-12-17', mermas: bajas, costo_merma_centavos: m, costo_consumo_centavos: c, costo_total_centavos: m + c,
    costo_estimado: estimado, por_producto: porProducto,
  }
}

function fila(id: number, nombre: string, tipo: 'NORMAL' | 'PESABLE', codigo: string | null) {
  return {
    producto_id: id, nombre, marca: null, tipo, precio_venta_centavos: tipo === 'NORMAL' ? 150_000 : null, precio_kg_centavos: tipo === 'PESABLE' ? 1_200_000 : null,
    codigo_generico: null, plu: null, referencia: null, codigo, codigo_exacto: false, unidades_por_pack: 1, precio_pack_centavos: null,
    rubro_nombre: 'Almacén', categoria_nombre: 'General',
  }
}

async function listado(page: Page, cuerpo: object | 500): Promise<Locator> {
  await page.route('**/api/mermas?*', (r) =>
    cuerpo === 500
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Falló."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(cuerpo) }),
  )
  await page.route('**/api/mermas', (r) => (r.request().method() === 'GET' ? r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(cuerpo) }) : r.fallback()))
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.goto('#/informes/mermas')
  const m = page.getByRole('region', { name: 'Mermas y consumo' })
  await expect(m).toBeVisible()
  return m
}

test('estados: Mermas', async ({ page }) => {
  const m = await listado(page, resumen(BAJAS))
  await expect(m.getByTestId('merma-fila')).toHaveCount(7)
})

test('estados: MermasEstimado', async ({ page }) => {
  const b = BAJAS.map((x) => (x.id === 7 || x.id === 3 ? { ...x, costo_real: false } : x))
  const m = await listado(page, resumen(b, true))
  await expect(m.getByTestId('merma-estimado').first()).toBeVisible()
})

test('estados: MermasVacia', async ({ page }) => {
  const m = await listado(page, resumen([]))
  await expect(m.getByTestId('mermas-vacio')).toBeVisible()
})

test('estados: MermasError', async ({ page }) => {
  const m = await listado(page, 500)
  await expect(m.getByTestId('mermas-error')).toBeVisible()
})

test('estados: MermasBajaHecha', async ({ page }) => {
  const nueva = baja(8, '17T10:15', 'Yogur La Serenísima frutilla 190 g', 'MERMA', 3000, 85_000, false, 'Vencido')
  let hecha = false
  await page.route('**/api/mermas', async (r) => {
    if (r.request().method() !== 'POST') return r.fallback()
    hecha = true
    return r.fulfill({ status: 201, contentType: 'application/json', body: JSON.stringify(nueva) })
  })
  await page.route('**/api/mermas?*', (r) => r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(resumen(hecha ? [nueva, ...BAJAS] : BAJAS)) }))
  await page.route('**/api/caja/consultor?*', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ hay_mas: false, resultados: [fila(108, 'Yogur La Serenísima frutilla 190 g', 'NORMAL', '7790742000010')] }) }),
  )
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.goto('#/informes/mermas')
  const m = page.getByRole('region', { name: 'Mermas y consumo' })
  const b = page.getByTestId('baja-modal')
  await b.getByTestId('baja-buscar').fill('yogur')
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('3')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Vencido' }).click()
  await b.getByTestId('baja-confirmar').click()
  await expect(m.getByTestId('mermas-baja-hecha')).toBeVisible()
  await expect(m.getByTestId('merma-fila').first()).toHaveAttribute('data-destacado', 'true')
})

async function formulario(page: Page, resultados: object[]): Promise<Locator> {
  await page.route('**/api/caja/consultor?*', (r) => r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ hay_mas: false, resultados }) }))
  await listado(page, resumen(BAJAS))
  const b = page.getByTestId('baja-modal')
  await expect(b).toBeVisible()
  return b
}

test('estados: MermaBajaBuscar y MermaBaja', async ({ page }) => {
  const b = await formulario(page, [
    fila(108, 'Yogur La Serenísima frutilla 190 g', 'NORMAL', '7790742000010'),
    fila(109, 'Yogur bebible vainilla 1 L', 'NORMAL', '7790742000027'),
    fila(110, 'Yogur firme natural 125 g', 'NORMAL', null),
  ])
  await b.getByTestId('baja-buscar').fill('yogur')
  await expect(b.getByTestId('baja-resultado')).toHaveCount(3)
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('3')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Vencido' }).click()
  await expect(b.getByTestId('baja-confirmar')).toHaveText('Dar de baja') // RF-51, FIX-20261228 R-1
})

test('estados: MermaBajaPesable', async ({ page }) => {
  const b = await formulario(page, [fila(111, 'Jamón cocido', 'PESABLE', null)])
  await b.getByTestId('baja-buscar').fill('jamon')
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('1,250')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Otro' }).click()
  await b.getByTestId('baja-motivo-texto').fill('Se cayó de la heladera')
  await expect(b.getByTestId('baja-cantidad')).toHaveValue('1,250')
})

test('estados: MermaBajaErrorProducto', async ({ page }) => {
  await page.route('**/api/mermas', (r) =>
    r.request().method() !== 'POST'
      ? r.fallback()
      : r.fulfill({ status: 409, contentType: 'application/json', body: '{"error":{"codigo":"producto_inactivo","mensaje":"Ese producto está dado de baja."}}' }),
  )
  const b = await formulario(page, [fila(108, 'Yogur La Serenísima frutilla 190 g', 'NORMAL', '7790742000010')])
  await b.getByTestId('baja-buscar').fill('yogur')
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('3')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Vencido' }).click()
  await b.getByTestId('baja-confirmar').click()
  await expect(b.getByTestId('baja-aviso')).toBeVisible()
})

test('estados: MermaBajaErrorMotivo', async ({ page }) => {
  const b = await formulario(page, [fila(108, 'Yogur La Serenísima frutilla 190 g', 'NORMAL', '7790742000010')])
  await b.getByTestId('baja-buscar').fill('yogur')
  await b.getByTestId('baja-resultado').first().click()
  await b.getByTestId('baja-cantidad').fill('1')
  await b.getByTestId('baja-motivo').getByRole('radio', { name: 'Otro' }).click()
  await b.getByTestId('baja-confirmar').click({ force: true })
  await expect(b.getByTestId('baja-motivo-error')).toContainText('Escribí el motivo.')
})
