// T-DIS-05, tanda 5: ayudas de los medios digitales del cobro (transferencia, QR, tarjeta) y sus esperas.
// La cuenta se elige con chips role="radio" (hasta 4 cuentas) o con un <select> (más de 4), en el
// contenedor data-campo="cuenta". Backend con POS_MP=falso: nunca Mercado Pago real.
import { expect, type Locator, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E } from './ayudas'

/** Elige la cuenta de cobro de un panel del cobro: chip (role=radio) o <select>, según cuántas haya. */
export async function elegirCuenta(panel: Locator, id: number | string): Promise<void> {
  const campo = panel.locator('[data-campo="cuenta"]')
  await expect(campo).toBeVisible()
  if ((await campo.evaluate((el) => el.tagName)) === 'SELECT') {
    await campo.selectOption(String(id))
    return
  }
  const chip = campo.locator(`[role="radio"][data-cuenta-id="${id}"]`)
  await chip.click()
  await expect(chip).toHaveAttribute('aria-checked', 'true')
}

export const CUIT_MEDIOS = '20123456786'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** Cambia flags sin pisar los demás (el PUT reemplaza el archivo entero). */
export async function guardarFlagsMedios(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

export interface CuentaMedios {
  nombre: string
  medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'
  alias?: string | null
  /** Token del falso de Mercado Pago (TEST-…); sin token, la cuenta cobra en Manual. */
  token?: string
}

/** Crea una cuenta de cobro para un medio (con caja para QR y terminal TERM-1 para tarjeta, si lleva token). */
export async function crearCuentaMedios(page: Page, c: CuentaMedios): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((x) => x.cuit === CUIT_MEDIOS)) {
    await page.request.post('/api/cuits', con({ cuit: CUIT_MEDIOS, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  }
  const r = await page.request.post('/api/cuentas-cobro', con({
    cuit: CUIT_MEDIOS, tipo: 'MANUAL', nombre: c.nombre, alias: c.alias ?? null, cvu: null, terminal_id: null,
    admite_transferencia: c.medio === 'TRANSFERENCIA', admite_qr: c.medio === 'QR', admite_tarjeta: c.medio === 'TARJETA', pin: PIN_E2E,
  }))
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  if (c.token) {
    const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: c.token, pin: PIN_E2E }))
    expect(mp.status(), await mp.text()).toBe(200)
    if (c.medio === 'QR') {
      const caja = await page.request.put(`/api/cuentas-cobro/${id}/mp/caja`, con({ sucursal_id: 'S2', external_pos_id: 'CAJA2', pin: PIN_E2E }))
      expect(caja.status(), await caja.text()).toBe(200)
    }
    if (c.medio === 'TARJETA') {
      const t = await page.request.put(`/api/cuentas-cobro/${id}/mp/terminal`, con({ terminal_id: 'TERM-1', pin: PIN_E2E }))
      expect(t.status(), await t.text()).toBe(200)
    }
  }
  return id
}

/** Cierra cualquier espera abierta, libera el Point y da de baja las cuentas. */
export async function limpiarMedios(page: Page, ids: number[]): Promise<void> {
  for (const id of ids) {
    await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: 'TEST-point-ok-liberar', pin: PIN_E2E }))
  }
  await page.request.post('/api/caja/ticket/cobro-qr/cancelar', con({}))
  await page.request.post('/api/caja/ticket/cobro-qr/manual', con({}))
  for (const id of ids) {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
}

/** Ids de las cuentas activas que admiten un medio (para contar chips con lo que ya haya en el backend). */
export async function cuentasActivasDe(page: Page, medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): Promise<number[]> {
  const r = await page.request.get('/api/cuentas-cobro')
  const { cuentas } = (await r.json()) as { cuentas: Array<{ id: number; activo: boolean; admite_transferencia: boolean; admite_qr: boolean; admite_tarjeta: boolean }> }
  return cuentas
    .filter((c) => c.activo && (medio === 'TRANSFERENCIA' ? c.admite_transferencia : medio === 'QR' ? c.admite_qr : c.admite_tarjeta))
    .map((c) => c.id)
}

/** Id de la cuenta elegida en un panel del cobro (chip marcado o valor del <select>); '' si no hay. */
export async function cuentaElegida(panel: Locator): Promise<string> {
  const campo = panel.locator('[data-campo="cuenta"]')
  if ((await campo.evaluate((el) => el.tagName)) === 'SELECT') return campo.inputValue()
  const marcado = campo.locator('[role="radio"][aria-checked="true"]')
  return (await marcado.count()) === 1 ? ((await marcado.getAttribute('data-cuenta-id')) ?? '') : ''
}
