// RF-01 (ticket y Crear producto ahora), RF-05 (persistencia en SQLite y
// recarga de página), RF-27 (↑/↓, Supr, Esc, Alt+V, N*), RF-28 (genérico 02),
// RF-31 (alerta sonora local sin errores de consola), RF-60 (agrupación no
// consecutiva), RF-68 (contador de unidades y último ítem destacado en grande),
// RN-15 (aislamiento de letras en modal), RN-20 (orden de búsqueda y 100-399),
// RNF-01 (< 300 ms por acción), RNF-03 (offline, sin peticiones externas),
// CP-01, CP-02, @PC-1 HU-01: pruebas E2E Playwright de Caja I. Plan T-PC1-10.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, ModalGenericoImporte.svelte,
// ModalProductoRapido.svelte):
//   - Mantiene data-testid="resumen-turno" visible cuando el turno está abierto.
//   - Campo de código con label "Código" (enfocado con turno abierto).
//   - Lista de ítems en data-testid="ticket-lista"; cada fila con
//     data-testid="ticket-item" y data-seleccionado="true"|"false".
//   - Último ítem destacado en grande: data-testid="item-destacado".
//   - Contador total de unidades: data-testid="contador-unidades".
//   - Total del ticket: data-testid="ticket-total".
//   - Código inexistente: oferta con texto "Ese código no existe." y botón
//     "Crear producto ahora".
//   - ModalGenericoImporte: role="dialog", campo "Importe", vista previa en
//     data-testid="vista-previa-generico", botones "Confirmar (Enter)" y "Cancelar (Esc)".
//   - ModalProductoRapido: role="dialog" con título "Crear producto ahora",
//     campos "Código" (precargado), "Nombre", "Precio de venta", "Categoría"
//     ("General" preseleccionada), "Marca (opcional)", "Costo (opcional)",
//     botones "Confirmar (Enter)" y "Cancelar (Esc)".
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, TXT_CONECTADO, abrirEmparejada, tituloCaja } from './ayudas'

test.describe.configure({ mode: 'serial' })

const EAN_COCA = '7790895000997'
const EAN_INEXISTENTE = '7799999000088'

async function asegurarTurnoAbierto(page: Page): Promise<void> {
  const res = await page.request.get('/api/caja/turno')
  expect(res.status()).toBe(200)
  const data = (await res.json()) as { turno: null | { id: number } }
  if (data.turno === null) {
    const ap = await page.request.post('/api/caja/turno/apertura', {
      headers: { Origin: ORIGEN },
      data: { fondo_fijo_centavos: 2_000_000 },
    })
    expect(ap.status()).toBe(201)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  }
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function limpiarTicketSiExiste(page: Page): Promise<void> {
  for (;;) {
    const r = await page.request.get('/api/caja/ticket')
    if (r.status() !== 200) return
    const data = (await r.json()) as { venta: null | { items: Array<{ id: number }> } }
    if (!data.venta || data.venta.items.length === 0) return
    const item = data.venta.items[0]
    const s = await page.request.post(`/api/caja/ticket/items/${item.id}/supr`, {
      headers: { Origin: ORIGEN },
    })
    expect(s.status()).toBe(200)
  }
}

async function asegurarCocaCola(page: Page): Promise<void> {
  const catsRes = await page.request.get('/api/categorias')
  expect(catsRes.status()).toBe(200)
  const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
  const general = cats.find((c) => c.nombre === 'General') ?? cats[0]

  const prodsRes = await page.request.get('/api/productos')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as Array<{ id: number; nombre: string }>
  const existente = prods.find((p) => p.nombre === 'Coca-Cola 2.25L')
  if (existente) return

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre: 'Coca-Cola 2.25L',
      marca: null,
      categoria_id: general.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: 95_000,
      precio_venta_centavos: 150_000,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  const prod = (await creado.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${prod.id}/codigos`, {
    headers: { Origin: ORIGEN },
    data: {
      codigo: EAN_COCA,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
    },
  })
  expect([201, 409]).toContain(cod.status())
}

// CP-01, RF-01, RF-28, RF-59, RF-60, RF-68, RNF-01, @PC-1 HU-01
test('ticket: CP-01 multiplicador 3*, genérico 02 y agrupación no consecutiva en < 300 ms', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()

  const campoCodigo = page.getByLabel('Código')
  await expect(campoCodigo).toBeVisible()
  await campoCodigo.click()

  // 1) 3* + EAN + Enter
  await campoCodigo.pressSequentially(`3*${EAN_COCA}`)
  const t1 = performance.now()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(performance.now() - t1).toBeLessThan(300)

  // 2) 02 + Enter -> ModalGenericoImporte -> 1500 + Enter
  await campoCodigo.pressSequentially('02')
  await page.keyboard.press('Enter')
  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  const campoImp = modalGen.getByLabel('Importe')
  await expect(campoImp).toBeFocused()
  await campoImp.pressSequentially('1500')
  await expect(modalGen.getByTestId('vista-previa-generico')).toHaveText('$1.500')
  const t2 = performance.now()
  await page.keyboard.press('Enter')
  await expect(modalGen).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  expect(performance.now() - t2).toBeLessThan(300)

  // 3) mismo EAN + Enter -> agrupa en x4 sin crear 3ra fila
  await campoCodigo.pressSequentially(EAN_COCA)
  const t3 = performance.now()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-item').first()).toContainText('$6.000')
  expect(performance.now() - t3).toBeLessThan(300)

  const items = page.getByTestId('ticket-item')
  await expect(items).toHaveCount(2)
  await expect(items.nth(0)).toContainText('Coca-Cola 2.25L')
  await expect(items.nth(0)).toContainText('x4')
  await expect(items.nth(0)).toContainText('$6.000')
  await expect(items.nth(1)).toContainText('Pan')
  await expect(items.nth(1)).toContainText('$1.500')

  await expect(page.getByTestId('item-destacado')).toContainText('Coca-Cola 2.25L')
  await expect(page.getByTestId('item-destacado')).toContainText('$6.000')
  await expect(page.getByTestId('contador-unidades')).toContainText('5')
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.500')
})

// CP-02, RF-01, RF-31, RN-15, RN-20, @PC-1 HU-01
test('ticket: CP-02 código inexistente, alerta sonora, ticket intacto y Crear producto ahora', async ({ page }) => {
  const erroresConsola: string[] = []
  const ajenas: string[] = []
  page.on('console', (m) => {
    const txt = m.text()
    // Chromium loguea automáticamente el 404 esperado de POST /api/caja/ticket/escanear para CP-02.
    if (m.type() === 'error' && !txt.includes('status of 404 (Not Found)')) erroresConsola.push(txt)
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith('ws://127.0.0.1:7171/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()
  await campoCodigo.pressSequentially(EAN_COCA)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Ingresa código inexistente: oferta visible, ticket intacto, audio local sin errores.
  await campoCodigo.pressSequentially(EAN_INEXISTENTE)
  await page.keyboard.press('Enter')
  await expect(page.getByText('Ese código no existe.')).toBeVisible()
  const btnCrear = page.getByRole('button', { name: 'Crear producto ahora' })
  await expect(btnCrear).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Abre modal, prueba cancelar con Esc y luego con Alt+V.
  await btnCrear.click()
  const modal = page.getByRole('dialog', { name: 'Crear producto ahora' })
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel('Código')).toHaveValue(EAN_INEXISTENTE)
  const selectCat = modal.getByLabel('Categoría')
  await expect(selectCat.locator('option:checked')).toHaveText('General')

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await btnCrear.click()
  await expect(modal).toBeVisible()
  await page.keyboard.press('Alt+v')
  await expect(modal).toHaveCount(0)

  // Reabre y tipea letras 'f', 'a', 'm' (modo Modal: no disparan atajos ni alteran ticket).
  await btnCrear.click()
  await expect(modal).toBeVisible()
  const campoNombre = modal.getByLabel('Nombre')
  await campoNombre.click()
  await campoNombre.pressSequentially('Alfajor fam')
  await expect(campoNombre).toHaveValue('Alfajor fam')
  await modal.getByLabel('Precio de venta').fill('800')
  await page.keyboard.press('Enter')

  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-item').nth(1)).toContainText('Alfajor fam')
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.300')
  await expect(page.getByTestId('contador-unidades')).toContainText('2')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
})

// RN-20, RF-01: códigos 100-399 muestran aviso corto cerrable con Esc sin borrar ticket.
test('ticket: código reservado 100-399 avisa próxima versión sin borrar ticket', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()
  await campoCodigo.pressSequentially(EAN_COCA)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await campoCodigo.pressSequentially('101')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('alert')).toContainText('próxima versión')
  await expect(page.getByRole('button', { name: 'Crear producto ahora' })).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

// RF-05, RF-27, RF-68, Sección 5, RNF-03: ↑/↓, Supr y persistencia tras recarga.
test('ticket: ↑/↓, Supr y persistencia tras recarga de página (RF-05)', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()
  await campoCodigo.pressSequentially(`2*${EAN_COCA}`)
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  await campoCodigo.pressSequentially('02')
  await page.keyboard.press('Enter')
  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  await modalGen.getByLabel('Importe').pressSequentially('1500')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')

  const items = page.getByTestId('ticket-item')
  await expect(items).toHaveCount(2)
  // Pan está seleccionado como último agregado; ↑ sube a Coca-Cola.
  await expect(items.nth(1)).toHaveAttribute('data-seleccionado', 'true')
  await page.keyboard.press('ArrowUp')
  await expect(items.nth(0)).toHaveAttribute('data-seleccionado', 'true')
  await expect(items.nth(1)).toHaveAttribute('data-seleccionado', 'false')

  // Supr sobre Coca-Cola x2 → x1.
  await page.keyboard.press('Delete')
  await expect(items.nth(0)).toContainText('x1')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  // ↓ baja a Pan y Supr lo borra.
  await page.keyboard.press('ArrowDown')
  await expect(items.nth(1)).toHaveAttribute('data-seleccionado', 'true')
  await page.keyboard.press('Delete')
  await expect(items).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('contador-unidades')).toContainText('1')

  // Recarga de página: el ticket EnCurso se recupera intacto.
  await page.reload()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Coca-Cola 2.25L')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('contador-unidades')).toContainText('1')

  await limpiarTicketSiExiste(page)
})
