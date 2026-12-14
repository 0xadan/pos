// T-DIS-05, tanda 6 (cobro de cuenta como el lienzo): textos y pasos del cobro de cuenta (Alt+W) en un solo
// lugar. Vive aparte de ayudas.ts porque esa tanda la toca otro agente en paralelo; después se unifica allá
// (reemplaza a `elegirClienteCC` de ayudas.ts, que todavía usa el `<select>` «Cliente» que ya no existe).
import type { Locator } from '@playwright/test'

/** Nombre accesible del diálogo. */
export const TITULO_COBRO_CC = 'Cobro de cuenta corriente'
/** Campo grande del monto («Paga ahora», como el lienzo; antes «Monto a cobrar»). */
export const LABEL_PAGA_AHORA = 'Paga ahora'
/** Campo del efectivo que entrega el cliente (no está en el lienzo; se conserva para el vuelto). */
export const LABEL_RECIBIDO_CC = 'Efectivo recibido'
/** Botón verde del pie: el nombre accesible es «Cobrar $X» (antes «Cobrar deuda»). */
export const TESTID_COBRAR_CC = 'cobro-cc-confirmar'
export const NOMBRE_COBRAR_CC = /^Cobrar \$/
export type MedioCC = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'

/** Elige el cliente con «Cambiar» → buscador → el deudor. */
export async function elegirClienteCC(modal: Locator, id: number | string): Promise<void> {
  await modal.getByRole('button', { name: 'Cambiar', exact: true }).click()
  await modal.getByTestId(`cc-deudor-${id}`).click()
}

/** Elige el medio con los chips «Con». */
export async function elegirMedioCC(modal: Locator, medio: MedioCC): Promise<void> {
  await modal.getByTestId(`cc-medio-${medio}`).click()
}

/** Elige la cuenta de cobro con sus chips. */
export async function elegirCuentaCC(modal: Locator, id: number | string): Promise<void> {
  await modal.getByTestId(`cc-cuenta-${id}`).click()
}
