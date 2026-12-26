// Conexión de una cuenta de cobro con Mercado Pago (RF-07, RN-21). El token
// viaja en el pedido y no se guarda en el cliente (RNF-04). T-PC2-02.
import type { Api } from './api'
import { cuentaDeJSON, type CuentaCobro, type CuentaCobroJSON } from './cuentasApi'

/** Los lotes se identifican por cuenta y número: cada terminal a mano va como cuenta propia (RN-22, propuesta 0132). */
export const AYUDA_TERMINALES = 'Si tenés más de una terminal, cargá cada una como una cuenta propia. En la misma cuenta se mezclan los lotes.'

export interface ResultadoMP {
  cuenta: CuentaCobro
  avisos: string[]
}

export interface SucursalMP {
  id: string
  nombre: string
}

export interface CajaMP {
  externalId: string
  nombre: string
  sucursalId: string
  modo: string
}

export interface TerminalMP {
  id: string
  sucursalId: string
  modo: string
}

export function crearClienteMP(api: Api) {
  const ruta = (id: number, resto = '') => `/api/cuentas-cobro/${id}/mp${resto}`
  async function pedir(metodo: string, destino: string, cuerpo: unknown): Promise<ResultadoMP> {
    const r = await api.pedir<{ cuenta: CuentaCobroJSON; avisos?: string[] | null }>(metodo, destino, cuerpo)
    return { cuenta: cuentaDeJSON(r.cuenta), avisos: r.avisos ?? [] }
  }
  return {
    conectar: (id: number, token: string, pin: string) => pedir('POST', ruta(id), { token, pin }),
    verificar: (id: number) => pedir('POST', ruta(id, '/verificar'), {}),
    async sucursales(id: number): Promise<SucursalMP[]> {
      const r = await api.pedir<{ sucursales: SucursalMP[] | null }>('GET', ruta(id, '/sucursales'))
      return r.sucursales ?? []
    },
    async cajas(id: number): Promise<CajaMP[]> {
      const r = await api.pedir<{ cajas: Array<{ external_id: string; nombre: string; sucursal_id: string; modo: string }> | null }>(
        'GET',
        ruta(id, '/cajas'),
      )
      return (r.cajas ?? []).map((c) => ({ externalId: c.external_id, nombre: c.nombre, sucursalId: c.sucursal_id, modo: c.modo }))
    },
    elegirCaja: (id: number, sucursalId: string, externalPosId: string, pin: string) =>
      pedir('PUT', ruta(id, '/caja'), { sucursal_id: sucursalId, external_pos_id: externalPosId, pin }),
    async listarTerminalesMP(id: number): Promise<TerminalMP[]> {
      const r = await api.pedir<{ terminales: Array<{ id: string; sucursal_id: string; modo: string }> | null }>(
        'GET',
        ruta(id, '/terminales'),
      )
      return (r.terminales ?? []).map((t) => ({ id: t.id, sucursalId: t.sucursal_id, modo: t.modo }))
    },
    async guardarTerminalMP(id: number, terminalId: string, pin: string): Promise<CuentaCobro> {
      const r = await api.pedir<{ cuenta: CuentaCobroJSON }>('PUT', ruta(id, '/terminal'), {
        terminal_id: terminalId,
        pin,
      })
      return cuentaDeJSON(r.cuenta)
    },
    async quitar(id: number, pin: string): Promise<CuentaCobro> {
      return (await pedir('POST', ruta(id, '/quitar'), { pin })).cuenta
    },
  }
}

export function estadoMP(c: CuentaCobro): { conectada: boolean; texto: string } {
  if (!c.tieneToken) return { conectada: false, texto: '' }
  const sinCaja = c.mpExternalPosId ? '' : ' · sin caja: no sirve para QR'
  return { conectada: true, texto: `Mercado Pago conectado${sinCaja}` }
}

const AVISOS: Record<string, string> = {
  sin_caja: 'Sin caja elegida: no sirve para cobrar con QR.',
  caja_sin_pdv: 'Esa caja no está en modo PDV: revisala en Mercado Pago.',
  cuit_distinto: 'El CUIT de Mercado Pago no coincide con el de la cuenta.',
}

export function textosAvisos(avisos: string[]): string[] {
  return avisos.flatMap((a) => AVISOS[a] ?? [])
}

export function cajasDeSucursal(cajas: CajaMP[], sucursalId: string): CajaMP[] {
  return cajas.filter((c) => c.sucursalId === sucursalId)
}
