// T-DIS-01 Tanda 0 (caracterización, F6): la protección de ráfaga en ModalCobro.svelte y
// ModalConsultarVentas.svelte en 1c8e6bc. Con un campo ya escrito (50), una ráfaga del lector
// (EAN de 13 dígitos + Enter) no lo pisa: el campo conserva 50, suena un error, el modal sigue
// abierto y no se confirma nada. Campos de ModalCobro: Efectivo recibido, Monto de un 2.º medio y PIN
// (fiado sobre el límite); de ConsultarVentas: Nº de ticket, cantidad, Motivo y PIN. P dentro de
// ConsultarVentas reimprime fuera de un campo y no dentro de uno.
// El camino de restaurarSiRafaga con isTrusted=false no se alcanza con Playwright (sus teclas son de
// confianza): lo cubre rafaga.referencia.test.ts. RN-15 ADR-0013 F6 @PC-1 T-DIS-01.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tonosError, TITULO_COBRO,
  LABEL_PIN, TITULO_VENTAS, ventanaPin,
  pagarRestoCon,
} from './ayudas'
import { abrirDevolucion } from './consultas-d'
import {
  AVISO_COBRO,
  AVISO_MODAL,
  OSC_POR_SONIDO,
  bajaCuenta,
  cajaLista,
  capturarPosts,
  con,
  crearCuenta,
  pausaHumana,
  postsA,
  tecla,
  ticketConCoca,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const dialogoCobro = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const consultar = (page: Page) => page.getByRole('dialog', { name: TITULO_VENTAS })

const CUIT = '20123456786'

let ventaId = 0
let cuentaTransf = 0

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    await asegurarCocaCola(page)
    await limpiarTicketSiExiste(page)
    // Una cuenta de transferencia: sin ella «Sumar otro medio» no suma la transferencia.
    const cuits = await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
    expect([201, 409]).toContain(cuits.status())
    cuentaTransf = await crearCuenta(page, { cuit: CUIT, nombre: `Carac ráfaga ${Date.now()}`, transferencia: true }, PIN_E2E)
    // Una venta en efectivo para abrir su detalle en Consultar ventas.
    const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN_COCA, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
    expect(e.status(), await e.text()).toBe(200)
    const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 150_000, efectivo_recibido_centavos: 150_000 }], imprimir: false }))
    expect(c.status(), await c.text()).toBe(200)
    ventaId = ((await c.json()) as { venta: { id: number } }).venta.id
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
    await bajaCuenta(page, cuentaTransf, PIN_E2E)
  } finally {
    await page.close()
  }
})

/** Escribe 50 a mano, lanza la ráfaga y verifica que el campo conserva 50 y suena un error. */
async function afirmarRafaga(page: Page, campo: Locator, aviso: string, esperado = '50'): Promise<void> {
  const posts = capturarPosts(page)
  await campo.focus()
  await campo.fill('50')
  await expect(campo).toHaveValue(esperado)
  await pausaHumana(page)
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(aviso)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(campo).toHaveValue(esperado)
  expect(posts.filter((p) => /\/(cobrar|devoluciones)$/.test(p.ruta))).toEqual([])
  expect(postsA(posts, '/api/caja/ticket/escanear')).toEqual([])
}

// --- ModalCobro ---

test('ráfaga: ModalCobro conserva el efectivo recibido', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  await page.getByTestId('boton-cobrar').click()
  await dialogoCobro(page).getByTestId('medio-efectivo').click()
  await afirmarRafaga(page, dialogoCobro(page).locator('[data-campo="recibido"]'), AVISO_COBRO, '$50') // T-DIS-05: «Recibido» se ve con formato
  await expect(dialogoCobro(page)).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
})

test('ráfaga: ModalCobro conserva el monto de un segundo medio', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  await page.getByTestId('boton-cobrar').click()
  await dialogoCobro(page).getByTestId('medio-efectivo').click()
  // Lienzo 00f4: el mixto desde Efectivo se arma con «resto con…» (no hay «Pagar solo una parte» en Efectivo).
  await dialogoCobro(page).locator('[data-campo="recibido"]').fill('500')
  await pagarRestoCon(dialogoCobro(page), 'transferencia')
  await afirmarRafaga(page, dialogoCobro(page).getByTestId('tramo-cobro').nth(1).locator('[data-campo="monto"]'), AVISO_COBRO)
  await expect(dialogoCobro(page)).toBeVisible()
})

test('ráfaga: ModalCobro conserva el PIN del Dueño del fiado sobre el límite', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const c = await page.request.post('/api/clientes', con({ nombre: `Carac ráfaga ${Date.now()}`, telefono: null, doc_nro: null, limite_centavos: 10_000, saldo_inicial_centavos: 0 }))
  expect(c.status(), await c.text()).toBe(201)
  const clienteId = ((await c.json()) as { cliente: { id: number } }).cliente.id
  const a = await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: clienteId }))
  expect(a.status(), await a.text()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.getByTestId('boton-cobrar').click()
  await dialogoCobro(page).getByTestId('medio-fiado').click()
  await dialogoCobro(page).getByTestId('boton-confirmar-cobro').click()
  await expect(dialogoCobro(page).getByTestId('cobro-pin')).toBeVisible()
  await afirmarRafaga(page, dialogoCobro(page).locator('#cobro-pin-input'), AVISO_COBRO)
  await expect(dialogoCobro(page)).toBeVisible()
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
})

// --- ModalConsultarVentas ---

async function abrirVenta(page: Page): Promise<Locator> {
  await cajaLista(page)
  await tecla(page, 'Alt+t')
  const modal = consultar(page)
  await expect(modal).toBeVisible()
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${ventaId}"]`).click()
  await expect(modal.getByTestId('venta-detalle')).toBeVisible()
  return modal
}

/** T-DIS-04 carril D: la devolución es una ventana aparte, abierta desde la venta elegida. */
async function abrirDevolucionDeVenta(page: Page): Promise<Locator> {
  await abrirVenta(page)
  return abrirDevolucion(page)
}

test('ráfaga: Consultar ventas conserva el filtro de ticket', async ({ page }) => {
  const modal = await abrirVenta(page)
  await afirmarRafaga(page, modal.getByLabel('Buscar venta'), AVISO_MODAL)
  await expect(modal).toBeVisible()
})

test('ráfaga: Consultar ventas conserva la cantidad a devolver', async ({ page }) => {
  const dev = await abrirDevolucionDeVenta(page)
  const posts = capturarPosts(page)
  const fila = dev.getByTestId('devolucion-item').first()
  await fila.getByRole('button', { name: 'Más', exact: true }).click()
  await expect(fila.getByTestId('devolucion-item-cantidad')).toHaveText('1')
  await pausaHumana(page)
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(fila.getByTestId('devolucion-item-cantidad')).toHaveText('1')
  await expect(dev).toBeVisible()
  expect(posts.filter((p) => /\/(cobrar|devoluciones)$/.test(p.ruta))).toEqual([])
  expect(postsA(posts, '/api/caja/ticket/escanear')).toEqual([])
})

test('ráfaga: Consultar ventas conserva el motivo', async ({ page }) => {
  const dev = await abrirDevolucionDeVenta(page)
  await dev.getByRole('radio', { name: 'Otro', exact: true }).click()
  await afirmarRafaga(page, dev.getByLabel('Otro motivo'), AVISO_MODAL)
})

test('ráfaga: Consultar ventas conserva el PIN del Dueño', async ({ page }) => {
  const dev = await abrirDevolucionDeVenta(page)
  await dev.getByTestId('devolucion-item').first().getByRole('button', { name: 'Más', exact: true }).click()
  await dev.getByRole('radio', { name: 'Se equivocó', exact: true }).click()
  await dev.getByTestId('btn-confirmar-devolucion').click()
  await expect(ventanaPin(page)).toBeVisible()
  await afirmarRafaga(page, ventanaPin(page).getByLabel(LABEL_PIN), AVISO_MODAL)
  await expect(ventanaPin(page)).toBeVisible()
})

// Alt+P reimprime la venta elegida fuera de un campo de texto y no dentro de uno (RF-47).
test('ráfaga: Alt+P en Consultar ventas reimprime fuera de un campo y no dentro de uno', async ({ page }) => {
  const modal = await abrirVenta(page)
  const posts = capturarPosts(page)
  const ruta = `/api/ventas/${ventaId}/reimprimir`

  await modal.getByLabel('Buscar venta').focus()
  await tecla(page, 'p')
  await expect(modal.getByLabel('Buscar venta')).toHaveValue('p')
  expect(postsA(posts, ruta)).toEqual([])

  const desde = leerImpresoraFalsa().length
  await modal.focus()
  await tecla(page, 'Alt+p')
  await expect.poll(() => postsA(posts, ruta).length).toBe(1)
  await expect.poll(() => leerImpresoraFalsa().length, { timeout: 10_000 }).toBeGreaterThan(desde)
})
