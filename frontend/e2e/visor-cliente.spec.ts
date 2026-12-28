// T-PC5-05: visor del cliente, `#/visor-cliente` (RF-52, HU-13 @PC-5, CP-16). Dos pestañas con la misma
// sesión: la caja y el visor. Backend con POS_MP=falso: un token TEST- que no es «vence» ni «caido» paga a
// los 10 s (o al tocar «Revisar ahora»).
//
// Contrato de pantalla:
//   - visor-cliente (raíz); visor-vacio «¡Bienvenido!»; visor-fila (data-ultimo), visor-detalle,
//     visor-articulos, visor-total, visor-descuento, visor-recargo; visor-aviso-qr «Escaneá el QR de la caja»;
//     visor-gracias con visor-pagaste; visor-apagado (y visor-sin-conexion) solo con «¡Bienvenido!», sin textos del sistema.
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  TITULO_COBRO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  elegirCuenta,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT = '20123456786'
const EAN = '7798001099101'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function post(page: Page, ruta: string, datos: object): Promise<void> {
  const r = await page.request.post(ruta, con(datos))
  expect(r.ok(), await r.text()).toBe(true)
}

/** Caja emparejada con turno abierto y el visor abierto en otra pestaña de la misma sesión. */
async function prepararCajaYVisor(page: Page, flags: Record<string, unknown> = {}, apagado = false): Promise<Page> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  if (Object.keys(flags).length > 0) await guardarFlags(page, flags)
  await asegurarProducto(page, { nombre: 'Galletitas Visor', precioCentavos: 110_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await esperarConectada(page)
  const visor = await page.context().newPage()
  if (apagado) {
    // visor_cliente_enabled no se edita desde Configuración: el backend e2e lo trae encendido (servidor.sh)
    // y acá se simula la respuesta del flag apagado (pos/adaptadores/http/visor.go).
    await visor.route('**/api/visor/ticket', (r) =>
      r.fulfill({ status: 404, json: { error: { codigo: 'visor_apagado', mensaje: 'El visor del cliente está apagado.' } } }),
    )
  }
  await visor.goto('/#/visor-cliente')
  await expect(visor.getByTestId('visor-cliente')).toBeVisible()
  return visor
}

// HU-13, CP-16, RF-52: ítems y total en vivo, ajustes aparte, aviso del QR y «¡Gracias!».
test('visorCliente_HU13_CP16: ítems en vivo, aviso del QR y gracias', async ({ page }) => {
  test.setTimeout(90_000)
  const visor = await prepararCajaYVisor(page, { mp_integracion_enabled: true })
  let cuenta: number | null = null
  try {
    await expect(visor.getByTestId('visor-vacio')).toHaveText('¡Bienvenido!')

    // La caja escanea: el visor muestra la fila y el total sin recargar.
    await escanearConLector(page, EAN)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.100')
    await expect(visor.getByTestId('visor-fila')).toHaveCount(1)
    await expect(visor.getByTestId('visor-fila')).toContainText('Galletitas Visor')
    await expect(visor.getByTestId('visor-total')).toHaveText('$1.100')
    await expect(visor.getByTestId('visor-articulos')).toHaveText('1 artículo')

    // Agrupa (RF-60): la misma fila pasa a 3 con su precio unitario.
    await escanearConLector(page, EAN)
    await escanearConLector(page, EAN)
    await expect(visor.getByTestId('visor-total')).toHaveText('$3.300')
    await expect(visor.getByTestId('visor-articulos')).toHaveText('3 artículos')
    await expect(visor.getByTestId('visor-detalle')).toHaveText('$1.100 c/u')
    await expect(visor.locator('[data-testid="visor-fila"][data-ultimo="true"]')).toContainText('Galletitas Visor')

    // Recargo del 10 %: renglón aparte arriba del total, sin fila propia (la línea AJUSTE no viaja).
    await post(page, '/api/caja/ticket/ajustes', { tipo: 'RECARGO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 1000 })
    await expect(visor.getByTestId('visor-recargo')).toHaveText('Recargo $330')
    await expect(visor.getByTestId('visor-total')).toHaveText('$3.630')
    await expect(visor.getByTestId('visor-fila')).toHaveCount(1)
    await expect(visor.getByTestId('visor-descuento')).toHaveCount(0)

    // Cobro con QR (CP-16): el visor pide escanear el QR de la caja.
    const lista = await page.request.get('/api/cuits?incluir_bajas=1')
    const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
    if (!cuits.some((c) => c.cuit === CUIT)) {
      await post(page, '/api/cuits', { cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E })
    }
    const r = await page.request.post(
      '/api/cuentas-cobro',
      con({
        cuit: CUIT, tipo: 'MANUAL', nombre: `Visor e2e ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
        admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
      }),
    )
    expect(r.status(), await r.text()).toBe(201)
    cuenta = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
    await post(page, `/api/cuentas-cobro/${cuenta}/mp`, { token: 'TEST-qr-visor', pin: PIN_E2E })
    const caja = await page.request.put(`/api/cuentas-cobro/${cuenta}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
    expect(caja.status(), await caja.text()).toBe(200)
    await page.reload()
    await esperarConectada(page)

    const dialogo = page.getByRole('dialog', { name: TITULO_COBRO })
    await page.getByTestId('boton-cobrar').click()
    await dialogo.getByTestId('medio-qr').click()
    await elegirCuenta(dialogo.getByTestId('cobro-qr'), cuenta)
    await page.getByTestId('boton-confirmar-cobro').click()
    await expect(page.getByTestId('esperando-qr')).toBeVisible()

    await expect(visor.getByTestId('visor-aviso-qr')).toContainText('Escaneá el QR de la caja')
    await expect(visor.getByTestId('visor-aviso-monto')).toHaveCount(0) // monto = total: no se repite
    await expect(visor.getByTestId('visor-total')).toHaveText('$3.630')

    // Aprobado (adaptador falso): «¡Gracias!» con lo pagado.
    await page.getByTestId('esperando-qr').getByRole('button', { name: 'Revisar ahora' }).click()
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$3.630', { timeout: 20_000 })
    await expect(visor.getByTestId('visor-gracias')).toContainText('¡Gracias por tu compra!')
    await expect(visor.getByTestId('visor-pagaste')).toHaveText('Pagaste $3.630')
    // A los 5 s vuelve a la bienvenida (el ticket quedó vacío).
    await expect(visor.getByTestId('visor-vacio')).toBeVisible({ timeout: 10_000 })
  } finally {
    await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
    await limpiarTicketSiExiste(page)
    if (cuenta !== null) {
      await page.request.post(`/api/cuentas-cobro/${cuenta}/mp/quitar`, con({ pin: PIN_E2E }))
      await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
    }
    await guardarFlags(page, { mp_integracion_enabled: false })
    await visor.close()
  }
})

// RF-52, ADR 0141: al cobrar en efectivo el cliente ve «¡Gracias!», lo que pagó y su vuelto.
test('visorCliente_efectivo: gracias y vuelto', async ({ page }) => {
  const visor = await prepararCajaYVisor(page)
  try {
    await escanearConLector(page, EAN)
    await expect(visor.getByTestId('visor-total')).toHaveText('$1.100')
    await post(page, '/api/caja/ticket/cobrar', { pagos: [{ medio: 'EFECTIVO', monto_centavos: 110_000, efectivo_recibido_centavos: 200_000 }], imprimir: false })
    await expect(visor.getByTestId('visor-gracias')).toContainText('¡Gracias por tu compra!')
    await expect(visor.getByTestId('visor-pagaste')).toHaveText('Pagaste $1.100')
    await expect(visor.getByTestId('visor-vuelto')).toHaveText('Tu vuelto: $900')
    await expect(visor.getByTestId('visor-vacio')).toBeVisible({ timeout: 10_000 })
  } finally {
    await limpiarTicketSiExiste(page)
    await visor.close()
  }
})

// RF-52, RN-21: descuento como renglón aparte; el visor no muestra el ítem de ajuste.
test('visorCliente_descuento: renglón de descuento arriba del total', async ({ page }) => {
  const visor = await prepararCajaYVisor(page)
  try {
    await escanearConLector(page, EAN)
    await escanearConLector(page, EAN)
    await expect(visor.getByTestId('visor-total')).toHaveText('$2.200')
    await post(page, '/api/caja/ticket/ajustes', { tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'IMPORTE', valor: 20_000, pin: PIN_E2E })
    await expect(visor.getByTestId('visor-descuento')).toHaveText('Descuento −$200')
    await expect(visor.getByTestId('visor-total')).toHaveText('$2.000')
    await expect(visor.getByTestId('visor-fila')).toHaveCount(1)
    await expect(visor.getByTestId('visor-recargo')).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await visor.close()
  }
})

// RNF-10: con el flag apagado el visor saluda, sin textos del sistema ni importes.
test('visorCliente_apagado: con el flag apagado solo saluda', async ({ page }) => {
  const visor = await prepararCajaYVisor(page, {}, true)
  try {
    await expect(visor.getByTestId('visor-apagado')).toHaveText('¡Bienvenido!')
    await expect(visor.getByTestId('visor-total')).toHaveCount(0)
    await expect(visor.getByTestId('visor-vacio')).toHaveCount(0)
  } finally {
    await limpiarTicketSiExiste(page)
    await visor.close()
  }
})
