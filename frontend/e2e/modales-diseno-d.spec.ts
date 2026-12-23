// T-DIS-04, carril D — consultas y ayuda (Ventas, Devolución, Precio, Etiquetas, Ayuda): los modales como el lienzo
// (docs/tareas/T-DIS-04/01-relevamiento.md §14–18). Archivo del carril D: solo lo edita ese carril. Textos y ayudantes
// en e2e/ayudas.ts (solo lectura para los carriles) y e2e/consultas-d.ts.
// RF-27 RF-30 RF-33 RF-38 RF-47 RF-15 RN-15 RN-21 HU-17 CP-41.
import { expect, test, type Page } from '@playwright/test'
import {
  BOTON_ANULAR_VENTA,
  BOTON_DEVOLVER_PRODUCTOS,
  BOTON_QUITAR_DE_LA_LISTA,
  BOTON_REIMPRIMIR_TICKET_FACTURA,
  contarTonosError,
  LABEL_CODIGO_O_NOMBRE,
  MS_HUMANO,
  NOMBRE_CERRAR_MODAL,
  NOMBRE_DEVOLVER_CON_PIN,
  NOMBRE_IMPRIMIR_ETIQUETAS,
  ORIGEN,
  PILDORAS_PERIODO,
  PLACEHOLDER_BUSCAR_VENTA,
  TEMAS_AYUDA,
  TITULO_AYUDA,
  TITULO_CONSULTOR,
  TITULO_COBRO,
  TITULO_DEVOLUCION,
  TITULO_ETIQUETAS,
  TITULO_VENTAS,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  esperarConectada,
  ingresarPin,
  limpiarTicketSiExiste,
  tonosError,
  ventanaPin,
} from './ayudas'
import { AVISO_MODAL, OSC_POR_SONIDO } from './caracterizacion-ayudas'
import { abrirDevolucion, buscarVenta, confirmarDevolucion, elegirMotivo, modalVentas, sumarDevolucion, ventanaDevolucion } from './consultas-d'

const EAN_A = '7798004400011'
const EAN_B = '7798004400028'
const PROD_A = 'Galletitas Diseño D'
const PROD_B = 'Mermelada Diseño D'
const PROD_PESABLE = 'Queso pesable carril D'

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(t)
}

/** Vende A ×2 y B ×1 en efectivo; devuelve el id y el número de la venta. */
async function vender(page: Page): Promise<{ id: number; numero: number }> {
  for (const c of [EAN_A, EAN_A, EAN_B]) {
    await escanearConLector(page, c)
    await page.waitForTimeout(250)
  }
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.300')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  const resp = page.waitForResponse((r) => r.url().endsWith('/api/caja/ticket/cobrar') && r.request().method() === 'POST')
  for (const t of [' ', 'Alt+1', 'j', 'Enter']) {
    await tecla(page, t)
    if (t === ' ') await expect(cobro).toBeVisible()
  }
  const v = ((await (await resp).json()) as { venta: { id: number; numero_ticket: number } }).venta
  await expect(cobro).toHaveCount(0)
  return { id: v.id, numero: v.numero_ticket }
}

async function abrirVentas(page: Page, ventaId: number): Promise<void> {
  await tecla(page, 'Alt+t')
  await expect(modalVentas(page)).toBeVisible()
  await modalVentas(page).locator(`[data-testid="venta-fila"][data-venta-id="${ventaId}"]`).click()
  await expect(modalVentas(page).getByTestId('venta-detalle')).toBeVisible()
}

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: PROD_A, precioCentavos: 150_000, codigos: [{ codigo: EAN_A }] })
  await asegurarProducto(page, { nombre: PROD_B, precioCentavos: 130_000, codigos: [{ codigo: EAN_B }] })
  await page.reload()
  await esperarConectada(page)
})

test.describe('modales como el lienzo — carril D', () => {
  // RF-33 RF-47 (lienzo Ventas): sin pie, buscador único, píldoras, columnas Medio y Factura y tres botones.
  test('Ventas: tabla con Medio y Factura; un entero busca por número y por importe; $ solo por importe', async ({ page }) => {
    const v = await vender(page)
    await abrirVentas(page, v.id)
    const m = modalVentas(page)
    await expect(m.getByRole('heading', { name: TITULO_VENTAS })).toBeVisible()
    await expect(m.getByPlaceholder(PLACEHOLDER_BUSCAR_VENTA)).toBeVisible()
    for (const p of PILDORAS_PERIODO) await expect(m.getByRole('radio', { name: p, exact: true })).toBeVisible()
    await expect(m.getByRole('button', { name: NOMBRE_CERRAR_MODAL })).toBeVisible()
    await expect(m.locator('footer')).toHaveCount(0)
    await expect(m.getByTestId('ir-facturacion-pendiente')).toBeVisible()
    const fila = m.locator(`[data-testid="venta-fila"][data-venta-id="${v.id}"]`)
    await expect(fila).toContainText(String(v.numero).padStart(4, '0'))
    await expect(fila).toContainText('Efectivo')
    await expect(fila).toContainText('$4.300')
    await expect(fila.getByTestId('venta-fila-factura')).toHaveText('Sin factura')
    await expect(m.getByTestId('venta-detalle')).toContainText('2 artículos')
    for (const b of [BOTON_REIMPRIMIR_TICKET_FACTURA, BOTON_DEVOLVER_PRODUCTOS, BOTON_ANULAR_VENTA]) {
      await expect(m.getByRole('button', { name: b, exact: true })).toBeEnabled()
    }

    const pedidos: URL[] = []
    page.on('request', (r) => {
      const u = new URL(r.url())
      if (u.pathname === '/api/ventas') pedidos.push(u)
    })
    // Entero: dos consultas (número en todas las fechas, importe $4.300 en el período) unidas.
    await buscarVenta(page, '4300')
    await expect(fila).toBeVisible()
    await expect.poll(() => pedidos.length).toBe(2)
    expect(pedidos.map((u) => [u.searchParams.get('numero_ticket'), u.searchParams.get('total_centavos')]).sort()).toEqual([
      [null, '430000'],
      ['4300', null],
    ])
    // Con $: solo importe.
    pedidos.length = 0
    await buscarVenta(page, '$4.300')
    await expect(fila).toBeVisible()
    await expect.poll(() => pedidos.length).toBe(1)
    expect(pedidos[0].searchParams.get('total_centavos')).toBe('430000')
    expect(pedidos[0].searchParams.get('numero_ticket')).toBeNull()
  })

  // RF-38 RN-21 (lienzo Devolución): ventana propia, − / + con tope, «Devolvele $X en efectivo», motivo y PIN.
  test('Devolución: − / + con tope, resumen, motivo en píldoras, PIN en la ventanita y vuelta a Ventas', async ({ page }) => {
    const v = await vender(page)
    await abrirVentas(page, v.id)
    const dev = await abrirDevolucion(page)
    await expect(page.getByRole('dialog', { name: TITULO_DEVOLUCION(v.numero) })).toBeVisible()
    await expect(modalVentas(page)).toHaveCount(0)
    await expect(dev).toContainText('Elegí cuántas unidades vuelven de cada producto.')
    await expect(dev.getByTestId('devolucion-item').filter({ hasText: PROD_A })).toContainText('Compró 2 · $3.000')

    // Esc vuelve a Ventas con la misma venta elegida (no cierra todo).
    await tecla(page, 'Escape')
    await expect(ventanaDevolucion(page)).toHaveCount(0)
    await expect(modalVentas(page).locator(`[data-testid="venta-fila"][data-venta-id="${v.id}"]`)).toHaveAttribute('aria-current', 'true')

    const d = await abrirDevolucion(page)
    await sumarDevolucion(d, PROD_A, 2) // tope: 2
    const filaA = d.getByTestId('devolucion-item').filter({ hasText: PROD_A })
    await expect(filaA.getByTestId('devolucion-item-cantidad')).toHaveText('2')
    await expect(filaA.getByRole('button', { name: 'Más', exact: true })).toBeDisabled()
    await filaA.getByRole('button', { name: 'Menos', exact: true }).click()
    await expect(filaA.getByTestId('devolucion-item-subtotal')).toHaveText('$1.500')
    await expect(d.getByTestId('devolucion-resumen')).toHaveText('Devolvele $1.500 en efectivo.')
    await expect(d.getByTestId('devolucion-resumen')).not.toContainText('cuenta del cliente')
    await expect(d.getByRole('button', { name: NOMBRE_DEVOLVER_CON_PIN })).toHaveText('Devolver $1.500')

    await elegirMotivo(d, 'Se equivocó')
    const post = page.waitForRequest((r) => r.url().endsWith(`/api/ventas/${v.id}/devoluciones`) && r.method() === 'POST')
    await d.getByTestId('btn-confirmar-devolucion').click()
    const vp = ventanaPin(page)
    // T-PC4-02 (cambio a propósito): la ventana del PIN va en una sola línea, sin «Para…».
    await expect(vp).toContainText('Devolver $1.500')
    await expect(vp).not.toContainText('Para devolver')
    await ingresarPin(page)
    const cuerpo = (await post).postDataJSON() as { motivo: string; total: boolean; items: unknown[] }
    expect(cuerpo).toMatchObject({ motivo: 'Se equivocó', total: false })
    expect(cuerpo.items).toHaveLength(1)
    await expect(vp).toHaveCount(0)
    await expect(modalVentas(page).getByText('Devolución registrada por $1.500.')).toBeVisible()
    await expect(modalVentas(page).getByTestId('venta-detalle-estado')).toHaveText('Devuelta parcial')
  })

  // RF-33 (lienzo: «Anular venta»): la ventana con todo al máximo; el pedido sale como devolución total.
  test('Anular venta: todo al máximo y devolución total', async ({ page }) => {
    const v = await vender(page)
    await abrirVentas(page, v.id)
    const d = await abrirDevolucion(page, 'anular')
    await expect(d.getByTestId('devolucion-item').filter({ hasText: PROD_A }).getByTestId('devolucion-item-cantidad')).toHaveText('2')
    await expect(d.getByTestId('btn-confirmar-devolucion')).toHaveText('Devolver $4.300')
    await elegirMotivo(d, 'Vencido o en mal estado')
    const post = page.waitForRequest((r) => r.url().endsWith(`/api/ventas/${v.id}/devoluciones`) && r.method() === 'POST')
    await confirmarDevolucion(page, d)
    expect((await post).postDataJSON()).toMatchObject({ total: true, items: [], motivo: 'Vencido o en mal estado' })
    await expect(modalVentas(page).getByTestId('venta-detalle-estado')).toHaveText('Anulada')
    await expect(modalVentas(page).getByRole('button', { name: BOTON_ANULAR_VENTA, exact: true })).toBeDisabled()
  })

  // RF-33 RN-15 (decisión 10): un pesable se devuelve en parte con el campo de kilos; tope = lo disponible,
  // importe con la cuenta del dominio y la lectura del lector en el campo se deshace con error. En efectivo, sin NC.
  test('Devolución parcial de un pesable: 0,250 kg de 0,500 kg', async ({ page }) => {
    const quesoId = await asegurarProducto(page, { nombre: PROD_PESABLE, tipo: 'PESABLE', categoria: 'Fiambrería', plu: 378, precioKgCentavos: 999_900 })
    await contarTonosError(page)
    const r = await page.request.post('/api/caja/ticket/pesables', { headers: { Origin: ORIGEN }, data: { producto_id: quesoId, gramos_milesimas: 500 } })
    expect(r.status(), await r.text()).toBeLessThan(300)
    await page.reload()
    await esperarConectada(page)
    await expect(page.getByTestId('ticket-total')).toHaveText('$4.999,50')
    const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
    const resp = page.waitForResponse((x) => x.url().endsWith('/api/caja/ticket/cobrar') && x.request().method() === 'POST')
    for (const t of [' ', 'Alt+1', 'j', 'Enter']) {
      await tecla(page, t)
      if (t === ' ') await expect(cobro).toBeVisible()
    }
    const v = ((await (await resp).json()) as { venta: { id: number; numero_ticket: number } }).venta
    await expect(cobro).toHaveCount(0)

    await abrirVentas(page, v.id)
    const d = await abrirDevolucion(page)
    const fila = d.getByTestId('devolucion-item').filter({ hasText: PROD_PESABLE })
    await expect(fila).toContainText('Compró 0,500 kg · $4.999,50')
    await expect(fila.getByRole('button', { name: 'Más', exact: true })).toHaveCount(0)
    const kilos = fila.getByRole('textbox', { name: `Kilos de ${PROD_PESABLE}` })
    expect((await kilos.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(44)

    // Tope: más de lo comprado no pasa.
    await kilos.fill('0,6')
    await elegirMotivo(d, 'Se equivocó')
    await d.getByTestId('btn-confirmar-devolucion').click()
    await expect(d.getByRole('alert')).toHaveText('Podés devolver hasta 0,500 kg.')
    await expect(ventanaPin(page)).toHaveCount(0)

    await kilos.fill('0,25')
    await expect(fila.getByTestId('devolucion-item-subtotal')).toHaveText('$2.499,75')
    await expect(d.getByTestId('devolucion-resumen')).toHaveText('Devolvele $2.499,75 en efectivo.')
    await expect(d.getByTestId('btn-confirmar-devolucion')).toHaveText('Devolver $2.499,75')

    // RN-15: la lectura en el campo de kilos no lo cambia.
    await kilos.focus()
    await page.waitForTimeout(MS_HUMANO)
    const tonos = await tonosError(page)
    await escanearConLector(page, EAN_A)
    await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
    await expect.poll(() => tonosError(page)).toBe(tonos + OSC_POR_SONIDO)
    await expect(kilos).toHaveValue('0,25')
    await expect(d).toBeVisible()

    const post = page.waitForRequest((x) => x.url().endsWith(`/api/ventas/${v.id}/devoluciones`) && x.method() === 'POST')
    await confirmarDevolucion(page, d)
    const cuerpo = (await post).postDataJSON() as { total: boolean; items: Array<{ cantidad_milesimas: number }> }
    expect(cuerpo.total).toBe(false)
    expect(cuerpo.items.map((i) => i.cantidad_milesimas)).toEqual([250])
    await expect(modalVentas(page).getByText('Devolución registrada por $2.499,75.')).toBeVisible()
    await expect(modalVentas(page).getByTestId('venta-detalle-estado')).toHaveText('Devuelta parcial')

    // Queda 0,250 kg: el tope baja.
    const d2 = await abrirDevolucion(page)
    const fila2 = d2.getByTestId('devolucion-item').filter({ hasText: PROD_PESABLE })
    await expect(fila2).toContainText('Compró 0,500 kg · quedan 0,250 kg')
    // Baja al terminar: los paneles de otras specs no lo esperan.
    expect((await page.request.post(`/api/productos/${quesoId}/baja`, { headers: { Origin: ORIGEN } })).status()).toBeLessThan(300)
  })

  // RF-30 RN-15 (lienzo Precio): «Código o nombre»; por nombre con varios resultados, una lista para elegir;
  // la lectura llena el campo y consulta.
  test('Precio: por código, por nombre (lista) y por lectura', async ({ page }) => {
    await tecla(page, 'v')
    const m = page.getByRole('dialog', { name: TITULO_CONSULTOR })
    const campo = m.getByLabel(LABEL_CODIGO_O_NOMBRE)
    await expect(campo).toBeFocused()
    await page.keyboard.type('Diseño D', { delay: MS_HUMANO })
    await tecla(page, 'Enter')
    const lista = m.getByTestId('consultor-opcion')
    // La búsqueda es tolerante (RF-87): «D» alcanza como prefijo de «diseño», así que un producto de otra spec
    // («Fiado diseño CC») también aparece. Se pide que estén los dos de esta spec, no que sean los únicos.
    await expect(lista.filter({ hasText: PROD_A })).toHaveCount(1)
    await expect(lista.filter({ hasText: PROD_B })).toHaveCount(1)
    await lista.filter({ hasText: PROD_B }).click()
    await expect(m.getByTestId('ficha-consultor')).toContainText(PROD_B)
    await expect(m.getByTestId('ficha-consultor')).toContainText('$1.300')
    await expect(m).toContainText('Consultar no lo suma al ticket.')

    await campo.fill('')
    await page.keyboard.type('Mermelada Dise', { delay: MS_HUMANO })
    await tecla(page, 'Enter')
    await expect(m.getByTestId('ficha-consultor')).toContainText('$1.300')
    await expect(lista).toHaveCount(0)

    await escanearConLector(page, EAN_A)
    await expect(campo).toHaveValue(EAN_A)
    await expect(m.getByTestId('ficha-consultor')).toContainText(PROD_A)
    await expect(m.getByTestId('ficha-consultor')).toContainText('$1.500')
    await expect(page.getByTestId('ticket-item')).toHaveCount(0)

    await m.getByRole('button', { name: NOMBRE_CERRAR_MODAL }).click()
    await expect(m).toHaveCount(0)
  })

  // RF-15 (lienzo Etiquetas): precio nuevo, «Quitar de la lista» sobre las tildadas, «Imprimir N etiquetas».
  test('Etiquetas: lectura suma, precio a la derecha, quitar las tildadas', async ({ page }) => {
    // Cola vacía para empezar.
    const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
    for (const e of (await r.json()) as Array<{ id: number }>) {
      await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })
    }
    await tecla(page, 'Alt+e')
    // T-DIS-18: Alt+E lleva a la pantalla «Etiquetas» (pestaña «Etiquetas»).
    await expect(page).toHaveURL(/#\/etiquetas$/)
    const m = page.getByTestId('pestana-etiquetas')
    await expect(m).toBeVisible()
    await expect(page.getByRole('heading', { name: TITULO_ETIQUETAS, level: 1 })).toBeVisible()
    await escanearConLector(page, EAN_A)
    await escanearConLector(page, EAN_B)
    const filas = m.getByTestId('etiqueta-pendiente')
    await expect(filas).toHaveCount(2)
    await expect(filas.filter({ hasText: PROD_A })).toContainText('$1.500')
    await expect(m.getByRole('button', { name: NOMBRE_IMPRIMIR_ETIQUETAS })).toHaveText('Imprimir 2 etiquetas')
    await filas.filter({ hasText: PROD_B }).getByRole('checkbox').uncheck()
    await expect(m.getByRole('button', { name: NOMBRE_IMPRIMIR_ETIQUETAS })).toHaveText('Imprimir 1 etiqueta')
    await m.getByRole('button', { name: BOTON_QUITAR_DE_LA_LISTA, exact: true }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Quitar', exact: true }).click()
    await expect(filas).toHaveCount(1)
    await expect(filas).toContainText(PROD_B)
  })

  // RF-27 (lienzo Ayuda): cuatro columnas por tema; las de etapas posteriores en gris con su etapa.
  test('Ayuda: cuatro columnas por tema y teclas futuras deshabilitadas', async ({ page }) => {
    await tecla(page, 'h')
    const m = page.getByRole('dialog', { name: TITULO_AYUDA })
    await expect(m).toBeVisible()
    for (const t of TEMAS_AYUDA) await expect(m.getByRole('heading', { name: t, exact: true })).toBeVisible()
    const usuario = m.locator('[data-testid="ayuda-fila"][data-accion="cambiar_usuario"]')
    // T-PC4-02 (cambio a propósito): U habilitada; Stock (Alt+S, T-PC6-04) también.
    await expect(usuario).toHaveText(/Cambiar usuario\s*U/)
    await expect(usuario).not.toHaveAttribute('aria-disabled', 'true')
    const stock = m.locator('[data-testid="ayuda-fila"][data-accion="stock_articulo"]')
    await expect(stock).toHaveText(/Stock\s*Alt\+S/)
    await expect(stock).not.toHaveAttribute('aria-disabled', 'true')
    await expect(m.locator('[data-testid="ayuda-fila"][data-acciones="linea_anterior linea_siguiente"]')).toContainText('↑ ↓')
    await expect(m.locator('[data-testid="ayuda-fila"][data-accion="cobrar"]')).toHaveText(/Cobrar\s*Espacio/)
    await expect(m.getByTestId('ayuda-fija')).toHaveCount(8)
    // Sin scroll a 1366×768.
    const cuerpo = m.getByTestId('ayuda-cuerpo')
    expect(await cuerpo.evaluate((e) => e.scrollHeight <= e.clientHeight)).toBe(true)
    await tecla(page, 'h')
    await expect(m).toHaveCount(0)
  })
})
