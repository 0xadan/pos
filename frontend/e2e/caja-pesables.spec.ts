// RF-01, RF-05, RF-27, RF-28, RF-29, RF-31, RF-59, RF-60, RF-63, RF-68,
// RN-06, RN-15, RN-17, RN-20, RN-21, RNF-01, RNF-03, RNF-09, RNF-12, RNF-16,
// CP-01, CP-40, CP-46, @PC-1 HU-02, @PC-1 HU-18: pruebas E2E Playwright de
// genéricos, panel lateral y pesables. Plan T-PC1-12.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, PanelGenericos.svelte,
// ModalPesable.svelte, ModalGenericoImporte.svelte):
//   - PanelGenericos: data-testid="panel-lateral" con pestañas role="tab"
//     (aria-selected="true"|"false"): "Más usados" (Alt+1) + categorías activas
//     (Fiambrería Alt+2, Panadería Alt+3, Verdulería Alt+4, Almacén Alt+5 y
//     adicionales por clic/toque). En role="tabpanel", botones data-testid="boton-panel"
//     (disabled si activo=false); pesables muestran nombre, "PLU N", "$X/kg" y
//     "$Y / 100 g" en Fiambrería; genéricos código y nombre; NORMAL precio.
//   - ModalPesable: role="dialog", labels "Gramos" (foco inicial, enteros 1..1.000.000)
//     e "Importe" en pestañas «Por peso» / «Por importe» (Tab cambia de pestaña; T-DIS-04), recuadro
//     data-testid="vista-previa-pesable" («$3.000» por peso, «250 g» por importe), botón «Agregar» y ✕
//     «Volver a la caja». Error borde 0 g con role="alert".
//   - ModalGenericoImporte: role="dialog" «Pan Importe libre» (T-CERO-02).
//   - Ticket: filas PESABLE muestran "0,250 kg", "0,083 kg", "1,500 kg" sin "x"
//     delante y "$12.000/kg"; la fila del último (data-ultimo) muestra "0,250 kg" y "$12.000/kg".
//   - Limpieza al finalizar: da de baja PLU 101 y productos/categorías extra de
//     este archivo para no interferir con caja-ticket.spec.ts.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN, ORIGEN_WS,
  abrirEmparejada,
  filaUltimo,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError,
  esperarConectada,
  TITULO_AYUDA,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

interface ProductoAPI {
  id: number
  nombre: string
  tipo: string
  plu: number | null
  activo: boolean
}

interface CategoriaAPI {
  id: number
  rubro_id: number
  nombre: string
}

async function listarCategorias(page: Page): Promise<CategoriaAPI[]> {
  const r = await page.request.get('/api/categorias')
  expect(r.status()).toBe(200)
  return (await r.json()) as CategoriaAPI[]
}

async function asegurarPesable(
  page: Page,
  nombre: string,
  plu: number,
  precioKgCentavos: number,
  categoriaNombre: string,
): Promise<number> {
  const prodsRes = await page.request.get('/api/productos?tipo=PESABLE')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as ProductoAPI[]
  const existente = prods.find((p) => p.plu === plu && p.activo)
  if (existente) return existente.id

  const cats = await listarCategorias(page)
  const cat = cats.find((c) => c.nombre === categoriaNombre)
  if (!cat) throw new Error(`categoría no encontrada: ${categoriaNombre}`)

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre,
      marca: null,
      categoria_id: cat.id,
      proveedor_id: null,
      tipo: 'PESABLE',
      codigo_generico: null,
      plu,
      costo_centavos: Math.floor(precioKgCentavos / 2),
      precio_venta_centavos: null,
      precio_kg_centavos: precioKgCentavos,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  return ((await creado.json()) as { id: number }).id
}

async function asegurarNormalSinCodigo(page: Page, nombre: string, precioCentavos: number): Promise<number> {
  const prodsRes = await page.request.get('/api/productos?tipo=NORMAL')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as ProductoAPI[]
  const existente = prods.find((p) => p.nombre === nombre && p.activo)
  if (existente) return existente.id

  const cats = await listarCategorias(page)
  const general = cats.find((c) => c.nombre === 'General') ?? cats[0]

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre,
      marca: null,
      categoria_id: general.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: Math.floor(precioCentavos / 2),
      precio_venta_centavos: precioCentavos,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  return ((await creado.json()) as { id: number }).id
}

async function asegurarCategoriaAlmacen(page: Page, nombre: string): Promise<number> {
  const cats = await listarCategorias(page)
  const ya = cats.find((c) => c.nombre === nombre)
  if (ya) return ya.id

  const rRubros = await page.request.get('/api/rubros')
  expect(rRubros.status()).toBe(200)
  const rubros = (await rRubros.json()) as Array<{ id: number; nombre: string }>
  const almacen = rubros.find((r) => r.nombre === 'Almacén')
  if (!almacen) throw new Error('rubro Almacén no encontrado')

  const creada = await page.request.post('/api/categorias', {
    headers: { Origin: ORIGEN },
    data: { rubro_id: almacen.id, nombre, margen_objetivo_pb: 3000 },
  })
  expect(creada.status()).toBe(201)
  return ((await creada.json()) as { id: number }).id
}

async function darDeBajaProducto(page: Page, productoId: number): Promise<void> {
  const r = await page.request.post(`/api/productos/${productoId}/baja`, { headers: { Origin: ORIGEN } })
  expect([204, 409]).toContain(r.status())
}

async function darDeBajaPLUs(page: Page, plus: number[]): Promise<void> {
  const prodsRes = await page.request.get('/api/productos?tipo=PESABLE')
  if (prodsRes.status() !== 200) return
  const prods = (await prodsRes.json()) as ProductoAPI[]
  for (const p of prods) {
    if (p.activo && p.plu !== null && plus.includes(p.plu)) {
      await darDeBajaProducto(page, p.id)
    }
  }
}

async function prepararCajaConJamon(page: Page): Promise<number> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  const jamonId = await asegurarPesable(page, 'Jamón cocido', 101, 1_200_000, 'Fiambrería')
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByTestId('panel-lateral')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
  return jamonId
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    await darDeBajaPLUs(page, [101, 108, 109, 191, 193])
  } finally {
    await page.close()
  }
})

// @PC-1 HU-02, CP-40, RF-05, RF-29, RF-60, RF-63, RF-68, RN-06, RN-20, RNF-01, RNF-03, RNF-09, RNF-12:
// Gramos (250 g → $3.000), sin agrupar RF-60, Tab + importe (3000 → 250 g),
// CP-40 ($1.000 → 83 g sin recálculo tras reload), borde $1 → 0 g rechazado, 0 externas.
test('pesables: HU-02 completo (gramos, importe, CP-40 con reload, borde 0 g, RF-60, 0 externas)', async ({ page }) => {
  const erroresConsola: string[] = []
  const ajenas: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') erroresConsola.push(m.text())
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  const payloadsPesables: Array<Record<string, unknown>> = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/caja/ticket/pesables') {
      payloadsPesables.push(r.postDataJSON() as Record<string, unknown>)
    }
  })

  const jamonId = await prepararCajaConJamon(page)

  // Panel derecho muestra Fiambrería (Alt+2) con Jamón cocido, PLU 101, $1.200/100 g (C-Venta: los fiambres van por 100 g).
  const panel = page.getByTestId('panel-lateral')
  await page.keyboard.press('Alt+2')
  const tabFiam = panel.getByRole('tab', { name: /Fiambrería/ })
  await expect(tabFiam).toHaveAttribute('aria-selected', 'true')
  const btnJamon = panel.getByRole('tabpanel').getByRole('button', { name: /Jamón cocido/ })
  await expect(btnJamon).toContainText('101')
  await expect(btnJamon).toContainText('$1.200 los 100 g')

  // 1) HU-02 "Fiambre desde el panel lateral por gramos": toque → foco en Gramos → 250 → $3.000 → Enter (< 300 ms).
  await btnJamon.click()
  const modal = page.getByRole('dialog')
  await expect(modal).toBeVisible()
  const campoGramos = modal.getByLabel('Gramos')
  const campoImporte = modal.getByLabel('Importe')
  await expect(campoGramos).toBeFocused()
  await teclearHumano(campoGramos, '250')
  // T-DIS-04: pestañas «Por peso» / «Por importe»; el recuadro muestra lo que sale.
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('$3.000')

  const t1 = performance.now()
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(performance.now() - t1).toBeLessThan(300)

  // Foco vuelve a #campo-codigo; formato 0,250 kg sin "x" y $12.000/kg.
  await expect(page.locator('#campo-codigo')).toBeFocused()
  const fila1 = page.getByTestId('ticket-item').nth(0)
  await expect(fila1).toContainText('Jamón cocido')
  await expect(fila1).toContainText('0,250 kg')
  await expect(fila1).not.toContainText('x0,250')
  await expect(fila1).toContainText('$12.000 el kilo')
  await expect(fila1).toContainText('$3.000')
  await expect(filaUltimo(page)).toContainText('0,250 kg')
  await expect(filaUltimo(page)).toContainText('$12.000 el kilo')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  // 2) HU-02 "Fiambre por importe": 101 + Enter → Tab a Importe → 3000 → 250 g → Enter (sin agrupar RF-60).
  const campoCodigo = page.locator('#campo-codigo')
  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  await expect(modal).toBeVisible()
  await expect(campoGramos).toBeFocused()
  await page.keyboard.press('Tab')
  await expect(campoImporte).toBeFocused()
  await teclearHumano(campoImporte, '3000')
  await expect(campoImporte).toHaveValue('$3.000')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('250 g')

  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2) // RF-60: no agrupa pesables
  await expect(page.getByTestId('ticket-total')).toHaveText('$6.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('2')

  // 3) CP-40 "Fiambre por importe que no da gramos exactos" + borde $1 → 0 g rechazado.
  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  await expect(modal).toBeVisible()
  await page.keyboard.press('Tab')
  await expect(campoImporte).toBeFocused()

  // Borde $1 → 0 g: rechaza antes de enviar al backend.
  await teclearHumano(campoImporte, '1')
  await page.keyboard.press('Enter')
  await expect(modal.getByRole('alert')).toContainText('menos de 1 gramo')
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)

  // CP-40: $1.000 → 83 g, línea por $1.000 exacto (no $996).
  await campoImporte.fill('')
  await teclearHumano(campoImporte, '1000')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('83 g')

  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(3)

  const filaCP40 = page.getByTestId('ticket-item').nth(2)
  await expect(filaCP40).toContainText('0,083 kg')
  await expect(filaCP40).toContainText('$1.000')
  await expect(filaCP40).not.toContainText('$996')
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('3')

  // Verifica los payloads enviados (gramos vs solo importe_centavos en CP-40).
  expect(payloadsPesables).toEqual([
    { producto_id: jamonId, gramos_milesimas: 250 },
    { producto_id: jamonId, importe_centavos: 300_000 },
    { producto_id: jamonId, importe_centavos: 100_000 },
  ])

  // Persistencia tras recargar la página (RF-05): CP-40 sigue siendo 0,083 kg por $1.000 exacto.
  await page.reload()
  await esperarConectada(page)
  const filaRecargada = page.getByTestId('ticket-item').nth(2)
  await expect(filaRecargada).toContainText('0,083 kg')
  await expect(filaRecargada).toContainText('$1.000')
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.000')
  await expect(page.getByTestId('contador-unidades')).toHaveText('3')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
  await limpiarTicketSiExiste(page)
})

// @PC-1 HU-18, RN-21, RF-28, RF-59, RF-60, RF-68, CP-01: contador 4 unidades,
// Supr completo en 1,500 kg, genérico 02 — Pan desde panel con 2*, N* rechazado en pesable.
test('pesables: HU-18 contador 4 unidades, Supr completo en 1,500 kg, 02 — Pan con 2* y N* rechazado en pesable', async ({
  page,
}) => {
  await prepararCajaConJamon(page)
  const campoCodigo = page.locator('#campo-codigo')

  // Coca x3
  await teclearHumano(campoCodigo, '3*')
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('contador-unidades')).toHaveText('3')

  // + Jamón 1,500 kg (1500 g → $18.000) → contador = 4 unidades (HU-18).
  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  const modalPes = page.getByRole('dialog')
  await teclearHumano(modalPes.getByLabel('Gramos'), '1500')
  await page.keyboard.press('Enter')
  await expect(modalPes).toHaveCount(0)

  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-item').nth(1)).toContainText('1,500 kg')
  await expect(page.getByTestId('ticket-item').nth(1)).not.toContainText('x1,500')
  await expect(filaUltimo(page)).toContainText('Jamón cocido')
  await expect(filaUltimo(page)).toContainText('1,500 kg')
  await expect(filaUltimo(page)).toContainText('$12.000 el kilo')
  await expect(page.getByTestId('contador-unidades')).toHaveText('4')
  await expect(page.getByTestId('ticket-total')).toHaveText('$22.500')

  // N* rechazado en pesable por teclado (3*101) y por panel (2* + toque en Jamón).
  const tonosAntes = await tonosError(page)
  await teclearHumano(campoCodigo, '3*101')
  await page.keyboard.press('Enter')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntes)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByRole('alert')).toContainText('multiplicador')
  await expect(page.getByTestId('contador-unidades')).toHaveText('4')
  await page.keyboard.press('Escape')

  await page.keyboard.press('Alt+2')
  await teclearHumano(campoCodigo, '2*')
  await expect(page.getByTestId('multiplicador-activo')).toHaveText('2×')
  const tonosAntesPanel = await tonosError(page)
  await page.getByTestId('panel-lateral').getByRole('tabpanel').getByRole('button', { name: /Jamón cocido/ }).click()
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntesPanel)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByRole('alert')).toContainText('multiplicador')
  await page.keyboard.press('Escape')

  // Supr borra 1,500 kg completo de una sola vez (RN-21).
  // T-DIS-05: sin selección a la vista, Supr actúa sobre el último agregado.
  await expect(page.getByTestId('ticket-item').nth(1)).toHaveAttribute('data-ultimo', 'true')
  await page.keyboard.press('Delete')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('contador-unidades')).toHaveText('3')
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')

  // Genérico 02 — Pan desde pestaña Panadería (Alt+3) respetando 2*.
  await teclearHumano(campoCodigo, '2*')
  await expect(page.getByTestId('multiplicador-activo')).toHaveText('2×')
  await page.keyboard.press('Alt+3')
  const panel = page.getByTestId('panel-lateral')
  await expect(panel.getByRole('tab', { name: /Panadería/ })).toHaveAttribute('aria-selected', 'true')
  await panel.getByRole('tabpanel').getByRole('button', { name: /Pan.*Importe libre\s*02/ }).click()

  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  await expect(modalGen.getByRole('heading')).toHaveText('Pan Importe libre')
  await expect(modalGen.getByLabel('Cantidad')).toHaveValue('2')
  await teclearHumano(modalGen.getByLabel('Importe'), '1500')
  await page.keyboard.press('Enter')
  await expect(modalGen).toHaveCount(0)

  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-item').nth(1)).toContainText('Pan')
  await expect(page.getByTestId('ticket-item').nth(1).getByTestId('item-cantidad')).toHaveText('2')
  await expect(page.getByTestId('ticket-item').nth(1)).toContainText('$3.000')
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.500')
  await expect(campoCodigo).toBeFocused()

  await limpiarTicketSiExiste(page)
})

// RF-27, RF-63, CP-46, RNF-16: Más usados (Alt+1) con NORMAL sin código y dado de baja
// deshabilitado, > 5 pestañas por categoría y preservación de foco.
test('pesables: Más usados (Alt+1) con NORMAL sin código y baja deshabilitada, y > 5 pestañas', async ({ page }) => {
  await prepararCajaConJamon(page)

  // Creamos productos y categorías reales para tener > 5 pestañas y validar POST /api/caja/ticket/productos.
  const hieloId = await asegurarNormalSinCodigo(page, 'Hielo 2 kg', 100_000)
  const bajaId = await asegurarPesable(page, 'Salame baja', 109, 900_000, 'Fiambrería')
  await darDeBajaProducto(page, bajaId)

  await asegurarCategoriaAlmacen(page, 'Bebidas y Copetín')
  await asegurarCategoriaAlmacen(page, 'Rotisería')
  const aceitunasId = await asegurarPesable(page, 'Aceitunas', 191, 650_000, 'Bebidas y Copetín')
  // PLU 191 y 193: otras specs toman PLU al azar entre 200 y 398 (y compras el 350); en la misma parte de la e2e,
  // asegurarPesable devolvía ese otro producto.
  const polloId = await asegurarPesable(page, 'Pollo arrollado', 193, 900_000, 'Rotisería')

  // El snapshot de Más usados se fija al abrir el turno (antes de estos productos).
  // Enriquecemos la respuesta real del backend en este test para ejercitar NORMAL sin código + inactivo en Alt+1.
  await page.route('**/api/caja/panel', async (route) => {
    const resp = await route.fetch()
    const json = (await resp.json()) as {
      turno_id: number
      mas_usados: Array<Record<string, unknown>>
      categorias: Array<Record<string, unknown>>
    }
    json.mas_usados.push(
      {
        posicion: json.mas_usados.length + 1,
        producto_id: hieloId,
        nombre: 'Hielo 2 kg',
        tipo: 'NORMAL',
        codigo_generico: null,
        plu: null,
        precio_venta_centavos: 100_000,
        precio_kg_centavos: null,
        categoria_id: 1,
        categoria_nombre: 'General',
        rubro_id: 1,
        rubro_nombre: 'Almacén',
        activo: true,
      },
      {
        posicion: json.mas_usados.length + 2,
        producto_id: bajaId,
        nombre: 'Salame baja',
        tipo: 'PESABLE',
        codigo_generico: null,
        plu: 109,
        precio_venta_centavos: null,
        precio_kg_centavos: 900_000,
        categoria_id: 3,
        categoria_nombre: 'Fiambrería',
        rubro_id: 2,
        rubro_nombre: 'Fiambrería',
        activo: false,
      },
    )
    await route.fulfill({ status: resp.status(), contentType: 'application/json', body: JSON.stringify(json) })
  })

  try {
    await page.reload()
    const panel = page.getByTestId('panel-lateral')
    await expect(panel).toBeVisible()

    // T-DIS-07 D1: las píldoras son rubros, no categorías. Más usados (Alt+1), Fiambrería (Alt+2), Panadería (Alt+3),
    // Verdulería (Alt+4) y Almacén (Alt+5); «Bebidas y Copetín» y «Rotisería» (categorías del rubro Almacén) van dentro de Almacén.
    const tabs = panel.getByRole('tab')
    // Hay más categorías (siete píldoras de categoría) que rubros: se ven 5 píldoras, no 7.
    await expect(tabs).toHaveCount(5)
    await expect(panel.getByRole('tab', { name: /Bebidas y Copetín|Rotisería/ })).toHaveCount(0)
    await expect(tabs.nth(0)).toContainText('Más usados')
    await expect(tabs.nth(0)).toContainText('1')
    await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
    await expect(tabs.nth(1)).toContainText('Fiambrería')
    await expect(tabs.nth(1)).toContainText('2')
    await expect(tabs.nth(2)).toContainText('Panadería')
    await expect(tabs.nth(2)).toContainText('3')
    await expect(tabs.nth(3)).toContainText('Verdulería')
    await expect(tabs.nth(3)).toContainText('4')
    await expect(tabs.nth(4)).toContainText('Almacén')
    await expect(tabs.nth(4)).toContainText('5')
    await expect(panel.getByRole('tab', { name: /Bebidas y Copetín|Rotisería/ })).toHaveCount(0)

    // En Más usados: el dado de baja está deshabilitado y el NORMAL sin código agrega respetando N*.
    const btnBaja = panel.getByRole('tabpanel').getByRole('button', { name: /Salame baja/ })
    await expect(btnBaja).toBeDisabled()
    const btnHielo = panel.getByRole('tabpanel').getByRole('button', { name: /Hielo 2 kg/ })
    await expect(btnHielo).toBeEnabled()
    await expect(btnHielo).toContainText('$1.000')

    const campoCodigo = page.locator('#campo-codigo')
    await teclearHumano(campoCodigo, '2*')
    await btnHielo.click()
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await expect(page.getByTestId('ticket-item').first()).toContainText('Hielo 2 kg')
    await expect(page.getByTestId('ticket-item').first().getByTestId('item-cantidad')).toHaveText('2')
    await expect(page.getByTestId('ticket-total')).toHaveText('$2.000')
    await expect(campoCodigo).toBeFocused()

    // Alt+5 elige Almacén, que reúne las categorías del rubro (Aceitunas y Pollo arrollado); Alt+1 vuelve a Más usados.
    await page.keyboard.press('Alt+5')
    await expect(tabs.nth(4)).toHaveAttribute('aria-selected', 'true')
    await expect(campoCodigo).toBeFocused()
    await expect(panel.getByRole('tabpanel').getByRole('button', { name: /Aceitunas/ })).toContainText('191')
    await expect(panel.getByRole('tabpanel').getByRole('button', { name: /Pollo arrollado/ })).toContainText('193')
    await tabs.nth(2).click()
    await expect(tabs.nth(2)).toHaveAttribute('aria-selected', 'true')
    await tabs.nth(4).click()
    await expect(tabs.nth(4)).toHaveAttribute('aria-selected', 'true')
    await expect(tabs.nth(2)).toHaveAttribute('aria-selected', 'false')

    // En modo Búsqueda, Alt+2 no cambia la pestaña activa.
    await page.keyboard.press('m')
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Búsqueda')
    await page.keyboard.press('Alt+2')
    await expect(tabs.nth(4)).toHaveAttribute('aria-selected', 'true')
    await page.keyboard.press('Escape')

    await page.keyboard.press('Alt+1')
    await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
  } finally {
    await page.unroute('**/api/caja/panel')
    await limpiarTicketSiExiste(page)
    await darDeBajaProducto(page, hieloId)
    await darDeBajaProducto(page, aceitunasId)
    await darDeBajaProducto(page, polloId)
  }
})

// Regresión F4 Ronda 1 (T-PC1-12):
//   - Pesable con precio_kg_centavos = 0 muestra "Sin precio/kg" y al tocarlo o consultarlo
//     avisa "Ese pesable no tiene precio por kilo cargado." sin abrir modal ni errores de consola.
//   - Venta por importe > 1.000 kg (15.000.000 -> 1.250,000 kg) alineada con backend.
//   - Badges <kbd> del panel tomados de config/atajos.json (teclaDe).
test('pesables: regresión precio/kg = 0 sin modal ni errores, importe > 1.000 kg y badges desde mapa', async ({
  page,
}) => {
  const erroresConsola: string[] = []
  const erroresPagina: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') erroresConsola.push(m.text())
  })
  page.on('pageerror', (e) => erroresPagina.push(String(e)))

  await prepararCajaConJamon(page)
  const sinPrecioId = await asegurarPesable(page, 'Queso sin precio', 108, 0, 'Fiambrería')

  try {
    await page.reload()
    const panel = page.getByTestId('panel-lateral')
    await expect(panel).toBeVisible()
    // Tras el reload el panel se ve antes de que la caja escuche las teclas: en el CI
    // (más lento) el primer Alt+2 se perdía. Se repite hasta que la pestaña queda elegida.
    const fiambreria = panel.getByRole('tab').nth(1)
    await expect(async () => {
      await page.keyboard.press('Alt+2')
      await expect(fiambreria).toHaveAttribute('aria-selected', 'true', { timeout: 1000 })
    }).toPass()

    const btnSinPrecio = panel.getByRole('tabpanel').getByRole('button', { name: /Queso sin precio/ })
    await expect(btnSinPrecio).toContainText('108')
    await expect(btnSinPrecio).toContainText('Sin precio por kilo')
    await expect(btnSinPrecio).not.toContainText('$0 el kilo')
    await expect(btnSinPrecio).not.toContainText('$0 / 100 g')

    // Al tocar el pesable sin precio/kg: sonido de error + aviso, sin abrir ModalPesable.
    const tonosAntes = await tonosError(page)
    await btnSinPrecio.click()
    await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntes)
    await expect(page.getByRole('alert')).toContainText('Ese pesable no tiene precio por kilo cargado.')
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(page.locator('#campo-codigo')).toBeFocused()
    await page.keyboard.press('Escape')

    // Venta por importe > 1.000 kg (15.000.000 a $12.000/kg = 1.250,000 kg) alineada con backend.
    await teclearHumano(page.locator('#campo-codigo'), '101')
    await page.keyboard.press('Enter')
    const modal = page.getByRole('dialog')
    await expect(modal).toBeVisible()
    await page.keyboard.press('Tab')
    await teclearHumano(modal.getByLabel('Importe'), '15000000')
    await expect(modal.getByTestId('vista-previa-pesable')).toContainText('1250,000 kg')
    await page.keyboard.press('Enter')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    await expect(page.getByTestId('ticket-total')).toHaveText('$15.000.000')
    await limpiarTicketSiExiste(page)

    // Badges <kbd> del panel siguen el mapa de /api/caja/teclado (config/atajos.json).
    await page.route('**/api/caja/teclado', async (route) => {
      const resp = await route.fetch()
      const json = (await resp.json()) as {
        atajos: Array<{ accion: string; tecla: string }>
      }
      for (const a of json.atajos) {
        if (a.accion === 'panel_pestana_1') a.tecla = 'Alt+8'
        if (a.accion === 'panel_pestana_2') a.tecla = 'Alt+9'
      }
      await route.fulfill({ status: resp.status(), contentType: 'application/json', body: JSON.stringify(json) })
    })
    await page.reload()
    const tabs = page.getByTestId('panel-lateral').getByRole('tab')
    await expect(tabs.nth(0)).toContainText(/8$/) // la pestaña muestra solo el dígito: se usa con Alt (C-Venta-con-Alt)
    await expect(tabs.nth(1)).toContainText(/9$/)
    await page.unroute('**/api/caja/teclado')

    expect(erroresConsola).toEqual([])

    // También al ingresar PLU 108 por teclado (backend responde 409 pesable_sin_precio): aviso sin modal ni errores de página.
    const tonosTeclado = await tonosError(page)
    await teclearHumano(page.locator('#campo-codigo'), '108')
    await page.keyboard.press('Enter')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosTeclado)
    await expect(page.getByRole('alert')).toContainText('Ese pesable no tiene precio por kilo cargado.')
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await page.keyboard.press('Escape')

    expect(erroresPagina).toEqual([])
  } finally {
    await page.unroute('**/api/caja/teclado')
    await limpiarTicketSiExiste(page)
    await darDeBajaProducto(page, sinPrecioId)
  }
})

// RF-29, RF-63, RN-06 (auditoría M1): al cambiar de pestaña, lo que se teclea reemplaza el valor calculado.
test('pesables: al cambiar de pestaña lo que se teclea reemplaza el valor calculado', async ({ page }) => {
  await prepararCajaConJamon(page)
  await teclearHumano(page.locator('#campo-codigo'), '101')
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  const campoGramos = modal.getByLabel('Gramos')
  const campoImporte = modal.getByLabel('Importe')
  const vista = modal.getByTestId('vista-previa-pesable')
  await expect(campoGramos).toBeFocused()

  // «250 g» y «mejor dame $2.000»: Tab y 2000, sin borrar los $3.000 calculados.
  await modal.getByTestId('atajo-valor').filter({ hasText: '250 g' }).click()
  await page.keyboard.press('Tab')
  await expect(campoImporte).toBeFocused()
  await expect(campoImporte).toHaveValue('$3.000')
  await teclearHumano(campoImporte, '2000')
  await expect(campoImporte).toHaveValue('$2.000')
  await expect(vista).toHaveText('167 g')

  // De vuelta a gramos, con el mouse: también reemplaza.
  await modal.getByRole('tab', { name: 'Por peso' }).click()
  await expect(campoGramos).toBeFocused()
  await expect(campoGramos).toHaveValue('167')
  await teclearHumano(campoGramos, '500')
  await expect(campoGramos).toHaveValue('500')
  await expect(vista).toHaveText('$6.000')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})

// RN-15, RF-31, RF-27, CP-46, RNF-16: ráfaga del lector dentro de ModalPesable
// se ignora con sonido y aviso; ayuda H muestra Alt+1..Alt+5 habilitadas.
test('pesables: RN-15 lector en ModalPesable, ayuda H con Alt+1..Alt+5 habilitadas y baja final de PLU 101', async ({
  page,
}) => {
  await prepararCajaConJamon(page)
  const campoCodigo = page.locator('#campo-codigo')

  // Abrir ModalPesable con 101 + Enter.
  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  const campoGramos = modal.getByLabel('Gramos')
  const campoImporte = modal.getByLabel('Importe')
  await expect(campoGramos).toBeFocused()

  // Alt+3 con ModalPesable abierto no cambia de pestaña.
  await page.keyboard.press('Alt+3')
  await expect(page.getByTestId('panel-lateral').getByRole('tab').first()).toHaveAttribute('aria-selected', 'true')

  // Ráfaga del lector dentro de ModalPesable → sonido + "Cerrá esta ventana antes de escanear.", sin tocar campo ni ticket.
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText('Cerrá esta ventana antes de escanear.')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(campoGramos).toHaveValue('')
  await expect(campoGramos).toBeFocused()
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  // Tras editar Importe (CP-40: 1000 → 83 g) y pasar a la pestaña Por peso, una ráfaga
  // restaurada conserva ambos campos y ultimoEditado = 'importe' (exacto $1.000).
  await page.keyboard.press('Tab')
  await expect(campoImporte).toBeFocused()
  await teclearHumano(campoImporte, '1000')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('83 g')
  await page.keyboard.press('Tab')
  await expect(campoGramos).toBeFocused()

  const antesCP40 = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText('Cerrá esta ventana antes de escanear.')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antesCP40)
  await expect(campoGramos).toHaveValue('83')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('$1.000')

  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('$1.000')
  await expect(page.getByTestId('ticket-item').first()).not.toContainText('$996')
  await limpiarTicketSiExiste(page)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')

  // Ayuda H muestra Alt+1..Alt+5 habilitadas (CP-46, RNF-16).
  await page.keyboard.press('h')
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  await expect(ayuda).toBeVisible()
  for (let i = 1; i <= 5; i++) {
    const fila = ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="panel_pestana_${i}"]`)
    // T-DIS-04 carril D: las cinco pestañas van en una sola fila «Alt+1…5».
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText('Alt+1…5')
    await expect(fila).not.toContainText('Próximamente')
    await expect(fila).not.toHaveAttribute('aria-disabled', 'true')
  }
  await page.keyboard.press('Escape')
  await expect(ayuda).toHaveCount(0)

  // Baja del PLU 101 al finalizar para no interferir con caja-ticket.spec.ts.
  await darDeBajaPLUs(page, [101])
})

// T-DIS-02 F4 ronda 1 (caja M-4/M-5): en la fila de un pesable, «0,350 kg» (text-3xl) y el importe
// (text-2xl) no se pisan entre sí ni con el nombre ni con la X, a base 16 px (1366) y 20 px (1600).
for (const ancho of [1366, 1600]) {
  test(`pesables: la fila no se pisa a ${ancho} px de ancho`, async ({ page }) => {
    await page.setViewportSize({ width: ancho, height: 800 })
    await prepararCajaConJamon(page)
    for (const gramos of ['350', '99999']) {
      await page.keyboard.press('Alt+2')
      await page.getByTestId('panel-lateral').getByRole('tabpanel').getByRole('button', { name: /Jamón cocido/ }).click()
      const modal = page.getByRole('dialog')
      await teclearHumano(modal.getByLabel('Gramos'), gramos)
      await page.keyboard.press('Enter')
      await expect(modal).toHaveCount(0)
    }
    const filas = page.getByTestId('ticket-item')
    await expect(filas).toHaveCount(2)
    for (let i = 0; i < 2; i++) {
      const fila = filas.nth(i)
      await fila.click() // T-DIS-05: ✕ y + solo en la fila seleccionada
      const cant = await fila.getByTestId('item-cantidad').boundingBox()
      const nombre = await fila.getByTestId('item-nombre').boundingBox()
      const quitar = await fila.getByTestId('quitar-item').boundingBox()
      const importe = await fila.locator('span.text-right').nth(1).boundingBox()
      if (!cant || !nombre || !quitar || !importe) throw new Error('faltan cajas')
      expect(cant.x + cant.width).toBeLessThanOrEqual(nombre.x + 0.5)
      expect(nombre.x + nombre.width).toBeLessThanOrEqual(importe.x + 0.5)
      expect(importe.x + importe.width).toBeLessThanOrEqual(quitar.x + 0.5)
      for (const id of ['item-cantidad']) {
        const desborda = await fila.getByTestId(id).evaluate((e) => e.scrollWidth > e.clientWidth)
        expect(desborda).toBe(false)
      }
      const desbordaImporte = await fila.locator('span.text-right').nth(1).evaluate((e) => e.scrollWidth > e.clientWidth)
      expect(desbordaImporte).toBe(false)
    }
    // El botón de quitar del renglón mide 26 px (C-Venta, pensado para mouse).
    await filas.first().click()
    expect((await filas.first().getByTestId('quitar-item').boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(26)
  })
}
