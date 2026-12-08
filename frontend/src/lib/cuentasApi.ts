// Cliente HTTP de cuentas de cobro habilitadas para la caja (RF-07, RF-53,
// RF-77, RNF-08). Plan T-PC1-23, tanda 3.
import type { Api } from './api'

export type MedioCuenta = 'TRANSFERENCIA' | 'QR' | 'TARJETA'

export interface CuentaCobro {
  id: number
  cuit: string
  tipo: string
  nombre: string
  alias?: string | null
  cvu?: string | null
  terminalId?: string | null
  admiteTransferencia: boolean
  admiteQr: boolean
  admiteTarjeta: boolean
  activo: boolean
  createdAt?: string
  updatedAt?: string
}

export interface ClienteCuentasApi {
  listar(op?: { incluirBajas?: boolean; medio?: MedioCuenta }): Promise<CuentaCobro[]>
}

interface CuentaCobroJSON {
  id: number
  cuit: string
  tipo: string
  nombre: string
  alias: string | null
  cvu: string | null
  terminal_id: string | null
  admite_transferencia: boolean
  admite_qr: boolean
  admite_tarjeta: boolean
  activo: boolean
  created_at: string
  updated_at: string
}

interface RespuestaCuentasJSON {
  cuentas: CuentaCobroJSON[]
}

export function crearClienteCuentas(api: Api): ClienteCuentasApi {
  return {
    async listar(op = {}) {
      const params = new URLSearchParams()
      if (op.incluirBajas) params.set('incluir_bajas', '1')
      if (op.medio) params.set('medio', op.medio)
      const q = params.toString()
      const r = await api.pedir<RespuestaCuentasJSON>(
        'GET',
        q === '' ? '/api/cuentas-cobro' : `/api/cuentas-cobro?${q}`,
      )
      return (r.cuentas ?? []).map((c) => ({
        id: c.id,
        cuit: c.cuit,
        tipo: c.tipo,
        nombre: c.nombre,
        alias: c.alias,
        cvu: c.cvu,
        terminalId: c.terminal_id,
        admiteTransferencia: c.admite_transferencia,
        admiteQr: c.admite_qr,
        admiteTarjeta: c.admite_tarjeta,
        activo: c.activo,
        createdAt: c.created_at,
        updatedAt: c.updated_at,
      }))
    },
  }
}
