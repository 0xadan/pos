// T-PC2-08: serie corta de cobros QR por pantalla (Mercado Pago falso, POS_MP=falso).
// RF-08 CP-05 CP-21 RN-03 @PC-2. Cinco cobros seguidos sin tocar nada más que "Cobrar con QR":
// cada uno confirma solo (el falso paga a los 10 s) y deja una venta con UN pago QR aprobado.
// La serie de 50 es de backend (serie_qr_test.go); la de 50 reales es [Persona] (persona.md).
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  TXT_CONECTADO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20123456786'
const EAN = '7798001023090'
const COBROS = 5
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const todos = { ...flags.valores, ...valores } // el PUT reemplaza el archivo entero
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: todos, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function crearCuentaConCaja(page: Page): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === CUIT)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `QR serie ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-qr-serie', pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const caja = await page.request.put(
    `/api/cuentas-cobro/${id}/mp/caja`,
    con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }),
  )
  expect(caja.status(), await caja.text()).toBe(200)
  return id
}

const dialogo = (page: Page) => page.getByRole('dialog', { name: 'Cobrar venta' })

// CP-05, CP-21, RF-08, RN-03: cinco ventas seguidas, cada una con un solo pago QR.
test('serieQR_CP05_CP21: cinco cobros QR seguidos confirman solos, uno por venta', async ({ page }) => {
  test.setTimeout(240_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true })
  const id = await crearCuentaConCaja(page)
  await asegurarProducto(page, { nombre: 'Yerba Serie QR', precioCentavos: 500_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  try {
    const antes = await page.request.get('/api/ventas?limite=1')
    const previa = ((await antes.json()) as { ventas: Array<{ id: number }> }).ventas[0]?.id ?? 0
    for (let n = 1; n <= COBROS; n++) {
      await escanearConLector(page, EAN)
      await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
      await page.getByTestId('boton-cobrar').click()
      await dialogo(page).getByTestId('medio-qr').click()
      await dialogo(page).getByTestId('cobro-qr').getByLabel('Cuenta de cobro').selectOption(String(id))
      await page.getByRole('button', { name: 'Cobrar con QR (Enter)' }).click()
      await expect(page.getByTestId('esperando-qr')).toBeVisible()
      // Sin cancelar, sin "Verificar ahora" ni confirmar a mano: el seguidor lo cierra solo.
      await expect(page.getByTestId('esperando-qr')).toHaveCount(0, { timeout: 40_000 })
      await expect(dialogo(page)).toHaveCount(0)
      await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$5.000')
      await expect(page.getByTestId('ticket-total')).not.toHaveText('$5.000')
    }
    const lv = await page.request.get(`/api/ventas?limite=${COBROS}`)
    const { ventas } = (await lv.json()) as { ventas: Array<{ id: number }> }
    expect(ventas.map((v) => v.id).filter((v) => v > previa)).toHaveLength(COBROS)
    const ids = new Set<number>()
    for (const v of ventas) {
      const det = await page.request.get(`/api/ventas/${v.id}`)
      const d = (await det.json()) as { venta: { estado: string; total_final_centavos: number }; pagos: Array<{ medio: string; monto_centavos: number; estado: string }> }
      expect(d.venta.estado).toBe('Confirmada')
      expect(d.pagos).toHaveLength(1)
      expect(d.pagos[0]).toMatchObject({ medio: 'QR', monto_centavos: 500_000, estado: 'APROBADO' })
      ids.add(v.id)
    }
    expect(ids.size).toBe(COBROS)
  } finally {
    await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
    await limpiarTicketSiExiste(page)
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
    await guardarFlags(page, { mp_integracion_enabled: false })
  }
})
