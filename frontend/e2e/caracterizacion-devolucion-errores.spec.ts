// T-DIS-01 Tanda 0 (caracterización, F5): los mensajes de error de confirmarDevolucion() en
// ModalConsultarVentas.svelte en 1c8e6bc, con la venta de 2 ítems ($4.000 y $6.000) cobrada con
// 2 transferencias de cuentas distintas del CUIT facturable (cada una con su factura). Cada caso:
// mensaje exacto, un tono de error, ningún POST a /api/ventas/<id>/devoluciones, la ventana sigue
// abierta y no se pide el PIN. T-DIS-04 (lienzo Devolución): ventana propia con − / + (sin cantidades
// inválidas), motivo en píldoras y PIN en la ventanita. Orden: cantidades > factura > motivo > PIN.
// El bloqueo por factura en trámite no es alcanzable por clic (lo cubre nota-credito.spec.ts).
// RF-38 CP-11 RN-21 F5 @PC-3 HU-17 T-DIS-01.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  esperarFacturasConCae,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
  ingresarPin,
  tonosError,
  ventanaPin,
} from './ayudas'
import { abrirDevolucion, elegirMotivo, sumarDevolucion } from './consultas-d'
import {
  OSC_POR_SONIDO,
  bajaCuenta,
  cajaLista,
  capturarPosts,
  con,
  crearCuenta,
  pausaHumana,
  postsA,
  tecla,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const EAN_YERBA = '7798003099017'
const EAN_ACEITE = '7798003099024'
const YERBA = 'Yerba carac devolución 4000'
const ACEITE = 'Aceite carac devolución 6000'

let ventaId = 0
let facturaYerba = 0
const cuentas: number[] = []

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    await limpiarTicketSiExiste(page)
    await prepararCuitFacturable(page)
    const a = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac devolución A ${Date.now()}`, transferencia: true }, PIN_E2E)
    const b = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac devolución B ${Date.now()}`, transferencia: true }, PIN_E2E)
    cuentas.push(a, b)
    await asegurarProducto(page, { nombre: YERBA, precioCentavos: 400_000, codigos: [{ codigo: EAN_YERBA }] })
    await asegurarProducto(page, { nombre: ACEITE, precioCentavos: 600_000, codigos: [{ codigo: EAN_ACEITE }] })
    for (const ean of [EAN_YERBA, EAN_ACEITE]) {
      const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
      expect(e.status(), await e.text()).toBe(200)
    }
    const c = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({
        pagos: [
          { medio: 'TRANSFERENCIA', monto_centavos: 400_000, cuenta_cobro_id: a },
          { medio: 'TRANSFERENCIA', monto_centavos: 600_000, cuenta_cobro_id: b },
        ],
        imprimir: false,
      }),
    )
    expect(c.status(), await c.text()).toBe(200)
    ventaId = ((await c.json()) as { venta: { id: number } }).venta.id
    await esperarFacturasConCae(page, ventaId, 2)
    const r = await page.request.get(`/api/fiscal/comprobantes?venta_id=${ventaId}`)
    const facs = (await r.json()) as Array<{ id: number; tipo_cbte: number; monto_centavos: number }>
    facturaYerba = facs.find((f) => f.tipo_cbte === 11 && f.monto_centavos === 400_000)!.id
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    for (const id of cuentas) await bajaCuenta(page, id, PIN_E2E)
  } finally {
    await page.close()
  }
})

/** Caja lista, venta sembrada elegida en Consultar ventas (Alt+T) y su ventana de devolución abierta. */
async function abrirDetalle(page: Page): Promise<Locator> {
  await cajaLista(page)
  await tecla(page, 'Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modal).toBeVisible()
  await modal.locator(`[data-testid="venta-fila"][data-venta-id="${ventaId}"]`).click()
  const dev = await abrirDevolucion(page)
  await expect(dev.getByTestId('devolucion-item')).toHaveCount(2)
  return dev
}

/** Confirma la devolución y verifica mensaje, sonido, ninguna ventanita de PIN, ningún POST, la ventana abierta y el foco. */
async function afirmarFalla(page: Page, dev: Locator, mensaje: string, foco: Locator | null): Promise<void> {
  const posts = capturarPosts(page)
  const antes = await tonosError(page)
  await pausaHumana(page)
  await dev.getByTestId('btn-confirmar-devolucion').click()
  await expect(dev.getByRole('alert').first()).toHaveText(mensaje)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(dev).toBeVisible()
  await expect(ventanaPin(page)).toHaveCount(0)
  expect(postsA(posts, `/api/ventas/${ventaId}/devoluciones`)).toEqual([])
  if (foco !== null) await expect(foco).toBeFocused()
}

test('devolución errores: sin cantidades', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await afirmarFalla(page, dev, 'Elegí con + qué productos vuelven.', null)
})

// T-DIS-04: con − / + no hay cantidades inválidas ni mayores a lo disponible: + se apaga en el tope.
test('devolución errores: + no pasa de lo disponible y − no baja de 0', async ({ page }) => {
  const dev = await abrirDetalle(page)
  const fila = dev.getByTestId('devolucion-item').filter({ hasText: YERBA })
  await expect(fila.getByRole('button', { name: 'Menos', exact: true })).toBeDisabled()
  await sumarDevolucion(dev, YERBA)
  await expect(fila.getByTestId('devolucion-item-cantidad')).toHaveText('1')
  await expect(fila.getByRole('button', { name: 'Más', exact: true })).toBeDisabled()
  await expect(fila.getByTestId('devolucion-item-subtotal')).toHaveText('$4.000')
  await expect(dev.getByTestId('btn-confirmar-devolucion')).toHaveText('Devolver $4.000 · PIN')
  await fila.getByRole('button', { name: 'Menos', exact: true }).click()
  await expect(fila.getByTestId('devolucion-item-cantidad')).toHaveText('0')
})

test('devolución errores: cantidades vacías con motivo cargado siguen avisando las cantidades', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await elegirMotivo(dev, 'Se equivocó')
  await afirmarFalla(page, dev, 'Elegí con + qué productos vuelven.', null)
})

test('devolución errores: factura sin elegir (gana al motivo vacío)', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await sumarDevolucion(dev, YERBA)
  await afirmarFalla(page, dev, 'Elegí la factura de Transferencia que anula la devolución.', null)
})

async function conFacturaElegida(dev: Locator): Promise<void> {
  await sumarDevolucion(dev, YERBA)
  await dev.getByTestId(`nc-factura-TRANSFERENCIA-${facturaYerba}`).click()
}

test('devolución errores: sin motivo pide elegirlo', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await conFacturaElegida(dev)
  await afirmarFalla(page, dev, 'Elegí el motivo de la devolución.', null)
})

test('devolución errores: «Otro» sin escribir enfoca el motivo', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await conFacturaElegida(dev)
  await dev.getByRole('radio', { name: 'Otro', exact: true }).click()
  await afirmarFalla(page, dev, 'Ingresá un motivo de hasta 500 caracteres para registrar la devolución.', dev.getByLabel('Otro motivo'))
})

// El campo «Otro motivo» corta a 500 caracteres (maxlength). Con el PIN mal, la ventanita queda abierta con el
// error y la devolución no se registra (RN-21).
test('devolución errores: el motivo se corta en 500 caracteres; PIN incorrecto deja la ventanita abierta', async ({ page }) => {
  const dev = await abrirDetalle(page)
  await conFacturaElegida(dev)
  await elegirMotivo(dev, 'Otro', 'x'.repeat(501))
  await expect(dev.getByLabel('Otro motivo')).toHaveValue('x'.repeat(500))
  await dev.getByTestId('btn-confirmar-devolucion').click()
  const v = await ingresarPin(page, '0000')
  await expect(v.getByRole('alert')).toBeVisible()
  await expect(v).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(v).toHaveCount(0)
  await expect(dev).toBeVisible()
  const r = await page.request.get(`/api/ventas/${ventaId}`)
  expect(((await r.json()) as { devoluciones: unknown[] }).devoluciones).toEqual([])
})
