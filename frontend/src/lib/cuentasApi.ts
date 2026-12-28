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
  mpUserId?: string | null
  mpStoreId?: string | null
  mpExternalPosId?: string | null
  verCobros?: boolean
  sonidoCobros?: boolean
  /** El token queda en el backend; acá solo se sabe si está (RNF-04). */
  tieneToken?: boolean
  facturarAutomatico?: boolean
  facturarDesde?: string | null
  rubroId?: number | null
  pausada?: boolean
  /** Última respuesta de Mercado Pago con esta clave (T-NUE-68); null si todavía no hubo. */
  mpEstado?: 'ok' | 'rechazada' | null
  probadaEn?: string | null
  ultimaOkEn?: string | null
  mpCuit?: string | null
  /** Tarjeta a mano y Point por separado (T-NUE-73); `admiteTarjeta` es «alguna de las dos». */
  admiteTarjetaManual?: boolean
  admitePoint?: boolean
}

export interface ClienteCuentasApi {
  listar(op?: { incluirBajas?: boolean; medio?: MedioCuenta }): Promise<CuentaCobro[]>
}

export interface CuentaCobroJSON {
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
  mp_user_id?: string | null
  mp_store_id?: string | null
  mp_external_pos_id?: string | null
  ver_cobros?: boolean
  sonido_cobros?: boolean
  tiene_token?: boolean
  facturar_automatico?: boolean
  facturar_desde?: string | null
  rubro_id?: number | null
  pausada?: boolean
  mp_estado?: 'ok' | 'rechazada' | null
  probada_en?: string | null
  ultima_ok_en?: string | null
  mp_cuit?: string | null
  admite_tarjeta_manual?: boolean
  admite_point?: boolean
}

interface RespuestaCuentasJSON {
  cuentas: CuentaCobroJSON[]
}

export function cuentaDeJSON(c: CuentaCobroJSON): CuentaCobro {
  return {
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
    mpUserId: c.mp_user_id,
    mpStoreId: c.mp_store_id,
    mpExternalPosId: c.mp_external_pos_id,
    verCobros: c.ver_cobros ?? false,
    sonidoCobros: c.sonido_cobros ?? true,
    tieneToken: c.tiene_token,
    facturarAutomatico: c.facturar_automatico ?? false,
    facturarDesde: c.facturar_desde ?? null,
    rubroId: c.rubro_id ?? null,
    pausada: c.pausada ?? false,
    ...(c.mp_estado !== undefined ? { mpEstado: c.mp_estado } : {}),
    ...(c.probada_en !== undefined ? { probadaEn: c.probada_en } : {}),
    ...(c.ultima_ok_en !== undefined ? { ultimaOkEn: c.ultima_ok_en } : {}),
    ...(c.mp_cuit !== undefined ? { mpCuit: c.mp_cuit } : {}),
    ...(c.admite_tarjeta_manual !== undefined ? { admiteTarjetaManual: c.admite_tarjeta_manual } : {}),
    ...(c.admite_point !== undefined ? { admitePoint: c.admite_point } : {}),
  }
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
      return (r.cuentas ?? []).map(cuentaDeJSON)
    },
  }
}

// Altas, cambios y bajas desde Configuración (RF-07, RN-21), con PIN. T-PC1-24.
export interface CuitMonotributo {
  cuit: string
  razonSocial: string
  activo: boolean
}

export interface DatosCuenta {
  cuit: string
  tipo: string
  nombre: string
  alias: string | null
  cvu: string | null
  terminalId: string | null
  admiteTransferencia: boolean
  admiteQr: boolean
  admiteTarjeta: boolean
  admiteTarjetaManual?: boolean
  admitePoint?: boolean
}

export function crearAdminCuentas(api: Api) {
  const cuerpo = (d: DatosCuenta, pin: string) => ({
    cuit: d.cuit,
    tipo: d.tipo,
    nombre: d.nombre,
    alias: d.alias,
    cvu: d.cvu,
    terminal_id: d.terminalId,
    admite_transferencia: d.admiteTransferencia,
    admite_qr: d.admiteQr,
    admite_tarjeta: d.admiteTarjeta,
    admite_tarjeta_manual: d.admiteTarjetaManual,
    admite_point: d.admitePoint,
    pin,
  })
  const rutaCuit = (cuit: string) => `/api/cuits/${encodeURIComponent(cuit)}`
  return {
    async listarCuits(): Promise<CuitMonotributo[]> {
      const r = await api.pedir<{ cuits: Array<{ cuit: string; razon_social: string; activo: boolean }> }>(
        'GET',
        '/api/cuits?incluir_bajas=1',
      )
      return (r.cuits ?? []).map((c) => ({ cuit: c.cuit, razonSocial: c.razon_social, activo: c.activo }))
    },
    async crearCuit(cuit: string, razonSocial: string, pin: string): Promise<void> {
      await api.pedir('POST', '/api/cuits', { cuit, razon_social: razonSocial, pin })
    },
    async modificarCuit(cuit: string, razonSocial: string, pin: string): Promise<void> {
      await api.pedir('PUT', rutaCuit(cuit), { razon_social: razonSocial, pin })
    },
    async activarCuit(cuit: string, activo: boolean, pin: string): Promise<void> {
      await api.pedir('POST', `${rutaCuit(cuit)}/${activo ? 'reactivar' : 'baja'}`, { pin })
    },
    async crearCuenta(d: DatosCuenta, pin: string): Promise<void> {
      await api.pedir('POST', '/api/cuentas-cobro', cuerpo(d, pin))
    },
    async modificarCuenta(id: number, d: DatosCuenta, pin: string): Promise<void> {
      await api.pedir('PUT', `/api/cuentas-cobro/${id}`, cuerpo(d, pin))
    },
    async activarCuenta(id: number, activo: boolean, pin: string): Promise<void> {
      await api.pedir('POST', `/api/cuentas-cobro/${id}/${activo ? 'reactivar' : 'baja'}`, { pin })
    },
  }
}
