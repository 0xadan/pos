// RF-01 (ticket y Crear producto ahora), RF-05 (persistencia en SQLite y
// recarga de página), RF-27 (↑/↓, Supr, Esc, Alt+V, N*), RF-28 (genérico 02),
// RF-31 (alerta sonora local sin errores de consola), RF-60 (agrupación no
// consecutiva), RF-68 (contador de unidades y último ítem destacado en grande),
// RN-15 (aislamiento de letras en modal), RN-20 (orden de búsqueda y 100-399),
// RNF-01 (< 300 ms por acción), RNF-03 (offline, sin peticiones externas),
// CP-01, CP-02, @PC-1 HU-01: pruebas E2E Playwright de Caja I. Plan T-PC1-10.
// T-PC1-11 (regresión, RN-15): los EAN entran con escanearConLector (ráfaga
// de lector) y lo tecleado a mano (3*, 02, 101, 1500, nombres) con
// teclearHumano; las aserciones son las mismas. Las ayudas de datos
// (turno, ticket, Coca-Cola) pasaron a e2e/ayudas.ts.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, ModalGenericoImporte.svelte,
// ModalProductoRapido.svelte):
//   - Mantiene data-testid="resumen-turno" visible cuando el turno está abierto.
//   - Campo de código con label "Código" (enfocado con turno abierto).
//   - Lista de ítems en data-testid="ticket-lista"; cada fila con
//     data-testid="ticket-item" y data-seleccionado="true"|"false".
//   - Último ítem destacado: la fila con data-ultimo="true" (T-DIS-02; ya no hay franja item-destacado).
//   - Contador total de unidades: data-testid="contador-unidades".
//   - Total del ticket: data-testid="ticket-total".
//   - Código inexistente: oferta con texto "Ese código no existe." y botón
//     "Crear producto ahora".
//   - ModalGenericoImporte (T-DIS-04): role="dialog" «Pan Importe libre», campo
//     "Importe" con el formato adentro («$1.500»), botón «Agregar al ticket» y ✕ «Cerrar».
//   - ModalProductoRapido (T-DIS-04): role="dialog" «Producto nuevo», campos
//     «Código leído» (precargado), "Nombre", "Precio", "Categoría" ("General"
//     preseleccionada), botón «Crear y agregar al ticket» y ✕ «Volver a la caja».
import { expect, test } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN, ORIGEN_WS,
  abrirEmparejada,
  filaUltimo,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  esperarConectada, BOTON_CREAR_PRODUCTO, RE_CODIGO_INEXISTENTE,
  LABEL_PRECIO, TITULO_PRODUCTO_NUEVO,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const EAN_INEXISTENTE = '7799999000088'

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
  await teclearHumano(campoCodigo, '3*')
  const t1 = await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(performance.now() - t1).toBeLessThan(300)

  // 2) 02 + Enter -> ModalGenericoImporte -> 1500 + Enter
  await teclearHumano(campoCodigo, '02')
  await page.keyboard.press('Enter')
  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  const campoImp = modalGen.getByLabel('Importe')
  await expect(campoImp).toBeFocused()
  await teclearHumano(campoImp, '1500')
  await expect(campoImp).toHaveValue('1.500') // T-DIS-04: el formato va dentro del campo
  const t2 = performance.now()
  await page.keyboard.press('Enter')
  await expect(modalGen).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  expect(performance.now() - t2).toBeLessThan(300)

  // 3) mismo EAN + Enter -> agrupa en x4 sin crear 3ra fila
  const t3 = await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item').first()).toContainText('$6.000')
  expect(performance.now() - t3).toBeLessThan(300)

  const items = page.getByTestId('ticket-item')
  await expect(items).toHaveCount(2)
  await expect(items.nth(0).getByTestId('item-cantidad')).toHaveText('4')
  await expect(items.nth(0)).toContainText('4')
  await expect(items.nth(0)).toContainText('$6.000')
  await expect(items.nth(1)).toContainText('Pan')
  await expect(items.nth(1)).toContainText('$1.500')

  await expect(filaUltimo(page)).toContainText('Coca-Cola 2.25L')
  await expect(filaUltimo(page)).toContainText('$6.000')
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
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Ingresa código inexistente: oferta visible, ticket intacto, audio local sin errores.
  await escanearConLector(page, EAN_INEXISTENTE)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  const btnCrear = page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })
  await expect(btnCrear).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Abre modal, prueba cancelar con Esc y luego con Alt+V.
  await btnCrear.click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO })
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
  await teclearHumano(campoNombre, 'Alfajor fam')
  await expect(campoNombre).toHaveValue('Alfajor fam')
  await modal.getByLabel(LABEL_PRECIO, { exact: true }).fill('800')
  await page.keyboard.press('Enter')

  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-item').nth(1)).toContainText('Alfajor fam')
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.300')
  await expect(page.getByTestId('contador-unidades')).toContainText('2')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
})

// RN-20, RF-01, RF-59, RF-63, @PC-1 HU-02: PLU 101 y genérico 07 sin cargar muestran aviso
// corto sin alta rápida ni borrar el ticket, cerrable con Esc.
test('ticket: PLU 101 y genérico 07 sin cargar avisan sin alta rápida ni borrar ticket', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)

  // Asegura que no quede ningún pesable activo con PLU 101 antes de consultar 101.
  const prodsRes = await page.request.get('/api/productos?tipo=PESABLE')
  expect(prodsRes.status()).toBe(200)
  const pesables = (await prodsRes.json()) as Array<{ id: number; plu: number | null; activo: boolean }>
  for (const p of pesables) {
    if (p.plu === 101 && p.activo) {
      const baja = await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
      expect(baja.status()).toBe(204)
    }
  }

  await limpiarTicketSiExiste(page)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('alert')).toContainText('No hay un pesable cargado con el PLU 101.')
  await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await teclearHumano(campoCodigo, '07')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('alert')).toContainText('No hay un genérico cargado con el código 07.')
  await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await limpiarTicketSiExiste(page)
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
  await teclearHumano(campoCodigo, '2*')
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  await teclearHumano(campoCodigo, '02')
  await page.keyboard.press('Enter')
  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  await teclearHumano(modalGen.getByLabel('Importe'), '1500')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')

  const items = page.getByTestId('ticket-item')
  await expect(items).toHaveCount(2)
  // T-DIS-05: Pan es el último agregado (amarillo) pero no se ve seleccionado; ↑ sube a Coca-Cola.
  await expect(items.nth(1)).toHaveAttribute('data-ultimo', 'true')
  await expect(items.nth(1)).toHaveAttribute('data-seleccionado', 'false')
  await page.keyboard.press('ArrowUp')
  await expect(items.nth(0)).toHaveAttribute('data-seleccionado', 'true')
  await expect(items.nth(1)).toHaveAttribute('data-seleccionado', 'false')

  // Supr sobre Coca-Cola x2 → x1.
  await page.keyboard.press('Delete')
  // Tanda 2: el renglón elegido de un común muestra el número entre − y + (con 1, «1»).
  await expect(items.nth(0).getByTestId('item-cantidad')).toHaveText('1')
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
  await esperarConectada(page)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('Coca-Cola 2.25L')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('contador-unidades')).toContainText('1')

  await limpiarTicketSiExiste(page)
})

// Auditoría 2026-12-26, U-068: con el aviso de código inexistente a la vista, Enter abre el alta.
test('ticket: Enter con «No encontramos el código…» abre el producto nuevo; con lo escrito, lo manda', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await page.getByLabel('Código').click()

  // Otro código que el de la prueba del alta rápida: aquel ya quedó creado.
  const codigo = '7799999000187'
  await escanearConLector(page, codigo)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO })
  await expect(modal).toHaveCount(0)

  await page.keyboard.press('Enter')
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel('Código')).toHaveValue(codigo)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
})
