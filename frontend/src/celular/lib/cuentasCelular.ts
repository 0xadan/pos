// Las cuentas que cobran, como las da el servidor al celular (RF-23): las usan la venta y el cobro de una deuda.
import type { Api } from '../../lib/api'

export interface Cuenta {
  id: number
  nombre: string
  alias: string | null
  admiteTransferencia: boolean
  admiteQr: boolean
  /** La cuenta busca sola la transferencia; si no, se carga a mano. */
  buscaTransferencia: boolean
  /** La cuenta carga el monto en el QR del mostrador. El QR no se cobra a mano desde el celular. */
  buscaQr: boolean
}

interface CuentaJSON {
  id: number
  nombre: string
  alias?: string | null
  admite_transferencia?: boolean
  admite_qr?: boolean
  busca_transferencia?: boolean
  busca_qr?: boolean
}

export async function leerCuentasCelular(api: Api): Promise<Cuenta[]> {
  const r = await api.pedir<CuentaJSON[] | { cuentas: CuentaJSON[] }>('GET', '/api/celular/cuentas-cobro')
  return (Array.isArray(r) ? r : r.cuentas).map((c) => ({
    id: c.id,
    nombre: c.nombre,
    alias: c.alias ?? null,
    admiteTransferencia: c.admite_transferencia === true,
    admiteQr: c.admite_qr === true,
    buscaTransferencia: c.busca_transferencia === true,
    buscaQr: c.busca_qr === true,
  }))
}
